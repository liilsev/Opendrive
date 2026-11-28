# User-Owned Storage Connections — Foundation

This slice adds persistence for external storage accounts connected by individual Opendrive users.

The model stores owner ID, provider key, label, encrypted credential ciphertext, capability metadata, status, and health-check timestamp. A composite unique index scopes labels to each user/provider pair. CredentialCiphertext is excluded from JSON serialization.

The DB layer provides create, owner-scoped get/list, owner-scoped status update, and disconnect. Disconnect removes only Opendrive's record; it never deletes provider-side files.

## Credential protection

The `internal/opendrive` package now provides a versioned AES-256-GCM envelope for provider credentials. `StorageConnectionService` encrypts credentials before persistence and enforces owner-scoped reads/deletes. `NewStorageConnectionServiceFromEnv` loads a standard-base64 32-byte key from `OPENDRIVE_CREDENTIAL_KEY`; each encryption uses a fresh nonce and authenticated associated data. See [CREDENTIAL_ENCRYPTION.md](CREDENTIAL_ENCRYPTION.md).

The service does not provision or rotate keys, perform OAuth, or connect provider drivers. The key must be kept outside the repository and database, remain stable across restarts, and be backed up securely; loss of the key makes stored credentials unrecoverable. Generate a key with `openssl rand -base64 32` and configure it as a deployment secret.

## Security boundary and remaining work

This is not yet a complete OAuth/account-linking feature:
- Authenticate the user server-side, obtain the service from trusted deployment configuration, and derive UserID from authenticated identity, never request input.
- Decrypt credentials only inside trusted server-side provider adapters.
- OAuth, token refresh/revocation, key rotation, tenant-aware driver instantiation, quota polling, and API routes remain unimplemented.
- Never expose ciphertext or plaintext credentials in API responses, logs, or errors.
- Existing administrator-managed OpenList mounts remain unchanged.

## Authenticated API

The current API foundation exposes these endpoints under the configured API base path:

- `GET /api/opendrive/connections` — list the authenticated user's connected accounts (metadata only).
- `POST /api/opendrive/connections` — create a connection. JSON body: `{"provider":"webdav","label":"personal","credentials":{"endpoint":"https://example.invalid","username":"...","password":"..."}}`.
- `POST /api/opendrive/connections/disconnect` — disconnect using `{"id":123}`; this removes only Opendrive's connection record.

All three routes require a non-guest authenticated user. The owner ID is taken from OpenList's authenticated request context and is never accepted from the request body. Create requests are limited to 64 KiB. The encryption key must be configured before the endpoints can create or list account records. These endpoints persist credentials but do not yet authenticate against, refresh, or instantiate a provider driver; provider-specific validation and OAuth flows are the next integration layer.
