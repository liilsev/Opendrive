package db

import (
 "github.com/OpenListTeam/OpenList/v4/internal/model"
 "github.com/pkg/errors"
 "gorm.io/gorm"
)

// CreateStorageConnection persists an already-encrypted user-owned connection.
func CreateStorageConnection(c *model.StorageConnection) error {
 if err := c.ValidateForCreate(); err != nil { return errors.WithStack(err) }
 return errors.WithStack(db.Create(c).Error)
}

func GetStorageConnectionForUser(userID, connectionID uint) (*model.StorageConnection, error) {
 if userID == 0 || connectionID == 0 { return nil, gorm.ErrRecordNotFound }
 var c model.StorageConnection
 if err := db.Where("user_id = ? AND id = ?", userID, connectionID).First(&c).Error; err != nil { return nil, errors.WithStack(err) }
 return &c, nil
}

func ListStorageConnectionsForUser(userID uint) ([]model.StorageConnection, error) {
 if userID == 0 { return nil, gorm.ErrRecordNotFound }
 var cs []model.StorageConnection
 err := db.Where("user_id = ?", userID).Order("id ASC").Find(&cs).Error
 return cs, errors.WithStack(err)
}

func UpdateStorageConnectionStatus(userID, connectionID uint, status string) error {
 if userID == 0 || connectionID == 0 || status == "" { return gorm.ErrRecordNotFound }
 res := db.Model(&model.StorageConnection{}).Where("user_id = ? AND id = ?", userID, connectionID).Update("status", status)
 if res.Error != nil { return errors.WithStack(res.Error) }
 if res.RowsAffected == 0 { return gorm.ErrRecordNotFound }
 return nil
}

// Disconnect removes only Opendrive's link; it never deletes provider-side files.
func DeleteStorageConnectionForUser(userID, connectionID uint) error {
 if userID == 0 || connectionID == 0 { return gorm.ErrRecordNotFound }
 res := db.Where("user_id = ? AND id = ?", userID, connectionID).Delete(&model.StorageConnection{})
 if res.Error != nil { return errors.WithStack(res.Error) }
 if res.RowsAffected == 0 { return gorm.ErrRecordNotFound }
 return nil
}
