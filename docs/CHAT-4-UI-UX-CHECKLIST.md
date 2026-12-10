# Developer 4 — Visual UI, icons & user experience checklist

**Owner:** Developer 4  
**Branch:** `work/chat-4-visual-ux`  
**Status:** In progress — first independent deliverables underway.  
**Scope:** presentation-only implementation; no functional application behaviour.

Read the four-chat plan, next-round assignment, this checklist and the design-system document before changing source. The detailed assignment is also available in PR #7 because that documentation PR has not yet merged into `main`.

## 1. Exclusive file ownership

Developer 4 may change only:

- `web/dashboard.css` — canonical dashboard stylesheet.
- `internal/server/web/assets/dashboard.css` — embedded stylesheet mirror.
- `web/icons/` — dashboard UI icon artwork.
- `internal/server/web/assets/icons/` — embedded dashboard UI icon artwork.
- `docs/site.css` — public website stylesheet.
- `docs/assets/ui/` — public-site UI artwork and icon assets.
- `installer/ui/` — isolated installer presentation fragments/resources only.
- `docs/UI-UX-DESIGN-SYSTEM.md`.
- `docs/CHAT-4-UI-UX-CHECKLIST.md`.
- `docs/developer-reports/DEVELOPER-4-PROGRESS.md`.

Do not modify dashboard or website HTML/JavaScript, Go source, server/API/auth/networking, installer installation logic, `installer/FartClock.iss`, release workflows, package manifests or scripts. Developer 4 does not implement functional behaviour.

## 2. Independent-work rule

Do not message, tag, DM, request review from or leave coordination comments for Developers 1–3. Use repository source, documentation and PR diffs as evidence. A single concise `docs/developer-handoffs/` note is permitted only for an essential blocker that cannot be resolved independently. Continue other work rather than waiting.

## 3. Phased implementation checklist

### Phase A — design foundations and icons

- [x] Read the assignment and design constraints from PR #7.
- [x] Establish the visual system from the current dashboard palette and document component, typography, spacing, focus, motion and responsive conventions.
- [ ] Verify contrast ratios for the actual foreground/background pairs used by each surface.
- [x] Create original local SVG UI icons with consistent viewBox, stroke and optical size.
- [x] Mirror dashboard icon assets into the embedded asset directory when they are ready for integration.
- [x] Validate SVG source structure and verify the three stored copies of each icon are byte-identical.
- [ ] Render-check optical consistency and legibility at 16, 20, 24 and 32 px.

### Phase B — dashboard presentation (blocked until PR #5 merges)

- [ ] Inspect the final merged dashboard markup and functional state.
- [ ] Improve hierarchy, spacing, alignment, typography and component consistency in `web/dashboard.css`.
- [ ] Add clear hover, focus-visible, pressed, disabled, loading, success and error styling where existing markup exposes those states.
- [ ] Cover overview, navigation, triggers, schedule, sound library, effects, updates, activity and host/device views without inventing backend state.
- [ ] Test 320, 360, 390 px, tablet and desktop widths; avoid horizontal overflow and clipped controls.
- [ ] Keep `web/dashboard.css` and `internal/server/web/assets/dashboard.css` byte-identical.
- [ ] Do not modify HTML, JavaScript, API behaviour or the dashboard sync script.

### Phase C — public website presentation (blocked until PR #4 merges)

- [ ] Inspect final website markup, release states and Developer 3's real-browser test harness.
- [ ] Improve visual consistency with the dashboard while preserving the site's public onboarding role.
- [ ] Keep Victim and Villain choices equally clear and usable.
- [ ] Preserve no-public-alpha and fail-closed download states.
- [ ] Improve responsive layout, readability, focus and reduced-motion behaviour.
- [ ] Test 320, 390 px, tablet and desktop using the existing browser harness.
- [ ] Do not modify HTML, content, JavaScript, URLs, metadata, manifests or CI workflows.

### Phase D — installer presentation resources

- [ ] Prepare isolated presentation-only resources under `installer/ui/` if useful.
- [ ] Do not modify `installer/FartClock.iss`, include wiring, install logic, package contents or workflows.
- [ ] Keep presentation native-looking, concise and truthful.
- [ ] Record a Windows Inno Setup build/wizard walkthrough as outstanding unless actually performed.

### Phase E — native UX review

