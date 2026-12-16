---
name: release-readiness
description: Audits whether a completed feature or software change is ready for a controlled release by checking acceptance, CI evidence, security, migrations, documentation, monitoring, rollback and approvals. Use before a release decision. Do not deploy automatically.
---

# Release Readiness

## Procedure

1. Read the approved spec, plan, tasks, contracts, ADRs, evidence, release notes and applicable repository instructions.
2. Confirm all required acceptance criteria are `PASS` or have an explicitly accepted waiver.
3. Confirm implementation tasks are verified, review findings are resolved or accepted, and required CI checks are green.
4. Inspect dependency/lockfile changes, secrets/configuration, permissions, data handling, API compatibility and generated artifacts.
5. For migrations, confirm ordering, backup, idempotency, rollback or recovery, and test evidence.
6. Confirm setup/deployment instructions, changelog/release notes, API docs, runbooks and support notes are current.
7. Confirm monitoring, alerts, logs, dashboards, health checks and rollback triggers for production changes.
8. List all remaining risks, skipped checks, manual steps and required human approvals.
9. Produce a release checklist and recommendation. Do not execute deployment, publishing, production writes or irreversible operations unless the user explicitly authorizes the specific target and action.

## Output

- Release candidate and commit/version, if known.
- Acceptance and CI status.
- Security/data/migration status.
- Documentation and operational readiness.
- Rollback/recovery readiness.
- Open risks and required approvals.
- Decision: `READY FOR HUMAN APPROVAL`, `NOT READY`, or `BLOCKED`.

## Constraints

Never infer production readiness from a successful local build. Never deploy or publish on the basis of this skill alone.
