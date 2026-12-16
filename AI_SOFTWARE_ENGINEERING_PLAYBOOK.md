# AI Software Engineering Playbook

**Version:** 1.0  
**Purpose:** A reusable, model-agnostic operating system for building software with AI coding tools such as Codex, Google Antigravity, Claude Code, IDE copilots, and models hosted through custom runtimes.

---

## The operating principle

Treat the AI as an execution engine inside an engineered development environment—not as a substitute for engineering discipline.

- **Humans own:** the problem, priorities, product judgment, risk decisions, acceptance, and release authorization.
- **The repository owns:** project truth, requirements, architecture, decisions, task state, and verification evidence.
- **AI agents own:** research, drafting, implementation, tests, documentation, reviews, and repeatable engineering work within explicitly assigned boundaries.
- **Deterministic tools own:** compilation, formatting, linting, tests, migrations, static analysis, deployment checks, and other checks that can be executed reliably.

The goal is not to maximize generated code or the number of agents. The goal is to make each change understandable, traceable, testable, recoverable, and safe to repeat.

## 1. Non-negotiable principles

1. **Specify before implementing.** Define observable behavior and acceptance criteria before substantial code changes.
2. **Inspect before assuming.** On an existing repository, read the instructions, manifests, architecture, current implementation, and tests before proposing changes.
3. **One source of truth per concern.** Do not maintain competing copies of requirements, architecture, or task status.
4. **Keep the instruction entry point small.** `AGENTS.md` is a map and a set of invariants—not a giant product specification.
5. **Use skills for procedures.** Put reusable multi-step workflows in focused `SKILL.md` folders. Put project constraints in repository instructions or rules.
6. **Work in small vertical slices.** A task should produce a small, working and verifiable increment.
7. **Define interfaces before parallel implementation.** Agree API shapes, schemas, events, and ownership before splitting work across agents.
8. **Verify with evidence.** Never claim a test, build, scan, or deployment passed unless it was actually run and its result observed.
9. **Prefer simple systems.** Do not introduce agents, services, frameworks, abstractions, or infrastructure without a demonstrated need.
10. **Protect data and operations.** Secrets, production data, destructive commands, migrations, external writes, and deployments require explicit controls and approval.
11. **Update project knowledge when reality changes.** If implementation changes an approved requirement or design, update the source-of-truth documents in the same change.
12. **Keep humans in control of consequential decisions.** AI may prepare and recommend; it must not silently make irreversible product, security, financial, or production decisions.

## 2. Repository structure

Use this as a default, not as a mandatory directory checklist. Start with the smallest structure that supports the project. Add directories only when they have real content and a clear owner.

```text
project-root/
├── AGENTS.md                       # Short, durable instructions and navigation map
├── README.md                       # What it is, setup, run, test, deploy
├── .gitignore
│
├── .agents/
│   ├── skills/                     # Portable, focused Agent Skills
│   │   ├── project-discovery/SKILL.md
│   │   ├── spec-driven-development/SKILL.md
│   │   ├── implement-task/SKILL.md
│   │   ├── verify-change/SKILL.md
│   │   ├── independent-review/SKILL.md
│   │   └── release-readiness/SKILL.md
│   └── rules/                      # Optional IDE-specific, scoped constraints
│
├── docs/
│   ├── product-brief.md            # Product purpose, users, outcomes, non-goals
│   ├── architecture.md             # System map and key boundaries
│   ├── development.md              # Local development and common commands
│   ├── decisions/                  # Accepted Architecture Decision Records
│   └── operations/                 # Deployment, monitoring, backup, recovery
│
├── specs/
│   └── 0001-feature-slug/
│       ├── spec.md                 # Approved WHAT and acceptance criteria
│       ├── plan.md                 # Technical HOW and design decisions
│       ├── tasks.md                # Ordered, independently verifiable work
│       ├── contracts/              # API, data, event, or integration contracts
│       └── evidence.md             # Observed verification evidence and handoff
│
├── src/                            # Application or service source
├── tests/                          # Unit, integration, contract, E2E tests
├── scripts/                        # Deterministic developer/CI utilities
└── .github/workflows/              # Or the CI system used by the project
```

