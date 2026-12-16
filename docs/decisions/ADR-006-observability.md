# ADR-006: DropDock-Owned Activity Ledger

- **Status:** Proposed
- **Context:** User requires clear traceability for every DropDock step and background process.
- **Decision:** Record backend-owned structured events for all DropDock jobs, setup changes and owned processes. Show external integrated services as health-only. Do not claim global OS command auditing. Commands/privileged operations require typed allowlists, approval and a redacted record.
- **Alternatives:** generic shell terminal panel; unstructured text logs; system-wide process audit.
- **Consequences:** Clear user-visible trace and evidence without granting arbitrary command control or leaking secrets.
