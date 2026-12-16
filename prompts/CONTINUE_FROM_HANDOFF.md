# Prompt — continue from another model's handoff

You are continuing an existing DropDock project after a different AI model/IDE. You have no authority to rely on that model's chat history.

1. Read `AGENTS.md`, `START_HERE_FOR_IDE.md`, `docs/continuity/README.md`, `docs/continuity/CURRENT_STATE.md`, the latest linked handoff and `.agents/skills/project-continuity/SKILL.md`.
2. Inspect the actual working tree, Git status/history/diff, manifests, source, tests, task ledger, relevant spec/plan/contracts/ADRs and evidence.
3. Treat repository files and observed command results as truth. The previous handoff is an index and explanation, not proof that the described state still exists.
4. Identify completed, verified, failed, blocked and unverified work separately. Do not repeat completed work unless you identify a concrete reason.
5. Confirm which project instructions and skills your IDE actually discovered. If your runtime cannot read local files, stop and request the required files rather than hallucinating their contents.
6. Before editing, report: current task/status, current branch/commit/diff, changed and untracked files, latest verified checks, unresolved questions, risks, and one proposed next action.
7. Continue only a task marked `READY` or `IN_PROGRESS` whose dependencies and approvals are satisfied. Do not change scope, architectural decisions, dependencies or system state without approval.
8. At the end of the iteration, follow `docs/continuity/README.md` and the `project-continuity` skill: update evidence/tasks/current state, create an append-only handoff, update graph if needed, and list uncommitted changes.

**Do not deploy, publish, push, delete user data, modify host configuration or execute destructive operations without specific human authorization. Do not claim tests passed unless you ran them and observed the result.**
