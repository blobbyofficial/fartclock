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
- Inno Setup installer source, separate Victim Setup and Villain Finder ZIP package definitions (including a release-matched `VERSION.txt`), Windows CI/package workflow, product website and manually gated release workflow.
- Public site download roles, disabled pre-release states, explicit local-network authentication warnings and package checksum links.

## Automated verification

The GitHub Actions workflows are the source of truth for current build status:

- **CI** runs website/update-manifest checks, the restrictive site CSP and local-asset checks, browser-managed release-feed caching tests, release-workflow permission/branch/immutable-action-pin checks, release-loader regression tests, shared stable/preview manifest-generation tests, Go tests, static analysis and Windows x64 compile checks.
- **Build Windows packages** runs the Windows-specific test/static-analysis path, validates the website, release gate and manifests, builds both GUI applications, compiles a host-only Inno Setup installer, validates the separate Finder ZIP contents/version file and SHA-256 hashes, then uploads Setup.exe, Finder.zip and SHA256SUMS.txt as CI-only artifacts.
- The PR #4 Windows workflow artifact was downloaded and inspected after a successful build: its artifact digest matched GitHub's reported digest, its three top-level files were exactly Setup.exe, Finder.zip and SHA256SUMS.txt, the two package hashes matched the checksum file, and Finder.zip contained only the Finder executable, icon and release-matched VERSION.txt.
- On branch head `ce6bf193c0295e3f9f41cab70cdd63aa872a1cc0`, Linux CI run `47772904955` and Windows package run `47772904957` both passed. The Windows workflow ran the two-pass installer lifecycle smoke test covering fresh install, AppId-preserving reinstall, host shortcut/startup registration, seeded legacy Finder cleanup, uninstall and user-data sentinel preservation. The test does not simulate uninstall while the live tray process is running; that remains a physical Windows check.
- The artifact from that exact Windows run (artifact ID `16039565639`) was downloaded and inspected. Its SHA-256 `d736feac61ac9cadd85efd5af0dc994a612c7c0c8ed0459157ea3f896cdebef9` matched GitHub's artifact digest; it contained exactly Setup.exe, Finder.zip and SHA256SUMS.txt; package hashes `71e2e6fd915a206ce43ab9faa9e187f71ea82e85337a7a05838ba2f8de5a8d46` and `429878fd53a6a3edae299c06d933eb8e8fb0a168bff5d892c03e1603e4fe6593` matched the checksum file; Finder.zip contained only FartClock-Finder.exe, assets/icon.ico and VERSION.txt (`0.0.0-dev`). This is hosted-runner smoke/artifact verification, not a clean physical Windows 11 validation.
- On commit `e53bd016ef4592a52afc4289b08778af03a7e71d`, Linux CI run `47780725792` and Windows package run `47780725789` both passed. These included the site CSP/local-asset checks, browser-managed HTTP caching test, release-workflow checks, manifest tests and the full Windows installer/package path. The Windows job generated and validated a preview candidate from its actual Setup.exe. Its artifact (ID `16042446918`) was downloaded and inspected: outer SHA-256 `84c228f64c278578b98c0a4a480aff74598b37aa7225c5b1f7ffb130962b7d59` matched GitHub's digest; Setup SHA-256 `bea630b810ede8564a203f3a357e84e3d478652d8b8c9271316dab6e2ddac47e` and Finder ZIP SHA-256 `3c537d0825b0327c595d3752d9234f124985be221215722070ec0eff1e8660ba` matched `SHA256SUMS.txt`; Finder ZIP contained only the Finder executable, icon and `VERSION.txt` (`0.0.0-dev`).
- **Deploy FartClock website** validates site links and update manifests before publishing the static site from `/docs` through GitHub Pages after Pages is configured to use GitHub Actions.
- **Publish FartClock release** is manual-only, must be dispatched from the default branch, and is gated by repository visibility, Pages configuration, physical Windows validation acknowledgement and explicit publication confirmation. Write permission is scoped to the release job; Pages permissions are scoped to the deployment job.

## Still requiring Windows hardware or repository-owner action

- Test fresh install, upgrade, silent update, rollback/interrupted install and uninstall on clean Windows 11 x64 machines. Confirm Setup contains only the host app and Finder runs independently from its ZIP.
- Exercise Core Audio mute detection and restoration with muted and unmuted playback devices, including device changes and COM failures.
- Verify tray double-click, right-click menu, Explorer restart recovery and user startup behaviour.
- Verify registered hotkeys, mouse triggers and foreground application filtering. FartClock now restricts global hotkeys to F1–F11 and F13–F24; legacy unsafe hotkeys are disabled on load without discarding other settings.
- Verify tint overlay click-through behaviour, fade timing, DPI scaling, multi-monitor layout and display wake/sleep.
- Test UDP Finder discovery and the installation-specific `fartclock-<id>.local` hostname across Wi-Fi, Ethernet, iOS and Android. Some routers block client isolation or multicast.
- Review Windows Defender and SmartScreen reputation on a clean machine. Binaries are unsigned; a clean verdict cannot be guaranteed. Legitimate code signing is recommended when a suitable certificate is available.
- Replace the provisional bundled sound and icon in `assets/` with the final supplied versions before alpha.
- Preliminary provisional-asset inspection found `assets/default.wav` is PCM mono 44.1 kHz 16-bit with about 2.15 seconds of sample data, but the file includes 3,162 bytes beyond the RIFF-declared container length. The provisional 16–256 px ICO and SVG share a palette but are not visually identical; final asset consistency and actual Windows playback remain unverified. No substitute assets were invented or changed.
- Manually inspect the public site at desktop and mobile widths after GitHub Pages is configured; the automated check validates local links, disabled download states and manifest structure but is not a browser/device visual test.
- Enable GitHub Pages once in **Settings → Pages → Source → GitHub Actions**. See [REPOSITORY-SETUP.md](REPOSITORY-SETUP.md).
- Complete [RELEASE-CHECKLIST.md](RELEASE-CHECKLIST.md) and obtain explicit owner approval before publishing alpha.

## Security model

The dashboard intentionally has no user account or cloud login. It is restricted to the host's local network, validates its expected Host value, and requires same-origin browser requests for state changes. Anyone on the same local subnet who can reach the dashboard can still control the application. Do not forward its port or expose it to the public internet.

The updater accepts only this project's HTTPS GitHub release installer, validates the version and URL, limits download size and checks SHA-256 before launching Setup.exe. Update signature authenticity currently relies on the HTTPS GitHub release path plus the repository-managed manifest and checksum; Authenticode signing should be added when a legitimate certificate is available.

## Release policy

Do not publish alpha until the Windows runtime/installer tests, second-device network tests, original asset replacement, Pages deployment and release checklist are complete. The public repository and prepared website do not imply that FartClock is already a validated public release.
