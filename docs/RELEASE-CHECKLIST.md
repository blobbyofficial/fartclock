# FartClock public alpha release gate

No alpha release should be published until each required item is checked and the build is tested on physical Windows 11 hardware.

## Existing CI evidence — PR #4

The following items are already demonstrated by the latest successful PR checks, but they do not waive the physical Windows 11 or owner release gates below:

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

- [ ] Host-approved pairing is implemented; discovery alone never grants control.
- [ ] Every state-changing endpoint requires an authorised controller credential, and revocation takes effect immediately.
- [ ] UDP Finder discovery works on Wi-Fi and Ethernet private networks.
- [ ] The installation-specific `fartclock-<id>.local` hostname resolves on supported Windows, iOS and Android clients, including after restarts and DHCP address changes.
- [ ] Dashboard opens by stable `.local` URL after reboot and DHCP address changes.
- [ ] Finder remains responsive during a scan and opens the selected host.
- [ ] Dashboard settings save and persist across restarts.
- [ ] Upload and delete operations are safe under concurrent requests.
- [ ] Dashboard rejects unexpected Host headers (including DNS-rebinding hostnames), non-local peers and cross-origin or Origin-less state-changing requests.
- [ ] Dashboard is not reachable from a different routed subnet or the public internet.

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

## Sign-off

- [ ] Clean Windows 11 x64 machine test completed.
- [ ] Second machine test completed.
- [ ] Defender/SmartScreen status reviewed; no attempt is made to bypass security tools. Any false positive is submitted to Microsoft/vendor for review, and the released binaries are code-signed when a legitimate signing certificate is available.
- [ ] Repository owner explicitly approves public alpha publication.
