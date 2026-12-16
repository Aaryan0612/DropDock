# Activity Event Contract v1

Every event is backend-created, schema-versioned and ordered by per-job monotonic sequence. UI must not synthesize event records to make progress appear continuous.

## Required fields

```json
{
  "schema_version": 1,
  "event_id": "uuid",
  "job_id": "uuid-or-null",
  "sequence": 17,
  "timestamp_utc": "2026-12-06T12:00:00.123Z",
  "level": "info",
  "subsystem": "transfer",
  "event_name": "chunk_verified",
  "state": "transferring",
  "device_id": "paired-device-id",
  "route": "lan",
  "metrics": {
    "logical_bytes": 4194304,
    "wire_bytes": 2300000,
    "completed_bytes": 8388608,
    "total_bytes": 16777216,
    "throughput_bps": 125000000,
    "retry_count": 0
  },
  "details": {
    "codec": "zstd",
    "codec_level": 1,
    "chunk_index": 2,
    "integrity": "verified"
  },
  "redaction": "standard"
}
```

Example is illustrative only; values are not real performance results.

## Event names

`app_started`, `receiver_started`, `receiver_stopped`, `device_discovered`, `device_authenticated`, `pairing_started`, `pairing_completed`, `device_revoked`, `route_selected`, `route_changed`, `job_created`, `manifest_validated`, `space_reserved`, `compression_sampled`, `transfer_started`, `chunk_sent`, `chunk_received`, `chunk_verified`, `retry_scheduled`, `job_paused`, `job_resumed`, `job_cancelled`, `verification_started`, `verification_completed`, `commit_started`, `file_committed`, `commit_completed`, `move_confirmation_requested`, `source_deleted`, `storage_unavailable`, `low_space`, `error`, `diagnostic_exported`, `setup_action_approved`, `setup_action_completed`.

## Redaction

Never include password, token, pairing code, private key, file bytes, content previews or full secrets. By default, paths are relative and may be hidden/hashed based on user privacy setting. Absolute host paths are never exported by default. Process arguments must be allowlisted and redacted.

## Process record (owned processes only)

`process_id`, `owner_component`, `pid`, `executable_name`, `version`, `binary_sha256`, `state`, `started_at`, `uptime_seconds`, `cpu_percent_sample`, `rss_bytes_sample`, `restart_count`, `last_exit_code`, `last_event_id`. External services use separate `external_dependency` status object and must not be represented as DropDock-owned.
