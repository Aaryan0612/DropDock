# DropDock — current state

**Snapshot version:** 10  
**Updated:** 2026-12-16  
**Project pack:** v1.2.2 visual quality, GSD quickstart and context-preservation checklist  
**Implementation status:** `DD-001`, `DD-032`, and `DD-023` (`PLAN-0002` **APPROVED**) are `DONE`. `ADR-009` and `storage-commit.md` are `ACCEPTED`/`APPROVED`; `ADR-002` and `ADR-005` are `DEFERRED FOR V0.1`. `DD-024` is `READY` (no application source code exists yet).

> This is the fast resume index, not the source of truth. A new agent must inspect actual source, tests, task ledger, evidence and worktree.

## Current product objective

Build a private storage and managed file-transfer service around the HP Zorin laptop's 1 TB Toshiba HDD. The confirmed device roles are:

- MacBook Air M4: primary workstation and first browser client.
- Windows desktop: secondary compute workstation and optional second browser client.
- HP 15s-gr0xxx / Zorin OS 18.1: storage/server only; expected data root `/srv/storage`.

DropDock is not a unified workstation, remote desktop, KVM, shared mouse/keyboard product or compute-pooling system. See `docs/10-device-topology-and-scope.md`.

## Accepted v0.1 direction (2026-12-16 via ADR-009 & amended PLAN-0002)

- Web-first app hosted on HP (`127.0.0.1:8787` loopback-only behind operator-configured Tailscale Serve; no LAN/public listener).
- **Backend:** Go `1.27.5` (`os.Root` + explicit mount-identity verification; `CGO_ENABLED=1 go test -race` vs. `CGO_ENABLED=0` prod builds; no database in v0.1). Go toolchain not yet installed locally on Mac.
- **Auth & Persistence:** Local `dropdock init-auth` CLI with HP-benchmarked Argon2id on NVMe, in-memory sessions, JSONL append-only activity log on NVMe with bounded retention/rotation.
- **Frontend:** React + TypeScript + Vite built to static assets and embedded/served by Go (no Node.js runtime on HP).
- **Integrity & Uploads:** `dropdock.file-receipt.v1` (`algorithm: "sha-256"`) issued only after staged verification & race-free atomic no-overwrite commit; upload defaults `100 GiB` max file, `1,000` files max folder, `2` concurrent uploads, `max(20 GiB, 5%)` disk reserve with concurrent reservation accounting; BLAKE3 deferred to chunked/resumable transfers.
- Mac Safari/Chrome and Windows Chrome/Edge clients; Tauri/Rust (`ADR-002`) is `DEFERRED FOR V0.1`.
- Keep Samba SMB3 separate for normal Finder/Explorer drive access.
- Keep the service loopback-bound; consider reviewed Tailscale Serve for private HTTPS access. No public listener, Funnel, public SMB or router forwarding.
- Make browsing, folder creation, upload, download, conflicts and truthful progress work first.
- Defer deletion/Move, sync, resumability, compression, native clients, File Provider, remote desktop and hosting control-panel features.
- See proposed `docs/decisions/ADR-009-web-first-hp-hosted-mvp.md` and `specs/0002-web-first-mvp/spec.md`. ADR-009 requires explicit human acceptance.

## Actual repository state observed 2026-12-16

- The documentation pack contains no `go.mod`, `cmd/`, `internal/` application source or frontend runtime. No language/toolchain selection has been approved.
- No application tests/builds were run as part of this documentation revision.
- The current workspace has no `.git` metadata. There is no branch, commit or clean-diff claim. Do not initialize Git without authorization.
- No real HP services, firewall, Tailscale, Samba or user storage were changed in this documentation update.

## Confirmed HP facts from prior user-provided outputs

- HP 15s-gr0xxx, AMD Ryzen 3 3250U, 2 cores / 4 threads, 8 GB installed RAM.
- Zorin OS 18.1, Ubuntu 24.04 base; prior observed kernel 6.17.0-20-generic.
- Kingston 250 GB NVMe for OS; Toshiba 1 TB HDD ext4 at `/srv/storage`.
- Samba `[Storage]` share was working from Mac at home.
- Tailscale was installed on Mac and HP; exact current addresses are intentionally not recorded.
- UFW was active with a home-subnet SMB allowance at the time of the earlier configuration. Re-inspect before any changes.
- Off-home access and closed-lid thermal reliability remain unverified.

## Current task and next action

**Completed:** `DD-001` (`DONE`), `DD-032` (`DONE`), `DD-023` (`DONE`; `PLAN-0002` `APPROVED`, `evidence.md` E-011).  
**Next READY task:** `DD-024` — Create Go `1.27.5` & React/TS/Vite foundation, `init-auth`, sessions & CSRF (`READY`).  
**Next action:** When instructed to begin `DD-024` (using `prompts/04-implement-one-task.md`), install/verify Go `1.27.5` locally and implement `DD-024` only.

## Approval boundaries

No agent may autonomously change the HP, install or enable services, modify `/etc/fstab`, UFW, Samba, Tailscale policy, mounts, lid/power behavior, router settings, expose public endpoints, rotate credentials, deploy, publish or alter/delete/move user data. Prepare an exact plan and wait for explicit approval.

## Latest handoff

[`HANDOFFS/2026-12-16T1455Z__DD-023-FINAL__Antigravity.md`](HANDOFFS/2026-12-16T1455Z__DD-023-FINAL__Antigravity.md)
