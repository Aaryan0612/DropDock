# ADR-009: Web-first HP-hosted MVP

- **Status:** ACCEPTED (2026-12-16)
- **Date:** 2026-12-16
- **Decision owners:** Product owner / implementation architect
- **Related:** ADR-001, ADR-002, SPEC-0001, SPEC-0002

## Context

The user's confirmed topology is:

- MacBook Air M4 is the primary workstation.
- Windows desktop is a secondary compute workstation.
- HP laptop running Zorin OS is primarily a storage/server machine.

The initial product goal is to offload and retrieve files from the Mac, not to create a unified desktop environment. The previous architecture proposal called for Tauri + Rust native clients, which adds client packaging and cross-platform integration before the core storage workflow is proven. The current documentation pack does not include an application implementation. The implementation agent must compare a lightweight Go service with the earlier Rust proposal during DD-001/DD-023 and record the selection before scaffolding.

## Accepted decision (2026-12-16)

For v0.1, DropDock uses a web-first, HP-hosted architecture with the following approved stack and constraints:

- **HP backend (Go 1.24+):** A lightweight, unprivileged Go HTTP service running on the HP owns the storage boundary, authentication/sessions, CSRF/origin checks, and streaming transfer API.
  - **Toolchain & build policy:** Require Go 1.24+ for `os.Root`; pin and document the exact development toolchain in `go.mod` and `README`/build docs. Prefer CGO-disabled builds (`CGO_ENABLED=0`) where all dependencies permit.
  - **Dependency & state policy:** Prefer the Go standard library (`net/http`, `crypto/sha256`, `crypto/rand`, `os.Root`, `embed`). Do not introduce unnecessary dependencies or database complexity; any third-party dependency must be pinned, license-checked, and justified for minimal footprint.
- **Browser frontend (React + TypeScript + Vite):** Build the UI as static assets using React, TypeScript, and Vite on the development workstation, then embed/serve the built static bundle directly from the Go binary (`embed.FS`). **No Node.js runtime is required or installed on the HP.**
- **File-integrity receipts (SHA-256):** Use `algorithm: "sha-256"` with a separate versioned receipt schema (such as `dropdock.file-receipt.v1`) for v0.1 upload/commit receipts. Defer `BLAKE3` (`ADR-005`) until chunked/resumable transfer implementation.
- **Clients & Samba:** Mac uses Safari/Chrome; Windows uses Chrome/Edge. Existing Samba remains the Finder/Explorer network-drive path. Native Tauri/Rust clients (`ADR-002`) are explicitly **DEFERRED FOR V0.1**.
- **Deployment & network:** Cross-compile a static Go binary for `linux/amd64`. In production, bind to loopback (`127.0.0.1`) on the HP behind a reviewed Tailscale Serve configuration for private HTTPS. No Tailscale Funnel, public listener, public SMB, or router port forwarding. Keep application authentication and CSRF protection enabled even behind Tailscale.
- **Storage & mount safety:** `os.Root` provides race-resistant rooted path handling, **but does not replace filesystem mount-identity verification** (fail closed if `/srv/storage` is missing, wrong UUID/filesystem, or read-only). Store service state/logs/config on the NVMe.
- **Resource constraints & performance budgets:**
  - Target HP hardware: Ryzen 3 3250U (2 cores / 4 threads), 8 GB RAM, 1 TB Toshiba HDD. Stream request/response bodies with bounded concurrency and backpressure; never buffer complete large files or directory trees in RAM.
  - Browser targets (per `docs/15-visual-design-and-performance-quality-bar.md`): LCP < 2.5 s on home LAN, INP < 200 ms, CLS < 0.1, initial compressed JS budget near or below 250 KB, and bounded directory pagination.

No application source code is included in this documentation pack. Do not scaffold or install Go/frontend dependencies until `DD-032` is complete and `DD-023`/`DD-024` are explicitly authorized.

## Why

- Matches the actual device roles.
- One client implementation works from Mac and Windows browsers.
- Avoids maintaining native Mac and Windows clients before the workflow is validated.
- Keeps the HP service lightweight and storage-focused.
- Preserves the option to build a native client later if browser limitations are demonstrated.

## Consequences

### Positive

- Faster path to a useful end-to-end storage product.
- Fewer packaging, signing, native IPC and OS integration concerns.
- Browser access from both Mac and Windows.
- The IDE can select a lightweight server stack based on actual toolchain availability and security/performance evidence.

### Negative / trade-offs

- Browser upload/download behavior varies by browser and OS.
- Browser tab suspension, sleep and network loss can interrupt transfers unless resumability is implemented.
- Native Finder integration and background transfers are more limited.
- Web session, CSRF, cookie, origin and TLS handling become critical security requirements.
- A native application may still be needed for seamless OS integration later.

## Alternatives considered

1. **Tauri + Rust desktop clients:** richer native experience, but greater initial complexity and multiple platform deliverables. Defer until browser MVP exposes a concrete limitation.
2. **TwinDesk-style device unification:** outside DropDock's storage/transfer responsibility.
3. **RustDesk-style remote desktop:** separate administration tool; not a storage interface.
4. **Samba only:** already works for normal filesystem access but does not deliver DropDock's managed transfer workflow, receipts or activity.

## Security and operations constraints

- The application must authenticate every operation; Tailscale membership alone is not application authorization.
- Run unprivileged and root-scoped to the verified storage filesystem.
- Keep database/config/logs on the NVMe, not the SMB share.
- Fail closed if the expected HDD is absent, wrong, read-only or unhealthy.
- No arbitrary shell or Docker management API.
- Public website hosting is a separate home-server workstream and must not expose DropDock or Samba.
- No OS/service/firewall/Tailscale changes without explicit human approval.

## Acceptance criteria for this ADR

- Product owner accepts the Mac/Windows browser-client model for v0.1.
- IDE architecture review confirms the selected server stack and documents trade-offs against the earlier Rust proposal.
- Updated spec/plan/tasks and security model agree.
- Existing Rust/Tauri ADR is explicitly marked deferred for v0.1, not silently erased.
