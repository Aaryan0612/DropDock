> **Web-first MVP plan note (2026-12-16):** This plan reflects the earlier broader Tauri/Rust proposal. Do not execute its native-client tasks for v0.1 while ADR-009 is proposed. The current candidate build sequence is in `docs/11-web-first-mvp-and-roadmap.md` and the canonical task ledger rows DD-023–DD-031.

# PLAN-0001: Technical Implementation Plan

**Status:** Proposed (G2 pending human approval). No application implementation has been started.

## 1. Foundation and workspace

- Use a Cargo workspace for shared Rust crates and the HP daemon; use Tauri 2 + React/TypeScript desktop shell, with OS-specific adapters.
- Keep code in a monorepo with folders for apps, services, crates, contracts, docs and tests. Do not generate scaffold until DD-001 discovery confirms no repo already exists.
- Pin all versions; commit lockfiles; add formatting/lint/typecheck/tests/CI early.
- Use strict TypeScript, Rust clippy warnings-as-errors and dependency security/licensing checks.

## 2. Proposed repository layout

```text
dropdock/
  AGENTS.md  README.md  Cargo.toml  pnpm-workspace.yaml
  apps/desktop/                 # Tauri shell; shared React UI
  apps/macos-integration/       # Later native Swift File Provider extension
  services/receiver/            # HP Rust daemon
  crates/protocol/              # Versioned wire contracts and message types
  crates/transfer/              # Streaming, chunking, manifest, resume
  crates/compression/           # Adaptive codec policy
  crates/integrity/              # BLAKE3 + commit receipts
  crates/storage/                # Rooted filesystem and volume guard
  crates/route/                  # LAN/Tailscale discovery and route policy
  crates/activity/               # Events, audit ledger, redaction
  crates/platform/               # OS-specific credential/mount/service adapters
  contracts/                     # OpenAPI/protocol/event schemas
  specs/                         # This feature spec and later feature specs
  docs/                          # Product, architecture, UX, operations, risk
  tests/                         # Integration, e2e, fuzz and perf fixtures
  scripts/                       # Reproducible non-destructive dev/bench scripts
  .agents/skills/                # project-specific Agent Skills
```

This is a proposal, not a requirement to create every crate at once. Create a module only when the first vertical slice needs it.

## 3. Core crate boundaries

- `protocol`: versioned request/response/event structs, capability negotiation and typed error codes; no filesystem access.
- `storage`: mount identity guard, rooted path APIs, staging, conflict handling and commit; no network.
- `integrity`: BLAKE3 file/chunk hashing and manifest receipts; no secrets/auth.
- `compression`: sampling, type hints, codec allowlist, bounded compression/decompression; deterministic tests.
- `transfer`: async bounded pipeline, chunk scheduler, resume/idempotency; depends on protocol/storage/compression/integrity.
- `route`: LAN and Tailscale endpoint discovery/health; discovery is not authentication.
- `activity`: event schema, monotonic sequence, redaction and retention.
- `receiver`: auth, HTTP/TLS, orchestration, systemd integration; unprivileged.
- `desktop`: UI + typed commands; cannot call arbitrary shell.
- `platform`: Keychain/Secret Service, Finder mount, Linux service/mount adapters. Privileged operations are explicit and reviewed.

## 4. Vertical slice sequence

### Stage A — Repository discovery and engineering foundation

Inspect repo/toolchains and confirm current OS details; define workspace skeleton only after approval. Set up CI, lockfiles, tests, license/SBOM and structured logs.

### Stage B — Local receiver + safe storage core

Build a loopback-only receiver and storage guard; test a single local file into a temporary test directory, stage, hash and atomic commit. Do not deploy to `/srv/storage` yet.

### Stage C — Transfer protocol and adaptive engine

Manifest, bounded chunking, retries, idempotency, raw/Zstd/LZ4, BLAKE3, small-file streamed bundling, decompression limits, cancellation and recovery. Benchmark on Mac/HP before any default codec choice.

