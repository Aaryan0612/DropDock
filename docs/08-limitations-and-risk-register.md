# Limitations and Risk Register

| ID | Risk / limitation | Impact | Mitigation / patch | Residual risk / evidence needed |
|---|---|---|---|---|
| R-001 | HP asleep, suspended, powered off or disconnected | Remote drive unavailable | Explicit server mode, lid handling, boot service, health state, Tailscale status; notify when offline | Not 100% available; power/router failures remain |
| R-002 | Closed lid traps heat or blocks intake/exhaust | Thermal throttling or hardware damage | Test model's vent design, hard ventilated surface, temperature monitoring, AC-only server mode, no disabling thermal protection | Sustained closed-lid test on actual HP required |
| R-003 | One 1TB HDD fails | All stored data may be lost | Independent versioned backup, SMART monitoring, restore drills | Single disk has no redundancy; hardware failure remains possible |
| R-004 | HDD small random I/O | Many small files transfer slowly | Streamed batch/manifest; write staging sequentially; bounded concurrency; archive many tiny files | Measure with actual corpus and HDD cache state |
| R-005 | Wi-Fi throughput fluctuates | Slow or unstable transfers | Use LAN direct route, show link/route status, resumable chunks; optional router QoS/AP improvements | User's single iperf3 run was 129 Mbps and had retransmissions; more samples needed |
| R-006 | WAN upload speed low | College remote access slower than home LAN | Display route and real throughput; queue/resume; compress eligible data; do not promise LAN rates remotely | ISP plan and real remote test unknown |
| R-007 | Tailscale DERP/relay route | Higher latency/lower throughput | Prefer direct; display relay mode; allow user to retry later or pause | Network NAT/firewall may force relay |
| R-008 | Compression costs more than it saves | Slower total transfer / HP CPU saturation | Adaptive sample; raw bypass; benchmark LZ4/Zstd; cap CPU/concurrency | Per-file sample can mispredict; tune thresholds on corpus |
| R-009 | Already compressed file recompressed | CPU wasted and little savings | Type heuristic + sample; skip known compressed types; measure gain | Extension is heuristic only; content sniffing needed for ambiguous types |
| R-010 | Compressed stream cannot resume at arbitrary byte offset | Restart work or corrupted archive | Independent frames/chunks and manifest-aware resumability | Must test actual codec/container design |
| R-011 | SMB Drive Mode cannot use Transfer Mode compression | User expects every Finder write to compress | Explicitly separate Drive vs Transfer modes; show compression applies only in Transfer Mode | True native cloud-drive experience requires File Provider extension later |
| R-012 | File Provider extension complexity | Longer schedule / sync bugs | Defer until protocol stable; prototype with Apple docs and testbed | Native Swift implementation and signing/entitlement review required |
| R-013 | SMB over WAN suffers latency | Drive browsing/open operations feel slow | Use DropDock Transfer Mode for remote bulk files; SMB remote only opt-in; cache and File Provider later | Remote random I/O will remain latency bound |
| R-014 | macOS APFS vs Linux ext4 semantics differ | Case sensitivity, resource forks, extended attributes, permissions | Define metadata contract; case collision detection; optional xattrs/resource-fork sidecar later; report unsupported metadata | Must test Mac project corpora, bundles and symlinks |
| R-015 | macOS `._` AppleDouble files clutter Linux | Extra files and storage | Recognise AppleDouble metadata; allow opt-in safe metadata handling; never silently discard without policy | Some resource forks rely on sidecars; test before cleanup |
| R-016 | Zip Slip / traversal / symlink attack | Write outside storage root | Relative path validation, root directory handles, no-follow, reject special files | Fuzz and race-condition tests required |
| R-017 | Decompression bomb | CPU/disk exhaustion | Max expanded bytes/ratio/time/files/depth, reserve space, quotas | Limits must be configurable and tested |
| R-018 | Power loss during commit | Partial file/corrupt state | Same-filesystem staging, fsync/rename, durable SQLite transaction, recovery journal | Directory tree isn't globally atomic; manifest commit protocol required |
| R-019 | Source changes during Move | Wrong version deleted | Re-fingerprint source immediately before delete; explicit confirmation; retain source on ambiguity | OS-level file locks not guaranteed across apps |
| R-020 | Destination conflict | Overwrite user's data | Explicit Skip / Keep both / Replace flow; Replace confirmation; receipts | User can still choose destructive option; audit it |
| R-021 | `/srv/storage` absent | Writes accidentally use NVMe mountpoint | Check UUID, FS type, mount and read-only state; fail closed | Disk naming/UUID can change only after reformat; require re-pair/setup |
| R-022 | Low memory on 8 GB / 2-core HP | Swap pressure, lag | Bounded channels, one/two streams first, no whole-file buffers, idle resource target, profiling | Large concurrent workloads may reduce desktop responsiveness |
| R-023 | Tauri WebView or capability misuse | Frontend compromise leads to local access | Restrictive capabilities/CSP, no generic shell, typed API, minimal plugins | Dependency/OS WebView vulnerabilities require updates |
| R-024 | Tailnet member compromised | Unwanted device reaches HP network | App-level device pairing/authz, revocation, Tailscale ACL, no trust solely by tailnet | Tailnet admin and device account security remain critical |
| R-025 | Activity logs leak path/identity data | Privacy loss | Redaction, configurable path visibility, retention, no contents or secrets, preview export | Filenames can still be sensitive; offer hashed/hidden mode |
| R-026 | Process view overclaims system visibility | False belief all OS actions audited | Clearly limit to DropDock-owned processes/events; external services shown as health-only integrations | User education and labels need UX test |
| R-027 | Updates or packages compromised | Code execution/data access | Signed release packages, checksums, trusted update channel, rollback, supply-chain review | Signing key compromise remains a high-impact risk |
| R-028 | App configures firewall/system services without awareness | Network lockout or accidental exposure | Explicit change preview and consent; no automatic policy changes; reversible runbooks | Admin may approve unsafe config; reviewer and docs needed |
| R-029 | Network share mistaken for backup | Data loss | UI warning; independent versioned backup and restore proof | User may not configure backup; release gate must require acknowledgement |
| R-030 | Compression benchmark on desktop not representative | Bad default codec | Benchmark actual Mac, HP CPU, HDD and same path, median/p95 | Performance varies by thermal state and data |

## Not a promise

The system cannot guarantee zero bugs, no leaks under all circumstances, SSD-like latency over Wi-Fi, or always-on operation during power/network/hardware failure. It can reduce risk through least privilege, secure defaults, exhaustive tests, visible evidence, backups and fail-closed behavior. Residual risk must be documented before release.
