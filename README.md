# FartClock

FartClock is a small Windows tray utility for scheduled WAV playback, user-defined input triggers and a local dashboard. Current development builds include experimental local-network interfaces; the intended first alpha is host-only. The application is designed as a single Windows process: it does not install a background service, use Electron, or require a remote account.

> **Development status:** public source project in active development. There is no published alpha yet. Do not mistake development builds for a validated release. The first preview alpha is intentionally scheduled for publication before physical Windows QA; it will be explicitly labelled unvalidated, and the release workflow requires an owner acknowledgement. Physical QA must be completed before a stable release.

## First alpha scope

The intended first alpha is a **host-only Windows tray application with a dashboard on the host computer**. Remote LAN dashboard control, pairing and phone-as-controller support are deferred until a secure HTTPS/certificate-trust design is implemented and tested. Finder is discovery-only in this release; finding a host does not grant access or control. Remote-control endpoints must be disabled and fail closed in the alpha.

The Windows host currently serves plain HTTP only. Remote controller API access and both stages of remote pairing fail closed over HTTP, and attempts to enable remote control over HTTP are refused. Dashboard and host-management access is restricted to this computer: loopback requests must use `localhost` or a loopback address; a non-loopback request is host-local only when its TCP peer IP exactly matches the accepted socket's local interface IP and its Host header matches the configured mDNS hostname or that same local IP. This allows the tray's own “Open dashboard” action to work when `.local` resolves to a LAN address without admitting other LAN peers. Remote-controller functionality is unavailable in this build until a properly trusted HTTPS transport is implemented and tested. Finder remains discovery-only. Do not expose development builds to untrusted networks or forward their ports.

## Current verification status

See [`docs/MASTER-DEVELOPMENT-STATUS.md`](docs/MASTER-DEVELOPMENT-STATUS.md) for the live progress tracker, exact checks completed and remaining release gaps. [`docs/DEVELOPMENT-STATUS.md`](docs/DEVELOPMENT-STATUS.md) is a historical evidence snapshot.

## Release readiness

The end-to-end public-alpha checklist is maintained in [docs/PROJECT-READINESS-CHECKLIST.md](docs/PROJECT-READINESS-CHECKLIST.md). It separates implemented source features from Windows hardware/network verification and release blockers.

## Project layout

- `cmd/fartclock` — Windows tray application entry point.
- `cmd/fartclock-finder` — small Windows GUI for scanning the local network.
- `internal/core` — scheduler, playback policy, rate limits and event history.
- `internal/server` — embedded local dashboard, settings API, sound uploads and updater API.
- `internal/discovery` — local UDP discovery and mDNS host resolution.
- `internal/platform/windows` — Windows audio, tray, startup, input and display integration.
- `internal/update` — HTTPS manifest checks, semantic-version comparison and SHA-256-verified installer download.
- `web` — canonical dashboard source. Run `scripts/sync-dashboard.ps1` to refresh the copy embedded at `internal/server/web`.
- `docs` — public-facing product site and update manifests, ready for GitHub Pages.
- `installer/FartClock.iss` — Inno Setup script for the real `Setup.exe` installer.

## Build and test

Requires Go 1.23 or newer. CI and release builds use the current Go 1.27 patch series.

```powershell
go test ./...

# Windows COM vtable calls use OS-owned pointers; retain all other vet checks.
go vet -unsafeptr=false ./...

$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -trimpath -ldflags="-H=windowsgui -X main.version=0.0.0-dev" -o build/FartClock.exe ./cmd/fartclock
go build -trimpath -ldflags="-H=windowsgui" -o build/FartClock-Finder.exe ./cmd/fartclock-finder
```

Before building after editing the dashboard, synchronize and verify its embedded copy:

```powershell
.\scripts\sync-dashboard.ps1
.\scripts\check-assets.ps1
```

To create the installer, install Inno Setup 6 and run from the repository root:

```powershell
ISCC.exe /DMyAppVersion=0.0.0-dev installer/FartClock.iss
```

The GitHub Actions Windows build workflow performs these steps on a Windows runner and publishes build artifacts to the workflow run. A native Windows build is required for the Inno Setup package.

## Runtime behaviour in the current development build

The network details below describe the current development branch, not remote-control support in the first alpha. The alpha must keep the dashboard on the Windows host computer, disable remote-control routes and fail closed for non-host clients. The only non-loopback host-local exception is a connection from this computer to its own interface address: the peer IP must equal the socket's local IP, and Host must match the configured mDNS name or that same interface IP. This is not a LAN-access rule. Finder remains discovery-only; discovering a host must not grant dashboard access or control.


