---
name: implement-task
description: Implements one approved, bounded software task from its spec and plan, including focused tests and evidence. Use when a task is marked READY and has clear acceptance criteria. Do not use to invent or expand requirements.
---

# Implement One Approved Task

## Preconditions

- A task ID exists in the current feature's `tasks.md`.
- The task is `READY` or explicitly authorized by the user.
- The approved spec, plan and relevant contracts are available.

If these conditions are not met, stop and report what is missing. Do not invent approval.

## Procedure

1. Read `AGENTS.md`, applicable scoped rules, the approved `spec.md`, `plan.md`, the selected task, contracts, relevant ADRs and prior evidence.
2. Inspect affected source files and existing tests. Check repository status and preserve user changes.
3. Confirm task scope, non-goals, file ownership, interfaces and verification commands. Identify conflicts before editing.
4. Mark the task `IN_PROGRESS` and state the intended change and material risks.
5. Add or update tests for the required behavior. Prefer red-green-refactor when practical.
6. Implement the smallest complete change using existing project patterns. Avoid unrelated refactors and unapproved dependencies.
7. Run focused tests and relevant lint/type/build checks. Fix failures caused by the change.
8. Review the diff for accidental files, secrets, debug code, scope creep and compatibility issues.
9. Update relevant docs/contracts if the approved implementation changes their content. Record exact verification evidence.
10. Mark the task `IN_REVIEW` or `VERIFIED` only when the corresponding state is justified. Do not mark `DONE` before acceptance and review gates are satisfied.

## Stop conditions

Stop and report if requirements conflict with the code, a contract is missing, scope must expand, a destructive operation is needed, or a security/privacy issue is discovered. Do not deploy, push, publish, modify production data, or perform external writes without explicit authorization.

## Handoff format

- Task ID and outcome.
- Files changed and why.
- Requirement/acceptance IDs addressed.
- Tests and commands actually run, with results.
- Review status and unresolved findings.
- Known limitations or checks not run.
- Next safe action.
