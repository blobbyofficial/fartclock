> **Document role:** This is a historical verification/evidence snapshot from the consolidated development period. The active developer assignment and live task/progress tracker are now [MASTER-DEVELOPER-ASSIGNMENT.md](MASTER-DEVELOPER-ASSIGNMENT.md) and [MASTER-DEVELOPMENT-STATUS.md](MASTER-DEVELOPMENT-STATUS.md). Keep this file only for its technical verification history; do not use it as the active task tracker.

> **First-alpha scope decision (10 December 2026):** the first release is host-only, with a local dashboard on the Windows host. Remote LAN control, pairing and phone-as-controller are deferred until HTTPS/certificate trust is implemented and tested. Remote-control endpoints must be disabled and fail closed; Finder is discovery-only. The eight proposed additional triggers are deferred. Security vulnerabilities, data loss, broken core functionality and unsafe installation/uninstallation are never deferrable.

# FartClock development status

This document separates implementation present in the repository from behaviour that has actually been verified on Windows hardware. A successful compile is not evidence that Windows audio, tray, installer or networking behaviour works correctly at runtime.

## Implemented in source

- Single-process Windows tray application; no Windows service, Electron runtime or separate server process.
- Per-user startup registration and tray-only launch.
- Timer-based schedules, fixed/random intervals, quiet hours, cooldown, per-hour limits, pause/disable and bounded in-memory activity history.
- Windows WAV playback and Core Audio mute/volume restoration integration.
- Configurable function-key hotkey using `RegisterHotKey`; optional mouse click trigger; foreground application allow-list and exclusions.
- Click-through monitor tint overlay with colour, opacity, fade timing and monitor targeting.
- Embedded local dashboard, local PCM WAV upload/management and settings persistence. The Windows host listener currently serves plain HTTP; non-loopback remote-controller API access and pairing request/completion fail closed unless TLS is present. Host-management APIs remain restricted to loopback. Since the app does not yet serve HTTPS, remote-controller functions are unavailable in this build.
- UDP discovery plus stable per-installation mDNS hostname, with a Windows Finder fallback. Finder is discovery-only in the first alpha.
- Update channels, semantic-version checks, trusted release-URL validation, bounded download and SHA-256 verification, manual/startup/automatic modes.
- Inno Setup installer source, separate Victim Setup and Villain Finder ZIP package definitions (including a release-matched `VERSION.txt`), Windows CI/package workflow, product website and manually gated release workflow.
- Public site download roles, disabled pre-release states, explicit host-only alpha limits, current development-build network-risk warnings and package checksum links.

## Automated verification

The GitHub Actions workflows are the source of truth for current build status:

- **CI** runs website/update-manifest checks, the restrictive site CSP and local-asset checks, browser-managed release-feed caching tests, release-workflow permission/branch/immutable-action-pin checks, release-loader regression tests, shared stable/preview manifest-generation tests, Go tests, static analysis and Windows x64 compile checks.
- **Build Windows packages** runs the Windows-specific test/static-analysis path, validates the website, release gate and manifests, builds both GUI applications, compiles a host-only Inno Setup installer, validates the separate Finder ZIP contents/version file and SHA-256 hashes, then uploads Setup.exe, Finder.zip and SHA256SUMS.txt as CI-only artifacts.
- Its installer smoke test now creates a second process holding the exact `FartClock.SingleInstance` named mutex, attempts silent uninstall, confirms the host executable/shortcut/startup registration survive, releases the mutex and proves ordinary uninstall then succeeds. The installer uses `SuppressibleMsgBox` so the warning is suppressed in automated silent mode without allowing uninstall to continue.
- The PR #4 Windows workflow artifact was downloaded and inspected after a successful build: its artifact digest matched GitHub's reported digest, its three top-level files were exactly Setup.exe, Finder.zip and SHA256SUMS.txt, the two package hashes matched the checksum file, and Finder.zip contained only the Finder executable, icon and release-matched VERSION.txt.
- On branch head `ce6bf193c0295e3f9f41cab70cdd63aa872a1cc0`, Linux CI run `47772904955` and Windows package run `47772904957` both passed. The Windows workflow ran the two-pass installer lifecycle smoke test covering fresh install, AppId-preserving reinstall, host shortcut/startup registration, seeded legacy Finder cleanup, uninstall and user-data sentinel preservation. The test does not simulate uninstall while the live tray process is running; that remains a physical Windows check.
- The artifact from that exact Windows run (artifact ID `16039565639`) was downloaded and inspected. Its SHA-256 `d736feac61ac9cadd85efd5af0dc994a612c7c0c8ed0459157ea3f896cdebef9` matched GitHub's artifact digest; it contained exactly Setup.exe, Finder.zip and SHA256SUMS.txt; package hashes `71e2e6fd915a206ce43ab9faa9e187f71ea82e85337a7a05838ba2f8de5a8d46` and `429878fd53a6a3edae299c06d933eb8e8fb0a168bff5d892c03e1603e4fe6593` matched the checksum file; Finder.zip contained only FartClock-Finder.exe, assets/icon.ico and VERSION.txt (`0.0.0-dev`). This is hosted-runner smoke/artifact verification, not a clean physical Windows 11 validation.
- On commit `63474de3e2e5d0d881562be037765ae2b1ddb464`, Linux CI run `47782557424` and Windows package run `47782557500` both passed. The Windows workflow built both executables, compiled Inno Setup, ran the expanded installer lifecycle smoke test (including a separate process holding `FartClock.SingleInstance` while a silent uninstall was attempted), validated the preview manifest candidate and uploaded the package artifact. Artifact ID `16042914446` was downloaded and inspected: outer SHA-256 `545afe5e9cfe48ace07b0bb67a4a76fb7cca71e3e368a67b956b5906dd63981a` matched GitHub's digest; Setup SHA-256 `cb22f91556f814f73a6f7f352efae79d5445aaffcefaf177534f76ff5ef924a7` and Finder ZIP SHA-256 `ff4e3821d3e3d8aa7611b73b5db3b1d830e702863cbc1da1e449d13ecdc51c79` matched `SHA256SUMS.txt`; Finder ZIP contained only the Finder executable, icon and `VERSION.txt` (`0.0.0-dev`).
- **Deploy FartClock website** is manual-dispatch only and validates site links/manifests before publishing `/docs` through GitHub Pages. Documentation pushes and PR merges must not deploy the site implicitly. PR #9 gives the upload/deploy pair a unique run-attempt artifact name.
- **Publish FartClock release** is manual-only, must be dispatched from the default branch, and is gated by repository visibility, Pages configuration, physical Windows validation acknowledgement and explicit publication confirmation. Write permission is scoped to the release job; Pages permissions are scoped to the deployment job.

