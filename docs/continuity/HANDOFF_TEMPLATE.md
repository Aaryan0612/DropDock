# Work handoff — <TASK-ID> — <AGENT/IDE>

- **Handoff ID:** `<YYYY-MM-DDTHHMMZ>__<TASK-ID>__<AGENT>`
- **Created:** `<ISO-8601 UTC>` (also include user's local timezone if useful)
- **Agent / model / IDE:** `<name and version if known; otherwise unknown>`
- **Branch:** `<branch or N/A>`
- **Starting commit:** `<hash or no Git repository>`
- **Ending commit:** `<hash or uncommitted>`
- **Task status:** `DRAFT | READY | IN_PROGRESS | BLOCKED | IN_REVIEW | VERIFIED | DONE`
- **Risk level:** `LOW | MEDIUM | HIGH | CRITICAL`

## 1. Goal and scope

What observable outcome was this iteration trying to achieve? Link exact requirement/AC IDs and task path. State non-goals.

## 2. Repository/environment observed

- OS/tool versions:
- Relevant repo paths/modules:
- Git status summary:
- Branch/commit/diff summary:
- Instructions/skills actually discovered and read (paths, not assumptions):

## 3. Work completed

| Change | Files | Why | Requirement/AC |
|---|---|---|---|
| | | | |

Separate implemented work from investigation, proposals and generated artifacts.

## 4. Commands and operations performed

| Time | Working directory | Exact command/action | Exit/result | Evidence/artifact | Side effects/approval |
|---|---|---|---|---|---|
| | | | | | |

Redact credentials, tokens, personal data and sensitive paths. For long output, store a sanitized log under an appropriate evidence directory and link it.

## 5. Verification evidence

| Check | Exact command/procedure | Status (`PASS/FAIL/BLOCKED/NOT RUN`) | Observed result | Environment |
|---|---|---|---|---|
| Build | | | | |
| Tests | | | | |
| Security | | | | |
| Performance | | | | |
| Manual/UI | | | | |

Never infer a pass from a successful code edit. Mark unexecuted checks `NOT RUN` and explain why.

## 6. Decisions and rationale

- **Accepted decisions:** link ADRs and record concise rationale.
- **Proposed decisions:** clearly label `PROPOSED`; do not treat as approved.
- **Rejected alternatives:** link the decision record if consequential.

## 7. Context graph changes

- Nodes added/updated/removed:
- Edges added/updated/removed:
- Graph regenerated/validated:
- If no update, explain why the graph relationships did not change.

## 8. Open questions, doubts and uncertainty

| Question / uncertainty | Current hypothesis | Confidence | Evidence for/against | How to resolve | Owner |
|---|---|---|---|---|---|
| | | | | | |

Explicitly distinguish facts, inferences, assumptions and unknowns.

## 9. Blockers and risks

- Blockers:
- Security/data-integrity risks:
- Performance risks:
- Dependencies or approvals needed:

## 10. Remaining work

List only outstanding work; reference `tasks.md` rather than copying the full task list.

- Completed task IDs:
- Current task ID and status:
- Next READY task:
- Dependencies/approval gates:

## 11. Exact next action for the next model

Give one bounded, immediately executable next step, including source-of-truth files to read, permitted files to modify, commands/checks expected and stop conditions.

## 12. Working-tree handoff

- Uncommitted modified files:
- Untracked files:
- Stashes/worktrees/background processes:
- Safe to switch model? `YES/NO` and why:
- Anything the next model must NOT repeat:

## 13. Handoff quality check

- [ ] Current repository state was inspected, not inferred from chat.
- [ ] Exact task and status match `tasks.md`.
- [ ] Changes and uncommitted work are listed.
- [ ] Commands, exit codes and verification results are truthful.
- [ ] Open questions and confidence are explicit.
- [ ] No secrets or private credentials are present.
- [ ] `CURRENT_STATE.md` points to this handoff.
- [ ] Context graph is updated if relationships changed.
