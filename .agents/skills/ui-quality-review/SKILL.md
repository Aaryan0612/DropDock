---
name: ui-quality-review
description: Review DropDock UI/UX for visual quality, interaction completeness, accessibility, truthful system status and traceability. Use for design implementation or significant UI changes.
---

# UI Quality Review Skill

1. Read `docs/06-ui-ux-design-system.md`, `docs/design/design-tokens.json` and interaction spec.
2. Inspect actual screens at baseline and minimum supported window sizes in light/dark themes.
3. Check hierarchy, whitespace, typography, icon consistency, restrained color, status badges and alignment. Avoid visual clutter or admin-dashboard overload.
4. Test every state: loading, empty, offline, stale, reconnecting, permission denied, storage missing, low space, conflict, paused, verifying, completed, failed and recovery needed.
5. Confirm each control invokes a real contract-backed action; no dummy data, fake online state, fabricated transfer progress or guessed ETA.
6. Test drag/drop and keyboard/file-picker alternatives. Check focus order, VoiceOver/NVDA labels, contrast, scalable text and reduced motion.
7. Verify Move confirmation and destructive Replace are unmistakable and accessible.
8. Verify Activity details show real backend events, correct timestamps, route, status and redacted payload; distinguish DropDock-owned processes from external services.
9. Capture screenshots and record environment, viewport and result in evidence. Do not mark visual tests passed without viewing actual output.
