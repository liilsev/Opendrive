package model

import (
	"errors"
	"strings"
	"time"
)

const (
	LogicalNodeFile   = "file"
	LogicalNodeFolder = "folder"
)

// LogicalNode is an Opendrive-owned entry in the user's unified namespace.
// ParentID is zero for entries at the namespace root.
type LogicalNode struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"not null;uniqueIndex:idx_od_node_user_parent_name"`
	ParentID  uint      `json:"parent_id" gorm:"not null;default:0;uniqueIndex:idx_od_node_user_parent_name;index:idx_od_node_user_parent"`
	Name      string    `json:"name" gorm:"size:255;not null;uniqueIndex:idx_od_node_user_parent_name"`
	Kind      string    `json:"kind" gorm:"size:16;not null;index"`
	Size      int64     `json:"size" gorm:"not null;default:0"`
	MimeType  string    `json:"mime_type" gorm:"size:255"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (n *LogicalNode) ValidateForCreate() error {
	if n == nil || n.UserID == 0 || strings.TrimSpace(n.Name) == "" || len(n.Name) > 255 {
		return errors.New("invalid logical node")
	}
	if strings.ContainsAny(n.Name, "/\\\\") || n.Name == "." || n.Name == ".." {
		return errors.New("invalid logical node name")
	}
	if n.Kind != LogicalNodeFile && n.Kind != LogicalNodeFolder {
		return errors.New("invalid logical node kind")
	}
	if n.Size < 0 || (n.Kind == LogicalNodeFolder && n.Size != 0) {
		return errors.New("invalid logical node size")
	}
	return nil
}
