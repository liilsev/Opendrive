package opendrive

import (
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
)

// StorageConnectionStore isolates the account lifecycle from the database and
// makes ownership and encryption behavior testable without provider accounts.
type StorageConnectionStore interface {
	Create(*model.StorageConnection) error
	GetForUser(userID, connectionID uint) (*model.StorageConnection, error)
	ListForUser(userID uint) ([]model.StorageConnection, error)
	DeleteForUser(userID, connectionID uint) error
}

// DatabaseStorageConnectionStore adapts the existing owner-scoped DB methods.
type DatabaseStorageConnectionStore struct{}

func (DatabaseStorageConnectionStore) Create(c *model.StorageConnection) error {
	return db.CreateStorageConnection(c)
}
func (DatabaseStorageConnectionStore) GetForUser(userID, connectionID uint) (*model.StorageConnection, error) {
	return db.GetStorageConnectionForUser(userID, connectionID)
}
func (DatabaseStorageConnectionStore) ListForUser(userID uint) ([]model.StorageConnection, error) {
	return db.ListStorageConnectionsForUser(userID)
}
func (DatabaseStorageConnectionStore) DeleteForUser(userID, connectionID uint) error {
	return db.DeleteStorageConnectionForUser(userID, connectionID)
}

// StorageConnectionInput contains provider credentials in plaintext only for
// the duration of Create. The service encrypts them before persistence.
type StorageConnectionInput struct {
	Provider         string
	Label            string
	Credentials      []byte
	CapabilitiesJSON string
}

// StorageConnectionSummary is safe to return from account-list APIs. It never
// contains credentials or ciphertext.
type StorageConnectionSummary struct {
	ID            uint       `json:"id"`
	Provider      string     `json:"provider"`
	Label         string     `json:"label"`
	Capabilities  string     `json:"capabilities_json,omitempty"`
	Status        string     `json:"status"`
	LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// StorageConnectionService owns the security boundary for account credentials.
// Callers must supply userID from the authenticated server-side identity.
type StorageConnectionService struct {
	store StorageConnectionStore
	cipher *CredentialCipher
}

func NewStorageConnectionService(store StorageConnectionStore, cipher *CredentialCipher) *StorageConnectionService {
	return &StorageConnectionService{store: store, cipher: cipher}
}

func (s *StorageConnectionService) Create(userID uint, input StorageConnectionInput) (*StorageConnectionSummary, error) {
	if s == nil || s.store == nil || s.cipher == nil || userID == 0 || len(input.Credentials) == 0 {
		return nil, ErrInvalidStorageConnectionInput
	}
	ciphertext, err := s.cipher.Encrypt(input.Credentials)
	if err != nil {
		return nil, err
	}
	connection := &model.StorageConnection{
		UserID: userID, Provider: input.Provider, Label: input.Label,
		CredentialCiphertext: ciphertext, CapabilitiesJSON: input.CapabilitiesJSON,
		Status: "pending",
	}
	if err := connection.ValidateForCreate(); err != nil {
		return nil, err
	}
	if err := s.store.Create(connection); err != nil {
		return nil, err
	}
	return summarizeStorageConnection(connection), nil
}

func (s *StorageConnectionService) List(userID uint) ([]StorageConnectionSummary, error) {
	if s == nil || s.store == nil || userID == 0 {
		return nil, ErrInvalidStorageConnectionInput
	}
	connections, err := s.store.ListForUser(userID)
	if err != nil {
		return nil, err
	}
	result := make([]StorageConnectionSummary, 0, len(connections))
	for i := range connections {
		result = append(result, *summarizeStorageConnection(&connections[i]))
	}
	return result, nil
}

// Credentials returns decrypted credentials only to trusted internal callers
// after an owner-scoped lookup. Never serialize or log the returned bytes.
func (s *StorageConnectionService) Credentials(userID, connectionID uint) ([]byte, error) {
	if s == nil || s.store == nil || s.cipher == nil || userID == 0 || connectionID == 0 {
		return nil, ErrInvalidStorageConnectionInput
	}
	connection, err := s.store.GetForUser(userID, connectionID)
	if err != nil {
		return nil, err
	}
	return s.cipher.Decrypt(connection.CredentialCiphertext)
}

func (s *StorageConnectionService) Disconnect(userID, connectionID uint) error {
	if s == nil || s.store == nil || userID == 0 || connectionID == 0 {
		return ErrInvalidStorageConnectionInput
	}
	// This deletes only the Opendrive connection record, never provider files.
	return s.store.DeleteForUser(userID, connectionID)
}

func summarizeStorageConnection(c *model.StorageConnection) *StorageConnectionSummary {
	return &StorageConnectionSummary{
		ID: c.ID, Provider: c.Provider, Label: c.Label,
		Capabilities: c.CapabilitiesJSON, Status: c.Status,
		LastCheckedAt: c.LastCheckedAt, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}
