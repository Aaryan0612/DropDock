# Interaction Specification

## Journey A — First-run setup

1. User installs Mac app and HP receiver package from a signed release.
2. App shows what will be installed, which service will run, the exact storage root, required ports/interfaces and permissions.
3. User explicitly approves installation of the HP service and any required UFW/systemd changes. The UI previews each change and provides rollback instructions.
4. HP displays one-time pairing code/QR. Mac scans/enters it, confirms HP device name + public-key fingerprint; HP confirms Mac identity. Pair token expires after short window and is single-use.
5. App verifies storage UUID, filesystem and write state. If invalid, Drive/Transfer write features remain disabled.
6. Setup ends with a verified test transfer initiated by the user; no hidden sample data or background scanning.

## Journey B — Drive Mode

1. User chooses **Connect Drive**.
2. App checks if SMB share is already mounted; if mounted, shows its mountpoint and current source.
3. If not mounted, app selects the authenticated LAN or Tailscale endpoint; shows remote route if relevant.
4. User approves mount once; OS authentication uses saved credential store. Mountpoint chosen by app and shown to user.
5. Drive browser displays stale/offline states honestly. File operations use normal SMB semantics; UI clearly says compression and resume guarantees apply to Transfer Mode only.
6. User disconnects/ejects; app warns if open file handles or pending writes exist.

## Journey C — Transfer Mode Copy

1. Drag files/folders into drop zone or use file picker.
2. App scans metadata and shows item count, total logical size, unsupported/special files and default exclusions. No file content upload begins before confirmation.
3. User chooses HP destination folder and Copy/Move. Conflict policy visible.
4. App negotiates authenticated device, route, codec allowlist, chunk size and transfer capability.
5. Compression preview states raw/Zstd/LZ4 only after sample; UI can show `estimating` before a reliable decision.
6. User starts job. Activity shows queued, connecting, manifest, sampling, sending, receiving, verifying, committing and completed states.
7. Receiver returns durable receipt and integrity result.
8. Copy ends. Move requires recheck and a separate source-delete confirmation.

## Journey D — Retrieval

1. Open Drive browser or use Retrieve action in Transfer.
2. Select file/folder and destination on Mac.
3. App fetches metadata only; before download show logical size and available space.
4. Transfer streams to local staging; verify integrity (`sha-256` in v0.1 per `ADR-009`; BLAKE3 deferred to chunked/resumable transfers); atomically rename into destination.
5. Offer Open / Reveal in Finder. If interrupted, resume from verified state.

## Journey E — Offline/recovery

- If HP unreachable, show Offline plus last-seen time and last known free-space value as stale.
- New jobs can be queued locally, but are not marked as running until backend accepts them.
- On reconnect, app verifies device identity and asks whether to resume queued jobs if job source changed.
- A job with uncertain commit state is `NEEDS_REVIEW`, not silently retried or declared complete.

## Journey F — Activity/process trace

- Job detail timeline can be filtered by stage, severity and subsystem.
- Each event shows local time + UTC timestamp, job ID, stable event ID, route, state and non-sensitive detail.
- Expand event to see redacted request/response metadata, duration, exit code and retry; no credentials or file content.
- Process tab shows only DropDock-owned process/service; external OS services are marked `external integration`.
- Privileged setup action opens a diff/plan view: executable, arguments (redacted), reason, target file/service, expected effect, risk and rollback. User explicitly approves.

## UI state contract

No component may synthesize server state. Every view must represent `loading`, `ready`, `offline`, `stale`, `error`, and `permission-denied` where applicable. Every transfer uses a backend-owned state machine. ETA is hidden until enough data points exist and uses an uncertainty label.
