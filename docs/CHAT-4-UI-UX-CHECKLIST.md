# Developer 4 — Visual UI, icons & user experience checklist

**Owner:** Developer 4  
**Current branch:** `work/chat-4-integration-audit`  
**Foundation branch:** `work/chat-4-visual-ux` (PR #8, merged)  
**Status:** Foundation and icon assets are integrated on `main`. Integration audit complete. Website CSS audit found no unique patch to make. Dashboard CSS implementation remains blocked until PR #5 is merged.  
**Scope:** presentation-only implementation; no functional application behaviour.

Use `docs/DEVELOPMENT-WORKFLOW.md` and the Developer 4 section of `docs/INTEGRATION-ASSISTANCE-PLAN.md` as the current workflow and integration authority. Older chat plans and PR descriptions are historical where they conflict with those documents.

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

Do not modify dashboard or website HTML/JavaScript, Go source, server/API/auth/networking, installer installation logic, `installer/FartClock.iss`, release workflows, package manifests or scripts. Do not merge PRs, force-push, delete branches or publish a release.

## 2. Current integration state

- [x] Read the current integrated workflow and Developer 4 integration assignment.
- [x] Confirm PR #8 merged at `f91c51a20250b30b5ee3070460b3ebc784e73bba`.
- [x] Compare the 27 Developer 4-scoped design-system, checklist/report and icon files between latest audited `main` (`1579970a45960d647a02d0cdbbc438698dd8fc87`) and the merged PR branch head (`1d68939d92bdb180ac175919c5548a46997d1b82`). All 27 Git blob IDs match; no unique Developer 4 implementation remains on the historical branch.
- [x] Confirm PR #4 merged at `97269522d37b96c4d2723850ecaa300bc3ce9846`.
- [x] Confirm PR #5 is still open and draft. Its host-only alpha security gate remains the integration dependency for dashboard CSS work.
- [x] Review PR #6's new tray action read-only. “Manage devices” is a distinct label and event from “Open dashboard”; its localhost Devices destination depends on PR #5.
- [x] Keep the historical `work/chat-4-visual-ux` branch intact. It has diverged from current `main`; do not use it as a new work base or delete it.

## 3. Phased implementation checklist

### Phase A — design foundations and icons

- [x] Establish and merge the visual system in `docs/UI-UX-DESIGN-SYSTEM.md`.
- [x] Create eight original local SVG icons: activity, clock, keyboard, mouse, audio, monitor, settings and network.
- [x] Store each icon in `web/icons/`, `internal/server/web/assets/icons/` and `docs/assets/ui/`.
- [x] Audit all 24 SVG files for valid root/closing structure, 24×24 viewBox, no scripts, no external/data hrefs, no `foreignObject`, and `currentColor` use.
- [x] Confirm the three stored copies of each icon are byte-identical.
- [x] Locally render all eight icons in a contact sheet at 16, 24 and 32 px; additionally render keyboard and settings at 16, 20, 24, 32 and 48 px.
- [ ] Complete optical consistency review for all eight icons at every requested size, including 20 px for the six icons only rendered at 16/24/32 px.
- [x] Calculate documented palette-token contrast ratios against page, panel and panel2 backgrounds.
- [ ] Audit every actual rendered foreground/background pair, including control states, borders, opacity and icon strokes.

**Integration note:** PR #8's foundation and all 24 icon copies are already present on `main`. Do not re-add them. The source-level mirror audit does not prove browser integration, CSS inheritance or final in-product sizing. External SVGs loaded through `img` do not inherit the host element's `currentColor`; use an approved inline-SVG or CSS-mask integration owned by the markup developer.

### Phase B — dashboard presentation

**Gate:** do not edit dashboard CSS until PR #5 has merged.

**Gate:** do not edit either dashboard CSS file until PR #5 has merged and its final dashboard markup/state is on `main`.

- [ ] Inspect the final merged dashboard markup and functional state after PR #5.
- [ ] Fix the confirmed low-contrast secondary copy in both canonical and embedded dashboard CSS.
- [ ] Add consistent `:focus-visible` treatment and reduced-motion handling where current markup needs them.
- [ ] Improve hierarchy, spacing, alignment and control-state styling without inventing backend state.
- [ ] Test narrow, tablet and desktop layouts; confirm no horizontal overflow or clipped controls.
- [ ] Keep `web/dashboard.css` and `internal/server/web/assets/dashboard.css` byte-identical.
- [ ] Verify browser rendering, keyboard navigation, visible focus, reduced motion and real text/control contrast.

**Confirmed source-level accessibility defect on current `main`:** `.stat-card small`, `.quick-tile small`, `.hint`, `.sound-meta small`, `.event-time` and `.footer` use `--dim`. The documented contrast results for the relevant surfaces range from 3.49:1 to 4.04:1, below the 4.5:1 normal-text target. Replace essential text with a measured passing token (the design system's `--muted` is a candidate), then verify the actual rendered surfaces. Both canonical and embedded dashboard CSS currently have matching blob SHA `990deb24222162909462d63904e9b33f500a166d`. This defect is not fixed because the integration plan explicitly gates dashboard CSS on PR #5.

### Phase C — public website presentation

**Gate:** PR #4 is merged; public website CSS is now available for review.

- [x] Reinspect current `docs/index.html` and `docs/site.css` on `main`.
- [x] Confirm keyboard focus styling exists for the current focusable content: links and FAQ `summary` elements receive a 3 px accent outline; the skip link becomes visible on focus.
- [x] Confirm the reduced-motion rule disables smooth scrolling.
- [x] Confirm the narrow header wraps and retains the primary navigation rather than hiding it.
- [x] Confirm the stylesheet uses a local/system font stack and does not import Google Fonts or another remote font stylesheet.
- [x] Audit current website styles for an obvious unique presentation/accessibility defect. No scoped CSS patch was justified by this source review; do not create a cosmetic-only PR.
- [ ] Run browser visual checks at narrow, tablet and desktop widths.
- [ ] Run manual keyboard and reduced-motion checks in a browser.
- [ ] Recheck the page after any future Developer 5 markup changes, preserving all release-loader hooks.

The source audit found `:focus-visible` for links and summaries and a `prefers-reduced-motion` rule in the existing stylesheet. The current homepage exposes links and FAQ summaries as its focusable controls; no buttons or form controls were found. This is a source review, not a manual browser or assistive-technology test.

### Phase D — installer presentation resources

- [x] Review `installer/FartClock.iss` for a safe, isolated presentation-resource integration point.
- [x] Find no useful standalone integration point under `installer/ui/` in the current installer structure; do not add unused artwork.
- [ ] Revisit only if a safe isolated resource interface is introduced.
- [ ] Record an Inno Setup wizard walkthrough as outstanding unless physically performed.

Do not modify `installer/FartClock.iss`, include wiring, install logic, package contents or workflows.

### Phase E — native UX review

- [x] Source-review Finder scan/rescan, empty, multiple-host, selected-host and error-state presentation.
- [x] Source-review tray labels/grouping without changing event handling.
- [x] Read-only review of PR #6's distinct “Manage devices” menu item and its integration dependency.
- [ ] Verify Finder resize/DPI, keyboard and Narrator/UI Automation behaviour on Windows.
- [ ] Verify tray keyboard access, high-contrast mode, scaling and actual menu state on Windows.
- [ ] Review screen/audio effect presentation from a real build or screenshot; no distinct overlay/effects presentation surface was identified in the source tree reviewed so far.

### Phase F — verification

- [x] Verify all 24 SVG source copies and the 27 scoped-file merge comparison.
- [x] Verify canonical and embedded dashboard CSS are byte-identical on current `main`.
- [x] Verify PR #8 head CI and Windows package workflows completed successfully.
- [x] Verify latest audited `main` CI and GitHub Pages deployment workflows completed successfully.
- [ ] Run Developer 4-owned browser layout, keyboard, focus, reduced-motion and contrast checks.
- [ ] Run physical Windows tray, Finder, DPI, Narrator/UI Automation and installer-wizard checks.
- [ ] Verify final icon integration and CSS inheritance in the actual product.

## 4. Native UX review notes

### Finder

Source review performed against the repository implementation on 10 December 2026. The window is fixed at 580×410; list rows combine host name, host, HTTP port and version; the list lacks an explicit static label; status text communicates scan/empty/failure states; the first result is selected automatically; and scan disables rescan while active. Recommendations remain: resizing/minimum-size layout, 100/150/200% DPI verification, explicit accessible list naming, clear selected-host indication, concise progress/error guidance and Windows keyboard/Narrator checks. No Finder code was changed.

### Tray

The earlier source review found a flat native menu with separators, an ambiguous “Enable / disable farting” label, a permanently present “Resume” item and a product-only tooltip. PR #6 adds a separate “Manage devices” command; its label and separation from “Open dashboard” are clear in the reviewed patch. The action is Developer 1-owned and must remain dependent on PR #5's host-local Devices view. No tray event, runtime state or native implementation was changed by Developer 4.

### Screen/audio effects

A source-tree review did not identify a distinct overlay/effects presentation module under the expected internal paths. Without a running build or screenshots, further visual claims would be speculative. No runtime/effect code was changed.

## 5. Accessibility and asset limitations

- The palette calculations are token-pair calculations, not a complete WCAG audit of every rendered component.
- Local SVG rasterization does not verify browser `currentColor` inheritance, integration sizing, alignment or accessible naming.
- No manual browser, viewport, keyboard, reduced-motion, screen-reader, DPI or physical Windows test has been performed by Developer 4 in this integration audit.
- The dashboard contrast defect remains a real, scoped issue but is gated by PR #5. Do not work around the gate by editing dashboard HTML, JS or server code.

## 6. Integration audit record — 10 December 2026

- Latest audited `main` SHA: `1579970a45960d647a02d0cdbbc438698dd8fc87`.
- PR #8 head: `1d68939d92bdb180ac175919c5548a46997d1b82`; merge commit: `f91c51a20250b30b5ee3070460b3ebc784e73bba`.
- All 27 scoped Developer 4 files have identical Git blob IDs on the audited `main` and PR #8 head. No unique Developer 4 asset or design-system change is missing from `main`.
- PR #8 head workflows: CI — success; Build Windows packages — success.
- Audited `main` workflows: CI — success; Deploy FartClock website — success.
- PR #4 is merged. PR #5 remains open/draft with the host-only alpha security gate outstanding. PR #6 remains open and depends on PR #5.
- No dashboard or website CSS code change was made in this audit. The website CSS review did not identify a concrete unique patch; the dashboard CSS fix remains gated.
- The old `work/chat-4-visual-ux` branch is retained. Its history diverges from current `main`; no branch was deleted or force-updated.

## 7. Deferred work

- [ ] Treat elaborate animation, advanced effects and non-essential installer decoration as **DEFERRED — FUTURE UPDATE**.
- Do not wait for HTTPS/certificate work or new Windows triggers to complete this presentation audit.
- Do not defer accessibility defects once their ownership/integration gate opens.
- Do not imply remote pairing, remote control or mobile-controller support is available in the host-only alpha.
- Do not replace the creator's provisional brand icon, mascot or sound assets.
