> **Web-first network rule (2026-12-16):** The loopback + reviewed Tailscale Serve guidance in section 9 is the preferred v0.1 model and overrides the older generic suggestion to open an application port on LAN interfaces. Do not open a wildcard listener.

# Operations Runbook

This is the proposed operational policy. Do not execute privileged changes until the owner approves the exact plan.

## 1. Current HP baseline (observed in user-provided output)

- Zorin OS 18.1, kernel 6.17.0-20-generic at the time of capture.
- HP Laptop 15s-gr0xxx, AMD Ryzen 3 3250U, 8 GB RAM installed.
- Kingston SNV2S250G 250 GB NVMe contains `/` and `/boot/efi`.
- Toshiba MQ04ABF100 1 TB HDD formatted ext4, label `STORAGE`, UUID `a076e8c9-a0d1-4a47-a1ab-b745a5c4dd1a`, mounted at `/srv/storage` via `/etc/fstab`.
- ext4 reserved-block percentage changed to 1%.
- ZRAM configured at approximately 2.9 GiB using LZ4; SSD swap file 2 GiB.
- `fstrim.timer` enabled weekly.
- Samba `smbd` enabled/running; share named `Storage` at `/srv/storage`.
- UFW active; SMB port 445 allowed from `192.168.0.0/24` in the recorded config.
- Tailscale 1.106.3 at the time of capture; HP and Mac were visible in same tailnet. Off-home test not recorded.

Revalidate all device addresses, UUIDs, versions and firewall rules before any change. Never copy credentials into this repository.

## 2. Required service behavior

- Service starts at boot; restart on unexpected failure with systemd rate limit.
- It may accept writes only when configured storage is positively mounted and matches expected UUID and filesystem type, is read/write, and has sufficient free space.
- If mount validation fails, report `STORAGE_UNAVAILABLE`; never write into the empty mountpoint on the NVMe.
- Keep service state/db on NVMe; never put SQLite state on SMB or HDD share.
- Stop accepting new transfers when free space is below the configured safety reserve; existing jobs can pause safely.
- On stop/reboot, finish or pause only at safe chunk/file boundaries; persist job state and mark partial staged files.

## 3. Always-on / lid-closed operation

- Normal laptop mode remains default. Do not change lid behavior automatically during installation.
- Explicit server mode is opt-in and applies only while AC power is connected. Provide a visible toggle with an expiry option; on restart, default to normal mode unless user selected persistent server mode.
- In server mode: prevent suspend on lid close and AC inactivity; allow display blanking; keep network, Samba, Tailscale and DropDock receiver active.
- Do not disable thermal throttling or fan safety. Verify closed-lid temperatures with a sustained workload on a ventilated hard surface before recommending continuous use.
- HP firmware/battery may not expose a charge limit. Do not assume the battery can be held at 60–80%; inspect supported firmware/ACPI options before recommending third-party scripts.
- A laptop is not guaranteed 24/7 server hardware. Power loss, Wi-Fi/router outage, HDD failure, thermal event or OS update/reboot will interrupt availability.

## 4. Network and firewall

- LAN route uses authenticated local device discovery; do not use `192.168.0.69` as a permanent value.
- Remote route uses Tailscale tailnet identity. Prefer Tailscale MagicDNS; display direct vs peer relay vs DERP if exposed by daemon status.
- Keep the DropDock HTTP service bound to loopback (`127.0.0.1`) and use a reviewed Tailscale Serve configuration for private HTTPS access (see §9 and accepted `ADR-009`). Mac and Windows clients must be connected to the same Tailscale network (tailnet) to reach DropDock via Tailscale Serve; **unrestricted LAN access to the DropDock service is not permitted** (do not open a broad LAN application listener or expose an unauthenticated port via UFW).
- Keep SMB 445 accessible only on trusted LAN and/or the private tailnet if remote SMB is explicitly enabled. Never port-forward 445 or enable Funnel.
- Do not assume Wi-Fi network name or IP range is unchanged; setup wizard must discover/confirm current subnet.

## 5. Backup and restore

- The 1 TB Toshiba drive is a single data copy, not a backup.
- Define an independent second target (external HDD or encrypted cloud backup) for important files before calling the setup protected.
- Backup must be versioned; accidental deletion or ransomware-style changes must not immediately destroy all historical copies.
- Test restore of a selected document, a project directory and a large file at least once before release.
- A backup job must log its source manifest, destination, version/snapshot, result and last successful run.
- Do not use two-way sync as the sole backup; deletions and corruptions may propagate.

## 6. Monitoring

Health checks: receiver process; storage UUID/fs type/read-only/free space; last successful transfer; job backlog; Tailscale reachability/route; Samba mount status (external dependency); HDD SMART warning state if available; CPU temperature/sustained thermal state; uptime; software version; last backup and restore test.

Activity must clearly distinguish actual measurement from estimates and stale data. No personal file contents in health checks.

## 7. Upgrade / rollback

- Verify package signature/checksum; retain previous known-good package until smoke test succeeds.
- Database migrations must be backward-compatible or include a verified backup/rollback procedure.
- Upgrade should not change `/etc/fstab`, UFW, Samba or Tailscale config unless a separately approved change plan says so.
- If service fails, preserve staging and database for diagnosis; do not delete user data during automatic rollback.

## 8. Recovery procedures

### Receiver unavailable

1. Check the app status page and job ID.
2. Check if HP is powered and awake.
3. Check local network/Tailscale status and route.
4. Check receiver service state and recent redacted logs.
5. Check storage mount identity and read/write state.
6. Restart only the DropDock service after recording the failure and only if safe.

### Storage missing or wrong

Stop accepting writes. Verify expected UUID and device. Do not create files in `/srv/storage` until the actual Toshiba volume is mounted. User must approve mount repair.

### Interrupted transfer

Mark job `PAUSED_RECOVERABLE`; verify committed chunks and resume from verified offsets/records. If manifest changed, create a new job. Never assume a partially written file is complete.

### Suspected corruption

Keep source file; compare the recorded integrity digest (`algorithm: "sha-256"` in v0.1; BLAKE3 when chunked/resumable transfers are implemented); quarantine bad staging object; preserve job log; retry to a new staging ID. Do not overwrite known-good destination automatically.


## 9. Web-first deployment override (proposed ADR-009)

For the proposed web MVP, the Go service should remain bound to loopback on the HP. Use a reviewed Tailscale Serve configuration for private HTTPS access if the installed Tailscale version supports the intended workflow. Do not open a broad LAN listener merely to make the UI reachable. Do not use Tailscale Funnel, public DNS ingress, router port forwarding or expose SMB/445. Exact commands and systemd/Tailscale changes require a human-approved plan and must be tested on the real HP.

The browser clients are the Mac and Windows browsers. Do not install a native desktop application or remote-desktop server as a DropDock prerequisite.
