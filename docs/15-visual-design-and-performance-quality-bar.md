# DropDock — Visual Design and Performance Quality Bar

**Status:** Required product-quality guidance for all UI work  
**Applies to:** Browser-first v0.1 and later clients  
**Relationship:** Supplements `06-ui-ux-design-system.md`, `design/design-tokens.json`, and the active feature specification. It does not approve unplanned features.

## 1. Product experience target

DropDock should feel like a polished, dependable desktop utility—not a generic admin template. Its visual quality should draw on the *principles* behind:

- **Apple:** clarity, hierarchy, restraint, precise spacing, native-feeling controls and predictable interactions.
- **Uber:** task-first flows, clear action hierarchy, legible live status and confidence about what is happening.
- **Notion:** calm information architecture, excellent keyboard support, useful density and low-friction navigation.
- **Pinterest:** strong visual browsing when the content benefits from thumbnails, especially photos and videos.

Do not copy another product's branding, layout, icons, illustrations or proprietary visual identity. Use these references as quality signals, not templates.

The core product is a storage browser and transfer utility. File/folder browsing must remain faster to understand than a dashboard. Do not turn every section into a card grid. Use tables/lists for operational data and thumbnail grids only where visual media makes them more useful.

## 2. Experience principles

1. **Storage first:** show the destination, connection state, storage availability and current folder clearly.
2. **One obvious primary action:** each view has one visually dominant action; secondary actions remain quieter.
3. **Truth over theatre:** never fake device status, upload progress, transfer speed, remaining time, available capacity or success.
4. **Low cognitive load:** hide advanced settings until needed; explain destructive or irreversible effects before the user commits.
5. **Fast paths:** support drag-and-drop and keyboard/file-picker alternatives. Common actions should not require navigating through multiple dialogs.
6. **Recoverability:** errors explain what happened, whether data is safe, and the next safe action.
7. **Consistent cross-platform behaviour:** use browser conventions and accessible web patterns; do not imitate macOS-only behaviour that breaks on Windows.

## 3. Visual language

Treat `docs/design/design-tokens.json` as the canonical starting token file. Extend it through reviewed changes rather than inventing ad-hoc values in individual components.

- Use a neutral light canvas, white/near-white surfaces, dark graphite text and one restrained blue action colour. Dark mode must be designed, not mechanically inverted.
- Use semantic colours only for meaningful states: green success/verified, amber attention, red destructive/error, blue informational/primary.
- Maintain clear contrast and never communicate state by colour alone.
- Prefer a high-quality system sans-serif stack. Use monospace only for paths, IDs, hashes, addresses, byte rates and technical diagnostics.
- Use a consistent icon family and consistent stroke/filled rules. Icons must have accessible names when they are the only control label.
- Avoid decorative gradients, excessive blur, glass effects, oversized empty hero panels, neon accents, random shadows and gratuitous animations.
- Use borders and surface contrast before adding shadows. Reserve elevation for overlays and genuinely floating surfaces.

## 4. Information architecture and screen behaviour

The v0.1 browser MVP is deliberately smaller than the long-term product. Do not implement future screens merely because they appear in the broader design system.

### MVP screens

**Drive / Browse**
- Clear HP/device identity and online/offline/reconnecting state.
- Storage volume identity, used/free capacity and stale-data indication where relevant.
- Breadcrumb navigation, search, sort, list/grid preference where useful, file/folder type, size and modified time.
- Clear upload and create-folder actions.
- Multi-select and context menu only where implemented and tested.
- Empty, loading, inaccessible, missing-volume, read-only and low-space states.

**Transfers**
- Upload/download queue with file/folder name, source and destination, truthful state, transferred/total bytes and measured speed.
- ETA only after enough throughput samples exist; label it as an estimate and avoid unstable updates.
- Pause/resume/cancel controls only when the backend contract supports the operation safely.
- Detail view shows meaningful stages and recoverability. Do not fabricate progress from elapsed time.

**Activity / Diagnostics**
- Defer from the first MVP unless the specification explicitly includes a minimal recent-activity view.
- When implemented, show real server events and correlate them to a transfer/job ID.

**Settings**
- Keep v0.1 settings minimal: connection information, theme preference if needed, and safe sign-out/session controls.
- Do not expose dangerous server, firewall, mount or arbitrary command settings in the browser MVP.

## 5. Layout and responsive behaviour

- Design for common desktop viewports first: 1440×900, 1280×800 and 1024×768.
- Also verify a 768 px tablet width and a narrow mobile viewport; mobile may simplify the layout but must retain browse, upload and download usability where browser APIs permit.
- Use a stable navigation rail/sidebar on wide layouts and collapse it into an accessible compact navigation on narrow layouts.
- Use consistent content gutters and a readable maximum content width. Do not stretch dense file metadata across the entire display if it harms scanning.
- Keep file names and paths truncatable with a way to inspect the full value. Avoid layout jumps when names or status messages change.
- Use sticky table headers only when they improve long-list navigation and do not cover content.

