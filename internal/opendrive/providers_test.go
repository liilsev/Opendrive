package opendrive

import (
	"context"
	"errors"
	"testing"

	"github.com/OpenListTeam/OpenList/v4/internal/driver"
)

type testProviderAdapter struct{ definition ProviderDefinition }

func (a testProviderAdapter) Definition() ProviderDefinition { return a.definition }
func (a testProviderAdapter) Open(context.Context, []byte) (driver.Driver, error) {
	return nil, errors.New("not implemented in registry test")
}

func TestProviderRegistryRegisterGetAndList(t *testing.T) {
	registry := NewProviderRegistry()
	adapter := testProviderAdapter{definition: ProviderDefinition{
		ID: "webdav", Name: "WebDAV", AuthMode: "endpoint_credentials",
		Capabilities: ProviderCapabilities{List: true, Download: true, Upload: true},
	}}
	if err := registry.Register(adapter); err != nil {
		t.Fatalf("register: %v", err)
	}
	got, err := registry.Get("webdav")
	if err != nil || got == nil {
		t.Fatalf("get registered provider: adapter=%v err=%v", got, err)
	}
	list := registry.List()
	if len(list) != 1 || list[0].ID != "webdav" || !list[0].Capabilities.Upload {
		t.Fatalf("unexpected provider list: %#v", list)
	}
}

func TestProviderRegistryRejectsDuplicateAndInvalidDefinitions(t *testing.T) {
	registry := NewProviderRegistry()
	valid := testProviderAdapter{definition: ProviderDefinition{ID: "webdav", Name: "WebDAV", AuthMode: "manual"}}
	if err := registry.Register(valid); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(valid); !errors.Is(err, ErrDuplicateProvider) {
		t.Fatalf("expected duplicate error, got %v", err)
	}
	invalid := testProviderAdapter{definition: ProviderDefinition{ID: "Bad ID", Name: "Bad", AuthMode: "manual"}}
	if err := registry.Register(invalid); !errors.Is(err, ErrInvalidProvider) {
		t.Fatalf("expected invalid definition error, got %v", err)
	}
	if err := registry.Register(nil); !errors.Is(err, ErrInvalidProvider) {
		t.Fatalf("expected nil adapter error, got %v", err)
	}
}

func TestProviderRegistryUnknownProvider(t *testing.T) {
	registry := NewProviderRegistry()
	if _, err := registry.Get("not-configured"); !errors.Is(err, ErrProviderNotRegistered) {
		t.Fatalf("expected provider not registered, got %v", err)
	}
}
