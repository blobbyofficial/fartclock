# FartClock

FartClock consists of two separate Windows applications: the Victim host, which runs scheduled WAV playback and input triggers, and the Villain controller, which provides a separate interface for securely controlling an approved host. Each app is a normal, self-contained desktop process; neither requires a cloud account or installs a Windows service.

> **Development status:** preview `0.1.0-alpha.1` has been published and is explicitly unvalidated. Do not mistake current development builds or CI artifacts for validated public downloads. The standalone Villain controller and secure host transport are being developed on `development`; physical two-computer, Windows and network QA remain outstanding and must pass before a stable release.

## Supported platforms

Victim and Villain target currently serviced Windows 11 x64 releases. See [System requirements](docs/SYSTEM-REQUIREMENTS.md) for supported editions, hardware requirements, per-app needs and network boundaries.

## FartClock Villain distribution

Villain will remain a **portable ZIP** for its initial standalone release; it does not have a separate installer or automatic updater. The package includes its own `README.txt` with installation, shortcut, manual update and removal instructions. See [the portable package guide](docs/VILLAIN-PORTABLE-README.txt). Optional Villain start-at-sign-in is off by default and can be enabled separately from the Victim setting; disable it before removing or moving the portable folder. The controller's saved hosts and protected vault remain in the current user's application-data folder when the program ZIP is replaced or removed. The Updates page inside Villain manages the connected Victim host, not Villain itself.

## First alpha scope

The published `0.1.0-alpha.1` preview is **host-only**: the Victim dashboard runs on the host computer, and its legacy Finder companion only discovers hosts. Finding a host does not grant access or control. The new Villain controller is a separate Windows application with its own tray, local interface server and bundled UI. It is not served by the Victim.

The published alpha uses the original HTTP-only host and does not support remote pairing or control. The current `development` branch adds a separate HTTPS API listener on TCP `47823`, while keeping the host dashboard on its host-only HTTP listener (TCP `47821`). Controller discovery remains on UDP `47822`. The Villain connects directly to the host IP from a validated discovery response while checking the host's advertised certificate identity and SHA-256 pin. Remote control must remain disabled until the host owner enables it and approves a pairing request after both devices display the same TLS-derived code. These development changes are not yet a validated release; do not expose the ports to the public internet or forward them. The legacy Finder included in alpha.1 remains discovery-only. Do not expose development builds to untrusted networks or forward their ports.

## Current verification status

See [`docs/MASTER-DEVELOPMENT-STATUS.md`](docs/MASTER-DEVELOPMENT-STATUS.md) for the live progress tracker, exact checks completed and remaining release gaps. [`docs/DEVELOPMENT-STATUS.md`](docs/DEVELOPMENT-STATUS.md) is a historical evidence snapshot.

## Release readiness

The end-to-end public-alpha checklist is maintained in [docs/PROJECT-READINESS-CHECKLIST.md](docs/PROJECT-READINESS-CHECKLIST.md). It separates implemented source features from Windows hardware/network verification and release blockers.

