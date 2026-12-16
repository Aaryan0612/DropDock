# PLAN-0002: DropDock Web-First v0.1 Implementation Plan (Amended)

- **Status:** APPROVED (`2026-12-16`) — `DD-024` is `READY` for implementation.
- **Authorities:** Accepted [ADR-009](../../docs/decisions/ADR-009-web-first-hp-hosted-mvp.md), Accepted [SPEC-0002](spec.md), [Storage Commit Contract](../0001-dropdock-platform/contracts/storage-commit.md)
- **Deferred:** [ADR-002](../../docs/decisions/ADR-002-tauri-rust-ui.md) (Tauri/Rust), [ADR-005](../../docs/decisions/ADR-005-integrity-commit.md) (BLAKE3)
- **Target Hardware:** HP 15s-gr0xxx (Ryzen 3 3250U 2C/4T, 8 GB RAM, 250 GB NVMe OS/state, 1 TB Toshiba HDD `/srv/storage`); MacBook Air M4 (Safari/Chrome); Windows desktop (Chrome/Edge)

---

## 1. Approved Technology & Build Baseline

- **Backend:** Go `1.27.5` (subject to current security-patched releases) using `os.Root`, `net/http`, `crypto/sha256`, `crypto/rand`, and `embed.FS`.
- **Frontend:** React + TypeScript + Vite built on the development workstation into static assets and embedded/served directly by the Go application (`embed.FS`). **No Node.js runtime on the HP.**
- **Build vs. Test Separation:**
  - **Testing:** CGO-enabled race testing (`go test -race ./...`) in CI / dev.
  - **Production Build:** CGO-disabled static binary (`CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ...`).
- **Persistence (No Database in v0.1):**
  - **Activity log:** JSONL append-only log on NVMe with bounded retention and rotation.
  - **Sessions:** In-memory session store; server restart invalidates all sessions.
  - **No database dependency** in v0.1 unless a documented requirement justifies it.
- **Authentication:**
  - Local `dropdock init-auth` CLI; no default credentials or public registration.
  - Argon2id password hashing with parameters benchmarked on the HP (Ryzen 3 3250U / 8 GB RAM).
  - Credentials stored securely in the HP NVMe service-state directory (restricted file permissions).
- **Network & Cookie Posture:**
  - Default listener: `127.0.0.1:8787` (loopback-only). No LAN listener or public port exposure.
  - Tailscale Serve remains an operator-configured deployment step (`DD-028`). Mac and Windows clients must be on the same tailnet.
  - **Development HTTP vs. Production HTTPS cookies:** In explicit local loopback dev mode (`http://127.0.0.1:8787`), session cookies omit the `Secure` attribute so local browsers accept them over HTTP, while still enforcing `HttpOnly`, `SameSite`, and Origin/CSRF validation. In production behind Tailscale Serve HTTPS, `Secure`, `HttpOnly`, `SameSite`, and strict Origin/CSRF checks are mandatory.

---

## 2. Upload Defaults, Reservations & Integrity Receipts

- **Configurable, server-validated upload defaults:**
  - Maximum file size: `100 GiB`
  - Maximum folder selection: `1,000` files
  - Maximum concurrent uploads: `2`
  - Minimum disk reserve: greater of `20 GiB` or `5%` of filesystem capacity
  - Server-side validation must account for **concurrent space reservations** across active uploads before accepting new transfers.
- **Atomic no-overwrite commit & crash durability (see [Storage Commit Contract](../0001-dropdock-platform/contracts/storage-commit.md)):**
  - `os.Root` **does not replace** filesystem mount-identity verification (production must fail closed if `/srv/storage` is missing, wrong UUID/`ext4`, or read-only).
  - Never use check-then-rename (`stat` + `rename`) or fall back to overwrite-capable `rename`.
  - Sequence: write & verify staged regular file → `fsync` staged file → Linux `renameat2` with `RENAME_NOREPLACE` using safely opened directory FDs confined beneath verified storage root (handling `EEXIST` as destination conflict; if a deliberately tested `linkat` + `unlink` fallback is retained, document same-fs/regular-file constraints and crash recovery between `linkat` and `unlink`) → `fsync` destination directory → durably handle staging-directory changes → issue `dropdock.file-receipt.v1` **only after** all required sync operations succeed.
  - Fail closed on unsupported filesystem operations. Keep Linux-specific `renameat2` tests (`//go:build linux`) separate from platform-independent tests; do not assume macOS supports `renameat2`.
