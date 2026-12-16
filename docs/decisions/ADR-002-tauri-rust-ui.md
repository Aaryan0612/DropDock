> **2026-12-16 status note:** This Tauri + Rust desktop-client proposal is deferred for v0.1 while ADR-009 proposes a web-first HP-hosted MVP. ADR-002 is retained as historical/future architecture research and is not approved for implementation unless ADR-009 is rejected or a later decision reactivates native clients.

# ADR-002: Tauri 2, React/TypeScript and Rust

- **Status:** DEFERRED FOR V0.1 (superseded for v0.1 by accepted ADR-009)
- **Context:** Cross-platform desktop app required for Apple Silicon macOS and x86_64 Zorin on 8 GB / 2-core hardware.
- **Decision:** Use Tauri 2 UI shell with React + TypeScript and Rust core/receiver. Pin versions only after current compatibility, security and license review.
- **Alternatives:** Electron; separate SwiftUI and GTK apps; web-only UI.
- **Consequences:** Shared UI and core behavior with OS-specific integration modules. Tauri capabilities must be restrictive; no arbitrary shell. Native File Provider requires a distinct Swift extension.
