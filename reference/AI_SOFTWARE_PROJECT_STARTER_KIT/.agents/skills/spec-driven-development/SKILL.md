---
name: spec-driven-development
description: Converts a product idea, feature request, or bug report into a testable specification, technical plan, contracts, and small implementation tasks. Use before substantial implementation or when requirements are unclear. Do not use for code-only edits with already approved scope.
---

# Spec-Driven Development

## Purpose
Turn intent into traceable, testable engineering artifacts before implementation.

## Required inputs

- User goal or issue.
- Repository discovery findings for existing projects.
- Relevant product brief, existing specifications, architecture docs, ADRs and constraints.

## Procedure

### 1. Resolve intent

Capture the problem, users, observable outcome, in-scope work, non-goals, deadlines, dependencies, constraints, assumptions and open questions. Ask only for decisions that materially change scope, behavior, risk or architecture. Mark all other unknowns.

### 2. Write `spec.md`

- Assign stable IDs to functional, non-functional, security and data requirements.
- Define actors, permissions, preconditions, user flows, alternate flows and error states.
- Define measurable or otherwise verifiable acceptance criteria with stable IDs.
- Cover relevant edge cases, empty/loading/success/failure states, accessibility, privacy, performance and reliability.
- State explicit non-goals and assumptions.
- Link every requirement to an acceptance criterion and proposed verification method.

### 3. Review the spec

Check that requirements describe observable behavior, not unapproved implementation choices. Resolve contradictions. Separate assumptions from facts. Do not begin application implementation while the spec is awaiting approval, unless the user explicitly requests a prototype or exploratory spike.

### 4. Write `plan.md`

After spec approval, inspect the existing codebase and describe the smallest compatible technical design: components, data model, interfaces, contracts, dependencies, security boundaries, failure handling, observability, migration, test strategy, rollout and recovery. Record consequential decisions as ADRs.

For parallel frontend/backend or service work, define and agree API/schema/event contracts before implementation.

### 5. Write `tasks.md`

Break the plan into small tasks with stable IDs, requirement/acceptance links, dependencies, file ownership, scope, non-goals, constraints, exact verification commands and evidence expectations. Avoid vague tasks such as “finish backend”.

### 6. Traceability check

Verify that every in-scope requirement maps to acceptance criteria, tasks and verification. Flag gaps. Ensure task order respects dependencies and no parallel tasks own the same files without an explicit integration plan.

## Output and approval

Summarize the spec, plan, tasks, risks, open decisions and proposed approval gate. Do not silently move from specification into implementation. For high-risk work, require human review of spec, design, contracts and rollout plan.

## Constraints

- Do not invent requirements, user research, performance targets, dependencies or architecture facts.
- Preserve current project conventions unless a documented decision changes them.
- Keep documents focused; avoid duplicating the same information across spec, plan, tasks and ADRs.
- Update the source-of-truth artifacts when approved requirements change.