- **Receipts (`dropdock.file-receipt.v1`):**
  - Algorithm: `sha-256` (BLAKE3 deferred to post-v0.1 chunked/resumable transfers).
  - Schema: `dropdock.file-receipt.v1` with exact fields:
    - `receipt_schema` (`"dropdock.file-receipt.v1"`)
    - `algorithm` (`"sha-256"`)
    - `digest_hex`
    - `size_bytes`
    - `relative_path`
    - `transfer_id`
    - `verified_at` (UTC RFC3339)
  - Issued **only after** successful staged-file verification and atomic no-overwrite commit.

---

## 3. HP Resource & UI Quality Constraints

- **HP (Ryzen 3 3250U, 2C/4T, 8 GB RAM):** Fixed small streaming buffers (32–64 KiB), `http.MaxBytesReader`, bounded concurrency (max 2 concurrent uploads), bounded directory pagination, NVMe-only service state/JSONL logs, `/srv/storage` only for user data and `.dropdock-staging`.
- **UI & Design System (`docs/06-ui-ux-design-system.md`, `docs/design/design-tokens.json`, `docs/15-visual-design-and-performance-quality-bar.md`):** Light neutral canvas, restrained blue primary action, keyboard accessibility, truthful backend-sourced progress (no fake speed/ETA), LCP < 2.5 s, INP < 200 ms, CLS < 0.1, initial compressed JS ≤ ~250 KB.

---

## 4. First-Working-Product Milestone & Task Plan (`DD-024`–`DD-031`)

- **Milestone 1 — `v0.1-alpha` (Local Loopback Vertical Slice, Gates `G2`–`G3`):** `DD-024` → `DD-025` → `DD-026`.
- **Milestone 2 — `v0.1` (Private HP-Hosted Browser MVP, Gates `G4`–`G5`):** `DD-028` → `DD-029`.
- **Post-v0.1 / Hardening:** `DD-027` (durable resume across reconnections), `DD-030` (backup/restore drill), `DD-031` (small-file batching & adaptive compression benchmarks).

