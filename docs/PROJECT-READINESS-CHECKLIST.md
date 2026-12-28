> **Published `0.1.0-alpha.1` scope (13 December 2026):** that first preview is host-only, with a local dashboard on the Windows host. It remains host-only and is not retroactively changed by later development. The legacy Finder companion is discovery-only in that release. The standalone Villain controller and secure HTTPS transport are implemented on `development` in PR #16; they are not part of the published alpha.1. The eight proposed additional triggers are deferred. Security vulnerabilities, data loss, broken core functionality and unsafe installation/uninstallation are never deferrable.

# FartClock — project readiness and public alpha checklist

**Last reviewed:** 15 December 2026  
**Repository:** [blobbyofficial/fartclock](https://github.com/blobbyofficial/fartclock)  
**Purpose:** one durable, end-to-end checklist for turning the current development project into a safe, reliable and understandable public Windows alpha.

This is a working checklist, not a claim that every test has passed. A feature being present in source code does **not** mean it has been verified on physical Windows hardware. Keep implementation, automated checks and real-device validation as separate pieces of evidence.

**Standalone Villain implementation update (13 December 2026):** PR [#16](https://github.com/blobbyofficial/fartclock/pull/16) contains a separate `FartClock-Villain.exe`, loopback-only browser UI/server, its own tray and single-instance lifecycle, validated discovery, certificate-pinned HTTPS client, TLS-exporter pairing code, host approval, DPAPI-protected token vault and separate `FartClock-Villain.zip` package. The host dashboard remains local on TCP 47821; the controller API uses dedicated HTTPS TCP 47823 and discovery UDP 47822. Disconnect preserves a locally saved pairing; Log out revokes the host credential and removes that saved pairing. Interrupted pairing can resume after a UI reload; explicit cancellation removes only the matching pending request on the host over pinned HTTPS and is bound to the request's original source IP. If the host cannot be reached, local pairing state is cleared and the host request expires under its short TTL. Development code head `c7cdd886e8dbeeca708c44403f259cc2c621d749` passed all four hosted checks: Linux push [49486616379](https://github.com/blobbyofficial/fartclock/actions/runs/49486616379), Windows package push [49486616375](https://github.com/blobbyofficial/fartclock/actions/runs/49486616375), Linux PR [49486625409](https://github.com/blobbyofficial/fartclock/actions/runs/49486625409) and Windows package PR [49486625408](https://github.com/blobbyofficial/fartclock/actions/runs/49486625408). Linux passed both Chromium suites, Go unit tests, static analysis, the race detector and Windows cross-build/vet; Windows passed Go tests/vet, native icon resource verification, installer build/lifecycle smoke and separate package/checksum validation. Browser coverage verifies the host Overview/session identity, remote-session exclusion from host-only device inventory, recent last-seen wording, individual device revocation, revoke-all cancellation and confirmation, quota handling and Activity history. These are hosted checks, not physical QA. PR #16 is still open and unmerged; the published alpha.1 is unchanged.

**Integration update (13 December 2026; current development state):** PRs [#11](https://github.com/blobbyofficial/fartclock/pull/11) and [#13](https://github.com/blobbyofficial/fartclock/pull/13) are merged to `main`. PR #15 then integrated the owner-only release workflow; `main` is now `a08bf39c83d345eb110ff6e1e09af7125dac27fc`. `v0.1.0-alpha.1` was published on 13 December 2026 and contains the Victim installer, legacy discovery-only Finder ZIP and checksum file. That release is experimental and physically unvalidated. It remains unchanged. No `0.1.0-alpha.2` candidate has been prepared. `main` remains unprotected and the repository has no rulesets, so the owner must configure the branch ruleset described in [REPOSITORY-SETUP.md](REPOSITORY-SETUP.md). The `github-pages` environment approval rule remains unverified.


**Dashboard, diagnostics, sound-library and Activity implementation update (14 December 2026):** the `development` branch includes the responsive/keyboard/accessibility browser suite, the 320px Schedule-layout correction, host-only privacy-limited diagnostics export, previous-startup-failure Activity reporting, discovery/update-feed failure-injection tests, WAV upload progress and clearer failures, PCM WAV duration metadata, a default-sound restore action and trusted-controller rename. The Activity log records timestamp, source, trigger, sound, result and reason for playback events, including the authenticated paired controller's friendly name for remote playback. The server derives that name from the stored paired-device identity, not a request header; controller tokens, IDs, IP addresses and foreground-application names are not written to Activity. The log remains in-memory and capped at 60 entries; legacy system events remain readable. Host users can clear the current Activity list after confirmation; this affects neither playback totals nor settings or sound files. The scheduler's existing silent-skip behaviour for disabled scheduling, pause and quiet hours is preserved; overlaps with an active sound are recorded as skipped with a reason. Sound preview is labelled explicitly and explained as a one-off test that does not change the selected sound, schedule or completed-playback total; it still obeys normal playback restrictions.

All four Linux/Windows push/PR checks passed on code head `c7cdd886e8dbeeca708c44403f259cc2c621d749` (run links above). The published `0.1.0-alpha.1`, `main` at `a08bf39c83d345eb110ff6e1e09af7125dac27fc`, and PR #16 integration boundary are unchanged. Physical two-PC networking, Windows tray/audio/session/DPI, clean-machine install/update/uninstall and Defender/SmartScreen checks remain open; no alpha.2 candidate, release or deployment was created.

## Release gates

The first preview alpha (`v0.1.0-alpha.1`) was published on 13 December 2026 under its explicit testing-deferred acknowledgement; that permission applies only to that initial preview and does not mark physical QA as passed. The next release candidate must contain the current standalone Villain package and secure transport, with Linux/Windows CI and package integrity checks passing. Do not publish until the owner has reviewed the candidate. Outstanding physical Windows and two-device QA must be completed before a stable release.

- [ ] **Gate A — security:** the host dashboard and host-management routes remain local; remote control is available only through the dedicated HTTPS API after host enablement, a matching TLS verification code and explicit host approval; plain HTTP fails closed.
- [ ] **Gate B — application:** playback, schedule, input-trigger, audio-protection, tray-lifecycle and settings-recovery implementations plus their existing regression coverage are present; physical runtime QA is scheduled post-publication.
- [ ] **Gate C — connectivity:** Villain discovery, certificate pinning, TLS pairing and remote API allow-list are implemented and covered by hosted CI. Real Wi-Fi/Ethernet/client-isolation, pin mismatch, revoked credential and reconnect validation on two PCs remain outstanding before stable.
- [ ] **Gate D — distribution:** separate, correctly labelled Victim and Villain packages build and pass hosted package-integrity checks; physical install/update/uninstall validation is scheduled post-publication.
- [ ] **Gate E — validation:** the unvalidated-alpha risk is explicitly acknowledged, the physical QA plan is recorded, and the owner accepts that these tests will follow the first preview-alpha publication.
- [ ] **Gate F — publication:** release assets, checksums, update manifests, privacy/security copy and website links all agree with the published version.

---

## 1. Published alpha.1 security boundary

**Priority: Critical — release gate**

The published `v0.1.0-alpha.1` does not expose remote controller access. The development PR #16 adds the standalone Villain and HTTPS API; these are not present in the published alpha. Do not use plain HTTP for reusable controller credentials.

- [x] Ensure remote pairing and remote API control are disabled/fail-closed in the alpha build. Source and automated coverage: disabled by default, enablement refused over HTTP, pairing refused without TLS, every remote API gated by HTTPS + approved credential.
- [x] Keep the dashboard restricted to the host computer for the first alpha. Source and automated coverage: loopback requests require a localhost/loopback Host; the host's own mDNS/interface-address request is allowed only when its TCP peer IP equals the accepted socket's local IP and Host matches the configured mDNS name or that same local IP; other LAN peers and spoofed Host headers are denied. Remote controller APIs and pairing remain fail-closed over plain HTTP.
- [x] Preserve Host/Origin validation, DNS-rebinding protections and local-peer restrictions as defence in depth. Includes exact installation-host/host-interface validation, same-subnet source checks, same-origin mutation checks and regression coverage for an attacker-controlled Host sent from a host-assigned LAN address.
- [x] Ensure discovery alone grants no permission or control. Villain access requires certificate-pinned HTTPS, a matching TLS verification code and explicit approval on the host.
- [x] Keep security/privacy claims accurate: the published alpha.1 remains host-only, while current development has a separate Villain controller and host-approved HTTPS API.
- [x] Implement the development HTTPS/certificate-trust model, pairing, revocation and allow-listed remote API in PR #16; plain HTTP is never used for reusable remote credentials. Two-PC, network-isolation, pin-change, revocation and reconnect QA remains open.

### Current development controller architecture (PR #16)

- [x] Keep the Victim dashboard local to the host and isolate remote API traffic on HTTPS TCP 47823; no controller UI is served by the Victim.
- [x] Build the Villain as its own Windows executable with its own tray, single-instance lifecycle, loopback UI server and bundled UI assets; the interface is rendered by the controller computer's browser, not an embedded WebView.
- [x] Validate the discovered host identity and TLS certificate fingerprint; refuse insecure HTTP fallback and certificate-pin changes.
- [x] Require the controller and host to display the same TLS-exporter pairing code before host approval can complete.
- [x] Store controller credentials in a DPAPI-protected per-user vault; do not return tokens to the loopback browser UI.
- [x] Distinguish Disconnect (retain the DPAPI-saved pairing) from Log out (revoke the host-side token and remove the saved pairing).
- [x] Resume an unexpired pairing after a Villain UI reload and allow cancellation; the host removes only the pending request ID bound to the original source IP over TLS.
- [ ] Complete physical two-PC Windows tests for discovery, pairing, certificate mismatch, host revocation, reconnect, firewall and interrupted requests before stable publication.
- [ ] **Post-preview live network QA:** validate a second Windows machine, routed subnet, guest/client-isolated Wi-Fi, Wi-Fi/Ethernet combinations, DHCP changes, mDNS fallback and remote dashboard denial using real network interfaces. This remains required before stable release.

### Consent, privacy and safety
- [ ] Make every enabled trigger explicitly opt-in.
- [ ] Make the master enable/disable switch available from the tray and local dashboard.
- [ ] Preserve pause and quiet-hours controls as higher-priority overrides.
- [ ] Never hide the application, its tray presence, its startup entry or its network listener.
- [ ] Do not add keylogging, typed-text capture, microphone access, webcam access or screen recording.
- [ ] Do not collect more device information than required for current local functionality.
- [x] Explain that shutdown/logoff playback is best-effort and may be cut short by Windows. The first-run guide and `docs/WINDOWS-EVENT-TRIGGER-GUIDE.md` explain that Windows can stop playback and FartClock never delays shutdown.
- [x] Add plain-language privacy and security explanations to the website and README. The public Help page describes local event monitoring, LAN-only control, pinned identity, pairing/revocation and the information users should not share; README links directly to it.
- [x] Document the host-only control boundary and how to uninstall the application. README and the public Help page distinguish the published host-only alpha.1, explain separate Victim/Villain roles and document ordinary uninstall, the optional explicit user-data purge and its safe default.
- [x] Test that uninstalling removes the startup entry and program files without deleting the user's sounds/settings unless they explicitly choose to remove them. Hosted Windows installer smoke CI verifies ordinary uninstall preserves settings, uploaded sounds and creator WAVs, then exercises `/PURGEUSERDATA` and checks that only the exact FartClock data directory is removed; adjacent data is preserved.

---

## 2. Bug fixing and reliability

**Priority: Critical / High**

Record the reproduction steps, expected behaviour, actual behaviour, affected Windows version and the commit that fixes each issue. Do not close a bug merely because the code compiles.

### Known user-reported bug
- [x] **BUG-001 — repeated Play clicks / playback restart.** The core reserves one playback at a time and returns `ErrPlaybackBusy` for a second request; the dashboard now disables Play while a request or sound is active, announces starting/playing state, and refreshes state only during playback so the control becomes available again. Regression coverage: core concurrency test, API-level rapid-request test and Chromium dashboard interaction test. No queue is added.
- [ ] **BUG-001 physical Windows verification.** Confirm rapid clicks from the real dashboard and tray, including clicks during scheduled playback, on Windows 11 with actual audio devices. This remains part of post-preview physical QA.
- [x] **BUG-002 — scheduler tick while a WAV is already playing (source and automated tests).** The deliberate policy is skip, never queue or overlap. Only one blocked event is recorded during the current playback, and the scheduler re-arms using the current configured interval after the audio worker finishes. `TestSchedulerSkipsBusyTicksAndResumesAfterPlayback` covers 32 skipped ticks, one event, interval changes during playback and resumption after completion. README now documents that 1 ms is a requested cadence, not an audible real-time guarantee.
- [ ] **BUG-002 physical Windows timing verification.** Test short and long WAVs, 1 ms/normal intervals, quiet hours, pause and interval changes with real Windows timers and output devices after the first preview.
- [x] **BUG-003 — rapid command feedback (source and automated tests).** The dashboard now distinguishes “Starting” and “Playing”, says “Playback started” only after the host accepts the request, and shows the server error when a request is rejected. The button is disabled while busy, and playback state is refreshed only while a sound is active.
- [ ] **BUG-003 physical Windows verification.** Confirm the real tray/dashboard feedback remains correct during rapid clicks, scheduled playback and output-device failures.
- [x] **BUG-004 — playback state recovery (source and automated tests).** Core failure paths do not consume counters/cooldown, panic recovery releases busy state, shutdown waits for audio restoration, and the dashboard's Chromium test now verifies a failed host playback request restores the Play control and displays the error. Physical device removal/native audio failure testing remains open.
- [x] **BUG-005 — mute/volume restoration (source and automated tests).** Windows audio tests cover exact original mute/scalar restoration, already-unmuted no-op, playback failure, temporary volume/unmute failure, both restoration failures, unavailable endpoint state and zero endpoint handles. Physical device-change/shutdown verification remains open.
- [x] **BUG-006 — scheduler settings changes (source and automated tests).** `TestSchedulerIntervalChangeResetsPendingTimer` verifies a changed interval cancels the old deadline, waits for the new duration and fires only once; scheduler reconfiguration during active playback is covered separately.
- [x] **BUG-007 — settings migration (source and automated tests).** `TestLegacyMinuteIntervalsMigrateToMilliseconds` and `TestLegacyKeyboardSettingMigratesWithoutLosingOtherSettings` verify legacy fields are migrated/cleared while unrelated preferences are preserved.
- [x] **BUG-008 — corrupt settings recovery (source and automated tests).** Tests cover interrupted replacement, corrupt primary with backup restore, oversized primary recovery, no-backup corruption preservation, both files corrupt and non-overwriting diagnostic copies. Startup recovery emits a visible dashboard activity warning.
- [x] **BUG-009 — sound deletion races (source and automated tests).** The manager serialises selection/deletion/playback reservation and refuses deletion of the selected or actively previewing sound; `TestSoundCannotBeDeletedWhileSelectedOrPreviewing` verifies rejection during use and deletion after completion.
- [x] **BUG-010 — duplicate instances (source and automated tests).** The process acquires a Windows named single-instance mutex before startup; `TestAcquireSingleInstanceRejectsDuplicateAndCanBeReacquired` verifies duplicate launch rejection and safe reacquisition. End-to-end tray/listener verification remains part of physical Windows QA.
- [x] **BUG-011 — tray/Explorer recovery (source and automated test).** The tray window registers the Windows `TaskbarCreated` message and re-adds its existing notification icon when Explorer recreates the notification area. The recovery decision and add-result are now unit-tested; a failed re-add is logged.
- [ ] **BUG-011 physical Windows verification.** Restart Explorer on Windows 11 and confirm the icon/menu returns, tray actions still work and no duplicate icon is left behind.
- [ ] **Post-preview physical QA remainder:** confirm audio-device unplug/replug and real native playback failure; original volume/mute restoration across device changes/shutdown; actual tray/Explorer recovery; process-level duplicate-launch behaviour; device/touch/assistive technology behaviour; and real Windows 11 narrow-screen/DPI layout.
- [x] **BUG-012 — stale remote state (development implementation).** PR #16 adds the standalone Villain session lifecycle, host-approved HTTPS pairing, credential revocation, Disconnect/Log out separation and saved-session handling. The published alpha.1 remains host-only; the replacement controller behaviour still requires two-PC Windows/network QA before stable release.
- [x] **BUG-013 — upload collisions (source and automated tests).** A server upload mutex serialises uploads, duplicate names are allocated uniquely, writes use an exclusive temporary file and atomic rename, and `TestSoundUploadSerialisesDuplicateFilenames` verifies both concurrent uploads succeed as `same.wav` and `same-2.wav`.
- [x] **BUG-014 — update state races (source and automated tests).** Tests cover concurrent update-check rejection/cooldown, retry-after, settings/channel changes invalidating older checks, preventing stale-manifest installs during a new check, serialising installer startup and refusing settings writes while installation is active.
- [x] **BUG-015 — long-duration display (automated browser coverage).** The Chromium dashboard test verifies a 292-year timer renders as `Every 292 years` and a scheduled timestamp in year 2318 renders as a valid next-time label without becoming an invalid date.
- [x] **BUG-016 — accessibility and narrow layouts (source and automated browser coverage).** The dashboard uses accessible live-status labels, visible keyboard focus, 44px mobile controls, and explicit wrapping for device names, sound filenames, activity messages and error toasts. Chromium now checks long sound/activity content at 320px; real-device touch/assistive-technology QA remains open.
- [x] **BUG-017 — silently failed pairing cleanup and stale logout state.** If the host approves a pairing but the protected local vault cannot save its token, Villain attempts a bounded host-side revocation and now reports when that revocation fails, directing the user to revoke the device from the host's local Devices page. After successful host revocation, the controller disconnects and clears the selected UI state even if persisting the local vault removal fails. Regression tests cover successful/failed revocation, preserved root cause and bounded timeout; disk-failure/restart behaviour still needs physical QA.
- [x] **BUG-018 — silent tray navigation failures and Villain startup exit.** Host tray navigation/copy failures now show a concise Windows message instead of being discarded. If Villain cannot open its local browser UI on launch, its tray and loopback service remain running so the user can retry; tray scans and subsequent browser-open failures are reported. Windows build CI checks compilation; live ShellExecute/clipboard/default-browser behaviour remains part of physical QA.

### General reliability
- [ ] Review every ignored error in startup, audio, network discovery, tray and shutdown code.
- [ ] Ensure errors are visible to the user without exposing secrets or filesystem internals.
- [ ] Add regression tests for every fixed bug.
- [ ] Run the Go race detector where supported and address race reports.
- [ ] Test repeated start/stop, repeated enable/disable, rapid setting changes and simultaneous dashboard requests.
- [ ] Verify app shutdown waits for any required audio-state restoration and file cleanup.
- [x] Verify the app remains responsive when network discovery or an update server is unavailable. Failure-injection tests hold discovery open while checking the Villain status UI, and simulate a failed update feed while checking dashboard state and update status; Linux unit/race CI passes.
- [ ] Verify that failure of the optional visual tint effect does not prevent sound playback.
- [x] Verify temporary files and stale installer downloads are cleaned up safely. Startup and six-hour cleanup sweeps are restricted to old regular `FartClock-update-*.exe` files in the app-owned updates directory; recent files, symlinks, folders, settings, sounds and unrelated files are excluded.

---

## 3. Scheduler and timing

**Priority: High — interval expansion is implemented in source; physical Windows timing validation remains open**

The scheduler should not have arbitrary product limits such as a one-minute minimum or a seven-day maximum. The current representation is being changed from whole minutes to whole milliseconds.

- [x] Replace minute-only interval storage with integer millisecond storage (implemented on this branch; CI still pending).
- [x] Support a 1 millisecond interval in the settings and timer representation.
- [x] Support long intervals, including 365 days (one year).
- [x] Remove the old seven-day validation ceiling.
- [x] Use the full safe interval range representable by Go's `time.Duration` (approximately 292 years), rather than inventing a smaller product cap.
- [x] Support random minimum/maximum intervals in milliseconds.
- [x] Preserve existing settings by migrating legacy minute-based fields.
- [x] Add readable unit selectors for milliseconds, seconds, minutes, hours, days, weeks and years.
- [x] Make one year mean 365 days and state this in the interface.
- [x] Keep scheduler cooldown/hourly caps separate from optional manual/input-trigger limits.
- [ ] Run CI tests for 1 ms, 1 second, 1 minute, 1 day, 365 days and the maximum supported timer duration.
- [ ] Test timer changes while a timer is waiting, while the app is paused and while a sound is playing.
- [ ] Verify quiet hours, global disable and temporary pause continue to override scheduled playback.
- [ ] Verify random intervals are inclusive of both configured endpoints and never fall outside the selected range.
- [ ] Verify invalid, fractional and out-of-range inputs are rejected with useful messages.
- [x] Explain that Windows timer accuracy and actual audio-device response are not real-time guarantees. The README and both Victim/Villain Schedule pages explicitly say intervals are best-effort targets, note Windows load/sleep-resume/device-response delays, and state that 1 ms is a requested cadence rather than a real-time audible guarantee. Chromium, host embedded-HTML and Villain bundle tests protect the wording.
- [ ] Explicitly test what happens when a timer fires during an existing sound; current behaviour is single-instance playback and a tick during playback is skipped, not overlapped or queued.
- [ ] Ensure the dashboard's next-scheduled-time display remains accurate after changing the interval or time zone.
- [ ] Verify a year-long timer survives normal app restarts by recalculating from saved settings rather than relying on an in-memory timer surviving.
- [ ] Confirm the scheduler does not create a high-CPU busy loop at millisecond intervals; use a timer/event wait, not a polling loop.

**Important distinction:** allowing a 1 ms interval setting does not mean Windows can guarantee an audible, separate, complete WAV every millisecond. The current app deliberately avoids overlapping the same playback stream. Its behaviour during an already-playing sound must remain clear and tested.

---

## 4. Additional fart-trigger ideas

**Priority: Medium — proposed feature work; not yet implemented**

The existing keyboard and mouse triggers are a starting point. The following eight ideas would make the trigger system much more interesting. They must all be optional, visible and controlled by the host.

1. [x] **The Grand Entrance — FartClock/Windows startup.** Implemented using the existing Windows Run `--background` argument. It is disabled by default; a separate opt-in controls manual app launches. Both paths use normal playback overrides/rate limits and produce distinct Activity attribution. Automated Go/Windows tests were added; CI and physical sign-in QA remain pending.
2. [x] **The Main Character Arrives — user sign-in.** Implemented as a separate opt-in event when Windows launches the user's FartClock instance at sign-in. Manual launches do not emit it; the two sign-in/startup switches can both be enabled intentionally. Physical Windows/Fast User Switching behaviour remains part of later QA.
3. [x] **The Return From Exile — session unlock.** Implemented using `WTSRegisterSessionNotification` on the hidden Victim tray window. The current-session unlock event is forwarded without polling and respects the default-off trigger setting and core playback policy. Physical Windows lock/unlock validation remains pending.
4. [x] **Do Not Disturb — session lock.** Implemented using the same current-session Windows notification registration; it is independently configurable and disabled by default. Physical Windows lock/unlock validation remains pending.
5. [x] **The Final Fartwell — logoff/shutdown/restart.** Implemented from confirmed `WM_ENDSESSION` in the Victim tray window. A cancelled session end is ignored; the trigger is opt-in and explicitly best-effort. Physical shutdown/logoff timing remains pending QA.
6. [x] **The Abandoned Throne — idle detection.** Implemented using Windows' aggregate last-input timestamp, with a configurable threshold (default 300 seconds; 30–86400 seconds). No actual keystrokes, text, mouse coordinates or input history are collected. Physical idle/sleep/resume QA remains pending.
7. [x] **The Great Return — activity resumes.** Implemented as one idle-to-active transition using the same configurable threshold. Repeated input does not produce duplicate events; physical Windows QA remains pending.
8. [x] **Entering/Leaving the Chat — selected application start/exit.** Implemented with independent start/exit switches and a selected .exe basename watch list plus exclusions. The Windows process monitor polls every two seconds only when configured, establishes a baseline before emitting events, and retains only counts for watched names. No window titles, command lines, document contents or file paths are collected. Physical Windows app lifecycle QA remains pending.

### Trigger engine requirements
- [ ] Give each trigger an independent enable/disable switch.
- [x] Let each trigger select a sound, or inherit the global sound. The dashboard exposes a sound dropdown for every typed trigger; a blank selection inherits the current global sound.
- [x] Let each trigger have its own optional cooldown/debounce, bounded to 0–3600 seconds and applied centrally by the core.
- [ ] Keep the global disable, quiet hours and pause as universal overrides.
- [ ] Show which trigger caused each playback in activity history.
- [ ] Ensure one OS event cannot accidentally trigger twice.
- [ ] Make startup/login/lock/unlock behaviour understandable in the first-run guide.
- [ ] Test session transitions, Fast User Switching, sleep/resume and multiple user sessions.
- [ ] Do not promise shutdown playback will finish before Windows exits.
- [ ] Add tests for each new trigger and its disabled/default state before enabling it in a release.

---

## 5. Windows application and first-run experience

**Priority: High**

### First launch
- [ ] Add a concise first-run introduction explaining what FartClock does.
- [ ] Explain the system-tray model and how to reopen the dashboard.
- [ ] Explain which automatic triggers are enabled by default.
- [ ] Make the first-run configuration explicit rather than surprising.
- [ ] Explain that the dashboard is hosted by the Windows computer.
- [ ] Explain how to pair another controller.
- [ ] Include a prominent way to disable all playback.
- [ ] Include a way to test the sound at a user-chosen time.
- [ ] Make the app's startup behaviour clear and configurable.

### Tray and application lifecycle
- [ ] Verify tray left-click/double-click behaviour.
- [ ] Verify every right-click menu item and its enabled/disabled state.
- [ ] Verify the tray tooltip and icon reflect the current state.
- [ ] Verify startup registration is per-user and removable.
- [x] Verify startup failures are surfaced after the next successful launch. A bounded private startup-failure record is added to Activity and cleared once recorded; automated tests cover write/read/clear and size limits. Physical Windows launch-failure presentation remains part of manual QA.
- [ ] Verify process termination and normal shutdown both release the single-instance mutex.
- [ ] Verify the app does not open a visible console window.
- [ ] Verify the app does not install a Windows service.
- [ ] Test sleep/resume, display changes and user-session changes.
- [x] Add a host-only diagnostics/export option that excludes secrets and private sound contents. The report omits raw logs, controller IDs/names/tokens, host DNS name, sound filenames/audio, event messages and local filesystem paths; server, browser and privacy regression tests cover the output.

---

## 6. Control dashboard

**Priority: High**

The current dashboard already has Overview, Triggers, Schedule, Sound Library, Screen & Audio, Updates and Activity. Improve the existing structure instead of rebuilding it without a reason.

### Overview
- [x] Display the host computer's friendly device name. Windows reports its computer name through `/api/connect` separately from the installation's `.local` network identity; the dashboard uses text-only rendering.
- [x] Display whether this is a local host session or a paired remote controller session. The server calculates `hostSession` with the same host-local request check used by access control, so localhost and the computer's own LAN interface are classified correctly; remote clients are not trusted based on URL shape.
- [x] Display remote-control enabled/disabled state. The host view reflects the effective persisted setting and indicates whether the HTTPS controller service is available; an active paired session is shown as authorised.
- [x] Display the number of paired/trusted devices. The count comes from the host-only device endpoint; remote controllers see a host-only placeholder and never request the full device inventory.
- [x] Display current sound and current playback state. The Overview shows the selected sound, whether playback is active, and changes the Play control label/disabled state while playback is in progress.
- [x] Display the next scheduled time and selected interval clearly. The hero panel reports the next scheduled playback or that timed playback is off; the schedule summary shows fixed intervals or the random minimum-to-maximum range.
- [x] Distinguish scheduled, manual, keyboard, mouse and future trigger events. Structured Activity entries show source and trigger separately; known sources receive readable labels and unknown future source values remain visible rather than being dropped.
- [x] Make errors and disconnected state visually unambiguous. Failed dashboard refreshes surface an error notification and replace the connection pill with `Disconnected`; playback-status polling also has an explicit unavailable state.

### Device management
- [x] Add a Devices page or equivalent clearly labelled section. Host-only navigation exposes pending pairing requests, approved devices and trust-store controls.
- [x] List paired controllers with friendly name and last-seen time. Each row shows its friendly name, relative recent-activity time (or an absolute older timestamp), expiry and device ID.
- [x] Show the device currently connected. Villain sends an authenticated heartbeat over the pinned HTTPS connection every 10 seconds. The host keeps live timestamps in memory only, marks a controller connected for 30 seconds after its last heartbeat, and keeps historical last-seen activity separate.
- [x] Allow revoking one device. The host-only endpoint removes that credential transactionally; the dashboard asks for confirmation and refreshes the list. Server tests verify revoked credentials fail authentication.
- [x] Allow revoking all devices. The host-only endpoint invalidates every controller and pending approval; server tests verify the existing controller credentials immediately fail authentication.
- [x] Allow renaming a paired device. The host-only API validates the name, persists the change with rollback on failure and preserves the controller ID/token; server and browser regression tests cover it.
- [x] Show a confirmation before revoking all access. Cancelling the confirmation sends no request; Chromium now verifies both cancel and confirm paths.
- [x] Show a visible connection/reconnection state. Villain's process-level heartbeat continues while its browser dashboard is closed; the controller UI displays Connecting, Connected, Reconnecting or Offline, and the host Devices list displays Connected/Offline. Requests are bounded to four seconds and use the existing authenticated, TLS-pinned API.

### Triggers and scheduling
- [ ] Group triggers by category: input, Windows session, application and system state.
- [x] Make disabled triggers visibly disabled. The keyboard-key and mouse-button selectors are disabled while their individual trigger switches are off, re-enabled immediately when their switch is turned on, and retain their saved selections. Browser regression tests exercise both directions independently.
- [ ] Add per-trigger sound selection where appropriate.
- [ ] Add per-trigger cooldown/debounce where appropriate.
- [ ] Make the interval unit and value visible in the overview.
- [ ] Explain the distinction between schedule interval and manual/input rate limits.
- [ ] Make random interval minimum and maximum easy to compare.

### Sound library
- [x] Improve long filename handling. Upload names are sanitised to a 96-character ASCII base, Windows-reserved device names are prefixed safely, and long names wrap inside the Sound Library on narrow screens. Go tests cover truncation and reserved names; Chromium checks long-name wrapping at 320 px.
- [x] Show supported format, duration and file size where available. The sound library reports WAV, size and parsed PCM duration; Go tests cover chunk ordering/padding and malformed files, and the dashboard browser test covers rendered metadata.
- [x] Show upload progress and useful validation errors. The dashboard reports transfer progress, rejects files over 10 MB before sending and surfaces server, network and timeout errors; browser tests cover success, invalid WAV and oversized-file handling.
- [x] Confirm before deleting a sound. The dashboard prompts before issuing the delete request.
- [x] Prevent deletion of the active or currently playing sound. Core serialises deletion with selection/playback reservation and has regression coverage for selected, previewing and post-playback deletion.
- [x] Make sound preview behaviour clear and separate from scheduled playback. The Sound Library describes preview as a one-off test, the button is explicitly labelled `Preview`, and the copy explains it does not change selection, schedule or completed-playback totals. Core tests cover preview quota/counter separation; Chromium verifies the visible explanation and action label.
- [x] Verify storage quotas and concurrent upload handling. The server enforces 10 MB per file, 64 WAV files and 100 MB total; upload checks/writes are serialised, filenames are unique and files are committed atomically. Go tests cover oversized files, the file-count limit, the total-storage limit, concurrent uploads competing for the final file slot and final bytes, and duplicate filenames. The UI explains all three limits and Chromium verifies that copy.
- [x] Add a clearly labelled `Restore default` action for the built-in sound when another sound is selected; browser regression coverage confirms the action is displayed.

### Activity
- [x] Show timestamp, source trigger, sound name and result. Structured playback entries include timestamp, source, trigger and WAV name; Chromium verifies the rendered details.
- [x] Identify the authorised controller that requested remote playback. The server derives the friendly name from the authenticated controller cookie and passes only that stored name into playback context; server regression coverage rejects caller-supplied name spoofing.
- [x] Distinguish started, completed, blocked, skipped and failed playback. Core records each result for normal playback and previews.
- [x] Explain why a playback was blocked or skipped. Manual/input blocked events include reasons for disabled playback, pause, quiet hours, cooldown, hourly limit, overlap and unavailable sounds; scheduled overlaps record a skip reason. Disabled scheduling, pause and quiet-hours timer overrides intentionally remain silent, preserving scheduler policy.
- [x] Keep activity history bounded and avoid sensitive user activity collection. The in-memory history remains capped at 60 entries; controller token, controller ID, IP address and foreground application name are not recorded. Older free-text system events remain supported.
- [x] Add a clear-history action. The host-only button confirms before clearing the in-memory event list; server tests cover access and method restrictions, and browser coverage verifies the list empties. Playback counts, settings and sound files are unaffected.

### Mobile and accessibility
- [ ] Test the dashboard at 320 px, 360 px, 390 px and tablet widths. Chromium now exercises every visible section at 320/360/390 px and checks page overflow; tablet, landscape, zoom/DPI and physical-device verification remain open.
- [ ] Test portrait and landscape orientation.
- [ ] Ensure buttons are comfortably tappable.
- [ ] Ensure uploads work from supported mobile browsers.
- [ ] Ensure select controls and numeric inputs remain usable on touch screens.
- [x] Ensure keyboard focus, labels and accessible names are present. Chromium checks keyboard focus/Enter activation and accessible names for visible controls and fields in each dashboard section; physical assistive-technology QA remains open.
- [ ] Ensure colour is not the only indication of state.
- [ ] Test long device names, sound names and errors.

---

## 7. Networking and discovery

**Priority: Critical — release blocker**

- [ ] Test host and controller on the same Wi-Fi network.
- [ ] Test host on Ethernet and controller on Wi-Fi.
- [ ] Test host on Wi-Fi and controller on Ethernet.
- [ ] Test more than one FartClock host on the same network.
- [ ] Test unique mDNS names after multiple installations.
- [ ] Test discovery after reboot.
- [ ] Test discovery after DHCP address changes.
- [ ] Test discovery when mDNS multicast is blocked.
- [ ] Test Villain's direct-IP connection while validating the discovered host's DNS identity and certificate fingerprint.
- [ ] Test Windows Firewall prompts and private/public network profiles.
- [ ] Ensure the app does not silently open a broad firewall rule.
- [ ] Test client isolation and guest Wi-Fi behaviour.
- [ ] Test IPv4 address changes and inactive network interfaces.
- [ ] Test a host that stops responding halfway through a dashboard action.
- [ ] Test stale or duplicate discovery responses.
- [ ] Test slow networks and timeouts.
- [ ] Test that a controller cannot use an old revoked pairing credential.
- [ ] Test Android Chrome and Samsung Internet.
- [ ] Test iOS Safari.
- [ ] Ensure users receive a helpful explanation when the devices are on different networks.
- [ ] Verify no router port forwarding is required or recommended.
- [ ] Verify the dashboard is not reachable from the public internet.

---

## 8. Victim/Villain installer packages

**Priority: High**

The website should offer two genuinely distinct downloads, not two labels for the same package.

### Victim — FartClock Setup
- [x] Package the main Windows tray application and the embedded local dashboard. Hosted Windows package CI builds Victim/Villain and checks the bundled dashboard/static assets before creating the separate release packages.
- [x] Keep the installer per-user and avoid unnecessary administrator elevation. Inno Setup installs under `{localappdata}\\Programs\\FartClock` with `PrivilegesRequired=lowest`; `scripts/check-installer.ps1` enforces both.
- [x] Make startup behaviour explicit during installation/first launch. New installs default to startup off; the setup options page mirrors the prior Run value on upgrades. Victim/Villain Startup pages expose the current preference, a Retry check on read failure and clear on/off descriptions.
- [x] Verify shortcuts and icons in hosted Windows package CI. The installer lifecycle smoke test verifies exactly one FartClock Start Menu shortcut, and the package workflow extracts and validates the embedded native icon resources against the canonical icon.
- [ ] Verify fresh installation.
- [ ] Verify upgrade over an existing version.
- [ ] Verify silent update installation.
- [x] Verify interrupted-upgrade recovery in hosted Windows installer smoke tests. The test simulates a leftover host backup with a replaced executable and confirms the next Setup restores the backup before installing the current host; actual power-loss/restart testing on Windows remains open.
- [x] Verify uninstallation while the application is stopped in the hosted Windows installer smoke test. The test also separately proves that uninstall is refused while the FartClock single-instance mutex is held; a physical Windows uninstall check remains outstanding.
- [x] Verify normal uninstall preserves settings and uploaded sounds in the Windows package smoke test, including all four creator WAVs and a user-added sound.
- [x] Document a separate, explicit cleanup option for users who want to remove preserved settings and sounds. Interactive uninstall presents a confirmation with No as the default; silent uninstall preserves data unless `/PURGEUSERDATA` is explicitly supplied. The Help page and README explain this, and Windows CI [52309788795](https://github.com/blobbyofficial/fartclock/actions/runs/52309788795) passed the exact data-purge/sibling-preservation test.
- [x] Verify no duplicate startup entries or shortcuts are created in hosted Windows CI. The app uses one named per-user Run value per identity; the installer smoke test checks the existing startup preference across upgrades and confirms exactly one Start Menu shortcut after fresh install and upgrade.

### Villain — standalone FartClock controller
- [x] Build and package a separate `FartClock-Villain.exe` and `FartClock-Villain.zip`, with its own icon and version file; hosted Windows CI verifies package contents and hashes.
- [x] Run the Villain independently of the Victim, with its own tray process, loopback-only UI server and embedded UI assets.
- [x] Implement host discovery, secure host selection, HTTPS certificate pinning and a TLS comparison-code pairing flow with explicit host approval.
- [x] Protect saved controller tokens with Windows DPAPI; do not expose them to the controller's loopback browser UI.
- [ ] Test scan/rescan, pairing, playback/settings/sound controls, local disconnect/sign-out, certificate change, revoked credentials and offline/reconnect behaviour on two physical Windows PCs.

### Package quality
- [ ] Verify filenames and versions are consistent.
- [ ] Generate SHA-256 checksums for each distributed asset.
- [ ] Verify the published checksums against downloaded assets.
- [ ] Ensure website links point to the exact assets for that release.
- [ ] Keep development builds clearly separate from public alpha builds.

---

## Implementation audit — 27 December 2026 (public website and Help)

The download landing page retains its approved one-line role choice and now links to a separate Help/FAQ page. That page covers shipped alpha.1 scope, Victim/Villain roles, the future secure pairing flow, local-network troubleshooting, offline hosts, host-local operations, privacy, sound-library limits, updates, retained data and support. The static site checker validates local assets, CSP, canonical/social metadata, copy and links; the Playwright Chromium suite covers FAQ disclosures, keyboard order, external-link safety and responsive viewport widths. These checks do not constitute a live Pages deployment or release sign-off.

The extra one-line humorous explanation beside each role remains deliberately open to avoid cluttering the approved minimal landing page. The role explanations now live on the separate Help page.

---

## 9. Website and public presentation

**Priority: High**

### Victim/Villain landing page concept
- [x] Replace the current generic download introduction with the approved role-selection headline, **“Are you the victim or the villain?”**. The original minimal one-line landing page has been retained.
- [x] Provide two equally clear role choices on the landing page. Victim links to the published host installer; Villain is shown as unavailable/disabled in alpha.1 because that release does not contain the standalone controller.
- [ ] Give each choice one short, funny explanation.
- [x] Explain that Victim is the host application and Villain is a separate controller that connects only after secure pairing and explicit host approval. The public Help page provides this distinction and warns that Villain is not part of alpha.1.
- [x] Explain that the Victim owner must approve pairing before remote control is authorised. The Help page explains discovery is not authorisation, pinned HTTPS identity, matching verification codes and explicit host approval.
- [x] Keep the page simple and fast; the approved single-line headline remains uncluttered. The only addition is a small top-left Help link; the FAQ is a separate page.
- [x] Show the actual release version/channel and Windows compatibility; the Victim download link's accessible label/tooltip includes package size. Static and browser website checks protect the download metadata and loading states.
- [x] Show the published `0.1.0-alpha.1` as an experimental, host-only preview. The page identifies Finder as discovery-only and keeps Villain disabled; release loading uses exact canonical GitHub release assets, never CI artifacts.
- [x] Do not expose development artifacts as public stable downloads. The website's release loader accepts only the expected canonical assets from a public GitHub release and fails closed on malformed, incomplete or untrusted assets.

### Supporting site content
- [x] Add a four-step “How it works” explanation on the separate Help page. It describes Victim, Villain, trusted local discovery and secure code/host approval, and explicitly identifies the steps as unavailable in the published alpha.1.
- [x] Add a FAQ covering phone support, Windows support, local networks, discovery, pairing, offline hosts, privacy, sounds, Preview, updates, data preservation and uninstall. The page does not imply phone support.
- [x] Explain that no cloud account or public remote-control relay is required for direct local-network control, while Internet access is still needed for downloads and online release checks.
- [x] Explain why a controller must be paired: discovery alone does not authorise commands; the controller checks HTTPS identity/pin and verification code, and the host owner approves the request.
- [x] Add public privacy/security guidance within the Help page. It explains event-monitoring boundaries, trusted LAN, pinned HTTPS, local Forget versus host-side revocation and warns users not to publish secrets or pairing codes.
- [x] Add the official GitHub issue tracker as the public support/contact route, with guidance not to include passwords, pairing codes, tokens, private keys or private sound files.
- [x] Link to the official GitHub Releases page for release notes and version history. The FAQ distinguishes the published alpha.1 from development-only functionality.
- [x] Verify responsive layouts and keyboard navigation in real Chromium at desktop, tablet and narrow-phone viewport sizes. The tests check no horizontal overflow and logical Help/repository/download focus order; this does not claim native mobile-browser support.
- [x] Verify the favicon, page metadata, canonical URL and social-preview metadata for the landing and Help pages using the static website checker and browser suite.
- [ ] Check all links and download states before every release.

---

## 10. Visual and audio assets

**Priority: High**

- [x] Use the approved website FartClock icon as the canonical artwork for the host/Villain tray and native Windows executable resources, the installer and website favicon. The tray loads `assets/icon.ico` and falls back to the embedded PE icon resource before using a stock icon.
- [x] The legacy Finder uses the approved icon in alpha.1; the new Villain app and its native Windows executable resource use the same canonical icon on development.
- [x] Import the four prepared creator WAVs into the repository and built-in sound library; Fart 1 is the intended default and the two embedded/default copies are byte-identical. Asset commit [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a). Linux [49114801983](https://github.com/blobbyofficial/fartclock/actions/runs/49114801983) and Windows [49114801982](https://github.com/blobbyofficial/fartclock/actions/runs/49114801982) passed on `d94c698`; Windows enforced `check-assets.ps1 -RequireSoundLibrary` and the installer smoke used the real creator WAVs for per-user copy, byte parity, upgrade preservation, uninstall preservation and component opt-out. Physical listening, audio-device and tray/session validation remain post-preview QA and are required before stable.
- [ ] Verify the default WAV is PCM and passes the application's own validator.
- [ ] Verify the sound is not clipped, corrupted or unexpectedly loud.
- [ ] Ensure the sound is licensed/owned and suitable for distribution.
- [x] Keep the Windows ICO, website SVG and embedded dashboard/Villain SVG consistent. The SVGs embed the canonical 256px PNG frame from `assets/icon.ico`; the asset checker verifies the artwork payload, not just same-format file copies.
- [ ] Verify high-DPI icon rendering and Windows taskbar/tray appearance.
- [x] Installer setup wizard, uninstall display icon and Start Menu shortcut all reference the approved `assets/icon.ico`; Windows CI compiles and validates the installer. Physical high-DPI rendering remains open.
- [x] Verify icon artwork parity across ICO/SVG and extract both native Windows EXE icon resources in CI to compare the embedded artwork with the canonical ICO. Physical high-DPI/taskbar/tray rendering remains open.

---

## 11. Audio, playback and system effects

**Priority: High**

- [ ] Test WAV files at every supported bit depth, sample rate and mono/stereo configuration.
- [ ] Test malformed RIFF headers and malformed WAV chunks.
- [ ] Test zero-length or truncated audio data.
- [ ] Test unusually long audio files within the upload size limit.
- [ ] Test playback through multiple output devices.
- [ ] Test default output device changes while the app is running.
- [ ] Test muted and unmuted states.
- [ ] Test volume protection disabled and enabled.
- [ ] Verify volume restoration if a playback fails.
- [ ] Verify no playback is started if mute-state protection cannot safely inspect the device.
- [ ] Test concurrent preview and normal playback requests.
- [ ] Decide and document whether repeated accepted button presses queue, overlap or are rejected.
- [ ] Ensure the UI never says “played” when the backend only accepted a request.
- [ ] Test tint overlay click-through behaviour.
- [ ] Test overlay fade-in/fade-out.
- [ ] Test all/primary/random monitor targeting.
- [ ] Test monitor unplug/replug, DPI changes, display sleep and wake.
- [ ] Verify disabling the tint effect stops any overlay promptly.

---

## 12. Updates, signing and supply-chain trust

**Priority: High**

- [ ] Keep stable and preview channels separate.
- [ ] Verify semantic version handling and prerelease ordering.
- [ ] Verify manifests contain the correct channel, version, HTTPS installer URL, checksum and publication date.
- [ ] Reject unexpected installer hosts and unsafe redirects.
- [ ] Reject incorrect SHA-256 digests.
- [ ] Reject malformed, oversized and incomplete downloads.
- [x] Test update cancellation and interrupted downloads. Cancellation and mid-stream read failure both verify that the partial staged installer is removed.
- [ ] Test an installer that fails to launch.
- [ ] Test recovery after an interrupted upgrade.
- [ ] Test startup update mode and manual update mode separately.
- [ ] Ensure automatic installation remains explicitly opt-in.
- [ ] Ensure an update cannot be silently downgraded.
- [ ] Ensure the update manifest is changed only by the release workflow.
- [ ] Publish checksums alongside all public binaries.
- [ ] Review Windows Defender and SmartScreen on a clean machine.
- [ ] Investigate false positives with the relevant vendor; never tell users to disable antivirus.
- [ ] Assess a legitimate Authenticode code-signing certificate when practical.
- [ ] If signing is unavailable for alpha, clearly state the publisher/signature status.
- [ ] Avoid executable packing or obfuscation.

---

## 13. Automated checks and post-release physical QA

**Priority: Critical — automated checks before publication; physical QA after the first preview alpha**

### Automated
- [ ] Run `go test ./...`.
- [ ] Run the Windows-aware `go vet -unsafeptr=false ./...` path.
- [ ] Run Linux CI tests and Windows x64 compile checks.
- [ ] Run the Windows package workflow and inspect generated artifacts.
- [ ] Verify `scripts/sync-dashboard.ps1` has been run after dashboard changes.
- [ ] Verify `scripts/check-assets.ps1` passes.
- [ ] Verify installer input checks pass.
- [ ] Verify dashboard source and embedded copies are byte-identical.
- [ ] Add tests for every newly implemented trigger.
- [x] Add automated regression tests for BUG-001 at core, API and browser-interaction levels; add tests for every other fixed issue as fixes are made.
- [ ] Verify no CI workflow publishes a release on an ordinary push.

### Clean Windows 11 x64 machine
- [ ] Fresh install as a standard user.
- [ ] First launch and first-run setup.
- [ ] Tray launch and tray menu.
- [ ] Windows sign-in startup.
- [ ] Enable/disable and pause/resume.
- [ ] Manual playback and rapid repeat clicks.
- [ ] Fixed and random schedule.
- [ ] 1 ms interval validation and timer behaviour.
- [ ] Long interval validation (including one year).
- [ ] Quiet hours and manual/input limits.
- [ ] Keyboard and mouse triggers.
- [ ] All supported sound upload/preview/select/delete paths.
- [ ] Mute/volume protection.
- [ ] Tint overlay and multiple monitors.
- [ ] Settings persistence and recovery.
- [ ] Dashboard pairing and revocation.
- [ ] Update check and update installation.
- [ ] Upgrade and uninstall.
- [ ] Windows Defender/SmartScreen review.

### Second Windows machine and mobile controller
- [ ] Install FartClock on a second Windows 11 x64 machine.
- [ ] Discover both hosts independently.
- [ ] Connect to the intended host from Finder.
- [ ] Approve pairing on the host.
- [ ] Trigger a test sound from the paired controller.
- [ ] Verify an unpaired controller is denied.
- [ ] Revoke a controller and verify it immediately loses access.
- [ ] Test Android browser control.
- [ ] Test iOS browser control.
- [ ] Test reconnection after host restart and IP change.
- [ ] Test with mDNS unavailable and Finder fallback.
- [ ] Record the tested network layout, Windows build and result.

---

## 14. Documentation, repository and project hygiene

**Priority: Medium / High**

- [ ] Keep README feature claims aligned with actual implementation.
- [ ] Keep this readiness checklist updated as tasks are completed.
- [ ] Update development status after each major verification milestone.
- [ ] Keep setup instructions beginner-readable.
- [ ] Document build requirements and exact commands.
- [ ] Document the installer/Villain package contents and explicitly distinguish the legacy alpha.1 Finder ZIP.
- [ ] Document the ports used and why.
- [ ] Document firewall and network troubleshooting.
- [ ] Document pairing, revocation and local security boundaries.
- [ ] Document default sound and schedule behaviour.
- [ ] Document every trigger's event source and limitations.
- [ ] Document shutdown/logoff best-effort behaviour.
- [ ] Document update channels and how to roll back/recover.
- [ ] Keep development artifacts out of public release downloads.
- [ ] Keep secrets, local settings, test sounds and build output out of Git.
- [ ] Review workflow permissions and third-party action versions.
- [ ] Ensure normal pushes cannot publish a release.
- [ ] Keep release approvals explicit and auditable.
- [ ] Review open issues and close only those genuinely fixed.
- [ ] Review repository description, topics, licence and support links.

---

## 15. Public alpha publication and subsequent release sign-off

**Priority: Critical — publication / stable-release gates**

The first preview, `v0.1.0-alpha.1`, was published on 13 December 2026 under the explicit `ALPHA-TESTING-DEFERRED` acknowledgement. That narrow permission applies only to the already-published host-only alpha; it does not mark physical QA as passed and must not be reused automatically for alpha.2 or a stable release. PR #16 is still open on `development`; the next version must be reviewed and built from the approved `main` commit.

- [x] Complete the first-preview pre-publication implementation, security, automated CI/package and owner-approval gates under the recorded alpha1 testing deferral. This does not close the physical QA gates below.
- [x] Fix the source-level rapid-Play/repeated-click issue and cover it with core, API and browser regression tests. Real Windows/audio-device testing remains open.
- [x] Record the initial preview-alpha risk and the `ALPHA-TESTING-DEFERRED` acknowledgement.
- [ ] Complete Windows clean-machine, second-device discovery, audio/tray/session and installer lifecycle QA before any stable release.
- [x] Reuse the canonical icon across website, host, Villain, installer and native Windows EXE resources; hosted CI validates cross-format artwork and extracts/verifies both EXE icon resources. Physical high-DPI rendering remains open.
- [x] Replace the provisional default with the selected creator-supplied Fart 1 WAV; real files pass the packaging and installer lifecycle checks. Physical listening/device verification remains open.
- [x] Build separate Victim Setup and Villain ZIP packages on development. The published alpha.1 retains its original host installer and legacy discovery-only Finder ZIP.
- [x] Generate and validate SHA-256 checksums for the development Setup and Villain packages. Final release hashes must still be checked against the owner-approved candidate.
- [ ] Verify the public website download links resolve to the exact assets for each published version; preserve the existing alpha.1 links until a future release is approved.
- [x] Validate stable/preview manifests and package checksums in hosted CI; inspect the exact candidate manifest again before publication.
- [ ] Complete owner review of privacy, security, FAQ and support copy for the next release.
- [x] The alpha.1 release notes explain its experimental host-only scope and the outstanding physical validation.
- [ ] Review PR #16, configure the outstanding repository protections, and obtain explicit owner approval for any later candidate. PR #16 remains unmerged.
- [x] Publish the first preview/alpha only after the recorded pre-release gates and explicit owner approval; the alpha.1 publication and testing deferral are documented above.
- [ ] After publication, verify a fresh user can download, install, launch, use, update and uninstall the host/Villain release using only the public instructions.

### After publication
- [ ] Complete the outstanding Windows 11, audio/tray/session, installer and second-device discovery QA listed in Section 13 before any stable release.
- [ ] Monitor issue reports and false-positive antivirus reports.
- [ ] Prioritise security and data-loss reports immediately.
- [ ] Reproduce bugs before assigning them a fix.
- [x] Test an automated in-place upgrade from published `v0.1.0-alpha.1`: Windows CI downloads the exact public installer, verifies its pinned SHA-256, installs it and upgrades to the current build, then checks version replacement, startup/settings/sound preservation and uninstall data retention.
- [ ] Physically test the public update-feed flow and previous-version upgrade/rollback on a clean Windows 11 standard-user account.
- [ ] Keep release notes and the website current.
- [ ] Do not call an alpha “stable” until the stability and support requirements have genuinely been met.

---

## Decisions to preserve

- FartClock remains a lightweight Windows tray utility.
- The dashboard remains hosted locally by the FartClock machine.
- There is no requirement for a cloud account or public remote-control server.
- The Victim download installs the host app; the Villain download runs its own interface and connects to the host through its authenticated HTTPS API.
- The host must approve controllers before they can act.
- Every trigger remains opt-in and visible.
- The scheduler supports millisecond precision and long intervals; operating-system timer accuracy and the single-playback audio path remain real-world constraints.
- No public alpha is published just because CI compiles. The first preview alpha may precede physical Windows/network/installer QA only under the explicit owner-approved `ALPHA-TESTING-DEFERRED` gate; security restrictions and automated CI/package checks remain pre-release requirements, and the physical QA backlog must be completed before stable.
