---
name: independent-review
description: Performs a read-only, independent review of a code change against its spec, plan, contracts, security constraints and tests. Use after implementation and before merge or release. Do not use as a substitute for executing tests.
---

# Independent Code Review

## Review stance

Review the change as if the author may be wrong. Do not assume implementation intent is correct merely because code or tests exist. This skill is read-only: do not edit files.

## Procedure

1. Read `AGENTS.md`, the approved spec, plan, contracts, related ADRs and task acceptance criteria.
2. Inspect the complete diff and relevant surrounding code—not only the changed lines.
3. Trace each changed behavior to requirement and acceptance-criterion IDs.
4. Look for correctness defects, edge cases, race conditions, data loss, broken compatibility, invalid assumptions, missing authorization, privacy leaks, injection risks, unsafe parsing, weak error handling and inadequate tests.
5. Check whether abstractions, dependencies, complexity and scope are justified.
6. Check documentation, configuration, migrations and observability for consistency.
7. Do not report stylistic preferences as blockers unless they violate an established project convention or materially harm maintainability.

## Findings format

For each finding, include:

- Severity: `CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, or `INFO`.
- File and line/function.
- Requirement or invariant affected.
- Concrete impact and a realistic failure scenario.
- Evidence or reasoning.
- Specific recommended correction.

Sort findings by severity. If there are no findings, state the scope inspected and what could not be verified. Do not say “approved” if tests or required evidence are missing.

## Review completion

The review is complete when findings are recorded and the author has a clear resolution path. After fixes, review the changed diff again and require relevant tests to be rerun.
