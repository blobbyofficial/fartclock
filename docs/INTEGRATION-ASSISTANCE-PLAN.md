# FartClock — integration assistance assignments

**Date:** 10 December 2026  
**Canonical branch:** `main`  
**Purpose:** help the owner consolidate existing work without creating competing edits, duplicating completed work or losing progress.

This was a temporary integration assignment. It supplemented (and did not replace) `docs/DEVELOPMENT-WORKFLOW.md`, the five developer checklists and the project readiness gates.

> **ARCHIVED — 11 December 2026.** The consolidation work is complete. This file is retained as a historical record of the five developer assignments; do not treat its PR status, dependencies or deliverables as current. The final merge ledger and branch audit are in [`BRANCH-CONSOLIDATION.md`](BRANCH-CONSOLIDATION.md).

## Rules for every developer

1. Fetch the latest `main` before starting. Read this document, `docs/DEVELOPMENT-WORKFLOW.md`, your role checklist and the relevant open PR discussion.
2. Work only in your assigned ownership paths. Do not edit another developer's files to resolve integration problems unless the owner explicitly authorises the exact cross-boundary change.
3. Do not merge PRs, force-push, delete branches, close another developer's PR, or publish/deploy a release.
4. Do not assume another open PR is already part of `main`. A dependency is usable only after the owner confirms it is integrated, or explicitly provides a temporary integration baseline.
5. Keep all existing work. If a conflict cannot be resolved confidently, stop, preserve both versions and report the exact conflict and intended behaviour. Never choose ours/theirs wholesale just to make a branch green.
6. In your PR or progress report, state the exact base SHA, head SHA, changed paths, tests run and their results. Link workflow runs. Separate automated evidence from physical Windows verification.
7. Keep branches short-lived. Branch cleanup is owner-controlled and requires a separate explicit agreement; do not delete any branch.

## Current assignments

### Developer 1 — Runtime & Windows