## Still requiring Windows hardware or repository-owner action

- Test fresh install, upgrade, silent update, rollback/interrupted install and uninstall on clean Windows 11 x64 machines. Confirm Setup contains only the host app and Finder runs independently from its ZIP.
- Exercise Core Audio mute detection and restoration with muted and unmuted playback devices, including device changes and COM failures.
- Verify tray double-click, right-click menu, Explorer restart recovery and user startup behaviour.
- Verify registered hotkeys, mouse triggers and foreground application filtering. FartClock now restricts global hotkeys to F1–F11 and F13–F24; legacy unsafe hotkeys are disabled on load without discarding other settings.
- Verify tint overlay click-through behaviour, fade timing, DPI scaling, multi-monitor layout and display wake/sleep.
- Test UDP Finder discovery and the installation-specific `fartclock-<id>.local` hostname on a second Windows device across Wi-Fi/Ethernet. Mobile-controller tests are deferred with remote control.
- Review Windows Defender and SmartScreen reputation on a clean machine. Binaries are unsigned; a clean verdict cannot be guaranteed. Legitimate code signing is recommended when a suitable certificate is available.
- The website icon is now canonical and its ICO/SVG/embedded copies are checked for parity in CI. The four normalized creator WAVs remain a separate handoff: import them with `scripts/import-sound-library.ps1` before alpha; the current embedded default remains provisional until then.
- Preliminary provisional-asset inspection found `assets/default.wav` is PCM mono 44.1 kHz 16-bit with about 2.15 seconds of sample data, but the file includes 3,162 bytes beyond the RIFF-declared container length. The provisional 16–256 px ICO and SVG share a palette but are not visually identical; final asset consistency and actual Windows playback remain unverified. No substitute assets were invented or changed.
- Manually inspect the public site at desktop and mobile widths after GitHub Pages is configured; the automated check validates local links, disabled download states and manifest structure but is not a browser/device visual test.
- GitHub Pages is configured for GitHub Actions. The automatic deployment after PR #4 merge initially failed (run `48637475044`); a later documentation push triggered a successful automatic deployment (run `48637686681`) without manual dispatch. This was not initiated by Developer 3 and exposed the approval-policy gap. PR #9 makes future Pages deployment manual-only, adds per-attempt artifact names and waits for artifact visibility. Do not manually deploy again without explicit owner approval. See [REPOSITORY-SETUP.md](REPOSITORY-SETUP.md).
- Complete [RELEASE-CHECKLIST.md](RELEASE-CHECKLIST.md) and obtain explicit owner approval before publishing alpha.

## Security model

The current Windows host listens over plain HTTP. Server-side TLS gates reject non-loopback remote-controller API requests and both pairing endpoints before credentials can be delivered or used; attempts to enable remote control over HTTP are also rejected. Host-management APIs remain loopback-only, so the local host dashboard and Devices view remain available on the host. Because this build does not serve HTTPS, remote pairing and controller functions are unavailable. Finder discovery grants no access or control. Do not expose development builds to untrusted networks or forward ports. A future HTTPS/certificate-trust design and physical cross-device testing are required before remote control can be introduced.

The updater accepts only this project's HTTPS GitHub release installer, validates the version and URL, limits download size and checks SHA-256 before launching Setup.exe. Update signature authenticity currently relies on the HTTPS GitHub release path plus the repository-managed manifest and checksum; Authenticode signing should be added when a legitimate certificate is available.

## Release policy

Do not publish alpha until the Windows runtime/installer tests, second-device Finder discovery-only tests, original asset replacement, owner-approved Pages deployment and release checklist are complete. The public repository and prepared website do not imply that FartClock is already a validated public release.


## Pages deployment regression found after PR #4 merge

The automatic Pages workflow was triggered by a documentation push after the owner merged PR #4. Its deploy job failed because a rerun left two artifacts named `github-pages` in the same workflow run; `actions/deploy-pages` refused to choose between them. This exposed two workflow weaknesses: the Pages workflow deployed automatically on docs pushes despite the explicit-approval policy, and the default artifact name was not unique across reruns. The follow-up removes the push trigger and pairs a run-attempt-specific upload/deploy artifact name. No deployment was manually triggered by Developer 3.


**External approval configuration still to verify:** the `github-pages` environment must require owner review before deployment. Manual dispatch is now the only workflow trigger, but the environment's required-reviewer setting is a GitHub repository setting and is not checked by CI.
