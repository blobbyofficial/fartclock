# Developer 3 — Website, installer & release engineering checklist

**Owner:** Chat 3  
**Current follow-up branch:** `work/chat-3-release-hardening-followup` (PR #9)  
**Original branch:** `work/chat-3-release-website` (PR #4, merged by the owner)  
**Checklist status:** In progress — implementation and package CI passed; Pages workflow retry/approval hardening is in PR #9; physical Windows, manual browser and accessibility verification remain  
**Primary scope:** `.github/workflows/`, `docs/`, `installer/`, `scripts/`, `assets/`, root `README.md` and `SECURITY.md`.

Read **docs/MULTI-CHAT-DEVELOPMENT-PLAN.md**, **docs/PROJECT-READINESS-CHECKLIST.md**, **docs/DEVELOPMENT-STATUS.md** and **docs/RELEASE-CHECKLIST.md** before starting.



## Progress on this branch — 6 December 2026

The first implementation pass is on `work/chat-3-release-website`. The public site now presents separate Victim (host) and Villain (Finder) roles, explains the host-only alpha boundary, discovery-only Finder and the current development-build security limitation, and keeps all downloads disabled unless an official non-draft release contains the expected Setup, Finder ZIP and checksum assets. The Inno Setup package is host-only. CI builds the Finder ZIP separately and validates its contents and SHA-256 checksums. Linux CI and the Windows-native package workflow both passed on PR #4 (commit `925aa6c736ee20bc260353609e6b9d36d087175f`). The manual release gate has been retained; no release has been created.

Automated website checks and release-loader regression tests have been added and wired into CI, Windows package validation, Pages validation and the manual release workflow. These checks do not replace browser-based visual testing or clean-machine Windows installation tests. The final supplied sound and icon are still required, and the remote pairing and controller authentication are deferred; the first-alpha release gate is proving that remote control is disabled and fails closed.

## Continuation — 7 December 2026

PR #4 has been extended beyond the initial website/package pass. The release loader now updates the hero status, FAQ, footer and SEO/social descriptions together, so live download links cannot coexist with stale “no release” copy. Its tests cover no release, complete preview and stable releases, incomplete latest releases (without falling back to older assets), drafts, wrong repository/tag URLs, decorated URLs and API failures.

Release engineering has been hardened: third-party GitHub Actions are pinned to immutable commit SHAs; the publishing workflow grants write access only to its release job, Pages permissions only to its deployment job, and rejects dispatches from non-default branches. Windows PowerShell steps now check native command exit codes instead of allowing a subsequent command to hide failures. The Finder ZIP contains a release-matched `VERSION.txt`.

On commit `4c5a0180766e55a84f50c1c12c7699e0730619f7`, Linux CI and the Windows-native packaging workflow both passed. The Windows artifact (`FartClock-Windows-x64`, run `47768972582`) was downloaded and inspected: it contains only Setup.exe, Finder.zip and SHA256SUMS.txt; the artifact SHA-256 matched GitHub's reported digest, both package hashes matched the checksum file, and Finder.zip contained exactly `FartClock-Finder.exe`, `assets/icon.ico` and `VERSION.txt`. This is CI artifact validation, not a clean-machine install test. No public release was created.

The existing P2 review finding about stale FAQ/metadata/footer release copy was fixed and its review thread resolved. The final supplied sound and icon remain an owner-supplied blocker, and Developer 2's pairing/authentication work remains a project-wide alpha blocker.

### Preview manifest candidate validation — 7 December 2026

A safe, package-only preview candidate path is now part of the Windows package workflow. The shared `scripts/release-manifest.cjs` helper derives the manifest SHA-256 from the exact Setup.exe bytes and validates the semantic version/channel pairing, repository-bound HTTPS release URL, lowercase SHA-256, non-empty notes and canonical ISO publication timestamp. Node regression tests cover valid preview and stable candidates plus malformed versions, numeric prerelease leading zeroes, bad channels, empty packages, repository spoofing, altered URLs/digests/timestamps and unpublished-manifest rejection.

Windows package run `47779204217` completed successfully on commit `46e5ab39b56b928fe01620c5b26005b1565c8d54`. Its log confirms that the actual CI-built Setup.exe was used to create and validate a `0.0.0-dev` preview candidate. This path does not create a tag, GitHub release, updater-feed commit or Pages deployment. The actual release workflow now reuses the generated candidate and, after GitHub release upload, verifies the published tag/channel, exactly three uploaded assets, their exact download URLs and file sizes before committing the manifest. The post-publication API verification will only execute during a future owner-approved release; no release has been created.

### Previous CI/artifact snapshot — 7 December 2026

On PR head `ce6bf193c0295e3f9f41cab70cdd63aa872a1cc0`, Linux CI run `47772904955` and Windows-native package run `47772904957` both completed successfully. The Windows run included the two-pass installer lifecycle smoke test: fresh install, default Start Menu shortcut and HKCU Run registration, second installation over the same AppId/directory, removal of seeded legacy Finder executable/shortcut, silent uninstall, removal of the startup value, and preservation of settings/sounds sentinel files. The smoke test does not simulate the live tray process during uninstall; that remains a physical Windows check.

The artifact from that exact successful Windows run (`FartClock-Windows-x64`, artifact ID `16039565639`) was downloaded and inspected. Its SHA-256 `d736feac61ac9cadd85efd5af0dc994a612c7c0c8ed0459157ea3f896cdebef9` matched GitHub's artifact digest. It contained exactly `FartClock-Setup.exe`, `FartClock-Finder.zip` and `SHA256SUMS.txt`. Package SHA-256 values `71e2e6fd915a206ce43ab9faa9e187f71ea82e85337a7a05838ba2f8de5a8d46` (Setup.exe) and `429878fd53a6a3edae299c06d933eb8e8fb0a168bff5d892c03e1603e4fe6593` (Finder.zip) both matched the checksum file; Finder.zip contained exactly `FartClock-Finder.exe`, `assets/icon.ico` and `VERSION.txt` (version `0.0.0-dev`). No public release was created.

## 1. Audit the current public-facing experience

- [x] Inspect the existing GitHub Pages site in **docs/index.html**, **docs/site.css** and **docs/site.js**.
- [x] Inspect the current release manifests under **docs/updates/**.
- [x] Inspect the current Inno Setup definition and Windows build workflow.
- [x] Confirm which files are actual release assets and which are development-only workflow artifacts.
- [x] Confirm that the site currently has no published application alpha to download (the public releases API returned no releases).
- [x] Identify and correct stale download copy, package claims and release-link fallback behaviour; automated checks now guard the no-release state.
- [x] Do not enable or invent download links before the corresponding release assets exist.

## 2. Website — Victim or Villain?

The intended FartClock product framing is two distinct roles. The language can be funny, but the download information must remain clear and honest.

- [x] Make the main landing page clearly explain **“Are you the victim or the villain?”**
- [x] Present two distinct, equally understandable choices:
  - [x] **Victim — FartClock Setup:** installs the Windows tray host and local dashboard.
  - [x] **Villain — FartClock Finder:** discovers a FartClock host and opens its dashboard.
- [x] Explain in plain language that Finder discovery is not authentication or approval; host-approved pairing is still a release blocker.
- [x] Explain Windows compatibility and local-network ports/requirements.
- [x] Keep the design clean, readable, fast and mobile friendly in the authored responsive stylesheet; manual device review remains open below.
- [x] Avoid unnecessary animation, fake buttons, clutter and claims unsupported by the actual implementation.
- [x] Show a release channel/version and package file sizes only when returned by the official release API; Windows target is described from the installer definition.
- [x] Show an explicit “No public alpha available yet” state until the owner approves an actual release.
- [x] Add concise How it Works, FAQ, privacy/security, support and release-notes content.
- [x] Add keyboard skip navigation, meaningful link text, visible focus styles, semantic sections and high-contrast text; manual accessibility review remains open.
- [x] Add/check page title, description, Open Graph metadata, canonical URL and favicon.
- [x] Exercise public website links, release states and layout in real Chromium at 320 px, 390 px, tablet and desktop widths; automated browser coverage is in CI. Separate manual visual and assistive-technology review remains open below.
- [x] Ensure page metadata, FAQ and footer status cannot contradict live release downloads; automated tests cover no release, incomplete release, published preview, API failure and draft-only state.
- [x] Add a restrictive self-only Content Security Policy while explicitly allowing the GitHub release API; automated checks guard the required CSP directives and ensure the page does not add inline scripts or styles.
- [x] Validate local asset references, image alt attributes and browser-managed HTTP caching in website CI; the release loader no longer forces a fresh API request on every visit.

## 3. Separate Victim and Villain packages

The original installer on `main` bundled both FartClock.exe and FartClock-Finder.exe. This workstream separates the host installer and Finder package.

### Victim package — Setup.exe
- [x] Make the Victim installer install the main host app and required host assets only.
- [x] Separate Finder from the Victim installer; no Finder executable or shortcut remains in the Inno Setup script.
- [x] Keep the install per-user and avoid unnecessary administrator elevation (`PrivilegesRequired=lowest`).
- [x] Static installer validation verifies the per-user install location/privileges, AppVersion, host icon and shortcut, HKCU startup registration, upgrade arguments, legacy Finder cleanup and uninstall safeguards. A Windows-hosted CI smoke test also verifies the built installer lifecycle (fresh install, same-AppId reinstall, legacy Finder cleanup, startup/shortcut uniqueness, uninstall and user-data preservation). Physical clean-machine verification remains open below.
- [ ] Verify fresh install as a standard user on a clean physical Windows 11 x64 machine; the GitHub-hosted runner smoke test does not establish standard-user hardware validation.
- [ ] Verify upgrade from an actual previous release build on physical Windows 11 x64 hardware; CI currently tests a same-AppId reinstall/upgrade and seeded legacy Finder cleanup.
- [ ] Verify the installer closes/restarts the app safely during updates.
- [ ] Verify uninstall refusal with the actual tray app running on physical Windows 11 hardware; static installer validation confirms the Inno uninstall guard checks `FartClock.SingleInstance`.
- [x] Windows CI smoke test verifies ordinary uninstall preserves settings and sound-folder sentinel files; physical clean-machine verification remains open.
- [x] Windows CI also holds the exact `FartClock.SingleInstance` named mutex from a helper process, runs the uninstaller silently, and confirms the host executable, Start Menu shortcut and HKCU startup entry survive. It then releases the mutex and verifies normal uninstall succeeds. This is a mutex-holder simulation; the real tray process test on physical Windows 11 remains open.
- [ ] Verify interrupted installation and recovery behaviour.

### Villain package — Finder
- [x] Confirm the Finder output name and executable path against Developer 2's current repository source (`cmd/fartclock-finder`); the executable remains owned by Developer 2, and Chat 3 only packages it.
- [x] Produce a separate Finder ZIP containing the Finder executable, its icon and a `VERSION.txt` that matches the release version; clean-machine launch still needs Windows verification.
- [x] Ensure the Finder download does not require the full Victim installer (it is built as a separate ZIP artifact).
- [ ] Verify clean-machine launch and discovery.
- [x] Validate the Finder ZIP contains exactly `FartClock-Finder.exe`, `assets/icon.ico` and `VERSION.txt`; it does not include the host executable.
- [x] Generate a SHA-256 checksum for the Finder ZIP alongside Setup.exe.
- [x] Ensure the website's Villain link points at the separate Finder ZIP only; there is no raw executable fallback.

## 4. Build and CI quality

- [x] Review and update **.github/workflows/ci.yml** and **build-windows.yml** with website, package and test validation steps.
- [x] Keep Go tests, static analysis, Windows x64 executable builds and native Inno Setup packaging covered by CI.
- [x] Verify the embedded dashboard sync and asset validation script is run in the Windows package workflow; it checks canonical/embedded copies and bundled audio/icon pairs.
- [x] Make the Finder ZIP version explicit with a `VERSION.txt`; Setup uses Inno `AppVersion` from the same release version input. The Finder PE file's own Windows version-resource metadata is not changed because its source is owned by Developer 2.
- [x] Use predictable Setup, Finder ZIP and checksum filenames.
- [x] Generate SHA-256 checksums for the two actual download packages.
- [x] Download the actual Windows workflow artifact and inspect its top-level files, Finder ZIP contents/version file and SHA-256 values against the included checksum file.
- [x] Keep routine CI, Windows package building, Pages deployment and release publication separated; docs pushes deploy Pages once, while release-manifest updates deploy only through the dependent manual release workflow.
- [x] Keep CI/build workflow permissions read-only; release write access remains confined to the manually gated release workflow.
- [x] Resolve the used GitHub Actions tags to their immutable commit SHAs and pin checkout, setup-go, upload-artifact, github-script, configure-pages, upload-pages-artifact, deploy-pages and action-gh-release.
- [x] Review workflow commands for secret/environment dumps; the release token is passed only to the publishing action and no workflow step prints it or dumps the environment.
- [x] Ensure ordinary pushes and pull requests cannot publish a GitHub release or update the stable manifest; publication remains workflow_dispatch-only with explicit confirmation.

## 5. Release workflow and manifests

- [x] Review **.github/workflows/release.yml** and preserve its manual, explicit publication gate.
- [x] Verify release publication still requires explicit `PUBLISH`, `WINDOWS-TESTED`, a public repository and GitHub Pages configured for Actions.
- [x] Update the release workflow to upload Setup.exe, Finder.zip and SHA256SUMS.txt (no duplicate Finder.exe asset).
- [ ] Verify stable and preview manifests are generated from real release assets, not guessed URLs (requires an approved release; no release was published for this PR).
- [ ] Verify manifest channel, version, publication date, HTTPS URL and SHA-256 match the release exactly.
- [x] Align site package names and updater Setup asset naming; site only activates complete exact-tag release assets.
- [x] Exercise the preview-manifest candidate path without publishing: the Windows package workflow generates and validates a preview manifest from its actual CI-built Setup.exe, without creating a tag, GitHub release, updater-feed commit or Pages deployment.
- [x] Do not bypass the physical Windows acknowledgement or owner confirmation.
- [x] Do not publish any alpha or stable release unless the repository owner explicitly instructs it in that task.

## 6. Assets and brand consistency

- [x] Review the asset inventory and website favicon reference; the current sound and icon remain provisional and were not replaced.
- [x] Keep the current bundled sound and icon labelled as provisional until the creator-supplied finals are available.
- [x] Do not invent replacement “original” sound or brand assets.
- [x] Record in README and development status that creator-supplied final sound and icon assets are still required; no replacement was invented.

**Provisional asset audit (not a final sign-off):** the current ICO contains 16, 32, 48, 64, 128 and 256 px representations. The SVG favicon/dashboard variant shares its palette but has a visibly different silhouette and facial treatment, so cross-surface icon consistency remains unchecked. The current `assets/default.wav` has a PCM (format tag 1), mono, 44.1 kHz, 16-bit sample payload of about 2.15 seconds, but its file contains 3,162 trailing bytes beyond the RIFF-declared container length. No provisional asset was altered; Developer 1/owner must verify playback and the creator-supplied final sound before alpha.
- [ ] When final assets are supplied, verify the WAV format and playback, icon rendering, high-DPI quality and installer/website consistency.
- [ ] Ensure each asset's provenance and distribution rights are clear.
- [ ] Verify the app icon, Finder icon, installer icon, dashboard icon and favicon are visually consistent where appropriate.
- [ ] Run the asset-check script after replacing assets.

## 7. Documentation and public claims

- [x] Update the root README with the separate package roles, no-public-alpha state and current security limitation.
- [x] Update **docs/DEVELOPMENT-STATUS.md** to distinguish package implementation/automated checks from physical Windows validation and repository-owner actions.
- [x] Keep **docs/RELEASE-CHECKLIST.md** aligned with the longer project readiness checklist; added separate-package, version-file, checksum and workflow branch/permission gates.
- [x] Preserve **docs/PROJECT-READINESS-CHECKLIST.md** as the end-to-end release gate; it remains the controlling release blocker checklist and was not marked complete.
- [x] Update README build instructions with the Node site validation command, release-loader tests and manifest-generation tests, and retain the existing reproducible Windows build steps.
- [x] Document Victim and Villain package contents and their different purposes in the website and root README.
- [x] Document TCP 47821, UDP 47822 and mDNS UDP 5353, and clearly warn that the current dashboard is not authenticated.
- [ ] Document the host-only alpha boundary accurately; keep remote pairing/control described as deferred until HTTPS/certificate trust is delivered.
- [ ] Document Windows trigger and playback limitations only after Developer 1 confirms actual behaviour.
- [x] Update SECURITY.md to state explicitly that controller authentication and host-approved pairing are not yet implemented.
- [x] Align Setup.exe, Finder.zip, stable/preview channel and checksum naming across the site, workflows and README.
- [x] Ensure development artifacts and CI-only builds are not presented as public releases.

## 8. Final verification and alpha preparation

- [x] Run all repository CI checks and the Windows package workflow on PR #4; commit `63474de` has successful Linux CI run `47782557424` and Windows-native package run `47782557500`, including CSP/local-asset checks, browser-managed release-feed caching, preview manifest candidate validation, installer lifecycle smoke test and static validation of the suppressible uninstall warning.
- [ ] Verify the installer on a clean Windows 11 x64 machine as a standard user.
- [ ] Verify Finder separately on a clean Windows 11 x64 machine.
- [x] Verify same-AppId reinstall, legacy Finder cleanup, startup/shortcut uniqueness, uninstall cleanup and settings/sounds sentinel preservation in the Windows-hosted CI smoke test.
- [ ] Verify update shutdown/restart, uninstall refusal while the host is running, and all install/upgrade/uninstall behaviour on physical Windows 11 hardware.
- [x] Recompute Setup.exe and Finder.zip SHA-256 from the downloaded CI artifact; both values exactly match SHA256SUMS.txt. The enclosing artifact digest also matched GitHub's reported digest.
- [ ] Verify the website's Victim and Villain choices resolve to the correct, distinct assets when a release is eventually approved.
- [x] Verify the pre-release website status remains explicit and the release loader keeps all downloads disabled until a complete public release exists; covered by regression tests.
- [x] Validate both stable and preview manifest JSON schemas, channel names and unpublished empty URL/hash/date states; candidate-generation tests verify published URL/hash/version formats and tampering rejection.
- [ ] Check Windows Defender and SmartScreen results without instructing users to disable protection.
- [x] Record code-signing status accurately: current development binaries are unsigned, as stated in README/SECURITY. SmartScreen/Defender reputation review remains open.
- [x] Keep the release workflow manual and gated; no release was published from this workstream.
- [x] Update this checklist honestly and open [PR #4](https://github.com/blobbyofficial/fartclock/pull/4) against main.
- [x] Confirm the PR diff does not edit Developer 1's runtime or Developer 2's server/dashboard/Finder source paths.
- [x] Do not publish a release, create fake release assets or merge another chat's PR.



**Guardrails preserved:** this workstream has not bypassed the physical Windows acknowledgement, published a real or fake release asset, or merged another developer's PR. The manual release workflow and owner confirmation remain intact.

## Completion report required in the PR

State: site changes; Victim and Villain package contents; installer behaviour tested; workflow changes; generated artifacts and checksums; website link behaviour; documentation updated; security/runtime claims awaiting Developers 1 and 2; Windows hardware validation; whether any genuine release was created (normally no); remaining owner actions.


### Latest CI and artifact verification — 7 December 2026

On commit `63474de3e2e5d0d881562be037765ae2b1ddb464`, Linux CI run `47782557424` and Windows-native package run `47782557500` both passed. The full checks included the restrictive website CSP and local-asset validation, browser-managed release-feed caching, release-loader and manifest tests, release-workflow static gates, Go tests, Windows-aware static analysis, both Windows GUI builds, Inno Setup compilation, and the expanded installer lifecycle smoke test. That smoke test now verifies the uninstaller refuses a silent uninstall while a separate process holds the exact `FartClock.SingleInstance` named mutex, leaves the host files/shortcut/startup entry in place, then permits ordinary uninstall after the mutex is released. The Windows log explicitly reports: `Uninstall guard passed: installation and startup registration survived while FartClock.SingleInstance was held.`

The Windows artifact (`FartClock-Windows-x64`, ID `16042914446`) was downloaded and inspected. Its SHA-256 `545afe5e9cfe48ace07b0bb67a4a76fb7cca71e3e368a67b956b5906dd63981a` matched GitHub's artifact digest. It contained exactly `FartClock-Setup.exe`, `FartClock-Finder.zip` and `SHA256SUMS.txt`. Setup SHA-256 `cb22f91556f814f73a6f7f352efae79d5445aaffcefaf177534f76ff5ef924a7` and Finder ZIP SHA-256 `ff4e3821d3e3d8aa7611b73b5db3b1d830e702863cbc1da1e449d13ecdc51c79` matched the checksum file. Finder.zip contained exactly `assets/icon.ico`, `FartClock-Finder.exe` and `VERSION.txt` (`0.0.0-dev`). This is hosted-runner validation, not a live-tray/physical Windows 11 test. No public release or deployment was created.



## Next development round — real-browser website regression coverage (10 December 2026)

- [x] Keep the existing Node mocked-DOM release-loader tests; the browser suite supplements rather than replaces them.
- [x] Add a reproducible Chromium harness using the exact Playwright dependency version `1.56.1`; CI pins Ubuntu 24.04 and installs the matching Chromium build through Playwright.
- [x] Serve `docs/` locally in the browser test and intercept the GitHub Releases API so the suite never depends on a live public release.
- [x] Exercise no-release, complete preview, complete stable, incomplete-latest-with-older-complete, untrusted and malformed asset URLs, and API-failure states.
- [x] Check release link URLs/labels, disabled semantics, version/status/FAQ/footer/social metadata and package-size copy.
- [x] Check 320 px, 390 px, 768 px and 1280 px layouts for horizontal overflow, visible role cards and expected one-/two-column behaviour.
- [x] Check the skip link, keyboard tab order, visible focus outline and that unavailable downloads are not active links.
- [x] Fail on uncaught page exceptions and unexpected browser console errors, including CSP violations; allow only the expected console resource error from the mocked HTTP 503 case.
- [x] Confirm the current PR-head Linux CI run passes with the new browser suite: [CI run 48621334619](https://github.com/blobbyofficial/fartclock/actions/runs/48621334619) passed on commit `313d0dde14080e018c74e03f05e6d01bd31c0775`; [Windows package run 48621335246](https://github.com/blobbyofficial/fartclock/actions/runs/48621335246) also passed.
- [ ] Complete the separate manual desktop/mobile visual and assistive-technology review; CI layout checks do not replace human review.
- [ ] Verify real GitHub Pages configuration/deployment and eventual links to an owner-approved release.
- [ ] Keep physical Windows install/update/uninstall, Finder/network, final owner-supplied assets and Defender/SmartScreen checks outstanding.

Run locally from the repository root:

```sh
npm install --prefix scripts/website-browser --no-audit --no-fund --ignore-scripts
scripts/website-browser/node_modules/.bin/playwright install --with-deps chromium
node scripts/website-browser/test.mjs
```

The browser suite uses mocked release data only. It must not publish a release, update manifests or enable download links outside the mocked browser session.

## Assignment acceptance audit — 10 December 2026

The Developer 3 section of `docs/NEXT-DEVELOPMENT-ROUND.md` is complete on this branch. The task was already implemented in commits preceding this assignment audit; this section records the acceptance mapping rather than duplicating implementation.

| Required acceptance point | Evidence | Status |
|---|---|---|
| Re-check the stale FAQ/metadata/footer finding without repeating the old fix | Release-loader tests assert synchronized hero, FAQ, footer and metadata; the original review finding is resolved/outdated | Complete |
| Pinned real-browser harness and deterministic browser install | `scripts/website-browser/package.json` pins Playwright 1.56.1; CI pins Ubuntu 24.04 and installs Playwright's matching Chromium | Complete |
| Local static-site server and mocked GitHub Releases API | `scripts/website-browser/test.mjs`; test fixtures intercept the API and do not depend on a public release | Complete |
| No release, complete preview, complete stable, incomplete latest/no fallback | Chromium release-state scenarios and exact link/status assertions | Complete |
| Malformed/untrusted assets and API failure remain fail-closed | Chromium scenarios verify all downloads remain disabled | Complete |
| Mobile, tablet and desktop layout | 320, 390, 768 and 1280 px; no horizontal overflow; both role cards visible; expected column count | Complete |
| Keyboard navigation, visible focus and disabled download semantics | Skip link first, home/navigation tab order, visible focus outline and unavailable links not navigable | Complete |
| Keep Node tests and add browser suite to CI | Existing 11 release-loader tests remain; browser suite runs alongside them | Complete |
| Keep claims conservative and preserve release gates | Mocked-only release data; no real release, deployment, manifest promotion or security claim change | Complete |

**Progress estimate:** 85% of Developer 3's assigned engineering work is complete. The remaining 15% is concentrated in evidence that cannot honestly be manufactured by source changes or hosted CI: physical Windows 11 installation/update/Finder tests, manual assistive-technology review, real Pages configuration, final owner-supplied assets/provenance, Defender/SmartScreen checks, real approved-release verification and Developer 1/2 handoffs. This is not an 85% claim for overall FartClock release readiness.

The raw checkbox count is a separate measure: the checklist includes numerous physical, owner and cross-developer gates, which remain open until the corresponding evidence exists.

## First-alpha scope reconciliation — 10 December 2026

- [ ] Keep the first alpha host-only, with the dashboard available on the Windows host computer.
- [ ] State clearly that Finder is discovery-only and does not grant pairing, dashboard access or control.
- [ ] Verify remote-control routes are disabled and fail closed for non-loopback clients before any release claim or publication.
- [ ] Keep HTTPS/certificate trust, remote pairing and phone-as-controller in the future-update backlog.
- [ ] Do not imply that current development builds are safe for untrusted LANs; they remain unauthenticated until the runtime/security work is integrated.
- [ ] Do not defer installer integrity, data preservation, security vulnerabilities, core host reliability or honest release claims.


### Installer smoke-test cleanup hardening — 10 December 2026

- [x] Preserve pre-existing `%APPDATA%\\FartClock` and `sounds` directories during the hosted lifecycle smoke test. The test now records whether each directory existed before setup and only removes empty directories it created itself.
- [x] Add static regression assertions so cleanup cannot silently regress into deleting pre-existing user directories.


### Release publication verification extraction — 10 December 2026

- [x] Extracted post-publication release/manifest verification into `scripts/release-publication.cjs` so it can be tested without publishing a real GitHub release.
- [x] The verifier checks the exact tag, draft/prerelease channel, publication timestamp, exact three uploaded assets, asset state, URL, size, unpublished candidate fields, installer URL and installer SHA-256.
- [x] The release workflow calls the verifier after retrieving the release by tag and before writing the update manifest.
- [x] Added mocked preview/stable success cases and negative cases for bad tag, draft, channel, timestamp, missing/extra/duplicate assets, bad upload state, URL/size mismatch and manifest/hash mismatch.
- [x] Confirm the publication verifier and tests pass in Linux CI run [48636961243](https://github.com/blobbyofficial/fartclock/actions/runs/48636961243) and Windows package run [48636961090](https://github.com/blobbyofficial/fartclock/actions/runs/48636961090) on code head `055b9cd97dc5211f412cd2e1855da7b1bedbd96e`.


## Post-merge follow-up — PR #9

- [x] Remove automatic Pages deployment on documentation pushes; require manual dispatch and explicit owner approval.
- [x] Use run-attempt-specific artifact names for the Pages workflow and the release workflow's Pages deployment job.
- [x] Extend `scripts/check-release-workflow.mjs` to verify the manual-only trigger and matching upload/deploy artifact names.
- [x] Confirm exact-head Linux CI [run 48639716660](https://github.com/blobbyofficial/fartclock/actions/runs/48639716660) and Windows package CI [run 48639716668](https://github.com/blobbyofficial/fartclock/actions/runs/48639716668) pass with the release-workflow artifact naming and visibility-wait assertions on code head `a611856a577650b124b14279c2668b33f7ae153d`.
- [ ] Do not run a real Pages deployment without explicit owner approval.


### Automatic Pages deployment incident

- [x] Record that Pages run `48637686681` automatically succeeded after a docs push on main, without a manual dispatch.
- [x] Keep the follow-up deployment workflow manual-only and require explicit owner approval for future deployments.
- [ ] Owner to decide whether the already deployed site should remain live; Developer 3 has not attempted to roll it back or redeploy it.

- [x] Add a real-browser reduced-motion regression test verifying that the website disables smooth scrolling when `prefers-reduced-motion: reduce` is active.