For visitors and testers, see the [FartClock Help & FAQ](https://blobbyofficial.github.io/fartclock/help.html) for the published alpha scope, Windows support, local-network troubleshooting, secure pairing, privacy, sounds, updates and uninstall guidance.

## Project layout

- `cmd/fartclock` — Windows tray application entry point.
- `cmd/fartclock-villain` — standalone Windows controller application.
- `cmd/fartclock-finder` — legacy discovery-only utility retained for compatibility.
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
go build -trimpath -ldflags="-H=windowsgui -X main.version=0.0.0-dev" -o build/FartClock-Villain.exe ./cmd/fartclock-villain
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

The network details below describe the current `development` source, not the published `0.1.0-alpha.1` behaviour. The Victim dashboard and host-management routes remain local to the host. Only the dedicated HTTPS listener exposes the allow-listed remote controller API. Discovery is informational only; controller access requires a matching TLS verification code, explicit host approval and a saved certificate pin.


- Can start at user sign-in through a normal per-user Windows `Run` entry when **Start with Windows** is enabled. That preference is off by default on a fresh install.
- Lives in the Windows notification area; there is no normal main window.
- A named mutex prevents accidental duplicate instances.
- Uses a single scheduler timer and no recurring network polling.
- Playback is single-instance: a manual Play request is rejected while another sound is active; the dashboard disables Play while starting/playing and updates its state until playback ends.
- If a scheduled tick arrives during a sound, that tick is skipped rather than queued or overlapped. The scheduler records one skip event for that playback and re-arms using the configured interval after the audio worker finishes. Intervals are scheduling targets, not exact deadlines: Windows load, sleep/resume, clock or time-zone changes and audio-device startup/response can delay playback. Victim recalculates its next wait after Windows time/settings/resume notifications, but does not replay missed ticks in a burst. A 1 ms interval is therefore a requested timer cadence, not a promise of one complete audible sound every millisecond; Windows timer and audio-device timing are not real-time guarantees.
- The host dashboard listens on TCP `47821` and remains host-only. In current development builds, remote controller APIs listen separately on HTTPS TCP `47823`; only TLS 1.2 or newer is allowed. The local UDP discovery responder uses port `47822` and advertises the secure endpoint only when its listener is available.
- Local discovery uses UDP port `47822`; `.local` name resolution is attempted through mDNS on UDP port `5353`.
- Each installation has a persistent unique mDNS hostname (`fartclock-<id>.local`). The hostname is derived from the saved installation ID. Villain keeps the discovered source IP for transport and uses the mDNS hostname only for the TLS identity and HTTP Host header; arbitrary addresses from the discovery payload are not trusted.
- The keyboard trigger uses `RegisterHotKey`, not a keylogger or low-level keyboard hook. It receives only the configured hotkey. Windows reserves that exact key while the trigger is enabled, so choose a key that will not disrupt normal typing (prefer a function key). The mouse hook is installed only while mouse triggers are enabled.
- Uploaded sounds are local PCM WAV files only. Upload limits are 10 MB per file, 64 files and 100 MB total.
- The local host dashboard and the Villain local interface do not require cloud accounts. Villain serves its own bundled interface from a loopback-only ephemeral port on the controller PC; it does not proxy arbitrary URLs and never loads the Victim's dashboard. Saved controller credentials are protected with Windows DPAPI. Host-side remote control defaults off, and disabling it or revoking a paired device must immediately deny subsequent requests. Do not forward any FartClock ports or expose them to the internet.



## First-run defaults in the current development build

The Victim's first-run guide shows the **actual saved settings on this computer** and provides direct links to review Schedule, Sound Library, Triggers, Startup and Screen & audio. Opening a review page does not change a setting by itself. Finish setup with **Keep these settings**, or skip the guide while keeping the existing values.

On a fresh install, the starting defaults are:

- **Master playback:** enabled.
- **Timed schedule:** enabled, one sound every 60 minutes, using `default.wav`. The first scheduled sound is not immediate; the configured interval must elapse. Timed playback is separate from the global manual/event cooldown and hourly cap.
- **Startup at sign-in:** disabled. FartClock starts when launched manually unless **Start with Windows** is explicitly enabled in Startup settings.
- **Optional event triggers:** all 12 are disabled, including keyboard, mouse, Windows-session, idle/resume and application start/exit triggers.
- **Global limits:** up to 8 manual/event sounds per hour and a 30-second global cooldown between manual/event sounds. A per-trigger cooldown can add more spacing; it cannot bypass these global limits.
- **Effects:** screen tint is enabled at 9% opacity during playback and volume protection is enabled.
- **Quiet hours:** disabled until configured.

The guide's summary updates for existing saved settings too, so it does not assume an upgraded installation still has fresh-install defaults. Remote control remains off until a host owner enables it and approves a securely paired Villain controller.

## Windows and application event triggers

The optional Windows and application event triggers are configured on the **Victim** computer. They all start off. Their detailed behaviour and limitations are documented in the [Windows and application event trigger guide](docs/WINDOWS-EVENT-TRIGGER-GUIDE.md).

- **Startup and sign-in:** The separate **Start with Windows** preference controls whether FartClock launches automatically at sign-in. **The Grand Entrance** plays on that automatic launch; **The Main Character Arrives** is a separate sign-in sound on the same launch. Enabling both can intentionally play both sounds. Manual launches have their own optional trigger.
- **Session lock and unlock:** Optional events fire on changes to the current Windows user session's locked/unlocked state.
- **Idle and activity resumed:** The idle threshold defaults to five minutes and can be set from 30 seconds to 24 hours. Each trigger fires once when the state crosses the threshold. Monitoring uses only Windows' aggregate last-input time.
- **Application start and exit:** Only executable names in the selected watch list are monitored. Exclusions win; the first process snapshot is a baseline. The monitor samples every two seconds only while an application event trigger and a watch list are enabled.
- **Sign-out, shutdown and restart:** **The Final Fartwell** makes a best-effort attempt only after Windows confirms that the session is ending. Windows may stop the app or audio before the sound finishes; FartClock never delays shutdown.

Every event still obeys master Disable, pause, quiet hours, single-playback, global rate limits and its own optional cooldown. Keyboard and idle monitoring do not record typed text or input coordinates; application monitoring does not collect window titles, command lines or document contents.


## Trusted devices, revocation and recovery

Trusted-device actions are host-local controls in the Victim's **Devices** page:

- **Rename** changes only the label shown on the host. It does not rotate the device ID, replace credentials or change access.
- **Revoke** removes that controller's approval immediately and ends its current remote session. The controller must submit a new pairing request and receive host approval before reconnecting.
- **Revoke all** removes every approved controller and cancels pending pairing requests. Every controller must pair and be approved again.
- **Disable remote control** blocks remote sessions but leaves the approval list intact. Use **Revoke** or **Revoke all** when you intend to remove approvals.
- **Reset trust store** is a recovery action shown only when the host cannot read its local trust data. It permanently clears all paired-controller approvals and pending requests, leaves remote control disabled and requires every controller to pair again. It cannot be undone; use it only when the trust data is unreadable or corrupt.

In Villain, **Forget** removes only the saved credential from that Villain installation; it does not revoke the controller on the Victim host. Use **Log out** while connected to remove the host-side browser/controller credential, or revoke the device from the Victim's Devices page.

## Updates

Update manifests are served from GitHub Pages. The dashboard offers three modes: manual checks; check at startup and wait for a dashboard confirmation; or automatically install a verified update during startup. Automatic installation is opt-in and may close/restart FartClock. Updates are not installed immediately when the mode is changed; the selected behaviour is applied on the next application start. The startup check runs asynchronously and does not block tray startup. The current installer is the only accepted update payload.

Manifest locations:

- `https://blobbyofficial.github.io/fartclock/updates/stable.json`
- `https://blobbyofficial.github.io/fartclock/updates/preview.json`

The updater accepts only the canonical HTTPS stable/preview feeds, rejects untrusted manifest redirects and verifies that the manifest version matches its selected channel (stable versions in the stable feed; prereleases in the preview feed). Installer URLs and redirects are restricted to this project's GitHub release infrastructure; downloads are capped at 120 MB and the SHA-256 digest is checked before launch. The installer is the only update payload. It uses Windows Restart Manager to close the running app during an upgrade and launches the updated app after installation. Uninstall is refused while the tray app is running. Ordinary uninstall preserves per-user settings and uploaded sounds; an interactive uninstall offers an additional cleanup choice with **No** selected by default. Choosing Yes removes only %APPDATA%\FartClock; silent uninstall keeps user data unless the explicit /PURGEUSERDATA switch is supplied. No release is created by normal pushes or by the website-only workflow.

The release process is deliberately split into two owner-only runs. **Prepare** builds the versioned Windows installer, separate Villain ZIP, checksums, release notes and unpublished updater-manifest candidate, then uploads those files as a versioned CI artifact attached to that run; it does not create a tag/release, change the update feed or deploy the website. The owner inspects the exact candidate. **Publish** then requires the owner to enter that preparation run ID and the exact `PUBLISH` confirmation. It rejects candidates from stale source commits and rechecks candidate files, hashes, version, notes and provenance before publishing. The GitHub release tag is pointed at and checked against the candidate's exact source commit. Only a successful publish run can update the feed and deploy Pages. The release-workflow implementation at `09b23d60e3ff50abbd463ecfe8c4e7084008ff53` passed Linux push [49126760622](https://github.com/blobbyofficial/fartclock/actions/runs/49126760622), Windows package push [49126760616](https://github.com/blobbyofficial/fartclock/actions/runs/49126760616), Linux PR [49126767336](https://github.com/blobbyofficial/fartclock/actions/runs/49126767336), and Windows package PR [49126767343](https://github.com/blobbyofficial/fartclock/actions/runs/49126767343). Subsequent documentation refreshes on the same PR also passed Linux and Windows CI. Candidate preparation reruns the creator sound importer and installer-component checks; publication uses pinned `actions/download-artifact` v8.0.2 with digest mismatch set to `error`, then verifies every candidate file. The release workflow and publication safeguards were merged through PR #15. The standalone Villain implementation and its package are in [PR #16](https://github.com/blobbyofficial/fartclock/pull/16) on `development`; no `0.1.0-alpha.2` candidate has been prepared. The repository has no branch rulesets. The `github-pages` environment's required-reviewer protection is still an owner settings check. No candidate, release or Pages deployment has been created.

## Antivirus and code signing

Builds are not packed or obfuscated. The Villain is a normal Windows GUI executable and does not attempt to hide, persist, disable security software or change its own file. These choices improve transparency but cannot guarantee that every antivirus product will accept a new unsigned binary. A production release should be signed with a legitimate code-signing certificate and published with checksums. False-positive reports should be sent to the relevant security vendor; do not bypass or disable antivirus protection.

## Assets

The existing website FartClock icon is the approved canonical product icon. The host and Villain tray icons, native Windows EXE resources, installer, Start Menu shortcut and website favicon share that artwork. The SVG copies embed the canonical 256px artwork from the ICO, and CI extracts the icon resources from both Windows executables to verify the embedded images against the canonical asset. Four creator-supplied sound effects are committed as mono 22.05 kHz PCM-16 WAVs in `assets/sound-library/`. Fart 1 is the intended fresh-install default; `assets/default.wav`, `internal/builtins/default.wav` and `assets/sound-library/Fart 1.wav` are byte-identical (SHA-256 `5777af9836056c3f04764a96e8ecb2cb798a0b96bbfa60c87a4962d1729cc33e`). Asset commit: [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a). The regular Windows package workflow enforces `check-assets.ps1 -RequireSoundLibrary`. The latest paired Linux CI [49116458567](https://github.com/blobbyofficial/fartclock/actions/runs/49116458567) and Windows package CI [49116458556](https://github.com/blobbyofficial/fartclock/actions/runs/49116458556) passed on `909da0f`; Windows re-ran the real-WAV asset gate and installer lifecycle checks along with package/checksum and unpublished preview-manifest validation. These are hosted automated checks, not physical playback or listening tests. The only published release remains the original, unvalidated `0.1.0-alpha.1`; no Villain-enabled `0.1.0-alpha.2` candidate has been prepared.


## Troubleshooting

### Additional sound effects are missing

The installer includes an **Additional sound effects (4 WAV files)** component, selected by default. On the component-selection screen, make sure it remains ticked. The per-user sound-library directory is `%APPDATA%\FartClock\sounds`. Re-running Setup with the component selected adds missing bundled files but does not overwrite files already in that directory or remove them during uninstall.

The original creator audio is now committed to the repository; no further handoff ZIP import is required for the current development head. Physical listening and audio-device/runtime QA remain outstanding after the first preview under the owner-approved testing sequence, and must be completed before a stable release.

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
