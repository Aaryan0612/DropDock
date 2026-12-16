# DropDock — Session and context-preservation checklist

This is the operational quick checklist for every AI agent working in this repository. It supplements `docs/continuity/README.md` and `.agents/skills/project-continuity/SKILL.md`.

## Before starting work

- [ ] Open the canonical repository root, not an isolated copy of `docs/`.
- [ ] Read `AGENTS.md` and `START_HERE_FOR_IDE.md`.
- [ ] Read `docs/continuity/CURRENT_STATE.md` and its latest linked handoff.
- [ ] Inspect Git status, recent history, diffs and untracked files. If Git is not initialized, report that; do not initialize it without approval.
- [ ] Read the active task, specification, plan, dependencies, contracts, relevant ADRs and evidence.
- [ ] Verify the exact skills available to this IDE. A listed skill is not necessarily loaded.
- [ ] State the one approved task and its scope before editing.

## During work

- Work on one bounded task at a time.
- Keep changes on disk in the canonical worktree; do not rely on chat history as the only copy.
- Do not let two agents edit the same worktree at the same time.
- Do not run destructive commands or alter the HP, firewall, Samba, Tailscale, mounts, services, router or real user data without the approval required by `AGENTS.md`.
- When a task-sized iteration is completed, checkpoint it before starting unrelated work.

## Mandatory checkpoint — after every meaningful iteration

1. Inspect the final diff and changed/untracked files.
2. Run relevant tests and checks. Record exact commands and actual results. Use `PASS`, `FAIL`, `BLOCKED` or `NOT RUN` accurately.
3. Update the canonical task ledger and evidence file.
4. Append a new handoff under `docs/continuity/HANDOFFS/` using `HANDOFF_TEMPLATE.md`.
5. Update `CURRENT_STATE.md` with the current task, verified state, latest handoff, blockers, uncertainties and one next action.
6. Update context-graph JSON and Mermaid only when relationships changed; validate both.
7. Run documentation/link checks and `git diff --check` when available.
8. Report uncommitted changes and whether the next agent can safely continue.

## Before context compaction, model/IDE switch or end of day

- Stop starting new features.
- Finish the current small operation or leave it in a safe, documented state.
- Complete the mandatory checkpoint above.
- Include exact unfinished work, files changed, tests not run, decisions awaiting approval and the next command/task.
- Tell the human the handoff path and the exact resume prompt: `prompts/CONTINUE_FROM_HANDOFF.md`.

Do not wait until the last few messages or the presumed token limit. Save after each meaningful task-sized iteration so an unexpected stop loses as little as possible.

## Recovery after an unexpected crash

1. Reopen the same repository and inspect Git status, diffs and untracked files first.
2. Read `CURRENT_STATE.md` and the latest handoff.
3. Compare the handoff with actual files. Repository state wins.
4. Identify any partially written/untracked files and incomplete operations before resuming.
5. If there is no valid recent handoff, create a recovery handoff from observable repository state. Explicitly label unknowns; do not invent what the crashed agent intended.

## What this system can and cannot save

This procedure protects durable project context and work that has been written to the repository. It cannot guarantee recovery of unsaved editor buffers, uncommitted data never written to disk, private chat history, hidden model state or an IDE crash that occurs before a checkpoint. `gsd-thread` is a convenience for resuming a workstream, not the system of record. The repository files are the system of record.
