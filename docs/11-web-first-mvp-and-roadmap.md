# Web-first MVP and delivery roadmap

**Version:** 1.0.0  
**Status:** Accepted for v0.1 via `ADR-009` (2026-12-16)  
**Updated:** 2026-12-16

## 1. Recommendation

Build the first useful DropDock as a lightweight web application served by the HP. The MacBook Air M4 and Windows desktop use a browser to access it. This is the shortest path to a working storage product for the user's actual setup.

The current project pack contains documentation/specifications only; no DropDock application source code or prototype is included. Do not claim routes, UI, authentication, storage guards or transfer behavior already exist. During DD-001/DD-023, inspect the actual IDE workspace and available toolchains, compare a lightweight Go service with the earlier Rust/Tauri proposal (and any justified alternative), then record a recommendation. Do not scaffold until the product owner explicitly accepts ADR-009.

## 2. MVP user outcome

From the Mac browser, the owner can securely connect to the HP, see the correct storage volume and its available capacity, browse folders, create a folder, upload files/folders, download files and understand whether each operation succeeded. The same service can be opened from a Windows browser.

The existing Samba share remains available for ordinary Finder/Explorer file access. DropDock Transfer Mode is the managed, observable path.

## 3. MVP feature boundary

### Include in v0.1

1. One owner / one trusted tailnet; no multi-user collaboration.
2. HP-side service restricted to an explicitly configured storage root.
3. Fail-closed validation of the expected `/srv/storage` mount, filesystem and volume identity before storage writes.
4. Authenticated browser session with secure cookie handling, CSRF/origin protection, rate limits and no wildcard CORS.
5. Storage overview: online/unavailable, total/free bytes and storage validation state.
6. Browse directories and regular files; block symlinks and special files unless a later security-reviewed requirement says otherwise.
7. Create folders.
8. Upload file and folder selections with honest byte progress; never overwrite an existing item by default.
9. Download regular files.
10. A small activity list with backend-sourced outcome, size, time and error. Do not display fake speed or ETA.
11. Safe local development mode using a temporary test directory and loopback-only binding.
12. Browser compatibility tests on macOS Safari and Windows Chrome/Edge.

### Defer until the simple path is reliable

- Resumable/chunked transfers and durable job recovery.
- Small-file bundling and adaptive Zstd/LZ4 compression.
- Full BLAKE3 manifest and commit receipts (select and version the digest before implementation; see migration note below).
- Multi-device pairing UI, native desktop clients and Apple File Provider.
- Sync, version history, deletion, Move, conflict replacement and automatic backup.
- Process explorer, remote service management and arbitrary OS operations.
- Public website hosting and container orchestration.

No deletion or Move operation should exist in v0.1. Copy-only is deliberate until the end-to-end data path is independently reviewed.

## 4. Recommended implementation shape

- **Server:** lightweight HTTP service on HP Linux, running unprivileged. Go is a candidate, not a selected or implemented stack; confirm the choice during architecture review and obtain explicit approval before scaffolding.
- **Web UI:** responsive, accessible browser UI served by the HP. Choose the frontend approach during architecture review; do not assume an existing UI.
- **Client:** Safari on Mac first; Chrome/Edge on Windows as a second browser validation target. No native installation required for v0.1.
- **Storage:** `/srv/storage` only for user files; app state/database/config/logs stay on the NVMe.
- **Transport:** local development on loopback. For remote private access, the recommended deployment is Tailscale Serve proxying to a loopback-only service, if supported by the installed Tailscale version and after human review. No Funnel, public listener, public SMB or router port forwarding.
- **Drive access:** keep existing Samba SMB3 unchanged. DropDock must not modify the Samba configuration automatically.

## 5. Transfer safety baseline

- Stream request bodies to disk; never buffer an entire large file or directory tree in RAM.
- Stage incomplete data on the same filesystem as its final destination.
- Verify length and digest before commit.
- Commit without replacement by default. A conflict must not overwrite the existing file.
- Sync staged file and parent directory where required by the filesystem semantics.
- Clean only DropDock-owned temporary data; never recursively clean user directories.
- Do not follow symlinks or accept special files in the initial release.
- A failed upload must leave no partially visible final file.
- Surface a receipt and exact result. Do not claim a transfer completed before the server confirms commit.

### Digest selection (v0.1)

For v0.1, file-integrity receipts use `algorithm: "sha-256"` with a separate versioned receipt schema (such as `dropdock.file-receipt.v1`). `BLAKE3` (`ADR-005`) is deferred until chunked/resumable transfer implementation. Transport confidentiality and authentication remain separate controls.

## 6. Delivery gates

| Gate | Exit criteria |
|---|---|
| G0 — Discovery | IDE verifies the real tree, code, tests, toolchains, service assumptions and skill loading. |
| G1 — MVP architecture | Human accepts or rejects ADR-009; unresolved differences with the original Rust/Tauri plan are explicit. |
| G2 — Local safe path | Local-only development mode passes browse/create/upload/download/conflict/path tests against a disposable directory. |
| G3 — HP storage guard | Wrong, missing, read-only or unmounted volume fails closed. No writes can land on the NVMe mountpoint by accident. |
| G4 — Browser workflow | Real Mac Safari end-to-end transfer passes; Windows Chrome/Edge is also checked. |
| G5 — Private remote access | Works over Tailscale with HTTPS and app authentication; no public exposure or router changes. |
| G6 — Recovery/performance | Interrupted transfers, large files and many small files are measured; resume/batching only ship after tests. |
| G7 — Operations | Service install/rollback, logs, restart, idle resource use, backup and restore are documented and tested. |

## 7. No premature optimization

The historical user baseline (~129 Mbps iperf3 receiver average and a very slow many-small-file SMB copy) is anecdotal, not an acceptance benchmark. First make the safe file path work. Then measure raw large-file transfer, many-small-file trees, CPU/RAM, disk throughput, LAN versus tailnet path and Safari/Chrome behavior on the actual devices.

Do not add compression until controlled results show that its CPU cost reduces end-to-end time. Skip already-compressed/incompressible files unless sampling demonstrates a net gain. The HP has only 2 CPU cores; concurrency must be bounded.