| Task | Title | Depends On | Scope & Deliverables | Acceptance Criteria (`SPEC-0002`) | Testing & Security Gates |
|---|---|---|---|---|---|
| **DD-024** | Go `1.27.5` + React/TS/Vite foundation, `init-auth`, sessions & CSRF | `DD-023` approval | `go.mod` (Go `1.27.5`), `web/` Vite+React+TS embedded via `embed.FS`, `127.0.0.1:8787` config, `dropdock init-auth` CLI (Argon2id hash stored in NVMe state dir; no default creds/registration), in-memory sessions, dev HTTP vs. prod HTTPS cookie mode, Origin/CSRF middleware, login rate limit, JSONL NVMe activity logger with rotation/retention. | `MVP-FR-001`, `MVP-FR-002`, `MVP-FR-013`, `MVP-AC-001` | `CGO_ENABLED=1 go test -race`, `go vet`, `CGO_ENABLED=0 go build`, `npm run build` + typecheck; negative auth, cookie-flag (dev vs. prod), CSRF/origin, and rate-limit tests; Gate `G2` + `security-review`. |
| **DD-025** | Mount-identity guard, `os.Root` path safety & crash-durable no-overwrite commit | `DD-024` | Filesystem mount-identity verifier (`/srv/storage` UUID, `ext4`, rw, `max(20 GiB, 5%)` reserve + concurrent reservation tracking; disposable-dir mode for local dev), `os.Root` wrapper rejecting `..`, absolute paths, NUL, symlinks, special files; same-fs staging + crash-durable atomic no-overwrite commit per `storage-commit.md` (`fsync` file → `renameat2(RENAME_NOREPLACE)` / `EEXIST` conflict, never overwrite-`rename` → `fsync` dest dir → durable staging cleanup; fail closed on unsupported ops). | `MVP-FR-003`, `MVP-FR-004`, `MVP-FR-006`, `MVP-FR-010`, `MVP-AC-002`, `MVP-AC-003`, `MVP-AC-004`, `MVP-AC-006` | Unit + fault-injection tests for missing/wrong/read-only mount, `ENOSPC`, `fsync` errors, cleanup failures, process interruption, traversal, symlink escape, FIFO/device rejection, and parallel `EEXIST` commit races; Linux `renameat2` tests separated from platform-independent tests; Gate `G3` + `security-review`. |
| **DD-026** | Browser storage workflow, cancellation/cleanup & `sha-256` receipts (`v0.1-alpha`) | `DD-024`, `DD-025` | Paginated Drive/Browse, Create Folder, streaming Upload (100 GiB max file, 1,000 files max folder, max 2 concurrent, honest byte progress), **safe cancellation, request-abort handling, crash-recovery & incomplete staging cleanup**, `dropdock.file-receipt.v1` issued only after staged verification & durable sync/commit, Download, Conflict UI, and NVMe JSONL Activity list. | `MVP-FR-005`, `MVP-FR-007`, `MVP-FR-008`, `MVP-FR-009`, `MVP-FR-011`, `MVP-FR-012`, `MVP-AC-005`, `MVP-AC-007`, `MVP-AC-008` | Local disposable-root E2E including **independent downloaded-file SHA-256 verification** matching source/receipt, client-abort/cancellation/cleanup-failure/interruption tests leaving no partial final file, conflict keeps original, JS bundle budget check; Gate `G2`/`G4` + `ui-quality-review`. |
| **DD-028** | HP loopback deployment (`CGO_ENABLED=0`) & Tailscale Serve HTTPS | `DD-026`, human HP approval | `CGO_ENABLED=0` `linux/amd64` static binary, Argon2id parameter benchmark on HP Ryzen 3 3250U, unprivileged systemd unit, NVMe state/JSONL paths, operator-configured Tailscale Serve HTTPS (`127.0.0.1:8787`), rollback runbook. | `MVP-AC-011`, NFRs (loopback-only, no public/LAN ingress) | Verify loopback-only bind (`ss`), fail-closed mount test on HP, tailnet-only HTTPS access with `Secure` cookies, non-tailnet blocked; Gate `G5` + `security-review`. |
| **DD-029** | Cross-browser & performance validation (Mac + Windows) | `DD-026` (local) / `DD-028` (HP) | Real-device E2E on Mac Safari/Chrome and Windows Chrome/Edge; folder upload behavior, keyboard a11y, LCP/INP/CLS and HP CPU/RSS baseline measurements. | `MVP-FR-014`, `MVP-AC-009`, `MVP-AC-010`, `MVP-AC-012` | Recorded screenshots, accessibility audit, 10 MB / 1 GB / 10k-listing measurements per `docs/15`; Gate `G4` + `ui-quality-review`. |
| **DD-027** | Durable resume across reconnections | `DD-026` | Persistent job state for chunked/resumable upload recovery across client/network reconnections (post-v0.1). | Post-v0.1 reliability | Kill/interrupt at 10%/50%/90% and resume cleanly; no corrupt final file; Gate `G6`. |
| **DD-030** | Independent backup/restore & HP recovery drill | `DD-028` | External backup target integration/procedure, versioned snapshots, tested restore of files/folders. | Ops readiness | Documented restore drill with byte verification; Gate `G7`. |
| **DD-031** | Small-file batching & adaptive compression benchmarks | `DD-027`, `DD-029` | Controlled Mac↔HP benchmarks for raw vs. Zstd/LZ4 and small-file bundling on Ryzen 3 3250U. | Performance optimization | Retain only if measured end-to-end time improves without CPU saturation; `performance-benchmark`. |
