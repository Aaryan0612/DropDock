> **web-first MVP status note (2026-12-16):** Sections recommending Tauri + Rust and a Rust-native transfer client are historical proposals, not the proposed v0.1 implementation stack. See `docs/02-architecture.md` and proposed ADR-009. Re-check current official versions and advisories before adopting any dependency.

# Technology Research and Selection

**Research snapshot:** 2026-12-06. Re-check official documentation, versions, advisories and licenses before pinning dependencies. This is an engineering recommendation, not an assertion that any one algorithm is universally fastest.

## 1. Existing options and what they solve

| Existing tool/technology | What it already does well | Why it is not the complete DropDock product |
|---|---|---|
| Samba / SMB3 | Mature filesystem sharing; mounts in Finder and Linux file managers; suitable for Drive Mode | Does not provide DropDock's transfer timeline, adaptive compression, resumable app jobs or app-level receipts; normal SMB writes are not transparently compressed by DropDock |
| Tailscale | Private networking, identity, NAT traversal, direct/relay fallback, WireGuard end-to-end encryption | Network layer only; not a file browser, transfer UI, job system or storage manager |
| LocalSend | Convenient local AirDrop-like transfer across platforms | Primarily local-network transfer; not the persistent mounted-drive or always-on home-storage experience; remote access needs separate overlay/routing |
| Syncthing | Continuous folder synchronisation, versioning/conflict mechanisms | Sync semantics are different from explicit copy/move/archive; deletions and changes can propagate; not a substitute for independent backup |
| rclone | Excellent CLI for copying/syncing many cloud and remote storage backends | Broad tool, not a polished Mac↔HP native UX; may be an optional diagnostic/interop tool, not a mandatory runtime dependency |
| Nextcloud | Web/mobile collaboration, file sync, sharing, apps | More services and resource overhead; not required for a fast private LAN drive; defer unless web collaboration becomes a real requirement |
| macOS File Provider | Native system integration for remote file providers, placeholders and local replicas | Requires a native Apple extension and sync semantics; not delivered by a Tauri UI alone; schedule as a later macOS-specific project |
| NFS | Strong Unix filesystem semantics in suitable trusted networks | Less suitable than SMB for the target Finder/Windows-style interoperability; not the default path |

## 2. Desktop architecture: Tauri 2 + Rust + React/TypeScript

**Select for the cross-platform UI shell:** Tauri 2, React, TypeScript, Rust core.

Rationale: Tauri uses the operating-system WebView and a Rust backend; it avoids shipping a separate Chromium runtime as Electron does. This is attractive for the HP's 8 GB / dual-core limits. It does not mean zero runtime overhead: profile the actual app, WebView and plugins on both target machines. Restrict Tauri capabilities to the minimum; the front end must not receive generic shell/process permissions.

Alternative: native SwiftUI app on Mac + GTK/libadwaita app on Linux. This can provide more native polish but duplicates a large amount of UI and behavior. Revisit only if Tauri integration cannot meet Finder/File Provider/desktop UX requirements.

Version policy: pin exact stable versions in lockfiles; run `cargo audit`, `cargo deny` or equivalent; check platform minimum versions and Tauri plugin permissions before adoption. Do not copy a floating `latest` dependency into a release build.

## 3. Drive integration strategy

### v1

Keep Samba SMB3 for Finder/Finder dialogs and Zorin Files. Use SMB3 dialect negotiation; require signing/encryption where policy and client/server support allow without unacceptable throughput regression. Benchmark encryption on the real devices. Access only via home LAN and Tailscale; never expose port 445 to the public internet.

### later macOS-native integration

Prototype `NSFileProviderReplicatedExtension` in Swift when DropDock's API and remote sync model are stable. Apple File Provider is designed for exposing remote documents to other apps. The system can manage local replicas while the extension fetches, enumerates and syncs content. This provides a better cloud-drive placeholder/offline behavior than a custom FUSE mount. It carries significant complexity: enumerators, change tracking, materialisation, upload conflict resolution, eviction, file coordination, app extension lifecycle and App Store/signing constraints. Do not make this the first milestone.