**Help needed:** safely integrate the Manage devices tray shortcut (PR #6) after its dashboard dependency is available.

- Keep ownership to `cmd/fartclock/`, `internal/core/`, `internal/config/` and `internal/platform/windows/` plus their tests.
- Review PR #6's changes to `cmd/fartclock/main_windows.go` against the version on current `main`. Preserve the already integrated runtime reliability, tint, settings-recovery and startup-warning behaviour.
- Do not merge PR #6 yet: its `Manage devices` URL only becomes useful once Developer 2's host-local Devices view is integrated. Do not change dashboard code to work around this.
- Once the owner confirms the Devices view is on `main`, update the PR branch from latest `main`, resolve the small overlapping runtime changes deliberately, add/adjust tests if needed, and rerun CI plus Windows package checks on the exact new head.
- Report whether the shortcut opens the host-local URL and cannot accidentally direct users to a LAN controller URL.

**Deliverable:** a refreshed, tested PR #6, or a short blocker report if the dashboard dependency/interface is still unclear.

### Developer 2 — Security, networking, Finder & dashboard behaviour

**Priority: blocking integration and alpha safety gate.**

- Keep ownership to `internal/server/`, `internal/discovery/`, `cmd/fartclock-finder/`, dashboard HTML/JavaScript and embedded equivalents, plus relevant tests. Do not change Developer 4's CSS/icon files.
- Update your branch from the latest `main` without losing the server, discovery, Finder and dashboard work already present on your branch.
- For the host-only alpha, make remote pairing and remote API control impossible to enable in this build. They must fail closed at the server boundary, not merely be off by default, hidden in the UI or protected by a user-facing toggle.
- Cover pairing start/completion and every remote-control API route with regression tests. Keep host-local dashboard management available only from the host/loopback context. Finder remains discovery-only and grants no control.
- Check all route registration paths, alternate methods, legacy endpoints and configuration paths. Ensure no setting or request can re-enable remote access in the alpha.
- Preserve the existing security protections (origin/host checks, DNS-rebinding protections, credential handling and revocation code) even when remote control is disabled.
- Keep PR #5 draft until this gate and tests are complete. Refresh against latest `main`, then run Go tests, CI and Windows package checks on the exact final head.

**Deliverable:** a current, draft PR with clear tests proving remote control cannot be enabled or invoked in the alpha, plus an explicit list of routes and config paths audited.

### Developer 3 — Release engineering, installer & documentation

**Help needed:** finish the retry-safe Pages deployment follow-up and audit release packaging after PR #4.

- Keep ownership to workflows, installer mechanics, scripts and release-related documentation/loader logic. Do not change Developer 4's presentation CSS or Developer 5's homepage structure without owner coordination.
- Continue from the current `main`; the website/installer baseline from PR #4 is already merged.
- The Pages deployment succeeded on a fresh run, but a retry of the original deployment failed because the deploy action saw duplicate `github-pages` artifacts. Investigate the upload/deploy artifact naming and make retries safe (for example, use a run-attempt-specific artifact name consistently for upload and deploy, if supported by the action).
- Open a focused PR for the retry fix. Include a fresh successful deployment and evidence that rerunning a failed attempt does not create ambiguous duplicate artifacts.
- Recheck that release publication remains manually gated, uses immutable/versioned assets and correct permissions, and that no release is published as part of this task.
- Review the remaining release-hardening branch work against `main`; do not blindly merge an old branch or duplicate PR #4's already integrated work.

**Deliverable:** a focused retry-safe Pages PR and a separate report of any unique release-hardening work still missing from `main`.

### Developer 4 — Visual UI, icons & presentation

**Help needed:** audit and reconcile the older visual branch without duplicating PR #8.

- Keep ownership to `web/dashboard.css`, embedded CSS, `web/icons/`, embedded icons, `docs/site.css`, `docs/assets/ui/` and `installer/ui/`.
- PR #8's design system and original icon assets are already merged. Compare your current branch against latest `main` and identify only genuinely unique, still-needed work.
- Do not re-add the already merged icons or overwrite the newer design-system/checklist files with older copies.
- If no unique implementation remains, report that clearly; do not create a no-op PR. If unique presentation work remains, make a narrowly scoped PR against latest `main`.
- You may review visual consistency and accessibility, but do not change dashboard structure, JavaScript, APIs, security behaviour, release-loader logic or homepage HTML.

**Deliverable:** a short unique-work audit and, only if needed, a current focused PR.

### Developer 5 — Public website structure & content

**Help needed:** audit the merged public landing page for content and structural quality without changing release or styling systems.

- Keep ownership to `docs/index.html` only. Developer 3 owns `docs/site.js`; Developer 4 owns `docs/site.css`.
- Review the current homepage on `main` against the Victim/Villain brief and the actual package roles. Check that copy is accurate, both choices are clear, unavailable downloads remain clearly unavailable, and the page does not imply that Finder grants remote control.
- Preserve every ID, class and data attribute used by the release loader and stylesheet. Do not introduce fake download URLs, raw executable links or alternate release logic.
- If changes are needed, open a small PR against latest `main` and list the preserved hooks. If the page already meets the brief, provide an audit rather than manufacturing changes.
- Include keyboard, focus, narrow-screen and browser-console checks where practical; do not claim physical-device testing you have not performed.

**Deliverable:** a concise homepage audit and, only if needed, a focused HTML-only PR.

## Owner's integration order

The owner will decide merges after reviewing the exact diffs and checks. The intended order is:

1. Integrate Developer 2's fail-closed host-only security work once it is demonstrably safe and passes tests.
2. Integrate Developer 1's Manage devices shortcut against that dashboard implementation.
3. Integrate Developer 3's retry-safe Pages fix and any genuinely unique release-hardening changes.
4. Integrate any genuinely unique Developer 4 presentation work and Developer 5 homepage content work.
5. Reconcile remaining historical branches by comparing their unique changes with `main`; do not merge stale branches wholesale.
6. Run the complete integrated CI and Windows package workflows on the resulting `main`, review the diff/history, and verify every accepted change is present.
7. Only then ask the owner to review the branch inventory. Branch deletion is a separate decision and must not happen without explicit agreement.

## What counts as finished

Integration is finished only when every intended change is either:
- present and verified on `main`; or
- explicitly recorded as intentionally deferred/rejected, with the reason and no lost unique work.

A branch being mergeable, a PR being closed, or an old workflow run being green is not sufficient evidence.
