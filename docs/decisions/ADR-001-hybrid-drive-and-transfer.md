# ADR-001: Separate Drive Mode and Transfer Mode

- **Status:** Proposed
- **Context:** User wants both Finder-like external drive behavior and high-speed transfer with adaptive compression/resume/audit.
- **Decision:** Keep SMB3 mount as Drive Mode; build a custom authenticated Rust Transfer Mode API for managed transfers. Do not pretend SMB arbitrary writes are automatically compressed or recorded by DropDock.
- **Alternatives:** Replace SMB with custom FUSE filesystem; build File Provider first; use LocalSend only.
- **Consequences:** Two clear modes and two connection paths; Drive Mode inherits SMB semantics; Transfer Mode can provide richer guarantees. File Provider is a later native Mac milestone.
