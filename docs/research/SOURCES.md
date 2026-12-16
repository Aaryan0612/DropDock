# Research Sources

Research snapshot: 2026-12-06. Official documentation preferred. Agents must re-open and validate pages before selecting dependency versions; do not infer a feature exists from a stale blog post.

## Apple / macOS

- Apple File Provider overview: https://developer.apple.com/documentation/fileprovider — remote file-provider extension for apps and OS document access.
- Replicated File Provider extension: https://developer.apple.com/documentation/fileprovider/replicated-file-provider-extension — system-managed local replicas, enumeration and sync requirements.
- Apple Connect to Servers / SMB Finder workflow: https://support.apple.com/guide/mac-help/connect-to-a-computer-or-server-mchlp1140/mac — ordinary SMB share access.
- Keychain Services: https://developer.apple.com/documentation/security/keychain-services — credential and key storage.

## Tauri / Rust

- Tauri v2 architecture: https://v2.tauri.app/concept/architecture/ — OS WebView plus Rust application core.
- Tauri capabilities: https://v2.tauri.app/security/capabilities/ — scope IPC and plugin access.
- Tauri updater: https://v2.tauri.app/plugin/updater/ — package signatures and update handling.
- Tokio channels: https://docs.rs/tokio/latest/tokio/sync/mpsc/ — bounded channels for backpressure.
- Quinn QUIC implementation: https://docs.rs/quinn/latest/quinn/ — Rust QUIC implementation; candidate only.

## Compression / integrity

- Zstandard official project: https://github.com/facebook/zstd — codec implementation, levels and benchmark context.
- Zstandard format RFC 8878: https://www.rfc-editor.org/rfc/rfc8878 — frame format.
- LZ4 official project: https://github.com/lz4/lz4 — fast lossless compression library.
- BLAKE3 official implementation: https://github.com/BLAKE3-team/BLAKE3 — cryptographic hash with SIMD/parallel implementations and Rust crate.

## Network / storage

- Tailscale connection types: https://tailscale.com/docs/reference/connection-types — direct, peer relay and DERP paths.
- Tailscale encryption: https://tailscale.com/docs/concepts/tailscale-encryption — WireGuard data-plane encryption and relayed traffic behavior.
- Tailscale device connectivity: https://tailscale.com/docs/reference/device-connectivity — route and performance distinctions.
- Samba SMB configuration: https://www.samba.org/samba/docs/current/man-html/smb.conf.5.html — server configuration reference.
- Samba SMB encryption: https://www.samba.org/samba/docs/current/man-html/smb.conf.5.html#SERVER%20ENCRYPTION — verify server/client settings against current build and macOS support.
- SQLite WAL: https://www.sqlite.org/wal.html — WAL mode and durability considerations.
- systemd.exec sandboxing: https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html — service hardening directives.

## Security

- OWASP Path Traversal: https://owasp.org/www-community/attacks/Path_Traversal — canonical path and traversal risks.
- OWASP Zip Slip overview: https://security.snyk.io/research/zip-slip-vulnerability — archive extraction path traversal patterns.
- OWASP File Upload Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html — upload limits and validation.

## Existing products for evaluation

- LocalSend: https://localsend.org/ and https://github.com/localsend/localsend — local network AirDrop-like transfers; assess current remote capabilities rather than assuming.
- Syncthing: https://docs.syncthing.net/ — folder synchronization and versioning; not equivalent to explicit copy/move receipts or independent backup.
- rclone: https://rclone.org/ — CLI tool for many storage backends; optional interop/diagnostics.
- Nextcloud: https://nextcloud.com/ — larger self-hosted collaboration platform; deferred to avoid unnecessary HP server load.

## Research caveat

Benchmark numbers from algorithm vendor pages or other hardware are not predictions for the Ryzen 3 3250U, Apple M4, Toshiba HDD, current Wi-Fi AP, or college WAN. DropDock must benchmark representative data on target hardware and choose compression/transport based on end-to-end time. Official docs define capabilities and constraints; they do not certify our system.