### Stage D — Authenticated LAN + Tailscale route

Pairing, application auth, TLS, endpoint discovery and route telemetry. Test direct LAN, tailnet direct and relayed route if possible. No public endpoint.

### Stage E — Desktop UX + activity trace

Tauri UI for Drive/Transfer/Activity/Settings; drop zone; truthful states; operation inspector; process view; copy/move flow. Integrate with real receiver only.

### Stage F — Drive Mode, installation and hardening

SMB mount helper, signed packages, systemd service, UFW plan, server mode, backup/restore, off-home validation. File Provider remains separate later stage.

## 5. Key technical contracts

- Transfer session: paired device, capability negotiation, unique idempotency key, destination relative path, conflict policy, codec policy, limits.
- Manifest: canonical relative paths, file size, portable metadata, source fingerprint, per-file BLAKE3 digest (or digest computed while streaming), safe type only.
- Chunk: job ID, file ID, index, offset, logical bytes, encoded bytes, codec/frame info, chunk digest; retries are idempotent.
- Receipt: final path (relative), file size, digest, commit timestamp, durable state, receiver version.
- Activity: stable event ID, job ID, sequence, UTC time, stage, result, route, metric summary, redacted detail.
- Errors: stable code, retryability, user-safe message, technical details in redacted event.

## 6. Storage and commit algorithm

1. Validate user/device authorisation and storage root identity.
2. Validate all manifest path components and quotas.
3. Reserve space conservatively; reject if unknown or insufficient.
4. Create private per-job staging directory inside `/srv/storage/.dropdock-staging`.
5. Stream chunks to bounded file handles; persist verified chunk map.
6. When file complete, flush data according to durability setting, verify BLAKE3 over original bytes, set supported metadata.
7. Commit file using same-filesystem atomic rename; fsync parent where required.
8. Commit manifest/receipt in SQLite transaction configured for durable critical records.
9. For directory jobs, publish directory only after all file commits using staging tree rename where possible; if destination exists, use conflict policy and rollback record. If global atomicity is not possible, surface partial-commit state explicitly and provide deterministic recovery.
10. For Move, client rechecks source file identities/digests, obtains final user confirmation, then deletes source; record per-file deletion result. Never silently retry deletion.

## 7. Verification strategy

- Unit: codec decision, path normalisation, chunk maps, manifest, state machines, idempotency, BLAKE3, redaction.
- Integration: receiver + filesystem staging/commit, low space, wrong mount, SMB/mount helpers, Tailscale route.
- Property/fuzz: path handling, archive/package parser, decompressor, frame decoder, protocol parser.
- Fault injection: network drop, process kill, disk full, power loss simulation, source mutation, duplicate commit.
- Cross-platform: macOS arm64 and Linux x86_64 CI; actual manual HP and Mac performance runs.
- Security review: independent reviewer for pairing/auth, paths, archive, Move/delete, service sandbox and update chain.
- UX: visual regression, accessibility and manual keyboard/screen-reader pass.

## 8. Rollout and recovery

- No migration of user's existing storage content in first MVP.
- Install receiver as opt-in; service starts only after explicit approval.
- App writes only to a dedicated staging path and chosen destination under `/srv/storage`.
- Disable app-managed auto-delete and replace until tests pass.
- Keep SMB operational as fallback.
- Rollback removes only DropDock packages/service state after approval; never remove user files or alter Samba/fstab/UFW automatically.

## 9. Dependencies to confirm before pinning

Tauri 2 and plugins, Rust stable toolchain, Tokio, HTTP/TLS library, Zstd crate/native implementation, LZ4, BLAKE3 crate, SQLite, serde, tracing, platform keychain/secret-service APIs, native file dialogs/drag-drop, Tailscale installed service API/status method, systemd integration. For each, record version, license, maintenance, security advisories and supported targets. No crate should be selected solely because it is familiar to an LLM.
