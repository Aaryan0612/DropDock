# Recommended installed skills for DropDock

For exact prompt bundles and phase-by-phase invocation instructions, see `docs/14-agent-prompt-and-skill-usage.md`.

This routing is based on the user's supplied audit of 140 installed skills. It is not proof that every IDE automatically discovers every skill. At the start of a session, the model must verify discovery and explicitly read the relevant `SKILL.md`.

## Use regularly

| Skill | When to use | Notes |
|---|---|---|
| `gsd-thread` | Resume a long-running thread spanning separate sessions | Recommended optional wrapper; not the canonical record. Repository handoffs remain authoritative. |
| `gsd-pause-work` / `gsd-resume-work` | Explicitly pause and resume a GSD-managed workstream | Use only if the project is actually using GSD state. Do not create a second task ledger. |
| `gsd-capture` | Capture a small follow-up, note or TODO | Then promote it into the canonical task ledger if accepted. |
| `gsd-extract-learnings` | After a completed phase/milestone | Put durable engineering lessons in a curated learning file; don't dump session chat. |
| `gsd-map-codebase` | Initial repo onboarding or major architectural change | Map actual code; update architecture docs only when findings are verified. |
| `gsd-progress` / `gsd-next` / `gsd-health` | Status and next-task checks | Cross-check the canonical `tasks.md`; do not trust a stale GSD state alone. |
| `gsd-add-tests` | When a task needs executable acceptance coverage | Use for adding tests; task requirements and evidence remain in the repo. |
| `gsd-verify-work` / `gsd-code-review` | After implementation slices | Verification must be based on executed checks and observed diffs. |
| `gsd-secure-phase` | Security-sensitive phases | Pair with the project's threat model and independent review. |
| `gsd-milestone-summary` | Completed milestone handoff | Can help draft a summary; write the final repository handoff per this protocol. |
| `gsd-mempalace-capture` / `gsd-mempalace-recall` | Optional long-term cross-project lessons and user preferences | Requires MemPalace configured/reachable. Never store secrets. Not a substitute for repo files. |
| `graphify` | Build/search a derived graph from a substantial source tree | Use after source code exists. Treat graph as generated, rebuildable navigation. |

## Use for DropDock UI work

- `ui-ux-pro-max`: explore design patterns and visual direction; reconcile output with `docs/06-ui-ux-design-system.md`.
- `impeccable`: critique and polish the implemented UI against the approved design system.
- `anti-slop`: prevent generic template-like UI and copy.
- `apple-design`: evaluate macOS conventions, hierarchy, gestures and motion where relevant.
- `prototype`: compare a few materially different UI approaches before locking a design; do not use repeatedly after design approval.
- `radix-primitives`: accessible UI primitives if the selected frontend stack uses them.
- `animate` / `review-animations`: use only for specific interaction motion; favour reduced motion and low GPU overhead.

## Use selectively

- `gravitas`: structured implementation/debugging procedure when its workflow fits a task.
- `ralph`: only if a specific Ralph execution harness is chosen. Do not make `prd.json` a competing requirements/task source; derive it from the approved spec/tasks.
- `gsd-graphify`: only if DropDock deliberately adopts its GSD graph store. Do not run it alongside `graphify` as a second competing graph. Choose one derived graph implementation and document its rebuild command.

## Avoid for this product unless scope changes

- Three.js / React Three Fiber / Drei: no 3D experience is required for a clean utility app.
- GSAP scroll/website animation skills: a native desktop utility should use restrained, platform-appropriate transitions, not a web marketing animation stack.
- Video production skills: unrelated to the application implementation.
- `reverse-engineer-anything`: use only if analysing a shipped binary/runtime or a concrete black-box integration; not for ordinary code architecture.

## Recommended minimum skill stack

- Continuity: `gsd-thread` (optional); always write repository handoffs.
- Implementation: `gravitas` only when useful; do not adopt a second project manager.
- Verification: `gsd-add-tests`, `gsd-code-review`, `gsd-verify-work`; use the bundled `security-review` skill for sensitive changes.
- UI: `ui-ux-pro-max` for design, then bundled `ui-quality-review` plus `impeccable` / `anti-slop` for critique.
- Knowledge graph: wait until a meaningful codebase exists, then choose `graphify` or `gsd-graphify`, not both.

## Critical anti-duplication rule

DropDock's `spec.md`, `plan.md`, `tasks.md`, ADRs, `evidence.md`, `CURRENT_STATE.md` and handoff log are the shared project source of truth. GSD skills may help operate this workflow, but do not maintain a second independently edited GSD task plan, second set of requirements, or duplicate status dashboard. If GSD is adopted as the project orchestrator, formally choose a single task source and document the synchronization policy first.
