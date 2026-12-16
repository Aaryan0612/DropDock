# Evidence Log — SPEC-0001

This log starts with user-provided environment observations. It contains no DropDock application implementation evidence; the current documentation pack does not include application source code.

## E-001 — HP storage and OS baseline

- **Source:** user terminal output, 2026-12-04.
- **Observed:** Zorin OS 18.1 (Ubuntu 24.04 base); Linux kernel 6.17.0-20-generic at capture; HP 15s-gr0xxx; Ryzen 3 3250U, 2 cores / 4 logical processors; 8 GB installed RAM; Kingston SNV2S250G ~232.9 GiB NVMe as root; Toshiba MQ04ABF100 ~931.5 GiB HDD.
- **Observed:** Toshiba formatted ext4 label `STORAGE`, UUID `a076e8c9-a0d1-4a47-a1ab-b745a5c4dd1a`, mounted `/srv/storage` through fstab; reported free 907 GiB at later check.
- **Observed:** ZRAM `/dev/zram0` LZ4, approx 2.9 GiB, priority 100; `/swapfile` 2 GiB priority -2; fstrim timer enabled weekly.
- **Limit:** point-in-time values; re-run on implementation machine.

## E-002 — Samba baseline

- **Source:** user terminal output, 2026-12-04.
- **Observed:** `smbd` active and enabled; UFW active; port 445/tcp allowed from `192.168.0.0/24`; share `Storage` successfully mounted in Mac Finder; file written from Mac to `/srv/storage/MacBook` and read back on HP.
- **Limit:** historical IP and firewall subnet are not assumed to remain constant; no remote SMB test recorded.

## E-003 — Tailscale baseline

- **Source:** user terminal output, 2026-12-04.
- **Observed:** Tailscale 1.106.3; Mac and HP appeared in same tailnet; Mac had `active; direct` in one status capture. HP Tailscale operator permission was being configured; tray GUI launch initially reported access denied. Later successful tray launch not evidenced.
- **Limit:** remote connection from college/another network not tested; do not claim remote access is ready.

## E-004 — LAN benchmark

- **Command executed by user:** `iperf3 -c 192.168.0.69 -t 15` with server on HP.
- **Observed result:** sender average 131 Mbits/sec, receiver average 129 Mbits/sec over ~15 seconds; sender reported 23 retransmissions.
- **Limit:** single run; direction Mac→HP; no reverse, repeated, sustained or off-home tests; PHY rates are not throughput.

## E-005 — Finder folder transfer anecdote

- **Observed:** user reported 120 MB folder took ~15 minutes via Finder; zipped same folder transferred in under 5 seconds.
- **Inference:** per-file metadata/round-trip overhead is a leading hypothesis.
- **Limit:** folder byte count, file count and transfer environment were not controlled; must reproduce with a known corpus and stopwatch.

## E-006 — Research and project kit preparation

- **Artifacts:** user-provided AI Software Engineering Playbook preserved unchanged at `docs/process/AI_SOFTWARE_ENGINEERING_PLAYBOOK.md`; full user starter kit preserved under `reference/AI_SOFTWARE_PROJECT_STARTER_KIT/`.
- **Verified:** the preserved playbook currently has the same SHA-256 as the uploaded original. (Recompute during packaging.)
- **Observed:** project requirements, architecture, risk and task documents were prepared. No code, benchmark, security scan or runtime test has been executed.

## E-007 — DD-001 read-only repository and environment discovery

- **Task / Gate:** `DD-001` (Stage A / G0)
- **Date/time:** `2026-12-16T19:39Z+05:30`
- **Environment:** macOS (MacBook Air M4 workstation), workspace `/Users/aaryan_kuchekar/Documents/Upcoming_Projects/DropDock_Project_Pack_v1.2.2`
- **Skills loaded:** `gsd-thread` (`/Users/aaryan_kuchekar/.gemini/config/skills/gsd-thread/SKILL.md`), `project-continuity` (`.agents/skills/project-continuity/SKILL.md`).
- **Commands executed & observed results:**
  1. `ls -la && find . -maxdepth 3 -not -path '*/.*' | sort` (exit `0`) — Confirmed documentation/specification pack only (`docs/`, `specs/`, `prompts/`, `reference/`, `.agents/skills/`, `.planning/threads/`). No `go.mod`, `Cargo.toml`, `package.json`, `cmd/`, `internal/`, or `src/`.
  2. `which go rustc cargo node npm python3 git` + `--version` checks (exit `0`) — `node v24.22.3`, `npm 11.19.1`, `python3 3.14.8`, `git 2.54.0` present; `go`, `rustc`, and `cargo` not found on `PATH` (`~/.cargo` exists without compiler binaries).
  3. `ls -la .git 2>/dev/null || echo "NO_GIT"` (exit `0`) — Output `NO_GIT`; no `.git` metadata exists in workspace.
  4. `ls -la .agents/skills/` (exit `0`) — Confirmed local skills: `performance-benchmark`, `project-continuity`, `security-review`, `ui-quality-review`.