### Choose the right amount of structure

| Project size | Minimum useful structure |
|---|---|
| Small script, assignment, prototype | `AGENTS.md`, `README.md`, source, tests, one compact spec if behavior is non-trivial |
| Student project, MVP, normal application | Add `docs/`, `specs/<id>/spec.md`, `plan.md`, `tasks.md`, `.agents/skills/` |
| Multi-service or production application | Add contracts, ADRs, security/operations docs, CI, migration and release procedures, observability and evaluation assets |
| Monorepo or large system | Add scoped nested `AGENTS.md` files, package/service-specific docs, ownership boundaries, and per-domain specs |

Do not create empty directories just to match this diagram. Do not add a database, microservice, agent framework, event bus, or queue because the template contains a place for it.

## 3. What each project file owns

| File or directory | It is the source of truth for | It should NOT become |
|---|---|---|
| `AGENTS.md` | Project map, coding invariants, commands, boundaries, verification expectations | Full product spec or a huge prompt dump |
| `docs/product-brief.md` | Problem, target users, value, goals, non-goals | Sprint task list |
| `docs/architecture.md` | Current system shape, components, dependencies, boundaries | A speculative design never implemented |
| `docs/decisions/` | Accepted decisions and rationale | A diary of every small implementation choice |
| `specs/<id>/spec.md` | Required behavior, constraints, acceptance criteria | Implementation details unless externally observable |
| `specs/<id>/plan.md` | Proposed architecture, design, interfaces, sequence, risks | A duplicate of the requirements |
| `specs/<id>/tasks.md` | Work items, dependencies, owner, status, test expectations | A second copy of the full specification |
| `specs/<id>/contracts/` | Agreed API, schema, event, or integration shapes | Informal, unversioned chat agreements |
| `specs/<id>/evidence.md` | Commands run, results, test evidence, known limitations | Unsupported claims such as “all tests pass” |
| `.agents/skills/` | Reusable procedures with clear triggers and steps | Generic advice repeated in every skill |
| `scripts/` | Repeatable deterministic operations | Hidden business logic that only the agent understands |

### Source-of-truth rule

When two artifacts conflict, do not silently choose whichever is convenient. Identify the conflict, determine which artifact is authoritative for that concern, and update the stale artifact. Requirements belong to `spec.md`; technical design belongs to `plan.md` and accepted ADRs; task state belongs to `tasks.md`; observed validation belongs to `evidence.md`.

## 4. Spec-driven development lifecycle

Follow this lifecycle for each feature, bug fix, migration, or meaningful change. A typo or similarly trivial change may use a compact version, but it still must be verified.

### Phase 0 — Intake and risk classification

Capture:

- The requested outcome and why it matters.
- Whether this is a new project or an existing repository.
- Relevant users, workflows, and affected components.
- Scope, non-goals, deadline, constraints, and dependencies.
- Risk level: low, medium, high, or critical.
- Whether the work touches authentication, authorization, personal data, payments, production infrastructure, destructive operations, or external systems.

**Agent action:** inspect the repository first. Report what exists, what is missing, which instructions apply, and any contradictions. On an existing project, do not scaffold a replacement before understanding the current architecture.

**Exit gate:** a clear problem statement and a bounded scope. Ask only for information that materially changes the solution or risk. Mark other unknowns as assumptions or open questions.

### Phase 1 — Product brief and discovery

For a new product, create or update `docs/product-brief.md`. For a feature, capture its context in the feature spec.

Define:

- Problem statement.
- Target users and their current pain point.
- Primary user journeys/use cases.
- Desired outcomes and measurable success signals.
- Explicit non-goals.
- Constraints: platform, stack, budget, performance, accessibility, privacy, compliance, deployment environment.
- Assumptions, open questions, and dependencies.

