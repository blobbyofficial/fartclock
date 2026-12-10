> **First-alpha scope:** host-only local dashboard. Remote pairing, LAN control and phone-as-controller are deferred until HTTPS/certificate trust is validated. Remote control must remain disabled/fail-closed; Finder is discovery-only. The eight proposed extra triggers are deferred. See the master plan and next development round.

# FartClock development status

This document separates implementation present in the repository from behaviour that has actually been verified on Windows hardware. A successful compile is not evidence that Windows audio, tray, installer or networking behaviour works correctly at runtime.

## Implemented in source

- Single-process Windows tray application; no Windows service, Electron runtime or separate server process.
- Per-user startup registration and tray-only launch.
- Timer-based schedules, fixed/random intervals, quiet hours, cooldown, per-hour limits, pause/disable and bounded in-memory activity history.
- Windows WAV playback and Core Audio mute/volume restoration integration.
- Configurable function-key hotkey using `RegisterHotKey`; optional mouse click trigger; foreground application allow-list and exclusions.
- Click-through monitor tint overlay with colour, opacity, fade timing and monitor targeting.
- Embedded LAN-only dashboard, local PCM WAV upload/management and settings persistence.
- UDP discovery plus stable per-installation mDNS hostname, with a Windows Finder fallback.
- Update channels, semantic-version checks, trusted release-URL validation, bounded download and SHA-256 verification, manual/startup/automatic modes.
- Inno Setup installer source, Windows CI/package workflow, product website and manually gated release workflow.

## Automated verification

The GitHub Actions workflows are the source of truth for current build status:

- **CI** runs Go tests, static analysis and Windows x64 compile checks.
- **Build Windows packages** runs the Windows-specific test/static-analysis path, builds both GUI applications, compiles the Inno Setup installer, verifies packaging inputs and uploads the installer/Finder/checksum artifacts.
- **Deploy FartClock website** publishes the static site from `/docs` through GitHub Pages after Pages is configured to use GitHub Actions.
- **Publish FartClock release** is manual-only and gated by repository visibility, Pages configuration, physical Windows validation acknowledgement and explicit publication confirmation.

## Still requiring Windows hardware or repository-owner action

- Test fresh install, upgrade, silent update, rollback/interrupted install and uninstall on clean Windows 11 x64 machines.
- Exercise Core Audio mute detection and restoration with muted and unmuted playback devices, including device changes and COM failures.
- Verify tray double-click, right-click menu, Explorer restart recovery and user startup behaviour.
- Verify registered hotkeys, mouse triggers and foreground application filtering. FartClock now restricts global hotkeys to F1–F11 and F13–F24; legacy unsafe hotkeys are disabled on load without discarding other settings.
- Verify tint overlay click-through behaviour, fade timing, DPI scaling, multi-monitor layout and display wake/sleep.
- Test UDP Finder discovery and the installation-specific `fartclock-<id>.local` hostname across Wi-Fi, Ethernet, iOS and Android. Some routers block client isolation or multicast.
- Review Windows Defender and SmartScreen reputation on a clean machine. Binaries are unsigned; a clean verdict cannot be guaranteed. Legitimate code signing is recommended when a suitable certificate is available.
- Replace the provisional bundled sound and icon in `assets/` with the final supplied versions before alpha.
- Enable GitHub Pages once in **Settings → Pages → Source → GitHub Actions**. See [REPOSITORY-SETUP.md](REPOSITORY-SETUP.md).
- Complete [RELEASE-CHECKLIST.md](RELEASE-CHECKLIST.md) and obtain explicit owner approval before publishing alpha.

## Security model

The dashboard intentionally has no user account or cloud login. It is restricted to the host's local network, validates its expected Host value, and requires same-origin browser requests for state changes. Anyone on the same local subnet who can reach the dashboard can still control the application. Do not forward its port or expose it to the public internet.

The updater accepts only this project's HTTPS GitHub release installer, validates the version and URL, limits download size and checks SHA-256 before launching Setup.exe. Update signature authenticity currently relies on the HTTPS GitHub release path plus the repository-managed manifest and checksum; Authenticode signing should be added when a legitimate certificate is available.

## Release policy

Do not publish alpha until the Windows runtime/installer tests, second-device network tests, original asset replacement, Pages deployment and release checklist are complete. The public repository and prepared website do not imply that FartClock is already a validated public release.
