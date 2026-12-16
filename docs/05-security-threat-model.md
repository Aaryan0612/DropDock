> **Web-first browser MVP addendum (2026-12-16):** This threat model was originally written around native-device pairing. For the proposed v0.1 browser architecture, pairing UI and per-device public-key identity are deferred. The browser MVP needs a reviewed single-owner login/bootstrap flow, short-lived server-side sessions, HttpOnly/SameSite/Secure cookies, CSRF/origin validation on every mutation, rate limiting, same-origin policy and HTTPS for all non-loopback access. Tailscale membership is not application authentication. See `specs/0002-web-first-mvp/spec.md` and ADR-009.

# Security Threat Model

**Security posture:** Private-by-default, least privilege, explicit pairing, no public service, fail closed on storage ambiguity. This document is a starting threat model and must be reviewed independently before deployment.

## 1. Assets to protect

- User files and directory structure on `/srv/storage`.
- Source files on the Mac; Move operations must never destroy data before destination verification.
- Device identity keys, Tailscale identity, session credentials and pairing material.
- Transfer manifests, job receipts and Activity logs.
- HP filesystem integrity, free space and receiver availability.
- Software update integrity and configuration.

## 2. Trust boundaries and attackers

Assume an attacker may be on the same Wi-Fi/LAN, obtain access to one user's device, compromise a tailnet member, send malformed transfer requests, manipulate filenames/archives/symlinks, interrupt power/network, fill storage, replay requests or exploit a dependency. Also assume a legitimate user may accidentally select the wrong folder or move operation.

## 3. Main threats and mandatory mitigations

| Threat | Required control | Verification |
|---|---|---|
| Unpaired device connects | One-time short-lived pairing code/QR, public-key binding, explicit approval and revocation | Pairing positive/negative tests; expired/replayed code rejected |
| Stolen tailnet device | Tailscale device approval/ACLs plus app-level device authorization; revoke compromised device | Revoke-device test; no authorization based on tailnet membership alone |
| LAN spoofing / mDNS spoofing | Discovery is a hint only; authenticate endpoint identity before data; TLS certificate/pinned device key | Rogue announcement cannot receive/replace transfers |
| MITM / public Wi-Fi | TLS 1.3 with authenticated device identity; Tailscale WireGuard for remote route | Invalid cert/key and downgrade tests fail closed |
| SMB exposure | No public port forwarding, no Funnel, UFW rules limited to trusted LAN and Tailscale interface; SMB guest disabled | Firewall audit and off-home scan |
| Unauthorised file access | Service account can access only storage root and its own state; per-device scopes and path authorisation | Tests attempting `..`, absolute paths and other roots fail |
| Path traversal / Zip Slip | Manifest paths are relative, normalised, reject absolute paths, drive prefixes, NUL, `..`, alternate separators, reserved names; open via root directory handle / no-follow semantics; never trust archive extraction paths | Fuzz traversal and archive extraction tests |
| Symlink/hardlink escape | Do not follow symlinks by default; define preservation policy explicitly; reject links that escape root or point outside staging | Symlink race and link traversal tests |
| Decompression bomb | Enforce max declared size, max output, expansion ratio, CPU time, file count, nesting depth and free-space reservation; use streaming decode | Crafted high-expansion archive tests; quota enforced |
| Malformed codec frame | Allowlisted codecs/versions, frame/window bounds, decoder limits, integrity verification | Fuzz codec boundary and truncated frame tests |
| Replay / duplicate job | Random job ID + idempotency key + authenticated request binding; state machine prevents duplicate commit/delete | Replay same request; no duplicate or unexpected overwrite |
| Partial or corrupted file | Staging area, chunk hashes (post-v0.1), final SHA-256 (`algorithm: "sha-256"`, `dropdock.file-receipt.v1`; BLAKE3 deferred to chunked/resumable transfers), fsync policy, atomic file commit; never expose incomplete final file | Kill process/network/power at each stage and recover |
| Unsafe Move | Copy, verify, commit, receipt, source fingerprint recheck and explicit user confirmation before deletion | Source is retained on every failure/ambiguity; changed-source test |
| Disk full / wrong disk | Validate mount UUID/filesystem/read-write state; reserve expected bytes plus headroom; low-space stop; no fallback into mountpoint directory | Unmount/wrong-disk/read-only/near-full tests |
| Power loss | Durable job metadata, staged data cleanup/recovery, fsync/rename ordering, commit journal | Forced reset at each commit boundary |
| Secrets in logs | Structured allowlisted event schema; redact tokens, passwords, file content, local absolute paths and pairing codes | Secret scanning of test logs and exported diagnostics |
| Command injection | No shell or arbitrary subprocess API exposed through UI/protocol; typed allowlisted privileged helper operations | Static search + tests that command-shaped input remains data |
| Malicious/compromised update | Signed packages/updates, signature verification, pinned release channel, rollback instructions | Tampered package fails install/update |
| Denial of service | Authentication before expensive work, max concurrent jobs, max in-flight bytes, rate limits, per-device quotas, bounded queues | Load/flood tests and memory cap observation |
| Activity tampering | Append-only event sequence with monotonic IDs, integrity chain or signed export; distinguish local audit from tamper-proof remote audit | Tampered export detectable; do not overclaim forensic immutability |
| Tauri frontend compromise | Restrictive capabilities; no arbitrary shell, filesystem scope limited; CSP; validate every command in Rust | Capability audit and UI injection tests |

