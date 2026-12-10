# FartClock public alpha release gate

> **Host-only alpha scope:** the first alpha ships the Windows host and its local dashboard. LAN remote control, pairing and phone-as-controller are deferred until a tested HTTPS/certificate-trust solution exists. Remote control must be disabled/fail-closed; plain HTTP is not an acceptable temporary substitute. Finder is discovery-only in this release. The eight proposed extra triggers are deferred.

No alpha release should be published until every required host-only gate below is checked and the build is tested on physical Windows 11 hardware. Future-update items are not alpha blockers, but must not be partially enabled or advertised.

## Build and installer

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
- [ ] The installation-specific `fartclock-<id>.local` hostname resolves on supported Windows, iOS and Android clients, including after restarts and DHCP address changes.
- [ ] Dashboard opens by stable `.local` URL after reboot and DHCP address changes.
- [ ] Finder remains responsive during a scan and opens the selected host.
- [ ] Dashboard settings save and persist across restarts.
- [ ] Upload and delete operations are safe under concurrent requests.
- [ ] Dashboard rejects unexpected Host headers (including DNS-rebinding hostnames), non-local peers and cross-origin or Origin-less state-changing requests.
- [ ] Remote pairing and remote API control are demonstrably disabled/fail-closed in the host-only alpha.
- [ ] Finder discovery does not grant control; no remote-control feature is advertised as available.
- [ ] Dashboard is not reachable from a different routed subnet or the public internet.

## Updates and public website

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
- [ ] Second machine discovery test completed; remote pairing/controller tests are deferred until the secure-transport future update.
- [ ] Defender/SmartScreen status reviewed; no attempt is made to bypass security tools. Any false positive is submitted to Microsoft/vendor for review, and the released binaries are code-signed when a legitimate signing certificate is available.
- [ ] Repository owner explicitly approves public alpha publication.

## Deferred to a future update — not alpha release blockers

- HTTPS/certificate trust, remote pairing, remote API control and Android/iOS controller workflows.
- The eight proposed additional Windows/application triggers.
- Optional decorative motion and advanced installer presentation that do not affect usability.

Do not ship any deferred feature in a partially enabled or insecure state. Revisit these items after the host-only alpha. Never defer security vulnerabilities, data loss, broken installation/uninstallation or inaccurate release claims.
