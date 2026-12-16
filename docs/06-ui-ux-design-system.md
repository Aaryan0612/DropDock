# UI/UX Design System

> For the stricter visual quality, performance budgets and UI acceptance evidence expected of implementation agents, also follow `docs/15-visual-design-and-performance-quality-bar.md`.

## 1. Product feel

Reference quality: macOS Finder / AirDrop clarity with the restraint of a polished utility. Avoid a busy admin dashboard, terminal aesthetic, neon gradients or gamified cards. Interface should feel calm, fast and trustworthy. Prefer native platform conventions and system menus.

## 2. Information architecture

Four primary destinations:

1. **Drive** — storage browser, breadcrumb, free space, device/route indicator, search and drag target.
2. **Transfer** — drop zone, source/destination picker, Copy/Move toggle, exclusions, compression summary and start action.
3. **Activity** — live/recent job list, filters, event timeline, detail inspector, process/service health and diagnostics export.
4. **Settings** — devices/pairing, network routes, compression policy, performance limits, local cache, security, notifications and server options.

Do not create a separate page for every status. Use contextual panels and detail drawers.

## 3. Layout and responsive behavior

- Desktop baseline canvas: 1180 × 780 logical px; minimum supported window: 900 × 620. At narrower sizes, collapse the sidebar and use a single-column layout.
- Sidebar target 208–224 px; content max width 1100 px; 24 px page padding; 16 px standard gaps.
- Main drop zone is prominent only on Transfer page; on Drive, files and folders are the primary surface.
- Keep an unobtrusive status strip for device state, current route and storage availability.
- Use a detail drawer for selected transfer rather than a modal for routine inspection.
- Native title bar/window controls and platform file pickers where practical.

## 4. Visual tokens

Canonical token source: `docs/design/design-tokens.json`.

- Light and dark themes; follow system preference by default.
- Neutral graphite/slate surfaces; one restrained blue accent for primary actions; green for verified/success; amber for warning; red for destructive/error.
- Avoid color as the only status indicator: pair badges with labels and icons.
- 8 px spacing scale; 8/12/16 px corner radii; 1 px subtle borders; minimal shadows.
- System UI font on each OS; monospace only for technical identifiers, paths and byte-rate details. Do not force Apple proprietary system fonts onto Linux.
- Use native icons (SF Symbols on macOS where possible, symbolic icons on Linux); use a consistent Lucide fallback only for non-native shared icons.
- Respect reduced-motion setting. Motion 120–180 ms for hover/state, 180–240 ms for panel transitions; no continuous animations when idle.

## 5. Component rules

- Button hierarchy: primary (one per view), secondary, tertiary/ghost, destructive.
- Status badge: Online, Offline, Local, Remote, Direct, Relayed, Queued, Running, Verifying, Completed, Failed, Paused, Needs attention.
- Progress bar only when backend provides verified total/bytes; unknown total uses an indeterminate indicator, never guessed percent.
- Transfer row shows name, source → destination, state, transferred bytes/total, throughput, ETA confidence and compact action menu.
- Compression display: `Zstd · 28% smaller`, `LZ4 · 14% smaller`, or `No compression · already compressed`. Do not show a codec if raw path chosen.
- Route label: `Home network`, `Tailscale direct`, `Tailscale relay`, `Offline`. Clearly label unknown/transitioning routes.
- Conflict UI offers Skip / Keep both / Replace after detailed preview. Replace is destructive and requires confirmation.
- Move UI makes clear that source removal happens only after destination verification and a second confirmation.

## 6. Activity / traceability experience

Every DropDock job has a chronological expandable timeline. Example stages:

- `18:04:12.014` — Job created; 83 files, 412 MiB.
- `18:04:12.090` — Device authenticated.
- `18:04:12.114` — Route selected: local LAN (authenticated peer).
- `18:04:12.180` — Manifest accepted; 2 excluded paths.
- `18:04:12.550` — Sampled compression; Zstd level 1 estimated 31% saving.
- `18:04:12.620` — Transfer started; concurrency 2; chunk 4 MiB.
- `18:04:15.400` — File group committed; 128 MiB received.
- `18:04:19.200` — Integrity verification complete (`sha-256` in v0.1; BLAKE3 in future chunked transfers).
- `18:04:19.280` — Commit receipt written.

These are illustrative event shapes, not actual events. Real events must come from backend state transitions and carry monotonic sequence numbers. Each row has timestamp, severity, subsystem, event name, redacted message and correlation ID. Provide a raw JSON/details view and copy/export action.

Process view shows DropDock service and app-owned helper processes only: executable name/version/hash, PID, state, uptime, CPU/RSS sample, last log lines, restart count and controls. External services (Tailscale, Samba, systemd mount) are shown as integrations with health only. Do not imply DropDock owns them.

Commands and privileged operations must be presented as an inspectable change plan before the user approves them. Log command identifier, executable, redacted arguments, requesting feature, user approval timestamp, exit status, duration and result. Never provide arbitrary command execution through Activity.

## 7. UX states

Every view must include designed states for: loading, empty, connected, offline, reconnecting, permission denied, storage missing, storage read-only, low disk space, conflict, paused, verifying, completed, partial failure, failed, cancelled and recovery needed.

- Offline: show last known storage metadata with stale indicator; disable writes.
- Missing drive: no silent write to `/srv/storage` mountpoint on NVMe; show fix steps.
- Remote relay: explain transfer may be slower; don't hide route type.
- ETA: show only after enough throughput samples; label estimate confidence and avoid jumping values.
- Failure: show stage, reason, recoverable action and job ID.

## 8. Accessibility and localization

- Keyboard-first navigation and drag/drop alternatives via file picker.
- Full keyboard focus, VoiceOver/NVDA labels, adequate contrast and scalable text.
- Do not convey state only by color or animation.
- Support English first; prepare strings for localization. No hard-coded sentence fragments in components.

## 9. UX acceptance checklist

- First-time user can identify HP online/offline without opening terminal.
- User can send a file/folder in no more than three primary actions after app opens.
- Destination and Copy/Move semantics are unambiguous.
- A user can trace each major action and inspect detailed job events.
- No fake device status, speed, progress or ETA.
- All controls have loading/disabled/error/success states and keyboard equivalent.
- Dark/light themes pass visual regression at baseline and minimum window sizes.


## Browser-first MVP addendum (2026-12-16)

The first implementation is proposed as a responsive web UI served by the HP, used from Mac Safari/Chrome and Windows Chrome/Edge. Reuse the design tokens and visual principles, but do not assume a fixed native desktop window. Test narrow and wide browser viewports, Safari folder upload behavior, keyboard-only operation, focus visibility, screen-reader labels and browser download behavior. No fake drag/drop, transfer progress, remote status or ETA. See `specs/0002-web-first-mvp/spec.md`.
