# FartClock

FartClock is a small Windows tray utility for scheduled WAV playback, user-defined input triggers and a local dashboard. The application is designed as a single Windows process: it does not install a background service, use Electron, or require a remote account.

> **Development status:** public source project in active development. There is no published alpha yet. Do not install or distribute development builds as a validated release; complete the release checklist and physical Windows test plan first.

## First alpha scope

The intended first alpha is a **host-only Windows tray application with a dashboard on the host computer**. Remote LAN dashboard control, pairing and phone-as-controller support are deferred until a secure HTTPS/certificate-trust design is implemented and tested. Finder is discovery-only in this release; finding a host does not grant access or control. Remote-control endpoints must be disabled and fail closed in the alpha.

Current development builds are not equivalent to that intended alpha: the dashboard does not authenticate individual controllers, and a device on an allowed local subnet may be able to control the host. Keep development builds on a trusted private network, do not forward their ports, and do not treat Finder discovery as a security boundary.

## Current verification status

See [`docs/DEVELOPMENT-STATUS.md`](docs/DEVELOPMENT-STATUS.md) for the exact checks completed in the current build environment and the remaining Windows/GitHub release blockers.

## Release readiness

The end-to-end public-alpha checklist is maintained in [docs/PROJECT-READINESS-CHECKLIST.md](docs/PROJECT-READINESS-CHECKLIST.md). It separates implemented source features from Windows hardware/network verification and release blockers.

## Intended download roles

The two Windows downloads have separate purposes:

- **Victim — `FartClock-Setup.exe`:** installs the host tray application, local dashboard and required host assets. It does not install Finder.
- **Villain — `FartClock-Finder.zip`:** contains the standalone Finder executable, its icon and a `VERSION.txt` matching the release version. It does not install or start the host application.

To run Finder, extract the **entire** ZIP into one folder and launch `FartClock-Finder.exe` from there. Keep the included `assets` folder beside the executable; moving the EXE on its own breaks the relative icon asset path.

The Windows build workflow produces these files as CI artifacts for validation. CI artifacts are not public releases. The website keeps both downloads disabled until an approved GitHub release contains the two expected packages and `SHA256SUMS.txt`. There is currently no public alpha.

Finder is discovery-only in the first alpha. It may identify a host, but discovery does not pair a controller or enable remote dashboard control. Remote LAN control and pairing are deferred; the first alpha must keep those endpoints disabled and fail closed. The current development dashboard remains unauthenticated on the local subnet, so do not expose development builds to untrusted networks.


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

Validate the public website and update manifests before building or changing release metadata:

```powershell
node scripts/check-website.mjs
node scripts/check-release-workflow.mjs
node --test scripts/test-site-release-loader.mjs
node --test scripts/test-release-manifest.cjs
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

## Runtime behaviour

- Starts at user sign-in using a normal per-user Windows `Run` entry.
- Lives in the Windows notification area; there is no normal main window.
- A named mutex prevents accidental duplicate instances.
- Uses a single scheduler timer and no recurring network polling.
- The dashboard listens on TCP port `47821` and is restricted to the host's actual local subnets.
- Local discovery uses UDP port `47822`; `.local` name resolution is attempted through mDNS on UDP port `5353`.
- Each installation has a persistent unique mDNS hostname (`http://fartclock-<id>.local:47821`). The name is derived from the saved installation ID, so it stays stable after app/device restarts and DHCP address changes, and separate FartClock computers do not collide. If the local network blocks mDNS, the Windows Finder can discover the host and open its LAN IP address.
- The keyboard trigger uses `RegisterHotKey`, not a keylogger or low-level keyboard hook. It receives only the configured hotkey. Windows reserves that exact key while the trigger is enabled, so choose a key that will not disrupt normal typing (prefer a function key). The mouse hook is installed only while mouse triggers are enabled.
- Uploaded sounds are local PCM WAV files only. Upload limits are 10 MB per file, 64 files and 100 MB total.
- The dashboard has no account login by design. Anyone with access to the same local subnet can control the app. Do not forward its ports or expose it to the internet.

## Updates

Update manifests are served from GitHub Pages. The dashboard offers three modes: manual checks; check at startup and wait for a dashboard confirmation; or automatically install a verified update during startup. Automatic installation is opt-in and may close/restart FartClock. Updates are not installed immediately when the mode is changed; the selected behaviour is applied on the next application start. The startup check runs asynchronously and does not block tray startup. The current installer is the only accepted update payload.

Manifest locations:

- `https://blobbyofficial.github.io/fartclock/updates/stable.json`
- `https://blobbyofficial.github.io/fartclock/updates/preview.json`

The updater accepts only HTTPS installer URLs hosted by GitHub release infrastructure, checks semantic versions, downloads at most 120 MB and verifies the SHA-256 digest before launching the installer. The installer is the only update payload. It uses Windows Restart Manager to close the running app during an upgrade and launches the updated app after installation. Uninstall is refused while the tray app is running. It preserves per-user settings and uploaded sounds. The release workflow is manual and is gated on the repository being public and an explicit `PUBLISH` confirmation; no release is created by ordinary pushes.

## Antivirus and code signing

Builds are not packed or obfuscated. The Finder is a normal Windows GUI executable and does not attempt to hide, persist, disable security software or change its own file. These choices improve transparency but cannot guarantee that every antivirus product will accept a new unsigned binary. A production release should be signed with a legitimate code-signing certificate and published with checksums. False-positive reports should be sent to the relevant security vendor; do not bypass or disable antivirus protection.

## Assets

The bundled sound and icon are provisional project assets. Replace them with the creator-supplied final sound and icon before the public alpha. The original user-provided attachments were not present in this working session, so they could not be restored into this source tree.

## Release gate

Before publishing an alpha, complete `docs/RELEASE-CHECKLIST.md`, test the installer and uninstaller on clean Windows 11 x64 devices, verify tray restart behaviour, check muted-volume restoration, validate mDNS and Finder across multiple networks, test monitor overlays and input triggers, and review Defender/SmartScreen results on a clean machine.


## Multi-chat development

Development is split into three independent workstreams so runtime, security/dashboard and release work can progress without overlapping edits:

- [Three-chat developer plan](docs/MULTI-CHAT-DEVELOPMENT-PLAN.md)
- [Developer 1 — Runtime & Windows checklist](docs/CHAT-1-RUNTIME-CHECKLIST.md)
- [Developer 2 — Security, networking & dashboard checklist](docs/CHAT-2-NETWORK-DASHBOARD-CHECKLIST.md)
- [Developer 3 — Website, installer & release checklist](docs/CHAT-3-RELEASE-WEBSITE-CHECKLIST.md)

Each chat has a dedicated branch, explicit path ownership, a copy-ready starter prompt and a pull-request handoff. These checklists do not replace the project-wide release gates.


## Next developer assignments

The current, evidence-based assignments for the four developer chats are in [docs/NEXT-DEVELOPMENT-ROUND.md](docs/NEXT-DEVELOPMENT-ROUND.md). Each developer should read only the section matching their number.
