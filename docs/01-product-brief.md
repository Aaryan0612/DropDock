# DropDock — Product Brief

**Status:** Product direction updated; web-first MVP proposed for human review  
**Version:** 1.1.0  
**Product owner:** Human user  
**Updated:** 2026-12-16

## 1. Product statement

DropDock is a private personal storage and managed file-transfer system. It makes the HP Zorin laptop's 1 TB HDD easy to access from the user's primary MacBook Air M4, with the Windows desktop as an optional second browser client. The HP is a storage/server machine—not a third daily workstation.

The recommended v0.1 is a lightweight HP-hosted web application. Existing Samba remains available for Finder/Explorer network-drive access. DropDock adds a more observable, safer managed-transfer workflow.

## 2. Confirmed device roles

- **MacBook Air M4:** primary workstation, first client and primary source/destination for files.
- **Windows desktop:** secondary compute workstation. It runs Windows-native workloads and may use DropDock through a browser; DropDock does not pool its compute with the Mac.
- **HP 15s-gr0xxx / Zorin OS 18.1:** storage server only. Observed hardware is Ryzen 3 3250U (2 cores / 4 threads), 8 GB installed RAM, 250 GB NVMe system disk and 1 TB Toshiba HDD mounted at `/srv/storage`.

See `docs/10-device-topology-and-scope.md` for the canonical topology and boundaries.

## 3. User problem

The MacBook has constrained internal storage. The HP has a 1 TB HDD. The user needs to offload files and project folders, browse storage, retrieve files and reach the storage privately while away from home. The HP must remain lightweight and safe; it is not redundant storage or a managed cloud provider.

Historical observations include an approximately 129 Mbps iperf3 receiver average in one 5 GHz LAN test and a much slower Finder/SMB transfer of a folder containing many small files than a ZIP of the same folder. These are anecdotal, not controlled benchmarks.

## 4. Product goals

1. Provide a simple browser-based storage interface from Mac and Windows.
2. Preserve existing SMB3 Finder/Explorer access as a separate Drive Mode.
3. Provide safe managed uploads/downloads with visible progress, conflicts and committed outcomes.
4. Fail closed if the expected HDD is absent, wrong, read-only or unhealthy.
5. Keep idle CPU/RAM use low on the 2-core HP.
6. Work privately over the user's existing Tailscale network without public SMB, public relay or router port forwarding.
7. Add resumability, small-file batching, integrity receipts and adaptive compression only after the basic path is proven.
8. Provide evidence-backed backup and restore guidance; never imply one HDD is a backup.

## 5. Non-goals for v0.1

- Replacing Google Drive or offering a third-party cloud account.
- Public Internet SMB or a public DropDock endpoint.
- KVM, shared keyboard/mouse, display extension, window migration or compute pooling.
- Remote desktop, SSH terminal or arbitrary remote command execution.
- Public PaaS, general Docker manager or replacing Vercel/Railway as a managed hosting platform.
- Multi-user collaboration, mobile applications, multi-server clusters or a paid SaaS.
- Delete, Move, Replace, sync, native Finder File Provider or transparent SMB compression.

## 6. Product modes

### Drive Mode

The existing Samba SMB3 share remains the native filesystem-style access route in Finder/Explorer. Ordinary SMB writes are not DropDock managed, compressed or resumable.

### Transfer Mode

The recommended web-first DropDock UI provides managed file/folder upload and download. It reports real server outcomes and avoids silent overwrites. Later iterations can add chunk-resume, file manifests, content hashing, small-file bundling and adaptive lossless compression.

## 7. Success measures

- No data loss in tested success/failure/conflict/interruption cases.
- No writes outside the verified `/srv/storage` root.
- Existing destination files remain unchanged on conflicts.
- Downloaded bytes match the committed source bytes.
- Mac Safari and Windows Chrome/Edge workflows are validated on actual devices.
- Off-home access works over the private tailnet without public exposure.
- Idle resource use is measured on the HP and remains acceptable.
- Performance claims are based on repeatable benchmarks on the actual hardware.

## 8. Architecture status

The previous Tauri + Rust architecture is retained as a future option. The recommended v0.1 web-first architecture is documented in `docs/02-architecture.md` and proposed in `docs/decisions/ADR-009-web-first-hp-hosted-mvp.md`. The product owner must accept or reject ADR-009 before implementation scope changes.
