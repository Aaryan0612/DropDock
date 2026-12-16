# ADR-003: Adaptive Lossless Compression

- **Status:** Proposed; codec defaults pending target benchmark
- **Context:** User prioritises end-to-end transfer time on a 2-core Ryzen HP, not compression ratio alone.
- **Decision:** Implement a bounded-sample adaptive policy. Zstd level 1 is the primary candidate; LZ4 is the low-CPU comparator/fallback; raw transfer is mandatory for already-compressed or poorly compressible data. Compress small-file streams in bounded packages, not full temporary archives.
- **Alternatives:** Always Zstd; always LZ4; gzip/brotli/xz; compress everything.
- **Consequences:** Codec and threshold selected through reproducible target benchmark. UI reports actual codec/bytes; no fixed “best” claim before tests.
