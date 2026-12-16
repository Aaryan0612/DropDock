# DropDock — Project Pack

**Version:** 1.2.2  
**Updated:** 2026-12-16  
**Status:** Documentation/specification pack; application implementation not started  
**Target topology:** MacBook Air M4 (primary) + Windows desktop (secondary compute/browser client) + HP Zorin OS (storage server)

DropDock is a private storage and managed file-transfer system for the user's own devices. The HP is the storage server; the Mac and Windows desktop access it through a browser in the proposed v0.1. Existing Samba remains available for ordinary Finder/Explorer network-drive access.

## Start here

1. Read `AGENTS.md` and `START_HERE_FOR_IDE.md`.
2. Read `docs/continuity/CURRENT_STATE.md` and the latest handoff.
3. Read `docs/10-device-topology-and-scope.md`, `docs/11-web-first-mvp-and-roadmap.md`, `docs/13-agent-execution-and-review-contract.md` and ADR-009.
4. Inspect the actual IDE workspace and toolchains; this pack itself contains no application source code.
5. Follow `docs/14-agent-prompt-and-skill-usage.md` for the exact prompt bundle and skill selection. Execute DD-001 read-only discovery. ADR-009 remains proposed until the product owner accepts it.
6. After architecture acceptance, implement one task at a time from the canonical task ledger.

## Confirmed device responsibilities

- **MacBook Air M4:** primary workstation and first DropDock browser client.
- **Windows desktop:** secondary compute workstation and optional second browser client. Compute workloads run natively on Windows; DropDock does not pool hardware.
- **HP Zorin laptop:** storage/server only. Data lives under `/srv/storage`; service state belongs on the NVMe.

## Recommended v0.1 direction

- Lightweight HTTP service on HP; Go is the leading candidate pending architecture review and human approval.
- Browser UI on Mac Safari/Chrome and Windows Chrome/Edge.
- Existing Samba SMB3 remains separate for normal Finder/Explorer file access.
- Private reachability over Tailscale; production service should remain loopback-bound behind reviewed Tailscale Serve configuration.
- No public listener, Funnel, public SMB, router port forwarding, remote desktop or general-purpose PaaS features.

## Repository state and verification baseline

This pack contains project documentation, specifications, task ledger, ADRs, contracts, continuity files, prompts and portable agent instructions. It does not contain DropDock application source code. No application build or test has been run in this documentation update. The workspace has no `.git` metadata; do not claim branch/commit provenance. The IDE agent must inspect the actual development workspace and toolchains before implementation.

## Key documents

- `docs/01-product-brief.md` — current product direction.
- `docs/02-architecture.md` — proposed web-first architecture.
- `docs/10-device-topology-and-scope.md` — confirmed device roles and product boundaries.
- `docs/11-web-first-mvp-and-roadmap.md` — MVP features, exclusions and gates.
- `docs/12-self-hosting-on-the-hp.md` — separate guidance for hosting personal websites and services on the HP.
- `docs/13-agent-execution-and-review-contract.md` — implementation/reviewer roles, no-duplicate-work rules and evidence format.
- `docs/14-agent-prompt-and-skill-usage.md` — exact IDE prompt bundles and recommended installed skills.
- `docs/15-visual-design-and-performance-quality-bar.md` — design principles inspired by Apple, Uber, Notion and Pinterest; UI and performance acceptance criteria.
- `docs/16-gsd-practical-usage.md` — exactly how to start and use GSD skills without creating a second project/task system.
- `docs/continuity/SESSION-CHECKLIST.md` — repeatable session start, checkpoint, context-limit and crash-recovery procedure.
- `docs/decisions/ADR-009-web-first-hp-hosted-mvp.md` — proposed architecture decision requiring human acceptance.
- `specs/0002-web-first-mvp/spec.md` — web MVP requirements and acceptance criteria.
- `docs/continuity/` — cross-model state, handoffs and context graph.
- `prompts/07-first-mvp-ide-execution.md` — DD-001 read-only discovery and architecture-gate prompt.
- `prompts/08-prepare-review-bundle.md` — evidence and review handoff prompt.

## Important boundaries

This is not a finished application, security certification, public website host or backup system. Do not install a service, alter the HP, change firewall/Samba/Tailscale/router configuration, expose endpoints or touch real user data without the explicit human approvals defined in `AGENTS.md`.

- `prompts/09-independent-reviewer.md` — prompt for ChatGPT or another independent reviewer.
