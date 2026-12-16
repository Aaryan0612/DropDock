> **Web-first MVP scope note (2026-12-16):** This document remains the broader long-term platform specification. The first release is now proposed as a browser-based storage workflow on the HP, defined by `specs/0002-web-first-mvp/spec.md` and ADR-009. Requirements that assume a Tauri/Rust native client, native pairing UX, Move, sync, File Provider or a full process explorer are future scope unless they are explicitly included in SPEC-0002.

# SPEC-0001: DropDock Private Network Drive and Transfer System

- **Status:** Draft for human approval (G1)
- **Version:** 1.0.0
- **Owner:** Product owner / human user
- **Scope:** MacBook Air M4 ↔ HP Zorin OS 18.1; single-owner tailnet; one `/srv/storage` volume.

## 1. Problem and outcome

Users need to offload large files and project folders from a constrained Mac to a home HP storage server and retrieve them with minimal friction. The solution must combine a Finder-friendly network drive with a fast, recoverable drag-and-drop transfer application. It must be secure by default and make all DropDock-owned work visible and traceable.

## 2. Actors and permissions

- `Owner`: pairs devices, views and writes storage, configures destinations, approves moves/deletions, manages devices and service settings.
- `Paired device`: may receive only the explicitly granted read/write operations; cannot administer host OS or execute shell commands.
- `Unauthenticated peer`: no access beyond a bounded, one-time pairing handshake when pairing mode is explicitly enabled.
- `OS operator`: human administrator may approve installation and privileged system changes.

## 3. Functional requirements

### Pairing, identity and device management

- **FR-001** The system shall support explicit first-time pairing between the Mac app and HP receiver using a short-lived, single-use pairing code or QR.
- **FR-002** Pairing shall display both device names and key fingerprints and require confirmation; replays and expired codes shall be rejected.
- **FR-003** The owner shall be able to revoke a paired device; revoked devices shall be denied subsequent sessions.
- **FR-004** The app shall discover the HP using trusted LAN discovery and Tailscale identity without requiring a user to type an IP address during normal use.
- **FR-005** The app shall distinguish LAN, Tailscale direct, Tailscale peer relay, Tailscale DERP relay, offline and unknown routes where the underlying status is available.
- **FR-006** Device status shall be backend sourced and include last-seen time; cached status shall be marked stale.

### Drive Mode

- **FR-007** The Mac app shall provide an explicit action to connect/disconnect the existing SMB share and display mount state and endpoint.
- **FR-008** The app shall never expose SMB to the public Internet or create router port forwarding/Funnel configuration.
- **FR-009** Drive Mode shall be labelled as ordinary SMB filesystem access; UI shall state that DropDock adaptive compression, job receipts and managed resumability apply only to Transfer Mode.
- **FR-010** The app shall detect an existing mount and avoid duplicate mount entries.
- **FR-011** A mount operation shall be previewed and user-approved; credentials shall use OS credential storage.
- **FR-012** If the HP is unavailable, Drive Mode shall show unavailable/offline state and disable write actions where it can control them; it shall not claim network storage is locally available.
- **FR-013** Unmount/eject shall warn when open files or pending writes may exist where detectable.

### Transfer Mode and file semantics

- **FR-014** The app shall accept file and directory drag-and-drop and an equivalent file-picker workflow.
- **FR-015** Before sending, the app shall display file count, logical bytes, destination, unsupported item types, conflict policy and enabled exclusions.
- **FR-016** The app shall support Copy and Move as distinct operations.
- **FR-017** Move shall execute copy → destination verification → durable commit receipt → source fingerprint recheck → explicit delete confirmation → source deletion. On any ambiguity or error, source remains intact.
- **FR-018** The transfer engine shall stream files and directory packages with bounded memory; it shall not buffer an entire large file/tree in memory.
- **FR-019** The engine shall support resumable chunk transfer using durable job state and idempotency keys.
- **FR-020** The engine shall support multiple bounded streams with configurable safe concurrency; default must be conservative on the 2-core HP.
- **FR-021** The engine shall detect file mutation during transfer and report/restart or require user action; it shall not commit an inconsistent source snapshot.
- **FR-022** The receiver shall write incoming data to a same-filesystem staging area and commit only after all required validation passes.
- **FR-023** Existing destination conflicts shall require explicit Skip, Keep both or Replace decision; no implicit overwrite.
- **FR-024** Cancellation shall stop network work safely and clean only uncommitted temporary data after job state is persisted.
- **FR-025** The receiver shall return a durable receipt for every committed job and every committed file.

### Compression and performance policy

