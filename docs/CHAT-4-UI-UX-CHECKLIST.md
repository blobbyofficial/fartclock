# Developer 4 — Visual UI, icons & user experience checklist

**Owner:** Developer 4  
**Branch:** `work/chat-4-visual-ux`  
**Role:** visual design, presentation-layer implementation and cross-product UX consistency.  
**Status:** newly assigned. Work independently and follow the phased start below.

Developer 4 improves the visual quality and usability of FartClock without taking over runtime, server, release or product-content logic. This is a cosmetic/presentation workstream: it may change how controls look and how visual states are communicated, but it must not change what the app does.

Read these first:

1. `docs/MULTI-CHAT-DEVELOPMENT-PLAN.md`
2. `docs/NEXT-DEVELOPMENT-ROUND.md`
3. this checklist
4. the latest PR diffs for #3, #4 and #5, plus the relevant current files on main

## 1. File ownership

Developer 4 has exclusive ownership of these presentation-only files:

- `web/dashboard.css` — canonical dashboard stylesheet.
- `internal/server/web/assets/dashboard.css` — embedded stylesheet copy.
- `web/icons/` — dashboard UI icon artwork.
- `internal/server/web/assets/icons/` — embedded dashboard UI icon artwork.
- `docs/site.css` — public website stylesheet.
- `docs/assets/ui/` — public-site UI artwork and icon assets.
- `installer/ui/` — isolated installer presentation fragments and resources. Developer 3 owns how these are included by the main installer script.
- `docs/UI-UX-DESIGN-SYSTEM.md` — shared visual tokens, icon rules and interaction guidance.
- `docs/CHAT-4-UI-UX-CHECKLIST.md` — this checklist.

These are sub-path boundaries within broader workstreams:

| Surface | Developer 4 | Existing owner |
|---|---|---|
| Dashboard | CSS and UI icon assets only | Developer 2: HTML structure, JavaScript, API, pairing/security, server and functional behaviour |
| Embedded dashboard | CSS/icon mirrors only | Developer 2: embedded HTML/JavaScript and server; Developer 3: sync script |
| Public website | CSS and UI artwork only | Developer 3: HTML/content, JavaScript, releases, manifests, workflows, Pages and browser test harness |
| Installer | isolated UI fragments/resources only | Developer 3: `FartClock.iss`, package contents, include wiring, installer logic and Windows build workflow |
| Windows tray, Finder and overlay | UX review and visual specifications only; do not edit their Go implementation | Developer 1: host app/tray/runtime/effects; Developer 2: Finder/discovery |

Do not edit files outside Developer 4's list. In particular, do not change `web/index.html`, `web/dashboard.js`, `docs/index.html`, `docs/site.js`, `installer/FartClock.iss`, `scripts/sync-dashboard.ps1`, Go source, server routes, release workflows or product manifests.

## 2. No direct developer communication

All four developers work independently. Do not message, tag, DM, or leave coordination comments for another developer, and do not ask another developer to review or implement something. Each developer should use the repository's current source, PR diffs, checklists and reports as the source of truth.

A repository handoff is permitted only as a last resort when a genuine blocking interface/dependency cannot be resolved by staying within the assigned files. In that rare case:

- Create one concise Markdown note under `docs/developer-handoffs/`.
- State the exact blocker, affected file/path, required interface or decision, and the minimum action needed.
- Do not turn the note into a discussion thread, status diary or routine progress update.
- Continue all independent work. Do not pause the whole assignment waiting for a response.
- Do not use PR comments, chat messages or direct contact as an alternative.

Do not create a handoff note for ordinary design preferences or optional enhancements. The repository owner can review and make decisions centrally.

## 3. Start safely — avoid the active PRs

The current dashboard and website work has overlapping stylesheet changes. Therefore:

