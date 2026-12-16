# ADR-007: Defer Apple File Provider to a Later Milestone

- **Status:** Proposed
- **Context:** User wants HP storage to appear like an external drive in Finder; SMB already offers basic mount semantics. A cloud-placeholder experience is more complex.
- **Decision:** V1 uses SMB mount for Drive Mode plus Tauri Drive browser. After transfer protocol stability, evaluate native Swift `NSFileProviderReplicatedExtension` for remote documents and on-demand materialisation.
- **Alternatives:** FUSE-only custom drive; File Provider before transfer engine; SMB only forever.
- **Consequences:** Faster v1 delivery and less risk. True seamless placeholder sync in Finder remains a later native macOS effort.
