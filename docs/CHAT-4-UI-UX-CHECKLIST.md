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
- [x] Validate SVG syntax and check 16, 20, 24 and 32 px rendering.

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

Pending review against final source/screenshots after the active functional PRs settle. No native Go implementation is owned by Developer 4.

## 6. Initial asset inventory

Eight original, self-contained outline SVGs have been added to both `web/icons/` and `docs/assets/ui/`: activity, clock, keyboard, mouse, audio, monitor, settings and network. The paired files were fetched back from the branch and verified byte-identical. They have not yet been integrated into HTML because HTML ownership remains with Developers 2 and 3.

## 6. Completion evidence

Before closing this assignment, record:
- Implemented changes and exact files.
- Commit SHA and PR link.
- Automated tests and exact results.
- Manual viewport, keyboard, reduced-motion and contrast checks actually performed.
- Outstanding physical Windows/manual checks.
- Genuine blockers and deferred items.
