# TASKS-0001: Delivery Plan

Statuses: `DRAFT`, `READY`, `IN_PROGRESS`, `BLOCKED`, `IN_REVIEW`, `VERIFIED`, `DONE`.

Only **DD-001** is READY. The older DD-004–DD-022 tasks describe the former Tauri/Rust implementation proposal and remain DRAFT; do not activate them for v0.1 unless ADR-009 is rejected or replaced. The proposed web-first execution path is DD-023–DD-031 and remains DRAFT until discovery and human architecture approval.

| ID | Task | Stage | Depends on | Status | Verification / deliverable |
|---|---|---|---|---|---|
| DD-001 | Read-only repository and environment discovery | A / G0 | None | DONE | Inventory instructions, repo, toolchains, existing services and allowed commands; no edits (see `evidence.md` E-007) |
| DD-002 | Human review of product scope and requirements | A / G1 | DD-001 | DRAFT | Accepted spec + all open questions resolved or tagged |
| DD-003 | Architecture/contract review and ADR acceptance | A / G2 | DD-002 | DRAFT | Reviewed plan, protocol, auth and storage contracts |
| DD-004 | Create minimal Rust/Tauri workspace + CI foundation | A | DD-003 | DRAFT | Fresh clone installs/builds/tests on macOS and Linux CI |
| DD-005 | Implement rooted storage guard and safe path module | B | DD-004 | DRAFT | Mount UUID/fs validation, path traversal and no-follow tests |
| DD-006 | Implement manifest and BLAKE3 integrity crate | B | DD-005 | DRAFT | Stable test vectors and source/destination digest tests |
| DD-007 | Local-only receiver and atomic staging/commit slice | B | DD-006 | DRAFT | Loopback integration; missing/wrong/read-only volume fails closed |
| DD-008 | Benchmark compression candidates on target devices | C / G3 | DD-004 | DRAFT | Raw/Zstd/LZ4 result matrix; actual target evidence |
| DD-009 | Implement adaptive compression + safe decode limits | C | DD-008 | DRAFT | Codec tests, expansion quotas, malformed frame fuzzing |
| DD-010 | Implement bounded chunking, resume and idempotency | C | DD-007, DD-009 | DRAFT | Interrupt at 10/50/90%; no corrupt final file |
| DD-011 | Implement streamed small-file package transfer | C | DD-010 | DRAFT | 10k-file corpus benchmark and structure integrity |
| DD-012 | Implement pairing, device auth and TLS | D / G4 | DD-003, DD-007 | DRAFT | Pair/revoke/replay/authz tests; independent security review |
| DD-013 | Implement LAN + Tailscale route manager | D | DD-012 | DRAFT | Local and remote route tests; no public endpoint |
| DD-014 | Implement structured Activity ledger and redaction | D/E | DD-007 | DRAFT | Trace test, secret injection and redacted export |
| DD-015 | Build Transfer UI with drag/drop and job inspector | E / G5 | DD-010, DD-014 | DRAFT | E2E real file/folder transfers; visual and accessibility checks |
| DD-016 | Build Drive browser and SMB mount helper | F / G6 | DD-012, DD-015 | DRAFT | Mount/unmount tests; existing SMB fallback unaffected |
| DD-017 | Build receiver install/update and systemd hardening | F | DD-012, DD-014 | DRAFT | Install/rollback/restart/resource tests; owner approval |
| DD-018 | Remote off-home validation | F / G7 | DD-013, DD-017 | DRAFT | College/mobile-hotspot test, direct/relay route measured |
| DD-019 | Backup/restore design and recovery drill | F | DD-017 | DRAFT | Independent backup and restore evidence |
| DD-020 | macOS File Provider feasibility spike | Future | DD-015, DD-016 | DRAFT | Swift prototype and documented complexity/decision |
| DD-021 | Release hardening and signed builds | F / G8 | DD-015..DD-019 | DRAFT | Full test suite, threat review, SBOM, signed artifact and runbook |

## Task completion rules

A task is not DONE on code generation alone. It must reference spec requirement IDs, include automated tests, record exact commands and outputs in `evidence.md`, pass independent review when required and document residual risks. Keep unrelated discoveries in follow-up tasks.


