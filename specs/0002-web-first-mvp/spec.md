# SPEC-0002: DropDock Web-first Storage MVP

- **Status:** Accepted for v0.1 (2026-12-16 via ADR-009).
- **Version:** 1.0.0
- **Target:** HP Zorin OS storage service; Mac Safari/Chrome client; Windows Chrome/Edge client.
- **Related:** SPEC-0001, ADR-001, ADR-009.

## 1. Outcome

The owner can use a browser on the Mac or Windows desktop to connect privately to the HP, browse the verified storage volume, upload files/folders, create folders and download files without risking the existing contents. The existing SMB share remains unchanged for ordinary Finder/Explorer access.

## 2. Actors

- **Owner browser session:** one trusted owner, with full v0.1 storage read/write permissions inside the configured root.
- **Unauthenticated browser:** can receive only the login document and bounded login response; no storage metadata or file bytes.
- **HP service operator:** human who installs/configures the unprivileged service and approves network exposure.

No second household user, public anonymous user, or multi-tenant permission model is in v0.1.

## 3. In-scope functional requirements

- **MVP-FR-001:** Serve the web UI and API from the HP service.
- **MVP-FR-002:** Require authentication before returning storage metadata or file content.
- **MVP-FR-003:** Show server reachability and distinguish disconnected, connected, stale and storage-unavailable states.
- **MVP-FR-004:** Show storage total and available bytes from the actual configured filesystem.
- **MVP-FR-005:** Browse directories under the configured root only.
- **MVP-FR-006:** Reject path traversal, absolute paths, symlinks and special files.
- **MVP-FR-007:** Create a directory under the configured root; reject invalid names and existing destinations.
- **MVP-FR-008:** Upload regular files and folder selections using bounded streaming, safe cancellation, request-abort handling, and incomplete staging cleanup (configurable defaults: 100 GiB max file, 1,000 files max folder, 2 concurrent uploads).
- **MVP-FR-009:** Display upload byte progress sourced from actual bytes sent/acknowledged; do not invent speed or ETA.
- **MVP-FR-010:** Never overwrite an existing item by default; commit atomically without check-then-rename race conditions and return a typed conflict response.
- **MVP-FR-011:** Download regular files under the configured root only.
- **MVP-FR-012:** Record a browser-session activity item only after the server confirms the operation outcome.
- **MVP-FR-013:** Expire/logout browser sessions; keep long-lived secrets out of browser persistent storage.
- **MVP-FR-014:** Work from Mac Safari and Windows Chrome/Edge on supported versions documented by test evidence.

## 4. In-scope non-functional requirements

- Service runs unprivileged and is restricted to the configured storage root.
- Local development mode binds loopback only and uses a disposable directory, never the real `/srv/storage` by default.
- Production mode requires validation of the expected mount point, filesystem and device identity before any write.
- Incomplete data is staged on the same filesystem as the destination; final names appear only after validation/commit.
- Request bodies, concurrent uploads, file counts and directory depth are bounded.
- No entire large file/tree is buffered in RAM.
- Browser requests use same-origin policy; no wildcard CORS.
- Session cookies are `HttpOnly` and `SameSite`; `Secure` is mandatory for all production HTTPS (Tailscale Serve) deployments and omitted only when explicitly running in local loopback HTTP development mode (`http://127.0.0.1:8787`). CSRF/origin protection is mandatory for mutating routes in both modes.
- TLS and private reachability are provided by a reviewed configuration. No public listener, Funnel, router port forwarding or public SMB.
- Errors are safe and actionable; no stack traces, tokens or private absolute paths in browser responses.

## 5. Explicit exclusions

- Delete, Move, Replace, bulk overwrite and sync.
- Chunk resume, multi-stream transfer and small-file bundle/compression until the basic path is proven.
- Public Internet access and public websites hosted through DropDock.
- Native Mac/Windows clients, Finder File Provider, OS automation, remote desktop, SSH shell or process control.
- Multi-user roles, family sharing, team collaboration, multi-server or mobile clients.
- Claiming data is backed up; backup/restore is a separate gate.

## 6. Acceptance criteria

- **MVP-AC-001:** Unauthenticated requests cannot list, upload, download or create folders.
- **MVP-AC-002:** A traversal path and encoded traversal path are rejected; no reads/writes occur outside the configured root.
- **MVP-AC-003:** Symlinks and special files are not followed or transferred.
- **MVP-AC-004:** If the expected HDD mount is missing, wrong, read-only or invalid, writes fail closed and do not land on the NVMe mountpoint.
- **MVP-AC-005:** A successful test upload issues a `dropdock.file-receipt.v1` receipt (`receipt_schema`, `algorithm: "sha-256"`, `digest_hex`, `size_bytes`, `relative_path`, `transfer_id`, `verified_at`) only after staged file verification, staged `fsync`, atomic no-overwrite commit (`RENAME_NOREPLACE` / `EEXIST` conflict), destination-directory `fsync`, and durable staging-directory handling succeed.
- **MVP-AC-006:** An existing destination is never overwritten (even under concurrent commit attempts; never fall back to overwrite-capable `rename`); original bytes remain identical after conflict.
- **MVP-AC-007:** A failed, aborted, interrupted, or `ENOSPC`/`fsync`-errored upload never exposes a partial final file, fails closed on unsupported filesystem operations, and safely cleans up DropDock-owned staging entries (including crash between publication and staging cleanup).
- **MVP-AC-008:** Downloaded bytes match the committed source bytes, verified by an independent SHA-256 check on the downloaded file.
- **MVP-AC-009:** Mac Safari end-to-end upload/download passes on the actual target Mac.
- **MVP-AC-010:** Windows Chrome/Edge browser validation passes on the actual Windows desktop.
- **MVP-AC-011:** Tailscale-only access is verified without public exposure or router changes.
- **MVP-AC-012:** Evidence records exact environment, test procedure, results and limitations.

## 7. Implementation baseline

This documentation pack contains no DropDock application source code. The implementation agent must inspect the actual IDE workspace and available toolchains during DD-001, compare a lightweight Go HTTP service with the earlier Rust/Tauri proposal, and recommend one approach in ADR-009. Do not claim an API, UI, storage guard, auth flow or transfer behavior exists until code and tests are actually present. Every requirement above must map to implementation and verification evidence before its acceptance criterion can be marked complete.