Do not invent user research, demand, benchmarks, or business facts. Label assumptions and suggest how they can be validated.

**Exit gate:** a human agrees that the problem and scope are correct.

### Phase 2 — Write the behavioral specification (`spec.md`)

Write the specification in terms of observable behavior, not code structure.

Every requirement gets a stable ID, for example `FR-001`, `NFR-001`, `SEC-001`, and every acceptance criterion gets an ID such as `AC-001`.

A useful feature spec contains:

1. Context and problem.
2. Goals and non-goals.
3. Actors, permissions, and preconditions.
4. User stories or use cases.
5. Functional requirements.
6. Acceptance criteria, preferably Given/When/Then where useful.
7. Input validation and error behavior.
8. Empty, loading, success, failure, timeout, retry, and offline states where relevant.
9. Edge cases and boundary conditions.
10. Data handling, privacy, retention, and authorization requirements.
11. Non-functional requirements: performance, reliability, accessibility, compatibility, observability, scalability.
12. Dependencies, assumptions, open questions, and risks.
13. Out-of-scope behavior.

Requirements must be testable. Replace words such as “fast”, “secure”, “intuitive”, or “robust” with observable criteria or clearly label them as qualitative goals that still need a measurable threshold.

**Exit gate:** requirements are unambiguous enough that two independent implementers could build compatible behavior and a tester could decide whether each acceptance criterion passed.

### Phase 3 — Technical plan (`plan.md`)

Only after the specification is reviewed, design the implementation.

Include:

- Current-state findings and relevant files/modules.
- Proposed architecture and component responsibilities.
- Data model and migration approach.
- API/UI/interface contracts, request/response shapes, events, and error semantics.
- Authentication and authorization boundaries.
- External dependencies and version choices, based on current official documentation where needed.
- State management, caching, background work, and failure handling where applicable.
- Logging, metrics, tracing, and operational needs.
- Security and privacy review.
- Testing strategy and environments.
- Rollout, feature flag, migration, rollback, and recovery plan where relevant.
- Trade-offs and alternatives considered.
- Files/modules expected to change.

Record consequential architectural choices as ADRs in `docs/decisions/` with status: proposed, accepted, superseded, or rejected.

**Contract-first rule:** if frontend and backend, multiple services, or multiple teams/agents work in parallel, agree the contract before implementing either side. Mock against the contract while the other side is built.

**Exit gate:** the plan is technically feasible, consistent with the existing codebase, and approved for the risk level.

### Phase 4 — Break the plan into tasks (`tasks.md`)

Create small tasks with:

- Task ID, title, and goal.
- Requirement and acceptance-criterion IDs covered.
- Dependencies and execution order.
- Allowed files/directories or ownership boundary.
- Implementation notes and constraints.
- Tests and verification commands expected.
- Completion evidence required.
- Status: `DRAFT`, `READY`, `IN_PROGRESS`, `BLOCKED`, `IN_REVIEW`, `VERIFIED`, `DONE`.

A good task is small enough to review, has a clear input/output, and can be verified independently. Prefer one end-to-end slice over a large set of disconnected layers. Avoid tasks like “build the whole backend” or “make the app production ready.”

For parallel work, explicitly identify file ownership and interfaces. Two agents must not edit the same files concurrently unless the orchestrator has a deliberate merge strategy.

**Exit gate:** every in-scope requirement is mapped to one or more tasks and to a verification method. No task depends on an unresolved interface.

### Phase 5 — Repository and environment foundation

Before feature implementation:

- Confirm package manager, runtime, framework, language and version constraints.
- Confirm install, run, lint, typecheck, test and build commands.
- Confirm environment variable names and provide a safe `.env.example` with placeholders only.
- Confirm database, migrations, local services and test fixtures.
- Ensure `.gitignore`, formatting, linting, type checks and CI are appropriate.
- Add only the minimum architecture guardrails needed to prevent known failure modes.

