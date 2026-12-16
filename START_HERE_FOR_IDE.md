# Start Here — DropDock IDE instructions

Use this as the first instruction in Codex, Antigravity, Claude Code or another repository-aware IDE.

## Product context

The user's real topology is MacBook Air M4 (primary workstation), Windows desktop (secondary compute workstation), and HP Zorin OS laptop (storage/server only). DropDock should not unify the desktops. The recommended v0.1 is a web application served by the HP and used through browsers on Mac and Windows. Existing Samba remains separate for Finder/Explorer. See `docs/10-device-topology-and-scope.md`.

## Mandatory first task: DD-001 read-only discovery

```text
TASK ID: DD-001
MODE: READ-ONLY. Do not edit or delete files, install packages, contact the HP, start listeners, access network endpoints, change services, alter host configuration, run benchmarks or touch real user data.

Read AGENTS.md, this file, the user's engineering playbook, product/architecture/security/operations/UI docs (including `docs/15-visual-design-and-performance-quality-bar.md` before any UI implementation), ADRs, SPEC-0001 and SPEC-0002, plan, canonical task ledger, contracts, evidence and relevant skills. Inspect the actual repository tree, any source code (if present), tests, manifests, toolchains, actual IDE skill discovery and Git state.

The documentation pack contains no application source code. Inspect the actual canonical IDE workspace and repository tree; do not assume code exists or that this documentation folder is the code repository. If source code exists elsewhere in the workspace, identify its exact path and inspect it. If no source exists, say so plainly. Inspect the available toolchains, browser targets, local development environment, IDE-discovered skills and Git state. Run only safe read-only discovery commands and baseline checks that do not install packages, start listeners, access the HP, change host configuration or touch user data.

Report the actual files and tools found, any documentation contradictions, architecture options and risks, whether ADR-009 web-first is appropriate for v0.1, and the evidence needed before implementation. Do not implement. If .git metadata is absent, report it; do not initialize Git without approval.
```

## GSD thread setup

The owner may invoke `/gsd-thread` in the IDE skill picker/chat to create or resume a thread named `DropDock — product development`. Read `docs/16-gsd-practical-usage.md` first. The GSD thread is a convenience only; repository handoffs and `CURRENT_STATE.md` remain authoritative. Do not create a second GSD project, phase plan or task ledger.

## Architecture gate

`docs/decisions/ADR-009-web-first-hp-hosted-mvp.md` is PROPOSED, not accepted. The prior Tauri/Rust direction is deferred for v0.1 but not erased. After DD-001, present the architecture recommendation and wait for the product owner's explicit acceptance before implementation.

## Implementation after acceptance

Use `prompts/04-implement-one-task.md` with the exact approved task ID. Work only on the single next task marked READY. Start with a disposable local directory and loopback-only development. Actual HP deployment, Tailscale configuration, firewall/service changes and user-data access require separate explicit approvals.

## Approval gates

| Gate | Exit evidence | Approval |
|---|---|---|
| G0 Discovery | Source/toolchain/security baseline | Human |
| G1 MVP architecture | ADR-009 and SPEC-0002 accepted or explicitly rejected | Human |
| G2 Local safe path | Browse/create/upload/download/conflict/path tests on disposable data | Reviewer + human |
| G3 Storage guard | Missing/wrong/read-only HDD fails closed | Independent reviewer + human |
| G4 Browser workflow | Real Mac Safari and Windows Chrome/Edge test | Human |
| G5 Private remote access | Tailscale-only HTTPS, app auth, no public exposure | Human |
| G6 Recovery/performance | Interrupted transfer, large-file and small-file measurements | Reviewer + human |
| G7 Operations | Service install/rollback, backup/restore and runbook | Human |

## Non-negotiable rules

- No public listener, public SMB, Tailscale Funnel, public relay or router port forwarding.
- No arbitrary shell/remote command API.
- No delete, Move or overwrite in v0.1.
- Fail closed if the intended HDD is absent, wrong, read-only or unhealthy.
- Never silently write into the NVMe mountpoint when the HDD is missing.
- Never buffer whole large files/trees in memory.
- No fake progress/speed/ETA/online state.
- Preserve Samba and Tailscale existing setup unless specifically approved changes are reviewed.
- Never install/enable services or change UFW, fstab, lid/power, router or Tailscale config without explicit approval.
- Record exact commands, environment, outputs and limitations in `evidence.md`.

## Cross-model continuity

At every meaningful task-sized iteration, before context gets low, before switching IDE/model and before stopping for the day, follow `prompts/CREATE_HANDOFF.md` and `docs/continuity/SESSION-CHECKLIST.md`. Update canonical task/evidence files, `docs/continuity/CURRENT_STATE.md`, append a new handoff, and update the graph if relationships changed. Next model reads `prompts/CONTINUE_FROM_HANDOFF.md`. Repository files and actual source outrank chat history. This protects work already written to the repository; it cannot recover unsaved buffers or hidden chat state after a crash.

For DeepSeek or any model without repository access, inject `AGENTS.md`, `CURRENT_STATE.md`, latest handoff, active task/spec, relevant ADR/contracts/evidence and the continuity skill explicitly.

- `prompts/09-independent-reviewer.md` — prompt for ChatGPT or another independent reviewer.
