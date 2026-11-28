package db

import (
 "encoding/json"
 "strings"
 "testing"

 "github.com/OpenListTeam/OpenList/v4/internal/model"
 "gorm.io/gorm"
)

func TestStorageConnectionsAreScopedToOwner(t *testing.T) {
 db = openTestDB(t, "od_")
 if err := db.AutoMigrate(&model.StorageConnection{}); err != nil { t.Fatal(err) }
 c := &model.StorageConnection{UserID:10, Provider:"drive", Label:"personal", CredentialCiphertext:"enc:v1:ciphertext"}
 if err := CreateStorageConnection(c); err != nil { t.Fatal(err) }
 if _, err := GetStorageConnectionForUser(11,c.ID); err != gorm.ErrRecordNotFound { t.Fatalf("other owner read: %v",err) }
 if _, err := GetStorageConnectionForUser(10,c.ID); err != nil { t.Fatal(err) }
 if err := UpdateStorageConnectionStatus(11,c.ID,"healthy"); err != gorm.ErrRecordNotFound { t.Fatalf("other owner update: %v",err) }
 if err := DeleteStorageConnectionForUser(11,c.ID); err != gorm.ErrRecordNotFound { t.Fatalf("other owner delete: %v",err) }
 if _, err := GetStorageConnectionForUser(10,c.ID); err != nil { t.Fatalf("record changed: %v",err) }
}

func TestStorageConnectionValidationAndSecretRedaction(t *testing.T) {
 db = openTestDB(t,"od_")
 if err := db.AutoMigrate(&model.StorageConnection{}); err != nil { t.Fatal(err) }
 if err := CreateStorageConnection(&model.StorageConnection{UserID:1,Provider:"drive",Label:"missing"}); err == nil { t.Fatal("missing ciphertext accepted") }
 c := &model.StorageConnection{UserID:1,Provider:"drive",Label:"private",CredentialCiphertext:"secret-ciphertext"}
 if err := CreateStorageConnection(c); err != nil { t.Fatal(err) }
 b,err := json.Marshal(c); if err != nil { t.Fatal(err) }
 if strings.Contains(string(b),"secret-ciphertext") { t.Fatalf("ciphertext leaked: %s",b) }
}

func TestStorageConnectionUniqueLabelScope(t *testing.T) {
 db = openTestDB(t,"od_")
 if err := db.AutoMigrate(&model.StorageConnection{}); err != nil { t.Fatal(err) }
 for _, c := range []*model.StorageConnection{
  {UserID:1,Provider:"drive",Label:"main",CredentialCiphertext:"enc1"},
  {UserID:2,Provider:"drive",Label:"main",CredentialCiphertext:"enc2"},
  {UserID:1,Provider:"dropbox",Label:"main",CredentialCiphertext:"enc3"},
 } { if err := CreateStorageConnection(c); err != nil { t.Fatal(err) } }
 if err := CreateStorageConnection(&model.StorageConnection{UserID:1,Provider:"drive",Label:"main",CredentialCiphertext:"enc4"}); err == nil { t.Fatal("duplicate label accepted") }
}
