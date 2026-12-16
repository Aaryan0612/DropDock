# Work handoff — scope reset and web-first MVP docs — ChatGPT

- **Handoff ID:** `2026-12-16T1055Z__SCOPE-RESET__ChatGPT`
- **Created:** 2026-12-16T10:55:00Z
- **Agent / model / IDE:** ChatGPT documentation and verification pass
- **Branch:** N/A — no Git repository detected
- **Starting commit:** no Git repository
- **Ending commit:** uncommitted documentation changes; no Git metadata
- **Task status:** READY (DD-001 remains the next IDE task)
- **Risk level:** MEDIUM (architecture proposal only; no HP changes)

## 1. Goal and scope

Record the user's clarified three-device topology, define a narrower DropDock web-first MVP, add explicit IDE-agent execution/review boundaries, and explain that hosting personal applications/websites on the HP is a separate workstream. Deliver documentation/specifications only; no application source code is included.

## 2. Repository/environment observed

- Workspace: documentation pack under `/mnt/data/DropDock` in the assistant container.
- Application source: none included in the final deliverable; no language/toolchain is selected.
- Git: `.git` metadata absent; no branch/commit exists in this workspace.
- Relevant skills read from the original pack: project-continuity, security-review and ui-quality-review.

## 3. Work completed

| Change | Files | Why |
|---|---|---|
| Recorded three-device roles and explicit product non-goals | `docs/10-device-topology-and-scope.md` | Stop treating DropDock as a unified desktop/remote-control tool |
| Defined web-first MVP and phased roadmap | `docs/11-web-first-mvp-and-roadmap.md`, `specs/0002-web-first-mvp/spec.md` | Prioritize a working storage workflow before advanced transfer/native features |
| Documented separate HP self-hosting workstream | `docs/12-self-hosting-on-the-hp.md` | Answer website/app hosting question without expanding DropDock scope |
| Defined implementation/review roles and evidence requirements | `docs/13-agent-execution-and-review-contract.md` | IDE writes app code; ChatGPT reviews architecture/diffs/evidence |
| Proposed web-first architecture decision | `docs/decisions/ADR-009-web-first-hp-hosted-mvp.md` | Resolve Tauri/Rust scope conflict without silently accepting it |
| Updated root agent instructions, entry prompt, architecture, product brief, README, tasks/evidence/state and graph | Refer to current repository paths | Make the new project context authoritative and discoverable |

The final deliverable is documentation/specifications only. No application source code is included.

## 4. Commands and verification

- No application build or test was run for this documentation-only update.
- Git inspection established that `.git` metadata is absent in this workspace; no branch/commit provenance is available.
- Documentation validation (Markdown fence/link/path checks and archive integrity) is performed during packaging and recorded in the final response, not treated as application verification.

## 5. Decisions and rationale

- Confirmed device roles: Mac main workstation, Windows secondary compute, HP storage/server only.
- Proposed, not accepted: web-first HP-hosted service with browser clients on Mac/Windows; Go is a leading candidate but remains unselected until architecture review. ADR-009 must be explicitly accepted/rejected by the owner before implementation scope changes.
- Existing Tauri/Rust proposal is deferred for v0.1 pending ADR-009, not silently erased.
- Public app hosting on the HP is separate from DropDock; do not add PaaS/Docker management to DropDock.

## 6. Context graph changes

Added/updated nodes for device topology, MVP roadmap, self-hosting guidance, agent execution contract, ADR-009, SPEC-0002 and this handoff. Graph updated to point to the new current-state path.

## 7. Open questions and uncertainty

- Whether the IDE agent recommends Go or another lightweight server stack after inspecting the actual workspace and available toolchains.
- Whether the product owner accepts ADR-009/web-first v0.1.
- Actual Safari folder upload behavior and Windows browser compatibility.
- Exact installed Tailscale version and Serve behavior on the real HP.
- Current HP mount identity/configuration and service account permissions must be revalidated before deployment.
- Public hosting feasibility depends on ISP public IP/CGNAT, domain, ingress and security decisions; not assessed here.

## 8. Blockers and approvals

- Blocker: DD-001 read-only IDE discovery not yet completed.
- Approval: ADR-009 requires explicit acceptance before implementation.
- Approval: any HP service install, firewall/Tailscale changes, public exposure or real user-data operations.

## 9. Remaining work

- Current task: DD-001 READY.
- Next bounded action: run `prompts/07-first-mvp-ide-execution.md` in the selected IDE in read-only mode.
- After DD-001: review findings and accept/reject ADR-009; only then activate implementation tasks.

## 10. Working-tree handoff

- Documentation files were updated/added; see `README.md`, `AGENTS.md`, `START_HERE_FOR_IDE.md`, `docs/`, `specs/` and `prompts/`.
- No application source code is included in this documentation pack.
- No Git worktree exists; preserve all files and do not assume a clean tree.
- Safe to switch to IDE: YES, for read-only discovery only.
- No application source baseline exists in this pack. Do not claim application tests/builds have passed.
