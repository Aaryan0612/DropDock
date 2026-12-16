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

## Future evidence template

For each test record: evidence ID, requirement/AC IDs, commit SHA, date/time, machine/OS, exact command, exit code, stdout/stderr artifact path, test data, duration, measured values, pass/fail, reviewer and known limitations. Do not paste secrets or personal file contents.


