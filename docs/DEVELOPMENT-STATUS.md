# FartClock development status

This file records what is present in the source tree and what still requires a Windows machine or an account-level GitHub action. It is intentionally more conservative than a release announcement.

## Implemented in source

- Single-process Windows tray application; no Windows service, Electron runtime or separate server process.
- Per-user startup registration and tray-only launch.
- Timer-based schedules, fixed/random intervals, quiet hours, cooldown, per-hour limits, pause/disable and an in-memory activity history.
- Windows WAV playback and Core Audio mute/volume restoration integration.
- Configurable global hotkey using `RegisterHotKey`; optional mouse click trigger; foreground application allow-list and exclusions.
- Click-through monitor tint overlay with colour, opacity, fade timing and monitor targeting.
- Embedded LAN-only dashboard, local PCM WAV upload/management and settings persistence.
- UDP discovery plus stable per-installation mDNS hostname, with a Windows Finder fallback.
- Update channels, semantic-version checks, trusted release-URL validation, bounded download and SHA-256 verification, manual/startup/automatic modes.
- Inno Setup source, Windows CI/package workflow, private repository bootstrap script, product website source and a manually gated release workflow.

## Verified in the current build environment

- `go test -race ./...`
- `go vet ./...`
- `GOOS=windows GOARCH=amd64 go vet -unsafeptr=false ./...`
- Windows x64 GUI cross-builds for FartClock and FartClock Finder.
- Dashboard JavaScript syntax checks and exact comparison of canonical/embedded dashboard files.
- Static validation of unpublished update manifests and expected GitHub workflow paths.

These checks are not a substitute for launching the binaries on Windows.

## Not yet verified / release blockers

- Inno Setup is not installed in the current Linux build environment. The GitHub Windows workflow compiles the genuine `FartClock-Setup.exe`; that workflow has not yet run in the user's GitHub repository.
- Actual Windows runtime behaviour still needs clean-machine testing: Core Audio COM, mute restoration, registered hotkeys, low-level mouse hook, tray shell recovery, Restart Manager upgrade, uninstaller and display overlay.
- UDP discovery and mDNS must be tested on at least two physical devices and more than one LAN type. Some routers isolate clients or block multicast.
- Mobile devices need a discovered/saved `http://fartclock-<installation-id>.local:47821` URL. A mobile browser cannot perform raw UDP broadcast discovery itself. If mDNS is blocked, use the IP surfaced by the Windows Finder or tray copy-address action.
- The dashboard intentionally has no login because it is LAN-only. Every person/device able to reach the host on the local subnet can control it. Do not forward its ports or expose it to the public internet.
- Binaries are not signed. No code, packing or obfuscation technique can guarantee a clean antivirus reputation. Sign with a legitimate certificate and submit false positives to vendors if necessary; never disable security tools to make the app run.
- The user's original sound and icon were not available in this session; the current assets are provisional and must be replaced before alpha.
- The private remote GitHub repository has not been created. The connected GitHub integration has no repository-creation action; `scripts/create-private-repo.ps1` is provided for an authenticated GitHub CLI session.
- GitHub Pages is prepared in `/docs`, but it is not deployed while the repository is private. No alpha release has been created.

## Release policy

Do not publish alpha until `RELEASE-CHECKLIST.md` is fully completed on physical Windows 11 devices, original assets have been restored, and the repository owner explicitly chooses to make the repository public and approve publication.