For an existing repo, preserve its conventions unless the approved plan explicitly changes them.

**Exit gate:** a fresh developer or agent can install, run and verify the project using documented steps, or any environment blocker is recorded explicitly.

### Phase 6 — Implement one approved task at a time

For each task:

1. Read `AGENTS.md`, relevant nested instructions, the approved spec, plan, task, contracts, and prior evidence.
2. Inspect the current code and tests in the affected area.
3. Summarize the intended change and risks. For medium/high-risk work, present the plan before editing.
4. Add or update a failing test when practical (red).
5. Implement the smallest complete change (green).
6. Refactor without changing the accepted behavior.
7. Run focused verification, then broader verification required by the plan.
8. Update task status, evidence, and relevant docs.
9. Report changed files, behavior, commands run, results, limitations, and next task.

Do not silently expand scope, replace libraries, alter unrelated components, or “clean up” broad areas while implementing a narrow task. Record discovered work separately.

### Phase 7 — Independent review and verification

A successful implementation is not automatically a correct implementation.

Run the checks applicable to the project:

- Unit tests.
- Integration and contract tests.
- End-to-end tests for critical journeys.
- Lint and formatting checks.
- Static type checks and build.
- Security checks: secrets, dependency vulnerabilities, authorization, injection, unsafe deserialization, path traversal, SSRF, insecure defaults, etc., as relevant.
- Accessibility and responsive checks for UI work.
- Performance checks for performance requirements.
- Migration and rollback checks for data changes.
- Visual/browser checks for UI behavior, using screenshots or recorded evidence when useful.

Use a separate reviewer or independent context for material changes. The reviewer should inspect the diff against the approved spec and report findings before the implementer fixes them. Re-run the relevant checks after every fix.

**Evidence standard:** record the exact command, result, environment, and any skipped check with a reason. “Looks good” is not test evidence. A reviewer must not approve code solely because the author says it works.

### Phase 8 — Release readiness

Before release:

- Confirm all acceptance criteria are met or explicitly waived.
- Confirm CI and required checks are green.
- Confirm migrations are reversible or have an approved recovery plan.
- Confirm secrets and configuration are handled safely.
- Confirm docs, setup instructions, API docs, changelog/release notes, and operational runbooks are updated.
- Confirm monitoring, alerts, rollback and support ownership for production changes.
- Confirm human approval for deployment, production data changes, external writes, or irreversible operations.

Do not equate a local successful build with production readiness.

### Phase 9 — Learn and maintain

After completion:

- Update architecture and product docs if reality changed.
- Close tasks only when acceptance and evidence are complete.
- Capture important decisions and known limitations.
- Add regression tests for escaped bugs.
- Turn repeated successful procedures into focused skills or deterministic scripts.
- Remove obsolete instructions and stale docs.
- Track technical debt and fix small recurring sources of AI-generated inconsistency continuously.

Do not turn every lesson into a new rule. Add a rule only when it is durable, project-specific, and enforceable.

## 5. Approval gates and autonomy policy

Use risk to decide how much approval is required.

| Risk | Examples | Default behavior |
|---|---|---|
| Low | Copy changes, formatting, isolated test, typo fix | Agent may inspect, plan briefly, implement and verify |
| Medium | New feature in one bounded module, non-breaking UI/API behavior | Spec/plan first; agent may implement approved tasks; independent review before merge |
| High | Auth, permissions, personal data, payments, migrations, shared APIs, security-sensitive changes | Human approval of spec, plan, contracts and rollout; independent security/reliability review |
| Critical | Production data deletion, credential rotation, financial transfers, irreversible infrastructure changes | Do not execute without explicit, specific human authorization and a recoverable runbook |

The agent must stop and ask before it:

- Deletes or overwrites user data or important files.
- Runs destructive database or infrastructure operations.
- Changes production systems, deploys, publishes, sends external messages, or incurs material costs.
- Exposes, copies, prints, or commits credentials, tokens, or private data.
- Changes authentication, authorization, billing, retention, or security policy beyond the approved spec.
- Makes an irreversible decision outside its granted authority.

