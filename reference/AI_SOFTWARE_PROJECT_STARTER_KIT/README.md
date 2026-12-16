# AI Software Project Starter Kit

A reusable, model-agnostic starting point for spec-driven software development with AI coding tools.

## What's included

- `AGENTS.md` — concise repository instructions and source-of-truth map. Codex and Google Antigravity currently recognize this convention.
- `.agents/skills/` — focused Agent Skills in the open `SKILL.md` folder format.
- `templates/` — reusable templates for the product brief, feature spec, technical plan, tasks, and ADRs.
- `docs/` — a short guide to adapting this kit.
- `AI_SOFTWARE_ENGINEERING_PLAYBOOK.md` — the full process and operating model.

## Use it in a new project

1. Copy the contents of this kit into the root of your repository.
2. Keep the `AGENTS.md` instructions, but customize the project map, stack, commands, security boundaries, and conventions.
3. Fill `docs/product-brief.md` and `docs/architecture.md` only with known facts. Label assumptions.
4. Create `specs/0001-first-feature/` from the templates for the first meaningful feature.
5. Confirm that your IDE actually discovers `AGENTS.md` and `.agents/skills/`. Ask the agent to list the instruction and skill files it loaded.
6. Follow: discovery → spec → plan/contracts → tasks → implementation → independent review → verification evidence → release approval.

## Use it in an existing project

Do not overwrite the project's instructions or restructure it automatically. Ask the agent to inspect the repository read-only, identify existing conventions, and merge only the useful parts of this kit. Preserve current architecture unless an approved plan changes it.

## Compatibility

- **Codex:** use root `AGENTS.md` and `.agents/skills/<skill-name>/SKILL.md`.
- **Google Antigravity:** current docs support root `AGENTS.md` and `.agents/skills/<skill-name>/SKILL.md`. Antigravity's legacy workflow files are being migrated toward Skills and Dynamic Workflows.
- **DeepSeek or another model through an IDE/API runtime:** the model itself does not discover local folders. The IDE, CLI, or harness must load these instructions and provide the relevant skill files to the model.
- **Other hosts:** verify their supported instruction/skill locations and add a thin adapter if needed. Keep one canonical source; do not create independently edited copies.

## Keep it lean

Do not create every possible file or add agents for their own sake. Use the smallest structure that supports traceability and verification. Turn repeated procedures into skills only after they prove useful.

See `AI_SOFTWARE_ENGINEERING_PLAYBOOK.md` for the complete lifecycle, approval gates, task prompt contract, model routing, and Definition of Done.
