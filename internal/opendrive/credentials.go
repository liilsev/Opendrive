package opendrive

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	// CredentialCiphertextVersion identifies the authenticated-encryption envelope.
	CredentialCiphertextVersion = "odc1:"
	credentialKeySize           = 32
	credentialAAD               = "opendrive/storage-credential/v1"
)

var (
	ErrInvalidCredentialKey        = errors.New("credential encryption key must be 32 bytes")
	ErrInvalidCredentialCiphertext = errors.New("invalid credential ciphertext")
)

// CredentialCipher encrypts provider credentials with AES-256-GCM.
// The key must be supplied by the operator from a secret manager or protected
// deployment configuration; this type deliberately has no built-in key.
type CredentialCipher struct {
	aead cipher.AEAD
}

// NewCredentialCipher constructs an AES-256-GCM credential cipher.
func NewCredentialCipher(key []byte) (*CredentialCipher, error) {
	if len(key) != credentialKeySize {
		return nil, ErrInvalidCredentialKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create credential cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("initialize credential cipher: %w", err)
	}
	return &CredentialCipher{aead: aead}, nil
}

// ParseCredentialKey decodes a standard-base64 encoded 32-byte key.
func ParseCredentialKey(encoded string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, fmt.Errorf("decode credential encryption key: %w", err)
	}
	if len(key) != credentialKeySize {
		return nil, ErrInvalidCredentialKey
	}
	return key, nil
}

// Encrypt returns a versioned, base64-encoded AES-GCM envelope.
// A fresh cryptographically random nonce is generated for every call.
func (c *CredentialCipher) Encrypt(plaintext []byte) (string, error) {
	if c == nil || c.aead == nil {
		return "", ErrInvalidCredentialCiphertext
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate credential nonce: %w", err)
	}
	sealed := c.aead.Seal(nil, nonce, plaintext, []byte(credentialAAD))
	envelope := append(nonce, sealed...)
	return CredentialCiphertextVersion + base64.StdEncoding.EncodeToString(envelope), nil
}

// Decrypt authenticates and decrypts a versioned credential envelope.
func (c *CredentialCipher) Decrypt(encoded string) ([]byte, error) {
	if c == nil || c.aead == nil || !strings.HasPrefix(encoded, CredentialCiphertextVersion) {
		return nil, ErrInvalidCredentialCiphertext
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, CredentialCiphertextVersion))
	if err != nil || len(raw) < c.aead.NonceSize()+c.aead.Overhead() {
		return nil, ErrInvalidCredentialCiphertext
	}
	nonce, ciphertext := raw[:c.aead.NonceSize()], raw[c.aead.NonceSize():]
	plaintext, err := c.aead.Open(nil, nonce, ciphertext, []byte(credentialAAD))
	if err != nil {
		return nil, ErrInvalidCredentialCiphertext
	}
	return plaintext, nil
}
