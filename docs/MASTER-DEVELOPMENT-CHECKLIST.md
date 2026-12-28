# FartClock — Master Development Checklist

**Status:** Active implementation backlog  
**Active branch:** `development`  
**Development PR:** [#36](https://github.com/blobbyofficial/fartclock/pull/36) → `development` (open; not yet integrated).  
**Separate main integration PR:** [#16](https://github.com/blobbyofficial/fartclock/pull/16) → `main` (open).  
**Last consolidated:** 27 December 2026

This is the single consolidated feature-development queue for FartClock. It combines the unfinished product work and proposed features recorded in `MASTER-DEVELOPER-ASSIGNMENT.md`, `MASTER-DEVELOPMENT-STATUS.md`, `PROJECT-READINESS-CHECKLIST.md`, `VILLAIN-APP-ARCHITECTURE.md`, `UI-UX-DESIGN-SYSTEM.md`, and the release documentation. It also makes a small number of directly useful improvements explicit where the existing documents only described them generally.

For the product-level acceptance map split by **Victim**, **Villain** and their shared connection, use the companion [Two-Application Product Completion Checklist](TWO-APP-COMPLETION-CHECKLIST.md). It distinguishes implementation present on the development base or an open development-targeted PR from outstanding physical QA and release gates. The 20 December implementation batch completed the protected Villain vault recovery path, saved-host refresh/forget flow, bounded proxied responses and heartbeat freshness UI. PR #36 adds explicit saved/discovered/offline/untrusted host-picker states with strict HTTPS identity gating; tests multiple saved-host credential and heartbeat isolation; protects unsaved settings on manual refresh, disconnect and logout; and fixes concurrent event-debounce timestamp ordering. Its latest application-code head `77a50f2` passed Linux CI and Windows package CI. The companion checklist keeps per-host settings and physical two-computer validation open.

## How to use this checklist

- Work from the top of the **Feature implementation queue**, in priority order. Keep implementation and its narrow regression tests together.
- `[x]` means the implementation exists in the current development source. It does not automatically mean physical Windows/network QA has passed.
- `[ ]` means unfinished. Do not mark it complete because a placeholder or disabled control exists.
- Record CI/build verification separately from physical/manual validation.
- Known bug investigations, broad bug fixing, deployment, merging to `main`, and release publication are deliberately kept out of the feature implementation queue. They belong to the later phases below.
- No development item authorises a release, website deployment, PR merge or change to `main`. Those remain explicit owner-approved actions.

## 0. Existing foundation — implementation already present

- [x] Windows Victim tray application, local dashboard and settings API.
- [x] Persistent settings, safe defaults, validation, backup recovery and legacy interval migration.
- [x] Fixed/random scheduler, long intervals, quiet hours, temporary pause, master disable, manual cooldown and hourly cap. Live-timer regression tests cover fixed interval reset, random interval execution, paused scheduling, manual resume, automatic pause expiry, quiet-hours suppression/wake-up, master disable/enable and rapid successive interval changes.
- [x] Add a Windows scheduler resynchronisation path for `WM_TIMECHANGE`, `WM_SETTINGCHANGE` and resume broadcasts. Victim forwards the notifications to the core scheduler; unit tests cover Windows message recognition, host-only routing and pending-timer reset. Villain does not forward host scheduler notifications.
- [ ] Physically verify real sleep/hibernate/resume, wall-clock adjustments, timezone transitions and long idle behaviour on supported Windows versions.
- [x] Non-overlapping playback, bounded Activity history and structured playback attribution.
- [x] Keyboard hotkey using `RegisterHotKey`; mouse trigger hook installed only while enabled; foreground-app allow/exclusion filtering.
- [x] WAV validation, upload quotas, sound preview/select/delete and creator sound library.
- [x] Volume/mute protection and optional screen-tint effect.
- [x] Host-local dashboard and host-only management routes; secure defaults and cross-origin/Host checks.
- [x] Separate Villain process, tray, loopback-only UI, DPAPI-protected token vault and standalone package.
- [x] LAN discovery, dedicated HTTPS controller API, certificate pinning, matching TLS verification code, explicit host approval and credential revocation.
- [x] Trusted-device inventory, rename, individual/all-device revocation and trust-store recovery.
- [x] Authenticated host heartbeat every 10 seconds, in-memory 30-second liveness window, and Connected/Connecting/Reconnecting/Offline UI states.
- [x] Separate Victim/Villain build outputs, installer/release workflow safeguards, checksums and preview/stable feed separation.
- [x] Canonical dashboard source/embedded asset synchronisation and UI design-system baseline.

## 1. Trigger-system foundation — highest-priority feature work

The current feature set is primarily keyboard, mouse and timed scheduling. Build a shared, explicit system-trigger model before adding the remaining event sources.

- [x] Define a typed configuration for all 12 supported event triggers, with every trigger disabled by default. Tests verify the complete ID catalog, default-off state, explicit opt-in, master-disable override, per-ID Activity labels, partial-file migration and safe override validation.
- [x] Give each trigger its own enable/disable control and preserve its settings across upgrades. Keyboard/mouse retain their dedicated compatibility switches and migration mirrors those authoritative values into the typed trigger map; the other OS/application triggers use their own typed enable flag. Partial settings migration preserves explicit opt-ins, custom sounds and cooldowns while defaulting missing triggers off.
- [x] Add optional per-trigger sound selection, with an empty selection inheriting the global sound. The trigger settings panel exposes a sound selector for every typed event.
- [x] Add optional per-trigger cooldown and event debounce; validate bounds and prevent one OS event from causing duplicate playback. Cooldowns are bounded to 0–3600 seconds and applied in the core; OS state monitors emit one event per transition.
- [x] Route every typed trigger through the same locked core playback policy: master disable, pause, quiet hours, single-instance playback, global limits, per-trigger cooldown, per-trigger debounce and sound availability. A table-driven test dispatches all 12 supported trigger IDs through the keyboard, mouse or typed-event path and verifies one completed playback with its expected Activity attribution; policy matrix and concurrency regression tests cover the shared gates.
- [x] Ensure queued events are rechecked against the latest saved settings at the point playback is reserved. Core tests cover a queued trigger disabled before dispatch and a changed per-trigger sound override; mutable settings are deep-copied at manager boundaries.
- [x] Record clear Activity source/trigger labels and outcomes without storing typed text, mouse coordinates, window titles, document contents, controller secrets or unnecessary process details. Victim and Villain show the structured source, trigger, sound, controller, reason and one of six explicit playback outcomes.
- [x] Keep the existing global sound, global manual/input cooldown and hourly limit as sensible fallbacks; explain the interaction between global and per-trigger controls. Victim and Villain now both state that per-trigger sound overrides inherit the global selection, per-trigger cooldowns add spacing rather than bypassing the global cooldown/hourly cap, and timed scheduler events are not clamped by those manual/input limits. Villain's complete event-trigger editor and remote persistence are covered by [PR #20](https://github.com/blobbyofficial/fartclock/pull/20); Linux CI [50790697817](https://github.com/blobbyofficial/fartclock/actions/runs/50790697817) and Windows package CI [50790697781](https://github.com/blobbyofficial/fartclock/actions/runs/50790697781) passed.
- [x] Add Go/configuration regression tests for defaults, migration, invalid values, disabled triggers, overrides, cooldowns, debounce, queued events and settings changes during active playback. Tests cover a 32-call concurrent duplicate burst, distinct event types racing for the single playback slot, a queued event rechecked after a settings save, and a trigger sound changed while an earlier playback remains active. All four Linux/Windows push/PR workflows, including race detection, pass.

## 2. Additional Windows and application triggers

All of these are proposals already recorded in the project readiness checklist. Implement them independently, visibly and opt-in; do not enable any of them by default.

### Windows/application startup and session

- [x] **The Grand Entrance — Windows startup:** implemented using the existing per-user Windows Run `--background` argument. The trigger is off by default, and its manual application-launch option is a separate opt-in. It uses the core playback policy and records distinct Activity attribution.
- [x] Add a separate option controlling whether the startup sound also plays on every manual application launch/restart. The option remains disabled unless the Windows startup trigger is enabled, and both options default off.
- [x] **The Main Character Arrives — user sign-in:** implemented as a distinct opt-in event when Windows launches this user's FartClock instance with the per-user startup argument. It has its own Activity label and setting; manual launches do not emit it. Enabling it together with The Grand Entrance intentionally allows both sounds.
- [x] **The Return From Exile — session unlock:** implemented through `WTSRegisterSessionNotification` on the Victim tray window for the current Windows session. The event is non-polling, default-off, independently configurable and routed through the shared event trigger policy.
- [x] **Do Not Disturb — session lock:** implemented through the same event-driven Windows session notification path; default-off and independently configurable.
- [x] **The Final Fartwell — logoff/shutdown/restart:** implemented from confirmed `WM_ENDSESSION` on the Victim tray window. Cancelled shutdown requests do not trigger it; playback is best-effort and never delays Windows. The UI warns that Windows may terminate audio before completion.

### System activity

- [x] **The Abandoned Throne — idle detection:** implemented with Windows `GetLastInputInfo` and a one-second monitor active only while idle-related triggers are enabled. The threshold defaults to five minutes and is configurable from 30 seconds to 24 hours. No input content, keys, coordinates or history are collected.
- [x] **The Great Return — activity resumes:** implemented as a single idle-to-active state transition using the same threshold. Repeated input does not create duplicate events.

### Application activity

- [x] **Entering/Leaving the Chat — selected application start/exit:** implemented using Windows process snapshots every two seconds, only while enabled and an explicit watch list exists. Only selected executable basenames are counted; exclusions override the watch list.
- [x] Support choosing whether the selected application trigger fires on start, exit or both with independent default-off switches.
- [x] Do not collect window titles, document names, command-line arguments, file paths or application content. The monitor stores only in-memory counts for selected executable names.
- [x] Ensure process polling/event handling is bounded, low-resource, and does not create a high-CPU loop. Polling is capped at one process snapshot every two seconds and is skipped entirely when the relevant triggers or watch list are absent.

### Shared acceptance requirements

- [x] Group the trigger UI into **Input**, **Windows session**, **Application**, and **System state** categories. The dashboard uses accessible category headings and Chromium verifies that the trigger cards remain in their intended grid groups.
- [x] Let each trigger use its own sound or inherit the global sound.
- [x] Let each trigger use its own optional cooldown/debounce.
- [x] Keep global disable, pause and quiet hours as universal overrides.
- [x] Include the trigger identity and result in Activity. Both dashboards render source/trigger details and distinct Accepted, Started, Completed, Skipped, Blocked and Failed badges; Chromium, core and Villain renderer tests cover them.
- [x] Ensure one OS event cannot trigger twice, including Fast User Switching and sleep/resume transitions, at the source/code level. WTS lock/unlock broadcasts are state-deduplicated; idle/activity-resumed uses a single state transition; app start/exit uses process-count transitions; core per-trigger debounce prevents duplicate notification bursts. Windows unit tests cover repeated WTS state messages, Fast User Switching's distinct lock/unlock pair, stable process snapshots and idle transitions. Physical Fast User Switching and real sleep/resume remain manual QA.
- [x] Explain startup, login, lock/unlock, idle and shutdown behaviour in onboarding and help. Victim's expandable first-run guide and `docs/WINDOWS-EVENT-TRIGGER-GUIDE.md` now describe the distinct automatic-start/sign-in sounds, manual launch, WTS lock/unlock events, idle/resume threshold and privacy boundaries, selected executable monitoring, and best-effort session ending. README links to the guide. The normal host dashboard now opens Overview so first-run help is visible; tray Manage devices uses an explicit local `?view=devices` route. PR [#22](https://github.com/blobbyofficial/fartclock/pull/22) merged as `f517c40`; Linux CI [50794103390](https://github.com/blobbyofficial/fartclock/actions/runs/50794103390) and Windows package CI [50794103373](https://github.com/blobbyofficial/fartclock/actions/runs/50794103373) passed.
- [x] Add automated tests for each trigger's default-disabled state and event handling before it is exposed as a usable control. Tests cover all 12 IDs, explicit opt-in and master-disable override, distinct Activity labels, partial legacy/typed migration, per-ID validation limits and completed playback attribution.
- [x] Keep shutdown/logoff playback explicitly best-effort; never promise it will finish before Windows exits. `WM_ENDSESSION` dispatches only when Windows confirms the session is ending; cancelled shutdown is ignored. The tray queue send is non-blocking and deliberately drops the notification if the queue is full, so the window procedure never waits for audio or a consumer. Victim and Villain both warn that Windows may stop the sound before completion and that shutdown is never delayed. Windows-only tests cover cancelled/confirmed dispatch and a full queue; browser tests assert the warning in both apps. PR [#24](https://github.com/blobbyofficial/fartclock/pull/24) merged as `f855600`; Linux CI [50796197260](https://github.com/blobbyofficial/fartclock/actions/runs/50796197260) and Windows package CI [50796197192](https://github.com/blobbyofficial/fartclock/actions/runs/50796197192) passed.

## 3. First-run and Windows application experience

- [x] Add a concise first-run introduction explaining what FartClock does. Overview shows a non-blocking welcome panel on first run.
- [x] Explain the system-tray model and how to reopen the dashboard in the welcome panel.
- [x] Explain that optional keyboard, mouse, Windows and application triggers start off in the welcome panel.
- [x] Make first-run configuration explicit rather than surprising. The first-run panel now reports the actual saved playback, schedule, sound, Windows startup, event-trigger, rate-limit, quiet-hours and effects configuration; offers direct review routes for Schedule, Sound Library, Triggers, Startup and Screen & audio; and makes completion explicitly retain the reviewed settings without silently saving from navigation. Fresh Windows installs default to no auto-start until the user opts in, while upgrades preserve the existing Run-key choice. PR [#26](https://github.com/blobbyofficial/fartclock/pull/26) merged as `d79ce7d`; Linux CI [50801349799](https://github.com/blobbyofficial/fartclock/actions/runs/50801349799) and Windows package CI [50801349604](https://github.com/blobbyofficial/fartclock/actions/runs/50801349604) passed.
- [x] Explain that the dashboard is hosted locally by the Windows computer.
- [x] Explain secure Villain pairing, verification-code matching and host approval.
- [x] Keep the master Disable control on the normal Overview; the welcome panel is non-blocking and never covers it.
- [x] Include a Sound Library link and explain that Preview does not change the selected sound, schedule or completed-playback totals.
- [x] Explain that startup-at-sign-in is optional and configurable in Startup settings.
- [x] Make the welcome panel dismissible or completable; `onboardingCompleted` is persisted in the normal settings file and survives app/browser restarts.
- [x] Keep onboarding as a non-modal Overview panel so emergency disable, tray access and dashboard controls remain accessible.

## 4. Dashboard and interaction improvements

### Triggers and schedule

- [x] Group trigger settings by Input, Windows session, Application and System state.
- [x] Add per-trigger sound selection where appropriate; every typed trigger can inherit the global WAV or select its own library sound.
- [x] Add per-trigger cooldown/debounce where appropriate; each trigger accepts its own optional 0–3600 second cooldown.
- [x] Make interval unit/value visible in the Overview; the summary shows steady or random durations using human-readable units.
- [x] Explain schedule interval versus manual/input rate limits; global cooldown/hourly limits cover manual and event-triggered playback, while timed playback uses its own interval.
- [x] Explain that schedule intervals are best-effort targets, not exact deadlines or real-time guarantees. Both Schedule pages and the README disclose Windows load, sleep/resume and audio-device delays, and clarify that 1 ms is a requested cadence rather than one completed sound per millisecond.
- [x] Make random minimum/maximum values easy to compare using adjacent Minimum and Maximum controls.
- [x] Keep disabled controls visibly disabled and retain their saved selections. Victim's per-trigger sound/cooldown overrides now disable with their trigger while preserving saved values; Chromium regression coverage checks the dependent controls.
- [x] Explain which trigger caused a playback and why a trigger was blocked. Structured Activity shows the trigger label and policy reason; the Victim Chromium suite asserts the rendered keyboard trigger and quiet-hours block reason.

### Overview, devices and status

- [x] Show host identity, local/remote session, effective remote-control state, trusted-device count, current sound/playback, next scheduled time and meaningful error state.
- [x] Show trusted devices with last-seen time, expiry, device ID, rename and revoke controls.
- [x] Show live Connected/Offline status separately from historical last-seen.
- [x] Show controller Connecting, Connected, Reconnecting and Offline states.
- [x] Add a clear user-facing explanation and retry action when the selected host is unreachable. Villain shows an accessible connection notice with checks for the host, remote-control setting and trusted network, plus an immediate authenticated heartbeat retry; automatic retries continue independently.
- [x] Surface a restrained notification when a controller connection is lost and when it reconnects; notifications fire only on state transitions and do not repeat on each failed heartbeat.
- [x] Keep device renaming, revocation and trust-store actions explicit and understandable. Victim and Villain now explain the scope of Rename, Revoke, Revoke all, remote-access disable and recovery-only Reset trust store. Destructive confirmations identify the target, immediate session impact and re-pairing consequences; reset also has a busy/error state. Backend tests verify reset clears controllers, pending/approved requests and heartbeats, persists an empty disabled store; Chromium tests cover cancel and confirm paths for rename, revoke, revoke-all and trust reset. PR [#28](https://github.com/blobbyofficial/fartclock/pull/28) merged as `87bdfc7`; Linux CI [50857561868](https://github.com/blobbyofficial/fartclock/actions/runs/50857561868) and Windows package CI [50857561914](https://github.com/blobbyofficial/fartclock/actions/runs/50857561914) passed.

### Mobile/accessibility/responsive

- [x] Verify 320 px, 360 px, 390 px, tablet and landscape layouts in both Victim and Villain. Every visible dashboard view is exercised at 320×740, 360×800, 390×844, 844×390, 768×1024, 1024×768, 1280×900 and 1920×1080; tests assert matching orientation, no document/body horizontal overflow, no visible controls outside the viewport and 44 px minimum navigation hit areas. PRs [#30](https://github.com/blobbyofficial/fartclock/pull/30) and [#31](https://github.com/blobbyofficial/fartclock/pull/31) added the viewport sweeps; the 844×390 run exposed a remaining Schedule-card overflow, corrected in [#34](https://github.com/blobbyofficial/fartclock/pull/34) by stacking Schedule cards as well as their duration fields below 1120 px in both apps. PR #34 merged as `922311d`; Linux CI [51050478110](https://github.com/blobbyofficial/fartclock/actions/runs/51050478110) and Windows package CI [51050478125](https://github.com/blobbyofficial/fartclock/actions/runs/51050478125) passed. This is automated browser viewport coverage, not physical touch/DPI verification.
- [ ] Verify portrait/landscape orientation and window resize/zoom/DPI behaviour.
- [ ] Keep buttons comfortably tappable (target 40–44 CSS px where layout permits).
- [ ] Verify uploads on supported mobile browsers.
- [ ] Keep select controls and numeric inputs usable on touch screens.
- [ ] Ensure colour is never the only state indicator.
- [ ] Test long device names, sound names, addresses and errors.
- [ ] Keep focus visible, keyboard order logical, controls labelled and reduced-motion preferences respected.

## Implementation audit — 27 December 2026 (networking and reconnect acceptance)

The source-level heartbeat, offline recovery, bounded retry and manual retry/rescan items were cross-checked against the controller/host Go tests and Chromium coverage. Villain now also provides contextual local-network troubleshooting when a scan is empty or fails. These checks do not claim real Wi-Fi/Ethernet, firewall-profile, host-exit or two-computer QA; those remain in the physical verification checklist below.

---

## 5. Networking and controller experience

- [x] Host-local dashboard boundary, dedicated HTTPS controller API and TLS-pinned pairing are implemented in source.
- [x] Discovery is not authorisation; access requires matching verification codes and explicit host approval.
- [x] Heartbeat state is authenticated, process-owned and independent of the browser tab.
- [x] Review heartbeat CI results and add any missing regression coverage before calling the heartbeat task verified. Go regressions cover unauthorised/no-selection failure, host-owner remote-control disable/re-enable, transport outage with pairing retention and recovery, bounded retry timing, and immediate heartbeat after selecting a saved host. Linux CI and Windows package CI pass on the tested PR source.
- [x] Verify source-level offline reporting and live-state cleanup. Villain distinguishes host-owner-disabled access from transport failure and recovers only after an authenticated heartbeat; Victim clears live-heartbeat state on remote-control disable, one/all-device revocation, logout, trust reset, expiry pruning and TLS identity teardown. Go tests cover each host-side transition and a transport outage/recovery. A real host process exit/restart and network-loss timing remain physical two-PC QA.
- [x] Ensure automatic reconnection is bounded and understandable, with no credential loops or noisy rapid retries. The process-owned heartbeat uses a bounded retry schedule (10/15/20/25 seconds); `TestControllerHeartbeatRetryDelayIsBounded` checks the limits, and browser status polling backs off separately during outages.
- [x] Add a clear manual retry/re-scan path when a saved host is offline. The connected Villain notice exposes `Retry now` for an authenticated heartbeat; the host-selection gate retains offline saved hosts and exposes `Scan local network`. Chromium tests cover manual retry, host-disabled recovery, saved-host retention after a failed scan and scan-button recovery.
- [x] Provide useful, privacy-safe explanations when discovery does not find the host. Villain's expandable connection help explains the same trusted local-network requirement, guest Wi-Fi/client isolation/VPN causes and private-network firewall checks; it explicitly says a failed scan cannot identify the cause. Browser tests cover empty scans, scan errors and collapsed help when live hosts are available.
- [x] Preserve no-port-forwarding/no-public-internet guidance. Villain explains that the apps communicate directly on the trusted local network and need neither a cloud relay nor public internet access or router port forwarding; it tells users not to disable Windows Firewall.
- [ ] Keep Android/iOS browser use a separately tracked compatibility objective; do not claim it is supported until tested.

## Implementation audit — 27 December 2026 (sound library and playback acceptance)

The existing sound/playback implementation was checked against source and focused regressions rather than replaced unnecessarily. The five Section 6 items above are now marked complete because the built-in fallback, six Activity outcomes, one-off preview semantics, optional-effect failure isolation, file-count/storage quotas and atomic upload path are present and tested. This is source/CI evidence; physical audio output, device switching and real volume/mute restoration remain separate QA.

---

## 6. Sound, playback and system-effect improvements

- [x] Finish per-trigger sound inheritance and per-trigger sound choice through the shared trigger engine; core validation blocks unsafe names, and a missing stored sound remains visible until changed.
- [x] Keep default-sound restoration obvious and prevent deleting built-in/currently playing sounds. The built-in row shows `Restore default` when another sound is selected and never offers Delete; `SetCurrentSound` validates that the fallback exists, while `DeleteSound` rejects `default.wav`, the selected sound and a sound reserved by the active player. Core tests cover built-in, selected and in-progress preview protection; Chromium covers the Restore default label and absence of a default Delete control.
- [x] Make playback state distinguish accepted, started, completed, skipped, blocked and failed. The core records the six explicit result values and both dashboards render separate badges; core Activity tests verify accepted precedes started and completed/blocked attribution, while Chromium verifies all six visible result badges.
- [x] Keep preview separate from real playback totals and scheduling. `TestPreviewDoesNotConsumeScheduleQuota` and `TestVisualEffectPanicDoesNotPreventPlaybackOrPreview` verify preview is a one-off operation, does not increment completed-playback totals or consume scheduler quota, and remains separate from normal playback; the Sound Library explains this in the UI and Chromium checks the copy.
- [x] Keep optional visual tint failures isolated from audio playback. `runVisualEffect` catches an optional effect panic and records a warning without stopping the audio worker; `TestVisualEffectPanicDoesNotPreventPlaybackOrPreview` covers both normal playback and preview.
- [ ] Keep volume/mute restoration safe when devices change or playback fails.
- [x] Preserve sound library quotas and atomic upload/delete behaviour. Uploads enforce 10 MB per file, 64 files and 100 MB total, serialize concurrent uploads, validate PCM WAV before writing, use a same-directory temporary file with sync/close/rename, and clean failed temporary files. Go tests cover invalid/oversized/duplicate/concurrent/count/total-limit uploads and temp-file symlink protection; the UI explains limits and covers failed/cancelled/successful delete responses. Deletion is a guarded single-file remove, and the core prevents deleting the built-in, selected or currently playing sound.
- [ ] Verify all user-supplied audio is owned/licensed and suitable for distribution before a release.

## Implementation audit — 27 December 2026 (public Help and FAQ)

The public download page keeps its approved single-line Victim/Villain headline and adds only a small Help link. A separate `docs/help.html` page provides the two-app explanation, a four-step secure pairing overview, and FAQs for the published alpha.1 scope, Windows/platform support, local networking, pairing/approval, offline hosts, host-local operations, privacy, sound limits, Preview, app updates, data preservation and support. The help page has responsive, keyboard-accessible disclosures, a canonical URL and social metadata. Static website validation and a Chromium suite cover content, link safety, keyboard order, responsive widths and no-overflow behaviour. It explicitly states that Villain/pairing are unavailable in the published host-only alpha.1.

The extra “short, funny explanation” on each download word remains open deliberately: adding copy to the approved one-line landing page would undo its minimal layout. The separate Help page supplies the product explanation without cluttering the download choice.

---

## 7. Website and public information

### Victim/Villain landing page

- [x] Use the minimalist Victim/Villain role-selection headline (“Are you the victim or the villain?”) as the download introduction; preserve the approved one-line design.
- [x] Provide distinct Victim and Villain download choices as separate links on the role names. The alpha.1 Villain link remains disabled because the standalone controller is not in that release.
- [ ] Give each choice one short, funny explanation.
- [x] Explain that the Victim installs the host and Villain is a separate app that connects only after secure pairing and host approval. The public Help page explains the two roles and labels the secure controller workflow as development-only until an official release includes Villain.
- [x] Keep the page simple and fast; the current one-line design avoids clutter, unnecessary animation and fake download buttons.
- [x] Show the actual version/channel in the preview notice, and expose the real Windows compatibility and package size in the Victim link's accessible label and tooltip.
- [x] Keep alpha.1 accurately labelled as an experimental, host-only preview. Its real Victim installer is available; the legacy Finder is discovery-only and the Villain link stays disabled.
- [x] Never expose development builds or CI artifacts as public stable downloads; the release loader accepts only exact canonical assets from a public GitHub release.

### Supporting site content

- [x] Add a short “How it works” explanation. The four-step Help page covers Victim installation, Villain as a separate app, trusted local-network discovery, verification-code comparison and explicit host approval. It states that the steps do not apply to the published host-only alpha.1.
- [x] Add a FAQ covering phone support, local network requirements, custom sounds, pairing, privacy, troubleshooting, offline hosts, updates and uninstall. `docs/help.html` has expandable answers; static website checks and a real Chromium suite verify the content, disclosures and responsive layouts.
- [x] Explain that local control needs no cloud account or public remote-control relay. The Help page says the apps communicate directly over the trusted local network while distinguishing that downloads and online release checks still need Internet access.
- [x] Explain why a controller must be paired and approved. The Help page explains that discovery alone grants no access, pairing binds one controller installation to a host, the HTTPS identity/pin and matching verification code are checked, and the host owner explicitly approves the request.
- [x] Add privacy/security and support/contact routes. The Help page documents the event-monitoring privacy boundary, local Forget versus host-side revocation and links to the official GitHub issue tracker without asking users to publish secrets or pairing codes.
- [x] Link to official release notes and version history through the Help page's official Releases link; do not imply that development PR contents are available in the published release.
- [x] Verify responsive layout, keyboard access, favicon, social-preview/canonical metadata and link states through `scripts/check-website.mjs` and the Playwright Chromium website suite. The FAQ is tested at 320, 390, 768 and 1280 CSS-pixel widths with no horizontal overflow; responsive viewport checks are not a claim of native Android/iOS browser support.

## 8. Installer, packaging and upgrade experience

- [x] Separate Victim Windows installer and standalone Villain package are built by CI.
- [x] Make startup behaviour clear during install/first run. Inno Setup provides an explicit startup options page: new installs default to off and upgrades mirror the existing per-user Run preference. Victim and Villain Startup pages show the actual setting, explain the effect and provide an in-place Retry check when Windows cannot read the value. Chromium tests cover read failure, retry, failed write rollback and successful retry in both apps.
- [x] Keep installation per-user and avoid unnecessary administrator elevation. Inno Setup installs under `{localappdata}\\Programs\\FartClock` with `PrivilegesRequired=lowest`; `scripts/check-installer.ps1` statically guards both settings and the Windows package workflow compiles the installer.
- [x] Verify shortcuts, icons, filenames, version metadata and package contents in hosted Windows CI. The installer smoke test checks the exact Start Menu shortcut, the package checker validates separate Victim/Villain contents, and icon-parity checks extract and verify both embedded PE icons.
- [x] Verify normal uninstall preserves user settings and uploaded sounds. The hosted Windows installer smoke test checks settings, uploaded files and creator WAVs after silent uninstall; no broad application-data deletion is allowed.
- [x] Document an explicit user-facing cleanup option for users who also want to remove preserved settings and sounds. The interactive Inno uninstaller asks whether to permanently remove only `%APPDATA%\FartClock`, with **No** as the default; silent uninstall preserves data unless `/PURGEUSERDATA` is explicitly supplied. The Help page and README explain the choice. Windows installer smoke CI [52309788795](https://github.com/blobbyofficial/fartclock/actions/runs/52309788795) passed the explicit purge path and verified that a neighbouring application-data sentinel survived. The destructive test skips if `%APPDATA%\FartClock` existed before the test.
- [x] Avoid duplicate startup entries or shortcuts after upgrade. The app uses one named per-user Run value per product identity; the Windows installer smoke test verifies exactly one FartClock Start Menu shortcut after fresh install and after upgrade, and verifies that the existing startup preference is preserved or disabled according to the user's current choice.
- [ ] Make development packages unmistakably separate from public preview/stable packages.
- [ ] Keep package checksums and exact release asset links consistent.
- [ ] Keep the legacy alpha.1 Finder download unchanged until a future release is explicitly approved.

## 9. Diagnostics, performance and background resilience

- [x] Add a bounded host diagnostics export that excludes credentials, private sound contents, raw logs and local filesystem paths.
- [ ] Improve user-facing diagnostics for discovery, pairing, audio-device, startup and update failures without exposing secrets or unnecessary machine details.
- [x] Distinguish update download cancellation, failed Setup launch and verified installer launch. The host reports launch state explicitly, preserves the current installation on pre-launch failures, and the dashboard checks that state after aborting a request before telling the user whether Setup started.
- [ ] Make background operation and recovery more resilient after sleep/resume, network changes and display/session transitions.
- [ ] Keep idle CPU and memory usage low; avoid unnecessary polling or timers.
- [ ] Measure resource use during idle, frequent event triggers, active playback and sustained operation.
- [ ] Keep optional visual effects isolated from core playback.
- [ ] Make notifications useful, concise, dismissible and rate-limited.
- [ ] Review UI loading/empty/success/warning/error states for every feature.

## 10. Documentation and project hygiene

- [ ] Keep README feature claims aligned with actual implementation.
- [ ] Keep this master checklist updated after every completed feature.
- [ ] Keep `MASTER-DEVELOPMENT-STATUS.md` accurate after major implementation/verification milestones.
- [ ] Keep setup instructions beginner-readable and provide exact build/test commands.
- [ ] Document Victim/Villain package contents and distinguish the legacy alpha.1 Finder ZIP.
- [ ] Document all ports, firewall behaviour, network troubleshooting, pairing and revocation boundaries.
- [ ] Document default sound/schedule behaviour and every trigger's event source/limitations.
- [ ] Document shutdown/logoff best-effort behaviour and update-channel recovery.
- [ ] Keep secrets, local settings, test sounds, build output and development artifacts out of public releases.
- [ ] Review workflow permissions and third-party action versions.
- [ ] Keep ordinary pushes unable to publish releases; keep release approvals explicit and auditable.
- [ ] Keep repository description, topics, licence and support links accurate.

## 11. Optional improvement candidates — evaluate, do not add blindly

These are reasonable extensions from the existing improvement backlog. Add them only where they improve the product without unnecessary complexity.

- [ ] Better settings organisation and contextual explanations.
- [ ] A lightweight connection/network self-check for the host and controller.
- [ ] A clearer controller activity history showing recent connection and reconnection events without exposing IPs or credentials.
- [ ] A user-initiated export of a privacy-safe support bundle for the Victim and Villain apps.
- [ ] A simple in-app “what is happening?” status/help panel for common offline, muted, quiet-hours and disabled states.
- [ ] A restrained tray tooltip/status improvement for enabled, paused, disabled and active playback states.
- [ ] A resource-use budget and a regression check for idle CPU usage.
- [ ] A guided first-run setup that lets users preview the sound and explicitly choose startup/trigger settings.
- [ ] A mobile-friendly controller experience, only after the required browser/network compatibility work is completed.

## 12. Later phase — bug fixing and reliability hardening

**Do not turn this into a general bug hunt while feature implementation remains unfinished.** Keep narrow tests with new features, but start this dedicated phase only after the feature queue above is complete.

- [ ] Reproduce and address the existing BUG-001/BUG-002/BUG-003 physical Windows playback/timing/feedback checks recorded in the readiness checklist.
- [ ] Complete the remaining named bug/verification items in Section 2 of `PROJECT-READINESS-CHECKLIST.md`; preserve their IDs and evidence.
- [ ] Review ignored errors in startup, audio, discovery, tray and shutdown paths.
- [ ] Ensure errors are user-visible without exposing secrets or sensitive file-system details.
- [ ] Add regression coverage for every confirmed fix.
- [ ] Run race detection and address confirmed concurrency issues.
- [ ] Exercise repeated start/stop, enable/disable, rapid settings changes and concurrent dashboard operations.
- [ ] Verify shutdown waits for required audio-state restoration and safe cleanup.
- [ ] Verify optional tint failure never prevents audio playback.
- [x] Verify temporary files and stale installer downloads are safely cleaned up. Cleanup runs at startup and every six hours, is age-gated and confined to the updater's exact staging filename pattern, and rejects symlink/non-directory staging paths.
- [ ] Reconcile bug reports against real current source before changing code; do not "fix" already-resolved issues or weaken passing assertions.

## 13. Later phase — full verification and physical QA

**These tasks are not ordinary feature coding. They require real Windows machines, audio devices, network layouts or repository-owner access. They must be completed before stable release.**

- [ ] Run local Go tests/builds where a suitable local checkout/toolchain is available and record exact results.
- [ ] Run `go test ./...`, Windows-aware vet, race detector, Linux CI and Windows package CI.
- [ ] Verify canonical/embedded dashboard source parity and asset/installer checks.
- [ ] Test all supported WAV formats, malformed/empty/truncated files, long audio, multiple output devices, mute/volume restoration and device changes.
- [ ] Test tray click/double-click/menu/tooltip behaviour, Explorer restart, startup registration, duplicate launch, shutdown and session changes.
- [ ] Test all triggers with default-off, pause, quiet-hours, master-disable, cooldown, overlap and multiple-user-session conditions.
- [ ] Test dashboard keyboard navigation, focus, contrast, reduced motion, phone/tablet widths, zoom, DPI and physical assistive technology.
- [ ] Test same Wi-Fi, Ethernet/Wi-Fi combinations, multiple hosts, mDNS blocked, DHCP/IP changes, client isolation, guest Wi-Fi, firewall profiles, stale discovery and interrupted requests.
- [ ] Test certificate mismatch/change, wrong verification code, pending pairing cancel, approval, revocation, revoked-token rejection, reconnect and stale-heartbeat expiry using two Windows PCs.
- [ ] Test Android Chrome/Samsung Internet and iOS Safari; record compatibility rather than assuming it.
- [ ] Physically test clean Windows 11 standard-user installation, upgrade from the published installer, interrupted upgrade/rollback, update, uninstall and preservation. Hosted Windows CI now injects a failed Setup after host replacement, checks previous-executable restoration and user-data preservation, simulates a stale recovery copy on the next Setup, and verifies rollback-file cleanup; physical install/update/rollback QA remains outstanding.
- [ ] Review Defender/SmartScreen and submit any genuine false positive to the vendor; never ask users to disable protection.
- [ ] Review high-DPI product/tray/taskbar/icon rendering and physical audio loudness/clipping.
- [ ] Record Windows build, hardware, network layout, exact test and result for every physical check.

## 14. Final stable-release gate — explicitly later, not authorised now

- [ ] Complete the physical QA and defect fixes above.
- [ ] Complete independent security review and dependency/workflow review.
- [ ] Configure and verify a pull-request/check-required ruleset for `main`; prevent force pushes/deletion without weakening the release workflow.
- [ ] Configure and verify required-reviewer protection for the `github-pages` environment.
- [ ] Review PR #16 and obtain explicit owner approval before any merge to `main`.
- [ ] Reconcile README, security/privacy/FAQ/support copy and release notes with the actual shipped product.
- [ ] Build the exact stable candidate from the approved `main` commit; verify Victim/Villain binaries, installer, ZIP, hashes, manifests and links.
- [x] Verify an automated in-place upgrade from the exact published `v0.1.0-alpha.1` Setup asset. Windows CI downloads the release file, checks its pinned SHA-256, installs it and upgrades it with the current Setup while checking host replacement, startup preference and user-data preservation.
- [ ] Physically verify update/rollback from the previous public version on a clean Windows 11 standard-user installation and test the real update-feed launch path.
- [ ] Assess a legitimate Authenticode code-signing certificate; clearly disclose signature/publisher status if unsigned.
- [ ] Obtain explicit owner approval before release publication or website deployment.
- [ ] After publication, verify a fresh user can download, install, launch, use, update and uninstall using only the public instructions.
- [ ] Do not label FartClock stable until all stability, security, installation, support and physical QA requirements genuinely pass.

## Current execution pointer

The authenticated Villain heartbeat, first-run welcome panel, typed Windows/application event triggers, per-trigger sound/cooldown controls and grouped trigger settings are implemented on `development`. PR #36 remains open against `development` and contains additional proposed host-picker states with strict HTTPS identity gating, multi-host credential/heartbeat isolation coverage, unsaved-settings guards for refresh/disconnect/logout, and the core event-debounce mutex-ordering fix. Its latest fully verified application/site source head `866ce9d2351c87440e0ad3c4508261878fe9c691` passed Linux CI [52167903955](https://github.com/blobbyofficial/fartclock/actions/runs/52167903955) and Windows package CI [52167903924](https://github.com/blobbyofficial/fartclock/actions/runs/52167903924). The Help/FAQ page, linked from the minimal download homepage and README, has passed static and Chromium checks on that head. Later documentation/checklist-only commits are on PR #36 and fresh CI is running for the newest PR head. Continue with the remaining product gaps, physical Windows/network/audio QA and accessibility checks. No merge to `main`, production deployment, release preparation or publication is authorised by this checklist.