- [ ] Review Finder scan/rescan, empty, multiple-host, selected-host and error states using available source/screenshots.
- [ ] Review tray labels/grouping without changing event handling.
- [ ] Review screen/audio effect control clarity without changing behaviour.
- [ ] Document evidence-based recommendations in this checklist/report only.

### Phase F — verification

- [ ] Test 320, 360, 390 px, tablet and desktop layouts.
- [ ] Test keyboard navigation and visible focus.
- [ ] Test reduced-motion preference.
- [ ] Check text, icon and control contrast.
- [ ] Check missing icons, embedded paths and browser console errors.
- [ ] Verify canonical/embedded CSS and icon mirrors are identical where applicable.
- [ ] Run existing automated browser tests and relevant CI checks.
- [ ] Separate automated results from manual Windows/browser testing.

## 4. Deferred work and release boundaries

- [ ] Treat elaborate animation, advanced effects and non-essential installer decoration as **DEFERRED — FUTURE UPDATE** if they threaten core usability.
- [ ] Do not wait for HTTPS/certificate work or the eight proposed Windows triggers.
- [ ] Do not defer accessibility defects, unreadable text, unusable controls or misleading status/security presentation.
- [ ] Do not claim remote pairing/mobile control is available in the host-only alpha.
- [ ] Do not replace the creator's provisional brand icon, mascot or sound assets.

## 5. Native UX review notes

Source review performed against `main` on 10 December 2026. These are presentation recommendations only; no native Go, HTML or JavaScript files were changed.

### Finder

- The current window is created at a fixed 580×410 size and does not handle resize/DPI layout. Recommendation: support resizing or use a deliberate minimum-size layout; verify 100%, 150% and 200% Windows scaling.
- The host list is populated with name, host, HTTP port and version in a single list-box row. Recommendation: keep identity details readable without truncation and consider a clearer two-line or column layout when multiple hosts are found.
- The introductory static text does not explicitly label the list control. Recommendation: provide an accessible control label/name and verify Narrator/UI Automation can identify the host list and its selected item.
- The status line communicates scan, empty and failure states. Recommendation: distinguish scan-in-progress, zero results, discovery error and stale results with concise next steps; avoid exposing raw low-level error strings as the only user guidance.
- The Open button is disabled before results and the first result is selected automatically. Recommendation: visually distinguish selected host and require deliberate selection when multiple hosts exist; do not silently carry a prior selection across a fresh scan.
- Scan is asynchronous and disables the rescan button while active. Recommendation: retain this behaviour, add a clear progress affordance and verify closing the window during a scan is safe.
- Keyboard tab stops exist on the list and buttons. Recommendation: verify logical Tab/Shift+Tab order, arrow-key selection, Enter/double-click equivalence, focus visibility and high-contrast mode on Windows.

### Dashboard

- The current canonical stylesheet has responsive breakpoints at 1120, 820 and 480 px, but no explicit `:focus-visible` treatment. Some form fields use a focus style, while buttons/navigation do not have a shared visible keyboard-focus rule. Recommendation: introduce a consistent high-contrast focus-visible ring and test all interactive control types.
- The current dashboard stylesheet has no `prefers-reduced-motion` handling. Recommendation: disable non-essential transitions and transforms under reduced motion.
- Several secondary text styles use the dim token (`#777469`) on dark panels. Recommendation: calculate actual rendered contrast for every use; promote essential labels/help text to a passing token rather than assuming the token is safe.
- Dashboard navigation and feature icons currently use Unicode glyphs. Recommendation: integrate the supplied local SVG set only through an approved HTML integration by the dashboard owner; keep text labels and accessible names.

### Public website

- The public-site stylesheet already includes a reduced-motion media query, but no explicit `:focus-visible` rule was found. Recommendation: add a consistent focus indicator for links and controls.
- The site imports Google Fonts remotely. Recommendation: assess whether system-font fallback or locally hosted font files better satisfy privacy, resilience and Content Security Policy goals; do not silently change typography before visual comparison.
- The hero ticker has a continuous marquee animation. The reduced-motion query covers animation, which is good; also manually verify that pausing/reduced-motion does not leave duplicated content confusing to screen readers.
- The narrow header hides the primary navigation at 680 px. Recommendation: verify that the remaining page anchors and download choices are still reachable without relying on hidden navigation.

### Tray and screen effects

- Not yet reviewed against a current Windows screenshot or running build. These remain manual Windows review items; no claims are made about actual tray menu or overlay appearance.

