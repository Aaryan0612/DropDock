# ADR-008: Typed Operations Ledger and Process Explorer

- **Status:** Proposed
- **Context:** User wants every background command/process and how a workflow ran to be visible, with a DeepSeek-harness-like trace.
- **Decision:** Implement three layers: job timeline; typed Operations ledger for every DropDock-initiated OS operation; read-only Process Explorer distinguishing DropDock-owned, integrated external and other OS processes. DropDock-owned processes may have safe lifecycle controls; external/other processes are read-only by default. No arbitrary command console/API.
- **Alternatives:** unrestricted terminal/command console; only transfer history; claim full OS audit.
- **Consequences:** High transparency without turning the app into a remote shell or pretending to audit the whole operating system. Exact argv and outputs are redacted and approval-gated.
