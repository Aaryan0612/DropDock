# Prompt — prepare a DropDock review bundle

Act as the implementation agent finishing one bounded DropDock task. Do not begin another task.

1. Inspect the final diff (or report that Git is not initialized).
2. List every changed file and why it changed.
3. Map changes to task IDs, spec requirements and acceptance criteria.
4. Run and report exact formatting, lint, typecheck, unit, integration and relevant security commands. Do not claim tests that were not run.
5. Include relevant command output, environment, exit codes and artifacts/screenshots.
6. Update `specs/0001-dropdock-platform/tasks.md`, `specs/0001-dropdock-platform/evidence.md`, `docs/continuity/CURRENT_STATE.md` and an append-only handoff.
7. Identify security/data-loss risks, unresolved questions, assumptions and limitations.
8. State whether the task is READY_FOR_REVIEW, BLOCKED or DONE_WITH_EVIDENCE. Only use DONE if all task acceptance criteria are satisfied and independent review is complete where required.
9. Provide a concise review packet for ChatGPT with task, diff, test output, evidence and questions.

Do not include credentials, tokens, private keys, passwords, personal data or chain-of-thought in the handoff/review packet.
