# Command, Operation and Process Observability

## 1. User promise

DropDock must never make a consequential background change invisibly. A user can inspect every DropDock-initiated operation, every command/process owned by DropDock, the result and the reason it ran. The product must not falsely claim to audit all OS commands or control every process on the laptop.

## 2. Three visibility layers

### A. Job timeline

Shows transfers, retrievals, verification, compression, retries, commit, cancellation and recovery. Each event has job ID, timestamp, event name, stage, bytes, route, result, duration and redacted details.

### B. Operations / command ledger

Shows every DropDock-initiated OS operation and any process it starts, such as mounting an SMB share, installing/updating the receiver, querying Tailscale status, starting/stopping DropDock's own daemon or applying an explicitly approved power-mode setting.

Before a privileged operation, render a plan:

- Operation ID and human-readable purpose.
- Exact executable/API and arguments (secrets redacted; paths can be hidden).
- Target file/service/interface and intended effect.
- Risk category and whether administrator permission is required.
- Expected output/exit condition.
- Rollback/undo procedure.
- Approval control and approver/time.

After execution, record start/end times, exit code, stdout/stderr as redacted structured output, duration, resulting system state and verification. Never claim an operation succeeded because the command was merely launched. Long-running operations show PID, state, cancellation if safe and log tail.

### C. Process explorer

Show a read-only snapshot of processes visible to the current user, with a clear classification:

- `DropDock-owned`: receiver, desktop app, transfer workers and helper processes created by DropDock. These include PID, executable, version, binary hash, parent job, uptime, CPU/RSS sample, state, restart count and logs. Stop/restart controls may exist only for DropDock-owned processes and only when the operation is safe.
- `Integrated external service`: Tailscale, Samba, systemd/mount services. Show health, PID/version if OS permissions allow and integration status. They remain externally managed. DropDock must not stop, reconfigure or restart them unless a separately reviewed integration flow explicitly asks for approval.
- `Other OS/user processes`: optional read-only inventory of process name, PID, user and resource snapshot. Do not display full command-line arguments by default; they may contain secrets. Do not offer kill/terminate controls for arbitrary processes.

The process snapshot may be refreshed on demand or at a low bounded interval. No busy polling. Process list availability differs by OS and permissions; show `not available` rather than infer.

## 3. No arbitrary command console

DropDock must not embed a general Terminal or provide an API like `run_command(string)`. The UI may select only a typed operation from a compile-time allowlist. Arguments are structured fields validated by the platform adapter. The network peer cannot ask the host to execute OS commands.

Examples of allowed typed operations (each must have an independently reviewed implementation): `CheckTailscaleStatus`, `MountSmbShare`, `UnmountSmbShare`, `InstallReceiver`, `StartOwnedReceiver`, `StopOwnedReceiver`, `SetServerMode`, `ReadStorageHealth`, `ExportDiagnostics`. No generic `shell`, `exec`, `sudo`, `bash -c`, `sh -c`, `eval` or command string.

Where practical prefer OS APIs over subprocesses. If an exact allowlisted executable must be launched, record binary path/hash/version and structured argv; never concatenate a shell string. Privileged helper is narrow and signed; it accepts typed requests only.

## 4. Event and audit integrity

- Store events with monotonic sequence and append-only semantics within the local application database.
- Each event has stable event ID and previous-event hash or a per-job hash chain for tamper-evident export. This is tamper-evident, not an absolute forensic guarantee against a host administrator who controls the machine.
- Do not claim system-wide tamper-proof audit.
- Export includes manifest and integrity digest; redaction preview is mandatory.
- Retention and user deletion are explicit. If user clears logs, record that retention was cleared locally, but do not preserve sensitive details.

## 5. UX layout

Activity page contains tabs: **Transfers**, **Operations**, **Processes**.

- Transfers: one row per job; timeline and receipt.
- Operations: command/action ledger with filters `All`, `Needs approval`, `Running`, `Completed`, `Failed`.
- Processes: groups `DropDock`, `Integrated services`, `Other processes`; default view shows only summary and app-owned processes, with optional system inventory toggle.

Each row can expand into technical details. Use severity labels, timestamps, PID, exit code and redacted output. Provide copy/export actions. Never show fabricated process status, CPU or RAM values.

## 6. Acceptance criteria

- Every DropDock-created process is discoverable in Process view and linked to its parent operation/job.
- Every privileged OS change is previewed and requires explicit approval before execution.
- UI cannot submit arbitrary shell text or arbitrary executable path.
- Command record contains argv as structured/redacted values, binary identity, approval, exit code, duration and verification.
- External services are labelled as external and are never silently controlled.
- System process inventory is read-only and bounded; lack of permissions is shown honestly.
- Secret-injection tests show no credential/token/private-key leakage in event or diagnostic export.
