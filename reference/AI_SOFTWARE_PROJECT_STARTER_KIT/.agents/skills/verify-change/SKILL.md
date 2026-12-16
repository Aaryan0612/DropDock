---
name: verify-change
description: Verifies an implemented software change against its approved acceptance criteria and technical plan, runs relevant checks, and records reproducible evidence. Use after implementation or before review/release. Do not use to silently expand feature scope.
---

# Verify a Change

## Inputs

- Approved spec and acceptance criteria.
- Technical plan and test strategy.
- Task ID and implementation diff.
- Project setup and verification commands.

## Procedure

1. Read the source-of-truth files and identify the exact requirements and acceptance criteria being verified.
2. Inspect the diff and identify affected components, interfaces, data, permissions and risks.
3. Determine the applicable checks from the plan. Do not invent project commands.
4. Run focused unit tests first, then applicable integration, contract, end-to-end, lint, format, typecheck and build commands.
5. For UI changes, run the app and verify relevant user journeys, responsive states and accessibility basics where tools permit.
6. For data/security-sensitive changes, verify validation, authorization, migration behavior, rollback/recovery and sensitive logging where applicable.
7. Record exact commands, environment, observed result, failures, skipped checks and limitations in `evidence.md`.
8. Map each acceptance criterion to `PASS`, `FAIL`, `BLOCKED` or `NOT VERIFIED`, with evidence.
9. If a failure is caused by the change, report it to the implementer or fix it only when explicitly assigned. Do not mask failures or weaken tests to obtain a pass.

## Output

A concise verification report with:

- Scope and requirement IDs checked.
- Commands run and exact outcomes.
- Acceptance criteria status.
- Failures and likely causes.
- Checks not run and why.
- Remaining risk and recommended next action.

## Evidence rules

- Never claim a check passed without executing it and observing the result.
- Distinguish a test failure from an environment/setup failure.
- Never claim full verification when only focused tests were run.
- Preserve logs or artifacts when they provide useful reproducible evidence.
