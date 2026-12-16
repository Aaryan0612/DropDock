# Cross-model continuity protocol

**Status:** Active project rule  
**Purpose:** Let Antigravity, Codex, Claude Code, DeepSeek-based IDE harnesses, and future agents continue the same work without relying on private chat history.

## Quick operational checklist

Use `SESSION-CHECKLIST.md` at the start of a session, after each meaningful task-sized iteration, before context gets low, before switching models/IDEs and before stopping for the day. For optional GSD-thread setup, see `../16-gsd-practical-usage.md`.

## The core rule

**The repository is the shared memory. Chat history is disposable.** A new model must reconstruct the current state from repository evidence and the working tree before making changes. Never assume another model's conversation, hidden memory, terminal session, or skill state is available.

## Sources of truth, in order

1. **Actual repository state:** source files, tests, manifests, lockfiles, Git history and current diff. This is what exists.
2. **Approved product and technical sources:** `docs/01-product-brief.md`, `docs/02-architecture.md`, accepted ADRs, feature `spec.md`, `plan.md`, contracts. These define what should exist.
3. **Task state:** `specs/0001-dropdock-platform/tasks.md`. This is the only canonical task-status ledger.
4. **Verification evidence:** `specs/0001-dropdock-platform/evidence.md` plus task-specific evidence. Only observed commands/results count.
5. **Continuity snapshot:** `CURRENT_STATE.md`. This is a concise index and current-state summary, not a replacement for code/specs.
6. **Append-only handoffs:** `HANDOFFS/`. These explain what a particular work iteration did, what was verified, what remains uncertain, and where to resume.
7. **Context graph:** `context-graph.json` and `context-graph.mmd`. These are navigational indexes; they never override the source files they point to.
8. **Agent skills / external memory:** useful procedures and supplementary recall, never authoritative project state.

If two sources disagree, stop and report the conflict. Resolve it in the correct canonical source; do not silently make two versions agree by copying text around.

## Files and ownership

| File | Update rule | Owner/source of truth |
|---|---|---|
| `CURRENT_STATE.md` | Overwrite after every completed meaningful iteration and before pausing/switching models | Current snapshot/index |
| `HANDOFFS/YYYY-MM-DDTHHMMZ__TASK-ID__AGENT.md` | Create a new file; never rewrite old handoffs except correcting a factual error with a note | Append-only work history |
| `context-graph.json` | Update when a node, dependency, decision, contract, task or evidence relationship changes | Machine-readable navigation graph |
| `context-graph.mmd` | Keep in sync with JSON graph | Human-readable graph view |
| `tasks.md` | Update canonical task status and dependencies | Task state only |
| `evidence.md` | Append exact command, environment, result, exit code, artifact and limitations | Verification evidence only |
| `docs/decisions/ADR-*.md` | Add/update only for consequential architecture decisions | Decision history |
| `LEARNINGS.md` | Add durable, reusable lessons at phase/milestone boundaries | Curated lessons, not session diary |

Do not create another task list, another competing architecture document, or duplicate long status summaries across files.

## Required model-start procedure

Every new model/session must:

1. Read root `AGENTS.md` and `START_HERE_FOR_IDE.md`.
2. Read this protocol and `CURRENT_STATE.md`.
3. Read the most recent handoff referenced by `CURRENT_STATE.md`.
4. Inspect `git status --short --branch`, `git log -5 --oneline`, and `git diff --stat` (plus untracked files). If no Git repository exists yet, say so; do not initialize or commit without approval.
5. Read the currently active task in `tasks.md`, its spec, plan, contracts, relevant ADRs and evidence.
6. Inspect actual source/manifests/tests. Compare them with the handoff; repository reality wins over stale prose.
7. Confirm which IDE instructions and skills were actually discovered. If skill discovery is uncertain, open the relevant `SKILL.md` explicitly or proceed without claiming it was loaded.
8. Report a concise resume brief: confirmed state, current task, uncommitted changes, verified checks, uncertainties/blockers, and the next single action.
9. Continue only a task marked `READY` or `IN_PROGRESS` with an approved scope. Do not repeat completed work merely because the previous model changed.