1. Inspect PR #5 before touching `web/dashboard.css`. Do not edit the dashboard stylesheet while Developer 2's PR is changing it.
2. Inspect PR #4 before touching `docs/site.css`. Do not edit the site stylesheet while Developer 3's PR is changing it.
3. The first independent deliverables are the design-system document and original, local SVG UI icons under `web/icons/` and `docs/assets/ui/`. These can be developed without changing existing HTML, JavaScript, APIs or CSS.
4. Begin stylesheet implementation only after the relevant PR has been integrated into main and the current markup/functional state is stable. Fetch latest main and create/rebase your feature branch from that state.
5. Do not cherry-pick another developer's branch or build against unmerged markup.
6. Keep a separate PR focused on visual changes. Do not bundle runtime, server, installer logic or release-flow changes.

## 4. First deliverable — establish the visual system

Create/update `docs/UI-UX-DESIGN-SYSTEM.md` based on the actual existing product. Preserve the warm dark/gold FartClock identity unless a specific usability/accessibility issue justifies a change.

Document:

- The existing core palette and semantic status colours (success, warning, danger, disabled and neutral).
- Typography, spacing, radius, borders, shadows and focus-ring tokens.
- Button, form control, card, navigation, toast, status, loading and empty-state patterns.
- Icon style rules: SVG viewBox, stroke weight, optical size, alignment and decorative versus meaningful semantics.
- Motion rules: short and purposeful transitions only, no looping decoration, and respect `prefers-reduced-motion`.
- Contrast and readability requirements. Never communicate a critical state by colour alone.
- Layout rules for narrow phones, landscape phones, tablets and desktop.
- Consistency rules across dashboard, public website, installer and native Windows surfaces.

Do not add remote fonts, analytics, external icon CDNs, CSS frameworks or unnecessary runtime dependencies.

## 5. Dashboard cosmetics

After PR #5 is merged and the dashboard markup/behaviour is stable:

- Improve visual hierarchy, spacing, alignment, typography and consistency.
- Review overview, navigation, triggers, schedule, sound library, screen/audio effects, updates, activity and device/pairing views.
- Support 320 px, 360 px, 390 px, tablet and desktop widths without horizontal overflow or clipped controls.
- Add consistent hover, focus-visible, pressed, disabled, loading, success and error styling.
- Ensure visual treatment clearly distinguishes connected/disconnected, paired/unpaired, pending approval, denied/revoked, remote control on/off and playback busy/rejected states when the existing markup exposes them.
- Do not infer or invent backend state. Do not change JavaScript, API behaviour, labels or semantic structure.
- Preserve visible labels, accessible names, logical focus order and usable touch targets.
- Make important controls usable without hover, colour perception or animation.
- Prefer CSS selectors against existing semantic markup. Do not ask Developer 2 to add hooks; if a genuinely blocking hook is required, use the rare repository handoff process above.

Keep `web/dashboard.css` and its embedded copy byte-identical. The canonical source remains `web/dashboard.css`. The existing sync script is owned by Developer 3; do not edit it. Check the script behaviour before running it, and ensure your change does not overwrite Developer 2's HTML/JavaScript work.

## 6. Icons and visual assets

Create a compact set of original, coherent interface icons only where they improve recognition.

- Prefer simple SVGs with consistent viewBoxes, strokes, and visual weight.
- Test legibility at typical 16, 20, 24 and 32 px sizes.
- Keep icons local; do not load them from an external service.
- Decorative icons must not be announced by screen readers. Controls still require meaningful accessible names from their existing markup.
- Avoid emoji or arbitrary Unicode glyphs as the only indicator of an important action or state.
- Check licences before introducing any third-party artwork.
- Do not replace `assets/icon.svg`, `assets/icon.ico`, the mascot, the Finder icon or the provisional sound. Creator-supplied final brand assets are still a separate requirement.
- Maintain separate UI icon artwork from the main FartClock brand mark.

Do not edit existing HTML to wire icons into controls; those files belong to Developers 2 and 3. Provide assets in a predictable path and document their intended use in the design-system file.

## 7. Public website cosmetics

After PR #4 is merged and the page/release logic is stable:

