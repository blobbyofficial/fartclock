# FartClock — next development round (four developers)

**Assessment date:** 7 December 2026  
**Repository:** https://github.com/blobbyofficial/fartclock  
**Purpose:** give each developer one concrete next assignment based on the current implementation, open pull requests, progress reports and CI evidence. This document supplements the four workstream checklists.

Each developer must read their own assignment below, alongside the master plan, assigned checklist and progress report. The assignments are deliberately independent. Developers must not communicate directly; use a repository handoff note only for a genuinely blocking dependency and only as a last resort.

## 1. Current project snapshot

The latest reviewed main commit before this document is 1163e4555615abc7363255e209f0256a4eacf185. The first three developers have made substantive work on separate branches; Developer 4 is newly assigned in this update. None of their current pull requests is merged.

| Developer | Current PR | Current state | Latest automated evidence checked |
|---|---|---|---|
| **1 — Runtime & Windows** | [#3 — Fix rapid repeated playback interruption (BUG-001)](https://github.com/blobbyofficial/fartclock/pull/3) | Open, not merged | [CI passed](https://github.com/blobbyofficial/fartclock/actions/runs/47892043612); [Windows package build passed](https://github.com/blobbyofficial/fartclock/actions/runs/47892043703) |
| **2 — Security, networking & dashboard** | [#5 — Secure LAN controllers and harden discovery](https://github.com/blobbyofficial/fartclock/pull/5) | Open, draft | [CI failed](https://github.com/blobbyofficial/fartclock/actions/runs/47894566655); [Windows package build passed](https://github.com/blobbyofficial/fartclock/actions/runs/47894566679) |
| **3 — Website, installer & release engineering** | [#4 — Split Victim and Villain packages](https://github.com/blobbyofficial/fartclock/pull/4) | Open, not merged | [CI passed](https://github.com/blobbyofficial/fartclock/actions/runs/47891972843); [Windows package build passed](https://github.com/blobbyofficial/fartclock/actions/runs/47891972935) |
| **4 — Visual UI, icons & UX** | New assignment in this round | No implementation PR yet | Not applicable; plan/checklist only |

Progress reports are already included in the respective PR branches:

- [Developer 1 progress report](https://github.com/blobbyofficial/fartclock/blob/work/chat-1-runtime/docs/developer-reports/DEVELOPER-1-PROGRESS.md)
- [Developer 2 progress report](https://github.com/blobbyofficial/fartclock/blob/work/chat-2-network-dashboard/docs/developer-reports/DEVELOPER-2-PROGRESS.md)
- [Developer 3 progress report](https://github.com/blobbyofficial/fartclock/blob/work/chat-3-release-website/docs/developer-reports/DEVELOPER-3-PROGRESS.md)

### Confirmed work already present

**Developer 1**
- Implemented a deliberate single-playback policy for BUG-001: requests received while a sound is active are rejected, and Windows WinMM playback uses SND_NOSTOP as an additional interruption safeguard.
- Added automated coverage for concurrent playback requests, previews while busy, scheduler timer changes/boundaries, settings-file recovery, Windows audio restoration, input-event shutdown and tint lifecycle.
- This does not yet prove the original rapid-click problem is fixed in a real dashboard/tray session on Windows. The server currently turns the busy error into a generic bad-request response; a clear HTTP 409/dashboard message still needs integration.
- The eight proposed new Windows/application triggers remain unimplemented.
- Developer 1 has not yet added a tray shortcut to the new host-only Devices page.

**Developer 2**
- Implemented host-approved controller pairing, per-controller credentials, protected remote API routes, revocation, a remote-control master switch, a host-only Devices page, trust-store persistence and discovery hardening.
- Remote control is disabled by default. Host approval currently requires opening http://localhost:47821 on the FartClock computer.
- The latest general CI failure is specific and reproducible: TestDashboardSwitchesAndUploadControlAreKeyboardAccessible expects the literal substring .session-role{border:1px solid var(--line). The actual .session-role CSS rule contains the border declaration, but other declarations come before it. This is a brittle assertion, not evidence that the border styling is absent.
- The Windows package workflow passes, but general CI must be green before the PR is review-ready.
- Plain HTTP remains a serious security blocker: HttpOnly/SameSite cookies do not protect credentials from an on-path LAN observer. Pairing must not be described as secure against local-network interception until a viable transport/trust design is implemented and tested.
- Physical Windows trust-store ACL behaviour, host approval, paired/unpaired mobile clients and actual LAN scenarios remain unverified.

**Developer 3**
- Implemented the Victim host installer and a separate Villain Finder ZIP, a truthful no-release website state, exact release asset validation, manual release gates, immutable workflow action pins, release/manifest checks and a Windows-hosted installer lifecycle smoke test.
- The latest CI and Windows package workflows pass. The package artifact and included checksums were inspected in the report.
- The earlier P2 review finding about stale FAQ/release metadata was fixed and its review thread is resolved/outdated. Do not repeat that task.
- The website tests currently exercise release-loader logic with a mocked DOM in Node. They are not a real-browser visual/layout test.
- Physical Windows install/update/uninstall testing, Finder/network testing, manual browser/mobile review, Pages verification, final creator-supplied assets and Defender/SmartScreen checks remain outstanding.
- No release has been published. Keep it that way.

## 2. Developer 1 — next assignment: host-side Devices shortcut in the Windows tray

**Current PR:** #3  
**New task branch:** work/chat-1-host-device-menu (create from latest main; keep PR #3 focused on its current runtime reliability scope)  
**Owned source paths:** cmd/fartclock/ and internal/platform/windows/, with tests in those packages.

Developer 2's pairing implementation deliberately makes host-management endpoints available only to loopback requests. The Devices page therefore needs a convenient way for the person sitting at the FartClock computer to open the dashboard locally.

### Required work

1. Add a distinct **Manage devices** item to the Windows tray context menu.
2. Selecting it must open the host dashboard through loopback, using the configured dashboard port (currently http://localhost:47821/). Do not hard-code a second port or build a remote hostname URL for this action.
3. Preserve the existing **Open dashboard** and **Copy dashboard address** behaviour for the normal advertised LAN/mDNS dashboard address. Do not silently change those actions to localhost; remote browsers still need to reach the host via its LAN address or stable .local name.
4. Give the new action its own event/command path so it cannot be confused with normal dashboard opening.
5. Add a small testable URL/action helper or equivalent focused test coverage. Avoid requiring a real Windows shell window just to test URL construction and event mapping.
6. Keep the change within Developer 1's owned paths. Do not modify the server routes, dashboard, auth implementation or pairing UI; those belong to Developer 2.
7. Add a concise handoff comment to PR #5 explaining that the tray shortcut will open its host-only Devices page at localhost.
8. Run Go tests, static analysis and Windows x64 compile/package checks. Record that actual tray interaction still needs a physical Windows test.

### Acceptance criteria

- The tray menu contains a clearly labelled separate Manage devices action.
- The action opens http://localhost:<configured-port>/ on the host computer.
- Existing Open dashboard and Copy dashboard address still use the normal advertised address.
- Host-only approval is not made available through the remote LAN URL.
- Tests cover the URL and action distinction.
- A follow-up PR is opened against main; do not merge it.

### Explicitly not in this task

Do not start implementing the eight new Windows triggers yet. Do not change internal/server/, web/, or internal/server/web/. Do not claim physical Windows validation is complete.

## 3. Developer 2 — next assignment: restore green CI and close the playback-feedback contract

**Current PR:** #5  
**Branch:** continue work/chat-2-network-dashboard  
**Owned source paths:** internal/server/, internal/discovery/, cmd/fartclock-finder/, dashboard HTML/JavaScript in web/ and generated internal/server/web/ (excluding Developer 4's CSS and UI icon paths), and tests in those packages.

### Required work, in order

1. **Fix the current CI failure.** Inspect TestDashboardSwitchesAndUploadControlAreKeyboardAccessible and the .session-role CSS rule. The CSS already includes border:1px solid var(--line); the test incorrectly assumes that declaration immediately follows the opening brace. Change the test to inspect the selector's rule body and required declaration independent of property order/formatting. Do not weaken the accessibility test or add a fake CSS comment just to satisfy a substring check.
2. Run go test ./..., go vet ./..., Windows x64 compile checks and go vet -unsafeptr=false ./.... Re-run the Windows package workflow. The goal is a fully green current PR head, not a report that an earlier commit passed.
3. **Complete the BUG-001 API feedback contract.** Developer 2 owns the server/dashboard response and Developer 1 owns the core sentinel. Inspect the current main source for core.ErrPlaybackBusy. Once the symbol is present on the base branch, map it to HTTP 409 Conflict with a stable machine-readable error code. Update the dashboard to show a clear “a sound is already playing; this request was not started” message, rather than a generic request failure. Add server and dashboard tests. Do not modify Developer 1's core or Windows files. Do not contact Developer 1; if the missing interface is a genuine blocker that cannot be worked around, use one concise repository handoff note as a last resort and continue independent work.
4. **Keep the host-only pairing route coherent with the committed tray behaviour.** The host-side tray action opens localhost; remote Finder/dashboard sessions continue through the LAN/mDNS address and pairing gate. Test both host and remote request classifications using the committed implementation.
5. **Prepare a concrete secure-transport proposal before implementing TLS.** The current controller cookie is exposed over plain HTTP to an on-path local-network observer. Compare realistic certificate/trust options for a Windows host and ordinary Android/iOS browsers, describe the provisioning and renewal experience, and recommend one approach with explicit usability and security trade-offs. Do not ship a self-signed certificate scheme or claim the issue is solved unless the browser trust path is genuinely workable and tested. Put the proposal in the PR discussion for owner review before making a transport-breaking change.

### Acceptance criteria

- The latest CI run passes all unit tests, static analysis and Windows compile checks.
- The Windows package workflow passes.
- The dashboard busy state is communicated distinctly and tested once the core error contract is available.
- Host-local and remote pairing routes remain correctly separated.
- The HTTPS/certificate proposal explains a feasible trust story, not merely “enable TLS”.
- The PR stays draft until CI is green and transport/security limitations are clearly recorded.

### Explicitly not in this task

Do not claim the LAN security gate is complete while dashboard traffic is plain HTTP. Do not expose ports to the public internet. Do not modify Developer 1 runtime code or Developer 3 website/installer/workflow files. Do not publish a release.

## 4. Developer 3 — next assignment: add real-browser website regression coverage

**Current PR:** #4  
**Branch:** continue work/chat-3-release-website  
**Owned paths:** .github/workflows/, docs/ excluding Developer 4's visual styles/assets/design docs, scripts/, installer/ excluding installer/ui/, root README and SECURITY documentation.

The existing Node tests are useful for release-loader logic, but they use a mocked DOM. They do not prove that the actual page renders correctly, that CSS behaves at small widths, or that keyboard focus and disabled download links work in a real browser.

### Required work

1. Review the current PR #4 head and confirm the stale FAQ/metadata/footer finding remains fixed. Its old review thread is already resolved/outdated; do not reintroduce or repeat that change.
2. Add a reproducible real-browser test harness for the static website. Use a pinned browser automation dependency and ensure CI installs the browser deterministically.
3. Serve the website locally during the test and intercept/mock the GitHub Releases API. Tests must not depend on a live public release existing.
4. Cover at least these states:
   - No public releases: all downloads stay disabled and no stale version is shown.
   - A complete preview release: both separate packages and the checksum link become available with the correct labels/status.
   - A complete stable release: the page and all release-related copy reflect the stable state.
   - Latest release incomplete: all downloads fail closed; do not fall back to an older complete release.
   - Malformed or untrusted asset URLs / API failure: downloads remain disabled and errors are understandable.
5. Exercise desktop and mobile-sized viewports (at minimum 320 px, 390 px, tablet width and desktop width). Detect horizontal overflow and ensure the Victim/Villain content remains usable.
6. Add keyboard checks for navigation, focus visibility and disabled download semantics. Check for uncaught browser errors and relevant console/CSP violations.
7. Wire the new browser tests into CI without removing the existing lightweight Node release-loader tests.
8. Keep the site truthful: no public alpha, no fake links, no assertion that authentication or secure HTTPS is complete. Do not change security claims until Developer 2's transport proposal and implementation are reviewed.
9. Update the Developer 3 checklist with exactly what the browser suite verifies. Keep actual physical Windows, real Pages configuration, final assets, SmartScreen and approved-release tests marked as outstanding.

### Acceptance criteria

- The website is exercised in a real browser in CI, not only through the mocked DOM.
- Release state handling is covered without relying on GitHub's live release feed.
- Mobile and desktop viewport checks pass.
- Keyboard/focus and fail-closed link behaviour are covered.
- Existing release safety tests and manual publication gates remain in place.
- A PR is opened against main; no release or publication workflow is run.

## 5. Developer 4 — new assignment: visual design system and cosmetic UI improvements

**New branch:** `work/chat-4-visual-ux` (create from latest main after this plan is integrated)  
**Checklist:** [`docs/CHAT-4-UI-UX-CHECKLIST.md`](CHAT-4-UI-UX-CHECKLIST.md)  
**Design-system document:** [`docs/UI-UX-DESIGN-SYSTEM.md`](UI-UX-DESIGN-SYSTEM.md)

Developer 4 is a dedicated presentation-layer developer. Developers 1–3 already touch parts of the UI, but their main responsibilities are runtime, functional dashboard/security, and website/installer/release mechanics. Developer 4 is responsible for visual consistency and polish only.

### Owned paths

- `web/dashboard.css` and `internal/server/web/assets/dashboard.css` — dashboard styling only.
- `web/icons/` and `internal/server/web/assets/icons/` — local dashboard UI icon artwork.
- `docs/site.css` and `docs/assets/ui/` — public website styling and UI artwork only.
- `installer/ui/` — isolated installer presentation resources/fragments only; Developer 3 retains the main `installer/FartClock.iss` and the decision to include those fragments.
- `docs/UI-UX-DESIGN-SYSTEM.md` and `docs/CHAT-4-UI-UX-CHECKLIST.md`.

Developer 4 must not edit dashboard/site HTML or JavaScript, Go UI/runtime code, the Inno Setup main script, sync scripts, CI workflows, release logic, content, or manifests.

### Required work, in order

1. Inspect the current main branch and PRs #3, #4 and #5. Read the Developer 1–3 progress reports where available. Identify which presentation files are actively changing.
2. Create the design-system document and a small set of original local SVG UI icons in the assigned directories. Keep the current FartClock brand mascot/icon and provisional sound untouched.
3. Do not touch `web/dashboard.css` while PR #5 has unmerged dashboard styling/markup changes. Begin dashboard styling only after PR #5 has been integrated into main.
4. Do not touch `docs/site.css` while PR #4 has unmerged site changes. Begin site styling only after PR #4 has been integrated into main. Reuse Developer 3's browser suite for viewport and keyboard coverage; do not create a second browser test framework.
5. Improve the dashboard's visual hierarchy, responsive layout, status/feedback states, forms, navigation, sound library, effects and device views without changing functional behaviour.
6. Improve the public website's spacing, typography, responsive layout, focus visibility and reduced-motion handling while preserving page copy, Victim/Villain structure, release-loader behaviour and the no-alpha fail-closed state.
7. Prepare modest installer presentation resources/fragments under `installer/ui/`. Do not edit or wire `installer/FartClock.iss`; Developer 3 retains installer integration and real Windows package validation.
8. Review Finder, tray and native tint/overlay UX and record only focused visual recommendations in your own checklist/report. Do not modify Developer 1 or 2 Go files.
9. Verify 320, 360, 390, tablet and desktop widths; keyboard focus; reduced-motion; relevant contrast; icon rendering; and the embedded dashboard asset copies.
10. Update your checklist and `docs/developer-reports/DEVELOPER-4-PROGRESS.md`. Open a focused PR against main. Do not merge it or publish a release.

### Acceptance criteria

- A documented visual system that reflects the actual product.
- Original, local UI icons with consistent scale/style and documented use.
- Meaningful visual improvements in the dashboard and public site after their current PR changes are merged.
- Mobile layouts without horizontal overflow and clear keyboard focus.
- Reduced-motion support and clear status treatment that does not rely on colour alone.
- An isolated installer UI resource/fragment that does not alter install mechanics.
- Existing tests and the existing real-browser suite continue to pass.
- Physical Windows installer/native UI validation is clearly marked as pending unless actually completed.

## 6. Integration sequence and shared boundaries

1. Developers 1–3 continue their existing independent assignments. Developer 4 begins with the design-system and isolated icon work; it must not modify active stylesheet files.
2. Developer 2 owns the API mapping for playback-busy feedback; Developer 1 owns the core playback sentinel. Any truly blocking interface dependency must use the last-resort repository handoff note, not direct developer communication.
3. Developer 4 waits until PR #5 is integrated before dashboard CSS implementation, and until PR #4 is integrated before public-site CSS implementation. It does not ask Developers 2 or 3 for permission or status; use the actual repository branch/merge state.
4. Developer 3 owns installer integration and validates any Developer 4 installer UI fragment in a native Windows build.
5. Review and integrate PRs independently. Do not merge a PR just because CI passes. Do not force-push over another developer's branch.
6. Every developer updates only their own checklist and progress report with exact commits, tests and remaining work.

## 7. Rules for this round

- Work only on the task for your developer number.
- Read the master plan, your own checklist, your own progress report and this next-round document before changing code.
- Start from the latest main; inspect whether your existing branch/PR needs updating before continuing.
- Keep the assigned ownership boundaries. Do not communicate directly with other developers. Use one concise note under `docs/developer-handoffs/` only when a genuinely blocking interface issue cannot be resolved otherwise; this is a last resort, not a routine workflow.
- Implement and test; do not stop at a plan or audit.
- Do not claim physical Windows, mobile, network or browser validation unless it was genuinely performed.
- Do not merge pull requests, publish tags/releases, update production manifests or bypass owner approval.
- At the end, report the commit SHA, PR link, tests and exact remaining blockers.
