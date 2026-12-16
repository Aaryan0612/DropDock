---
name: project-continuity
description: Preserve repository-grounded context across AI models, IDEs, sessions and token-window changes. Use at the start/end of meaningful iterations, before pausing or switching models, and whenever context is at risk of truncation.
---

# Project Continuity Skill

## Trigger

Follow `docs/continuity/SESSION-CHECKLIST.md` as the operational checklist for every session. It does not replace this skill; it makes the required checkpoint cadence explicit.

Use this procedure when starting work in an existing project, resuming after another model, completing a task-sized iteration, pausing, switching IDE/model, approaching context limits, or discovering a change that affects architecture/tasks/decisions.

## Start: reconstruct from repository, not chat

1. Read `AGENTS.md`, `START_HERE_FOR_IDE.md`, `docs/continuity/README.md`, `docs/continuity/CURRENT_STATE.md`.
2. Open the latest handoff referenced by `CURRENT_STATE.md`.
3. Inspect Git state (`git status --short --branch`, `git log -5 --oneline`, `git diff --stat`, untracked files). If this is not a Git repository, report that; do not initialize Git without permission.
4. Read the canonical active task, spec, plan, contracts, relevant ADRs and evidence.
5. Inspect actual code/manifests/tests. The working tree and test results outrank stale summaries.
6. Confirm which host instruction and skills were actually loaded. A skill listed in an inventory is not proof it was discovered by this IDE.
7. Give a concise resume report with facts, current task, changed/uncommitted files, completed verification, uncertainties and next bounded action.
8. Never redo completed work without a demonstrated defect or a task/spec reason.

## During work

- Work only on approved `READY`/`IN_PROGRESS` task scope.
- Keep `tasks.md` as the sole task-status ledger.
- Keep `evidence.md` factual: exact command, environment, exit code, observed result and limitations.
- Keep accepted architecture decisions in ADRs. Label proposals as proposed; do not silently approve them.
- Treat graph files as indexes, not authoritative narrative.
- Do not place secrets, credentials, private keys, tokens, personal data or chain-of-thought into continuity files.

## End: mandatory continuity checkpoint

After every task-sized iteration, before context is likely to become low, and before pausing/model switch or ending for the day:

1. Inspect the current working tree and diff.
2. Run the relevant tests/format/lint/build/security checks; record `PASS`, `FAIL`, `BLOCKED` or `NOT RUN` honestly.
3. Update the canonical task status and evidence.
4. Create a new append-only handoff in `docs/continuity/HANDOFFS/` using `HANDOFF_TEMPLATE.md`.
5. Update `CURRENT_STATE.md`: current task, last verified state, changed paths, latest handoff link, open questions, blockers and one next action.
6. Update `context-graph.json` and `.mmd` when relationships change; validate JSON and graph references.
7. Run `git diff --check` if Git is available. Do not commit/push unless authorized.
8. Report whether it is safe for the next model to continue, and identify all uncommitted work.

## Handoff quality standard

The next model has no chat history. It must be able to continue by reading the repo only. Record what changed, why, exact commands, test evidence, failures, decisions, assumptions, doubts, remaining tasks, approvals and the next action. Never write “everything is done” without criterion-level evidence.

## Cross-tool rule

Do not rely on this skill's automatic discovery. Each host must confirm it loaded this file. If DeepSeek is used through an API/runtime that cannot discover local skills, inject `AGENTS.md`, the current state, latest handoff, active task/spec/contracts and this skill text explicitly.
