# Claude Code Adapter

This is a thin host adapter. The canonical project instructions are `AGENTS.md`, specs, contracts, ADRs and skills under `.agents/skills/`.

At task start, explicitly read `AGENTS.md`, the selected task's spec/plan/contracts/evidence and the relevant skill. Do not assume `.agents/skills` was auto-discovered; report the skill files actually loaded. Follow the same READY-task and approval gates. Never create a second independently edited set of requirements or architecture documents.
