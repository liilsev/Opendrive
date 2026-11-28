# Opendrive — Universal Cloud

Opendrive is a unified cloud file-management experience built on this OpenList-derived repository. It connects storage accounts that users own, presents files through one logical namespace, and routes uploads and transfers across eligible connected storage.

## What we are building

- One account and one folder tree across connected storage providers.
- Bring Your Own Storage: connect accounts the user owns or is authorized to use.
- Virtual aggregation by default; explicit copy, move, and mirroring when requested.
- Smart upload destination selection based on verified free capacity and provider capabilities.
- Device upload, direct URL import, and cloud-to-cloud import.
- Stable Opendrive download and share URLs that conceal provider-specific source URLs.
- Public browser/app sharing without recipient login, with optional password and expiry; default no expiry and no per-link download-count cap.
- File management, search, favorites, recents, previews, and media playback as one part of a broader file manager.
- Responsive web/PWA first, with Android packaging and native background-transfer support as a later stage.

## Important reality

Opendrive does not create storage capacity. Available capacity, API access, transfer speeds, quotas, and account eligibility are controlled by each provider. Free hosting cannot guarantee unlimited bandwidth or permanent uptime. Multiple accounts may be connected only where the provider's rules and the driver allow it.

## Current engineering state

This branch is an architecture and planning foundation on top of the existing OpenList engine. The existing repository contains numerous storage drivers and file-management features; their presence does not mean every operation has been independently verified for production use.

See:
- [Architecture](docs/opendrive/ARCHITECTURE.md)
- [Provider support inventory](docs/opendrive/PROVIDER_SUPPORT.md)
- [Implementation roadmap](docs/opendrive/ROADMAP.md)

## Upstream and license

This project is derived from OpenList. Preserve upstream notices and comply with AGPL-3.0, including applicable source and network-use obligations. Do not represent Opendrive as an official OpenList Team product.