- **What was NOT tested / NOT run:**
  - Application build, unit tests, race/vet checks (`NOT APPLICABLE` — no source code exists).
  - Browser E2E, HP storage mount guard, Tailscale Serve, Samba, or network benchmarks (`NOT RUN` — DD-001 is strictly read-only; no HP contact or listener startup).

## E-008 — DD-032 documentation reconciliation and ADR-009 acceptance

- **Task / Gate:** `DD-032` (Stage A / G1)
- **Date/time:** `2026-12-16T19:55+05:30` (`2026-12-16T14:25Z`)
- **Environment:** macOS (MacBook Air M4), workspace `/Users/aaryan_kuchekar/Documents/Upcoming_Projects/DropDock_Project_Pack_v1.2.2`
- **Artifacts updated:** `docs/decisions/ADR-009-web-first-hp-hosted-mvp.md` (`ACCEPTED`), `docs/decisions/ADR-002-tauri-rust-ui.md` (`DEFERRED FOR V0.1`), `docs/05-security-threat-model.md`, `docs/07-operations-runbook.md`, `docs/11-web-first-mvp-and-roadmap.md`, `docs/02-architecture.md`, `specs/0002-web-first-mvp/spec.md`, `docs/continuity/context-graph.json`, `docs/continuity/context-graph.mmd`, `specs/0001-dropdock-platform/tasks.md`, `docs/continuity/CURRENT_STATE.md`, `docs/continuity/HANDOFFS/2026-12-16T1425Z__DD-032__Antigravity.md`.
- **Verification commands:**
  1. **Initial failed validation run (exit `1`):** Inline `python3 -c '...'` graph-check command failed before execution due to Python syntax error from escaped quotes (`\"`) inside an f-string expression (`SyntaxError: unexpected character after line continuation character`, line 9).
  2. **Corrected rerun (exit `0`):** Fixed quote syntax in `python3 -c '...'` and ran alongside `grep` checks:
     - `GRAPH_OK: 42 nodes, 49 edges, all paths exist`
     - `docs/05-security-threat-model.md` headings verified sequential `1.`–`10.` (no duplicate `## 9.`).
     - `Status:` lines verified consistent across `ADR-009` (`ACCEPTED`), `ADR-002` (`DEFERRED FOR V0.1`), `SPEC-0002`, `02-architecture.md`, and `11-web-first-mvp-and-roadmap.md`.
  3. **Follow-up verification run (exit `0`):** Re-verified `ADR-005` (`DEFERRED FOR V0.1`), Tailscale-only access wording in `10-device-topology-and-scope.md` and `07-operations-runbook.md`, updated `context-graph.json` (`43 nodes, 51 edges`), and Markdown link integrity across active `docs/` and `specs/`.
- **What was NOT run:** No application build, unit tests, Go/Node dependency installation, or HP runtime checks (`NOT APPLICABLE` / `NOT RUN` — `DD-032` is documentation-only; `DD-023`/`DD-024` not started).

## E-009 — DD-023 implementation planning (`PLAN-0002`)