### Linux-native integration

Continue SMB for the Finder-like filesystem experience; a future FUSE filesystem is only justified if it provides a concrete capability not supplied by SMB. FUSE adds kernel/user-space boundary, caching, locking, offline and consistency complexity. Defer.

## 4. Network transport

### Selected MVP

- Rust async runtime: Tokio with bounded channels and explicit backpressure.
- HTTP/1.1 or HTTP/2 over TLS 1.3 for the application protocol; benchmark both before choosing one.
- Tailscale supplies private reachability and WireGuard end-to-end encrypted network connectivity for remote use. Keep application authentication and authorization regardless of route.
- At home, connect to authenticated local device endpoint; do not trust mDNS announcements alone.
- Route resolver tries trusted LAN endpoint, then Tailscale identity. Do not hard-code IPs. Route type is visible in Activity.

### QUIC/HTTP3 candidate

QUIC has multiplexed streams, independent stream delivery, integrated TLS 1.3 and connection migration. Quinn is a Rust QUIC implementation. It may help on lossy/high-latency remote links, but does not automatically outperform TCP on a stable LAN, and adds protocol and debugging complexity. Implement behind a `Transport` trait only after the TCP/TLS baseline is benchmarked. Compare same files, same route, equal encryption, warm/cold caches and multiple runs. Do not choose based on marketing claims.

## 5. Compression algorithms

### Key principle

The objective is **minimum end-to-end time**, not maximum compression ratio. Compression helps only when the time saved on transfer exceeds CPU time for compression and decompression. For a two-core Ryzen 3, aggressive compression may make total time worse and compete with the desktop.

### Candidate codecs

| Codec | Strength | Trade-off | DropDock role |
|---|---|---|---|
| Zstandard (Zstd) | Strong speed/ratio balance; multiple levels; streaming frames; broad support | Higher levels consume more CPU; performance depends on data and implementation | Primary candidate for compressible payloads; start benchmark at level 1, then compare levels 1–3 and a fast mode |
| LZ4 | Extremely fast compression/decompression; low CPU cost | Lower compression ratio than Zstd | Low-latency fallback / small-file pack candidate when CPU is bottleneck |
| Raw (no compression) | Zero codec CPU, no expansion | Uses full network bytes | Default for already-compressed/incompressible files and when sampling predicts no gain |
| Brotli / gzip / XZ | Useful in web or archival contexts | Often slower or unnecessary for live interactive transfers; XZ especially CPU-expensive | Not in v1 hot path; support only if a demonstrated interchange need appears |

### Adaptive policy (initial specification, thresholds must be benchmarked)

1. Classify extensions/MIME only as a heuristic; never assume extension proves content.
2. Skip compression by default for known compressed formats: JPEG/HEIC/AVIF/PNG/WebP, MP4/MOV/MKV, MP3/AAC/FLAC, ZIP/7z/RAR, PDF (often mixed; optional sampling), DOCX/XLSX/PPTX, already compressed disk images and encrypted files.
3. For eligible file types, read a bounded sample (e.g. 256 KiB–1 MiB, benchmark-selected), run fast compression into a bounded buffer, and calculate estimated savings. If expected savings do not exceed the configured threshold after codec overhead (initial experiment 3–8%), send raw. Never copy entire file into a buffer to sample.
4. For small-file trees, package file records into a streaming container and compress the combined stream. Do not create a full temporary archive on the Mac. Keep per-file manifest and path boundaries.
5. Use Zstd level 1 as first benchmark candidate, LZ4 as speed baseline; record codec, level, original bytes, wire bytes, compression/decompression time and CPU time per file/job. Default may change after target hardware benchmark.
6. Codec is negotiated from a fixed allowlist. Receiver never accepts arbitrary codec names, dictionaries or unbounded frame windows from a peer.
7. Stream Zstd independent frames for retryable blocks where practical; ensure frame size/chunk boundaries are documented. Do not claim arbitrary byte-offset resume inside a non-seekable compressed stream unless the frame/index design supports it.
8. Decompress under strict maximum output bytes, maximum expansion ratio, CPU/time quotas and disk-space reservation. Reject malformed/truncated frames.

