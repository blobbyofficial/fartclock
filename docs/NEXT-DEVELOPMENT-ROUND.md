# FartClock — next development round (release-scope reset)

**Assessment date:** 10 December 2026  
**Purpose:** keep all four developers productive while defining a smaller, safe first public alpha. This assignment supersedes earlier tasks that treated HTTPS remote control or the eight proposed triggers as first-release blockers.

> **ARCHIVED — 11 December 2026.** This document records the release-scope planning round before branch consolidation. Its PR snapshot and owner integration order below are historical and must not be used as current status. PRs #3, #4, #5, #6 and #9 have since been merged; PR #7 was closed as superseded. See [`BRANCH-CONSOLIDATION.md`](BRANCH-CONSOLIDATION.md) for the final integration ledger and [`DEVELOPMENT-WORKFLOW.md`](DEVELOPMENT-WORKFLOW.md) for current developer instructions. New work must branch from the latest `main`.

## Release decision

The first alpha is **host-only**. It includes the Windows tray host and its locally hosted dashboard. Remote pairing, remote API control and phone-as-controller are deferred until a workable HTTPS/certificate-trust design can be implemented and tested. Plain HTTP remote control must remain disabled/fail-closed; do not ship it as a temporary workaround.

The eight proposed additional Windows/application triggers are also deferred. Existing implemented features, reliable playback, settings, installer, Finder discovery-only utility, website and core QA remain in scope.

When any developer encounters a major blocker:
1. Confirm it is not a safety, data-loss, core functionality or release-integrity issue.
2. Record it as **DEFERRED — FUTURE UPDATE**, including why and what remains safe/available now.
3. Stop spending alpha time on that blocked feature.
4. Move to the next independent alpha task.
5. Do not leave partial functionality enabled or make misleading claims.

Never defer unsafe access, credential exposure, data loss, broken install/uninstall, critical defects or false security claims.

## Current PR snapshot

| PR | Workstream | Current status |
|---|---|---|
| [#3](https://github.com/blobbyofficial/fartclock/pull/3) | Developer 1 runtime reliability | Open; CI and Windows package checks passed on latest checked head |
| [#4](https://github.com/blobbyofficial/fartclock/pull/4) | Developer 3 website/installer | Open; CI and Windows package checks passed on latest checked head |
| [#5](https://github.com/blobbyofficial/fartclock/pull/5) | Developer 2 pairing/discovery | Open; CI and Windows package checks passed on latest checked head; remote-control portion must remain deferred/disabled for alpha until HTTPS exists |
| [#6](https://github.com/blobbyofficial/fartclock/pull/6) | Developer 1 Manage devices shortcut | Open; CI and Windows package checks passed on latest checked head; reassess whether host-only Devices UI is needed while remote pairing is deferred |
| [#7](https://github.com/blobbyofficial/fartclock/pull/7) | Developer 4 plan | Open; documentation-only plan |

Passing CI is not physical Windows validation. Review and merge PRs deliberately; do not assume this document means they have been merged.

## Developer 1 — Runtime & Windows

**Alpha priorities**
- Finish review/integration of BUG-001 reject-while-busy behaviour.
- Ensure busy playback is communicated clearly by the local dashboard (use the documented API contract; avoid cross-owner edits).
- Perform or prepare physical Windows checks for playback, mute/volume restoration, settings recovery, tray lifecycle, keyboard/mouse triggers and tint.
- Review PR #6's Manage devices shortcut against the host-only alpha. If the Devices page is not part of alpha, document the shortcut as deferred or keep it harmless; do not invent a fake management workflow.
- Fix any core reliability defects found by tests.

**Deferred:** all eight proposed new Windows/application triggers, unless the owner explicitly promotes a specific trigger.

**Do not wait for:** HTTPS/certificate work, mobile controller support, optional visual polish or future triggers. Continue independent runtime QA and fixes.

## Developer 2 — Security, networking & dashboard

**Alpha priorities**
- Make the host dashboard safe for local host use.
- Ensure remote pairing and remote API control cannot be used over plain HTTP. Keep remote access disabled/fail-closed for alpha; do not rely on HttpOnly/SameSite cookies as transport security.
- Preserve and test local Host/Origin/subnet protections, request validation, upload safety and discovery hardening.
- Keep Finder discovery-only in the first alpha and ensure discovery never grants control.
- Integrate the local dashboard's playback-busy response and useful error states if not already present.
- Update public-facing security claims to describe the host-only alpha accurately.

**Deferred:** HTTPS/certificate trust, remote pairing, remote controller sessions, mobile control, and their full network threat model/device QA. Keep the existing proposal/documentation as future-update work; do not let it block unrelated alpha work.

**Do not wait for:** a complete cross-platform certificate UX. Do not ship remote control insecurely as a shortcut.

## Developer 3 — Website, installer & release engineering

**Alpha priorities**
- Finish and validate the separate host Setup package and Finder discovery-only package.
- Ensure installer fresh install, upgrade, uninstall, settings preservation and checksums are tested.
- Keep website download states fail-closed until real approved release assets exist.
- Make the website and documentation explicit that alpha is host-only and Finder discovery does not grant control.
- Remove or clearly mark phone-controller/pairing claims as future-update functionality.
- Verify Pages setup/deployment and manual release workflow without publishing prematurely.
- Keep CI/package workflows reliable and release publication explicitly gated.

**Deferred:** public messaging and download promises for remote phone control until secure transport is complete.

**Do not wait for:** HTTPS implementation or Developer 4 polish. Build the safe host-only release path now.

## Developer 4 — Visual UI, icons & UX

**Alpha priorities**
- Finish design tokens and original local UI icon set.
- Improve dashboard CSS once the current dashboard markup/styles are stable.
- Improve website CSS without changing content/release logic.
- Improve responsive layout, keyboard focus, contrast, reduced motion, disabled/loading/error states.
- Prepare isolated installer presentation resources only if they can be validated without changing installer mechanics.
- Keep the visual language accurate for a host-only alpha; do not style or imply unavailable remote-control features as active.

**Deferred:** optional decorative animation, advanced effects and installer embellishments that do not materially improve usability.

**Do not wait for:** HTTPS, mobile controller implementation or the eight new triggers. Use stable existing surfaces and independent icon/design tasks.

## Owner integration order

1. Review PRs #3/#6 and #4/#5; check scope and safety before merging.
2. Ensure remote control is disabled/fail-closed in the alpha build. If this cannot be demonstrated, do not release that build.
3. Merge the Developer 4 plan, then allow its implementation PR to target stable stylesheet surfaces.
4. Run the full CI and Windows package workflow on integrated main.
5. Complete physical Windows QA and final asset replacement.
6. Verify the website and packages describe only what the alpha actually supports.
7. Publish only after the repository owner explicitly approves all required release gates.

## Definition of done for this round

Each developer delivers a focused PR with tests and an updated checklist/report. A blocked future-update feature is documented and skipped, not left half-working. The owner retains merge/release authority. Developers must not message, tag or coordinate directly; a single concise repository handoff note is permitted only for a genuine blocking interface issue as a last resort.
