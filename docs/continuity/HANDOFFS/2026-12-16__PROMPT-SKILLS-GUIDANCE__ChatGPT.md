# Handoff — prompt and skill guidance correction

- **Date:** 2026-12-16
- **Change type:** Documentation consistency and agent onboarding
- **Project pack:** v1.2.1
- **Application implementation:** Not started; no source code added.

## Changes made

- Corrected `START_HERE_FOR_IDE.md` and `docs/11-web-first-mvp-and-roadmap.md` to state that the pack contains documentation only and no Go prototype.
- Clarified that `prompts/07-first-mvp-ide-execution.md` is a read-only DD-001 discovery/architecture-gate prompt, not authorization to code.
- Removed a reference to a non-bundled `implement-task` skill from `prompts/04-implement-one-task.md`.
- Added `docs/14-agent-prompt-and-skill-usage.md` with file bundles for IDE agents vs standalone models, prompt sequence and skill routing.
- Updated skill routing and reviewer instructions to distinguish bundled project skills from globally installed skills.

## Verified repository state

- No application source code was added.
- DD-001 remains the only READY task.
- ADR-009 remains PROPOSED and requires explicit human acceptance before implementation.
- The project context graph is a navigation index; canonical requirements, task status, evidence and handoffs remain the source of truth.

## Next action

Open the canonical DropDock folder in the chosen IDE and run `prompts/07-first-mvp-ide-execution.md` for read-only DD-001 discovery. Use the exact document bundle in `docs/14-agent-prompt-and-skill-usage.md`. Do not implement until discovery is reviewed and the owner accepts the architecture.
