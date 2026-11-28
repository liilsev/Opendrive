package db

import (
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// CreateLogicalNode validates ownership of the parent before inserting a namespace entry.
func CreateLogicalNode(n *model.LogicalNode) error {
	if err := n.ValidateForCreate(); err != nil {
		return errors.WithStack(err)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if n.ParentID != 0 {
			var parent model.LogicalNode
			if err := tx.Where("id = ? AND user_id = ? AND kind = ?", n.ParentID, n.UserID, model.LogicalNodeFolder).First(&parent).Error; err != nil {
				return errors.WithStack(err)
			}
		}
		return errors.WithStack(tx.Create(n).Error)
	})
}

// GetLogicalNodeForUser never returns a node owned by another user.
func GetLogicalNodeForUser(userID, nodeID uint) (*model.LogicalNode, error) {
	if userID == 0 || nodeID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var n model.LogicalNode
	if err := db.Where("user_id = ? AND id = ?", userID, nodeID).First(&n).Error; err != nil {
		return nil, errors.WithStack(err)
	}
	return &n, nil
}

// ListLogicalChildren lists only direct children in the caller's namespace.
func ListLogicalChildren(userID, parentID uint) ([]model.LogicalNode, error) {
	if userID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var nodes []model.LogicalNode
	err := db.Where("user_id = ? AND parent_id = ?", userID, parentID).Order("kind ASC, name ASC, id ASC").Find(&nodes).Error
	return nodes, errors.WithStack(err)
}

// DeleteLogicalNodeForUser deletes a node and its replica metadata, never provider-side data.
func DeleteLogicalNodeForUser(userID, nodeID uint) error {
	if userID == 0 || nodeID == 0 {
		return gorm.ErrRecordNotFound
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var n model.LogicalNode
		if err := tx.Where("user_id = ? AND id = ?", userID, nodeID).First(&n).Error; err != nil {
			return errors.WithStack(err)
		}
		if n.Kind == model.LogicalNodeFolder {
			var count int64
			if err := tx.Model(&model.LogicalNode{}).Where("user_id = ? AND parent_id = ?", userID, nodeID).Count(&count).Error; err != nil {
				return errors.WithStack(err)
			}
			if count != 0 {
				return errors.New("folder is not empty")
			}
		}
		if err := tx.Where("user_id = ? AND node_id = ?", userID, nodeID).Delete(&model.NodeReplica{}).Error; err != nil {
			return errors.WithStack(err)
		}
		return errors.WithStack(tx.Delete(&n).Error)
	})
}

// CreateNodeReplica requires both the logical node and connected account to belong to the same user.
func CreateNodeReplica(r *model.NodeReplica) error {
	if err := r.ValidateForCreate(); err != nil {
		return errors.WithStack(err)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var node model.LogicalNode
		if err := tx.Where("id = ? AND user_id = ? AND kind = ?", r.NodeID, r.UserID, model.LogicalNodeFile).First(&node).Error; err != nil {
			return errors.WithStack(err)
		}
		var connection model.StorageConnection
		if err := tx.Where("id = ? AND user_id = ?", r.ConnectionID, r.UserID).First(&connection).Error; err != nil {
			return errors.WithStack(err)
		}
		return errors.WithStack(tx.Create(r).Error)
	})
}

// ListNodeReplicasForUser returns replica metadata only for a node owned by the caller.
func ListNodeReplicasForUser(userID, nodeID uint) ([]model.NodeReplica, error) {
	if userID == 0 || nodeID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var node model.LogicalNode
	if err := db.Where("id = ? AND user_id = ?", nodeID, userID).First(&node).Error; err != nil {
		return nil, errors.WithStack(err)
	}
	var replicas []model.NodeReplica
	err := db.Where("user_id = ? AND node_id = ?", userID, nodeID).Order("id ASC").Find(&replicas).Error
	return replicas, errors.WithStack(err)
}
