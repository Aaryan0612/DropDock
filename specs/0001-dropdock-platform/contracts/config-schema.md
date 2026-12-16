# Configuration Contract v1 (Draft)

All settings are validated on load. Unknown security-sensitive fields are rejected rather than silently accepted. Defaults must be safe and conservative.

```yaml
schema_version: 1
server:
  storage_root: /srv/storage
  expected_volume_uuid: a076e8c9-a0d1-4a47-a1ab-b745a5c4dd1a # example baseline only; verify on actual device
  expected_filesystem: ext4
  state_dir: /var/lib/dropdock
  staging_dir: /srv/storage/.dropdock-staging
  min_disk_reserve_bytes: 21474836480 # greater of 20 GiB or 5% of filesystem capacity
  min_disk_reserve_percent: 5
  max_concurrent_uploads: 2
  max_file_size_bytes: 107374182400 # 100 GiB
  max_files_per_folder: 1000
  max_path_depth: 32
  max_path_bytes: 4096
network:
  listen_addr: "127.0.0.1:8787"
  lan_listener_enabled: false
  tailscale_serve_required: true
  public_listener_enabled: false
  tls_min_version: "1.3"
transfer:
  max_active_streams: 2
  max_in_flight_bytes: 16777216
  chunk_size_bytes: 4194304
  small_file_pack_target_bytes: 4194304
  resume_enabled: true
  conflict_policy: ask
compression:
  policy: adaptive
  allowed_codecs: [raw, zstd, lz4]
  preferred_codec: zstd
  zstd_level_candidate: 1
  lz4_acceleration_candidate: 1
  sample_bytes: 524288
  minimum_predicted_saving_percent: 5
  max_expansion_ratio: 100
  max_decompressed_bytes_per_job: 214748364800
activity:
  retention_days: 30
  redact_relative_paths: false
  include_file_names_in_export: false
power:
  server_mode_default: false
  server_mode_requires_ac: true
  lid_close_behavior: unchanged_by_default
```

Do not treat example volume UUID as final; verify on actual HP. Reserve/upload defaults (20 GiB or 5%, 100 GiB max file, 1,000 files/folder, 2 concurrent uploads) must be validated server-side with concurrent space reservation accounting. Secrets and private keys do not belong in this file.
