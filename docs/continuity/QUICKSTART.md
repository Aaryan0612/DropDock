# Cross-model continuity — 60-second operating guide

## One-time setup

1. Extract the DropDock pack into one canonical project folder, for example `~/Projects/DropDock`.
2. Open that exact folder in Antigravity, Codex and any other local IDE. Do not maintain separate manually copied working folders.
3. Run DD-001 read-only discovery first. After the human approves the baseline, initialize/use one Git repository and make a baseline commit. Add a private remote only if desired; never commit secrets or personal data.
4. Confirm each IDE reads `AGENTS.md`. Confirm each IDE can read `.agents/skills/project-continuity/SKILL.md`. DeepSeek API/chat does not automatically get local filesystem access; its host must attach or inject the required files.

## Optional GSD thread (same workstream)

Use `/gsd-thread` in a supported IDE to create or resume one thread named `DropDock — product development`. See `docs/16-gsd-practical-usage.md`. This is optional convenience; it does not synchronize every provider chat and does not replace repository handoffs. Do not create a parallel GSD project or task ledger.

## When starting with a new model

Give it `prompts/CONTINUE_FROM_HANDOFF.md`. The model must read:

- `AGENTS.md`
- `docs/continuity/README.md`
- `docs/continuity/CURRENT_STATE.md`
- The latest linked file in `docs/continuity/HANDOFFS/`
- `specs/0001-dropdock-platform/tasks.md`
- The active task's `spec.md`, `plan.md`, contracts, ADRs and `evidence.md`
- `.agents/skills/project-continuity/SKILL.md`

It must inspect the actual working tree and report what it found before changing anything.

## When switching Antigravity → Codex → DeepSeek

1. Ask the outgoing model to follow `prompts/CREATE_HANDOFF.md`.
2. It updates canonical task/evidence files, `CURRENT_STATE.md`, appends a new handoff and updates the graph if relationships changed.
3. Preserve uncommitted changes in the same shared working tree. Prefer a verified Git commit at a logical checkpoint when commits are approved.
4. Open the same repository in the next IDE and give it `prompts/CONTINUE_FROM_HANDOFF.md`.
5. Do not ask the new model to redo completed tasks. It must inspect the repo and only continue the next `READY`/approved `IN_PROGRESS` task.

## Same computer vs different computer

- **Same Mac, different IDEs:** open the same repository folder. Files are the shared memory. Do not run agents concurrently against the same working tree.
- **Different computers:** push approved commits to a private Git remote, then pull/clone on the next machine. Transfer uncommitted work only through an explicitly chosen secure method; do not assume a handoff markdown contains the code diff.
- **DeepSeek in a remote chat without filesystem access:** attach `AGENTS.md`, `CURRENT_STATE.md`, latest handoff, active task/spec/plan/contracts/evidence, and the continuity skill. Ask it to return a patch or proposed changes; apply and verify them in the canonical repo. A model endpoint cannot inspect local files unless the IDE/harness supplies them.

## Cadence

Follow `SESSION-CHECKLIST.md`. Create a handoff after each task-sized iteration, before a model/tool switch, before context gets low, and before stopping for the day. Do not create one for every terminal command or tiny UI click. Use one append-only handoff per meaningful work iteration.

## Avoid parallel duplication

- `tasks.md` is the only task-status source.
- ADRs are the only accepted decision records.
- `evidence.md` records actual verification.
- `CURRENT_STATE.md` is a concise snapshot, not a second task plan.
- Handoffs are append-only narratives, not replacement specs.
- Context graph files are indexes, not source documents.
- Do not maintain an independent GSD plan/task database alongside these files unless a deliberate migration chooses one single canonical task system.
