# Provider adapter boundary

Opendrive uses a registry of per-account provider adapters instead of creating
arbitrary driver instances from client-supplied provider names.

## Contract

- Each adapter has a stable provider ID, display name, authentication mode and
  declared capabilities.
- Each adapter opens an isolated upstream `internal/driver.Driver` instance
  from decrypted credentials.
- The registry rejects invalid and duplicate IDs, provides safe catalog
  metadata, and is safe for concurrent access.
- Capability declarations describe implemented adapter behavior; the presence
  of an upstream driver package alone does not make a provider available.

## Security requirements for adapters

Adapters must validate credential payloads, avoid logging secrets, own and
release their driver resources, and enforce network restrictions for any
user-supplied endpoint. WebDAV adapters must use the pinned endpoint dialer
described in `ENDPOINT_SECURITY.md`, reject unsafe redirects, and retain TLS
verification.

## Current status

This commit establishes the registry contract and tests only. No provider
adapter is registered by default yet, and it does not activate provider
connections or claim that any provider is production-ready. Provider-specific
adapters will be added and tested individually.
