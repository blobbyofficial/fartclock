# Developer 3 — replacement chat handoff

**Prepared:** 10 December 2026  
**Repository:** https://github.com/blobbyofficial/fartclock  
**Workstream:** Website, installer, documentation and release engineering  
**Existing PR:** [#4 — Split Victim and Villain packages](https://github.com/blobbyofficial/fartclock/pull/4)  
**Existing branch:** `work/chat-3-release-website`  
**Last verified PR head:** `010d8fd260b5424c1241fbef7e31e5537cbcdbb0`

This document is the continuity brief for a replacement Developer 3 chat. It is not a declaration that the workstream or product is release-ready.

## 1. Where the previous chat stopped

The previous Developer 3 chat reported an estimated **85% engineering completion** after implementing and auditing the real-browser website regression assignment.

At the verified PR head above:

- PR #4 is open, not merged, and GitHub reports it as mergeable.
- The exact-head Linux CI run [48631437781](https://github.com/blobbyofficial/fartclock/actions/runs/48631437781) passed.
- The exact-head Windows package run [48631437788](https://github.com/blobbyofficial/fartclock/actions/runs/48631437788) passed.
- The Playwright/Chromium website suite runs against a local static-site server with a mocked GitHub Releases API.
- It covers no-release, complete preview/stable releases, incomplete latest release with no fallback, malformed/untrusted asset URLs, API failure, 320/390/768/1280 px viewports, overflow, role-card layout, keyboard navigation, visible focus, disabled download semantics, and browser errors.
- The Node release-loader tests remain in place.
- No PR merge, public release, or Pages deployment was performed.

**85% is only a subjective estimate for Developer 3's engineering work. It is not a project-wide completion score and does not mean every line of code is finished or fully validated.** Recalculate it after independently reviewing the current repository and outstanding evidence.

## 2. First actions in the replacement chat

Do not immediately rewrite code or assume this handoff is still current.

1. Inspect the latest `main` branch and repository status.
2. Inspect PR #4, its current head, changed files, review comments, unresolved threads and exact-head workflow runs.
3. Read:
   - `docs/MULTI-CHAT-DEVELOPMENT-PLAN.md`
   - `docs/NEXT-DEVELOPMENT-ROUND.md`
   - `docs/CHAT-3-RELEASE-WEBSITE-CHECKLIST.md`
   - `docs/PROJECT-READINESS-CHECKLIST.md`
   - `docs/RELEASE-CHECKLIST.md`
   - `docs/DEVELOPMENT-STATUS.md`
   - `docs/developer-reports/DEVELOPER-3-PROGRESS.md`
   - this handoff document
4. Check whether the central release-scope update in PR #7 has merged. If it has, follow the updated host-only alpha scope on main. If it has not, inspect PR #7's latest diff and use the owner's latest explicit instructions; do not assume stale checklist wording overrides a newer owner decision.
5. Compare the current PR #4 branch with latest main. Do not force-push, merge, or overwrite another developer's work.
6. Produce a short, evidence-based reassessment: implemented, automated-tested, manually-tested, deferred, blocked, and genuinely unfinished.
7. Then continue with implementation. Do not stop at the report or repeat the already-completed Playwright task.

## 3. Developer 3 ownership

Primary ownership:

- `.github/workflows/`
- `docs/`
- `installer/`
- `scripts/`
- `assets/`
- root `README.md` and `SECURITY.md`

Do not edit Developer 1's runtime/Windows source or Developer 2's server, discovery, Finder, dashboard HTML/JS or dashboard CSS. Do not change shared APIs or security behaviour. The owner coordinates cross-workstream decisions.

Developers should work independently and should not routinely message, tag or coordinate directly. If a genuine interface blocker makes communication unavoidable, leave one concise Markdown handoff under `docs/developer-handoffs/` as a last resort. The repository owner is the coordination point.

## 4. Current implementation evidence to re-check

The existing PR #4 description and progress report state that the branch includes:

- Separate Victim host Setup and Villain Finder ZIP packaging.
- Inno Setup installs the host only and cleans up the legacy bundled Finder.
- A website release loader that enables downloads only for a complete, correctly named and trusted release asset set.
- Release/manifest validation and a fail-closed no-release website state.
- Hardened GitHub Actions with immutable action pins, scoped permissions and publication guards.
- Website, installer, package and checksum checks.
- Windows-hosted installer lifecycle smoke testing.
- A Playwright Chromium suite and the existing Node release-loader tests.

Verify these claims against the actual current source and CI. Do not treat PR prose as proof if code or workflow evidence disagrees.

## 5. Remaining work — verify status, then act

The previous report listed these as outstanding. Check each one rather than blindly copying its status:

### Implementation and automated quality

- Review the full PR #4 diff for defects, unnecessary complexity, fragile assumptions, security issues, workflow permission mistakes and inconsistent docs.
- Check current CI on the latest PR head, not merely the historical successful runs listed above.
- Check whether the release workflow's post-publication API path and manifest update are testable safely without publishing. Add mocked/API-contract tests where meaningful.
- Check release asset validation, exact filenames, repository/tag binding, checksums, feed handling, stable/preview separation and no-fallback behaviour.
- Check installer upgrade/uninstall edge cases and ensure the app's actual host-only alpha scope is accurately represented.
- Improve any real defect found; do not manufacture work just to increase a percentage.

### Manual and owner-dependent validation

- Physical Windows 11 clean-machine install, upgrade, update shutdown/restart, uninstall and preservation checks.
- Actual Finder launch and local-network discovery on a second Windows device, subject to the current alpha scope.
- Manual desktop/mobile visual review and assistive-technology/accessibility review.
- GitHub Pages configuration and a real deployment verification when the owner authorizes it.
- Final creator-supplied sound/icon assets and their provenance; do not invent replacements.
- Code signing and Defender/SmartScreen review. Development binaries are unsigned; reputation is unknown.
- Real approved-release/feed verification, only after explicit owner approval and all project gates.
- Required runtime/security handoffs from Developers 1 and 2.

These are not all Developer 3 coding tasks. Clearly label each as **Developer 3 code**, **owner action**, **physical device test**, or **other developer dependency**. Do not claim to complete something that requires a device, credentials, final assets or owner authorization that you do not have.

## 6. Current alpha scope and non-negotiable safety gates

The owner's latest scope decision may be documented in PR #7 and/or the updated main-branch plans. Check the latest source of truth before changing release copy.

The intended first alpha is a **host-only Windows tray application with a local dashboard**. Remote LAN control, remote pairing and phone-as-controller over plain HTTP are deferred to a future update. Finder may be discovery-only if the UI and copy make the lack of control unmistakable.

The HTTPS/certificate-trust problem may be deferred only if remote pairing and control are genuinely disabled and fail closed in the alpha. Merely hiding a button or describing the feature as future work is not enough. Never publish or imply security that has not been implemented and tested.

Never defer or waive:
- unauthorised access or credential exposure;
- data loss or unsafe install/uninstall behaviour;
- broken core host functionality;
- misleading security, privacy or product claims;
- release workflow safeguards or owner approval.

Do not publish a release, deploy Pages, merge PR #4, change release manifests to point to fabricated assets, or sign off release readiness without explicit owner authorization.

## 7. How to work from here

- Keep PR #4 focused. If the existing PR has already become too broad or its base is stale, propose a safe integration plan before making disruptive changes.
- Start from latest main when creating any new branch. Do not silently rewrite the existing branch history.
- Implement the highest-priority genuine Developer 3 code gap first.
- Add regression tests for every meaningful code/workflow change.
- Run relevant local checks and the CI/Windows package workflows. Report exact commit SHAs and run IDs.
- Update the Developer 3 checklist and progress report with evidence, not optimism.
- Keep physical/owner-dependent checks unchecked until actually completed.
- Open follow-up PRs against main if needed; do not merge them.

## 8. Definition of done

Developer 3 is complete only when the owned code and workflows are reviewed, tests pass on the current integrated head, docs accurately describe the shipped alpha scope, all Developer 3 manual checks are either completed or explicitly accepted as owner/release gates, and the owner has enough evidence to approve integration.

A passing mocked browser suite is useful evidence, but it is not physical-device validation, Pages deployment, a public release, or proof that the entire FartClock product is ready.