## 6. How to use multiple models and agents

### Model routing

Choose models by task capability and cost, not brand loyalty. Names and model tiers change; the workflow should not.

| Work type | Preferred capability |
|---|---|
| Requirements, architecture, threat modelling, difficult debugging | Strong reasoning and long-context model |
| Repository reconnaissance, routine implementation, documentation, test drafting | Fast, cost-efficient model with reliable tool use |
| Independent review of critical changes | Separate model or fresh context, ideally not the implementation run |
| Formatting, deterministic transformations, linting, builds, tests | Scripts and tools, not an LLM |

A higher-capability model can plan and review while a faster model executes bounded tasks. However, the fast model still receives the approved spec, contracts, constraints, and test commands. Never rely on a model remembering an earlier conversation.

### When to use subagents

Use a subagent only when work can be separated cleanly and the result can be integrated safely. Good examples:

- One agent investigates the existing authentication flow while another audits test coverage (read-only).
- One agent implements a backend module while another builds an independent UI module against an agreed contract.
- One agent reviews security while another reviews accessibility.

Do not parallelize:

- Tasks with unresolved shared interfaces.
- Multiple edits to the same file or tightly coupled module.
- A sequence where later work depends on unverified output from earlier work.
- A small task where orchestration overhead exceeds the work.

Every delegation packet must define: objective, source-of-truth files, scope, non-goals, file ownership, interfaces, constraints, expected deliverables, verification commands, and report format.

The orchestrator owns integration, conflict resolution, final verification, and status updates. Subagent output is a proposal until checked.

## 7. Cross-tool compatibility

The project should keep its canonical knowledge in ordinary Markdown and standard Agent Skills folders. IDE-specific files should be thin adapters, not competing sources of truth.

| Tool / environment | Recommended entry point | Skills / procedures | Important note |
|---|---|---|---|
| OpenAI Codex | Root `AGENTS.md` | `.agents/skills/<name>/SKILL.md` | Codex recognizes `AGENTS.md`; keep it concise and repository-specific. |
| Google Antigravity | Root `AGENTS.md`; optional `.agents/rules/` | `.agents/skills/<name>/SKILL.md` | Current Antigravity docs support the shared paths. Prefer Skills and the newer dynamic workflow system over legacy workflow files. |
| Claude Code | Root `CLAUDE.md` adapter that imports/references `AGENTS.md` | `.claude/skills/` adapter or synchronized copies | Do not assume Claude Code automatically scans `.agents/skills`; verify the current host's discovery paths. |
| DeepSeek model through an IDE/runtime | Host's project-instruction mechanism; supply `AGENTS.md` as context | Host must expose or load `SKILL.md` resources | A model endpoint does not itself discover local folders. Discovery is a runtime/IDE capability. |
| Other IDEs / API harnesses | Their equivalent project-instruction file | Load standard `SKILL.md` and referenced resources | If unsupported, inject the relevant instructions and files explicitly. |

### Compatibility rules

- Keep the core format plain Markdown plus YAML frontmatter for `SKILL.md`.
- Keep tool-specific commands in a small adapter or a project skill, not in the product spec.
- Do not assume slash commands, hooks, subagents, or file discovery work identically across tools.
- At project setup, ask the active IDE/model to confirm which instruction files and skills it actually discovered. Do not assume they loaded merely because they exist.
- If one host requires different locations, use symlinks, a sync script, or thin copied adapters and document the sync rule. Avoid independently editing duplicate instructions.
- Treat model identity and orchestration features as replaceable. Specs, contracts, tests, and evidence must remain useful if the model changes tomorrow.

## 8. Reusable task prompt contract

Use this structure whenever you delegate work to an AI model or subagent:

