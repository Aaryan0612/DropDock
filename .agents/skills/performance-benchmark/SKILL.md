---
name: performance-benchmark
description: Run reproducible end-to-end file-transfer, compression, disk and route benchmarks on the actual Mac and HP. Use before selecting codec, chunk size, stream count, protocol or performance claims.
---

# Performance Benchmark Skill

1. Read `docs/04-performance-plan.md` and current task/spec/plan/evidence.
2. Inspect hardware, OS, codec versions, route and free space. Do not use user data as a destructive benchmark target.
3. Create deterministic test corpora in a dedicated temporary directory with recorded manifest and hashes.
4. Compare raw, LZ4 and Zstd candidates with same corpus, route and run conditions. Include compress/decompress, network, disk write, hashing and commit time in end-to-end result.
5. Include small-file corpus, mixed file types, large incompressible file, highly compressible file, interruption/retry and remote route when available.
6. Run at least five repetitions; report median/p95 and variance. Record thermal state and caches when possible.
7. Measure CPU/RSS/disk/network and retransmissions. Use bounded concurrency; do not saturate the HP in a way that risks the user's interactive desktop.
8. Recommend the policy that minimises end-to-end time. Compression ratio alone is not acceptance evidence.
9. Save raw logs and summary in the evidence directory with exact command, tool versions and commit SHA. Do not invent missing values.
10. Propose default changes as ADR updates; do not silently change approved codec defaults.