- Make the landing page visually consistent with the dashboard while retaining a clear public download/onboarding identity.
- Keep the Victim/Villain choices equally understandable and easy to find.
- Preserve the explicit no-public-alpha state and fail-closed download behaviour.
- Improve responsive layout, readability, spacing, focus visibility and reduced-motion behaviour.
- Do not change page content, product claims, HTML, release-loader JavaScript, URLs, metadata or manifest logic.
- Reuse Developer 3's existing real-browser harness. Do not create a competing test runner or change its CI workflow.
- Ensure styles work for no-release, preview and stable states without styling disabled links as available actions.

## 8. Installer visual experience

Developer 3 owns `installer/FartClock.iss` and all installer behaviour. Developer 4 may create isolated material under `installer/ui/`, such as an Inno Setup include fragment for presentation-only messages, wizard artwork or layout resources.

The intended experience should remain native-looking and modest:

- Welcome and completion text should explain the host application clearly.
- Distinguish FartClock Setup (host) from Finder (separate utility).
- Explain per-user installation and launch-at-completion accurately.
- Use consistent existing product artwork only where the quality and licence are appropriate.
- Do not add unnecessary wizard pages, fake progress, misleading security statements or forced optional tasks.
- Do not change install path, elevation, startup registration, package contents, update logic, uninstall guard, or user-data preservation.
- Do not edit or include the fragment into `installer/FartClock.iss`; Developer 3 retains that integration decision.
- An isolated fragment is not complete until a real Windows Inno Setup build and wizard walkthrough have validated it. Record any Windows-only validation as outstanding unless it was genuinely performed.

## 9. Finder, tray and screen-effect UX review

Review screenshots/source behaviour where available and write concise, evidence-based visual recommendations into your own checklist/report. Do not edit native Go implementation.

Review:
- Finder's scan, rescan, empty, multiple-host, selected-host and error presentation.
- Tray menu labels and grouping (not click handling or event logic).
- Dashboard screen/audio effect controls and their explanation of tint, monitor, opacity and fade settings.
- Native overlay visual consistency with the dashboard's settings, without changing overlay timing or Windows API behaviour.

Only propose a native implementation when the current path owner can take it as a separately assigned task. Do not create duplicate UI implementations.

## 10. Testing and completion evidence

- Reuse existing test infrastructure. Do not add a second Playwright/browser framework.
- Use Developer 3's browser suite for public-site viewport, release-state and keyboard checks once available.
- Test dashboard styling in a real browser at 320, 360, 390, tablet and desktop widths.
- Test keyboard navigation, focus visibility, reduced-motion mode and sufficient text/control contrast.
- Check missing icon resources, console errors and broken embedded asset paths.
- Verify canonical and embedded CSS/icon assets are identical where they are intended to be mirrors.
- Run relevant CSS/static/browser checks and the repository CI jobs available to the branch.
- Keep browser/desktop/manual visual checks separate from automated CI evidence.
- Update this checklist and add `docs/developer-reports/DEVELOPER-4-PROGRESS.md` with actual changes, commit SHA, tests, screenshots/evidence where available, unresolved dependencies and manual checks not performed.
- Open a focused PR against main. Do not merge it, edit another developer's area, publish a release or claim alpha readiness.

## Definition of done

The work must include a reviewable visual change (not just a list of suggestions), coherent design-system documentation, automated checks appropriate to the changed assets/styles, honest manual-test status and a focused PR. Native Go UI, installer integration and release changes remain out of scope unless separately reassigned.

## Release scope and blocker handling

**First alpha:** polish the host application, local dashboard, website and installer for the functionality actually available.

- [ ] Prioritise layout, typography, accessible focus, contrast, responsive behaviour, clear disabled/loading/error states and original local UI icons.
- [ ] Ensure visual states do not imply that remote pairing or mobile control is available in the host-only alpha.
- [ ] Continue independent design-system and icon work while dashboard/site CSS is waiting for stable merged markup.
- [ ] Treat elaborate animation, advanced effects and non-essential installer decoration as **DEFERRED — FUTURE UPDATE** if they threaten core usability work.
- [ ] Do not wait for HTTPS/certificate work or the eight proposed triggers.
- [ ] Do not defer accessibility defects, unreadable text, unusable controls or misleading security/status presentation.
