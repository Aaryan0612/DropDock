# Project setup guide

## First setup conversation

Give your coding agent this request:

> Read `AGENTS.md` and inspect this repository without editing application code. Identify the stack, current architecture, run/test/build commands, existing instruction files, existing specifications, and security-sensitive areas. Tell me which files you actually discovered and which skills are available. Recommend the minimum adaptation of this starter kit; do not replace existing conventions or create empty directories.

## For a new project

1. Complete `templates/product-brief.md`.
2. Create the first `specs/0001-<feature-slug>/spec.md` from `templates/spec.md`.
3. Review and approve the behavioral scope.
4. Create `plan.md` and any contracts from `templates/plan.md`.
5. Convert the plan into `tasks.md` using `templates/tasks.md`.
6. Implement one task at a time and record evidence.

## For an existing project

Start with read-only discovery. Do not assume the proposed folder structure is better than the current one. Map the existing source-of-truth files and update `AGENTS.md` to point to them. Add a new spec only for the next meaningful change.

## Skill and rule distinction

- Use a **rule/instruction** for durable constraints: architecture boundaries, security requirements, naming conventions, required tests, and commands.
- Use a **skill** for repeatable multi-step procedures: writing specs, implementing a task, testing, reviewing, or preparing a release.
- Use a **script** for deterministic operations that should not depend on model judgment.

## Completion standard

A feature is not complete because the agent says it is complete. It is complete when the acceptance criteria are verified, checks are recorded, reviews are resolved, and any release approval is obtained.
