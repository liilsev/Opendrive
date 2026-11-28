# Opendrive Implementation Roadmap

This roadmap turns the Universal Cloud product decisions into incremental, reviewable engineering work. It deliberately preserves the existing OpenList engine and formats.

## Phase 0 — Baseline and safe fork (current)
- [x] Create isolated `universal-cloud` development branch.
- [x] Inspect repository instructions, module, README, and driver inventory.
- [x] Document product architecture, security invariants, provider inventory, and delivery sequence.
- [ ] Run upstream test/build workflow in a supported Go environment and record baseline results.
- [x] Add the Opendrive routing package to the existing Go unit-test workflow.
- [ ] Establish CI status for the fork without weakening upstream checks.

## Phase 1 — Tenant-safe account foundation
- [x] Add user-owned storage connection model with provider/label uniqueness scoped to each user.
- [x] Add owner-scoped connection create/read/list/status-update/disconnect DB operations and migration.
- [x] Add a versioned AES-256-GCM credential envelope with key parsing and tamper/wrong-key tests.
- [ ] Provision and manage the encryption key through deployment secrets; define rotation and recovery procedures.
- [ ] Define authenticated account-linking lifecycle and OAuth/token refresh/revocation.
- [ ] Ensure credentials are encrypted before persistence and never returned by API responses.
- [ ] Add connection health and capability metadata from real provider observations.
- [x] Add DB tests proving users cannot read, update, or disconnect another user's connection.
- Keep existing administrator-configured OpenList mounts working.

## Phase 2 — Unified namespace
- Define stable logical folder/file IDs independent of provider paths.
- Store physical object mappings separately from logical names and parent IDs.
- Support virtual aggregation first; preserve original provider objects.
- Implement create, rename, move, copy, delete, favorites, recents, and search against the logical namespace.
- Add migration/backfill strategy before changing existing database schemas.

## Phase 3 — Upload and import routing
- [x] Implement a standalone, deterministic upload destination planner with capacity, health, enabled-state, upload-capability, and explicit-preference checks.
- [x] Add unit tests for routing eligibility and destination selection.
- [ ] Integrate the planner after tenant-safe connected-account ownership and trusted quota observations exist.
- Let users choose a destination folder and create nested folders during upload.
- Support device upload, URL import, and import from another connected storage.
- Route automatically only among eligible connections with sufficient verified capacity and required capabilities.
- Make user-selected destinations override automatic routing.
- Persist task state, retries, cancellation, and resumability.

## Phase 4 — Stable download and public sharing
- Issue Opendrive-owned stable file URLs; resolve provider locations server-side.
- Stream without staging complete files; implement and test HTTP Range and resume.
- Add share links with optional password and expiry, revocation, and audit.
- Default share links to no expiry and no download-count cap, with configurable owner restrictions.
- Enforce rate/bandwidth controls and explain that unlimited count is not unlimited traffic.

## Phase 5 — Copy, move, mirror, and sync
- Prefer provider-side copy where available.
- Otherwise stream through a bounded transfer worker.
- Add scheduled mirroring only after durable task queue, conflict policy, checksum strategy, and cleanup semantics exist.
- Never delete the source until destination verification succeeds for a move.
- Surface partial failures and avoid claiming atomicity across providers.

## Phase 6 — Web/PWA and Android
- Deliver unified file manager UI: files, folders, connected accounts, upload/import, search, favorites, recents, shares, settings.
- Keep media preview/player as a capability within the file manager, not the product's main identity.
- Add PWA installability and responsive layouts.
- Package the same client for Android when stable; use native Android transfer services for reliable long-running background transfers.

## Phase 7 — Provider expansion and reliability
- Audit existing drivers using the capability checklist in `PROVIDER_SUPPORT.md`.
- Prioritize providers based on official API access, user demand, reliability, and lawful terms.
- Investigate TeleBox/LinkBox only after locating a documented or reverse-engineered API with acceptable legal and security posture.
- Add providers behind conformance tests and clear capability flags.

## Non-goals and constraints
- No provider account creation or quota evasion.
- No promise of infinite storage, bandwidth, uptime, or free hosting.
- No exposing raw provider URLs in public links.
- No rewrite of existing storage drivers merely to rename the product.
- No destructive cross-provider move without destination verification.
- Maintain AGPL-3.0 compliance and upstream attribution.



### Remote endpoint hardening

- [x] Validate user-supplied HTTP(S) endpoints and reject private/special-use destinations.
- [x] Pin outbound connections to validated DNS answers and bind the dialer to the validated hostname and port.
- [x] Provide a bounded HTTP client with TLS verification, no ambient proxy, and redirects disabled.
- [ ] Integrate the pinned client into a dedicated per-user WebDAV adapter and test against a controlled WebDAV server.

### Unified namespace foundation

- [x] Add owner-scoped logical file/folder metadata and provider replica mappings.
- [x] Add persistence operations with same-owner validation for parent folders and connected accounts.
- [ ] Add safe rename/move/copy semantics and subtree operations.
- [ ] Connect logical namespace operations to real provider adapters and transfer workers.
- [ ] Add authenticated file-manager API and frontend integration.
