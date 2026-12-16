# DropDock architecture

**Version:** 1.1.0  
**Status:** Accepted for v0.1 via `ADR-009` (2026-12-16)  
**Updated:** 2026-12-16

> Architecture direction changed after clarifying the user's actual device roles. The earlier Tauri + Rust desktop-client design in ADR-002 remains a future option, but must not be implemented for v0.1 unless the product owner rejects ADR-009. SPEC-0002 and `docs/11-web-first-mvp-and-roadmap.md` define the proposed first release.

## 1. Architecture summary

DropDock v0.1 is a lightweight web application hosted by the HP storage server. The MacBook Air M4 and Windows desktop use browser clients. The HP owns file access and writes; the browser never receives arbitrary filesystem access.

```text
MacBook Air M4                         Windows desktop
Safari / Chrome                        Chrome / Edge
       |                                    |
       +------------- HTTPS ---------------+
                          |
                    Tailscale network
                          |
                          v
                 HP — Zorin OS 18.1
              +-----------------------+
              | DropDock HTTP service   |
              | Static web UI + API   |
              | Auth/session          |
              | Transfer operations   |
              | Rooted storage module |
              +-----------+-----------+
                          |
                   verified root only
                          |
                  /srv/storage (HDD)
                          |
                  Existing Samba SMB3
                  (separate Drive Mode)
```

The diagram is logical. In production, the service should bind to loopback and be reached privately through a reviewed Tailscale Serve configuration. Do not bind an unauthenticated service to all interfaces.

## 2. Components

### 2.1 HP service

- Recommended implementation shape: one lightweight HTTP service hosted on the HP, with a small browser UI.
- Go is a reasonable candidate for the service because the workload is a bounded HTTP/file-streaming service and the HP is resource-constrained; the IDE architecture review must compare it against the earlier Rust proposal before implementation. No backend language is approved yet.
- Runs as an unprivileged dedicated account after installation is reviewed.
- Exposes only a fixed set of typed storage/API operations.
- Serves static browser assets; no separate public frontend deployment is required.
- Uses a strict configured storage root. In production, validate exact mount point, expected filesystem and expected volume identity before allowing writes.
- Stores configuration, database/job state and logs on the NVMe system disk, not `/srv/storage`.
- Does not execute arbitrary shell commands or accept filesystem paths outside the configured root.

No application source code is included in this documentation pack. The IDE agent must establish the implementation baseline after DD-001, compare a lightweight Go service against the previous Rust proposal, and obtain explicit acceptance of ADR-009 before scaffolding. The architecture review must cover auth/session behavior, cookie and CSRF posture, path handling, staging/commit, logging, denial-of-service bounds and test strategy against SPEC-0002.

### 2.2 Browser client

- First client: Safari/Chrome on the MacBook Air M4.
- Second client: Chrome/Edge on the Windows desktop.
- Browser receives no general filesystem or OS privileges.
- Uploads use browser file selection and drag/drop. Folder upload support must be verified separately on each browser.
- Downloads use normal browser download handling.
- Progress is based on actual transferred/acknowledged bytes. Do not invent speed or ETA.
- No long-lived bearer token in localStorage. Use a reviewed login/session flow and appropriate browser protections.

Keep the current static UI unless the implementation agent can show a clear engineering reason to migrate. Avoid introducing React/Vite/Tauri just for fashion; a frontend framework is a separate architectural choice.

### 2.3 Samba Drive Mode

Samba remains a separate, existing service for normal Finder/Explorer network filesystem access. It is not proxied through DropDock and is not instrumented as a DropDock transfer. DropDock must not change Samba settings automatically. Managed upload/download, receipts and future resumability belong to the DropDock API.

### 2.4 Network and transport

- Tailscale is the private network path for off-home access; use LAN-direct routes when naturally available through the tailnet.
- Tailscale membership is not a substitute for application authentication and per-operation authorization.
- For v0.1, keep the selected HTTP server on loopback. A reviewed Tailscale Serve configuration can publish the local service to authorized tailnet devices over HTTPS.
- Do not use Funnel, a public listener, router port forwarding, a public relay, or public SMB.
- Do not hard-code historical LAN or `100.x` addresses. Use a stable MagicDNS identity or approved tailnet identity.
- Verify the installed Tailscale version and Serve behavior before preparing commands. Human approval is required before changing Tailscale configuration or service state.

## 3. Storage and transfer design

- Data root: `/srv/storage`, only after its volume identity is validated.
- Application state/database/config/logs: NVMe system disk.
- Development mode: loopback only, disposable test directory, never the real HDD by default.
- Production mode: fail closed if `/srv/storage` is missing, wrong, read-only, not the expected ext4 volume or insufficiently healthy.
- Stream uploads to a same-filesystem staging area. No entire file or directory tree in RAM.
- Do not expose a final filename until the upload has passed validation and commit.
- Default conflict policy is fail/keep-existing; never silently replace.
- Never follow symlinks or transfer special files in the initial release.
- Verify bytes and digest before reporting commit success.
- Delete and Move are excluded from v0.1.

For v0.1, file-integrity receipts use `algorithm: "sha-256"` with a separate versioned receipt schema (such as `dropdock.file-receipt.v1`). `BLAKE3` (`ADR-005`) is deferred until chunked/resumable transfer implementation. Never label one digest as the other.

## 4. Security architecture

1. Bind to loopback by default; private ingress is an explicit operator decision.
2. Require authenticated application sessions for storage metadata and all file operations.
3. Protect mutation routes against CSRF and untrusted origins; use same-origin requests and no wildcard CORS.
4. Use HttpOnly, SameSite and Secure cookies as appropriate to the HTTPS deployment. Validate cookie expiry and session revocation.
5. Rate-limit login and bound request body sizes, file counts, directory depth, concurrency and timeouts.
6. Root all paths using directory handles or an equivalent race-resistant method; reject traversal, symlinks, special files and path collisions.
7. Stage and commit without replacement; sync and error semantics must be tested for the actual Linux filesystem.
8. Run as a dedicated unprivileged user; use systemd hardening after an inspected, approved deployment plan.
9. Keep tokens out of logs, URLs, source code and browser persistent storage.
10. No generic shell, arbitrary command, Docker control or remote process-kill endpoint.

Use `.agents/skills/security-review/SKILL.md` for independent security review before any remote or data-path release.

## 5. Activity and operations

The MVP should show only operations it can truthfully observe: upload, download, folder creation, connection state and server-reported errors. Durable job history, chunk-level trace, transfer process metrics and an Operations ledger can be added as backend event persistence is implemented.

Do not claim to monitor all operating-system processes. Any later process view must distinguish DropDock-owned services from external dependencies such as Samba and Tailscale. Stop/restart actions are out of scope unless they are typed, narrowly allowlisted, ownership-checked and explicitly approved.

## 6. Future architecture options

Reconsider a Tauri/Rust native client only after the web MVP is usable and browser limitations are demonstrated by test evidence. Potential triggers include robust background uploads, Finder-native integration, OS notifications, local indexing or materially better transfer throughput.

Apple File Provider remains a separate native Swift feasibility project. It is not a property automatically delivered by Tauri.

TwinDesk-like input sharing and RustDesk-like remote desktop are out of scope. DropDock can link to separately installed remote-admin software in the future, but must not implement remote control.