### Why not always compress everything?

Already compressed files typically have little headroom. Recompressing a large video or ZIP can waste the HP's CPU and slow down the application. Some PDFs contain text and some contain embedded images; sampling can be beneficial. Benchmark representative real data instead of relying only on extension.

## 6. Integrity and checksums

> **v0.1 scope note (2026-12-16):** Per accepted `ADR-009`, v0.1 file-integrity receipts use `algorithm: "sha-256"` (`dropdock.file-receipt.v1`). `BLAKE3-256` (`ADR-005`) is deferred until chunked/resumable transfer implementation.

Select BLAKE3-256 for per-file and chunk integrity. It is a cryptographic hash with SIMD and parallel implementations; its official implementation includes a Rust crate. BLAKE3 is not a password hashing/key-derivation function. For device secret derivation/password storage, use a reviewed KDF or OS credential store, never raw BLAKE3 of a password.

Use TLS 1.3 and Tailscale WireGuard for confidentiality/in-transit authentication. BLAKE3 is for data integrity and resume/commit validation; it does not authenticate a peer or encrypt a file. If content is ever stored encrypted at rest in a future feature, select an established AEAD (e.g. AES-256-GCM or ChaCha20-Poly1305) with nonce discipline and independent security review; do not invent a format in v1.

## 7. Storage, state and backpressure

- HP data: ext4 at `/srv/storage`.
- HP app state: local NVMe, `/var/lib/dropdock`; logs `/var/log/dropdock`.
- Local desktop state: OS Application Support directory.
- SQLite WAL for local job state. For critical commit/receipt records, use durable transaction settings (e.g. `synchronous=FULL`) and test power-loss recovery; WAL with `NORMAL` may lose recent commits after power loss.
- Tokio bounded channels; enforce max in-flight bytes per job and global concurrency. Do not allow queue growth proportional to file size.
- Start with one large-file transfer stream and low bounded concurrency for small-file batches; tune based on 2-core HP results, never assume more parallelism is faster.

## 8. Secrets and credentials

- macOS: Keychain Services for private keys, session credentials and refreshable device secrets.
- Linux desktop: Secret Service API/libsecret where available; daemon service credentials should be provisioned through a protected root/admin-owned setup step and readable only by the service account.
- No secrets in command-line args, environment variables, logs, Activity event payloads, SQLite plaintext fields or exported diagnostics.
- Pair with short-lived one-time code / QR; bind accepted identity to device public key; revoke a device explicitly.
- Avoid storing Tailscale auth keys in DropDock. Use the installed Tailscale daemon/CLI only for status and endpoint discovery; do not log auth keys.

## 9. Alternatives and decision

- **Do not replace SMB**: retain as Drive Mode fallback and native Finder filesystem route.
- **Do not depend on Syncthing for explicit file transfer**: it is a sync engine; sync/delete behavior is not equivalent to copy/move receipts.
- **Do not add Nextcloud initially**: unnecessary extra stack for a private Mac↔HP use case.
- **Do not create a custom VPN**: use Tailscale.
- **Do not add DropDock cloud relay**: out of scope and increases cost/security obligations.
- **Do not start with Apple File Provider**: add after protocol and transfer semantics are stable.

## 10. Revalidation before implementation

At project setup, agents must check current stable versions, platform compatibility, CVEs/advisories, licenses, Tauri capability permissions, Rust crate activity, Apple entitlement/signing requirements, Samba SMB dialect/encryption behavior and Tailscale ACL/Serve behavior. Record exact selected versions and source links in lockfiles and a dependency register. If source material conflicts, stop and flag it; do not guess.
