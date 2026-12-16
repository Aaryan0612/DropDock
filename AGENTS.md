# DropDock repository instructions

This is the entry point for Codex, Antigravity, Claude Code and other repository-aware implementation agents.

## Product topology

- MacBook Air M4: primary workstation and first browser client.
- Windows desktop: secondary compute workstation and optional second browser client.
- HP 15s-gr0xxx / Zorin OS: storage/server only; expected data root `/srv/storage`.
- Samba remains the ordinary Finder/Explorer network-drive path.
- DropDock is storage/managed transfer. It is not TwinDesk, RustDesk, KVM, remote desktop, shared input or compute pooling.

Canonical details: `docs/10-device-topology-and-scope.md`.

## Before work

1. Read this file, `START_HERE_FOR_IDE.md`, `docs/continuity/README.md`, `docs/continuity/CURRENT_STATE.md` and the latest handoff.
2. Read `docs/13-agent-execution-and-review-contract.md`.
3. Inspect actual files, toolchains, tests and worktree/Git status. Repository reality outranks every handoff. This folder currently has no `.git` metadata; state that honestly and do not initialize Git without authorization.
4. Read the active task, its spec, plan, contract, ADR, evidence and relevant skills.
5. Verify which skills/instructions this IDE actually discovered. Do not claim an inventory entry was loaded unless confirmed.
6. Inspect the actual implementation workspace. This documentation pack contains no application source code; do not assume another workspace is empty or that any source is production-ready.
7. Work on one task marked `READY` only. Do not start implementation while its architecture approval gate is unresolved.

## Architecture status

- The web-first HP-hosted MVP is proposed in `docs/decisions/ADR-009-web-first-hp-hosted-mvp.md` and `specs/0002-web-first-mvp/spec.md`.
- ADR-009 requires explicit human acceptance before implementation scope changes.
- The older Tauri + Rust plan in ADR-002 is deferred for v0.1 unless the owner rejects ADR-009. Do not mix both architectures without an accepted ADR.
- Recommended v0.1: Go service on HP, browser clients on Mac and Windows, Samba kept separate, private access over Tailscale.

## Sources of truth

- Product: `docs/01-product-brief.md`
- Device boundaries: `docs/10-device-topology-and-scope.md`
- Architecture: `docs/02-architecture.md` and accepted ADRs
- MVP: `docs/11-web-first-mvp-and-roadmap.md`, `specs/0002-web-first-mvp/spec.md`
- Security: `docs/05-security-threat-model.md`
- Operations: `docs/07-operations-runbook.md`
- UI: `docs/06-ui-ux-design-system.md`, `docs/15-visual-design-and-performance-quality-bar.md`, `docs/design/`
- Task ledger: `specs/0001-dropdock-platform/tasks.md` (the only task status ledger)
- Evidence: `specs/0001-dropdock-platform/evidence.md`
- Continuity: `docs/continuity/CURRENT_STATE.md` and append-only handoffs

## Implementation rules

1. Inspect before changing. The documentation pack contains no application implementation; do not assume a prototype exists. Preserve any real source code discovered in the canonical workspace unless an accepted decision says otherwise.
2. One task-sized change per iteration. Add tests with implementation; avoid unrelated refactors.
3. Do not silently change language, architecture, APIs, digest algorithms, storage layout or network model. Record changes in an ADR and obtain required approval.
4. Use bounded streaming/backpressure. Never buffer a complete large file or tree in RAM.
5. Fail closed if `/srv/storage` is absent, wrong, read-only or not the expected mounted volume. Never write into the NVMe mountpoint as a fallback.
6. No overwrite/delete/Move in MVP. No symlink traversal or special-file transfer.
7. Bind to loopback by default. No public listener, public SMB, Funnel, router port forwarding or public relay.
8. Application authentication and authorization are required even over Tailscale. Protect browser mutation routes against CSRF/untrusted origins; no wildcard CORS.
9. No arbitrary shell, generic command execution, Docker control or arbitrary process-kill endpoint.
10. Keep service state, database and logs on NVMe; user data only under the approved storage root.
11. Do not log tokens, credentials, file contents, private keys or sensitive full paths.
12. UI state/progress must be sourced from actual backend events/bytes. No fake progress, speed, ETA or status.
13. Evaluate dependency maintenance, license, security and resource footprint; pin dependencies.
14. Mark tests passed only when actually executed and evidence is recorded.

## Human approval required

Stop before deleting/moving/overwriting user data; changing `/etc/fstab`, UFW, Samba, Tailscale policy, mounts, lid/power settings or router configuration; installing/enabling system services; exposing a public endpoint; rotating credentials; publishing/signing/releases; deployment; or external writes. Prepare an exact plan and wait for explicit, specific approval.

Local code edits, disposable test data, unit tests and local builds inside the project worktree are permitted only within the current approved task.

## Implementation versus review roles

The IDE agent is the implementation engineer: edit code, add tests, run checks and update evidence. ChatGPT/reviewer is the architect and independent reviewer: inspect diffs and evidence, identify defects and validate claims. Do not create parallel implementations or let multiple agents edit the same worktree concurrently unless separate worktrees are explicitly coordinated.

## Quality gates

- Server stack: run the selected language formatter, lint/static checks, unit tests and race/concurrency checks where supported.
- Browser: lint/typecheck/build if a frontend toolchain is adopted; automated API and browser E2E tests.
- UI quality: follow `docs/15-visual-design-and-performance-quality-bar.md`; provide screenshots, accessibility evidence and real-browser performance measurements.
- Cross-browser: real Safari on Mac and Chrome/Edge on Windows.
- Security: auth/session/CSRF, path traversal, symlink/race, bounded body, archive-bomb (when archives exist), rate limits, secret scan and dependency audit.
- Data safety: missing/wrong/read-only disk, near-full volume, conflicts, interrupted writes, power loss and recovery.
- Deployment: reviewed service account, systemd hardening, rollback, Tailscale-only HTTPS and no public ingress.

## Cross-model continuity (mandatory)

- Chat history is not project truth.
- At session start, read `.agents/skills/project-continuity/SKILL.md` and continuity files.
- After each meaningful iteration, before context gets low, and before every model/IDE switch or end-of-day stop, follow `docs/continuity/SESSION-CHECKLIST.md`: update tasks/evidence, overwrite `CURRENT_STATE.md`, append a handoff, and refresh the graph if relationships changed.
- Never store secrets, credentials, personal data or chain-of-thought in continuity artifacts.
- A handoff lists exact commands/results, tests not run, changed files, uncertainty, blockers, approvals, uncommitted state and one exact next action.
- Do not duplicate the canonical task ledger with another task system.
