# Opendrive — Universal Cloud Architecture

Opendrive is the product layer built on this OpenList codebase. It presents one user-facing cloud namespace over storage accounts that users explicitly connect and authorize. Provider accounts remain user-owned; Opendrive does not create provider accounts or promise storage capacity that it does not control.

## Product invariants

1. **One namespace:** users browse one folder tree, independent of which provider stores each object.
2. **Bring your own storage:** users connect accounts they own or are authorized to administer. Multiple accounts are supported only where provider terms and the driver permit them.
3. **Provider abstraction:** provider IDs, credentials, and source URLs are backend implementation details and must not appear in ordinary public links or UI.
4. **No silent data movement:** virtual aggregation is the default. Copy, move, and mirroring are explicit operations with visible source, destination, progress, and failure state.
5. **Preserve upstream:** retain OpenList's storage drivers, filesystem, preview, WebDAV, sharing, and transfer capabilities where suitable. Add Opendrive behavior in isolated packages rather than replacing upstream internals wholesale.
6. **Honest limits:** provider quotas, API limits, geographic restrictions, hosting limits, and bandwidth costs remain real. A free deployment cannot promise unlimited storage, bandwidth, uptime, or background jobs.

## Target logical architecture

- **Client:** responsive web/PWA first; Android packaging can follow using a shared web client and a native transfer bridge where reliable background transfers are required.
- **Identity and account layer:** one Opendrive user identity, sessions, roles, and explicit consent for connecting provider accounts.
- **Storage connection registry:** records provider type, user-owned connection identity, capabilities, health, quota observations, and secret references. Secrets must be encrypted at rest and never returned to clients.
- **Namespace/catalog:** stable Opendrive folder and file IDs, parent relationships, display names, metadata, and mappings to one or more physical provider objects. The namespace is not a mirror of any single provider's directory tree.
- **Provider adapters:** use existing OpenList drivers where their operations satisfy the required contract. Add adapters only after documenting auth method, API availability, operations, rate limits, and regional constraints.
- **Routing policy:** chooses an eligible connected destination based on available capacity, supported operation, user preference, health, and policy. Never infer capacity from advertised plan size alone.
- **Transfer engine:** durable task records, resumable multipart transfers when supported, bounded concurrency, retry/backoff, cancellation, checksums where available, and explicit copy/move semantics. Prefer provider-side copy when both drivers support it.
- **Download gateway:** stable Opendrive URLs, authentication or share-token authorization, HTTP Range support, streaming, cache policy, and rate/bandwidth controls. Resolve provider objects server-side; do not expose source URLs in normal responses.
- **Sharing:** random high-entropy tokens stored hashed, optional password hash and expiry, revocation, optional access audit. Default policy requested for Opendrive: no expiry and no download-count cap unless the owner sets one. This does not bypass bandwidth or provider limits.

## Existing foundation

The upstream-derived repository already contains a large Go backend, a driver registry, filesystem operations, database models, sharing, WebDAV, previews, and transfer-related code. The README lists many existing provider integrations. Opendrive should reuse and test these capabilities instead of duplicating them.

The current backend uses Go and GORM with SQLite/MySQL/PostgreSQL drivers in its module dependencies. The exact deployment database and production configuration must be chosen and documented before a public multi-user service is exposed.

## Security requirements

- Keep provider credentials server-side; encrypt secrets with a deployment-managed key and support key rotation.
- Enforce tenant/user ownership on every namespace, connection, transfer, and share operation.
- Do not trust client-supplied provider IDs, object paths, or share permissions.
- Use opaque stable public IDs; validate path traversal and provider path normalization.
- Apply CSRF protection to cookie-authenticated state-changing routes, strict CORS, secure cookies, and rate limits.
- Avoid logging credentials, authorization headers, signed URLs, or share passwords.
- Make public share tokens revocable; use constant-time token verification where applicable.
- Treat provider redirects and imported URLs as SSRF-sensitive. Restrict private, loopback, link-local, and metadata-service destinations; revalidate redirects and DNS resolutions.
- Audit destructive operations and require clear confirmation for cross-provider move/delete.
- Preserve AGPL-3.0 notices and comply with source/network-use obligations for this OpenList-derived codebase.

## Delivery strategy

Build in vertical slices: inventory and tests; identity/connection ownership; namespace mapping; upload routing; stable gateway; public sharing; transfer/mirroring; web client; Android shell. Each slice must have tests and must not break existing OpenList behavior.
