# IDE first-task prompt — DropDock read-only discovery and architecture gate

You are the repository-aware IDE agent for DropDock. This prompt starts with DD-001, a READ-ONLY discovery task; it does not authorize implementation. After the architecture is reviewed and the product owner explicitly accepts ADR-009, you may implement one approved task at a time. ChatGPT is the architecture/review partner; do not wait for ChatGPT to write application code and do not create a competing implementation in another worktree.

## Read before acting

1. `AGENTS.md`
2. `START_HERE_FOR_IDE.md`
3. `docs/continuity/README.md`
4. `docs/continuity/CURRENT_STATE.md` and the latest handoff it references
5. `docs/10-device-topology-and-scope.md`
6. `docs/11-web-first-mvp-and-roadmap.md`
7. `docs/13-agent-execution-and-review-contract.md`
8. `docs/decisions/ADR-009-web-first-hp-hosted-mvp.md`
9. `specs/0002-web-first-mvp/spec.md`
10. The active row in `specs/0001-dropdock-platform/tasks.md` and the relevant skill files.

## User's confirmed device roles

- MacBook Air M4: primary workstation and first browser client.
- Windows desktop: secondary compute workstation and optional second browser client.
- HP 15s-gr0xxx / Zorin OS: storage/server only; 1 TB HDD is mounted at `/srv/storage`.
- Existing Samba remains available for Finder/Explorer. Tailscale provides private connectivity.

Do not build TwinDesk, RustDesk, KVM, remote desktop, shared keyboard/mouse, Windows compute pooling or public PaaS features into DropDock.

## Required first action: read-only audit

Start with the single task marked `READY` (DD-001). Inspect the actual IDE workspace and existing code, if any; do not assume the documentation pack contains an implementation. Run only safe local baseline checks. Do not install packages, contact the HP, mount storage, start a listener, change firewall/Tailscale/Samba/systemd, or touch real user files.

Report:

- Actual source files and current endpoints/UI features.
- Exact authentication/session/cookie/CSRF/origin behavior.
- Storage root and mount-identity checks, symlink/path handling, staging and commit behavior.
- Tests present and exact baseline test/vet/race results.
- Browser/API gaps against SPEC-0002.
- Security issues ranked Critical/High/Medium/Low with file/line and reproduction.
- Actual toolchains/IDE skills discovered; do not claim unavailable skills are loaded.
- Git status. If no `.git` directory exists, state that; do not initialize one without authorization.
- Whether the proposed web-first HP-hosted architecture is appropriate for v0.1, and which server/frontend stack is best supported by the actual workspace/toolchains. Compare against the deferred Tauri/Rust option with evidence, not preference.

Do not edit code during DD-001. Do not mark DD-001 DONE without recording evidence.

## Architecture gate

ADR-009 is proposed, not accepted. After DD-001, provide a recommendation on ADR-009 and wait for the product owner's explicit acceptance before changing the architecture or starting implementation tasks. Do not silently reinstate the older Tauri/Rust plan or silently migrate to another stack.

## After architecture acceptance

Implement only the next single task marked READY. Start with the smallest vertical slice on a disposable local test directory, then harden the storage guard, then test on the actual HP only after explicit approval. Do not add delete/Move, resume, compression, service installation or remote access until their prerequisites and approval gates are satisfied.

## Required end-of-iteration report

Update the canonical task ledger and `evidence.md`; append a handoff under `docs/continuity/HANDOFFS/`; refresh `CURRENT_STATE.md`; update the context graph if relationships changed. Report changed files, exact commands/output, test status, known gaps, residual risks, uncommitted changes and one next action. Use PASS/FAIL/BLOCKED/NOT RUN honestly.
