# Prompt — create a complete iteration handoff

You are at the end of a meaningful DropDock work iteration or must stop because the context window/model session is ending.

Do not continue feature work. First inspect the real repository and working tree. Then:

1. Record current branch, commit, status, diff summary, modified/untracked paths and any stashes/worktrees.
2. Record each material change, why it was made, and the FR/AC/task IDs it addresses.
3. Record exact commands/actions, working directory, exit code, result and artifact. Redact secrets. Mark tests not run as NOT RUN.
4. Update the canonical task ledger and evidence file. Do not create a second task-status list.
5. Record accepted vs proposed decisions and link ADRs.
6. Record open questions, assumptions, confidence, evidence for/against, risks and what would resolve uncertainty.
7. Identify blockers and required human approvals.
8. State completed work, remaining work and one exact next action for the next model.
9. Create a new append-only file using `docs/continuity/HANDOFF_TEMPLATE.md`.
10. Update `docs/continuity/CURRENT_STATE.md` and both context-graph files if relationships changed.
11. Run documentation/JSON checks and `git diff --check` where applicable.
12. Report whether the next model can safely continue and what uncommitted work it must preserve.

Never fabricate progress, command output, benchmarks or test results. Do not include credentials, private tokens, private paths, or private chain-of-thought. If repository state cannot be inspected, clearly label the handoff as incomplete.
