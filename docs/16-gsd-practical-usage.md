# How to use GSD skills with DropDock

**Purpose:** Give the project owner a simple, safe way to invoke installed GSD skills without accidentally creating a second project-management system.

## 1. What a skill is

A skill is a reusable instruction/procedure available to an AI coding agent. It is not a background service, a shared brain, automatic file backup or guaranteed cross-model memory. A skill only helps when the current IDE/agent can discover and load its `SKILL.md`.

In supported IDE chat interfaces, skills are commonly invoked as slash commands, for example `/gsd-thread`. The host may show autocomplete or a picker. If the command is not recognised, ask the agent to locate and read the exact installed `SKILL.md`; do not assume that an inventory listing means the skill is active.

## 2. Should DropDock use GSD?

Use GSD selectively. DropDock already has a canonical repository workflow:

- `specs/0001-dropdock-platform/tasks.md` is the only task-status ledger.
- `spec.md` and `plan.md` are the feature requirements and plan.
- `evidence.md` records observed verification.
- ADRs record decisions.
- `docs/continuity/CURRENT_STATE.md` is the current snapshot.
- `docs/continuity/HANDOFFS/` is append-only work history.

Do not run `gsd-new-project`, `gsd-plan-phase`, `gsd-execute-phase` or other GSD project-planning workflows for DropDock unless the owner deliberately approves a migration of the canonical planning system. Running GSD alongside the existing task ledger creates duplicate status and conflicting plans.

## 3. First-time setup — do this now

1. Open the extracted `DropDock_Project_Pack` folder as the workspace in your IDE. Do not open only the `docs` or `prompts` subfolder.
2. Confirm the root `AGENTS.md` is loaded by the IDE. If the IDE has an agent-instructions panel, verify it lists the root file.
3. In the agent chat, invoke `/gsd-thread` (or select `gsd-thread` from the skill picker).
4. Use the skill's create flow to make one thread named **DropDock — product development**. If it asks for a description, use: "Long-running DropDock project. Repository documents, canonical task ledger, evidence and handoffs are authoritative across Antigravity, Codex and other agents."
5. Do not ask the skill to create a second GSD project or phase plan. The thread is only a convenience for resuming the conversation/workstream.
6. Then send the first-session prompt below.

### First-session prompt

```text
We are beginning DropDock. Resume or create the `DropDock — product development` thread using the installed gsd-thread skill if this IDE supports it.

Treat the opened repository as the source of truth. Read:
- AGENTS.md
- START_HERE_FOR_IDE.md
- README.md
- docs/14-agent-prompt-and-skill-usage.md
- docs/16-gsd-practical-usage.md
- docs/continuity/README.md
- docs/continuity/CURRENT_STATE.md
- the latest handoff linked from CURRENT_STATE.md

Then execute prompts/07-first-mvp-ide-execution.md exactly. DD-001 is read-only discovery. Do not write code, install packages, start listeners, contact the HP or change any system settings. Do not create GSD phases, a second task ledger, a second graph or duplicate project plans. Report whether gsd-thread and the project-continuity skill were actually loaded. Stop at the architecture approval gate.
```

If `gsd-thread` presents a menu rather than accepting the text above, complete its create/resume action first, then send the prompt as a separate message.

## 4. Which skills to use later

| Situation | Skill | When |
|---|---|---|
| Resume a workstream | `gsd-thread` | Start of each IDE session; only if available in that host |
| Difficult implementation/debugging | `gravitas` | Optional, for a complex bounded task |
| Add meaningful tests | `gsd-add-tests` | When acceptance criteria lack executable coverage |
| Review code | `gsd-code-review` | After a task-sized implementation diff |
| Verify acceptance criteria | `gsd-verify-work` | Before marking a task verified/done |
| Security-sensitive changes | `gsd-secure-phase` + `.agents/skills/security-review` | Authentication, file paths, upload handling, disk guard, networking, deployment |
| Design the interface | `ui-ux-pro-max` | After architecture approval, before implementing UI |
| Critique visual quality | `impeccable` + `anti-slop` + `.agents/skills/ui-quality-review` | After screens exist; inspect screenshots and behaviour |
| UI motion | `apple-design`, `animate`, `review-animations` | Only for purposeful interaction polish |
| Code knowledge graph | `graphify` | Only after enough real source code exists to map |
| Preserve milestone lessons | `gsd-extract-learnings` | At meaningful milestone boundaries |

Use one or two relevant skills per task. Do not activate every skill. If the skill isn't available to the active agent, report that and follow `AGENTS.md` instead.

## 5. Every session: start and end

**Start:** Ask the agent to run the project-continuity start procedure. It must inspect the working tree and the latest handoff before deciding what to do.

**End:** After one meaningful task-sized iteration, ask the agent to run `prompts/CREATE_HANDOFF.md`, update task/evidence/current-state files and append a handoff. Do not wait until the context window is nearly exhausted. Repeat this before switching IDEs/models or stopping for the day.

**Resume:** Start a new IDE session, resume the GSD thread if the host supports it, then run `prompts/CONTINUE_FROM_HANDOFF.md`. The new agent must verify repository reality and must not blindly trust the prior summary.

## 6. What GSD does not guarantee

- `gsd-thread` does not automatically share private chat history between every AI provider or IDE.
- A skill cannot recover uncommitted work that was never written to disk if the IDE crashes.
- A context handoff cannot preserve every thought or hidden model state. It should preserve decisions, evidence, current work, uncertainties and next actions—not chain-of-thought.
- A thread record does not replace the repository handoff. The repository remains authoritative because it is visible to every agent with access to the same project folder or private Git remote.

If a skill's exact command syntax differs in your IDE, follow the installed skill's own `SKILL.md` and report the host-specific behaviour. Never invent syntax or claim a skill ran when it did not.