- Starts at user sign-in using a normal per-user Windows `Run` entry.
- Lives in the Windows notification area; there is no normal main window.
- A named mutex prevents accidental duplicate instances.
- Uses a single scheduler timer and no recurring network polling.
- Playback is single-instance: a manual Play request is rejected while another sound is active; the dashboard disables Play while starting/playing and updates its state until playback ends.
- If a scheduled tick arrives during a sound, that tick is skipped rather than queued or overlapped. The scheduler records one skip event for that playback and re-arms using the configured interval after the audio worker finishes. A 1 ms interval is therefore a requested timer cadence, not a promise of one complete audible sound every millisecond; Windows timer and audio-device timing are not real-time guarantees.
- The HTTP listener binds to TCP port `47821` on the host's IPv4 interfaces for local-network discovery/future transport support. In the current HTTP-only build, dashboard HTML/assets and host device-management APIs are host-only. Loopback requests must use `localhost` or a loopback address; the host's advertised `.local` hostname or its own interface IP is accepted only when the connection's peer IP equals the listener's local interface IP. Other LAN peers are denied. Remote dashboard control and pairing are unavailable until trusted HTTPS is implemented and tested.
- Local discovery uses UDP port `47822`; `.local` name resolution is attempted through mDNS on UDP port `5353`.
- Each installation has a persistent unique mDNS hostname (`http://fartclock-<id>.local:47821`). The name is derived from the saved installation ID, so it stays stable after app/device restarts and DHCP address changes, and separate FartClock computers do not collide. The current development Finder can open a discovered host's LAN IP. That is development-build behaviour, not first-alpha remote-control support; the alpha must keep remote dashboard access unavailable.
- The keyboard trigger uses `RegisterHotKey`, not a keylogger or low-level keyboard hook. It receives only the configured hotkey. Windows reserves that exact key while the trigger is enabled, so choose a key that will not disrupt normal typing (prefer a function key). The mouse hook is installed only while mouse triggers are enabled.
- Uploaded sounds are local PCM WAV files only. Upload limits are 10 MB per file, 64 files and 100 MB total.
- The local dashboard does not require a cloud account. The current HTTP-only host fails closed for remote-controller API requests and pairing. Host device management remains host-only: loopback access is accepted, and the advertised mDNS/interface-address path is accepted only for a self-connection whose peer IP equals the listener's local IP. A different LAN peer is rejected. Remote-device control is not supported until HTTPS and certificate trust are implemented and verified. Do not forward the host port or expose it to the internet.

## Updates

Update manifests are served from GitHub Pages. The dashboard offers three modes: manual checks; check at startup and wait for a dashboard confirmation; or automatically install a verified update during startup. Automatic installation is opt-in and may close/restart FartClock. Updates are not installed immediately when the mode is changed; the selected behaviour is applied on the next application start. The startup check runs asynchronously and does not block tray startup. The current installer is the only accepted update payload.

Manifest locations:

- `https://blobbyofficial.github.io/fartclock/updates/stable.json`
- `https://blobbyofficial.github.io/fartclock/updates/preview.json`

The updater accepts only the canonical HTTPS stable/preview feeds, rejects untrusted manifest redirects and verifies that the manifest version matches its selected channel (stable versions in the stable feed; prereleases in the preview feed). Installer URLs and redirects are restricted to this project's GitHub release infrastructure; downloads are capped at 120 MB and the SHA-256 digest is checked before launch. The installer is the only update payload. It uses Windows Restart Manager to close the running app during an upgrade and launches the updated app after installation. Uninstall is refused while the tray app is running. It preserves per-user settings and uploaded sounds. No release is created by normal pushes or by the website-only workflow.

The release process is deliberately split into two owner-only runs. **Prepare** builds the versioned Windows installer, separate Finder ZIP, checksums, release notes and unpublished updater-manifest candidate, then uploads those files as a versioned CI artifact attached to that run; it does not create a tag/release, change the update feed or deploy the website. The owner inspects the exact candidate. **Publish** then requires the owner to enter that preparation run ID and the exact `PUBLISH` confirmation. It rejects candidates from stale source commits and rechecks candidate files, hashes, version, notes and provenance before publishing. The GitHub release tag is pointed at and checked against the candidate's exact source commit. Only a successful publish run can update the feed and deploy Pages. Release workflow implementation and package tests passed on source commit `09b23d60e3ff50abbd463ecfe8c4e7084008ff53`: Linux push [49126760622](https://github.com/blobbyofficial/fartclock/actions/runs/49126760622), Windows package push [49126760616](https://github.com/blobbyofficial/fartclock/actions/runs/49126760616), Linux PR [49126767336](https://github.com/blobbyofficial/fartclock/actions/runs/49126767336), and Windows package PR [49126767343](https://github.com/blobbyofficial/fartclock/actions/runs/49126767343) all passed. This includes owner-only prepare/publish, candidate output wiring, exact source-commit tag checks, artifact digest enforcement, creator-WAV import and installer lifecycle checks. Latest development head `2d24173d379bb2cf1b5f20af7b455a7067b4dc3c` passed Linux push CI [49127153784](https://github.com/blobbyofficial/fartclock/actions/runs/49127153784), Linux PR CI [49127161833](https://github.com/blobbyofficial/fartclock/actions/runs/49127161833), and Windows package PR CI [49127161847](https://github.com/blobbyofficial/fartclock/actions/runs/49127161847). These final runs include the documentation refresh and revalidate the same source workflow/package changes. The candidate preparation path re-runs the creator sound importer and installer-component checks; publication uses pinned `actions/download-artifact` v8.0.2 with digest mismatch set to `error`, then verifies every candidate file. This change is ready for review in [PR #15](https://github.com/blobbyofficial/fartclock/pull/15) but remains on `development` until merged; `main` is unchanged and currently unprotected. The repository has no branch rulesets. The `github-pages` environment's required-reviewer protection is still an owner settings check. No candidate, release or Pages deployment has been created.

