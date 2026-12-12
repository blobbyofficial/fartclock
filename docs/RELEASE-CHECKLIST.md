# FartClock public alpha release gate

> **Host-only alpha scope:** the first alpha ships the Windows host and its local dashboard. LAN remote control, pairing and phone-as-controller are deferred until a tested HTTPS/certificate-trust solution exists. Remote control must be disabled/fail-closed; plain HTTP is not an acceptable temporary substitute. Finder is discovery-only in this release. The eight proposed extra triggers are deferred.

**First preview-alpha sequencing decision (12 December 2026):** physical Windows, second-device and manual runtime QA will be completed after the first preview-alpha publication. This is an explicit owner-directed deferral, not a passed test or a claim that the build is validated. The release workflow permits this only when the exact `ALPHA-TESTING-DEFERRED` acknowledgement is supplied for a `preview` release. A stable release must use `WINDOWS-TESTED` and complete the outstanding QA. Do not weaken the host-only HTTP security boundary.

Before the first preview alpha, all source-level security restrictions, automated CI/package checks, package integrity, release/site metadata and explicit owner approval remain required. The physical checks listed below remain open and must be completed immediately after publication; do not mark them passed or describe the alpha as validated.

## Existing CI evidence — PR #4

The following items are demonstrated by the recorded hosted CI runs. They are still required for each candidate release; they do not replace the post-publication physical QA or explicit owner approval:

- Windows CI builds a host-only Setup.exe and a separate Finder ZIP with a matching VERSION.txt.
- The Windows-hosted installer smoke test performs a fresh install, same-AppId reinstall/upgrade, legacy Finder cleanup, startup/shortcut checks and uninstall; settings/sounds sentinel files survive ordinary uninstall.
- The smoke test also verifies uninstall is refused while a separate process holds the `FartClock.SingleInstance` named mutex, preserving host files, shortcut and startup registration. It releases the mutex and then completes normal uninstall; a physical test with the actual tray process is still required.
- The latest Windows workflow artifact was downloaded and inspected. Setup.exe and Finder.zip hashes match SHA256SUMS.txt; Finder.zip contains only the Finder executable, icon and VERSION.txt.
- CI tests exercise stable and preview manifest generation, exact package-byte hashing and rejection of malformed/tampered manifest values. The Windows package workflow generates and validates a preview manifest candidate from the actual Setup.exe without publishing a release or update feed. Before a future manifest commit, the release workflow checks GitHub's published release tag/channel and confirms exactly the expected three uploaded assets, URLs and byte sizes. This does not replace verification against a real approved release.

The actual public release must still be revalidated after its final version/assets are chosen. Clean-machine and standard-user testing remains mandatory.

## Build and installer

- [ ] Victim Setup contains only the FartClock host executable and required host icon/assets; it does not bundle Finder.
- [ ] Villain Finder ZIP contains only the standalone Finder executable, required icon and a `VERSION.txt` matching the release version; it does not contain the host executable or require Setup.
- [ ] `SHA256SUMS.txt` contains matching SHA-256 values for Setup.exe and Finder.zip, verified against the exact release files.
- [ ] Release workflow rejects dispatches from non-default branches and grants content-write permission only to the release job.
- [ ] Windows x64 CI passes tests, Windows-aware `go vet` and native build.
- [ ] Inno Setup produces `FartClock-Setup.exe` with the correct version and icon.
- [ ] Fresh install works as a standard user without elevation.
- [ ] Upgrade over an older build works without duplicate Run entries or shortcuts.
- [ ] Uninstall removes program files and the startup entry but preserves user settings and uploaded sounds.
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
- [ ] Finder discovery does not grant permission, pairing or remote control.
- [ ] The local dashboard remains usable on the Windows host computer.
- [ ] Remote pairing and remote API control are demonstrably disabled/fail-closed for non-loopback clients in the host-only alpha.
- [ ] State-changing dashboard routes reject unauthorised remote requests, including unexpected Host headers, DNS-rebinding hostnames, non-local peers and cross-origin or Origin-less requests.
- [ ] Dashboard is not reachable from a different routed subnet or the public internet.
- [ ] Settings save and persist across restarts; upload/delete operations remain safe under concurrent requests.

## Updates and public website

- [ ] Before any release, website downloads remain disabled; after approval, both links point only to the matching release's Setup.exe and Finder.zip and the published checksum file.
- [ ] Website release-loader tests cover no release, incomplete releases, wrong-repository/wrong-tag assets and API errors.
- [ ] Stable and preview manifests return the correct channel, version, HTTPS URL and checksum.
- [ ] Updater correctly distinguishes prerelease versions and stable versions.
- [ ] Wrong hash, wrong host, malformed manifest and oversized downloads are rejected.
- [ ] Update installer rollback/recovery is tested after interruption.
- [ ] Website download cards resolve to the exact installer and Finder assets attached to the public release.
- [ ] GitHub Pages is enabled for GitHub Actions after the repository is public.
- [ ] Privacy, security, support and release notes are reviewed.
- [ ] Final user-supplied sound and icon replace the provisional bundled assets.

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

- [ ] Pages workflow remains manual-dispatch only; a docs push or PR merge must not deploy the site automatically.
- [ ] Obtain explicit owner approval before dispatching Pages deployment.
- [ ] Upload and deploy use the same artifact name, unique to `github.run_id` and `github.run_attempt`, so reruns cannot select multiple stale artifacts with the default name.
- [ ] Both Pages and release deployment jobs wait until exactly one matching artifact is visible through the Actions API before calling deploy-pages.
- [ ] Validate workflow gates and package manifests without running the deploy job during routine PR validation.

- [ ] Configure and verify the `github-pages` environment with the repository owner as a required reviewer (and self-review prevention where available); manual dispatch alone is not an owner-approval gate.
