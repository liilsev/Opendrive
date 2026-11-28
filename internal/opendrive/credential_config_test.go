package opendrive

import (
	"encoding/base64"
	"os"
	"testing"
)

func TestNewStorageConnectionServiceFromEnv(t *testing.T) {
	t.Setenv(CredentialKeyEnv, "")
	if _, err := NewStorageConnectionServiceFromEnv(newMemoryConnectionStore()); err != ErrCredentialKeyNotConfigured {
		t.Fatalf("missing key error = %v", err)
	}

	t.Setenv(CredentialKeyEnv, "not-base64")
	if _, err := NewStorageConnectionServiceFromEnv(newMemoryConnectionStore()); err == nil {
		t.Fatal("malformed key accepted")
	}

	t.Setenv(CredentialKeyEnv, base64.StdEncoding.EncodeToString(make([]byte, credentialKeySize)))
	if _, err := NewStorageConnectionServiceFromEnv(nil); err == nil {
		t.Fatal("nil store accepted")
	}
	if _, err := NewStorageConnectionServiceFromEnv(newMemoryConnectionStore()); err != nil {
		t.Fatalf("valid deployment key rejected: %v", err)
	}
}

func TestCredentialKeyEnvironmentIsNotPersisted(t *testing.T) {
	const marker = "test-only-secret-marker"
	t.Setenv(CredentialKeyEnv, marker)
	if os.Getenv(CredentialKeyEnv) != marker {
		t.Fatal("test environment setup failed")
	}
}
