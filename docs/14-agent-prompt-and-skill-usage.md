# Agent prompt and skill usage guide

**Purpose:** Tell each IDE/model exactly what to read, what prompt to run, and which installed skills to invoke without flooding the prompt or creating parallel project-management systems.

## 1. If the agent has access to the DropDock repository

Do **not** paste every Markdown file into the prompt. Open the whole project folder in the IDE so the agent can read the repository. Keep `AGENTS.md` at the repository root as the always-on instruction file where the IDE supports it.

### First session: DD-001 discovery only

Use `prompts/07-first-mvp-ide-execution.md` as the task prompt. The agent must read:

1. `AGENTS.md` and `START_HERE_FOR_IDE.md`.
2. `docs/continuity/README.md`, `docs/continuity/CURRENT_STATE.md`, and the latest handoff linked by CURRENT_STATE.
3. `AI_SOFTWARE_ENGINEERING_PLAYBOOK.md`.
4. `docs/10-device-topology-and-scope.md`, `docs/11-web-first-mvp-and-roadmap.md`, `docs/13-agent-execution-and-review-contract.md`.
5. `docs/02-architecture.md`, `docs/03-technology-research.md`, `docs/05-security-threat-model.md`, and `docs/07-operations-runbook.md`.
6. `docs/decisions/ADR-009-web-first-hp-hosted-mvp.md` and `docs/decisions/ADR-002-tauri-rust-ui.md`.
7. `specs/0001-dropdock-platform/tasks.md`, `specs/0001-dropdock-platform/evidence.md`, and `specs/0002-web-first-mvp/spec.md`.
8. Only the skill files relevant to DD-001 that the active IDE actually discovers. Report if a skill is not available; never pretend it loaded.

**DD-001 is read-only.** The deliverable is an inventory and recommendation, not code. ADR-009 is PROPOSED, not accepted. The agent must stop for human architecture approval before scaffolding.

### After the owner accepts the architecture

For each implementation iteration, use `prompts/04-implement-one-task.md` and state the exact `DD-0xx` task ID. Let the agent read that task's spec, dependencies, acceptance criteria, ADR, threat-model sections, contracts and evidence. Only one task marked `READY` may be implemented at a time.

### When asking for independent review

Use `prompts/08-prepare-review-bundle.md` in the IDE to assemble the review material. Then provide that bundle to the reviewer with `prompts/09-independent-reviewer.md`. Include the actual diff/source, exact test commands and outputs, evidence entries, and UI screenshots where applicable. A summary alone is not enough.

### When switching models or ending a meaningful iteration

Use `docs/continuity/SESSION-CHECKLIST.md` and `prompts/CREATE_HANDOFF.md`; the next model starts with `prompts/CONTINUE_FROM_HANDOFF.md`. The handoff must link the actual changed files, test evidence, task status, approvals, blockers and one next action. Never paste private chain-of-thought or credentials.

## 2. If the model cannot access the repository (for example, a standalone chat)

Attach or paste this compact context bundle:

- `AGENTS.md`
- `AI_SOFTWARE_ENGINEERING_PLAYBOOK.md`
- `docs/continuity/CURRENT_STATE.md`
- the latest handoff file linked by CURRENT_STATE
- the active task row and relevant portion of `specs/0001-dropdock-platform/tasks.md`
- the active specification (`specs/0002-web-first-mvp/spec.md` for the proposed browser MVP)
- the governing ADR (`ADR-009` while it remains proposed)
- relevant security/architecture docs and the implementation agent's diff, tests and `evidence.md`

Then give the task-specific prompt. If the model cannot inspect the diff or files, it must ask for them rather than infer repository state from the handoff.

## 3. Skill selection — use a small stack, not all 140 skills

The user has reported 140 globally installed skills. Skill presence in that inventory does not prove the current IDE/model loaded it. At the start of a session, verify that the exact `SKILL.md` can be opened. The project also bundles local skills under `.agents/skills/`.

| Work | Recommended skill | When to use |
|---|---|---|
| Cross-session continuity | `gsd-thread` | Optional thread wrapper for the long-running DropDock effort. Keep repository handoffs as the authoritative record. |
| Initial repository mapping | `gsd-map-codebase` | Only if actual source code exists and needs mapping. Do not run against an assumed codebase. |
| Structured implementation/debugging | `gravitas` | Optional during a difficult task; keep the canonical task and evidence files authoritative. |
| Add or strengthen tests | `gsd-add-tests` | When a task has missing test coverage or acceptance criteria need executable checks. |
| Code review | `gsd-code-review` | After an implementation slice; inspect the real diff and tests. |
| Verification | `gsd-verify-work` | Before marking a task verified/done; map every acceptance criterion to evidence. |
| Security review | `.agents/skills/security-review` and `gsd-secure-phase` | For authentication, sessions, CSRF, storage paths, mount guards, file writes, networking and deployment. The local project skill is required; global GSD skill is an optional extra. |
| UI design | `ui-ux-pro-max` | At the start of actual UI implementation, after architecture approval. |
| UI quality critique | `.agents/skills/ui-quality-review`, `impeccable`, `anti-slop` | Review screenshots and implemented screens; do not use them to justify unapproved scope. |
| Accessible React components | `radix-primitives` | Only if the approved frontend stack uses React and needs accessible primitives. |
| Motion polish | `apple-design`, `animate`, `review-animations` | Only for specific useful interactions; keep motion restrained and respect reduced-motion. |
| Knowledge graph from code | `graphify` | Once a meaningful source tree exists. Treat it as a derived navigation index, not source of truth. |
| Durable lessons | `gsd-extract-learnings` | After a completed milestone/phase, not after every command. |
| Optional cross-project memory | `gsd-mempalace-capture` / `gsd-mempalace-recall` | Only if MemPalace is configured and the information is safe/useful across projects. Never store secrets. |

For a practical first-time GSD-thread setup, see `docs/16-gsd-practical-usage.md`. The project already has a curated `docs/continuity/context-graph.json` and `.mmd`. Do not run `graphify` or `gsd-graphify` before source code exists. Later choose **one** graph workflow; do not run both as competing systems.

## 4. GSD anti-duplication rule

DropDock's canonical planning system is:

- requirements: `specs/0001-dropdock-platform/spec.md` and `specs/0002-web-first-mvp/spec.md`
- task status: `specs/0001-dropdock-platform/tasks.md`
- test evidence: `specs/0001-dropdock-platform/evidence.md`
- decisions: `docs/decisions/ADR-*.md`
- current snapshot: `docs/continuity/CURRENT_STATE.md`
- append-only handoff history: `docs/continuity/HANDOFFS/`

Do not launch a second GSD phase/task plan or duplicate graph and silently maintain two status systems. GSD skills may help perform a step, but any accepted change must be reflected in these canonical files. Use `gsd-pause-work` / `gsd-resume-work` only if the owner deliberately adopts GSD's own project-state workflow and documents how it synchronizes with the canonical ledger.

## 5. Suggested skill invocation prompt

```text
Before starting, verify which of these skills you can actually load and read their SKILL.md:
- gsd-thread (continuity only; repository handoffs remain authoritative)
- gravitas (only if useful for the active implementation task)
- gsd-add-tests (when adding tests)
- gsd-code-review and gsd-verify-work (for verification)
- gsd-secure-phase plus .agents/skills/security-review (for security-sensitive work)
- ui-ux-pro-max, impeccable and anti-slop (only for UI design/review)
Do not activate unrelated skills. Report any unavailable skill and continue using AGENTS.md and the task prompt. Do not create duplicate task ledgers, plans or graphs.
```
