# Repository instructions

This file is the concise entry point for AI coding tools. The repository is the source of truth; do not depend on private chat history.

## 1. Before doing work

1. Read this file and any applicable nested `AGENTS.md` files.
2. Inspect the existing repository, manifests, source, tests, and relevant documentation before proposing changes.
3. Identify the authoritative spec, plan, task, contracts, and evidence for the requested work.
4. Report contradictions, missing requirements, and material assumptions. Never invent project facts.
5. Preserve established stack, conventions, and architecture unless an approved change says otherwise.

## 2. Source-of-truth map

- `docs/product-brief.md`: product problem, users, goals, non-goals.
- `docs/architecture.md`: current architecture and boundaries.
- `docs/decisions/`: accepted architecture decisions and rationale.
- `specs/<id>/spec.md`: required observable behavior and acceptance criteria.
- `specs/<id>/plan.md`: approved technical design and implementation strategy.
- `specs/<id>/tasks.md`: task breakdown, dependencies, and status.
- `specs/<id>/contracts/`: agreed API, schema, event, and integration contracts.
- `specs/<id>/evidence.md`: commands run, observed results, skipped checks, and limitations.
- `.agents/skills/`: reusable procedures. Load the relevant skill when its description matches the task.

Do not duplicate these sources. If they conflict, stop, report the conflict, and propose which file needs correction.

## 3. Engineering rules

- Specify observable behavior before substantial implementation.
- Work on one approved, bounded task at a time.
- Keep changes minimal and within scope. Avoid unrelated refactors and dependencies.
- Define API/data/event contracts before parallel implementation.
- Prefer simple, explicit architecture and existing project patterns.
- Validate inputs at system boundaries; handle errors and authorization deliberately.
- Never hardcode secrets. Use documented environment variables and safe placeholders.
- Do not expose, print, or commit credentials, tokens, private data, or production records.
- Do not execute destructive commands, production migrations, deployments, external writes, or cost-incurring actions without explicit authorization.
- Do not silently change requirements, public interfaces, dependencies, data models, or security behavior.
- Update specs, plans, contracts, docs, and tests when accepted behavior or architecture changes.

## 4. Implementation protocol

For each task:

1. Read the applicable spec, plan, task, contracts, and prior evidence.
2. Inspect affected code and existing tests.
3. State the intended change, files in scope, and risks.
4. Add or update tests; use red-green-refactor where practical.
5. Implement the smallest complete change.
6. Run focused checks, then the broader checks required by the plan.
7. Update task status and evidence with exact commands and observed results.
8. Report files changed, behavior delivered, tests run, outcomes, limitations, and next steps.

Do not mark work `DONE` unless acceptance criteria are met and verification evidence exists. If a check cannot run, record it as not verified and explain why.

## 5. Review and verification

- Treat implementation and independent review as separate activities for material changes.
- Review against requirement IDs, acceptance criteria, contracts, security, data integrity, regressions, edge cases, and maintainability.
- Run the available format, lint, typecheck, build, unit, integration, contract, and end-to-end checks that apply.
- Do not claim a check passed unless it was actually executed and its result observed.
- Fix findings in scope, then rerun affected checks.

## 6. Delegation and parallel work

Delegate only work that can be isolated. Every delegation must state its objective, source-of-truth files, scope, non-goals, file ownership, interfaces, constraints, acceptance criteria, verification commands, and report format. Do not let agents edit the same files concurrently without a deliberate integration strategy. The orchestrator owns integration and final verification.

## 7. Task status

Use these states in `tasks.md`:

`DRAFT` → `READY` → `IN_PROGRESS` → `IN_REVIEW` → `VERIFIED` → `DONE`

Use `BLOCKED` when work cannot safely proceed. Explain the blocker and the action needed to unblock it.

## 8. Approval boundaries

Stop and request explicit approval before production changes, deployment, publishing, external communication, destructive data operations, irreversible infrastructure changes, credential handling, or actions that incur material cost. For security, privacy, payments, authorization, and migrations, require approved specs, plans, contracts, and rollback/recovery considerations.

## 9. Project knowledge hygiene

Keep this file concise. Add durable project-specific constraints and navigation links here; put workflows in skills; put detailed requirements in specs; put architectural rationale in ADRs. Remove obsolete instructions. Do not create empty folders or documents just to match a template.
