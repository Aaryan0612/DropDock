# ADR-004: TCP/TLS First, QUIC as Benchmark Candidate

- **Status:** Proposed
- **Context:** Need correct reliable transfers over LAN and Tailscale; QUIC may help high latency/loss but adds complexity.
- **Decision:** Start with authenticated HTTP over TLS 1.3 using bounded streaming and resumable chunks. Define a transport abstraction. Evaluate QUIC/HTTP3 (e.g. Quinn) only after baseline and remote measurements.
- **Alternatives:** SMB only; raw TCP custom protocol; QUIC first.
- **Consequences:** Easier interoperability and debugging for MVP. QUIC may be adopted only with measurable end-to-end benefit and security review.
