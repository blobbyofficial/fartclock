# FartClock — Master Development Status

**Status:** Baseline audit required; homepage reference work implemented on feature branch and awaiting CI/manual visual verification  
**Canonical branch:** `main`  
**Owner:** Sole Lead Developer  
**Last verified:** 2026-12-12

> This document is the single active development status record. Update it as work is inspected, implemented and verified. Do not invent percentages or mark work complete without evidence.

## Overall progress

**Overall:** Not yet assessed.

Do not assign a percentage until the audit establishes a defensible task inventory and denominator. Track implementation, automated verification and manual/physical verification separately.

| Area | Implementation | Automated verification | Manual/physical verification | Status |
|---|---|---|---|---|
| Core Windows application and runtime | Not assessed | Not assessed | Not assessed | NOT STARTED |
| UI and UX | Not assessed | Not assessed | Not assessed | NOT STARTED |
| Networking and device management | Not assessed | Not assessed | Not assessed | NOT STARTED |
| Website | Minimal reference implementation committed on feature branch | PR CI pending | Browser/visual owner review pending | NEEDS TESTING |
| Installer and packaging | Not assessed | Not assessed | Not assessed | NOT STARTED |
| Security and reliability | Not assessed | Not assessed | Not assessed | NOT STARTED |
| Documentation and release engineering | Not assessed | Not assessed | Not assessed | NOT STARTED |

## Immediate baseline tasks

- [ ] Inspect current `main` commit and confirm the working tree is understood.
- [ ] Read README, SECURITY.md, development workflow, project readiness checklist, release checklist and branch consolidation record.
- [ ] Inspect repository structure, build scripts and CI workflows.
- [ ] Run existing automated tests and record exact commands/results.
- [ ] Run available builds and record exact commands/results.
- [ ] Separate pre-existing failures from regressions.
- [ ] Audit application, UI, networking, website and installer.
- [ ] Identify the five highest-priority risks or unfinished tasks.
- [ ] Begin implementation of the highest-priority item.

## Priority backlog

Populate this section after the baseline audit. Every item must identify the affected component, expected outcome, verification method and status.

| Priority | Task | Expected outcome | Verification | Status |
|---|---|---|---|---|
| 1 | Pending baseline audit | Evidence-based first priority | To be defined | NOT STARTED |
| 2 | Pending baseline audit | Evidence-based second priority | To be defined | NOT STARTED |
| 3 | Pending baseline audit | Evidence-based third priority | To be defined | NOT STARTED |
| 4 | Pending baseline audit | Evidence-based fourth priority | To be defined | NOT STARTED |
| 5 | Pending baseline audit | Evidence-based fifth priority | To be defined | NOT STARTED |

## Website reference implementation — 12 December 2026

- Replaced the previous multi-section dark marketing homepage with the supplied minimal white Victim/Villain composition.
- Main text uses Arial regular at a 100 px desktop base size; red download words use 120 px; the footer uses Arial Narrow with a thin top rule.
- Added symmetric per-character pointer/focus emphasis: 700 for the active character, 600 for two neighbouring characters on each side, 500 for the next three on each side, and 400 elsewhere. The footer uses the same effect; reduced-motion preference disables the transition.
- Preserved the exact-release gate. The two words have no href and are not keyboard-activatable until the latest official release contains Setup.exe, Finder.zip and SHA256SUMS.txt together with official GitHub release URLs.
- Clarification: Villain currently downloads Finder, which is discovery-only. It is not a remote-control panel; remote control and pairing remain deferred pending secure HTTPS/certificate-trust implementation and testing.
- Updated website source checks, release-loader tests and Playwright browser checks to target the new design. Results are pending the PR CI run; no local browser/manual visual inspection has been claimed.
- Changes are confined to the short-lived branch `feature/minimal-fartclock-homepage`. The production Pages site has not been deployed.

## Verification log

No new verification results have been recorded yet for this feature branch. The PR CI run is pending. Add entries with:
- Date and commit SHA.
- Exact command or manual procedure.
- Environment (including Windows version where relevant).
- Result and relevant CI/workflow URL.
- Failures, limitations or untested cases.

## Known constraints to preserve

- `main` is the sole canonical branch.
- The previous multi-developer workstreams have been retired; do not recreate per-developer reports or handoffs.
- The current host listener is HTTP-only. Preserve the fail-closed restriction on remote pairing and non-loopback controller API access over plain HTTP.
- Host-management APIs remain loopback-only.
- Do not publish a public release or production deployment without explicit project-owner approval.
- A passing CI run does not replace clean-machine installer checks or physical Windows validation.

## Blockers and release gaps

Record confirmed blockers here after the audit. Distinguish verified blockers from assumptions. Do not claim release readiness until the project readiness and release checklists have been reviewed and all required evidence exists.

## Five next actions

Populate after completing the baseline audit. Keep this list short, concrete and ordered by impact.
