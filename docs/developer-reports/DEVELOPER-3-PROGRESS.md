# Developer 3 Progress Report — Website, Installer & Release Engineering

**Assessment date:** 7 December 2026  
**Developer:** 3  
**Role:** Website, installer, documentation and release engineering  
**Branch:** `work/chat-3-release-website`  
**Latest implementation commit reviewed:** `f312f3d6e41916b71e89a409c5eb5f709769433e`  
**Pull request:** [#4 — feat(release): split Victim and Villain packages](https://github.com/blobbyofficial/fartclock/pull/4) (open; not merged)

## A. Overview

This report assesses the Developer 3 workstream against the multi-chat plan and assigned checklist. The branch is 146 commits ahead of `main` and 0 behind at the time of assessment. The PR diff is scoped to the Developer 3 ownership areas: workflows, documentation, installer and scripts, README and SECURITY, and the public site. No release has been published and no deployment or merge was performed.

## B. Work completed

The following are changes made in this workstream, rather than claims that the whole underlying application was newly implemented here:

- **Public website:** Reworked `docs/index.html`, `docs/site.css` and `docs/site.js` around separate Victim (host Setup) and Villain (Finder) roles. Added responsive layout, semantic/keyboard navigation and visible focus treatment, privacy/security/support/FAQ content, metadata and a truthful no-public-release state. The release loader enables downloads only when the latest non-draft release has the expected Setup, Finder ZIP and checksum assets with HTTPS URLs matching this repository, tag and filenames. It synchronizes release status across the hero, FAQ, footer and social metadata. Regression coverage is in `scripts/test-site-release-loader.mjs`.
- **Host-only installer:** Updated `installer/FartClock.iss` to install the host executable and icon only, remove the legacy bundled Finder executable/shortcut on upgrade, preserve user settings and uploaded sounds, and register one per-user startup entry. The update-specific `/UPDATE` path restarts the host after installation. Uninstall checks the host's `FartClock.SingleInstance` mutex and uses `SuppressibleMsgBox` so silent uninstall cannot hang on an ordinary message box.
- **Separate Finder package:** Updated `.github/workflows/build-windows.yml` and `scripts/check-release-packages.ps1` to build a separate Finder ZIP with `FartClock-Finder.exe`, `assets/icon.ico` and a version file, and produce SHA-256 checksums for Setup and Finder. CI artifacts are not public releases.
- **Installer validation:** Added `scripts/check-installer.ps1` source/input checks and `scripts/test-installer-smoke.ps1` Windows lifecycle smoke test. The smoke test exercises fresh install, Start Menu shortcut and HKCU Run registration, same-AppId reinstall, legacy Finder cleanup, user-data preservation, uninstall refusal while a helper process holds the exact host mutex, and ordinary uninstall after releasing it. Cross-file checks compare the mutex name in the installer, host source and smoke test.
- **Release safety and manifests:** Added `scripts/release-manifest.cjs` and `scripts/test-release-manifest.cjs` to derive the hash from the actual Setup bytes and validate version/channel, repository-bound URL, digest, notes and publication timestamp. Build-time candidates are explicitly `published: false` with no publication timestamp. `.github/workflows/release.yml` promotes a candidate only after checking the GitHub release/tag/channel and uploaded assets, then validates the published manifest. The workflow remains manually gated, default-branch-only and scoped to release-job write permission.
- **Workflow hardening:** Updated CI, Pages and Windows build workflows with immutable action commit pins, restricted permissions, explicit PowerShell native-command exit-code handling, validation steps and bounded Windows/release job durations. Relevant checks live in `scripts/check-website.mjs` and `scripts/check-release-workflow.mjs`.
- **Documentation:** Updated `README.md`, `SECURITY.md`, `docs/CHAT-3-RELEASE-WEBSITE-CHECKLIST.md`, `docs/DEVELOPMENT-STATUS.md` and `docs/RELEASE-CHECKLIST.md` to describe the package split, security limitations, validation evidence and outstanding release gates.

**Pre-existing functionality not claimed as my implementation:** the Go host/Finder programs and their runtime behaviour, the dashboard/server and discovery implementation, the basic website and initial installer/workflow structure, and the existing updater/runtime. This workstream changed their distribution/documentation interfaces but did not implement Developer 1's runtime or Developer 2's pairing/dashboard security.

## C. Checklist assessment

Statuses reflect implementation and evidence, not just checked boxes in the checklist.

| Area | Assessment | Evidence / remaining work |
|---|---|---|
| Website structure, Victim/Villain explanation, release-aware download gating, accessibility-oriented markup and automated checks | **Complete** for authored implementation and automated validation | Website source and loader tests pass in CI. Visual review at real desktop/mobile browser sizes remains outstanding. |
| Separate host Setup and Finder ZIP; checksums and package-content checks | **Complete** for CI package generation and artifact validation | Latest Windows workflow built both packages; downloaded artifact contains only Setup, Finder ZIP and checksum file; both package hashes match the checksum file. Physical clean-machine install/launch remains open. |
| Installer fresh install, same-AppId reinstall, legacy Finder cleanup, startup/shortcut checks, data preservation and mutex guard | **Needs manual validation** | Windows-hosted smoke test passed, including the mutex-holder guard. It does not exercise the actual tray process or a physical Windows 11 machine. |
| Silent update shutdown/restart, interrupted-install recovery and rollback | **Partially complete** | Installer source has Restart Manager settings and an explicit `/UPDATE` relaunch path with static checks. The CI smoke test deliberately does not run `/UPDATE`; real update/rollback behaviour remains unverified. |
| Preview/stable manifest candidate generation and validation | **Complete** for candidate generation and automated tests | CI tests real Setup bytes in the Windows package workflow and synthetic byte fixtures in Node regression tests. No actual public release has been used to validate the publication API path end-to-end. |
| Actual publication and public update-feed verification | **Blocked** pending owner-approved release and release gates | Release workflow has not been run. Stable/preview feed templates remain unpublished with empty URL/hash/date. |
| Final sound/icon, provenance and brand consistency | **Blocked** pending owner-supplied final assets | Existing assets remain provisional; no substitute assets were invented. |
| Final security/runtime claims in public documentation | **Blocked** on Developers 1 and 2 handoff | Dashboard currently has no per-controller authentication or host-approved pairing. Runtime/audio/trigger behaviour also requires Developer 1's evidence. |
| Manual site/browser review, physical Windows 11, Finder and second-device validation, Defender/SmartScreen review | **Needs manual validation** | These checks cannot be established by source inspection or hosted CI. |
| GitHub Pages deployment/configuration and eventual live download-link verification | **Needs manual validation** | Workflow validates the site before deployment, but Pages configuration/deployment and links to a real approved release have not been verified here. |

**Most important unfinished items:** physical Windows 11 install/upgrade/update/uninstall tests; actual Finder launch and second-device discovery; manual desktop/mobile browser review; final supplied assets; Pages configuration; and coordination with Developers 1 and 2 on runtime/security claims.

## D. Testing and verification

**Latest full-head evidence:** commit `f312f3d6e41916b71e89a409c5eb5f709769433e`.

- [Linux CI run 47784324603](https://github.com/blobbyofficial/fartclock/actions/runs/47784324603) — passed. The `test` job completed successfully, including website validation, release-loader tests, manifest tests, workflow gate/pinning checks, Go tests, static analysis and Windows x64 compile/vet checks.
- [Windows package run 47784324585](https://github.com/blobbyofficial/fartclock/actions/runs/47784324585) — passed. Steps confirmed successful: website/release checks; asset validation; Go tests and Windows-aware vet; host and Finder builds; Inno Setup install and compilation; installer source/input validation; lifecycle smoke test; package/checksum validation; preview candidate creation/validation; artifact upload.
- The Windows job log explicitly reports: `Uninstall guard passed: installation and startup registration survived while FartClock.SingleInstance was held.` It then reports the full installer lifecycle smoke test passed.
- Downloaded Windows artifact [16042413833](https://github.com/blobbyofficial/fartclock/actions/runs/47784324585). Outer SHA-256 `b2e8dabdd9b34585c82b44c423dcfcd2751d1c4a6167ca2622812d3a6249ec28` matched GitHub's artifact digest. It contains exactly `FartClock-Setup.exe`, `FartClock-Finder.zip` and `SHA256SUMS.txt`. Setup SHA-256 `d7e4ce80840ba7d825ffa60c9874a2ea593b113ff9b15e7955714ed35cc03cac` and Finder ZIP SHA-256 `c93ef348e32d2b571171dfaaca252a5dd52e83657f37fb4f33c4ef39ea81605d` match the checksum file. Finder ZIP contains exactly `assets/icon.ico`, `FartClock-Finder.exe` and `VERSION.txt`.
- The workflow executes the following relevant commands (all passed in the run): `node scripts/check-website.mjs`; `node --test scripts/test-site-release-loader.mjs`; `node --test scripts/test-release-manifest.cjs`; `node scripts/check-release-workflow.mjs`; `./scripts/check-assets.ps1`; `go test ./...`; `go vet -unsafeptr=false ./...`; Windows `go build` for both applications; Inno Setup compilation; `./scripts/check-installer.ps1`; `./scripts/test-installer-smoke.ps1`; and `./scripts/check-release-packages.ps1`.
- An earlier intermediate CI run failed on a test fixture that incorrectly used a stable version for a preview manifest; the fixture was corrected to a prerelease version. The current full-head Linux and Windows runs above pass.

**Not tested:** actual Windows 11 standard-user clean install; upgrade from a genuine previous release; live tray process shutdown/restart during update; uninstall while the actual tray app is running; interrupted install/rollback; real Finder launch/discovery on another device; real-world Wi-Fi/Ethernet/mDNS behaviour; desktop/mobile browser visual and accessibility review; GitHub Pages deployment; publication workflow against a real approved release; Defender/SmartScreen reputation; signed binaries; and final asset playback/rendering.

## E. Problems and risks

- **Critical project dependency:** the dashboard still lacks host-approved pairing, per-controller authentication and immediate revocation. Local-subnet restrictions do not provide controller authorization. Do not expose the dashboard beyond a trusted private network. Developer 2 owns this.
- **Runtime dependency:** Windows audio, scheduler, tray and trigger behaviour remain subject to Developer 1's implementation and physical validation. Website copy must not promise unverified runtime behaviour.
- **Installer evidence boundary:** the mutex test uses a helper process holding the correct named mutex. It is meaningful automated evidence of the guard, but it is not equivalent to a live tray process on a physical Windows installation.
- **Update path risk:** source configures Restart Manager and an `/UPDATE`-only relaunch, but the smoke test intentionally avoids launching the host and does not prove a full update/rollback cycle.
- **Release workflow gap:** post-publication GitHub API verification and manifest promotion are statically checked but have not run against a real approved release. This is intentionally untested because no release is approved.
- **Unsigned/provisional assets:** development binaries are unsigned; Defender/SmartScreen reputation is unknown. The sound/icon are provisional and require owner-supplied replacements, provenance and consistency checks.
- **Website deployment:** authored responsive styles and structural tests do not establish visual quality or accessibility on actual browsers/devices. Pages configuration has not been verified.
- **Scope/coordination:** the branch is 146 commits ahead of main, so central review should inspect the PR diff and integration history carefully. The current PR is mergeable according to GitHub, but that is not a release-readiness assessment.

## F. Recommended next steps

1. **Run the physical Windows 11 validation matrix** as a standard user: fresh install, upgrade from an actual previous build, silent update/restart, live-tray uninstall refusal, interrupted-install recovery, ordinary uninstall and user-data preservation. This closes the largest installer evidence gap.
2. **Verify Finder and website manually**: launch Finder from the extracted ZIP on a clean second Windows device, test discovery on ordinary Wi-Fi/Ethernet, and review desktop/mobile layout, keyboard navigation and actual link states in browsers.
3. **Coordinate release copy and claims with Developers 1 and 2** after their runtime and pairing/authentication designs are implemented and tested. Keep current security warnings until then.
4. **Obtain and validate the final creator-supplied sound and icon**, including rights/provenance, WAV playback, ICO/SVG/favicon/installer consistency and high-DPI rendering.
5. **Verify GitHub Pages configuration and complete a release rehearsal without publishing**, then only after all project gates and owner approval validate the real release assets/feed and Defender/SmartScreen status.

## G. Overall assessment

The Developer 3 workstream has a substantial, CI-validated website, split-package, installer-source and release-engineering implementation. The latest Linux and Windows workflows pass, and the Windows artifact and package checksums were independently inspected. The automated installer smoke test now covers the single-instance uninstall guard as well as fresh install, reinstall, legacy cleanup and user-data preservation.

This workstream is **not complete for release**. Physical Windows 11 and second-device testing, manual browser review, Pages verification, final supplied assets, and Developer 1/2 security/runtime handoffs remain. The actual release workflow has not been exercised against a real release, and no public release has been created. The PR should be treated as an implementation proposal awaiting review and manual validation, not as approval to publish.


## H. Next development round — real-browser website regression coverage (10 December 2026)

The new assignment in `docs/NEXT-DEVELOPMENT-ROUND.md` is implemented on this branch. The browser automation does not replace the existing Node mocked-DOM release-loader tests; both run in CI.

- Added `scripts/website-browser/package.json` with an exact `playwright@1.56.1` dependency and `scripts/website-browser/test.mjs`, which serves the static `docs/` site locally and intercepts the GitHub Releases API with deterministic fixtures.
- Pinned the Linux CI job to Ubuntu 24.04 because the first attempted Playwright 1.56.1 browser install on the moving `ubuntu-latest` image resolved to Ubuntu 26.04, which that Playwright version does not support. CI installs the matching Chromium build through Playwright.
- Chromium tests cover no releases, complete preview, complete stable, incomplete newest release with an older complete release available (no fallback), untrusted host, malformed asset URL and mocked HTTP 503. They verify exact Setup/Finder ZIP/checksum URLs and labels, release status/version copy, FAQ/footer/SEO metadata, package-size metadata and fail-closed disabled-link semantics.
- Responsive browser checks run at 320, 390, 768 and 1280 CSS pixels, confirm both role cards remain visible and usable, verify expected one-/two-column layout and assert there is no horizontal page/body overflow.
- Keyboard checks verify the skip link is first, the home link and primary navigation are reachable, focused skip-link styling is visible and unavailable downloads are not navigable links. The suite fails on uncaught page exceptions and unexpected browser console errors, including CSP violations; it allows only the resource error expected from its deliberately mocked HTTP 503 response.
- Updated `docs/CHAT-3-RELEASE-WEBSITE-CHECKLIST.md` with the exact scope, local run commands and remaining manual checks.

**Latest full verification for this round:** commit `313d0dde14080e018c74e03f05e6d01bd31c0775`.

- [Linux CI run 48621334619](https://github.com/blobbyofficial/fartclock/actions/runs/48621334619) — passed. The pre-existing release-loader suite passed (11 tests); the Chromium suite passed (7 top-level tests, including all release-state, viewport and keyboard scenarios); the workflow continued through manifest tests, `go test ./...`, `go vet ./...`, Windows x64 builds and Windows-target `go vet -unsafeptr=false ./...`.
- [Windows package run 48621335246](https://github.com/blobbyofficial/fartclock/actions/runs/48621335246) — passed. Website/release checks, bundled asset checks, Windows tests and vet, host/Finder builds, Inno Setup compilation, installer source validation, lifecycle smoke test, package/checksum validation and artifact upload completed successfully.

This evidence is from a real Chromium process in GitHub Actions using a local static-site server and mocked release API. It is **not** a manual visual or assistive-technology review on a user's desktop/mobile browser. The following remain open: manual desktop/mobile review; actual GitHub Pages configuration/deployment; clean physical Windows 11 installer/update/uninstall and Finder tests; real second-device/network tests; final creator-supplied assets and provenance; Defender/SmartScreen and code-signing review; Developer 1/2 runtime and security handoffs. No release, Pages deployment or merge was performed.


## I. Next-round assignment acceptance and current progress — 10 December 2026

Reviewed the current `main` assignment in `docs/NEXT-DEVELOPMENT-ROUND.md` and mapped every Developer 3 requirement to the implementation already present on this branch. No duplicate website/release-loader fix was made; the old FAQ/metadata/footer finding remains fixed and its review thread is resolved/outdated.

The assignment acceptance points are all implemented:

1. Confirmed the stale release-copy fix remains covered by the release-loader tests.
2. Added a pinned Playwright 1.56.1 Chromium harness and pinned the Linux runner to Ubuntu 24.04 for deterministic browser installation.
3. Runs the actual static site from a local server and intercepts the GitHub Releases API with deterministic test data.
4. Tests no release, complete preview, complete stable, incomplete latest release without fallback, malformed/untrusted URLs and API failure.
5. Tests 320, 390, 768 and 1280 CSS-pixel viewports, horizontal overflow and Victim/Villain card layout.
6. Tests skip-link and navigation order, visible focus, disabled download semantics, uncaught page errors and unexpected console/CSP errors.
7. Retains the original Node release-loader suite and runs the browser suite in CI.
8. Leaves release/security claims conservative; no release or deployment was run.
9. Updates this checklist and preserves the outstanding physical/owner gates.

The current PR head is `bada906431054dd9e4bee8983d22fa10a79c00c6`. The exact-head CI run [48621893232](https://github.com/blobbyofficial/fartclock/actions/runs/48621893232) and Windows package run [48621893107](https://github.com/blobbyofficial/fartclock/actions/runs/48621893107) both passed.

**Estimated Developer 3 engineering completion: 85%.** This is a workstream estimate, not a project release-readiness score. The remaining work is primarily real-device/owner/cross-developer validation: physical Windows 11 installer/update/uninstall and Finder tests; manual visual and assistive-technology review; GitHub Pages configuration; final supplied assets and provenance; Defender/SmartScreen and code-signing review; real approved-release/feed verification; and runtime/security handoffs from Developers 1 and 2. The checklist's unchecked items remain open rather than being marked complete on the strength of mock data or hosted CI.

The assignment brief is now copied into this branch at `docs/NEXT-DEVELOPMENT-ROUND.md` so the PR contains the exact task being accepted. No release, deployment or merge was performed.

## J. Replacement-chat independent audit — 10 December 2026

The replacement chat independently rechecked the repository, PR #4, the latest `main` branch, PR #7 and the actual Developer 3 implementation rather than carrying forward the earlier 85% estimate.

### Repository and integration state

- PR #4 remains open and unmerged. Its branch was at `9ba11e37fb3209b86e2947aa325e37b2b4d76c2e` at the start of this audit; the branch was 154 commits ahead of `main` and one commit behind it. The latest main commit adds next-round links to README and the multi-chat plan. Safe integration with latest main is still required.
- PR #7 remains open and unmerged. Its host-only alpha scope changes are consistent with the owner's explicit replacement-chat instructions and have been applied to Developer 3's public-facing copy and release documentation.
- Exact-head CI and Windows package workflows passed on the handoff head `9ba11e37fb3209b86e2947aa325e37b2b4d76c2e`: CI run `48633018597` and Windows package run `48633018518`. These results do not cover subsequent replacement-chat commits.

### Code audit findings

- Reviewed the website release loader: downloads are disabled on no-release/API-failure/incomplete-release states; an incomplete latest non-draft release does not fall back to an older release; asset URLs are constrained to HTTPS `github.com` paths for this repository, tag and exact filename.
- Reviewed release manifest validation and tests: version/channel checks, repository-bound installer URL, exact installer-byte SHA-256, unpublished candidate state and canonical publication timestamp validation are present.
- Reviewed release workflow gates and static checks: manual confirmation, Windows validation acknowledgement, default-branch guard, narrow write permission and release/tag/asset verification are present. The real post-publication API path remains unverified because no release is approved.
- Reviewed Inno Setup source and its Windows smoke test: host-only package inputs, legacy Finder cleanup, per-user startup, update-only relaunch and a named-mutex uninstall guard are present. Hosted smoke tests do not prove live tray shutdown/update behaviour or a physical Windows 11 install.
- No source-level defect was established in these reviewed paths during this pass. The material issue found was documentation/product-scope drift: the site and README described remote dashboard access and pairing as an alpha blocker even though the owner's latest decision defers remote control and requires a host-only alpha.

### Implemented in the replacement chat

- Updated README and SECURITY.md to distinguish the current unauthenticated development build from the intended host-only alpha.
- Updated public website role/how-it-works/safety/FAQ copy and all dynamic release-state descriptions: Finder is discovery-only, remote dashboard control is unavailable in the first alpha, and current development builds remain unsafe for untrusted networks.
- Strengthened `scripts/check-website.mjs` so the host-only alpha boundary and fail-closed requirement are checked automatically and stale pairing-as-alpha-blocker wording is rejected.
- Updated the project readiness, release and development-status documents to use the host-only alpha gates and explicitly defer HTTPS, pairing, remote API control and mobile-controller QA.
- Updated the Developer 3 checklist to distinguish the required first-alpha fail-closed verification from future remote-control work.

The first implementation commit was `5f559ede2d59daef6073d301bf4cd6a392bcb4cf`; it updates README, SECURITY, the website HTML/JS and the website checker. The documentation reconciliation is included in the current commit. Do not treat the changes as tested until exact-head CI completes.

### Recalculated progress

**Developer 3 engineering completion remains provisionally 75% pending successful CI on the replacement-chat changes.** The earlier 85% was too optimistic because it treated external/manual validation and the outdated host/remote-control scope as if they were already resolved. The following remain open: physical Windows 11 install/upgrade/update/uninstall; Finder launch and second-machine discovery; manual visual/accessibility review; Pages configuration/deployment; final creator-supplied assets and provenance; signing and Defender/SmartScreen review; real approved-release/feed verification; integrated remote-control fail-closed evidence from the runtime/security workstream; and safe integration with latest main.


### Additional installer-test audit fix — 10 December 2026

The smoke-test cleanup previously removed empty `%APPDATA%\\FartClock` and `sounds` directories without recording whether they pre-dated the test. This was a genuine isolation flaw: a developer or non-clean runner with an existing empty FartClock data directory could lose that directory. The test now records pre-existing directory state and removes only empty directories created by the test. `scripts/check-release-workflow.mjs` asserts both the pre-existence checks and guarded cleanup conditions. This is a source/test improvement, not physical installer validation.


## K. Release publication verification made independently testable — 10 December 2026

The handoff asked whether the release workflow's post-publication API path could be tested safely without creating a real release. It could, so I implemented that improvement rather than leaving it as a recommendation.

- Added `scripts/release-publication.cjs` with a pure `finalizePublishedManifest` function. It validates the retrieved GitHub release's tag, draft/prerelease state and publication timestamp; requires exactly Setup.exe, Finder.zip and SHA256SUMS.txt; checks every asset is uploaded with the expected repository/tag URL and exact built size; checks the unpublished manifest candidate and exact installer hash; then returns a separately validated published manifest.
- Refactored `.github/workflows/release.yml` to call the helper after `getReleaseByTag` and before writing the updater manifest. No release workflow was run.
- Added mocked Node tests for successful preview/stable finalization, canonical timestamp normalization, malformed metadata, missing/extra/duplicate assets, bad asset state/URL/size and manifest/hash mismatches. These are included in the existing `node --test scripts/test-release-manifest.cjs` path used by CI, Windows packaging, Pages validation and the manual release workflow.
- Updated `scripts/check-release-workflow.mjs` to verify that the production workflow uses the independently tested helper and that the helper's key release/asset invariants have regression coverage.

Current code commit for this work is `ff56a4ee78fadbcd33bc72567e70ff5e3cc26e9a`, with a follow-up static-checker correction at `41236febb1b88e4616229588fbf2bac18add2e6a`. A same-tree commit was then used to prompt a fresh validation cycle; no new workflow results were yet associated with the current code at the time of this report update. Treat the publication verifier as implemented but unvalidated until exact-head CI and Windows package runs complete.


### Publication-verifier test correction — 10 December 2026

The first exact integrated run of the new publication-verifier tests failed in one negative test. The production verifier correctly compared the supplied installer digest, but the test fixture ignored its `installerSha256` override, so the mismatch case accidentally passed the original matching digest. This was a test-fixture defect, not a production validation bypass. The fixture now applies `installerSha256` and `assetSizes` overrides (`055b9cd97dc5211f412cd2e1855da7b1bedbd96e`). Exact-head CI and Windows package validation must be rerun before this work is counted as complete.


## M. Pages deployment failure audit and safety correction — 10 December 2026

After the owner merged PR #4, the repository's existing Pages workflow ran automatically on the resulting docs push. The workflow's configuration and site-validation steps passed, but the deploy step failed with: `Multiple artifacts named "github-pages" were unexpectedly found for this workflow run. Artifact count is 2.` Attempt 1 uploaded its artifact but the deploy API returned zero visible artifacts immediately afterward; attempt 2 uploaded another artifact, after which the deploy API saw two artifacts with the same default name and refused to choose between them.

This exposed a genuine workflow robustness and approval-policy problem. The Pages workflow also had a `push` trigger for `docs/**`, which could deploy the website without the explicit owner approval required by the Developer 3 assignment. I am fixing both within release engineering: Pages is now manual-dispatch only. The Pages workflow uses the same `fartclock-pages-${{ github.run_id }}-${{ github.run_attempt }}` name for upload and deploy, and the manually approved release workflow uses its own matching `fartclock-release-pages-${{ github.run_id }}-${{ github.run_attempt }}` name. Both workflows wait for the exact artifact to become visible through the Actions API before invoking deploy-pages, preventing the first-attempt artifact-indexing race. `scripts/check-release-workflow.mjs` now asserts the manual-only trigger and matching per-attempt artifact name. The setup/release docs explain the approval requirement and retry behaviour.

The failed automatic deployment was not manually initiated by Developer 3. No additional Pages deployment has been run. The fix must be verified by static/CI tests; a real Pages deployment remains an owner-approved action.


## L. Verified PR #4 merge, exact package checks and progress recalculation — 10 December 2026

### Integration state

- The owner merged PR #4 on 10 December at 20:13:48 UTC. The squash merge commit is `97269522d37b96c4d2723850ecaa300bc3ce9846`. Developer 3 did not merge the PR.
- PR #4 contained the host-only alpha copy, the release publication verifier and mocked tests, installer smoke-test cleanup fix, website copy tests, and latest-main integration as of code head `4d4311723e3472df0f415f0f32c0019c880d4c1c`.
- Main subsequently advanced to `a83f8430c02cfca669c1ce9fa316d565e29a30a6`. The follow-up work is isolated on `work/chat-3-release-hardening-followup`, based on that latest main commit. PR #7 remains open and unmerged.

### Exact-head verification

The publication-verifier fixture correction was tested on code head `055b9cd97dc5211f412cd2e1855da7b1bedbd96e`:

- Linux CI [run 48636961243](https://github.com/blobbyofficial/fartclock/actions/runs/48636961243) — **success**. This includes website static checks, release-loader tests, real Chromium website regression tests, the release workflow checker, mocked manifest/publication-verifier tests, Go tests, vet and Windows cross-compilation.
- Windows package workflow [run 48636961090](https://github.com/blobbyofficial/fartclock/actions/runs/48636961090) — **success**. This includes Windows-aware Go tests/vet, host and Finder builds, Inno Setup compilation, installer input validation, installer lifecycle smoke test, package ZIP/checksum validation and artifact upload.
- Artifact ID `16450854101` (`FartClock-Windows-x64`) was downloaded and inspected. Its SHA-256 `41da89d4c5c5b8c9349ab10d89e9c0da7991fe23b03e232feb440d3e71e32a42` matched GitHub's artifact digest. It contained exactly Setup.exe, Finder.zip and SHA256SUMS.txt. The inner Finder ZIP contained only `assets/icon.ico`, `FartClock-Finder.exe` and `VERSION.txt` (`0.0.0-dev`). The Setup and Finder ZIP hashes matched both entries in SHA256SUMS.txt byte-for-byte.
- These are hosted-runner and artifact checks, not a physical Windows 11 installation or real second-device discovery test.

### Progress percentage update

Developer 3 engineering completion: **80%** (up from the independently reassessed 75%). The increase is supported by concrete, committed and CI-verified work: host-only alpha copy and documentation reconciliation; automated coverage for dynamic release-state copy; installer smoke-test cleanup that preserves pre-existing user-data directories; an independently testable post-publication release verifier with mocked preview/stable and failure cases; successful Linux and Windows workflows; and direct inspection of the produced package artifact and checksums.

This is Developer 3 workstream completion only. It is not project-wide release readiness. The remaining 20% is dominated by evidence and release gates that cannot be honestly simulated: physical Windows 11 install/upgrade/update/uninstall and live-tray checks; real Finder launch and second-Windows-device discovery; manual website/accessibility review; GitHub Pages configuration and owner-approved deployment verification; final creator-supplied sound/icon assets and provenance; code signing and Defender/SmartScreen review; and integrated proof that the host-only runtime disables remote control and fails closed.


## N. Follow-up workflow validation — 10 December 2026

- Linux CI [run 48638379319](https://github.com/blobbyofficial/fartclock/actions/runs/48638379319) passed on the follow-up branch head `2067225291d7c8d34695444903370bfec09fcde0`. It ran the extended workflow checker, including the manual-only Pages trigger and the matching run-attempt-specific upload/deploy artifact names, plus website, Chromium, manifest and Go checks.
- Windows package workflow [run 48638379290](https://github.com/blobbyofficial/fartclock/actions/runs/48638379290) passed on the same head, including website/release validation, Windows-aware Go checks, build, Inno Setup compilation, installer smoke test and package validation.
- After those exact-head runs, the manually approved release workflow was also updated to use a matching per-attempt artifact name (`20d3fbe3bd40c8db7adac80f7fa0b3b9e5b587a9`). That change still needs a fresh exact-head CI run; the two successful runs above do not cover that later release.yml change.
- PR #9 is open and unmerged. No Pages deployment or release was triggered by Developer 3.


## P. Automatic Pages deployment confirmed — 10 December 2026

The follow-up audit of main-branch Actions history found a second Pages run after the PR #4 merge:

- Run `48637475044` on merge commit `97269522d37b96c4d2723850ecaa300bc3ce9846` failed on both attempts. Attempt 1 uploaded an artifact but deploy-pages immediately saw zero artifacts; attempt 2 then saw two default-named artifacts and failed as ambiguous.
- Owner documentation commit `a83f8430c02cfca669c1ce9fa316d565e29a30a6` triggered Pages run [48637686681](https://github.com/blobbyofficial/fartclock/actions/runs/48637686681), which completed successfully. It was triggered automatically by the existing `push` path filter; no manual workflow dispatch was used.
- Developer 3 did not initiate either deployment. The successful run means the current Pages site was deployed automatically, contrary to the explicit-approval policy. No rollback or additional deployment was attempted. PR #9 removes the push trigger and adds run-attempt artifact names plus an API-visibility wait to both Pages deployment paths.

The owner should decide whether the already deployed site remains live. Future deployment must be explicitly owner-approved and manually dispatched.


## Q. PR #9 validation complete — 10 December 2026

The final PR #9 code head `a611856a577650b124b14279c2668b33f7ae153d` passed both required workflows:

- Linux CI [run 48639716660](https://github.com/blobbyofficial/fartclock/actions/runs/48639716660) — **success**. The release workflow checker validates manual-only Pages dispatch, matching run-attempt artifact names in both Pages deployment paths, exact name occurrence counts, no default artifact names on upload steps, and the post-upload Actions API visibility wait.
- Windows package CI [run 48639716668](https://github.com/blobbyofficial/fartclock/actions/runs/48639716668) — **success**, including the same static checks, Node tests, Windows Go tests/vet, builds, Inno Setup compile, installer smoke test and package validation.
- A documentation-only commit follows the tested code head. PR #9 remains open and unmerged. No Pages workflow was manually dispatched by Developer 3.


## R. Owner environment approval remains an external gate — 10 December 2026

PR #9 removes automatic deployment and makes the workflows manual-dispatch only. That is necessary but not sufficient to guarantee owner-only approval if other maintainers can dispatch workflows. The `github-pages` deployment environment should also require the repository owner as a reviewer (with self-review prevention enabled where available). This is a repository setting, not a workflow-file setting; it cannot be verified or changed through the available repository file operations. The owner must confirm the environment protection rule before any future deployment. No Pages deployment was initiated while recording this requirement.


## S. Reduced-motion accessibility coverage and updated completion — 10 December 2026

Added a Playwright real-browser test that creates a Chromium context with `reducedMotion: 'reduce'` and verifies the document's computed scroll behaviour is `auto`. This exercises the existing CSS accessibility accommodation rather than merely searching for a media-query string.

Exact code head `7a9b26290de6302986eba9dbd668768591587eb7` passed:

- Linux CI [run 48640560392](https://github.com/blobbyofficial/fartclock/actions/runs/48640560392) — **success**, including Chromium release-state, responsive, keyboard and reduced-motion tests plus release workflow checks.
- Windows package CI [run 48640560725](https://github.com/blobbyofficial/fartclock/actions/runs/48640560725) — **success**, including Windows build, Inno Setup compilation, installer lifecycle smoke test and package validation.

Developer 3 engineering completion is now **82%**, up from 80%. This increase reflects the tested Pages deployment safety fix and the added real-browser reduced-motion regression. It does not count the automatic Pages deployment as approved or the manual review/device gates as complete.

The remaining 18% is primarily: owner confirmation of the already deployed site and `github-pages` environment reviewer protection; physical Windows 11 install/upgrade/update/uninstall; second-device Finder discovery-only testing; manual visual/assistive-technology review; final creator assets and provenance; code signing and Defender/SmartScreen; and integrated runtime evidence that remote control is disabled and fails closed in the host-only alpha. PR #9 remains open and unmerged.


## T. Final branch integration closeout — 11 December 2026

PR #9 is now merged into `main` with its history preserved. Final refreshed head: `bfc3224b112c7428ed1db337b1b3f17f13c55282`. Merge commit: `ce1b83a60c52c1abc0e91f9bff75b5e1bcbcfaf2`.

The merged change includes the retry-safe Pages artifact naming and manual-only Pages deployment trigger, release workflow hardening, browser tests and the latest Developer 3 README/checklist/status/progress updates. The two additional documentation commits made on the older `work/chat-3-release-website` branch after PR #4 were reconciled into the later PR #9 documentation; no unique Developer 3 progress from that branch is being discarded.

Exact refreshed PR #9 head verification:
- [CI run 48892279692](https://github.com/blobbyofficial/fartclock/actions/runs/48892279692) — **success**.
- [Windows package run 48892279721](https://github.com/blobbyofficial/fartclock/actions/runs/48892279721) — **success**.

No production release was published and no Pages deployment was manually dispatched as part of this integration. The `github-pages` environment's required-reviewer protection is still a repository setting that must be checked by the owner before any future deployment. Physical Windows installer/update/uninstall checks, second-device discovery-only tests, final creator assets and signing/Defender review remain release gates. The earlier statement in section S that PR #9 remained open is a correct timestamped status from 10 December and is superseded by this 11 December closeout.
