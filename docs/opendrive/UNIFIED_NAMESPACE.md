# Unified namespace and replicas

Opendrive separates the user's logical file tree from the physical objects stored by providers.

## Data model

- `LogicalNode` represents a file or folder in the user's Opendrive namespace. Root entries use parent ID `0`; sibling names are unique per user and parent.
- `NodeReplica` maps a logical file to one connected storage account. A logical file can have replicas on multiple accounts, but only one replica per account is currently allowed.
- `StorageConnection` remains the owner-scoped credential record. Replica creation checks that both the logical node and connection belong to the same user.

Provider IDs and paths are opaque metadata. They must not be interpreted as local filesystem paths.

## Persistence operations

The initial DB layer supports creating, listing, reading, and deleting namespace metadata with owner-scoped queries. Folder creation requires an existing folder parent. Non-empty folders cannot be deleted. Deleting a logical node removes only Opendrive's replica metadata; it does not delete remote provider objects.

Replica creation is restricted to file nodes and same-owner storage connections. This is metadata plumbing only: no provider API calls, upload, synchronization, rename, move, copy, or remote deletion are performed yet.

## Current limitations

- No HTTP file-manager endpoints or frontend integration yet.
- No transactional remote-operation workflow or reconciliation worker yet.
- No soft delete, recycle bin, cross-provider move, or directory subtree delete yet.
- A provider object may remain orphaned after its logical node is deleted; remote cleanup must be an explicit later workflow with provider-specific safety checks.
- Database constraints and ownership checks do not replace authorization at the HTTP boundary.
