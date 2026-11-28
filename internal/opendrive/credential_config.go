package opendrive

import (
	"errors"
	"os"
)

const CredentialKeyEnv = "OPENDRIVE_CREDENTIAL_KEY"

var ErrCredentialKeyNotConfigured = errors.New("opendrive credential encryption key is not configured")

// NewStorageConnectionServiceFromEnv constructs the account service using a
// standard-base64 32-byte key supplied by deployment configuration.
func NewStorageConnectionServiceFromEnv(store StorageConnectionStore) (*StorageConnectionService, error) {
	encoded := os.Getenv(CredentialKeyEnv)
	if encoded == "" {
		return nil, ErrCredentialKeyNotConfigured
	}
	key, err := ParseCredentialKey(encoded)
	if err != nil {
		return nil, err
	}
	defer func() {
		for i := range key {
			key[i] = 0
		}
	}()
	cipher, err := NewCredentialCipher(key)
	if err != nil {
		return nil, err
	}
	if store == nil {
		return nil, ErrInvalidStorageConnectionInput
	}
	return NewStorageConnectionService(store, cipher), nil
}