## 6. Initial asset inventory

Eight original, self-contained outline SVGs are present in `web/icons/`, `internal/server/web/assets/icons/` and `docs/assets/ui/`: activity, clock, keyboard, mouse, audio, monitor, settings and network. All three copies of each icon were fetched back from the branch and verified byte-identical. Source structure and mirror consistency are checked. All eight icons have been locally rendered at representative sizes; keyboard and settings were additionally checked at 16/20/24/32/48 px. Browser integration and currentColor inheritance remain outstanding. They have not been integrated into HTML because HTML ownership remains with Developers 2 and 3.


## 7. Completion evidence

Before closing this assignment, record:
- Implemented changes and exact files.
- Commit SHA and PR link.
- Automated tests and exact results.
- Manual viewport, keyboard, reduced-motion and contrast checks actually performed.
- Outstanding physical Windows/manual checks.
- Genuine blockers and deferred items.


### Windows tray

Source review performed against `main` on 10 December 2026. This is a presentation-only review; no tray implementation was changed.

- The menu is a single flat list with clear action verbs for playback, pause/resume, dashboard and exit. The functional grouping is already partly communicated through separators; preserve that grouping rather than adding decorative submenus.
- “Enable / disable farting” is ambiguous because it does not state the current mode or the result of the next click. If the existing event/state contract can expose it safely in a later UI-owned integration, prefer a state-aware label such as “Disable farting” or “Enable farting”. Do not infer state from the menu text or change event handling.
- “Resume” is always appended to the menu even when no pause is active. If existing state can support it, show a disabled/current-state treatment; otherwise retain the simple command and avoid implying that pause state is known.
- There is no visible status summary in the menu (for example enabled/paused). A concise status line could help, but only if the runtime exposes authoritative state; do not create a parallel state cache in the presentation layer.
- Tray tooltip is only “FartClock”. Consider a short, useful state-aware tooltip only after a trustworthy state source exists. Keep the product name and avoid noisy notifications for routine state changes.
- The context menu is keyboard-operable through native Windows menu behaviour. Verify access keys, keyboard dismissal, high-contrast mode, scaling and screen-reader announcements on a real Windows machine.

### Screen/audio effects

- A repository tree review did not identify a distinct overlay/effects presentation module or source file under the expected internal paths. The current source evidence is insufficient to make reliable visual claims about overlay layout, animation or control hierarchy.
- Do not invent a mock visual review or change runtime effect behaviour. Revisit this area when an actual build/screenshot or clearly owned presentation surface is available.


### Initial contrast calculation

- [x] Calculate WCAG contrast ratios for the documented base text/status tokens against page, panel and panel2 backgrounds.
- [ ] Audit every actual rendered text, border, icon and control-state pairing after CSS ownership gates open.
- [x] Identify concrete dashboard selectors that currently use the failing `--dim` token from source.
- [x] Render-check keyboard and settings icons at 16, 20, 24, 32 and 48 px with a local SVG renderer.
- [x] Render-check the other six icons at 16, 24 and 32 px in a local contact sheet.
- [ ] Inspect final browser rendering, currentColor inheritance and actual in-product icon sizing after approved HTML integration.
- The measured `--dim` token (`#777469`) gives 3.73:1 on `--panel` and 3.49:1 on `--panel2`, below the 4.5:1 normal-text target. Essential panel copy should use `--muted` (`#a5a093`) or another measured passing colour. Full measurements are in `docs/UI-UX-DESIGN-SYSTEM.md`.


**Confirmed dashboard source-level contrast defects (CSS fix gated by PR #5):** `.stat-card small`, `.quick-tile small`, `.hint`, `.sound-meta small`, `.event-time` and `.footer` use `--dim`. Panel/card copy measures 3.49–3.73:1 depending on surface; footer text on the page background measures 4.04:1. These are below 4.5:1 for normal-size text. Replace essential copy with a passing token when dashboard CSS ownership opens; then validate rendered backgrounds and states. Do not change either dashboard CSS file before PR #5 merges.


### SVG integration requirement

- [x] Identify and document the external-image `currentColor` inheritance limitation.
- [ ] During approved HTML integration, use inline SVG or CSS masking for theme-coloured artwork; verify in the target browsers. An external SVG loaded with `img` does not inherit the host element's CSS `color`.
