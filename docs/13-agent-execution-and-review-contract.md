# Agent execution and review contract

**Version:** 1.0.0  
**Status:** Mandatory project workflow  
**Updated:** 2026-12-16

This contract separates implementation from independent reasoning/review and prevents models from duplicating work.

## 1. Roles

### IDE implementation agent (Codex, Antigravity, Claude Code, DeepSeek through a repository-aware harness)

The selected IDE agent is the engineer. It inspects and edits the repository, implements the active task, writes tests, runs checks, records evidence and prepares a handoff. It is responsible for source-code changes.

### Architecture/review assistant (ChatGPT or another reviewer)

The reviewer is the project's reasoning, planning and verification partner. Unless the user explicitly asks otherwise, it should inspect diffs, test output, evidence, security assumptions, architecture and acceptance criteria. It must not independently create competing application implementations or edit the same files as the IDE agent.

The reviewer must not claim it executed a test unless the exact command was run in an identified environment and its result is available. The IDE agent's claim that a test passed is not enough: request the command, output, environment and relevant evidence, then independently assess what that evidence proves.

### Human product owner

The human decides product scope, accepts ADRs, approves risky operations, chooses deployment targets and authorizes publishing or exposure.

## 2. One writer at a time

- One IDE agent owns implementation in a given worktree at a time.
- Do not let Antigravity, Codex and DeepSeek edit the same worktree concurrently.
- A reviewer may inspect a read-only diff while the implementation agent pauses.
- If parallel coding is genuinely needed, use separate Git worktrees/branches and integrate through review. Do not merge by copying overlapping files blindly.
- This workspace currently has no `.git` metadata. Do not claim branch/commit provenance. The human should decide where the canonical Git repository lives and authorize initialization/publishing.

## 3. Required start procedure

Before touching code, the implementation agent must:

1. Read `AGENTS.md`, `START_HERE_FOR_IDE.md`, `docs/continuity/README.md`, `docs/continuity/CURRENT_STATE.md` and the latest handoff.
2. Read the active task, referenced spec, plan, contract, ADR, risk record and relevant skill.
3. Inspect the real source tree and current environment. Do not assume the previous model's summary is correct.
4. Report available tools and skills actually discovered by this IDE. An inventory file is not proof that an IDE loaded a skill.
5. Run baseline tests before changes when safe; record exact commands and results.
6. Identify mismatches between code, documentation and the active task. Do not silently choose a conflicting design.
7. Work only on the single next `READY` task. If its approval/dependency is missing, stop with a concise decision request and a recommended option.

## 4. Required implementation loop

For each task-sized iteration:

1. State the task ID, exact intended scope, files likely to change and risk.
2. Add or update tests before/with implementation.
3. Make the smallest complete change; do not widen scope or reformat unrelated files.
4. Run format, lint, typecheck, tests and relevant security/static checks.
5. Inspect the final diff for accidental changes, secrets, unsafe paths, unbounded buffering and fake UI state.
6. Update the task ledger and `evidence.md` with exact commands, environment, exit status, result and limitations.
7. Update the current-state snapshot and add an append-only handoff.
8. Update the context graph only if relationships or canonical paths changed.
9. Report remaining risks and the exact next task. Never mark a task DONE because code was generated.

## 5. Mandatory evidence format

Every verification entry should include:

- Date/time and environment (OS, architecture, runtime/compiler versions).
- Exact command or manual test procedure.
- Exit code / observed outcome.
- Relevant output summary or saved artifact path.
- Which requirement and acceptance criterion it verifies.
- What it does not prove (for example, Linux unit tests do not prove Mac Safari or Windows behavior).

Use `PASS`, `FAIL`, `BLOCKED` or `NOT RUN`. Do not use vague words such as "tested" without evidence.

## 6. Reviewer handoff package

When asking ChatGPT or another reviewer to assess work, provide:

1. Task ID and acceptance criteria.
2. `git diff` or exact changed-file patch (or file contents if no Git is available).
3. Test commands and complete relevant output.
4. Updated `evidence.md` entry.
5. Screenshots/recordings for UI claims.
6. Security-sensitive paths and threat assumptions.
7. Unresolved questions and the proposed next task.

The reviewer should return findings by severity, with file/line, impact, reproduction/evidence and required remediation. It should distinguish confirmed defects from unverified concerns.

## 7. Human approval required

Stop before deleting, moving, overwriting or bulk-transforming user data; changing `/etc/fstab`, UFW, Samba, Tailscale ACLs, mounts, lid/power settings or router configuration; installing/enabling system services; exposing a public endpoint; rotating credentials; publishing/signing/releases; or performing external writes. Prepare an exact plan and wait for explicit approval.

Routine local code edits, unit tests and builds inside the project worktree are within an approved implementation task. Do not conflate those with changes to the user's actual HP machine.

## 8. No duplicate work across models

The repository is the source of truth. Before doing anything, compare current source/tests, task status, evidence and latest handoff. If a feature appears complete, verify its acceptance criteria rather than rebuilding it. If the handoff and code disagree, code plus reproducible evidence wins; update the docs and explain the discrepancy.
