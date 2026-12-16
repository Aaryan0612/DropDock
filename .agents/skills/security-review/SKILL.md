---
name: security-review
description: Independently review DropDock security-sensitive implementation, protocol, storage, auth, update and operational changes. Use before merge/release of any security or data-path work.
---

# Security Review Skill

1. Read the approved spec, plan, threat model, relevant contracts and diff. Confirm exact scope.
2. Treat LAN and tailnet peers as untrusted until app-level identity and authorization succeed.
3. Review authentication, pairing expiry/replay, device revocation, TLS validation, authorization boundaries, rate limiting and secret storage.
4. Review path normalisation, root directory handle usage, symlink/hardlink/special-file behavior, TOCTOU, archive traversal and Unicode/case collisions.
5. Review decompressor limits, malformed frames, expansion ratio, max output, max file count/depth, CPU/time quotas and disk reservation.
6. Review partial writes, chunk retry, idempotency, fsync/rename order, SQLite durability, power-loss recovery, source-mutation and Move deletion order.
7. Confirm receiver is unprivileged, systemd sandbox is credible, storage access is root-scoped, no shell command can be injected, Tauri capabilities are minimal.
8. Search for secrets, private paths, file contents and sensitive metadata in logs, analytics and diagnostics.
9. Review update signatures, dependency advisories/licenses and build provenance.
10. Report findings with severity, affected file/line, attack precondition, impact, reproduction/test and remediation. Do not approve based on author claims. Do not edit during independent review.
