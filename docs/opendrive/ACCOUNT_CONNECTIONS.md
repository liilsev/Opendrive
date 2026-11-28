# User-Owned Storage Connections — Foundation

This slice adds persistence for external storage accounts connected by individual Opendrive users.

The model stores owner ID, provider key, label, encrypted credential ciphertext, capability metadata, status, and health-check timestamp. A composite unique index scopes labels to each user/provider pair. CredentialCiphertext is excluded from JSON serialization.

The DB layer provides create, owner-scoped get/list, owner-scoped status update, and disconnect. Disconnect removes only Opendrive's record; it never deletes provider-side files.

## Security boundary and remaining work

This is not yet a complete OAuth/account-linking feature:
- Authenticate the user server-side and derive UserID from trusted identity, never request input.
- Encrypt credentials with authenticated encryption before calling CreateStorageConnection. This package does not implement encryption or key management.
- OAuth, token refresh/revocation, key rotation, tenant-aware driver instantiation, quota polling, and API routes remain unimplemented.
- Never expose ciphertext in API responses, logs, or errors.
- Existing administrator-managed OpenList mounts remain unchanged.