## 4. Authentication and authorization design

- Initial pairing: user launches receiver in local setup mode; app displays one-time code/QR with short expiry. Both devices show explicit identity/fingerprint confirmation. Code can be used once only.
- Each device has a private key stored using OS facilities; server stores only public identity plus revocation/state metadata.
- App requests are mutually authenticated (mTLS or equivalent reviewed challenge-response over TLS) after pairing. Tailscale is a network transport and additional identity context, not the only authorization check.
- Authorization is deny-by-default. V1 grants the paired owner device read/write access to the configured storage root, with explicit read/write/delete capabilities. Use operation-scoped tokens or certificates and short-lived sessions.
- Revocation invalidates sessions and prevents future transfers. Device recovery requires re-pairing.
- Do not implement password storage or cryptographic primitives from scratch.

## 5. Encryption and keys

- Remote networking uses Tailscale's WireGuard data-plane encryption; direct, peer relay and DERP paths remain end-to-end encrypted between tailnet devices.
- Application layer uses TLS 1.3 with pinned/validated device identity. Do not accept plaintext fallback.
- Store Mac private keys/secrets in Keychain; Linux user secrets in Secret Service where applicable; daemon private key accessible only to service account with restricted permissions.
- Do not store key material in SQLite, logs, environment variables, shell history, launch arguments or diagnostics.
- At-rest full-disk encryption is an operator recommendation (FileVault on Mac; LUKS where feasible on HP). ext4 alone does not encrypt stored data. If full-disk encryption is not enabled, document physical theft risk.

## 6. Safe filesystem model

- Define a single storage root at `/srv/storage`; all requests use relative paths.
- Resolve paths using a trusted root directory handle and `openat`-style no-follow operations where available; avoid check-then-open TOCTOU patterns.
- Reject path traversal, symlinks by default, device files, sockets, FIFOs and other special file types. Regular files and directories only in first release.
- Create staging directory under same filesystem (`/srv/storage/.dropdock-staging`) with restrictive permissions; final paths are not visible until commit.
- Existing destination conflict policy must be explicit: skip, keep both, or replace after user confirmation. No implicit overwrite.
- Never delete user data automatically to free space.

## 7. Logging and audit policy

Activity is an operational trace for DropDock-owned tasks, not a full OS shell audit. Log event ID, timestamp, job ID, device, operation, relative path (if user permits), route, bytes, codec, state transition, error code, retry, verification, commit receipt and owned process health. Redact secrets. Allow user to disable path names or replace them with local IDs. Exported bundle must redact credentials and optionally filenames.

Keep system logs separate from app event history. The app may show health for Samba, Tailscale, mount and systemd services but must label them as external/OS services, not claim to control or audit all their processes.

## 8. Privacy and retention

- No telemetry, crash upload, analytics, cloud account or data collection by default.
- Local activity retention is configurable; default 30 days for detailed event data and aggregate transfer history retained until user clears it. Confirm exact default with product owner.
- Diagnostic export is user-initiated, previewed and redacted before writing.
- No file contents, thumbnails or preview cache unless specifically needed and explicitly enabled.

## 9. Security release gate

Independent reviewer must approve: pairing, auth/session expiry, authorization, TLS identity validation, path handling, archive parsing, decompression quotas, staged writes, Move semantics, disk identity checks, systemd hardening, update signing, log redaction and dependency scan. No production release with unresolved Critical/High findings.


## 10. Browser MVP-specific controls

- Unauthenticated requests may receive only the login shell and a bounded login response. Storage listing, capacity and file bytes require an authenticated session.
- Do not keep the long-lived owner secret in localStorage, sessionStorage, query strings or logs. A successful login should issue a high-entropy opaque session cookie; store session state server-side and support logout/revocation/expiry.
- Mutating routes require same-origin/CSRF protection. Validate Origin/Host against an explicit allowlist; do not treat CORS as CSRF protection. No wildcard CORS.
- Cookies must be HttpOnly and SameSite; set Secure whenever HTTPS is used. Do not expose authenticated storage routes over plaintext LAN/WAN. Local loopback development is the only exception.
- Apply rate limits and bounded request body, file count, nesting depth, concurrent transfers and request duration before processing expensive input.
- Return typed, generic browser errors. Do not return stack traces, absolute filesystem paths, session identifiers or tokens.
- The login/bootstrap mechanism, cookie flags and browser origin policy require security review and automated negative tests before Tailscale access is enabled.
