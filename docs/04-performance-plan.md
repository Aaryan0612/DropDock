# Performance Plan and Benchmark Protocol

## 1. Performance principle

Optimise **end-to-end wall-clock time** and user-perceived latency, not compression ratio or peak synthetic throughput in isolation. Record network route, codec CPU time, disk throughput, metadata operations and UI responsiveness separately.

## 2. Known baseline (user-provided, point-in-time)

- Mac-to-HP local `iperf3`: sender 131 Mbps, receiver 129 Mbps over 15 seconds; 23 TCP retransmissions on Mac sender. This is a single test, not a stable capacity claim.
- Mac Wi-Fi link shown 720 Mbps at 5 GHz / 80 MHz / channel 149 / RSSI -43 dBm; HP reported 433 Mbps transmit and 390 Mbps receive at 5 GHz / 80 MHz / signal -34 dBm. PHY rates are not application throughput.
- A 120 MB folder was reported to take 15 minutes through Finder; a ZIP of the same folder copied in under five seconds. This suggests small-file metadata overhead but the folder/file count and exact byte size were not yet recorded. Treat as anecdotal observation, not controlled comparison.
- HP: Ryzen 3 3250U (2 physical cores / 4 logical processors), 8 GB installed RAM, Zorin reports ~5.7 GiB usable, 2 GB swap file plus 2.9 GiB ZRAM; Toshiba 1 TB mechanical HDD; Kingston NVMe for OS/state.

## 3. End-to-end time model

For compressible data:

`T_total = T_read + T_sample + T_compress + T_network(compressed_bytes) + T_decompress + T_write + T_verify + T_commit`

For raw transfer:

`T_raw = T_read + T_network(original_bytes) + T_write + T_verify + T_commit`

Use compression only if measured/predicted total time is lower by a meaningful margin. Sampling itself must be included. A good ratio is not a speed win if the HP CPU or HDD is saturated.

## 4. Benchmark matrix

Benchmark on the actual MacBook Air M4 and HP. Run each case at least five times; report median, p95, min/max, standard deviation and environment. Do not use a single run for a default decision.

| Corpus | Purpose |
|---|---|
| 1 GiB incompressible random file | Raw network/disk baseline; confirm no compression regression |
| 1 GiB zero/repetitive text | Upper bound for highly compressible data |
| 1 GiB source/log/JSON/CSV | Typical developer/study data |
| Mixed PDF/DOCX/JPG/MP4/ZIP | Validate adaptive skip/sampling policy |
| 10k files, varied 1–256 KiB | Metadata and small-file batching test |
| 1k files, 1–10 MiB | Batch efficiency |
| 5–20 GiB large files | Sustained disk/network and thermal behavior |
| Interrupted transfer at 10/50/90% | Resume and cleanup correctness |
| Remote via direct Tailscale | WAN route behavior |
| Remote via DERP/relay where reproducible | Relay penalty and accurate route display |

## 5. Parameters to compare

- Raw, LZ4 fast, Zstd level 1, Zstd level 3; only add other levels when justified.
- Sample 256 KiB, 512 KiB, 1 MiB; choose only after test.
- Large file chunk candidates: 1 MiB, 4 MiB, 8 MiB.
- Small-file streamed pack candidates: target 2 MiB, 4 MiB, 8 MiB uncompressed records; avoid one archive requiring full memory.
- Concurrency: 1, 2, 3, 4 streams; cap based on measured CPU, disk and memory. HP has 2 physical cores; don't assume four streams are faster.
- Protocol: TCP/TLS 1.3 baseline; QUIC candidate only if it outperforms in remote/lossy tests.
- Buffers: test bounded 256 KiB–1 MiB per stream; report aggregate memory. Exact value is implementation benchmark result.
- HDD write-cache warm/cold conditions and OS cache effects must be documented.

## 6. Performance targets (initial hypotheses)

- Large incompressible single file on home LAN: >=70% of repeatable iperf3 median on the same direction, provided disk can sustain it.
- For eligible compressible files: adaptive path should beat raw end-to-end median by >=10% before it becomes the default; if not, lower sample cost or bypass compression.
- For mixed/compressed inputs: no more than 5% median slowdown versus raw due to sampling/decision overhead.
- 10k-small-file tree: at least 3x faster than measured baseline for the same corpus when streamed batching is effective; no corruption or path changes.
- Idle HP receiver: <=100 MiB RSS target; no persistent CPU use above 1% average during a 10-minute idle sample (measurement noise noted).
- UI remains responsive at 60 Hz target during transfers; backend progress event rate bounded to avoid UI flooding.
- All values are provisional until measured; record deviations rather than tuning tests to fit targets.

## 7. Bottleneck diagnosis sequence

1. `iperf3` both directions on same LAN and same time; record retransmissions and RSSI/link rates.
2. Sequential disk read/write tests on HP HDD with safe non-destructive test file, not system disk. Avoid `dd` writing directly to a block device.
3. CPU profile compression/decompression and hash separately.
4. Compare raw file transfer vs Zstd vs LZ4 using the same file.
5. Compare one file vs one folder with many small files.
6. Repeat over Tailscale and report `tailscale status` route type (without exposing auth key).
7. Only after a repeatable cause is found, change concurrency, protocol, mount options or compression policy.

## 8. Reporting format

Each benchmark result records:

- benchmark ID, date, app commit, tool versions, OS/kernel, hardware, thermal conditions;
- source/destination filesystem and disk model;
- route: LAN/Tailscale direct/peer-relay/DERP, RSSI/link rates if available;
- corpus manifest and total logical bytes/file count;
- codec, level, sample size, chunk size, parallel streams;
- compression ratio, codec CPU time, total wall time, throughput, p50/p95;
- peak RSS, CPU utilisation, disk throughput, retries, retransmissions;
- integrity result and evidence files.

No public performance claim until results are reproducible by a fresh run and reviewer.


## 7. Web-first MVP performance boundary (2026-12-16)

Do not begin by implementing codec benchmarks or optimizing the transfer engine. First establish a safe web upload/download path with bounded streaming and accurate byte progress. Use the Mac and HP hardware for real end-to-end measurements after the local and security gates pass. Browser buffering, request lifecycle, tab suspension and folder-selection behavior must be measured separately from raw network throughput. Compression, multi-stream concurrency and small-file bundling remain deferred until a controlled benchmark proves an end-to-end benefit on the 2-core HP.
