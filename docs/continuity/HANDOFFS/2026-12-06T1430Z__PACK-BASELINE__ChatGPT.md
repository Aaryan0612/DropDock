# Work handoff — PACK-BASELINE — ChatGPT

- **Handoff ID:** `2026-12-06T1430Z__PACK-BASELINE__ChatGPT`
- **Created:** 2026-12-06 (exact minute is approximate from pack-generation session; treat 14:30Z as a handoff identifier, not forensic timestamp)
- **Agent / model / IDE:** ChatGPT; version not recorded
- **Branch:** N/A — delivered as a ZIP project pack; Git initialization not verified
- **Starting commit:** N/A
- **Ending commit:** N/A
- **Task status:** `READY` for DD-001 only
- **Risk level:** `MEDIUM` overall; security/data paths become HIGH in implementation

## 1. Goal and scope

Create a model-agnostic DropDock specification pack for a cross-platform Mac ↔ Zorin personal network drive and fast transfer system. This handoff records pack creation only; no application code was implemented.

## 2. Repository/environment observed

- Target Mac: Apple Silicon MacBook Air M4.
- Target HP: HP Laptop 15s-gr0xxx, Zorin OS 18.1, Ryzen 3 3250U, 8GB installed RAM.
- HP's Toshiba 1TB ext4 storage is mounted at `/srv/storage`; SMB share and Tailscale were already used in the user's environment.
- Pack contains the governing engineering playbook and extracted project starter kit.
- Existing application source and Git history were not established; the pack is a specification baseline.

## 3. Work completed

- Product brief, architecture, technology research, performance plan, threat model, UI/UX system, operations runbook, limitations/risk register and observability spec created.
- ADRs created for hybrid SMB + transfer mode, Tauri/Rust, adaptive compression, transport, integrity/commit, observability, File Provider future option, process visibility.
- Functional/non-functional requirements, plan, tasks, evidence and contracts created.
- IDE prompts and host-specific adapters created.
- User's AI engineering playbook preserved unchanged; starter kit retained in reference directory.

## 4. Verification evidence

- Pack file inventory was inspected.
- Prior pack validation reported 61 files, JSON token parse and Markdown fence checks, and ZIP integrity; see the pack creation output in the originating conversation. This handoff does not claim the application or benchmarks were tested.
- No source code build, unit/integration test, performance benchmark, security audit or real remote route test has been run.

## 5. Decisions and rationale

Proposed baseline (requires human review):
- SMB3 remains Drive Mode for normal Finder filesystem behaviour.
- A separate Rust transfer service/API handles managed transfers, adaptive compression, resumability, verification and progress.
- Tauri 2 + React/TypeScript + Rust.
- Tailscale for private network connectivity; direct LAN route preferred when at home.
- Zstd/LZ4/raw decisions are benchmark-driven; do not recompress already-compressed data without demonstrated benefit.
- No public SMB, public listener, router port forwarding, arbitrary shell execution or DropDock-owned relay in V1.
- Apple File Provider is a later feasibility spike.

## 6. Open questions

- Which transfer transport and framing performs best on target hardware? Must benchmark TCP/TLS baseline before considering QUIC.
- How should local/remote route selection behave under changing Wi-Fi, NAT and relay conditions?
- What is the actual end-to-end throughput for large files and 10k-small-file corpora? Not yet measured.
- What native Finder integration is feasible without making V1 depend on Apple's File Provider extension?
- Which code-signing/notarization and Linux package formats are selected after implementation setup?
- Is the existing Tailscale tray GUI fully working? Not confirmed.

## 7. Remaining work

See `specs/0001-dropdock-platform/tasks.md`. Only DD-001 is READY. Next model must perform read-only discovery and report findings. Human review is required before DD-002/G1.

## 8. Exact next action

Run `prompts/00-project-discovery.md` under the rules in `AGENTS.md` and `START_HERE_FOR_IDE.md`. Do not write code, install dependencies, benchmark, access the network, or change either user's machine.

## 9. Do not repeat

- Do not recreate the documentation pack from scratch.
- Do not re-decide already documented proposed architecture without identifying the ADR/spec and presenting evidence for a change.
- Do not claim compression speed, transfer speed, remote availability or security certification before testing.
- Do not assume any previous agent conversation is available.
