# Developer 3 — Website, installer & release engineering checklist

**Owner:** Chat 3  
**Branch:** `work/chat-3-release-website`  
**Checklist status:** Not started as a dedicated workstream  
**Primary scope:** `.github/workflows/`, website content/logic and docs in `docs/` (excluding Developer 4's `site.css`, `docs/assets/ui/` and design docs), installer logic in `installer/` (excluding `installer/ui/`), `scripts/`, `assets/`, root `README.md` and `SECURITY.md`.

Read **docs/MULTI-CHAT-DEVELOPMENT-PLAN.md**, **docs/PROJECT-READINESS-CHECKLIST.md**, **docs/DEVELOPMENT-STATUS.md** and **docs/RELEASE-CHECKLIST.md** before starting.

## 1. Audit the current public-facing experience

- [ ] Inspect the existing GitHub Pages site in **docs/index.html**, **docs/site.css** and **docs/site.js**.
- [ ] Inspect the current release manifests under **docs/updates/**.
- [ ] Inspect the current Inno Setup definition and Windows build workflow.
- [ ] Confirm which files are actual release assets and which are development-only workflow artifacts.
- [ ] Confirm that the site currently has no published application alpha to download.
- [ ] Identify broken links, misleading download states, stale feature claims and inconsistent version labels.
- [ ] Do not enable or invent download links before the corresponding release assets exist.

## 2. Website — Victim or Villain?

The intended FartClock product framing is two distinct roles. The language can be funny, but the download information must remain clear and honest.

- [ ] Make the main landing page clearly explain **“Are you the victim or the villain?”**
- [ ] Present two distinct, equally understandable choices:
  - [ ] **Victim — FartClock Setup:** installs the Windows tray host and local dashboard.
  - [ ] **Villain — FartClock Finder:** discovers a FartClock host and opens its dashboard.
- [ ] Explain in plain language that Finder discovery does not grant control; remote pairing/control is not available in the host-only alpha.
- [ ] Explain Windows compatibility and local-network requirements.
- [ ] Keep the design clean, readable, fast and mobile friendly.
- [ ] Avoid unnecessary animation, fake buttons, clutter and claims unsupported by the actual implementation.
- [ ] Show the current version/channel, supported Windows version and file size only when those details are known.
- [ ] Show an explicit “No public alpha available yet” state until the owner approves an actual release.
- [ ] Add concise How it Works, FAQ, privacy/security, support and release-notes content.
- [ ] Ensure keyboard accessibility, meaningful link text, visible focus and good contrast.
- [ ] Check page title, metadata, favicon and social preview.
- [ ] Test all site links and the no-release state on mobile and desktop.

## 3. Separate Victim and Villain packages

The current Inno Setup installer includes both FartClock.exe and FartClock-Finder.exe. The intended downloads should be clearly separated.

### Victim package — Setup.exe
- [ ] Make the Victim installer install the main host app and required host assets.
- [ ] Review whether Finder should remain bundled. Prefer a separate Finder download unless there is a specific, documented reason to include it.
- [ ] Keep the install per-user and avoid unnecessary administrator elevation.
- [ ] Verify startup registration, shortcuts, icon, version metadata and install location.
- [ ] Verify fresh install as a standard user.
- [ ] Verify upgrade from the previous version without duplicate Run entries or shortcuts.
- [ ] Verify the installer closes/restarts the app safely during updates.
- [ ] Verify uninstall refuses to delete files while the app is running.
- [ ] Preserve user settings and uploaded sounds on ordinary uninstall, with clear documentation.
- [ ] Verify interrupted installation and recovery behaviour.

### Villain package — Finder
- [ ] Use the committed Finder executable name and build output already defined in the repository; do not contact Developer 2 directly.
- [ ] Produce a genuinely separate Finder download, preferably a small ZIP containing the standalone executable and required assets, or a standalone executable if no sidecar files are required.
- [ ] Ensure the Finder download does not require the full Victim installer.
- [ ] Verify clean-machine launch and discovery.
- [ ] Ensure the Finder package does not include unnecessary host assets or start the host process.
- [ ] Provide a version and SHA-256 checksum for the Finder package.
- [ ] Ensure the website's Villain link points at the Finder package only.

## 4. Build and CI quality

- [ ] Review **.github/workflows/ci.yml** and **build-windows.yml** for clarity, least privilege and reliable failure handling.
- [ ] Keep Go tests, static analysis, Windows x64 executable builds and native Inno Setup packaging covered by CI.
- [ ] Verify the embedded dashboard sync and asset validation scripts are run when appropriate.
- [ ] Verify that both executables and the installer have consistent version information.
- [ ] Ensure package filenames are predictable and do not collide across channels.
- [ ] Generate SHA-256 checksums for the actual downloadable assets.
- [ ] Test the produced package by downloading it from a workflow artifact and validating its contents.
- [ ] Avoid unnecessary workflow runs or duplicated deployment jobs.
- [ ] Keep workflow permissions as restrictive as practical.
- [ ] Pin third-party actions to reviewed immutable versions where practical.
- [ ] Avoid logging secrets or environment variables.
- [ ] Ensure ordinary pushes and pull requests cannot publish a GitHub release or update the stable manifest.

## 5. Release workflow and manifests

- [ ] Review **.github/workflows/release.yml** and preserve its manual, explicit publication gate.
- [ ] Verify release publication requires the required confirmation input and repository/Pages prerequisites.
- [ ] Verify the release workflow uploads the intended Victim and Villain artifacts plus checksums.
- [ ] Verify stable and preview manifests are generated from real release assets, not guessed URLs.
- [ ] Verify manifest channel, version, publication date, HTTPS URL and SHA-256 match the release exactly.
- [ ] Verify the site and updater agree on the asset names and version.
- [ ] Test a preview release path without making a public release, where the workflow allows safe validation.
- [ ] Do not bypass the physical Windows acknowledgement or owner confirmation.
- [ ] Do not publish any alpha or stable release unless the repository owner explicitly instructs it in that task.

## 6. Assets and brand consistency

- [ ] Review **assets/** and the website icon assets.
- [ ] Keep the current bundled sound and icon labelled as provisional until the creator-supplied finals are available.
- [ ] Do not invent replacement “original” sound or brand assets.
- [ ] Request/record the missing source asset requirement clearly.
- [ ] When final assets are supplied, verify the WAV format and playback, icon rendering, high-DPI quality and installer/website consistency.
- [ ] Ensure each asset's provenance and distribution rights are clear.
- [ ] Verify the app icon, Finder icon, installer icon, dashboard icon and favicon are visually consistent where appropriate.
- [ ] Run the asset-check script after replacing assets.

## 7. Documentation and public claims

- [ ] Keep the root README aligned with actual source behaviour and current project status.
- [ ] Keep **docs/DEVELOPMENT-STATUS.md** accurate: distinguish implemented source, automated CI, physical Windows verification and repository-owner actions.
- [ ] Keep **docs/RELEASE-CHECKLIST.md** aligned with the longer project readiness checklist.
- [ ] Preserve **docs/PROJECT-READINESS-CHECKLIST.md** as the end-to-end release gate; update status only with evidence.
- [ ] Keep setup/build instructions beginner-readable and reproducible on Windows.
- [ ] Document Victim and Villain package contents and their different purposes.
- [ ] Document ports and local-network requirements accurately.
- [ ] Document pairing and remote-control limits only after Developer 2 confirms the implemented design.
- [ ] Document Windows trigger and playback limitations only after Developer 1 confirms actual behaviour.
- [ ] Keep SECURITY.md honest. Do not say pairing/authentication is implemented before Developer 2's tests and host approval flow demonstrate it.
- [ ] Keep version, update-channel, installer and website terminology consistent.
- [ ] Ensure development artifacts and CI-only builds are not presented as public releases.

## 8. Final verification and alpha preparation

- [ ] Run all repository CI checks and the Windows package workflow.
- [ ] Verify the installer on a clean Windows 11 x64 machine as a standard user.
- [ ] Verify Finder separately on a clean Windows 11 x64 machine.
- [ ] Verify upgrade, uninstall and settings/audio preservation.
- [ ] Verify package checksums against the downloaded files.
- [ ] Verify the website's Victim and Villain choices resolve to the correct, distinct assets when a release is eventually approved.
- [ ] Verify the website still clearly says no public alpha is available before release.
- [ ] Verify the updater's stable and preview manifests are valid and do not point to stale assets.
- [ ] Check Windows Defender and SmartScreen results without instructing users to disable protection.
- [ ] Record code-signing status accurately. Do not claim the binaries are signed unless the actual release binaries have valid signatures.
- [ ] Keep the release workflow manual and gated.
- [ ] Update this checklist honestly and open a PR against main.
- [ ] Do not edit Developer 1's runtime or Developer 2's server/dashboard/Finder source paths.
- [ ] Do not publish a release, create fake release assets or merge another chat's PR.

## Completion report required in the PR

State: site changes; Victim and Villain package contents; installer behaviour tested; workflow changes; generated artifacts and checksums; website link behaviour; documentation updated; security/runtime claims awaiting Developers 1 and 2; Windows hardware validation; whether any genuine release was created (normally no); remaining owner actions.

## Release scope and blocker handling

**First alpha:** host Setup package plus optional Finder discovery-only package. Do not promise remote phone control.

- [ ] Ensure site copy describes a host-only alpha accurately.
- [ ] Explain that Finder discovers a host but remote control/pairing is not available in this alpha.
- [ ] Keep release downloads disabled until real approved assets exist.
- [ ] Finish installer fresh-install, upgrade, uninstall, settings preservation and checksum verification.
- [ ] Verify Pages deployment and release workflow without publishing a release.
- [ ] Treat remote-control launch copy, pairing instructions and phone-control claims as **DEFERRED — FUTURE UPDATE** until HTTPS/certificate trust is complete.
- [ ] Do not wait for HTTPS implementation or optional Developer 4 styling to finish independent packaging, documentation and CI work.
- [ ] Never defer broken installation, data loss, misleading claims, unsafe release workflows or missing integrity checks.