- **Task / Gate:** `DD-023` (Stage A / G1)
- **Date/time:** `2026-12-16T20:12+05:30` (`2026-12-16T14:42Z`)
- **Environment:** macOS (MacBook Air M4), workspace `/Users/aaryan_kuchekar/Documents/Upcoming_Projects/DropDock_Project_Pack_v1.2.2`
- **Skills consulted:** `gsd-plan-phase`, `gsd-add-tests`, `gsd-secure-phase` (applied planning/test/security gate rigor to DropDock's canonical artifacts without creating a competing GSD project or task ledger).
- **Deliverables:**
  - `specs/0002-web-first-mvp/plan.md` (`PLAN-0002`, dependency-ordered plan for `DD-024`–`DD-031`, first-working-product milestone `v0.1-alpha`, HP Ryzen 3 3250U / 8 GB RAM constraints, UI budgets, and 5 missing technical decisions).
  - Updated `specs/0001-dropdock-platform/tasks.md` (`DD-023` `DONE`; `DD-024`–`DD-031` refined and kept `DRAFT` pending independent review).
  - Updated `docs/continuity/context-graph.json`, `docs/continuity/context-graph.mmd`, `docs/continuity/CURRENT_STATE.md`, and `docs/continuity/HANDOFFS/2026-12-16T1442Z__DD-023__Antigravity.md`.
- **Verification commands:** `python3` graph JSON/path/edge & Markdown link validation (`PASS` — see handoff).
- **What was NOT run:** No application code written, no Go/npm dependencies installed, no build/tests/runtime checks executed (`NOT RUN` — planning only; `DD-024` not started).

## E-010 — DD-023 plan amendments applied

- **Task / Gate:** `DD-023` (Stage A / G1, amended per independent review)
- **Date/time:** `2026-12-16T20:20+05:30` (`2026-12-16T14:50Z`)
- **Environment:** macOS (MacBook Air M4), workspace `/Users/aaryan_kuchekar/Documents/Upcoming_Projects/DropDock_Project_Pack_v1.2.2`
- **Changes applied:**
  - `specs/0002-web-first-mvp/plan.md`: Go `1.27.5`, `CGO_ENABLED=1 go test -race` vs `CGO_ENABLED=0` prod builds, `dropdock init-auth` + HP-benchmarked Argon2id on NVMe, JSONL NVMe activity log + in-memory sessions (no DB in v0.1), upload defaults (`100 GiB` max file, `1,000` files max folder, `2` concurrent uploads, `max(20 GiB, 5%)` reserve with concurrent reservation tracking), `dropdock.file-receipt.v1` exact 7 fields issued after staged verification & atomic no-overwrite commit (no check-then-rename race), `127.0.0.1:8787` loopback listener, dev HTTP vs prod HTTPS cookie behaviour, cancellation/abort/cleanup in `DD-026`, durable resume in `DD-027`, independent downloaded-file SHA-256 verification in `DD-026`.
  - `specs/0002-web-first-mvp/spec.md`, `specs/0001-dropdock-platform/contracts/config-schema.md`, `specs/0001-dropdock-platform/tasks.md`, `docs/continuity/context-graph.json`, `docs/continuity/context-graph.mmd`, `docs/continuity/CURRENT_STATE.md`, `docs/continuity/HANDOFFS/2026-12-16T1450Z__DD-023-AMEND__Antigravity.md`.
- **Verification commands:** `python3` graph JSON/path/edge & Markdown link validation (`PASS`).
- **What was NOT run:** No application code written, no Go/npm dependencies installed, no build/tests/runtime checks executed (`NOT RUN` — `DD-024` not started).

## E-011 — PLAN-0002 final approval & storage-commit crash-durability contract

- **Task / Gate:** `DD-023` final approval (`PLAN-0002` `APPROVED`; `DD-024` `READY`)
- **Date/time:** `2026-12-16T20:23+05:30` (`2026-12-16T14:53Z`)
- **Environment:** macOS (MacBook Air M4), workspace `/Users/aaryan_kuchekar/Documents/Upcoming_Projects/DropDock_Project_Pack_v1.2.2`
- **Artifacts updated:**
  - Created `specs/0001-dropdock-platform/contracts/storage-commit.md` (10 crash-durability & atomic no-overwrite rules, `renameat2(RENAME_NOREPLACE)`, `EEXIST` conflict handling, `fsync` file & dest/staging dirs, crash recovery between publication & cleanup, fault-injection suite, Linux vs platform-independent test separation).
  - Updated `specs/0002-web-first-mvp/plan.md` (`APPROVED 2026-12-16`), `specs/0002-web-first-mvp/spec.md` (`MVP-AC-005`–`MVP-AC-007`), `specs/0001-dropdock-platform/tasks.md` (`DD-024` `READY`; `DD-025`/`DD-026` updated), `docs/continuity/context-graph.json`, `docs/continuity/context-graph.mmd`, `docs/continuity/CURRENT_STATE.md` (Snapshot v10), and `docs/continuity/HANDOFFS/2026-12-16T1455Z__DD-023-FINAL__Antigravity.md`.
- **Verification commands:** `python3` graph JSON/path/edge & Markdown link validation (`PASS`).
- **What was NOT run:** No application code written, no Go/npm dependencies installed, no build/tests/runtime checks executed (`NOT RUN` — stopped before `DD-024` execution).

## E-012 — DD-024 Go 1.27.5 & React/TS/Vite foundation verification (with failed-run history)

- **Task / Gate:** `DD-024` (Stage B / G2)
- **Date/time:** `2026-12-16T20:30+05:30` (`2026-12-16T15:00Z`)
- **Environment:** macOS (MacBook Air M4, `darwin/arm64`), `go version go1.27.5 darwin/arm64`, `node v24.22.3`, `npm 11.19.1`
- **Git baseline:** Initialized local Git repo; baseline commit `efc77b5` (`docs: initial approved DropDock documentation baseline`).
- **Failed command history (preserved):**
  1. **Initial `gofmt`/`go vet`/`go test -race`/`go build` run (exit `1`):** Failed with `open /Users/aaryan_kuchekar/Library/Caches/go-build/...: operation not permitted`. **Root cause:** Go's default `GOCACHE` (`~/Library/Caches/go-build`) is outside the terminal sandbox write boundary. **Resolution:** Set `GOCACHE=/tmp/go-build`.
  2. **Combined `git status && git diff --check && python3 ...` run (exit `2`):** Failed on `git diff --check` with `docs/continuity/CURRENT_STATE.md:3: trailing whitespace.` and `line 53: trailing whitespace.` **Root cause:** Intentional Markdown two-space line breaks (`  `) in `CURRENT_STATE.md` triggered `git diff --check` and short-circuited the `&&` chain before `python3` ran. **Resolution:** Inspected `git diff --check` output directly and ran `python3` graph check separately.
- **Passing verification commands:**
  1. `cd web && npm install && npm run build` (exit `0`) — `tsc -b && vite build` (`dist/index.html` 0.41 kB / gzip 0.29 kB; `dist/assets/index-DyQAGLhc.css` 4.30 kB / gzip 1.38 kB; `dist/assets/index-CT_4_TB9.js` 193.49 kB / gzip 60.81 kB).
  2. `GOCACHE=/tmp/go-build gofmt -l cmd internal web` (exit `0`, clean).
  3. `GOCACHE=/tmp/go-build go vet ./...` (exit `0`).
  4. `GOCACHE=/tmp/go-build CGO_ENABLED=1 go test -race -v ./...` (exit `0`) — `PASS` across `internal/activity`, `internal/auth`, `internal/config`, `internal/httpapi` (8 tests).
  5. `GOCACHE=/tmp/go-build CGO_ENABLED=0 go build` (`darwin/arm64` 9.5M & `GOOS=linux GOARCH=amd64` 10M, exit `0`).

## E-013 — DD-024 independent review: reproducibility, smoke tests & browser visual review

- **Task / Gate:** `DD-024` Review & Verification (Stage B / G2)
- **Date/time:** `2026-12-16T20:45+05:30` (`2026-12-16T15:15Z`)
- **Environment:** macOS (MacBook Air M4, `darwin/arm64`), isolated temp state dir `/tmp/dropdock-smoke`
- **Reproducibility (`PASS`):**
  - `web/package-lock.json` present (`61,387` bytes); `cd web && npm ci && npm run build` exited `0` in `919ms + 249ms`.
  - `go.mod` pinned to `go 1.27.5` + `go.sum`; `.gitignore` excludes `node_modules/`, `dist/`, `.env`, `*.key`, `*.sqlite`, `*.log`. No credentials or secret files in Git.
- **Local smoke tests (`PASS`):**
  1. Interactive PTY `dropdock init-auth --state-dir /tmp/dropdock-smoke`: password prompt did not echo (`ECHO_CHECK: PASS`), `auth.json` created with mode `0600`.
  2. `prod-https` mode (`127.0.0.1:8788`, no `--dev-http`): `GET /api/v1/health` -> `200` (`"mode":"prod-https"`), unauth `GET /api/v1/activity` -> `HTTP 401`, `POST /api/v1/auth/login` -> `Set-Cookie: dropdock_session=...; Path=/; Expires=...; HttpOnly; Secure; SameSite=Strict`.
  3. `dev-http` mode (`127.0.0.1:8787`, `--dev-http`): `POST /api/v1/auth/login` -> `HttpOnly; SameSite=Strict` (no `Secure`), auth `GET /api/v1/activity` -> `200` with JSONL events, `POST /api/v1/auth/logout` with `X-CSRF-Token` -> `200`, post-logout `GET /api/v1/activity` -> `HTTP 401`.
- **Browser visual review (`http://127.0.0.1:8787`, desktop `1280x800` & mobile `390x844`):**
  - Host-verified origin: `http://127.0.0.1:8787` (`blocked_origins: none`).
  - Screenshots captured under `/Users/aaryan_kuchekar/.gemini/antigravity/brain/7026ad4d-8ef0-4184-8f2e-fe7fdbc99cb3/browser_sandbox/screenshots/` (`step_2_shot_1.png` login, `step_4_shot_1.png`/`step_4_shot_2.png` keyboard focus, `step_4_shot_3.png` login error, `step_9_shot_1.png` desktop shell, `step_11_shot_1.png` desktop activity, `step_13_shot_1.png` desktop settings, `step_15_shot_1.png` mobile drive, `step_19_shot_1.png` mobile activity overflow, `step_21_shot_1.png` post-logout) and host final screenshot `/Users/aaryan_kuchekar/.gemini/antigravity/brain/e06c8ac4-4a73-4ff3-a30e-059f1cf71ee1/browser_evidence/7026ad4d-8ef0-4184-8f2e-fe7fdbc99cb3/final_step_21.png`.
  - Visual/responsive and security findings documented in the `DD-024` review report (no application code modified during review).

## E-014 — DD-024 review findings resolved & final verification

- **Task / Gate:** `DD-024` (Stage B / G2, post-review fixes)
- **Date/time:** `2026-12-16T21:00+05:30` (`2026-12-16T15:30Z`)
- **Environment:** macOS (MacBook Air M4, `darwin/arm64`), `go version go1.27.5 darwin/arm64`, `node v24.22.3`, `npm 11.19.1`
- **Fixes applied:**
  1. **HTTPS Origin validation (`internal/httpapi/server.go`):** `validateOriginURL` enforces `https` in `prod-https` mode, checks canonical `AllowedOrigins` (or `r.Host` fallback), rejects malformed/non-HTTPS/HTTP origins in prod, and ignores `X-Forwarded-Host`.
  2. **Restrictive CSP (`internal/httpapi/server.go` + `web/src/App.tsx` + `web/src/styles/tokens.css`):** Removed all inline `style={{...}}` from `App.tsx`; set `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'`.
  3. **Trailing JSON rejection (`internal/httpapi/server.go`):** `handleLogin` verifies `io.EOF` after decoding the single login JSON object.
  4. **Best-effort password clearing (`cmd/dropdock/main.go`):** `defer clear(pw1)` / `defer clear(pw2)` in `runInitAuth` with documented Go GC memory-zeroing limitation.
  5. **UI fixes (`web/src/App.tsx`, `web/src/styles/tokens.css`):** Removed literal Markdown backticks, added `formatUTC` + `.dd-nowrap` for timestamps, added `.dd-table-wrap` (`overflow-x: auto`) + `min-width: 0` on `.dd-main` (zero mobile overflow at `390px`), and set `grid-template-rows: auto 1fr` + compact `.dd-sidebar` on mobile.
- **Verification results (after final edit):**
  - `cd web && npm ci && npm run build`: `PASS` (`0` errors, JS `60.84 kB` gzipped, CSS `1.50 kB` gzipped).
  - `GOCACHE=/tmp/go-build gofmt -l cmd internal web`: `PASS` (clean).
  - `GOCACHE=/tmp/go-build go vet ./...`: `PASS`.
  - `GOCACHE=/tmp/go-build CGO_ENABLED=1 go test -race -count=1 ./...`: `PASS` (all 9 tests including `TestSecurityRegressions_OriginCSPTrailingJSON`).
  - `GOCACHE=/tmp/go-build CGO_ENABLED=0 go build` (`darwin/arm64` & `linux/amd64`): `PASS`.
  - Interactive PTY `init-auth` (`ECHO_CHECK: PASS`, `0600` `auth.json`), `curl` CSP/login/logout/401 smoke tests, and Playwright browser re-verification on `http://127.0.0.1:8787` (0 console/CSP errors, desktop `1280x800` & mobile `390x844`, keyboard focus, sign out): `PASS`.

## E-015 — DD-033 security-hardening remediation verification

- **Task / Gate:** `DD-033` (Stage B / G2)
- **Date/time:** `2026-12-16T21:45+05:30` (`2026-12-16T16:15Z`)
- **Branch:** `fix/dd-024-security-hardening` (branched from `origin/main` at `1530336`)
- **Environment:** macOS (MacBook Air M4, `darwin/arm64`), `go version go1.27.5 darwin/arm64`, `node v24.22.3`, `npm 11.19.1`
- **Remediations verified:**
  1. `internal/auth/auth.go`: `InitAuth` uses `O_WRONLY|O_CREATE|O_EXCL` (`ErrCredentialExists` on existing `auth.json`, `f.Sync()` + dir sync); `ValidateArgon2Params` & `ValidateCredentialRecord` bound Time/Memory/Threads/KeyLen/salt/digest before `argon2.IDKey`; `SessionStore` & `RateLimiter` enforce `DefaultMaxSessions=64` and `DefaultMaxRateLimitKeys=1024` with expired cleanup & oldest eviction.
  2. `internal/activity/logger.go`: `recoverLastSequence` scans active + rotated `activity.jsonl.1..N` checking `scanner.Err()`; `Log` checks `Write`, `f.Sync()`, and `f.Close()`.
  3. `cmd/dropdock/main.go`: `ReadHeaderTimeout: 10s`, `ReadTimeout: 30s`, `WriteTimeout: 30s`, `IdleTimeout: 60s`, `MaxHeaderBytes: 1 MiB` with documented `DD-026` streaming `http.ResponseController` policy; added `--allowed-origin`.
  4. `internal/httpapi/server.go`: `isAllowedOrigin` rejects headerless (`!Origin && !Referer`) mutating requests in `!DevHTTP` production mode.
  5. `.gitignore` & `web/tsconfig.tsbuildinfo`: Removed `web/tsconfig.tsbuildinfo` from Git and added `*.tsbuildinfo` to `.gitignore`.
- **Verification commands:**
  - `cd web && npm ci && npm run build`: `PASS` (`0` errors, JS `60.84 kB` gzipped).
  - `GOCACHE=/tmp/go-build gofmt -l cmd internal web` & `go vet ./...`: `PASS`.
  - `GOCACHE=/tmp/go-build CGO_ENABLED=1 go test -race -count=1 -v ./...`: `PASS` (all 13 tests across `activity`, `auth`, `config`, `httpapi`).
  - `GOCACHE=/tmp/go-build CGO_ENABLED=0 go build` (`darwin/arm64` 9.5M & `linux/amd64` 10M): `PASS`.

## E-016 — DD-033 P0/P1 independent-review corrections verification

- **Task / Gate:** `DD-033` follow-up remediation (Stage B / G2)
- **Date/time:** `2026-12-16T22:15+05:30` (`2026-12-16T16:45Z`)
- **Branch:** `fix/dd-024-security-hardening` (remediation commit on top of `8355990`)
- **Environment:** macOS (MacBook Air M4, `darwin/arm64`), `go version go1.27.5 darwin/arm64`
- **P0/P1 remediations implemented & verified:**
  1. **P0-1 (`internal/auth/auth.go`):** `InitAuth` creates `os.CreateTemp(stateDir, "auth.json.tmp-*")` (`0600`), writes/syncs/closes temp file, publishes atomically via `os.Link` (failing with `ErrCredentialExists` if `auth.json` exists), removes temp file, and calls `syncDir(stateDir)` propagating errors. Added `TestInitAuth_FailedPublishCleanup`.
  2. **P0-2 (`internal/auth/auth.go`, `internal/httpapi/server.go`):** Replaced `Allow`/`RecordFailure` with atomic `ReserveAttempt` enforcing per-key, global (`globalMaxFails`), and bounded key-map limits (single oldest-key eviction, global window unaffected by key churn); added `authSem` (`DefaultMaxConcurrentArgon2 = 2`) bounding concurrent Argon2id verifications; documented `127.0.0.1` `RemoteAddr` behind Tailscale Serve (ignoring forwarded IP headers). Added `TestRateLimiter_ConcurrentAndKeyChurn`.
  3. **P0-3 (`internal/activity/logger.go`):** Added `syncDir` on active-log creation and rotation (propagating open/sync/close errors) and `bufio.Reader` recovery tolerating incomplete trailing JSONL records at EOF. Added partial-record recovery test in `logger_test.go`.
  4. **P1 (`internal/auth/auth.go`, `internal/config/config.go`, `cmd/dropdock/main.go`, `internal/httpapi/server.go`):** `SessionStore.Create` returns `ErrTooManySessions` (`503`) without evicting active sessions; `Config.Validate` enforces canonical `https://<host>` `AllowedOrigins` in prod; `MaxHeaderBytes` reduced to `64 KiB`; added Argon2/salt boundary tests and session capacity test.
- **Verification commands (after final edit):**
  - `gofmt -l cmd internal web`: `PASS` (clean).
  - `GOCACHE=/tmp/go-build go vet ./...`: `PASS`.
  - `GOCACHE=/tmp/go-build CGO_ENABLED=1 go test -race -count=1 ./...`: `PASS` (all 17 tests across `activity`, `auth`, `config`, `httpapi`).
  - `GOCACHE=/tmp/go-build CGO_ENABLED=0 go build` (`darwin/arm64` 9.5M & `linux/amd64` 10M): `PASS`.

## E-017 — DD-033 final P1/P2 independent-review corrections verification

- **Task / Gate:** `DD-033` (`IN_REVIEW`, Stage B / G2)
- **Date/time:** `2026-12-16T22:50+05:30` (`2026-12-16T17:20Z`)
- **Branch:** `fix/dd-024-security-hardening` (remediation commit on top of `73a562c`)
- **Environment:** macOS (MacBook Air M4, `darwin/arm64`), `go version go1.27.5 darwin/arm64`
- **P1/P2 corrections verified:**
  1. **P1 (`internal/activity/logger.go`):** Added `repairActiveLog()` during `NewLogger` startup to truncate invalid incomplete trailing fragments to the last valid newline (or finish valid unterminated records with `\n`) and `Sync()` before allowing appends. Added `TestLogger_RepairIncompleteTailAndMonotonicRestart`.
  2. **P1 (`internal/httpapi/server.go`, `internal/auth/auth.go`):** Reordered `handleLogin` so payload decode/EOF validation, `LoadCredential`, and `authSem` acquisition happen *before* `ReserveAttempt` (malformed `400` and busy `503` no longer consume attempts, and `defer` releases `authSem` on every exit path). Renamed `globalMaxFails` -> `globalMaxAttempts`. Added `TestLoginReservationOrdering_MalformedAndSemaphoreBusy`.
  3. **P2 (`internal/activity/logger.go`):** `rotateLocked()` tracks partial mutations, propagates unexpected `os.Stat` errors, and calls `syncDir` preserving both rename and sync errors via `errors.Join`. Rejected `maxFiles < 2` in `NewLogger` (`0` defaults to `5`). Added `TestLogger_MaxFilesValidationAndBoundedRotation`.
  4. **P2 (`internal/config/config.go`, `internal/httpapi/server.go`):** Added `ParseCanonicalOrigin` rejecting userinfo, opaque URLs, paths (on `Origin`), queries, fragments, and trailing slashes. Added positive/negative tests in `config_test.go` and `server_test.go`.
- **Verification commands (after final edit):**
  - `gofmt -l cmd internal web`: `PASS` (clean).
  - `GOCACHE=/tmp/go-build go vet ./...`: `PASS`.
  - `GOCACHE=/tmp/go-build CGO_ENABLED=1 go test -race -count=1 -v ./...`: `PASS` (all 20 tests across `activity`, `auth`, `config`, `httpapi`).
  - `GOCACHE=/tmp/go-build CGO_ENABLED=0 go build` (`darwin/arm64` 9.5M & `linux/amd64` 10M): `PASS`.

## E-018 — DD-033 final v2 review corrections verification

- **Task / Gate:** `DD-033` (`IN_REVIEW`, Stage B / G2)
- **Date/time:** `2026-12-16T23:20+05:30` (`2026-12-16T17:50Z`)
- **Branch:** `fix/dd-024-security-hardening` (remediation commit on top of `97892da`)
- **Environment:** macOS (MacBook Air M4, `darwin/arm64`), `go version go1.27.5 darwin/arm64`
- **Fixes verified:**
  1. **P1 (`internal/activity/logger.go`):** `Log()` captures `preSize`, checks both `n != len(line)` and `writeErr != nil`, closes `f`, rolls back via `truncateAndSync` (`rollbackFn`), decrements `seq` on successful rollback, or marks `unhealthy=true` (preserving joined `writeErr` + `rollbackErr`) and rejects subsequent appends. Added `TestLogger_PartialWriteRollback` and `TestLogger_PartialWriteFailedRollbackMarksUnhealthy`.
  2. **P2 (`internal/auth/auth.go`):** `initAuthWithHooks` calls `syncDir(stateDir)` immediately after `os.Link` publication (before `removeFn`), and returns `ErrTempCleanupFailed` if temp cleanup fails so callers can distinguish durable publication from failed publication. Added `TestInitAuth_TempCleanupFailureAfterDurablePublish`.
  3. **P2 (`internal/config/config.go`):** `ParseCanonicalOrigin` validates non-empty hostnames, rejects empty ports, validates explicit ports in `1-65535`, and preserves bracketed IPv6 origins (`[::1]`, `[::1]:8443`). Added positive/negative tests in `config_test.go`.
- **Verification commands (after final edit):**
  - `gofmt -l cmd internal web`: `PASS` (clean).
  - `GOCACHE=/tmp/go-build go vet ./...`: `PASS`.
  - `GOCACHE=/tmp/go-build CGO_ENABLED=1 go test -race -count=1 -v ./...`: `PASS` (all 23 tests across `activity` 5, `auth` 10, `config` 3, `httpapi` 5).
  - `GOCACHE=/tmp/go-build CGO_ENABLED=0 go build` (`darwin/arm64` 9.5M & `linux/amd64` 10M): `PASS`.

## E-019 — DD-033 final v3 review corrections verification

- **Task / Gate:** `DD-033` (`IN_REVIEW`, Stage B / G2)
- **Date/time:** `2026-12-16T23:37+05:30` (`2026-12-16T18:07Z`)
- **Branch:** `fix/dd-024-security-hardening` (remediation commit on top of `956f92b`)
- **Environment:** macOS (MacBook Air M4, `darwin/arm64`), `go version go1.27.5 darwin/arm64`
- **Fixes verified:**
  1. **P1 (`internal/activity/logger.go`):** `f.Sync()` failure now routes through `handleUncertainWrite`: closes `f`, rolls back via `rollbackFn` (`truncateAndSync`), decrements `seq` only after confirmed rollback, or marks `unhealthy=true` (preserving joined sync + rollback errors) and rejects subsequent writes. Added `TestLogger_SyncFailureRollbackAndRecovery`.
  2. **P2 (`internal/activity/logger.go`):** Added `pendingDirSync` state. When rollback succeeds on a newly created active log (initial creation or post-rotation), `syncDirFn(l.stateDir)` runs; any dir-sync failure sets `pendingDirSync=true` and propagates the error so the next successful `Log()` retries `syncDirFn`. Added `TestLogger_FirstWriteRollbackSyncsDir`.
- **Verification commands (after final edit):**
  - `gofmt -l cmd internal web`: `PASS` (clean).
  - `GOCACHE=/tmp/go-build go vet ./...`: `PASS`.
  - `GOCACHE=/tmp/go-build CGO_ENABLED=1 go test -race -count=1 -v ./...`: `PASS` (all 25 tests across `activity` 7, `auth` 10, `config` 3, `httpapi` 5).
  - `GOCACHE=/tmp/go-build CGO_ENABLED=0 go build` (`darwin/arm64` 9.5M & `linux/amd64` 10M): `PASS`.

## E-020 — DD-033 approved & closed; DD-025 marked READY

- **Task / Gate:** `DD-033` (`DONE`, Stage B / G2) → `DD-025` (`READY`, Stage B / G3)
- **Date/time:** `2026-12-16T23:42+05:30` (`2026-12-16T18:12Z`)
- **Approved commit:** `8b7b0cb` on branch `fix/dd-024-security-hardening`
- **Reviewer:** ChatGPT independent code review (`APPROVED`).
- **Non-blocking follow-up recorded:** In `internal/activity/logger.go` (`Log()`), if `f.Close()` returns an error after a successful `f.Sync()` on a newly created active log, `syncDirFn` is skipped for that call; track as a minor follow-up without blocking `DD-025`.

## Future evidence template

For each test record: evidence ID, requirement/AC IDs, commit SHA, date/time, machine/OS, exact command, exit code, stdout/stderr artifact path, test data, duration, measured values, pass/fail, reviewer and known limitations. Do not paste secrets or personal file contents.


