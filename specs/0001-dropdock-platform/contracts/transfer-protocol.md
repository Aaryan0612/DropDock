# Transfer Protocol Contract v1 (Draft)

**Status:** Proposed contract; must be accepted at G2 before parallel implementation.

## 1. Transport and framing

- HTTP over TLS 1.3 with server identity validation and paired-device client authentication.
- Remote route is reached through Tailscale; local route uses a trusted LAN endpoint. Authentication does not differ by route.
- Request body streams are bounded. No complete file/archive is buffered in memory.
- Every mutating request includes `Idempotency-Key` (random UUIDv4 or stronger) and protocol version.
- All JSON timestamps are RFC 3339 UTC; sizes and offsets are unsigned 64-bit integers.
- Errors use stable machine codes; UI localises messages from code, not raw server string.

## 2. Capability negotiation

Client sends supported protocol versions, codecs (`raw`, `zstd` and `lz4`), hash (`blake3-256`), chunk-size candidates and max in-flight bytes. Receiver responds with intersection and policy constraints. Unsupported codec/version must fail before payload starts. Never allow peer-provided arbitrary codec/plugin names.

## 3. Manifest

A manifest includes:

- `job_id`, `manifest_version`, `source_device_id`, `destination_root_id`;
- entries with stable `entry_id`, normalized relative `path`, `kind` (`regular_file` or `directory` only in v1), logical size, optional portable mtime and mode bits, source fingerprint;
- optional per-file digest if computed before upload; otherwise digest is finalised during stream;
- explicit exclusion list and conflict policy.

Paths must be relative and slash-separated. Reject absolute paths, `..`, empty interior components, NUL, drive prefixes, unsupported Unicode normalization collisions, reserved names and case-insensitive destination collisions. The receiver re-validates independently.

## 4. Job state machine

`CREATED -> AUTHORIZED -> MANIFEST_ACCEPTED -> RESERVED -> TRANSFERRING -> VERIFYING -> COMMITTING -> COMPLETED`

Other states: `QUEUED`, `PAUSED`, `INTERRUPTED`, `NEEDS_REVIEW`, `FAILED`, `CANCELLED`, `PARTIAL_COMMIT`.

Only receiver-owned state is authoritative. Client may request transitions but cannot mark a job complete. State transitions are persisted and emit Activity events. Invalid transitions return `409 INVALID_STATE_TRANSITION`.

## 5. Endpoints (logical contract)

- `GET /v1/health` — authenticated health; returns app version, storage state, free bytes, service uptime, capabilities (no sensitive host details).
- `GET /v1/devices/self` — receiver identity/fingerprint and pairing state.
- `POST /v1/pair/start` — pairing start; one-time limited.
- `POST /v1/pair/complete` — exchange/confirm device identity; rate-limited and single-use.
- `POST /v1/sessions` — create authenticated session / capability negotiation.
- `POST /v1/jobs` — create job with manifest and idempotency key; validates path/root/quota/space.
- `PUT /v1/jobs/{job_id}/files/{entry_id}/chunks/{chunk_index}` — streamed encoded chunk; idempotent by job/file/chunk identity and content digest.
- `GET /v1/jobs/{job_id}` — current state and verified ranges.
- `POST /v1/jobs/{job_id}/pause` — safe pause at chunk boundary.
- `POST /v1/jobs/{job_id}/resume` — resume using verified ranges and same manifest fingerprint.
- `POST /v1/jobs/{job_id}/cancel` — cancel and clean uncommitted staging only.
- `POST /v1/jobs/{job_id}/commit` — final verification and commit; receiver determines readiness.
- `GET /v1/jobs/{job_id}/receipt` — committed receipt only.
- `GET /v1/storage/list?path=<relative>` — bounded listing with cursor, never arbitrary filesystem path.
- `GET /v1/storage/item?path=<relative>` — metadata only.
- `GET /v1/storage/download?path=<relative>` — stream retrieval; supports range/resume and content digest.
- `GET /v1/events?cursor=<sequence>` — event stream or polling with bounded pagination.

Exact REST shape, headers, body encoding and schema must be generated into OpenAPI after review; this document is the semantic contract, not a fully validated OpenAPI file.

## 6. Chunk semantics

Each chunk carries `job_id`, `entry_id`, `chunk_index`, original offset/length, encoded length, codec/frame parameters and BLAKE3 digest of the **original uncompressed bytes** represented by that chunk. Receiver validates codec framing, output size and digest before marking chunk verified. Duplicate idempotent chunk with same digest returns prior result. Same index with different digest returns conflict.

Chunk size candidates: 1 MiB, 4 MiB, 8 MiB. Selection must follow target benchmark. A directory pack must retain independent file boundaries and offsets in manifest. Zstd framing must permit independently verified/retried units; do not claim resume at arbitrary compressed byte offsets without an index/frame design.

## 7. Commit and receipt

Receiver creates staging beneath `/srv/storage/.dropdock-staging/<job_id>` with restrictive permissions. Final file is published only after full-file BLAKE3 verification. File commit uses same-filesystem atomic rename where supported; parent directory durability uses fsync where required. Directory tree commit must be modelled as a series of file commits plus a durable directory manifest/receipt; partial commit is explicit, not masked as atomic.

Receipt fields: `job_id`, `entry_id`, `relative_path`, `logical_bytes`, `blake3_256`, `commit_time`, `storage_root_id`, `receiver_version`, `durability_state`.

## 8. Limits and errors

All limits are config-backed, server-enforced and returned to client: max files/job, max path length/depth, max file size, max total expanded bytes, max expansion ratio, max concurrent jobs, max active streams, max in-flight bytes, per-device rate and free-space reserve.

Stable error codes include: `UNAUTHENTICATED`, `UNAUTHORIZED`, `PAIRING_EXPIRED`, `PAIRING_REPLAYED`, `DEVICE_REVOKED`, `UNSUPPORTED_VERSION`, `UNSUPPORTED_CODEC`, `INVALID_PATH`, `UNSUPPORTED_FILE_TYPE`, `DESTINATION_CONFLICT`, `STORAGE_UNAVAILABLE`, `STORAGE_WRONG_VOLUME`, `STORAGE_READ_ONLY`, `INSUFFICIENT_SPACE`, `LIMIT_EXCEEDED`, `CHUNK_DIGEST_MISMATCH`, `FILE_DIGEST_MISMATCH`, `SOURCE_CHANGED`, `INVALID_STATE_TRANSITION`, `JOB_NOT_FOUND`, `RETRY_LATER`, `INTERNAL_ERROR`.

## 9. Protocol evolution

Use major/minor version negotiation. Additive optional fields may be minor; removing or changing semantics requires major. Receiver rejects incompatible clients clearly. Keep fixtures for each supported version. Never silently interpret unknown codec or file type as raw trusted content.