| DD-022 | Build Operations ledger + read-only Process Explorer | E / Future | DD-014, DD-017 | DRAFT | Future native/service-management scope; not v0.1 |
| DD-023 | Implementation planning for accepted web-first v0.1 (`PLAN-0002`) | A / G1 | DD-001, DD-032 | DONE | Created dependency-ordered `specs/0002-web-first-mvp/plan.md` covering Go 1.24+, React/TS/Vite, `sha-256` (`dropdock.file-receipt.v1`), HP constraints, milestones, and missing decisions (`evidence.md` E-009) |
| DD-024 | Create Go 1.27.5 & React/TS/Vite foundation, `init-auth`, sessions & CSRF | B / G2 | DD-023 | DONE | `go.mod` (Go 1.27.5), `web/` Vite+React+TS embedded via `embed.FS`, `127.0.0.1:8787`, `dropdock init-auth` (Argon2id on NVMe), in-memory sessions, dev HTTP vs prod HTTPS cookie mode, Origin/CSRF, rate limit, NVMe JSONL activity log; `gofmt`, `go vet`, `go test -race`, `CGO_ENABLED=0` builds, `npm run build` (`evidence.md` E-012) |
| DD-025 | Implement mount-identity guard, `os.Root` & crash-durable no-overwrite commit | B / G3 | DD-024 | DRAFT | `/srv/storage` UUID/ext4/rw + `max(20 GiB, 5%)` reserve & concurrent reservation accounting (plus disposable local mode), `os.Root` traversal/symlink/special-file rejection, same-fs staging + crash-durable commit per `storage-commit.md` (`fsync` file → `renameat2(RENAME_NOREPLACE)` / `EEXIST`, never overwrite-`rename` → `fsync` dir → durable staging cleanup); fault-injection (`EEXIST`, `ENOSPC`, `fsync` error, interrupt, cleanup fail) & Linux-separated `renameat2` tests |
| DD-026 | Complete browser workflow, cancellation/cleanup & `sha-256` receipts (`v0.1-alpha`) | C / G2-G4 | DD-024, DD-025 | DRAFT | Paginated Drive/Browse, Create Folder, streaming Upload (100 GiB max file, 1,000 files max folder, max 2 concurrent), safe cancellation/abort, crash recovery & incomplete staging cleanup, `dropdock.file-receipt.v1` issued only after durable sync/commit, Download + independent SHA-256 E2E verification, Conflict UI, NVMe JSONL Activity list |
| DD-027 | Add durable resume across reconnections | D / G6 | DD-026 | DRAFT | Persistent job state for chunked/resumable upload recovery across client/network reconnections (10/50/90% interrupt tests); no corrupt or partial final files |
| DD-028 | HP loopback deployment (`CGO_ENABLED=0`) & Tailscale Serve HTTPS | E / G5 | DD-026 | DRAFT | Static `linux/amd64` binary, HP-benchmarked Argon2id params, unprivileged systemd on NVMe, `127.0.0.1:8787` + operator-configured Tailscale Serve HTTPS, rollback runbook; human approval |
| DD-029 | Validate Mac Safari and Windows Chrome/Edge E2E & performance | F / G4 | DD-026, DD-028 | DRAFT | Real-device browser E2E, folder upload/download, keyboard a11y, LCP/INP/CLS, HP CPU/RSS baseline, screenshots |
| DD-030 | Backup/restore and HP recovery drill | F / G7 | DD-028 | DRAFT | Independent backup target, restore sample files/folder, recovery runbook |
| DD-031 | Benchmark small-file batching and adaptive compression | G | DD-027, DD-029 | DRAFT | Repeatable raw/Zstd/LZ4 tests on real Mac/HP (Ryzen 3 3250U); retain only demonstrated net benefit |
| DD-032 | Reconcile documentation contradictions from DD-001 | A / G1 | DD-001 | DONE | Aligned SHA-256 vs BLAKE3 scope, Runbook §4 vs §9, Threat Model §9 numbering, and ADR-002 vs ADR-009 status (`evidence.md` E-008) |
| DD-033 | Remediate DD-024 GitHub source security-hardening findings | B / G2 | DD-024 | DONE | Atomic temp+`os.Link`+dir-sync `init-auth`, strict Argon2/salt/digest bounds, atomic `ReserveAttempt` + global limit + Argon2 concurrency cap, `ErrTooManySessions` capacity error, activity dir-sync & partial-record recovery, canonical HTTPS `AllowedOrigins`, `64 KiB` `MaxHeaderBytes` (`evidence.md` E-015, E-016) |


## Requirement-to-task traceability map

| Requirement / AC group | Implementing tasks |
|---|---|
| Discovery and version compatibility | DD-001 |
| Product scope / all FR & AC acceptance | DD-002 |
| Architecture, routing, authentication contracts | DD-003, DD-012, DD-013 |
| Build, CI, packaging foundation | DD-004, DD-017, DD-021 |
| Rooted paths, mount guard, staging, conflict, special files | DD-005, DD-007, DD-016 |
| Manifest, BLAKE3, receipts, commit | DD-006, DD-007, DD-010 |
| Codec selection, sampling, limits and performance | DD-008, DD-009, DD-011 |
| Chunking, resume, idempotency, cancellation | DD-010, DD-011 |
| Pairing, auth, revocation, TLS, device scopes | DD-012 |
| LAN/Tailscale route and health | DD-013, DD-018 |
| Activity timeline, redaction, command/process trace | DD-014, DD-022 |
| Drag-drop UI, status states, accessibility | DD-015 |
| Finder/SMB mount and Drive Mode | DD-016 |
| systemd service, boot availability, rollback | DD-017, DD-021 |
| Off-home remote reliability | DD-018 |
| Backup and restore | DD-019 |
| macOS native File Provider future integration | DD-020 |
| Final security/performance/release gates (legacy native proposal) | DD-008, DD-010, DD-012, DD-017 through DD-021 |
| Web-first MVP authentication | DD-023, DD-024 |
| Web-first storage safety and browser workflow | DD-025, DD-026 |
| Resumability and truthful progress | DD-027 |
| Tailscale-only deployment | DD-028 |
| Mac/Windows browser compatibility | DD-029 |
| Backup and restore | DD-030 |
| Small-file performance/compression | DD-031 |

The reviewer must verify that each FR/NFR/AC has at least one task and a test/evidence method. This matrix is a coarse mapping; implementation tasks must add exact IDs to their task description before moving to READY.


## Web-first v0.1 task notes

- `DD-023` is the first architecture-review task after DD-001 and human scope review. It must inspect the actual IDE workspace and compare implementation stacks; do not assume application source exists or scaffold before ADR approval.
- `DD-024`–`DD-031` are proposed implementation tasks under ADR-009. Keep them DRAFT until ADR-009 is explicitly accepted and dependencies are satisfied.
- `DD-004` (Tauri/Rust workspace), `DD-015` (native Transfer UI), `DD-016` (SMB mount helper) and `DD-020` (File Provider) are not v0.1 tasks under the web-first proposal. They remain future options.
- Never deploy to the actual HP or modify network/OS configuration as part of a local code task. Deployment and remote access require separate approval.
