package opendrive

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/model"
)

type memoryConnectionStore struct {
	nextID uint
	items map[uint]model.StorageConnection
}

func newMemoryConnectionStore() *memoryConnectionStore {
	return &memoryConnectionStore{nextID: 1, items: make(map[uint]model.StorageConnection)}
}
func (m *memoryConnectionStore) Create(c *model.StorageConnection) error {
	for _, existing := range m.items {
		if existing.UserID == c.UserID && existing.Provider == c.Provider && existing.Label == c.Label {
			return errors.New("duplicate connection")
		}
	}
	c.ID = m.nextID
	m.nextID++
	c.CreatedAt = time.Now()
	c.UpdatedAt = c.CreatedAt
	m.items[c.ID] = *c
	return nil
}
func (m *memoryConnectionStore) GetForUser(userID, id uint) (*model.StorageConnection, error) {
	c, ok := m.items[id]
	if !ok || c.UserID != userID {
		return nil, errors.New("not found")
	}
	return &c, nil
}
func (m *memoryConnectionStore) ListForUser(userID uint) ([]model.StorageConnection, error) {
	var result []model.StorageConnection
	for _, c := range m.items {
		if c.UserID == userID {
			result = append(result, c)
		}
	}
	return result, nil
}
func (m *memoryConnectionStore) DeleteForUser(userID, id uint) error {
	c, ok := m.items[id]
	if !ok || c.UserID != userID {
		return errors.New("not found")
	}
	delete(m.items, id)
	return nil
}

func newTestConnectionService(t *testing.T) (*StorageConnectionService, *memoryConnectionStore) {
	t.Helper()
	cipher, err := NewCredentialCipher(bytes.Repeat([]byte{0x37}, credentialKeySize))
	if err != nil { t.Fatal(err) }
	store := newMemoryConnectionStore()
	return NewStorageConnectionService(store, cipher), store
}

func TestConnectionServiceEncryptsBeforePersistence(t *testing.T) {
	service, store := newTestConnectionService(t)
	secret := []byte("refresh-token-secret")
	created, err := service.Create(7, StorageConnectionInput{
		Provider: "webdav", Label: "personal", Credentials: secret,
	})
	if err != nil { t.Fatal(err) }
	persisted := store.items[created.ID]
	if persisted.CredentialCiphertext == "" { t.Fatal("no ciphertext persisted") }
	if bytes.Contains([]byte(persisted.CredentialCiphertext), secret) { t.Fatal("plaintext credential persisted") }
	if got, err := service.Credentials(7, created.ID); err != nil || !bytes.Equal(got, secret) {
		t.Fatalf("credentials = %q, err = %v", got, err)
	}
}

func TestConnectionServiceNeverReturnsCredentialsInSummary(t *testing.T) {
	service, _ := newTestConnectionService(t)
	created, err := service.Create(7, StorageConnectionInput{
		Provider: "webdav", Label: "personal", Credentials: []byte("secret"),
	})
	if err != nil { t.Fatal(err) }
	if created.ID == 0 || created.Provider != "webdav" { t.Fatalf("unexpected summary: %+v", created) }
	// The summary has no credential or ciphertext field by construction.
	listed, err := service.List(7)
	if err != nil { t.Fatal(err) }
	if len(listed) != 1 || listed[0].ID != created.ID { t.Fatalf("unexpected list: %+v", listed) }
}

func TestConnectionServiceEnforcesOwnerScope(t *testing.T) {
	service, _ := newTestConnectionService(t)
	created, err := service.Create(7, StorageConnectionInput{
		Provider: "webdav", Label: "personal", Credentials: []byte("secret"),
	})
	if err != nil { t.Fatal(err) }
	if _, err := service.Credentials(8, created.ID); err == nil { t.Fatal("another user read credentials") }
	if err := service.Disconnect(8, created.ID); err == nil { t.Fatal("another user disconnected account") }
	if _, err := service.Credentials(7, created.ID); err != nil { t.Fatalf("owner lost connection: %v", err) }
}

func TestConnectionServiceValidatesInputs(t *testing.T) {
	service, _ := newTestConnectionService(t)
	for _, tc := range []StorageConnectionInput{
		{Provider: "webdav", Label: "empty-secret"},
		{Provider: "", Label: "missing-provider", Credentials: []byte("secret")},
	} {
		if _, err := service.Create(7, tc); err == nil { t.Fatalf("accepted invalid input: %+v", tc) }
	}
	if _, err := service.List(0); err == nil { t.Fatal("accepted zero user ID") }
}
