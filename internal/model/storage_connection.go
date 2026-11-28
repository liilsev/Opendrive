package model

import "time"

// StorageConnection is a user-owned link to an external storage account.
// CredentialCiphertext must contain authenticated-encryption ciphertext only.
type StorageConnection struct {
 ID uint `json:"id" gorm:"primaryKey"`
 UserID uint `json:"user_id" gorm:"not null;uniqueIndex:idx_user_provider_label"`
 Provider string `json:"provider" gorm:"size:64;not null;uniqueIndex:idx_user_provider_label"`
 Label string `json:"label" gorm:"size:120;not null;uniqueIndex:idx_user_provider_label"`
 CredentialCiphertext string `json:"-" gorm:"type:text;not null"`
 CapabilitiesJSON string `json:"capabilities_json" gorm:"type:text"`
 Status string `json:"status" gorm:"size:24;not null;default:pending"`
 LastCheckedAt *time.Time `json:"last_checked_at"`
 CreatedAt time.Time `json:"created_at"`
 UpdatedAt time.Time `json:"updated_at"`
}

func (c *StorageConnection) ValidateForCreate() error {
 if c == nil || c.UserID == 0 || c.Provider == "" || c.Label == "" || c.CredentialCiphertext == "" {
  return ErrInvalidStorageConnection
 }
 if c.Status == "" { c.Status = "pending" }
 return nil
}
