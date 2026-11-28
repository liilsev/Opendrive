# Opendrive Provider Support Inventory

This inventory is based on the driver directories present in this repository's `drivers/` tree and the upstream README feature list. A directory means code exists; it does **not** prove that every operation, account type, region, or current API flow works. Capabilities must be tested per driver before being advertised.

## Drivers present in the repository

| Provider / protocol | Repository driver | Inventory status |
|---|---|---|
| Local filesystem | `local` | Driver present |
| Google Drive | `google_drive` | Driver present |
| OneDrive | `onedrive`, `onedrive_app`, `onedrive_sharelink` | Driver variants present |
| Dropbox | `dropbox` | Driver present |
| MEGA | `mega` | Driver present |
| Proton Drive | `proton_drive` | Driver present |
| MediaFire | `mediafire` | Driver present |
| Yandex Disk | `yandex_disk` | Driver present |
| TeraBox | `terabox` | Driver present |
| 123Pan | `123`, `123_link`, `123_open`, `123_share` | Driver variants present |
| 115 | `115`, `115_open`, `115_share` | Driver variants present |
| Baidu Netdisk | `baidu_netdisk` | Driver present |
| Baidu Photos | `baidu_photo` | Driver present |
| Quark / UC | `quark_open`, `quark_uc`, `quark_uc_tv` | Driver variants present |
| Weiyun | `weiyun` | Driver present |
| 139 / China Mobile | `139` | Driver present |
| 189 / Tianyi | `189`, `189_tv`, `189pc` | Driver variants present |
| Aliyun Drive | `aliyundrive`, `aliyundrive_open`, `aliyundrive_share` | Driver variants present |
| PikPak | `pikpak`, `pikpak_share` | Driver variants present |
| S3-compatible | `s3` | Driver present |
| Azure Blob | `azure_blob` | Driver present |
| WebDAV | `webdav` | Driver present |
| FTP / SFTP | `ftp`, `sftp` | Driver present |
| SMB | `smb` | Driver present |
| Seafile | `seafile` | Driver present |
| GitHub / Releases | `github`, `github_releases` | Driver variants present |
| IPFS HTTP API | `ipfs_api` | Driver present |
| Cloudreve | `cloudreve`, `cloudreve_v4` | Driver variants present |
| Kodbox | `kodbox` | Driver present |
| Teldrive | `teldrive` | Driver present |
| Teambition | `teambition` | Driver present |
| FeijiPan | `feijipan` | Not found in current driver directory; README wording may refer to another name — verify |
| TeleBox / LinkBox | — | Not found in current driver directory; custom integration requires API/auth investigation |
| Google Photos | `google_photo` | Driver present |
| OpenList remote | `openlist`, `openlist_share` | Driver variants present |

## Required capability audit

Before an integration is marked production-ready, test and record these independently:

- Authentication method, token refresh, account linking, disconnect/revoke.
- List, stat, read/download, HTTP Range/seek, upload, multipart/resume.
- Create folder, rename, move, copy, delete, trash/restore.
- Provider-side copy and cross-account limitations.
- Share creation and revocation (if supported).
- Multiple accounts and account isolation.
- Quota/used-space reporting and whether values are authoritative.
- API rate limits, bandwidth throttles, file-size limits, expiry rules.
- Regional availability, geo/IP restrictions, MFA/CAPTCHA, and terms of service.

## Status vocabulary

- **Driver present:** code directory exists; no blanket operational guarantee.
- **Tested:** named tests or integration checks passed against a real or supported test environment.
- **Limited:** only a subset of operations is supported.
- **Experimental:** API behavior, auth, or stability is uncertain.
- **Unavailable:** no usable adapter exists.

Do not display a provider as fully supported solely because its directory exists. Generate the product's provider picker and capability labels from audited metadata, not from this document's directory list.