- **FR-026** The engine shall support raw transfer, Zstandard and LZ4 via an explicit allowlist.
- **FR-027** Compression choice shall be based on file classification and bounded sampling; it shall minimise end-to-end time, not maximise ratio.
- **FR-028** Known compressed/encrypted file types shall bypass compression by default unless a measurable sample proves benefit and user policy allows it.
- **FR-029** Small-file directory transfers shall support streamed packaging that reduces per-file network and metadata round trips without creating a full-size temp archive.
- **FR-030** Compression shall be applied only in Transfer Mode; SMB Drive Mode writes shall not be represented as compressed by DropDock.
- **FR-031** The UI shall show actual codec/level, original bytes, transmitted bytes and measured saving; raw mode shall be explicitly shown.
- **FR-032** Compression/decompression shall obey bounded memory, max output size, expansion ratio and CPU/time limits.

### Integrity and storage safety

- **FR-033** Each original file shall be verified using BLAKE3-256 or an approved cryptographic hash algorithm recorded in the transfer manifest.
- **FR-034** Hash mismatch shall prevent commit and source deletion; the destination staging object shall be quarantined or safely discarded according to the recovery plan.
- **FR-035** The receiver shall verify `/srv/storage` is mounted from the configured expected volume UUID and filesystem, is writable and has sufficient free capacity before writes.
- **FR-036** If expected storage is absent, wrong, read-only or below reserve, new writes shall fail closed; they shall never be written to the underlying NVMe directory.
- **FR-037** Transfer paths shall be relative to the storage root and reject traversal, absolute paths, NULs and unsupported special files.
- **FR-038** Symlink behavior shall be reject-by-default in v1; the receiver shall never follow a link outside the storage root.
- **FR-039** The receiver shall enforce quotas and limits for job count, file count, file size, total expanded bytes, path length, directory depth, concurrency and in-flight memory.
- **FR-040** The receiver shall preserve file content and relative directory structure; metadata preservation beyond portable timestamps/mode bits shall be documented and tested.

### Activity, process visibility and traceability

- **FR-041** Every DropDock-managed job shall have a stable job ID and monotonic structured event timeline.
- **FR-042** Activity shall include state transitions, route, bytes, throughput, codec choice, retries, verification, commit receipt, error code and timestamps.
- **FR-043** ETA shall be shown only after enough valid throughput samples and must be labelled as an estimate.
- **FR-044** The app shall show the state and resource use of DropDock-owned background processes/services with PID, version, uptime, RSS/CPU samples, restart count and logs where available.
- **FR-045** External dependencies such as Tailscale, Samba and systemd mount shall be labelled as external integrations; DropDock shall not claim to audit or control every OS process.
- **FR-046** Privileged operations shall be represented as inspectable plans; commands/operations shall be typed and allowlisted, never arbitrary shell strings from UI or network.
- **FR-047** Event and diagnostic exports shall redact credentials, tokens, private keys, file contents and sensitive absolute paths.
- **FR-048** User shall be able to filter Activity by device, job, state, severity, route and time.
- **FR-049** User-initiated diagnostic export shall show a redaction preview and allow cancel.

### Reliability, settings and UX

- **FR-050** The HP receiver shall start at boot after explicit installation approval and restart on failure with bounded restart policy.
- **FR-051** The receiver shall recover interrupted jobs at startup and classify them as resumable, needs-review or failed; never falsely mark complete.
- **FR-052** The UI shall show low storage, missing disk, offline device, permission error, conflict, paused transfer, verification and partial failure states.
- **FR-053** The user shall configure compression policy, transfer concurrency, cache size and notification behavior within safe bounds.
- **FR-054** The user shall control whether Drive Mode auto-connects at login and whether local cache retains selected remote items.
- **FR-055** The app shall support dark/light themes, keyboard navigation, accessible labels and reduced motion.
- **FR-056** The app shall maintain recent transfer history locally; user can clear it according to retention policy.
- **FR-057** The app shall work without an external DropDock account or DropDock telemetry.
- **FR-058** The app shall not require Nextcloud or a DropDock-hosted relay for v1.
- **FR-059** The UI shall distinguish Copy from Move and explain that remote operations depend on the HP being powered, awake and reachable.
- **FR-060** The app shall present a clear onboarding checklist and a health summary for storage, receiver, Tailscale and SMB.

### Updates and operations

- **FR-061** Updates shall be signature-verified and provide rollback instructions; no unsigned auto-update.
- **FR-062** The setup workflow shall not modify fstab, UFW, Samba, Tailscale ACLs, lid/suspend policy or battery controls without explicit owner approval.
- **FR-063** A backup feature shall be considered incomplete until a restore test is recorded; the HDD itself shall not be labelled a backup.

## 4. Non-functional requirements

