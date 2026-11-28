# User-supplied remote endpoint security

Opendrive must treat every endpoint supplied by a user as an untrusted network
destination. This includes WebDAV servers and future URL-import or callback
features.

## Current implementation

`internal/opendrive/endpoint_security.go` provides a reusable validation
boundary:

- Only HTTP and HTTPS URLs are accepted.
- URL user-info and fragments are rejected.
- localhost names and non-global IP addresses are rejected.
- DNS is resolved during validation; empty answers, lookup failures, and any
  mixed public/private answer set fail closed.
- The validated result retains the resolved public IPs. Its `DialContext`
  connects only to those checked IPs while the request URL keeps the original
  hostname for TLS SNI and certificate validation. This prevents a second DNS
  lookup from silently changing the destination. The dialer also checks that each
  request uses the exact validated hostname and port, preventing callers from
  reusing a pinned endpoint object with a different Host/SNI value.
- `NewPinnedHTTPClient` builds a bounded-time HTTP client around that pinned
  dialer, disables ambient proxy use, keeps TLS verification enabled, and
  refuses automatic redirects so each redirect can be validated separately.

## Required integration rules

This helper is a security primitive, not a claim that arbitrary WebDAV
connections are already protected. Before enabling a user-supplied endpoint:

1. Validate the endpoint immediately before creating the provider client.
2. Install the returned `DialContext` on that client's HTTP transport; do not
   use a transport that resolves the hostname independently.
3. Disable automatic redirects, or validate every redirect target and build a
   newly pinned transport for it. Never forward authorization headers across
   origins.
4. Keep TLS certificate verification enabled. Do not expose
   `InsecureSkipVerify` to end users.
5. Apply request deadlines, response-size limits, and per-account concurrency
   limits.
6. Do not log credentials, authorization headers, or full URLs containing
   sensitive query parameters.

The existing administrator-configured OpenList WebDAV driver is intentionally
not changed by this helper. It retains its existing behavior for compatibility;
Opendrive must use a dedicated, hardened per-user adapter before connecting
untrusted user-supplied endpoints.

## Scope

The validator is designed for public internet endpoints. Private-network
WebDAV targets are intentionally unsupported in the hosted Opendrive service.
A future self-hosted deployment may add an explicit administrator-controlled
allowlist, never a user-controlled bypass.

## WebDAV client injection boundary

`pkg/gowebdav.Client.SetHTTPClient` now allows a caller to install the complete
HTTP client produced by `NewPinnedHTTPClient`, preserving its pinned transport,
timeout, and no-redirect policy as one unit. The upstream WebDAV driver does
not use this injection point and remains unchanged. This is an integration
prerequisite only; a dedicated per-user adapter, request-context propagation,
redirect handling, and controlled-server conformance tests are still required
before user-supplied WebDAV endpoints can be enabled.