```text
TASK ID: <stable identifier>
GOAL: <observable outcome>
SOURCE OF TRUTH:
- <spec path and requirement IDs>
- <plan / contract / ADR paths>

SCOPE:
- Allowed files/modules: <paths>
- Required behavior: <what must change>

NON-GOALS:
- <what must not change>

CONSTRAINTS:
- <stack, style, security, compatibility, performance>
- Preserve existing behavior except where the spec says otherwise.

INTERFACES:
- <API/schema/event/UI contract; or state that none apply>

ACCEPTANCE CRITERIA:
- [ ] <testable criterion>

VERIFICATION:
- <exact commands and manual checks>

SAFETY:
- Do not deploy, push, delete data, modify production, or expose secrets.
- Stop and report if the spec conflicts with the code or if scope must expand.

DELIVERABLE:
- Implement only this task.
- Update tests and documentation.
- Record command output and results in <evidence path>.
- Report files changed, tests run, outcomes, risks, and remaining work.
```

## 9. Standard prompt sequence for a project

Use these as reusable requests. The repository's skills should hold the full procedure; prompts should identify intent and scope.

### A. Initialize or understand a repository (read-only first)

```text
Read the root AGENTS.md and all applicable scoped instructions. Inspect the repository,
its manifests, source, tests, scripts, and existing documentation. Do not edit files.
Report: project purpose, stack and versions, architecture, current run/test/build commands,
important modules, existing conventions, missing documentation, risks, and contradictions.
Do not invent facts. Cite paths and commands used. Recommend the smallest useful project
instruction/spec structure; do not scaffold a replacement architecture.
```

### B. Turn an idea into a spec (no implementation)

```text
Use the spec-driven-development skill. Convert the request into a testable product/feature
specification. Identify users, workflows, goals, non-goals, functional and non-functional
requirements, edge cases, error states, security/privacy concerns, assumptions, and open
questions. Add stable requirement and acceptance-criterion IDs. Do not write application
code or choose implementation details unless they are constraints. Mark assumptions clearly.
Return the spec for review and identify the decisions that require human input.
```

### C. Plan an approved specification (no implementation)

```text
Using the approved spec, inspect the current repository and create a technical plan.
Define components, interfaces/contracts, data changes, auth boundaries, dependencies,
failure handling, observability, test strategy, rollout/rollback, and risks. Break the work
into small ordered tasks with file ownership, dependencies, acceptance criteria and exact
verification commands. Do not implement. Flag any requirement that cannot be delivered as
written and propose alternatives.
```

### D. Implement one task

```text
Use the implement-task skill for TASK <ID>. Read all source-of-truth files first. Inspect
existing code and tests. Implement only the approved scope. Add/update tests, run focused
verification, and update task status and evidence. Do not claim checks passed unless run.
Do not deploy, push, or perform destructive/external actions. Stop and report any conflict,
missing contract, or scope expansion.
```

### E. Independent review

```text
Use the independent-review skill. Review the diff against the approved spec, plan, contracts,
and acceptance criteria. Do not edit files. Prioritize correctness, security, data integrity,
regressions, error handling, maintainability and missing tests. Report findings with severity,
file/line, impact, reproduction or reasoning, and a concrete fix. If no findings, say what
was checked and what could not be verified.
```

### F. Verify and prepare handoff

```text
Use the verify-change skill. Run the exact focused and broader checks required by the plan.
Capture command, environment, result and failures. Verify every acceptance criterion or mark
it blocked/not verified. Update evidence and task status. Do not fix unrelated issues. Report
known limitations and the next safe action.
```

### G. Release readiness

```text
Use the release-readiness skill. Inspect the complete diff, specs, task statuses, CI evidence,
security-sensitive changes, migrations, configuration, docs, observability and rollback plan.
Prepare a release checklist and list approvals still required. Do not deploy or publish unless
I explicitly authorize the specific environment and operation.
```

## 10. Definition of Done

A task is `DONE` only when all applicable items are true:

