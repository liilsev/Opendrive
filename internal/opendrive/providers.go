package opendrive

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"sync"

	"github.com/OpenListTeam/OpenList/v4/internal/driver"
)

var (
	ErrProviderNotRegistered = errors.New("storage provider is not registered")
	ErrDuplicateProvider     = errors.New("storage provider is already registered")
	ErrInvalidProvider       = errors.New("invalid storage provider definition")
)

var providerIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,63}$`)

// ProviderCapabilities describes operations an adapter actually implements.
// It is deliberately separate from the upstream driver's optional interfaces.
type ProviderCapabilities struct {
	List          bool
	Download      bool
	Upload        bool
	CreateFolder  bool
	Move          bool
	Copy          bool
	Delete        bool
	StorageQuota  bool
	DirectUpload  bool
	OfflineImport bool
}

// ProviderDefinition is safe metadata for the account-connection UI. It never
// contains credentials, endpoint URLs, or provider tokens.
type ProviderDefinition struct {
	ID           string               `json:"id"`
	Name         string               `json:"name"`
	AuthMode     string               `json:"auth_mode"`
	Capabilities ProviderCapabilities `json:"capabilities"`
}

// ProviderAdapter creates an isolated upstream driver instance for one user's
// connection. Implementations must not retain credentials beyond what their
// driver requires and must enforce provider-specific network security.
type ProviderAdapter interface {
	Definition() ProviderDefinition
	Open(context.Context, []byte) (driver.Driver, error)
}

// ProviderRegistry is concurrency-safe and rejects ambiguous provider IDs.
type ProviderRegistry struct {
	mu       sync.RWMutex
	adapters map[string]ProviderAdapter
}

func NewProviderRegistry() *ProviderRegistry {
	return &ProviderRegistry{adapters: make(map[string]ProviderAdapter)}
}

func (r *ProviderRegistry) Register(adapter ProviderAdapter) error {
	if r == nil || adapter == nil {
		return ErrInvalidProvider
	}
	definition := adapter.Definition()
	if !providerIDPattern.MatchString(definition.ID) || definition.Name == "" || definition.AuthMode == "" {
		return ErrInvalidProvider
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.adapters[definition.ID]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateProvider, definition.ID)
	}
	r.adapters[definition.ID] = adapter
	return nil
}

func (r *ProviderRegistry) Get(providerID string) (ProviderAdapter, error) {
	if r == nil {
		return nil, ErrProviderNotRegistered
	}
	r.mu.RLock()
	adapter, ok := r.adapters[providerID]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrProviderNotRegistered, providerID)
	}
	return adapter, nil
}

func (r *ProviderRegistry) List() []ProviderDefinition {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.adapters))
	for id := range r.adapters {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]ProviderDefinition, 0, len(ids))
	for _, id := range ids {
		result = append(result, r.adapters[id].Definition())
	}
	return result
}
