---
name: project-discovery
description: Inspects a new or existing software repository and maps its stack, architecture, instructions, commands, tests, risks, and missing context. Use before planning changes in an unfamiliar repository. Do not use for implementing a feature.
---

# Project Discovery

## Purpose
Build an evidence-based map of the repository before proposing changes. This is read-only unless the user explicitly asks to create documentation after the discovery report.

## Procedure

1. Read root and applicable nested `AGENTS.md` files and any host-specific instruction files.
2. Inspect repository status and top-level structure. Do not overwrite uncommitted user work.
3. Inspect manifests, lockfiles, runtime/tool versions, source directories, tests, scripts, CI, environment examples, and deployment configuration.
4. Identify the actual application entry points, data stores, external integrations, authentication/authorization boundaries, and architectural patterns.
5. Determine install, run, lint, typecheck, test, build and migration commands from project files. Do not invent commands.
6. Inspect relevant code and tests for the requested area. Separate observed facts from assumptions.
7. Identify security-sensitive areas, data-loss risks, missing tests, stale docs, and conflicting instructions.
8. Report findings with file paths and exact command evidence where applicable.

## Output

- Project purpose and current state.
- Languages, frameworks, versions and package managers.
- Architecture map and important modules.
- Source-of-truth documents and instruction files discovered.
- Verified setup/run/test/build commands.
- Existing conventions to preserve.
- Relevant risks, gaps, contradictions and unknowns.
- Smallest recommended next step.

## Constraints

- Do not edit application code, dependencies, configuration, or documentation during a read-only discovery request.
- Do not assume a suggested template is mandatory.
- Do not report a test or build result unless the command was actually run.
- Do not expose secrets found in files; report only that a likely secret exists and where, without printing its value.