- [ ] The implementation maps to approved requirement and acceptance-criterion IDs.
- [ ] No unapproved scope expansion or unrelated changes remain.
- [ ] Tests cover expected behavior, boundaries, errors and regressions.
- [ ] Required lint, typecheck, build, unit, integration, contract and E2E checks were run.
- [ ] Security, privacy, authorization and data integrity were considered where relevant.
- [ ] Review findings are resolved or explicitly accepted by an authorized human.
- [ ] Documentation, contracts, migration notes and operational guidance are current.
- [ ] Evidence records exact commands, results, skipped checks and known limitations.
- [ ] Task status and project state are updated.
- [ ] No secrets, private data, debug leftovers, or accidental generated artifacts were committed.

A feature is release-ready only when all its required tasks and acceptance criteria are verified and the release gate is approved.

## 11. Common failure patterns to avoid

- **One giant prompt:** split durable rules, project facts, specs, skills and task instructions into their proper files.
- **Coding from a vague idea:** write a small spec first; do not spend hours implementing an unstated assumption.
- **Over-documenting:** create only documents with distinct ownership and future value. Keep the map concise and link to deeper docs.
- **Overengineering:** use the simplest architecture that satisfies approved requirements and constraints.
- **Premature multi-agent work:** establish interfaces and file ownership before parallelizing.
- **Self-approval:** implementation and independent review are different activities.
- **Fake verification:** never report a command as passed if it was not executed.
- **Stale specs:** update the spec/plan when the accepted behavior changes.
- **Hidden environment assumptions:** document setup, versions, commands and environment variables.
- **Blind dependency upgrades:** inspect compatibility, changelogs and official docs before changing versions.
- **Unbounded autonomy:** protect production, data, secrets, external writes and spending with explicit authorization.
- **AI-generated entropy:** enforce format, types, lint, tests, architectural boundaries and documentation checks continuously.

## 12. First-run checklist

When applying this playbook to a new repository:

1. Confirm the IDE/runtime's actual instruction and skill discovery paths.
2. Create or adapt `AGENTS.md`—do not blindly overwrite existing instructions.
3. Create a concise product brief and architecture map only if the project needs them.
4. Add the focused `.agents/skills/` procedures that the team will actually use.
5. Identify install, run, lint, typecheck, test and build commands.
6. Create the first `specs/0001-.../` only for the first meaningful feature or milestone.
7. Walk through spec → plan → tasks → implementation → independent review → evidence.
8. Improve the harness only when a real failure reveals a missing capability, instruction, tool, test, or guardrail.

**Success measure:** a new model or IDE can join the repository, discover the source of truth, understand the current task, make a bounded change, run the right checks, and hand back evidence—without depending on private chat history.

---

## References and source basis

This playbook synthesizes official guidance and published practices. It is an opinionated operating standard, not an official template issued by any one vendor.

- OpenAI, *Harness engineering: leveraging Codex in an agent-first world* (February 11, 2026): https://openai.com/index/harness-engineering/
- OpenAI, *Iterating Development Workflows with Codex* (August 3, 2026): https://developers.openai.com/cookbook/examples/codex/iterating-development-workflows-with-codex
- OpenAI, *Rethinking skills and prompts for GPT-6 Astra* (September 11, 2026): https://developers.openai.com/blog/rethinking-skills-and-prompts-for-gpt-6-astra
- OpenAI, *Skills* (developer documentation): https://developers.openai.com/api/docs/guides/tools-skills
- Google Antigravity, *Agent skills*: https://antigravity.google/docs/skills/
- Google Antigravity, *Rules*: https://antigravity.google/docs/rules/
- Google Antigravity, *Dynamic workflows*: https://antigravity.google/docs/dynamic-workflows/
- Google Antigravity, *Swarm*: https://antigravity.google/docs/swarm/
- GitHub Spec Kit, *How to understand Spec-Driven Development*: https://github.github.com/spec-kit/how-to/sdd.html

Review vendor-specific paths and capabilities before major tool upgrades; hosts evolve independently even when they share the same underlying Markdown conventions.
