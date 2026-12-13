# FartClock public alpha release gate

> **Host-only alpha scope:** the first alpha ships the Windows host and its local dashboard. LAN remote control, pairing and phone-as-controller are deferred until a tested HTTPS/certificate-trust solution exists. Remote control must be disabled/fail-closed; plain HTTP is not an acceptable temporary substitute. Finder is discovery-only in this release. The eight proposed extra triggers are deferred.

**Shared icon/audio status (13 December 2026):** The existing website FartClock icon is the canonical product icon. The host tray and Finder window both load `assets/icon.ico`; Inno Setup uses it for the installer, installed app and Start Menu shortcut; the Finder package contains the same ICO. The website favicon uses the same ICO, and CI checks the ICO and SVG copies for parity. No separate icon handoff is outstanding. Four creator-supplied SFX WAVs were received and processed into mono 22.05 kHz PCM-16 at approximately -20 LUFS, with peaks below 0 dBTP. Fart 1 is selected as the intended embedded default. The WAV assets are not yet integrated into the repository or Setup.exe. A checksum/PCM-validated importer and synthetic-archive test are committed and pass in Windows CI; the actual WAV ZIP still needs to be imported into a clean development checkout. The default-selected, deselectable Inno Setup component is now implemented. It copies the optional WAVs into the per-user sound folder using `onlyifdoesntexist` and preserves them on uninstall with `uninsneveruninstall`. The installer checker and smoke-test logic cover the copy, upgrade/opt-out and preservation paths. Windows CI passed the synthetic-PCM installer run through default install, per-user copy, user-edit/user-added file preservation, uninstall preservation and no-components opt-out. Latest paired Linux and Windows application/package verification passed on `540957b` ([Linux 49103291472](https://github.com/blobbyofficial/fartclock/actions/runs/49103291472), [Windows 49103291448](https://github.com/blobbyofficial/fartclock/actions/runs/49103291448)); importer tamper rejection and the synthetic-PCM installer lifecycle path pass. The actual creator WAVs are not included in that run. The actual creator WAVs are not in Git yet, and a real Windows listening check remains outstanding.

**First preview-alpha sequencing decision (12 December 2026):** physical Windows, second-device and manual runtime QA will be completed after the first preview-alpha publication. This is an explicit owner-directed deferral, not a passed test or a claim that the build is validated. The release workflow permits this only when the exact `ALPHA-TESTING-DEFERRED` acknowledgement is supplied for a `preview` release. A stable release must use `WINDOWS-TESTED` and complete the outstanding QA. Do not weaken the host-only HTTP security boundary.

Before the first preview alpha, all source-level security restrictions, automated CI/package checks, package integrity, release/site metadata and explicit owner approval remain required. The physical checks listed below remain open and must be completed immediately after publication; do not mark them passed or describe the alpha as validated.

## Historical CI evidence — PR #4

The following items are demonstrated by the recorded hosted CI runs. They are still required for each candidate release; they do not replace the post-publication physical QA or explicit owner approval:

- Windows CI builds a host-only Setup.exe and a separate Finder ZIP with a matching VERSION.txt.
- The Windows-hosted installer smoke test performs a fresh install, same-AppId reinstall/upgrade, legacy Finder cleanup, startup/shortcut checks and uninstall; settings/sounds sentinel files survive ordinary uninstall.
- The smoke test also verifies uninstall is refused while a separate process holds the `FartClock.SingleInstance` named mutex, preserving host files, shortcut and startup registration. It releases the mutex and then completes normal uninstall; a physical test with the actual tray process is still required.
- The latest Windows workflow artifact was downloaded and inspected. Setup.exe and Finder.zip hashes match SHA256SUMS.txt; Finder.zip contains only the Finder executable, icon and VERSION.txt.
- CI tests exercise stable and preview manifest generation, exact package-byte hashing and rejection of malformed/tampered manifest values. The Windows package workflow generates and validates a preview manifest candidate from the actual Setup.exe without publishing a release or update feed. Before a future manifest commit, the release workflow checks GitHub's published release tag/channel and confirms exactly the expected three uploaded assets, URLs and byte sizes. This does not replace verification against a real approved release.

The actual public release must still be revalidated after its final version and default WAV are chosen. Clean-machine and standard-user testing remains mandatory.



## Development source/security review — 12 December 2026

The static source review covered the host-only HTTP access boundary, Host/Origin validation, trust-store persistence and pairing/authentication gates, updater feed/download verification, WAV upload and RIFF parsing, discovery/mDNS packet validation, dashboard HTML insertion points, Windows input/tray/audio integration and CI/release workflow permissions. No Critical or High source-level vulnerability was confirmed. Two lower-severity Windows lifecycle issues were corrected in development commit `c83d337`: Finder now serializes the final scan-result post with window destruction, and the tray releases its process-owned icon handle if Explorer rejects tray registration. Linux CI [run 49035687481](https://github.com/blobbyofficial/fartclock/actions/runs/49035687481) and native Windows package CI [run 49035687394](https://github.com/blobbyofficial/fartclock/actions/runs/49035687394) passed. This is a static source review, not an independent penetration test or physical network/audio assessment.

## Integrated candidate CI evidence — PR #11

**Latest reviewed PR head:** `7d1e7252cf9d622d22b2c7d777c5e4c145280cab`. PR #11 was merged into `main` on 12 December 2026 as merge commit `208695add50c1634fea345f9d5d600559daadc1c`. The active `development` branch was created from that exact commit.

- [x] Linux CI passed on this candidate: [run 48987129084](https://github.com/blobbyofficial/fartclock/actions/runs/48987129084). This includes release workflow/static checks, the five channel-specific release-note tests, website Chromium checks, updater manifest tests, Go unit tests, static analysis, the race detector, Windows x64 compilation and Windows-target vet.
- [x] Windows package workflow passed on the PR head: [run 49005091548](https://github.com/blobbyofficial/fartclock/actions/runs/49005091548). This includes expanded ICO/SVG/favicon and dashboard source/embedded asset parity, Go tests and Windows-aware vet, host/Finder builds, Inno Setup, installer validation, hosted install/upgrade/legacy-cleanup/uninstall smoke tests, separate package/checksum validation and artifact creation.
- [x] Post-merge Linux CI passed on the exact `main` merge commit: [run 49006400295](https://github.com/blobbyofficial/fartclock/actions/runs/49006400295).
- [x] Post-merge Windows package workflow passed on the exact `main` merge commit: [run 49006400275](https://github.com/blobbyofficial/fartclock/actions/runs/49006400275).
- [x] The release workflow generates channel-specific customer-facing notes. The initial preview path prominently states that the build is experimental and not a validated stable release, explains the host-only scope, and lists the physical QA still outstanding. Later previews and stable releases use distinct wording. The generator and its invalid-input cases are covered by automated tests.
**Publication status:** PR #11 and the development-branch/CI follow-up are integrated, but no application release has been published. These are hosted CI/package checks, not evidence of physical Windows behaviour or a real-world second-device network test. The four supplied SFX are normalized and Fart 1 is the intended default; the validated importer and optional default-selected installer component are CI-green, and tamper rejection is covered. The raw WAVs are not yet in Git, so the asset-aware smoke-test branch and real Windows listening check remain outstanding. The alpha also requires verified `github-pages` required-reviewer protection and explicit owner publication approval.

These checks demonstrate the current code candidate is buildable and its automated gates are green. The latest Windows package check also verifies that the website ICO/SVG, app icon and embedded copies remain in parity. They do not complete owner configuration, final default-sound handoff, release sign-off or post-publication physical QA.

## Build and installer

- [x] Victim Setup contains only the FartClock host executable and required host icon/assets; it does not bundle Finder. Static installer validation and the Windows hosted installer smoke test verify the separate host-only install (run 48980973534).
- [x] Villain Finder ZIP contains only the standalone Finder executable, required icon and a `VERSION.txt` matching the build version; it does not contain the host executable or require Setup. The Windows package validator inspects the ZIP entries and version (run 48980973534).
- [x] `SHA256SUMS.txt` contains matching SHA-256 values for Setup.exe and Finder.zip, verified against the exact build package files (run 48980973534). Final released-file hashes will be regenerated and checked during publication.
- [x] Release workflow rejects dispatches from non-default branches and grants content-write permission only to the release job. Static workflow-gate tests pass in CI.
- [x] Windows x64 CI passes tests, Windows-aware `go vet` and native host/Finder builds (run 48980973534).
- [x] Inno Setup produces `FartClock-Setup.exe` with the configured candidate version and icon. The hosted release workflow repeats the build with the owner-supplied version input before publishing (run 48980973534).
- [ ] Fresh install works as a standard user without elevation.
- [ ] Upgrade over an older build works without duplicate Run entries or shortcuts.
- [x] The hosted installer smoke test verifies uninstall removes program files and the startup entry while preserving user settings and uploaded-sound sentinel files (run 48980973534). This is CI smoke-test evidence, not a physical clean-machine test.
- [ ] Silent update install closes the existing app, upgrades it, then starts exactly one new instance.
- [ ] Setup and Finder checksums are attached to the release.

## Application behaviour

- [ ] Starts at user sign-in and remains tray-only.
- [ ] Double-clicking the tray icon plays exactly one sound.
- [ ] Right-click menu commands work and the tray icon recovers after Explorer restarts.
- [ ] Hourly, fixed interval, random interval, quiet hours, pause and disabled states work.
- [ ] Cooldown and maximum-per-hour limits prevent bursts and overlapping playback.
- [ ] Keyboard hotkey receives only the configured key; no text or key history is recorded.
- [ ] Mouse trigger is not installed while disabled.
- [ ] Foreground allow-list and exclusion lists behave correctly.
- [ ] WAV validation rejects malformed, oversized and unsupported audio.
- [ ] Muted volume is temporarily set to 50%, then the exact volume and mute state are restored.
- [ ] Unmuted volume is never changed by playback.
- [ ] Brown overlay is click-through, fades cleanly and respects all/primary/random monitor selection.

## Local network and dashboard

- [ ] UDP Finder discovery works on Wi-Fi and Ethernet private networks.
- [ ] Finder remains responsive during a scan and clearly identifies the selected host.
- [x] Finder discovery does not grant permission, pairing or remote control. Discovery remains separate from the host-only authorization boundary; source and regression tests cover denied LAN peers and unauthorised host-management requests.
- [ ] The local dashboard remains usable on the Windows host computer.
- [x] Remote pairing and remote API control remain disabled/fail-closed over plain HTTP for the host-only alpha; source and regression tests cover the security boundary. Physical routed-subnet/client-isolation verification remains post-preview.
- [ ] State-changing dashboard routes reject unauthorised remote requests, including unexpected Host headers, DNS-rebinding hostnames, non-local peers and cross-origin or Origin-less requests.
- [ ] Dashboard is not reachable from a different routed subnet or the public internet.
- [ ] Settings save and persist across restarts; upload/delete operations remain safe under concurrent requests.

## Updates and public website

- [ ] Before any release, website downloads remain disabled; after approval, both links point only to the matching release's Setup.exe and Finder.zip and the published checksum file.
- [x] Website release-loader tests cover no release, incomplete releases, wrong-repository/wrong-tag assets and API errors; Linux CI passes these tests.
- [x] Stable and preview manifest generation/validation tests verify channel, version, HTTPS URL and exact installer checksum; Linux and Windows CI pass.
- [x] Updater validation distinguishes prerelease and stable versions; regression tests pass in Linux and Windows CI.
- [x] Wrong hash, wrong host, malformed manifest and oversized downloads are rejected by source validation/regression tests in CI.
- [ ] Update installer rollback/recovery is tested after interruption.
- [ ] Website download cards resolve to the exact installer and Finder assets attached to the public release.
- [ ] GitHub Pages is enabled for GitHub Actions after the repository is public.
- [ ] Privacy, security and support copy receive final owner review. The release-note generator is implemented and tested, but the exact candidate notes and final release communication still require owner review.
- [x] The approved website icon is reused by the host tray, Finder window and installer; CI checks its ICO/SVG copies against website and embedded assets.
- [ ] Import all four supplied SFX as built-in selectable sounds and synchronize the embedded default. The importer, default-selected installer component and upgrade/opt-out smoke-test logic are committed and CI-green. Add the WAVs to the repository, execute the sound-aware installer checks, and listen to the installed sounds on Windows. Level matching is complete and Fart 1 is the intended default.

## First preview-alpha publication sign-off

- [ ] The exact `ALPHA-TESTING-DEFERRED` acknowledgement is supplied for the initial `preview` alpha; no claim is made that physical/manual QA has passed.
- [ ] Release notes and the website clearly label the build as an experimental, not-yet-validated alpha and explain the host-only scope.
- [ ] Repository owner explicitly reviews the known risks and approves public alpha publication.

## Post-publication validation — complete before any stable release

- [ ] Clean Windows 11 x64 machine test completed, including install, startup, core playback, settings, update and uninstall.
- [ ] Second-machine discovery-only test completed; remote pairing/controller tests remain deferred until trusted HTTPS exists.
- [ ] Audio/mute restoration, tray/Explorer recovery, input hooks, tint overlays, sleep/resume and sustained-operation checks completed.
- [ ] Defender/SmartScreen status reviewed; no attempt is made to bypass security tools. Any false positive is submitted to Microsoft/vendor for review.
- [ ] All post-release defects affecting security, data integrity, installation or core functionality are fixed before a stable release.

## Deferred to a future update — not alpha release blockers

- HTTPS/certificate trust, remote pairing, remote API control and Android/iOS controller workflows.
- The eight proposed additional Windows/application triggers.
- Optional decorative motion and advanced installer presentation that do not affect usability.

Do not ship any deferred feature in a partially enabled or insecure state. Never defer security vulnerabilities, data loss, broken installation/uninstallation or inaccurate release claims.


## GitHub Pages deployment safety

- [x] Pages workflow remains manual-dispatch only; a docs push or PR merge cannot deploy the site automatically. Static workflow checks enforce this.
- [ ] Obtain explicit owner approval before dispatching Pages deployment.
- [x] Upload and deploy use the same artifact name, unique to `github.run_id` and `github.run_attempt`, so reruns cannot select multiple stale artifacts with the default name. Static workflow checks enforce this.
- [x] Both Pages and release deployment jobs wait until exactly one matching artifact is visible through the Actions API before calling deploy-pages. Static workflow checks enforce this.
- [x] Validate workflow gates and package manifests without running the deploy job during routine PR validation. CI validates both workflows without dispatching Pages or release publication.

- [ ] Configure and verify the `github-pages` environment with the repository owner as a required reviewer (and self-review prevention where available); manual dispatch alone is not an owner-approval gate.
