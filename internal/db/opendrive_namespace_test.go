package db

import (
	"errors"
	"testing"

	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"gorm.io/gorm"
)

func setupNamespaceTestDB(t *testing.T) {
	t.Helper()
	db = openTestDB(t, "od_")
	if err := db.AutoMigrate(&model.StorageConnection{}, &model.LogicalNode{}, &model.NodeReplica{}); err != nil {
		t.Fatal(err)
	}
}

func TestLogicalNamespaceOwnerAndParentScope(t *testing.T) {
	setupNamespaceTestDB(t)
	root := &model.LogicalNode{UserID: 1, Name: "Documents", Kind: model.LogicalNodeFolder}
	if err := CreateLogicalNode(root); err != nil { t.Fatal(err) }
	child := &model.LogicalNode{UserID: 1, ParentID: root.ID, Name: "notes.txt", Kind: model.LogicalNodeFile}
	if err := CreateLogicalNode(child); err != nil { t.Fatal(err) }
	if _, err := GetLogicalNodeForUser(2, child.ID); !errors.Is(err, gorm.ErrRecordNotFound) { t.Fatalf("cross-owner read: %v", err) }
	if _, err := ListLogicalChildren(2, root.ID); err != nil { t.Fatal(err) }
	children, err := ListLogicalChildren(1, root.ID)
	if err != nil || len(children) != 1 || children[0].ID != child.ID { t.Fatalf("children = %#v, err=%v", children, err) }
	if err := CreateLogicalNode(&model.LogicalNode{UserID: 2, ParentID: root.ID, Name: "intruder.txt", Kind: model.LogicalNodeFile}); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("foreign parent accepted: %v", err)
	}
}

func TestLogicalNamespaceRejectsDuplicateNamesAndNonEmptyFolderDelete(t *testing.T) {
	setupNamespaceTestDB(t)
	folder := &model.LogicalNode{UserID: 1, Name: "Archive", Kind: model.LogicalNodeFolder}
	if err := CreateLogicalNode(folder); err != nil { t.Fatal(err) }
	if err := CreateLogicalNode(&model.LogicalNode{UserID: 1, Name: "Archive", Kind: model.LogicalNodeFolder}); err == nil {
		t.Fatal("duplicate sibling name accepted")
	}
	if err := CreateLogicalNode(&model.LogicalNode{UserID: 1, ParentID: folder.ID, Name: "a.bin", Kind: model.LogicalNodeFile}); err != nil { t.Fatal(err) }
	if err := DeleteLogicalNodeForUser(1, folder.ID); err == nil { t.Fatal("non-empty folder deleted") }
	if err := DeleteLogicalNodeForUser(2, folder.ID); !errors.Is(err, gorm.ErrRecordNotFound) { t.Fatalf("cross-owner delete: %v", err) }
}

func TestReplicaRequiresSameOwnerNodeAndConnection(t *testing.T) {
	setupNamespaceTestDB(t)
	file := &model.LogicalNode{UserID: 7, Name: "movie.mkv", Kind: model.LogicalNodeFile}
	if err := CreateLogicalNode(file); err != nil { t.Fatal(err) }
	conn := &model.StorageConnection{UserID: 7, Provider: "webdav", Label: "home", CredentialCiphertext: "ciphertext"}
	if err := CreateStorageConnection(conn); err != nil { t.Fatal(err) }
	replica := &model.NodeReplica{UserID: 7, NodeID: file.ID, ConnectionID: conn.ID, RemotePath: "/movie.mkv", Size: 42, State: model.NodeReplicaReady}
	if err := CreateNodeReplica(replica); err != nil { t.Fatal(err) }
	got, err := ListNodeReplicasForUser(7, file.ID)
	if err != nil || len(got) != 1 || got[0].Size != 42 { t.Fatalf("replicas = %#v, err=%v", got, err) }
	if err := CreateNodeReplica(&model.NodeReplica{UserID: 8, NodeID: file.ID, ConnectionID: conn.ID}); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("cross-owner replica accepted: %v", err)
	}
}

func TestLogicalNodeValidation(t *testing.T) {
	for _, n := range []*model.LogicalNode{
		nil,
		{UserID: 1, Name: "../escape", Kind: model.LogicalNodeFile},
		{UserID: 1, Name: "folder", Kind: "unknown"},
		{UserID: 1, Name: "negative", Kind: model.LogicalNodeFile, Size: -1},
	} {
		if err := n.ValidateForCreate(); err == nil { t.Fatalf("invalid node accepted: %#v", n) }
	}
}