- **NFR-001 Performance:** Use target-device benchmarks defined in `docs/04-performance-plan.md`; don't promise absolute throughput before measurement.
- **NFR-002 Memory:** Stream with bounded buffers; target <=100 MiB idle RSS for HP receiver; establish measured active peak budget.
- **NFR-003 CPU:** Keep HP desktop responsive; conservative default concurrency and adaptive compression.
- **NFR-004 Security:** TLS 1.3/application device authentication; Tailscale private transport; least privilege; no public listener; see threat model.
- **NFR-005 Integrity:** No committed file without digest validation and durable receipt.
- **NFR-006 Reliability:** Interrupted jobs must be recoverable or clearly marked needs-review; never silently restart destructive Move.
- **NFR-007 Observability:** All DropDock-owned operations are traceable and exportable with redaction.
- **NFR-008 Compatibility:** macOS Apple Silicon and Zorin OS 18.1 x86_64 are initial targets; support other OS versions only after CI and manual validation.
- **NFR-009 Maintainability:** modular Rust workspace, documented contracts, automated tests, locked dependencies and SBOM.
- **NFR-010 Privacy:** telemetry off/absent by default; no file content collected.
- **NFR-011 Accessibility:** keyboard, screen reader, contrast, scalable text, reduced motion.
- **NFR-012 Availability:** service is available only when HP is powered, awake, networked and storage is healthy; clearly communicate prerequisites.

## 5. Acceptance criteria

- **AC-001** A fresh install can pair exactly one Mac and one HP using an expiring one-time code; expired/replayed code fails.
- **AC-002** A LAN connection is selected without manual IP entry and device identity is authenticated.
- **AC-003** When LAN path is unavailable but tailnet path is live, the app connects by Tailscale identity and shows route type.
- **AC-004** A 5 GiB test file transfers with bounded memory and matching BLAKE3-256 on source and destination.
- **AC-005** A 10,000-small-file corpus transfers with identical manifest structure and no extra temporary artifacts in final tree.
- **AC-006** Raw, Zstd and LZ4 policies are benchmarked on actual target devices; selected default beats raw on eligible corpus and bypasses compression when not beneficial.
- **AC-007** A transfer interrupted at 10%, 50% and 90% can resume or is safely classified; destination is never marked complete prematurely.
- **AC-008** A forced receiver crash during staging leaves no partial final file and can recover or clean staging safely.
- **AC-009** Move never removes source before verified destination receipt and explicit confirmation; source mutation prevents deletion.
- **AC-010** Path traversal, absolute path, NUL, symlink escape and special files are rejected.
- **AC-011** Missing/unmounted/wrong/read-only HDD prevents writes; no file lands on NVMe mountpoint.
- **AC-012** A conflict never overwrites without explicit Replace confirmation.
- **AC-013** A user can view job timeline with command/operation, state, route, timestamps and redacted error details.
- **AC-014** Process view accurately distinguishes DropDock-owned service from external Samba/Tailscale services.
- **AC-015** Logs/diagnostics contain no secrets or file contents after synthetic secret injection tests.
- **AC-016** Home LAN and off-home Tailscale scenarios pass cross-device test; remote relay route is visible if used.
- **AC-017** UI passes keyboard, screen reader labels, dark/light, reduced-motion and minimum-window visual checks.

## 6. Out-of-scope and open questions

- Whether v1 Drive Mode can mount SMB over tailnet when user is away; test but do not rely on it for bulk transfer.
- macOS File Provider extension and cloud-style placeholders; later ADR required.
- Optional selective local cache/eviction policy; must be designed before becoming destructive.
- Mac metadata/resources: resource forks, xattrs, bundles, case collisions and symlinks need test corpus and explicit preservation policy.
- Backup destination and retention policy; human decision required.
- HP battery threshold/closed-lid thermal safety; model-specific validation required.


## 7. Additional observability requirements (addendum)

- **FR-064** Activity shall include an Operations ledger for every OS operation initiated by DropDock, including typed operation ID, redacted executable/arguments where applicable, requesting feature/job, risk, approval identity/time, start/end, exit code, duration, result and post-operation verification.
- **FR-065** The app shall provide a read-only Process Explorer that distinguishes DropDock-owned processes, integrated external services and other visible OS/user processes; it shall not imply DropDock owns or audits all processes.
- **FR-066** Process Explorer shall expose resource samples only when actually measured, avoid unbounded polling, hide sensitive command-line arguments by default, and allow stop/restart controls only for DropDock-owned processes after safe-state checks.

Add acceptance criteria:
- **AC-018** Every DropDock-launched process appears in Process Explorer and links to the initiating operation/job.
- **AC-019** The Operations ledger records approval, structured/redacted args, exact binary identity, exit code and observed outcome for each privileged action.
- **AC-020** UI/protocol has no generic command-execution endpoint; arbitrary shell input is rejected as data.
- **AC-021** Process Explorer labels external services and other processes read-only and does not provide arbitrary kill controls.
