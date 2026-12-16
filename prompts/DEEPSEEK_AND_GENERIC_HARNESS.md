# DeepSeek / Generic Model Runtime Adapter

A model API does not automatically discover repository files or skills. The IDE/harness must provide them explicitly.

For every new session, first inject/read `docs/continuity/README.md`, `docs/continuity/CURRENT_STATE.md`, the latest handoff linked there, and `.agents/skills/project-continuity/SKILL.md`. Inspect the repository state and do not rely on chat history.

For every task, inject in this order:
1. Root `AGENTS.md` and relevant scoped instructions.
2. The exact approved task from `specs/0001-dropdock-platform/tasks.md`.
3. The authoritative feature spec, plan, relevant ADR and contracts.
4. `evidence.md` and the relevant `.agents/skills/<skill>/SKILL.md` content.
5. Allowed paths, non-goals, exact tests and required handoff format.

Require the model to first report which files it received and which instructions it actually understood. Do not rely on prior chat memory. Do not run destructive, privileged, network or external actions based on model text alone. The harness must gate commands with allowlists and human approval.


At the end of every task-sized iteration or before context runs out, follow `prompts/CREATE_HANDOFF.md`. Write the current state and append-only handoff to the repository, not only to the API conversation. The next model must receive/read these files explicitly. If this runtime cannot write repository files, return a complete handoff document for the human to save; do not claim repository state was updated.
