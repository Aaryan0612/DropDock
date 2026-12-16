# Storage Commit & Crash-Durability Contract (v0.1)

- **Status:** Approved (`2026-12-16`)
- **Applies to:** `DD-025`, `DD-026`, `PLAN-0002`, `SPEC-0002`

## 1. Atomic No-Overwrite Publication Sequence

Every regular-file upload commit under the verified storage root (`.dropdock-staging` on the same filesystem as the destination) must execute in this exact order:

1. **Write & verify staged regular file:** Stream bytes into a DropDock-owned temporary file inside `.dropdock-staging`, verify exact byte count and `sha-256` digest.
2. **`fsync` staged file:** Call `fsync` on the staged file descriptor before publication.
3. **Atomic no-overwrite publication:**
   - **Preferred (Linux):** Use `renameat2` with `RENAME_NOREPLACE` using safely opened directory file descriptors (`os.Root` / `openat`-confined beneath the verified storage root).
   - **Conflict (`EEXIST`):** Handle `EEXIST` as a typed destination conflict. **Never fall back to ordinary overwrite-capable `rename`.**
   - **Optional `linkat` + `unlink` fallback (if retained and deliberately tested):** Only permitted on the same filesystem for regular files; `linkat` fails with `EEXIST` if the destination exists, followed by `unlink` of the staging entry. Must document and test recovery if a crash occurs between `linkat` and `unlink`.
   - **Unsupported filesystem operations:** Fail closed immediately if the underlying filesystem/OS does not support the required no-overwrite primitive.
4. **`fsync` destination directory:** Call `fsync` on the destination directory file descriptor after publication.
5. **Durable staging-directory handling:** Ensure staging-directory changes (such as `unlink` or staging entry removal) are durably handled (`fsync` staging directory).
6. **Issue receipt:** Issue the `dropdock.file-receipt.v1` durable-commit receipt (`receipt_schema`, `algorithm: "sha-256"`, `digest_hex`, `size_bytes`, `relative_path`, `transfer_id`, `verified_at`) **only after** all required synchronization operations succeed.

## 2. Crash Recovery Between Publication and Staging Cleanup

- If a crash occurs **before** publication (`renameat2` / `linkat`), the destination is untouched and the orphaned staging file in `.dropdock-staging` is cleaned up safely without touching user files.
- If a crash occurs **after** `linkat` (if used) **but before** staging `unlink` (or after publication before receipt emission), the destination file is already durably present and intact; on startup/cleanup, DropDock must clean only DropDock-owned staging entries in `.dropdock-staging` and must **never** delete or overwrite the published destination file.

## 3. Fault-Injection & Platform Test Separation

- **Fault-injection suite (required in `DD-025`/`DD-026`):**
  - Destination conflict (`EEXIST`) including concurrent commit races
  - Process interruption / request abort at write, pre-fsync, and post-publication stages
  - `ENOSPC` (disk full / reserve exhaustion)
  - `fsync` errors (staged file and directory `fsync` failures fail closed; no receipt issued)
  - Staging cleanup failures (logged/surfaced without corrupting or removing committed destination)
- **Platform separation:** Keep Linux-specific integration tests (`renameat2` / `RENAME_NOREPLACE`, e.g., `//go:build linux`) separate from platform-independent unit tests. Do **not** assume macOS supports `renameat2`.