## 6. Interaction and motion

- Every action needs idle, hover, focus, pressed, loading, disabled, success and failure behaviour as applicable.
- Prefer inline validation and contextual feedback. Do not use modal dialogs for routine browsing or simple uploads.
- Destructive or overwrite actions require clear consequences and confirmation. v0.1 excludes delete, Move and overwrite unless the approved specification is changed.
- Keyboard operation is mandatory: visible focus, logical tab order, Enter/Space activation, Escape to dismiss overlays, and file-picker alternatives to drag-and-drop.
- Respect `prefers-reduced-motion`. Use motion to communicate state, not decorate empty space. Aim for 120–180 ms micro-interactions and 180–240 ms panel transitions; avoid continuous idle animation.
- Do not block the main thread for directory rendering, hashing, thumbnails or large-file processing. Use streaming, worker threads or browser workers only where justified and measured.

## 7. Performance budgets — initial targets, not claims

These are engineering targets to measure on the real target setup. They are not assertions that the current product meets them. Record device, browser, network, dataset and test procedure with every result.

### Browser experience

- Initial route should become useful quickly on the home LAN; target Largest Contentful Paint (LCP) under 2.5 seconds on the agreed baseline and Interaction to Next Paint (INP) under 200 ms for representative interactions.
- Aim for Cumulative Layout Shift (CLS) below 0.1.
- Keep the initial compressed JavaScript budget near or below 250 KB where practical; justify larger dependencies with measured user value.
- Avoid loading full directory trees. Use bounded pagination/cursor listing and virtualize long lists after a measured row-count threshold.
- Lazy-load thumbnails and expensive previews. Never fetch full media files just to paint a list row.
- Avoid frequent polling. Prefer server-sent events or WebSocket updates only if the chosen architecture needs them; otherwise use a modest, bounded refresh interval and backoff.

### HP server and transfer path

- Keep idle memory and CPU consumption low on the HP's Ryzen 3 3250U / 8 GB system. Establish an actual idle baseline before optimizing; do not claim a memory target has passed without measurement.
- Stream file content end-to-end. Do not buffer an entire large file, archive or folder tree in RAM.
- Apply explicit limits to concurrent transfers, open files, directory page size, request body size, thumbnails and background work.
- Use backpressure and bounded queues. A slow disk or client must slow the producer instead of growing memory without limit.
- Do not run hashing/compression at unbounded concurrency. Benchmark on the HP and prefer predictable responsiveness over peak synthetic throughput.
- For the first release, prioritize reliable direct streaming and integrity over compression. Add compression only after representative measurements demonstrate a net benefit.

### Measurement scenarios

Record baseline and regression results for:

1. Listing a directory with 100, 1,000 and 10,000 entries.
2. Upload/download of one 10 MB file and one 1 GB file.
3. A directory containing many small files (include a documented count and total bytes).
4. Slow/unstable Wi-Fi and interrupted transfers.
5. Multiple simultaneous clients and transfers within the approved concurrency limit.
6. HP idle CPU/RSS, active transfer CPU/RSS, and disk throughput.

Do not compare results unless test conditions are equivalent. Do not use one best-case run as a performance claim; report repeated runs and median plus range or percentile.

## 8. Visual QA and design acceptance

Before a UI task is marked complete, provide:

- Screenshots of all affected states at the agreed desktop baseline and at least one narrow viewport.
- Light and dark theme screenshots for components that support both.
- Empty, loading, error, offline and success states for affected screens.
- Keyboard-only walkthrough and accessibility scan results.
- Browser tests on Safari (Mac) and Chrome/Edge (Windows) for relevant behaviours.
- A short list of visual deviations from this document and why they are acceptable.

Use the installed skills selectively:

- `ui-ux-pro-max` for initial layout/design decisions.
- `impeccable` and `anti-slop` to critique implemented screens and remove generic design patterns.
- `apple-design` only for specific interaction/motion ideas that suit the web app.
- `radix-primitives` only if React is approved and accessible primitives are needed.
- `review-animations` only when meaningful motion has actually been implemented.

A skill invocation is not proof of quality. Screenshots, interaction tests, accessibility results and performance measurements are the evidence.

## 9. Definition of done for the UI foundation

- The interface has a coherent hierarchy, spacing, typography, colour and component language.
- The primary storage and transfer tasks are obvious without onboarding.
- The same interaction works with keyboard and pointer where applicable.
- No fake status, speed, progress, ETA or capacity is shown.
- The interface remains stable with long file names, large directories, offline transitions and errors.
- Performance targets are measured and any unmet target is documented with a plan; no result is silently presented as passing.
- The reviewer has inspected screenshots and actual browser behaviour, not only source code.