## Antivirus and code signing

Builds are not packed or obfuscated. The Finder is a normal Windows GUI executable and does not attempt to hide, persist, disable security software or change its own file. These choices improve transparency but cannot guarantee that every antivirus product will accept a new unsigned binary. A production release should be signed with a legitimate code-signing certificate and published with checksums. False-positive reports should be sent to the relevant security vendor; do not bypass or disable antivirus protection.

## Assets

The existing website FartClock icon is the approved canonical product icon. The host tray, Finder, installer, Start Menu shortcut and website favicon use the shared icon assets, with ICO/SVG and embedded-copy parity checked in CI. Four creator-supplied sound effects are committed as mono 22.05 kHz PCM-16 WAVs in `assets/sound-library/`. Fart 1 is the intended fresh-install default; `assets/default.wav`, `internal/builtins/default.wav` and `assets/sound-library/Fart 1.wav` are byte-identical (SHA-256 `5777af9836056c3f04764a96e8ecb2cb798a0b96bbfa60c87a4962d1729cc33e`). Asset commit: [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a). The regular Windows package workflow enforces `check-assets.ps1 -RequireSoundLibrary`. The latest paired Linux CI [49116458567](https://github.com/blobbyofficial/fartclock/actions/runs/49116458567) and Windows package CI [49116458556](https://github.com/blobbyofficial/fartclock/actions/runs/49116458556) passed on `909da0f`; Windows re-ran the real-WAV asset gate and installer lifecycle checks along with package/checksum and unpublished preview-manifest validation. These are hosted automated checks, not physical playback or listening tests. No public release has been published.


## Troubleshooting

### Additional sound effects are missing

The installer includes an **Additional sound effects (4 WAV files)** component, selected by default. On the component-selection screen, make sure it remains ticked. The per-user sound-library directory is `%APPDATA%\FartClock\sounds`. Re-running Setup with the component selected adds missing bundled files but does not overwrite files already in that directory or remove them during uninstall.

The original creator audio is now committed to the repository; no further handoff ZIP import is required for the current development head. Physical listening and audio-device/runtime QA remain deferred until after the first preview under the owner-approved testing sequence, and must be completed before a stable release.

## Release gate

Before publishing the first preview alpha, complete the pre-release implementation, security, automated CI/package and owner-approval gates in `docs/RELEASE-CHECKLIST.md`. Physical Windows, audio/tray/session, clean-machine installer, second-device discovery and Defender/SmartScreen checks are deliberately post-publication tasks and must be completed before any stable release. The alpha must remain clearly labelled unvalidated; remote control stays disabled over plain HTTP.


## Development

FartClock now has one active development workstream with full-project ownership. The previous multi-developer assignments and per-developer checklists have been retired.

- [Master developer assignment](docs/MASTER-DEVELOPER-ASSIGNMENT.md)
- [Master development status and task tracker](docs/MASTER-DEVELOPMENT-STATUS.md)
- [Single-developer workflow](docs/DEVELOPMENT-WORKFLOW.md)
- [Branch consolidation record and historical integration audit](docs/BRANCH-CONSOLIDATION.md)
- [Project readiness checklist](docs/PROJECT-READINESS-CHECKLIST.md)
- [Release checklist](docs/RELEASE-CHECKLIST.md)
- [UI/UX design system](docs/UI-UX-DESIGN-SYSTEM.md)

All ongoing development work must start from and be committed to `development`. Keep `main` as the default/release-integration branch; promote reviewed, CI-passing development changes into `main` through a pull request. Do not commit routine development work directly to `main` or recreate the retired multi-developer workstreams. Public releases and production deployments still require explicit project-owner approval.
