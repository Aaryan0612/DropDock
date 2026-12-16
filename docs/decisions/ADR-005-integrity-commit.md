> **2026-12-16 status note:** Deferred for v0.1. Accepted `ADR-009` specifies `algorithm: "sha-256"` with a versioned receipt schema (such as `dropdock.file-receipt.v1`) for v0.1 file-integrity receipts. `BLAKE3` is retained as a future option for chunked/resumable transfer implementation.

# ADR-005: BLAKE3 Integrity and Staged Commit

- **Status:** DEFERRED FOR V0.1 (v0.1 uses `sha-256` per accepted ADR-009)
- **Context:** Transfers must be verifiable, resumable and safe against partial files.
- **Decision:** Use BLAKE3-256 for original file/chunk integrity; write to same-filesystem staging; commit only after validation. Maintain durable manifest and receipt. Move deletes source only after commit receipt, source re-fingerprint and explicit confirmation.
- **Alternatives:** Trust TCP/TLS alone; SHA-256 only; write directly to final path.
- **Consequences:** More disk I/O and job state, but strong corruption detection and safe recovery. BLAKE3 is not authentication or encryption.
