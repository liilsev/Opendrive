package model

import (
	"errors"
	"strings"
	"time"
)

const (
	NodeReplicaPending = "pending"
	NodeReplicaReady   = "ready"
	NodeReplicaError   = "error"
)

// NodeReplica maps one logical file to its physical object on a connected provider.
// Provider identifiers and paths are opaque and must never be treated as local paths.
type NodeReplica struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	UserID       uint      `json:"user_id" gorm:"not null;index:idx_od_replica_owner_node,priority:1;uniqueIndex:idx_od_replica_node_connection,priority:1"`
	NodeID       uint      `json:"node_id" gorm:"not null;index:idx_od_replica_owner_node,priority:2;uniqueIndex:idx_od_replica_node_connection,priority:2"`
	ConnectionID uint      `json:"connection_id" gorm:"not null;uniqueIndex:idx_od_replica_node_connection,priority:3;index"`
	RemoteID     string    `json:"remote_id" gorm:"type:text"`
	RemotePath   string    `json:"remote_path" gorm:"type:text"`
	Size         int64     `json:"size" gorm:"not null;default:0"`
	ETag         string    `json:"etag" gorm:"size:512"`
	Checksum     string    `json:"checksum" gorm:"size:256"`
	State        string    `json:"state" gorm:"size:24;not null;default:pending;index"`
	LastSyncedAt *time.Time `json:"last_synced_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (r *NodeReplica) ValidateForCreate() error {
	if r == nil || r.UserID == 0 || r.NodeID == 0 || r.ConnectionID == 0 || r.Size < 0 {
		return errors.New("invalid node replica")
	}
	if r.State == "" {
		r.State = NodeReplicaPending
	}
	switch r.State {
	case NodeReplicaPending, NodeReplicaReady, NodeReplicaError:
	default:
		return errors.New("invalid node replica state")
	}
	if strings.IndexByte(r.RemoteID, 0) >= 0 || strings.IndexByte(r.RemotePath, 0) >= 0 {
		return errors.New("invalid remote object reference")
	}
	return nil
}
