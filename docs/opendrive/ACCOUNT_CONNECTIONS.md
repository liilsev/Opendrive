# User-Owned Storage Connections — Foundation

This slice adds persistence for external storage accounts connected by individual Opendrive users.

The model stores owner ID, provider key, label, encrypted credential ciphertext, capability metadata, status, and health-check timestamp. A composite unique index scopes labels to each user/provider pair. CredentialCiphertext is excluded from JSON serialization.

The DB layer provides create, owner-scoped get/list, owner-scoped status update, and disconnect. Disconnect removes only Opendrive's record; it never deletes provider-side files.

## Credential protection

The `internal/opendrive` package now provides a versioned AES-256-GCM envelope for provider credentials. Callers can decode a standard-base64 32-byte deployment key with `ParseCredentialKey`, construct a `CredentialCipher`, and encrypt credentials before persistence. Each encryption uses a fresh nonce and authenticated associated data. See [CREDENTIAL_ENCRYPTION.md](CREDENTIAL_ENCRYPTION.md).

This helper does not provision or rotate keys, perform OAuth, or automatically encrypt DB writes. The key must be kept outside the repository and database, and loss of the key makes stored credentials unrecoverable.

## Security boundary and remaining work

This is not yet a complete OAuth/account-linking feature:
- Authenticate the user server-side and derive UserID from trusted identity, never request input.
- Encrypt credentials before calling CreateStorageConnection; decrypt only inside trusted server-side provider adapters.
- OAuth, token refresh/revocation, key rotation, tenant-aware driver instantiation, quota polling, and API routes remain unimplemented.
- Never expose ciphertext or plaintext credentials in API responses, logs, or errors.
- Existing administrator-managed OpenList mounts remain unchanged.