## Required iteration-end procedure

A meaningful iteration is a task-sized unit, a vertical slice, a completed investigation, a major review, or any pause/model switch. At the end of each iteration, the agent must:

1. Record changed files and the reason for each material change.
2. Record exact commands run, working directory, exit status, concise observed output and environment. Distinguish `PASS`, `FAIL`, `BLOCKED`, `NOT RUN` and `NOT APPLICABLE`.
3. Record tests, benchmarks and security checks with measured results. Never invent results or label a check passed if it was not executed.
4. Update `tasks.md` and `evidence.md` where appropriate.
5. Update accepted ADR/spec/plan/contracts if and only if approved reality changed; explain the change and review impact.
6. Update `CURRENT_STATE.md` with the current task, state, latest handoff path, verified facts, open doubts, blockers and next action.
7. Create a new append-only handoff using `HANDOFF_TEMPLATE.md`.
8. Update both context graph representations if the project's structure, dependency, decision or task relationships changed. A routine typo fix does not require graph churn.
9. Run the relevant docs/link/schema checks and `git diff --check` if Git is available.
10. Leave the working tree understandable. Do not hide uncommitted files or claim a clean state if it is not clean.

## Model-switch protocol

Before Antigravity stops, Codex starts; before Codex stops, DeepSeek starts; or whenever context is low:

- Finish or safely pause the current atomic task.
- Write the iteration handoff and update `CURRENT_STATE.md`.
- Preserve all uncommitted work; explicitly list it. Do not discard changes to make the tree look clean.
- If the work is ready for another model, provide the exact next-task prompt from `prompts/CONTINUE_FROM_HANDOFF.md`.
- Prefer a Git commit at a verified checkpoint when the human has authorised commits. If commits are not authorised, leave a clear diff and list it in the handoff.
- Never have two agents edit the same working tree concurrently. Use separate Git branches/worktrees for parallel agents; otherwise serialize execution.

## Context graph rules

The graph must describe **relationships**, not duplicate whole documents. Nodes should identify specs, ADRs, tasks, contracts, code modules, tests, operations, risks, and evidence. Edges should use explicit types such as `defines`, `implemented_by`, `depends_on`, `verified_by`, `constrained_by`, `supersedes`, `blocks`, and `documents`.

Every graph node must include a stable ID, type, title, repository-relative path (when applicable), status and last-verified commit or timestamp. Every edge must point to existing node IDs. Add `source`/`evidence` references for factual nodes. Do not store secrets, credentials, private tokens, full local personal paths or file contents in the graph.

The graph is an index. A model must open the referenced artifact before relying on its content. If the graph is stale, update it from repository reality and record that repair in the handoff.

## What must never be put in context artifacts

- Passwords, API keys, OAuth refresh/access tokens, private keys, recovery codes or session cookies.
- Unredacted command output containing credentials or sensitive personal data.
- Claims that are not backed by source, command output or an explicitly labelled assumption.
- A model's chain-of-thought or private reasoning. Record concise decisions, rationale, evidence and unresolved questions instead.

## Definition of a good handoff

A different model, with no chat history, must be able to answer from the repository alone:

- What is this project and what are we trying to achieve?
- What is the exact current state of code, tests, tasks and working tree?
- What did the previous iteration actually change?
- What was verified, how, and what failed or was not run?
- Which decisions are approved versus proposed?
- What is uncertain, and what evidence would resolve it?
- What must not be changed without human approval?
- What is the next smallest safe action?

If any answer is missing, the handoff is incomplete.


## Implementation/review role boundary

The selected IDE agent is the implementation engineer and owns source changes, tests and evidence. ChatGPT or another reviewer is the architecture/review partner and should inspect diffs, outputs and criteria rather than create a parallel application implementation unless the human explicitly requests that. One agent writes a worktree at a time. See `docs/13-agent-execution-and-review-contract.md`.
