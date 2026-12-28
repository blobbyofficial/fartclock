# FartClock — Two-Application Product Completion Checklist

> **Goal:** deliver two complete, independently runnable Windows applications: **FartClock Victim** (the host) and **FartClock Villain** (the controller). Both must be understandable, dependable products with separate lifecycles and packages. A second executable or a matching dashboard is not, by itself, proof that the second app is finished.

**Audit date:** 27 December 2026  
**Active development branch:** `development`  
**Audited application-code HEAD:** `922311d3eb94260c03b2851a000655badabd5103` (PRs #19, #20, #22, #24, #26, #28, #30, #31 and #34 merged into `development`; API capabilities, trigger parity, onboarding, shutdown safety, first-run defaults, explicit trusted-device controls and responsive Victim/Villain dashboard coverage with the 844×390 Schedule overflow fixed are implemented)  
**Current development PR:** [#36 — Windows support and Villain usability foundations](https://github.com/blobbyofficial/fartclock/pull/36) — open, targeting `development`; its feature-branch changes are not yet integrated.  
**Separate main integration PR:** [#16 — standalone Villain controller and Windows startup settings](https://github.com/blobbyofficial/fartclock/pull/16) — open, targeting `main`.  
**Latest fully verified feature-branch CI:** PR #36 application/site head `866ce9d2351c87440e0ad3c4508261878fe9c691`; [Linux CI 52167903955](https://github.com/blobbyofficial/fartclock/actions/runs/52167903955) and [Windows package CI 52167903924](https://github.com/blobbyofficial/fartclock/actions/runs/52167903924) both passed. Linux includes the new public Help/FAQ static and Chromium checks, Victim/Villain browser suites, Go tests, static analysis, race detector and Windows x64/target checks. Windows includes native builds, installer lifecycle, upgrade from alpha.1, data preservation and package checksums. PR head `b6305b2` adds documentation/checklist updates after that verified application/site head and has fresh CI runs in progress.
**Latest audited CI:** PR #34 Linux CI [51050478110](https://github.com/blobbyofficial/fartclock/actions/runs/51050478110) and Windows package CI [51050478125](https://github.com/blobbyofficial/fartclock/actions/runs/51050478125) — both passed on PR head `5735d100f1629c13172af97fb7bfb118f64a8e50`, subsequently squash-merged as `922311d`. PR #31 Linux CI [51044701930](https://github.com/blobbyofficial/fartclock/actions/runs/51044701930) and Windows package CI [51044702106](https://github.com/blobbyofficial/fartclock/actions/runs/51044702106) also passed; earlier responsive workflows are recorded in the implementation batch.  
**Checklist count at this audit:** 240 completed, 210 open, 450 total (excluding the two checkbox examples in this legend).

## How to use this checklist

- `[x]` means the implementation is present in the audited development source or the current open development PR branch identified above. A PR-only change is **not yet integrated into `development`**. It does **not** mean it has passed real-machine, network, accessibility or release testing.
- `[ ]` means work, evidence or verification is still required. A placeholder, hidden control or passing compile does not count as completion.
- Keep implementation checks, automated CI, and physical/manual QA separate.
- Test Victim and Villain together as a system, but also test each application when the other is not installed or running.
- Keep changes on `development`. Do not merge PR #16, publish a release, update the public download links or deploy the website without explicit owner approval.
- Do not weaken the transport boundary to make discovery or remote control appear to work. Security, unauthorised access, credential exposure and data-loss defects are never deferrable.

## Implementation batch — 20 December 2026

The following source-level improvements were added on `development` with focused regression coverage. The current-head CI result must be checked before treating them as fully verified; Windows-only DPAPI lifecycle tests require the Windows runner.

- [x] Make Victim per-trigger sound/cooldown override controls reflect the current enable state without discarding stored preferences.
- [x] Add a local-session-protected Villain “Forget” action for a saved host, with explicit wording that host-side approval remains until Logout or revocation from Victim.
- [x] Refresh saved host metadata only after validating the existing certificate pin, retaining the existing credential and pin.
- [x] Make protected Villain vault replacement recoverable with backup/rollback and corrupt-primary preservation.
- [x] Enforce the controller's maximum proxied response size before returning host data to the local browser.
- [x] Expose and display privacy-safe heartbeat attempt/success timestamps; back off UI status polling during outages.
- [x] Add Go and Chromium regression tests for these behaviours. Real two-PC and physical Windows testing remains outstanding.

---

## Implementation batch — 20 December 2026 (second batch)

The following source-level improvements were added on `development`. They have focused regression tests; current-head hosted CI and physical Windows/two-PC QA must still be recorded separately.

- [x] Clear process-local live-session state immediately when host remote control is disabled, one controller is revoked or logs out, all controllers are revoked, the trust store is reset, or the HTTPS identity/listener is cleared. Preserve unrelated controllers' live state when a single controller is removed.
- [x] Prune orphaned heartbeat entries when expired credentials are removed, and ensure the host never reports a controller connected while remote control, trust-store integrity or the HTTPS identity is unavailable.
- [x] Reject zero, stale or implausibly future heartbeat timestamps rather than allowing them to create or preserve a live session.
- [x] Distinguish a host-owner-disabled remote-control state from a network outage in Villain. Keep the saved pairing intact while disabled, preserve that state after a failed manual retry, and return to Connected after the host owner re-enables access.
- [x] Back off failed process-owned heartbeat attempts with a bounded 10/15/20/25-second retry cadence, retaining the normal 10-second healthy cadence and remaining within the host's 30-second live-session expiry window.
- [x] Ensure selecting or pairing a host wakes the worker for an immediate authenticated check, and that the timer is restarted after the wake.
- [x] Verify failed trust-store persistence does not prematurely clear live state or revoke an in-memory valid controller.
- [x] Serialize concurrent host scans and clear stale unpaired discovery advertisements after an interrupted/failed scan; keep saved hosts independently selectable through the protected vault.
- [x] Add regression coverage for trust changes, logout, expiry, TLS listener teardown, heartbeat timestamp validation, disabled/re-enabled remote access, immediate wake, retry-delay bounds and stale/overlapping scans. Hosted verification and physical network checks remain separate acceptance gates.

---

## Implementation batch — 20 December 2026 (shared trigger policy)

- [x] Route keyboard, mouse, startup, sign-in, session, idle/resume and selected-application events through the same locked core playback policy. The policy checks current trigger configuration and the global playback gates before reserving the audio worker.
- [x] Apply a per-trigger 700 ms debounce to duplicate hook/OS notifications. Debounce is keyed by trigger identity, so one input type or unrelated event does not suppress another trigger.
- [x] Start the user-configured per-trigger cooldown only after audio playback succeeds. A failed audio backend no longer consumes the trigger's cooldown, matching the existing global cooldown and hourly-counter behaviour.
- [x] Add a policy matrix covering master disable, pause, quiet hours, active playback, global cooldown, hourly cap, per-trigger cooldown and unavailable trigger sounds; add duplicate-OS-event and failed-playback regression tests.
- [x] All four Linux/Windows push/PR workflows passed on application-code commit `163e103`. This verifies automated code/build checks only; real trigger behaviour across Windows sessions and devices remains in the physical QA list.

---


## Implementation batch — 21 December 2026 (Villain trigger parity)

- [x] Expose the full Victim-owned Windows/session, idle/resume and selected-application trigger configuration in Villain, including event enablement, idle threshold, executable watch list and exclusions.
- [x] Expose each of the 12 trigger IDs' own sound override and cooldown in Villain. The explicit inherit-global choice follows Victim's global selected sound; disabled triggers retain their stored preferences and their controls are disabled rather than cleared.
- [x] Persist Villain changes to the selected Victim through the existing authenticated settings API. Preserve keyboard/mouse legacy flags and mirror them into the typed trigger map.
- [x] Explain that global cooldown and hourly cap continue to apply to manual/input/system/application playback; per-trigger cooldown adds further spacing and does not bypass global limits; timed scheduling remains separate from manual/input rate limits.
- [x] Add a Chromium test that exercises the standalone Villain trigger editor and checks the exact remote settings payload, disabled preferences, dependency behaviour, sound inheritance and global-limit explanation. Add embedded-asset assertions to the Villain Go tests.
- [x] Linux and Windows package CI passed on PR #20, including the new Chromium test, Go unit tests, race detector, Windows-aware vet, application builds, installer lifecycle, alpha.1 upgrade checks, packages and checksums.

Physical paired-PC verification of every new controller control remains open in the manual QA sections below.

---


## Implementation batch — 21 December 2026 (Windows event-trigger onboarding and help)

- [x] Explain automatic Windows startup separately from trigger settings: Start with Windows launches the process, The Grand Entrance is the startup event, The Main Character Arrives is a separate sign-in event on the same Windows-started launch, and manual launch is independent. Enabling both automatic-start and sign-in triggers intentionally allows both sounds.
- [x] Explain WTS session lock/unlock events and their limits; explain idle/activity-resumed events using Windows' aggregate last-input timestamp, five-minute default and 30-second-to-24-hour range; explain selected executable start/exit monitoring, exclusions and privacy boundaries.
- [x] State that session-ending playback is best-effort after Windows confirms the session is ending, can be cut short, and never delays sign-out, shutdown or restart.
- [x] Add an expandable explanation to Victim first-run onboarding, a linked detailed guide at `docs/WINDOWS-EVENT-TRIGGER-GUIDE.md`, and a README summary.
- [x] Fix host-local dashboard landing: the normal dashboard URL opens Overview so the first-run guide is visible; the tray's Manage devices command uses the explicit local `?view=devices` URL. Add Windows URL helper tests, a Go embedded dashboard assertion and Chromium tests for both navigation paths and the onboarding content.
- [x] Keep canonical and embedded Victim HTML, CSS and JavaScript in byte-for-byte parity.
- [x] PR #22 merged into `development` as `f517c40`; Linux CI [50794103390](https://github.com/blobbyofficial/fartclock/actions/runs/50794103390) and Windows package CI [50794103373](https://github.com/blobbyofficial/fartclock/actions/runs/50794103373) passed.

Physical two-PC, Windows session, sleep/resume, shutdown and accessibility checks remain open in the manual QA sections. The separate shutdown/logoff acceptance item remains open for its own audit.

---

## Implementation batch — 21 December 2026 (session-ending trigger safety)

The shutdown/logoff acceptance item has been verified and closed in source and automated checks:

- Windows dispatches the `session_ending` event only from confirmed `WM_ENDSESSION`; a cancelled shutdown does not enqueue playback.
- Dispatch is deliberately non-blocking. `sendTray` uses a non-blocking channel send; if the queue is full or unavailable, the best-effort event is dropped rather than delaying Windows.
- Audio playback remains outside the Windows window procedure and is not awaited by shutdown handling.
- Victim and Villain both warn that Windows may terminate FartClock or its audio output before the sound finishes; neither UI promises completion or suggests shutdown is delayed.
- Windows regression tests cover confirmed/cancelled session-end dispatch and queue-full non-blocking behaviour. Chromium tests check both app warnings.
- PR #24 merged into `development` as `f855600`; Linux CI [50796197260](https://github.com/blobbyofficial/fartclock/actions/runs/50796197260) and Windows package CI [50796197192](https://github.com/blobbyofficial/fartclock/actions/runs/50796197192) passed.

This does not close the separate physical QA tasks for real Windows sign-out, shutdown and restart on supported hardware.

---

## Implementation batch — 21 December 2026 (explicit first-run configuration)

- [x] Show a live summary of the actual saved master enablement, schedule interval, selected sound, Windows startup preference, active event-trigger count, global limits, quiet-hours state and visual/audio effects.
- [x] Add direct first-run review navigation for Schedule, Sound Library, Triggers, Startup and Screen & audio. Verify navigation does not issue a settings write or dismiss the welcome panel.
- [x] Make completion say **Keep these settings** and skipping say **Skip guide (keep current settings)**; the guide does not change settings unless the user explicitly edits them in a settings page.
- [x] Make a clean install opt out of Windows automatic startup by default; keep upgrade initialization sourced from the existing Run-key value.
- [x] Extend installer/browser regression coverage for fresh-install auto-start off, explicit opt-in, preference preservation through failed/successful upgrade and repair, live startup summary, default values, review routes and no-save navigation.
- [x] Synchronize canonical and embedded Victim dashboard HTML, CSS and JavaScript; update README with the fresh-install defaults and review flow.
- [x] PR #26 merged into `development` as `d79ce7d`; Linux CI [50801349799](https://github.com/blobbyofficial/fartclock/actions/runs/50801349799) and Windows package CI [50801349604](https://github.com/blobbyofficial/fartclock/actions/runs/50801349604) passed.

Physical fresh-account installation and first-run walkthrough on supported Windows versions remains a manual QA task; the installer workflow is automated Windows CI, not a substitute for owner-operated acceptance testing.
---

## Implementation batch — 21 December 2026 (explicit trusted-device actions)

- [x] Add a visible Victim/Villain action guide explaining Rename (display label only), Revoke (one approval and session), Revoke all (all approvals and pending requests) and Reset trust store (recovery-only, irreversible, disables remote control and requires re-pairing).
- [x] Clarify that disabling remote control blocks sessions but does not remove approvals; use Revoke to remove trust.
- [x] Strengthen rename, single revoke, revoke-all and trust-reset confirmations with target, scope, session effect and reconnection requirements; add busy and error states for reset/revoke-all.
- [x] Improve the trust-store storage warning and README; distinguish Villain's local Forget from host-side Log out/Revoke.
- [x] Add backend reset regression for persisted empty/disabled trust store and cleared controller, pending request and heartbeat state.
- [x] Add Chromium coverage for rename/revoke/revoke-all/reset cancellation and confirmation paths, plus embedded Victim/Villain source assertions.
- [x] Keep canonical and embedded Victim HTML, CSS and JavaScript byte-for-byte identical. PR #28 merged as `87bdfc7`; Linux CI [50857561868](https://github.com/blobbyofficial/fartclock/actions/runs/50857561868) and Windows package CI [50857561914](https://github.com/blobbyofficial/fartclock/actions/runs/50857561914) passed.

Clear-history and destructive sound-action recovery remain a separate open item; the broader checklist line is intentionally not marked wholly complete.
---

## Implementation batch — 22 December 2026 (responsive Victim/Villain dashboard coverage)

- [x] Add all-view Chromium sweeps for Victim and standalone Villain at phone portrait 320×740, 360×800 and 390×844; phone landscape 844×390; tablet portrait 768×1024; tablet landscape 1024×768; standard desktop 1280×900; and wide desktop 1920×1080.
- [x] At every profile, verify the CSS orientation matches the viewport, the document/body do not horizontally overflow, active-view controls remain within the viewport and navigation targets are at least 44 px high.
- [x] Fix issues found by the expanded sweep: stack nested random-interval controls before they overflow, use a compact horizontal sidebar for wide but shallow landscape windows, and enforce 44 px navigation target height across all widths.
- [x] Keep canonical Victim CSS and embedded Victim CSS synchronised; share the responsive layout rules with Villain.
- [x] PR #30 merged as `1e80114` (six phone/tablet/landscape profiles) and PR #31 merged as `86e65be` (adds standard/wide desktop). The first 844×390 viewport run then exposed a 19 px overflow in the right-hand Schedule duration selector. PR #34 merged as `922311d` and stacks the whole Schedule settings grid—not just the nested Minimum/Maximum fields—below 1120 px in both Victim and Villain. The repeated six-profile browser sweep passed, with Linux CI [51050478110](https://github.com/blobbyofficial/fartclock/actions/runs/51050478110) and Windows package CI [51050478125](https://github.com/blobbyofficial/fartclock/actions/runs/51050478125) both green. Earlier PR #30/#31 Linux and Windows workflows also passed; see their links in the previous audit record.


- [x] Fix the remaining 844×390 Schedule overflow discovered by the new all-view sweep: stack the Schedule settings-card grid and nested duration controls below 1120 px in both apps; keep Victim canonical/embedded CSS in byte-for-byte parity. PR #34 merged as `922311d`; Linux CI [51050478110](https://github.com/blobbyofficial/fartclock/actions/runs/51050478110) and Windows package CI [51050478125](https://github.com/blobbyofficial/fartclock/actions/runs/51050478125) passed.

Automated browser coverage does not replace real Windows hardware testing of touch input, physical portrait/landscape rotation, 100–200% OS DPI scaling, browser zoom, text enlargement or assistive technology. Those remain separate open QA items.
---

## Implementation batch — 22 December 2026 (Windows platform and system requirements)

- [x] Define the supported OS policy for both applications: currently serviced Windows 11 client editions; Windows 10, Windows Server and Windows IoT are not supported targets.
- [x] Define the architecture boundary: native x64/AMD64 is supported; 32-bit x86 is unsupported; Windows ARM64 is explicitly best-effort only because the current build is x64 and native/physical ARM64 validation is absent.
- [x] Document the Windows 11 hardware baseline, per-application requirements, audio/browser/network dependencies, and Victim/Villain port boundaries in `docs/SYSTEM-REQUIREMENTS.md`.
- [x] Raise the Victim installer's `MinVersion` to `10.0.22000` and update `scripts/check-installer.ps1` to prevent a silent reversion to the previous Windows 10 minimum. Inno Setup supports build-number checks in this directive.
- [x] Link the requirements document from the README.
- [x] PR [#36](https://github.com/blobbyofficial/fartclock/pull/36) Linux CI [51053271946](https://github.com/blobbyofficial/fartclock/actions/runs/51053271946) and Windows package CI [51053272085](https://github.com/blobbyofficial/fartclock/actions/runs/51053272085) passed. Physical Windows, ARM64 and paired-computer verification remain separate manual QA; no such tests are claimed here.

---

## Implementation batch — 22 December 2026 (Villain startup and product identity)

- [x] Add optional Villain start-at-sign-in with a separate HKCU Run value named `FartClock Villain`; it is off by default and never changes Victim's `FartClock` Run entry.
- [x] Expose the same setting in Villain's local Startup page and notification-area menu. Startup launches the controller with `--background`, so the tray and local service start without opening a browser.
- [x] Keep the Villain startup API behind the existing loopback, Host/Origin and local-session protections; add it to the API capability matrix and cover rejected cross-origin/unauthenticated requests, malformed payloads and unsupported methods.
- [x] Add Windows regression coverage proving that the Villain Run value can be enabled/disabled without changing Victim's value, and Chromium coverage for the default-off state and on/off UI flow.
- [x] Document turning startup off before removing or moving the portable application folder.
- [x] Display the controller executable's own version in Villain; label the Updates page's version as the selected Victim host version. The local API obtains the controller version from the build before opening the listener.
- [x] Align the public download label with “standalone FartClock Villain controller” and update site metadata/tests to match the Windows 11 x64 support policy.
- [x] Linux CI [51078548979](https://github.com/blobbyofficial/fartclock/actions/runs/51078548979) and Windows package CI [51078549024](https://github.com/blobbyofficial/fartclock/actions/runs/51078549024) passed after the version-constructor change. The site copy update then passed Linux CI [51078828160](https://github.com/blobbyofficial/fartclock/actions/runs/51078828160) and Windows package CI [51078827941](https://github.com/blobbyofficial/fartclock/actions/runs/51078827941). These are hosted checks, not physical Windows sign-in QA.

---

## Implementation batch — 22 December 2026 (settings scope and destructive-action recovery)

- [x] Clarify local-versus-remote settings ownership in both Overview pages. Victim explains host-local settings and paired-controller capability; Villain distinguishes settings applied to the selected Victim from its own Startup preference and saved-host list. The canonical Victim page was synchronised to the embedded dashboard.
- [x] Cover both scope notices with Chromium assertions in the Victim dashboard and standalone Villain controller.
- [x] Make Activity clearing confirmation explicit about scope: only the current in-memory Activity list is cleared; settings, playback totals and sound files are not changed.
- [x] Make user-sound deletion confirmation explicit about the host-local file, irreversible removal and recovery by uploading the original WAV. On failure, the row remains visible and the UI states the file remains available.
- [x] Add browser regressions for cancelling Activity clear and sound deletion (no request sent), simulated server failures (existing state remains visible and the controls recover), and successful operations.
- [x] Extend core regression coverage to explicitly reject deletion of the built-in `default.wav`; existing tests also cover selected and currently previewed sounds.
- [x] Linux CI [51080504989](https://github.com/blobbyofficial/fartclock/actions/runs/51080504989) and Windows package CI [51080504952](https://github.com/blobbyofficial/fartclock/actions/runs/51080504952) passed on the source head containing these changes.

---

## Implementation batch — 23 December 2026 (session trust, offline recovery and update ownership)

- [x] Replace URL-derived session trust with server-confirmed Victim session classification. The dashboard is fail-closed while checking or when classification fails; only a confirmed local session receives Devices/Startup/diagnostics/Activity-clear controls, and only an authenticated remote session receives Logout.
- [x] Defer the tray's Devices deep link until the server confirms the browser is local to the Victim host.
- [x] Exercise both apps' phone/tablet/landscape layouts with coarse-pointer touch emulation and 44px/40px tap-target assertions. The new Villain manual-update panel and long Windows paths wrap on narrow screens.
- [x] Add Villain offline/disabled/discovery browser coverage: offline notice and manual retry, distinct remote-disabled state, recovery without losing pairing, and a failed discovery scan which retains a saved secure host.
- [x] Add a Go heartbeat transport-outage/recovery test. The failed check marks the host offline, retains pairing and last-success time, records the attempt, and a later successful heartbeat restores connected state.
- [x] Clarify update ownership in Villain: its Updates page checks/installs the selected Victim's verified Stable/Preview updates; Villain itself is updated manually from the standalone ZIP. Document checksum, exit, stable-path replacement, restart and retained vault/log data. Browser tests assert both workflows are distinct.
- [x] Make offline Logout conservative: when Victim does not confirm the request, Villain keeps the saved credential and explains that host-side approval status is unknown. Add a Go regression covering retained pairing and credentials.
- [x] Verify Forget remains local-only for an unreachable selected host and does not send a remote request. Make the success message reiterate that Victim-side approval remains until separately revoked.
- [x] Add pairing-cancel outage coverage: local pending request is cleared but the result correctly reports that Victim could not be notified. The UI distinguishes host-notified cancellation from local-only cancellation.
- [x] CI on source head `a7f466c5c4dc109c28e5427f688d60f2362c167e`: Linux [51300293394](https://github.com/blobbyofficial/fartclock/actions/runs/51300293394) and Windows package [51300293365](https://github.com/blobbyofficial/fartclock/actions/runs/51300293365) both passed. Linux included all three Chromium suites, Go unit tests, static analysis, race detection, Windows x64 cross-build/icon checks and Windows-target static analysis. Windows included Go tests/vet, native app builds, installer compilation, fresh install, upgrade/uninstall, user-data handling and package/checksum generation.

---

## Implementation batch — 23 December 2026 (settings-save failure recovery)

- [x] Make failed settings saves explicit in both Victim and Villain. The UI now explains that the server did not confirm the save, keeps the edited form values available for retry, and tells the user that refreshing discards the draft.
- [x] Add a Victim Chromium regression that simulates a 500 response for trigger settings, asserts the persisted host settings remain unchanged while the edited checkbox stays checked, verifies the Save button recovers, retries successfully and restores the fixture.
- [x] Add the equivalent Villain Chromium regression for remote Screen & audio settings, proving a failed host save does not mutate the host's saved settings and that the same draft can be retried.
- [x] Keep canonical Victim dashboard script and embedded executable copy byte-for-byte identical; the Windows asset gate caught and corrected one missed sync before the passing run.
- [x] Linux CI [51303172956](https://github.com/blobbyofficial/fartclock/actions/runs/51303172956) and Windows package CI [51303172970](https://github.com/blobbyofficial/fartclock/actions/runs/51303172970) passed on PR source head `19850a8d8e8a2fb746103dd904384fd5ef8d5e8a`. Linux included the website and both dashboard Chromium suites, Go tests, static analysis, race detector, Windows x64 cross-build/icon verification and Windows-target static analysis. Windows included asset parity, Go tests/vet, native builds, installer lifecycle, upgrade/uninstall, data-preservation and package/checksum verification.

> The broader checklist item “Verify every page has loading, empty, success, warning, disabled and error states” remains open. These tests close the specific settings-save failure/retry path but do not claim full state coverage for every form and page.

---

## Implementation batch — 23 December 2026 (unsaved-settings navigation protection)

- [x] Track actual user edits in Victim and Villain settings sections (Triggers, Schedule, Screen & audio, Updates) rather than inferring dirty state from default/normalised form values.
- [x] Before switching away from an edited section, ask whether to discard the draft. Cancelling keeps the user on the same page with the draft intact; confirming discard rerenders from the last saved settings and continues navigation.
- [x] Warn before closing or refreshing a browser page with an unsaved settings draft.
- [x] Clear the dirty marker only after a successful save or an explicit discard. A failed save retains the draft and the earlier retry behaviour remains in place.
- [x] Add browser coverage in both Victim and Villain for cancel-and-stay, accept-and-discard, and restoring the last saved setting on re-entry.
- [x] Sync the canonical Victim dashboard JavaScript to its embedded executable copy.
- [x] Linux CI [51305837667](https://github.com/blobbyofficial/fartclock/actions/runs/51305837667) and Windows package CI [51305837795](https://github.com/blobbyofficial/fartclock/actions/runs/51305837795) passed on source head `d8250e782a69e6a4dc808a338dfafbe08d5a6968`. Linux includes all browser suites, Go tests, static analysis, race detector and Windows cross-build checks; Windows includes native builds, installer lifecycle, upgrade/uninstall, data preservation and package/checksum validation.

> The broader requirement to test every control, validation message and all page states remains open. This batch specifically covers settings draft loss and save recovery; it is not a claim that every field's validation behaviour has been exhausted.

---

## Implementation batch — 27 December 2026 (explicit Villain host identity labels)

- [x] Distinguish a saved, paired host from a newly discovered host and a saved host that is not present in the current scan. Keep the selected-host pairing step separately labelled.
- [x] Validate the discovery record's HTTPS port range, stable per-installation TLS hostname and 64-character hexadecimal certificate fingerprint before enabling the Select/Connect control. A malformed or mismatched identity is labelled as untrusted and cannot be selected from the picker.
- [x] Explain that discovery is not proof of identity and that the TLS identity and certificate pin are checked during the secure connection. First-time pairing still requires a matching verification code and explicit host approval.
- [x] Add Chromium regression coverage for a rediscovered saved host, a new host, a malformed fingerprint, a mismatched TLS hostname and the selected-host transition.

This is a user-interface gate and an explanation of existing backend checks, not a replacement for them. The backend remains authoritative: it validates the discovery advertisement, certificate hostname and fingerprint on the HTTPS connection. Physical network and two-computer QA remain open.

---

## Implementation batch — 27 December 2026 (host switching, draft protection and event concurrency)

- [x] Add a Go regression proving that two saved hosts retain their own controller tokens and certificate fingerprints when selected in sequence and when switching back. The test also verifies the old host's heartbeat/connection state is reset and neither vault record is mutated.
- [x] Add Chromium coverage showing two paired saved hosts as separate entries, connecting to each after an explicit disconnect, then selecting a new unpaired host. The test checks the selected host IDs in order; it does not claim physical network isolation.
- [x] Apply one unsaved-settings confirmation path to manual Refresh, Villain Disconnect and Logout in both Victim and Villain dashboards. Cancelling keeps the app open and preserves the draft; confirming discards the draft before the action proceeds.
- [x] Add browser regression coverage for cancelling and confirming manual Refresh, Villain Disconnect and Logout while a settings draft is dirty.
- [x] Capture the playback-policy timestamp only after acquiring the core policy mutex. This prevents concurrent event calls whose timestamps were taken before locking from appearing to arrive out of order and bypassing per-trigger debounce. The existing concurrent-event regression now passes under the race detector.

The multi-host acceptance item above remains open: these tests prove separate saved credentials/fingerprints and reset of local heartbeat state, but do not yet prove per-host settings isolation on two physical computers or full discovery/pairing behaviour across a real network. Physical Windows, audio, sleep/resume and Defender/SmartScreen validation also remain open.

---

## 0. Product definition and boundaries

### Product split

- [x] Give Victim and Villain distinct Windows entry points and executable names.
- [x] Give each process its own single-instance and shutdown lifecycle.
- [x] Keep the Victim useful without Villain installed, paired or online.
- [x] Keep Villain useful as a standalone controller without Victim's dashboard, files or process installed on the controller computer.
- [x] Bundle the Villain UI and serve it from Villain's own loopback-only local server.
- [x] Keep the browser as the Villain rendering surface by design; it must open the local Villain UI, never the Victim dashboard.
- [x] Finalise and document the supported Windows versions, CPU architectures and minimum system requirements for both apps. See [system requirements](SYSTEM-REQUIREMENTS.md); the Victim installer requires Windows 11 build 22000 or later, and CI guards this minimum.
- [x] Define a clear feature-ownership matrix: what belongs to the host, what the controller may operate remotely, and what must remain host-local. See [API capability and feature ownership matrix](API-CAPABILITY-MATRIX.md).
- [x] Decide and document whether Villain remains a portable ZIP application or receives its own installer. Villain remains a portable ZIP for the initial standalone release; the package includes install, shortcut, manual update and removal instructions in `README.txt`. See [the portable package guide](VILLAIN-PORTABLE-README.txt).
- [x] Define whether Villain should offer optional start-at-sign-in. It is optional and off by default, uses a distinct per-user `FartClock Villain` Run entry, and does not modify Victim's separate `FartClock` startup value. The Startup page and Villain tray menu both control it; launch uses `--background` to start quietly without opening a browser.
- [x] Confirm product naming, user-facing terminology and version display are consistent across both apps, the website and the packages. The website names the separate Villain controller and states the Windows 11 x64 support target; the ZIP contains `FartClock-Villain.exe` and a matching `VERSION.txt`; the Villain sidebar shows the controller executable version while Updates explicitly labels the connected Victim's host version. Linux and Windows CI cover the relevant website, Go and browser regressions.

### Non-negotiable boundaries

- [x] Victim owns the sound engine, scheduler, Windows triggers, sound files, host settings and pairing trust store.
- [x] Villain owns its saved hosts, controller credentials, local UI session, scan/pair/connect lifecycle and controller tray.
- [x] A discovered host is not an authorised host.
- [x] A matching pairing code alone does not grant access; the host user must explicitly approve the device.
- [x] The host's remote-control setting defaults off.
- [x] Remote controller credentials and commands never travel over plain HTTP.
- [x] Host-only device-management and trust-store APIs are not included in Villain's remote API allow-list.
- [x] Add an explicit, tested capability matrix for every local and remote API operation so the boundary remains clear as new features are added. [PR #19](https://github.com/blobbyofficial/fartclock/pull/19) is merged into `development`; hosted Linux CI and the full Windows package workflow passed.

## Implementation batch — 20 December 2026 (queued settings safety)

- Verified that the event's preliminary eligibility snapshot is not trusted for playback: the core rechecks the current master/trigger state and reads the current per-trigger sound while holding the same lock used for the playback reservation.
- Added ownership boundaries for mutable settings: construction and settings writes take deep copies of trigger maps and application lists; `Settings()` and `State()` return independent copies so callers cannot mutate live settings outside the lock or persistence path.
- Added regression tests for queued-event disable, queued-event sound-override changes, caller mutation after construction/save, and mutations of settings returned by both accessors.
- All four Linux/Windows push/PR workflows passed on application-code commit `9c67bde`; hosted checks do not replace real Windows event/session QA.

---

## Implementation batch — 20 December 2026 (Activity outcomes)

- Victim and Villain Activity rows now use the same structured layout: event category and message, timestamp, result badge, source, trigger, selected sound, controller name and explanatory reason.
- The playback lifecycle now distinguishes `accepted` (policy passed and playback reservation secured) from `started` (audio worker entered the player). Terminal outcomes remain `completed` or `failed`; scheduled overlap is `skipped`; policy/rate-limit/availability rejection is `blocked`.
- Added an explicit Accepted badge and styling to Victim and synchronised its embedded dashboard assets. Villain now renders the same structured Activity metadata and six distinct result badges rather than only generic kind/message text.
- Expanded Chromium coverage for all six Victim result classes, added a core ordering/attribution test for Accepted → Started, and added a Villain bundled-renderer/style regression test.
- All four Linux/Windows push/PR workflows passed on application-code commit `28e4843`.

---

## Implementation batch — 20 December 2026 (scheduler timers)

- Added live scheduler-loop regression tests for pause/resume, automatic timed-pause expiry, quiet-hours suppression and wake-up, and actual random interval executions (not just testing the random-duration helper).
- Added a rapid interval-reconfiguration test: three successive timer updates must cancel earlier deadlines and fire using only the final saved interval. Existing fixed-interval reset, master disable/enable, playback-overlap and long-interval tests remain in place.
- The tests use real Go timers with bounded scheduling-jitter allowances. They do not verify Windows sleep/hibernate, wall-clock changes, timezone changes or physical timer accuracy; those remain separate Windows QA items.
- All four Linux/Windows push/PR workflows passed on application-code commit `ee622d0`.

---

## Implementation batch — 20 December 2026 (Windows scheduler resynchronisation)

- [x] Expose a core scheduler wake method that safely coalesces clock/power notifications and recalculates the next interval from current local time rather than replaying overdue intervals.
- [x] Route Windows `WM_TIMECHANGE`, `WM_SETTINGCHANGE` and recognised automatic/manual/critical resume broadcasts from Victim's hidden tray window into that scheduler wake path; keep the behaviour host-only so Villain does not receive a bogus scheduler request.
- [x] Add Windows message-filter/host-only routing tests and a live core timer test proving a pre-transition pending deadline is cancelled and a fresh interval is armed.
- [x] All four Linux/Windows push/PR workflows passed on application-code commit `d35de2f`.
- [ ] Physical Windows testing after real sleep/hibernate, clock changes, timezone changes and extended idle remains outstanding; no physical test is claimed from CI.

---

## Implementation batch — 20 December 2026 (timing accuracy disclosure)

- [x] Add a visible timing-accuracy disclosure next to the interval controls in both Victim and Villain. It explicitly says scheduling is best-effort rather than real-time, Windows load/sleep-resume/audio-device response can delay playback, and 1 ms is a requested cadence rather than a guarantee of one finished sound every millisecond.
- [x] Document that intervals are scheduling targets, not exact deadlines; Windows power/clock transitions and device response can delay playback, and overdue ticks are not replayed as a burst after a resynchronisation.
- [x] Preserve the explicit single-instance rule: a scheduled tick during an active sound is skipped rather than queued or overlapped.
- [x] Add a Chromium assertion for the visible Victim disclosure, a Victim embedded-HTML regression test, and a Villain bundled-HTML regression test.
- [x] All four Linux/Windows push/PR workflows passed on application-code commit `b28be64`.

---

## Implementation batch — 20 December 2026 (trigger concurrency and active-playback settings)

- Added a 32-goroutine duplicate Windows-event burst test; only one request can reserve and reach the audio player.
- Added a concurrent two-trigger race test; different trigger types remain independently debounced, but the shared player reservation still permits exactly one active sound and rejects the other with the normal busy result.
- Added an active-playback settings test; a currently reserved WAV completes using its original path while a per-trigger sound override is saved, and the next accepted event uses the new sound.
- These complement existing queued-event, sequential duplicate, shared policy and deep-copy settings tests.
- All four Linux/Windows push/PR workflows passed on application-code commit `feb032a`, including the Go race detector and Windows package/installer smoke checks.

---

## 1. Victim — complete host application

### 1.1 Process, Windows integration and lifecycle

- [x] Start as a Windows tray application rather than requiring a permanently open dashboard window.
- [x] Prevent duplicate Victim instances.
- [x] Provide tray actions for opening the dashboard, playback and core enable/pause controls.
- [x] Recover or report tray integration problems rather than silently claiming the app is running normally.
- [x] Provide a per-user Windows startup preference.
- [x] Keep startup-at-sign-in separate from the optional startup playback trigger.
- [ ] Physically verify fresh install, normal launch, second launch, tray menu, double-click behaviour and clean exit.
- [ ] Verify tray icon recovery after Windows Explorer restarts, display changes, sleep/resume and user-session changes.
- [ ] Verify startup registration is not duplicated after repeated upgrades, repair or enable/disable changes.
- [ ] Verify the app shuts down cleanly while audio, discovery, updates or dashboard requests are active.
- [ ] Verify sleep, hibernate, wake, Fast User Switching, lock, unlock, logoff and shutdown behaviour on real Windows machines.

### 1.2 Core playback and scheduler

- [x] Support manual playback, fixed intervals and random intervals.
- [x] Support the configured interval units and long timer durations.
- [x] Support master disable, temporary pause, quiet hours and manual/input rate limits.
- [x] Prevent overlapping sound playback.
- [x] Record bounded structured playback Activity with source, trigger, selected sound, outcome and reason.
- [x] Route every typed trigger through one shared playback-policy path covering master disable, pause, quiet hours, single-instance playback, global limits, trigger cooldown, debounce and sound availability. Keyboard, mouse and OS/application events all reach the locked `playWithPolicy` reservation path; duplicate notifications are debounced per trigger, and per-trigger cooldown starts only after successful playback. Regression tests cover every listed policy gate and audio-failure recovery.
- [x] Recheck the latest saved settings when a queued event is about to reserve playback; do not execute against stale settings. Regression tests queue an initially eligible OS event, then verify a saved trigger disable blocks it and a changed per-trigger sound override is used.
- [x] Make accepted, started, completed, skipped, blocked and failed outcomes distinct in UI and Activity. Victim and Villain show a separate result badge plus source, trigger, sound, controller and reason metadata. The core records Accepted after policy approval/reservation, Started on entry to the audio backend, then Completed or Failed; scheduled overlap is Skipped and policy rejection is Blocked. Chromium, core and Villain renderer tests cover all six.
- [x] Verify fixed/random scheduling, pause/resume, quiet hours, disable/enable and rapid settings changes under live Go timer tests. Added tests prove scheduled playback is suppressed during pauses/quiet hours, wakes after explicit resume/quiet-hours changes, resumes automatically when a timed pause expires, executes random intervals within real timer bounds, and applies the latest value after repeated interval edits.
- [x] Add code-level scheduler resynchronisation on Windows system-time changes, timezone/system-setting changes and resume broadcasts. The hidden Victim tray window routes `WM_TIMECHANGE`, `WM_SETTINGCHANGE`, and recognised `WM_POWERBROADCAST` resume events to `Manager.NotifyScheduleClockChange`; this cancels the pre-transition interval and recalculates against the current local clock. Windows message tests verify the recognised events and that Villain never forwards host-only scheduler notifications. A core live-timer test verifies the old pending deadline is reset.
- [ ] Physically verify timer behaviour after sleep/resume, wall-clock changes, timezone changes and long idle periods on supported Windows versions, including actual device sleep/hibernate and clock/time-zone changes. Hosted CI only verifies the message routing, core wake/reset behaviour and Windows cross-build.
- [x] Confirm the documented timing precision does not promise real-time audio or Windows timer accuracy. Victim and Villain Schedule pages now state that intervals are best-effort, Windows load/sleep-resume and audio-device response can delay playback, and a 1 ms setting is only a requested cadence. README explains that scheduled ticks during playback are skipped and Windows/audio timing is not real-time. Chromium, embedded Victim server and Villain bundle tests protect the visible wording.
- [x] Add regression tests for event races, queued events, duplicate events and settings changes during active playback. Tests cover a 32-call simultaneous duplicate-event burst (one audio reservation), two distinct event types racing for the single playback slot without cross-debounce, a queued event dispatched after a trigger disable/sound-override update, and a sound override changed while a previous sound is still playing (current playback retains its reserved sound; the next event uses the new setting). All four Linux/Windows push/PR workflows passed, including race detection.

### 1.3 Trigger system

- [x] Implement the current keyboard hotkey using `RegisterHotKey`, without recording typed text or keyboard history.
- [x] Install the mouse hook only while mouse triggers are enabled.
- [x] Implement selected-application start/exit events using a bounded process monitor and executable-name filters.
- [x] Implement Windows startup, sign-in, lock, unlock, session-ending, idle and activity-resumed trigger sources in development.
- [x] Make the current trigger controls independently configurable and default-off in the current settings model.
- [x] Support per-trigger sound inheritance/selection and bounded cooldown configuration in the current UI/configuration.
- [x] Complete the typed trigger configuration and migration audit for every supported trigger; all new triggers must default off. Tests verify exactly 12 supported IDs, all disabled by default, explicit opt-in, master-disable override, distinct Activity labels, partial old-file migration without losing explicit opt-ins or sound/cooldown overrides, legacy startup migration, keyboard/mouse mirror consistency, and documented cooldown/sound/idle-threshold validation bounds.
- [x] Verify every trigger reaches the same core playback policy, including quiet hours, global limits, per-trigger cooldown and master disable. A core dispatch test runs all 12 input/OS/application trigger IDs and asserts one completed, correctly attributed playback per enabled trigger; shared-policy tests cover the global gates.
- [x] Ensure each OS transition emits at most one event at the source/code level, including repeated session lock/unlock notifications, idle/activity-resumed transitions and selected-application start/exit polling. Victim now state-deduplicates WTS lock/unlock notifications independently of the 700 ms core debounce; the core also debounces per trigger ID, idle monitoring emits only on idle-state changes, and application polling emits only on executable-count transitions. Real Fast User Switching and physical sleep/resume verification remains in the Windows QA checklist.
- [x] Make disabled controls visibly disabled while retaining saved selections; verify dependencies do not accidentally enable unrelated controls. The Victim dashboard disables per-trigger sound/cooldown overrides when their trigger is off, including the manual-launch dependency; Chromium regression coverage preserves saved values.
- [x] Add automated default-off, migration, invalid-value, debounce, cooldown, settings-change and event-attribution tests for every trigger. Config and core matrices cover all supported IDs, partial-file migration, unsafe overrides, queued and active playback changes, and distinct labels. All four push/PR CI workflows pass.
- [x] Verify event attribution explains which trigger fired and why playback was blocked or skipped. Every typed trigger has a distinct Activity label; structured Activity rows show source, trigger, outcome and the reason supplied for policy blocks/skips.
- [x] Explain the limitations of startup, sign-in, lock/unlock, idle and shutdown triggers during onboarding and in help. PR [#22](https://github.com/blobbyofficial/fartclock/pull/22) adds the Victim onboarding disclosure, README summary and `docs/WINDOWS-EVENT-TRIGGER-GUIDE.md`; it also fixes host-local first-run navigation so Overview opens by default and tray Manage devices explicitly opens the host-only Devices view. Linux and Windows CI passed.
- [x] Keep shutdown/logoff playback explicitly best-effort; never delay Windows shutdown or promise the sound will finish. `WM_ENDSESSION` only queues the event after Windows confirms the session is ending; the tray queue send never blocks and drops the event if full. Victim and Villain explain that Windows may stop audio before completion and FartClock never delays shutdown. PR [#24](https://github.com/blobbyofficial/fartclock/pull/24) adds Windows regression tests for cancelled/confirmed dispatch and full-queue non-blocking behaviour, plus Victim/Villain browser assertions. Linux CI [50796197260](https://github.com/blobbyofficial/fartclock/actions/runs/50796197260) and Windows package CI [50796197192](https://github.com/blobbyofficial/fartclock/actions/runs/50796197192) passed.

## Implementation batch — 20 December 2026 (complete typed-trigger configuration audit)

- [x] Verify the catalog contains exactly 12 supported trigger IDs and every new trigger defaults disabled. Core tests verify each ID's default-off eligibility, explicit opt-in and universal master-disable override.
- [x] Verify every trigger reaches the shared core policy. A table-driven dispatch test sends all 12 triggers (keyboard, mouse, Windows startup, manual launch, sign-in, lock, unlock, session ending, idle, activity resumed, application start and application exit) through the expected entry point and checks completed Activity attribution.
- [x] Make Activity labels explicit for keyboard and mouse in addition to all OS/application events; test all labels are distinct and unknown IDs use a safe fallback.
- [x] Verify partial older settings maps migrate all missing supported IDs to disabled defaults without dropping an existing user's enabled trigger, custom WAV or cooldown. Test both the in-memory migration and serialized settings-file load path.
- [x] Mirror the dedicated legacy keyboard/mouse enable switches into the typed trigger summary during migration, so typed status cannot say disabled while the compatibility UI switch is enabled. Both directions are tested.
- [x] Run per-ID validation tests for cooldown lower/upper bounds, safe WAV filenames and idle-only threshold bounds; verify a complete all-trigger configuration with valid overrides is accepted.
- [x] All four Linux/Windows push/PR workflows passed on application-code commit `613f704`.
- [ ] Physical Fast User Switching, repeated Windows session transitions and real sleep/resume event delivery remain separate Windows QA.

---

## Implementation batch — 20 December 2026 (OS transition de-duplication)

- [x] Make WTS session lock/unlock delivery state-based: repeated lock or unlock broadcasts are ignored regardless of how far apart they arrive; a genuine lock → unlock → lock sequence still emits one event for each transition. The state starts unknown so the first received transition is not accidentally swallowed.
- [x] Keep the core per-trigger debounce as an independent second guard. A core test models Fast User Switching: duplicate lock is ignored, the distinct unlock still fires, and a repeated unlock is ignored.
- [x] Verify idle/activity-resumed emits only on actual state transitions; repeated idle/active samples do not repeat the event. Existing Windows idle-state tests cover this.
- [x] Verify selected-application start/exit events are driven by process-count changes, not by unchanged polling samples; a multi-instance count change still produces one start/exit transition per executable.
- [x] All four Linux/Windows push/PR workflows passed on application-code commit `461cb7c`, including race detection and Windows package/installer smoke.
- [ ] Physical Fast User Switching, actual WTS delivery while switching users, and real sleep/hibernate/resume event behaviour remain open Windows QA.

---

### 1.4 Victim dashboard and settings

- [x] Provide Overview, Triggers, Schedule, Sound Library, Screen & audio, Updates, Activity and host-only device-management views.
- [x] Provide a non-blocking first-run welcome panel and explain the tray/dashboard model.
- [x] Explain the local-host dashboard and secure Villain pairing at a basic level.
- [x] Make first-run configuration deliberate: explain and let users review startup, schedule, sound and optional triggers without enabling surprising behaviour. PR [#26](https://github.com/blobbyofficial/fartclock/pull/26) adds a live saved-settings summary, direct review routes, explicit keep/skip wording and no-save-on-navigation browser coverage. New installers leave Windows auto-start off until the user opts in; the installer smoke test checks this default and verifies enabled/disabled preferences survive upgrade and repair. Linux CI [50801349799](https://github.com/blobbyofficial/fartclock/actions/runs/50801349799) and Windows package CI [50801349604](https://github.com/blobbyofficial/fartclock/actions/runs/50801349604) passed.
- [ ] Verify every page has loading, empty, success, warning, disabled and error states.
- [x] Explain which settings apply locally and which may be changed by a paired controller. Victim Overview identifies host-owned settings and notes that trusted Villain controllers can change remote-enabled settings; Villain Overview states which pages modify the selected Victim and which settings/data remain local. Chromium tests assert both notices.
- [x] Make device rename, single/all revocation, remote-access disable and trust-store recovery explicit, confirmed and tested. PR [#28](https://github.com/blobbyofficial/fartclock/pull/28) adds a visible action guide in Victim and Villain, precise confirmations and browser/backend regression coverage for cancellation, successful removal and trust-store recovery. Linux CI [50857561868](https://github.com/blobbyofficial/fartclock/actions/runs/50857561868) and Windows package CI [50857561914](https://github.com/blobbyofficial/fartclock/actions/runs/50857561914) passed.
- [x] Complete the explicit confirmation and recovery review for clear-history and destructive sound actions. Activity clearing warns that it removes only the current in-memory event list and does not change playback totals, settings or sounds; failed requests prompt the user to refresh to verify the result. Sound deletion confirms the host-local target, irreversibility and re-upload recovery, reports failures without hiding the retained file, and retains backend protections for the built-in, selected and playing sound. Chromium tests cover cancel, failure and success paths; Go core tests explicitly verify built-in fallback protection.
- [x] Ensure the host status view always makes it clear whether the current browser is local or an authenticated remote session. Victim starts with `Checking session…`, then labels `Local host session` or `Authenticated remote controller` only from the server's `hostSession` result. Host-only controls and remote logout are hidden until that classification succeeds; a failed classification displays an unavailable state and remains fail-closed. Chromium coverage checks local, remote, unclassified and deep-link behaviour.
- [x] Verify the dashboard remains usable when Villain is offline, remote control is disabled or discovery is unavailable. Villain's Chromium suite covers offline status and retry, the distinct host-owner-disabled state, reconnection without losing the saved pairing, and discovery failure while a saved secure host remains visible and selectable. A Go heartbeat regression checks a real transport error, preservation of pairing/last-success time and subsequent recovery.
- [ ] Test all form controls, validation messages, unsaved changes and save-failure recovery.

### 1.5 Audio, sound library and effects

- [x] Support PCM WAV uploads with per-file and aggregate quotas.
- [x] Include the four creator-supplied sound effects and the intended default WAV in the development source.
- [x] Support sound preview, selection and deletion with preview kept separate from playback totals.
- [x] Reject unsupported/malformed audio and sanitise dangerous/reserved filenames.
- [x] Keep uploaded sounds in the per-user application data directory.
- [ ] Physically listen to every bundled sound and test clipping, loudness, device selection, mute handling and playback latency.
- [ ] Verify the exact original volume and mute state are restored after success, failure, cancellation, device change and app shutdown.
- [ ] Ensure an audio-device failure cannot crash the tray, scheduler or dashboard.
- [ ] Make default-sound restoration obvious and prevent deletion of built-in or currently playing sounds.
- [ ] Test concurrent uploads, deletion, rename collisions, full quota, low disk space and interrupted writes on Windows.
- [ ] Verify the sound list remains usable with long filenames and large libraries.
- [ ] Keep optional screen tint isolated from audio playback; a tint failure must not prevent or corrupt sound playback.
- [ ] Physically verify tint click-through behaviour, fade timings, multi-monitor selection, DPI scaling and display reconfiguration.
- [ ] Confirm all distributable user-supplied audio is owned or licensed for redistribution.

### 1.6 Victim updates and recovery

- [x] Implement HTTPS update-feed checks, stable/preview channel separation and verified installer download.
- [x] Verify installer SHA-256 before launch and constrain accepted feeds, versions, URLs and redirects.
- [x] Keep update checks asynchronous so tray startup is not blocked.
- [x] Provide manual, confirm-before-install and opt-in automatic update modes.
- [ ] Physically verify a real update from the published alpha.1 installer to a later approved candidate.
- [ ] Verify interrupted download, cancelled download, failed installer launch, failed upgrade and rollback recovery on Windows.
- [ ] Confirm only the intended Victim installer is accepted by the Victim updater.
- [ ] Ensure update failure leaves the existing app usable and reports an accurate state.
- [ ] Provide clear recovery instructions when the update feed or installer cannot be reached.

### 1.7 Victim diagnostics and privacy

- [x] Add a bounded diagnostics export that excludes credentials, raw logs, sound contents and unnecessary filesystem details.
- [x] Keep Activity attribution free from typed text, mouse coordinates, window titles, document contents and caller-supplied controller identity.
- [ ] Improve user-facing diagnostics for startup, audio, update, discovery, pairing and Windows integration failures.
- [ ] Make diagnostics useful to support without including passwords, tokens, private audio, IP addresses or unnecessary machine identity.
- [ ] Verify logs and support exports do not leak controller credentials, TLS private keys, pairing codes or sound contents.
- [ ] Document where Victim settings, sounds, trust data, certificates and diagnostics are stored.
- [ ] Provide understandable recovery guidance for corrupted settings, certificate identity problems and trust-store reset.

## 2. Villain — complete standalone controller application

### 2.1 Standalone application identity and lifecycle

- [x] Build a separate `FartClock-Villain.exe`.
- [x] Give Villain its own single-instance mutex and Windows tray lifecycle.
- [x] Bundle the interface and static assets inside the Villain executable.
- [x] Run its interface from a Villain-owned loopback-only HTTP server.
- [x] Open the local interface in the controller computer's system browser; do not load or depend on Victim's dashboard.
- [x] Keep the Villain process alive in the tray if opening the browser fails, with a way to retry.
- [x] Provide separate tray actions to open, scan and exit Villain.
- [ ] Verify Villain starts, opens, closes and reopens independently when Victim is not installed or running on the controller PC.
- [ ] Verify closing the browser does not silently terminate Villain or stop its authenticated connection worker.
- [ ] Verify exiting Villain stops local listeners, heartbeat workers and pending requests cleanly.
- [ ] Verify repeated launches, browser launch failure, default-browser changes and stale local sessions.
- [x] Decide whether Villain should have an optional Windows start-at-sign-in control and implement it only if it improves the intended experience. Implemented as an opt-in, per-user setting with separate Victim/Villain registry values, Startup page and tray control.
- [x] Decide and implement a clear Villain self-update experience. The initial Villain release remains a portable ZIP with manual replacement at the stable per-user path. Villain's Updates page is explicitly labelled as managing the selected Victim host; a separate panel links to releases and explains checksum verification, exit/replace/restart and retained vault/log data. Browser coverage asserts that distinction.

### 2.2 Host discovery and saved hosts

- [x] Scan the local network using the current discovery mechanism.
- [x] Display discovered FartClock hosts and support selecting a host.
- [x] Save paired host identity, certificate fingerprint and controller credential in the local protected vault.
- [x] Expose saved host details without exposing stored tokens to the browser.
- [ ] Verify discovery on Wi-Fi and Ethernet across supported Windows firewall profiles.
- [ ] Verify clear behaviour when discovery is blocked, slow, empty, interrupted or returns malformed advertisements.
- [ ] Verify Villain never trusts a hostname, address or certificate fingerprint supplied solely by an untrusted discovery packet.
- [ ] Verify multiple saved hosts can be listed, selected and switched between without crossing credentials or settings.
- [x] Provide clear labels for discovered, saved, selected, paired, unavailable and untrusted hosts. Villain distinguishes newly discovered/unpaired, saved/paired, saved but not rediscovered and untrusted records, with selection/pairing status explained separately.
- [x] Provide a safe forget-host action that removes only the selected host's saved local identity/credential and explains whether the host-side credential is also revoked. Villain's host picker calls a session-protected local endpoint; it clearly warns that local forgetting does not revoke host-side trust.
- [x] Refresh a saved host's display name, address and HTTPS port after the discovered host passes the existing saved certificate-pin validation; retain the saved token and fingerprint, and roll back the in-memory update if persistence fails.
- [ ] Verify stale, renamed, reinstalled or network-address-changed hosts recover predictably.
- [ ] Add manual rescan and retry controls with visible progress and meaningful error messages.

### 2.3 Pairing, approval and saved credentials

- [x] Start pairing from Villain and request approval from the selected Victim.
- [x] Derive and display a verification code from the pinned TLS session.
- [x] Require the controller user to confirm the code shown on the Victim before pairing completion.
- [x] Require explicit approval on the Victim computer.
- [x] Pin the host's certificate fingerprint after pairing.
- [x] Store controller tokens in a DPAPI-protected per-user vault rather than browser storage or plaintext configuration.
- [x] Distinguish Disconnect (retain saved pairing) from Log out (revoke and remove the local pairing).
- [x] Handle interrupted/cancelled pairing and attempt host-side cleanup when local persistence fails.
- [ ] Physically test correct-code, wrong-code, expired-code, cancelled-request, denied-request, duplicate-request and delayed-approval flows on two Windows PCs.
- [ ] Verify a code mismatch can never progress to authorised control.
- [ ] Verify a pairing request cannot be completed after its request ID, source IP or expiry context changes.
- [x] Replace an existing protected Villain vault through a same-directory backup/rollback path; preserve corrupt primary data and recover a valid backup on the next load. Windows-only tests cover overwriting an existing vault, simulated interrupted replacement and corrupt-primary restoration.
- [ ] Verify failed vault writes cannot leave an untracked valid host credential.
- [x] Verify logout, forget-host and cancellation give accurate results when the host is offline or revocation fails. If Victim does not confirm Logout, Villain keeps the saved credential and explicitly says host-side approval status is unknown; Forget is local-only and warns that it does not revoke Victim trust. Go tests prove failed Logout retains the pairing, offline Forget performs no network request, and failed pair-cancel notification is reported as local-only while clearing Villain's pending request. Chromium covers failed offline Logout and local-only Forget.
- [ ] Test DPAPI data across Windows restarts, user sign-out, user-profile migration, backup/restore and damaged vault files.
- [ ] Verify no token, private key, verification code or reusable session credential enters browser storage, localStorage, URLs, clipboard, logs or support exports.

### 2.4 Controller interface and control parity

- [x] Provide Villain-owned Overview, Triggers, Schedule, Sound Library, Screen & audio, Updates and Activity views in the bundled interface.
- [x] Provide controller connection states and a retry action in the interface.
- [x] Provide remote playback, enable/disable, pause/resume and sound selection controls through the explicit host API.
- [x] Provide remote settings read/write, sound upload/delete and host update-feed operations through the allow-listed controller client.
- [x] Keep host trust-store administration and host-only device-management endpoints outside the controller API allow-list.
- [ ] Complete a side-by-side capability audit of every Victim view and every Villain view; classify each feature as remote-enabled, intentionally host-only or not applicable.
- [ ] Test every visible Villain control against a real paired Victim. Do not count a control as complete merely because the matching HTML exists.
- [ ] Verify remote schedule and trigger settings persist on Victim and are shown accurately after refresh/reconnect.
- [ ] Verify remote sound upload, preview, select and delete work with the Victim's quotas and file validation.
- [ ] Verify remote effects settings change the Victim only, and are not accidentally applied to the Villain computer.
- [ ] Make it unmistakable which computer will play audio and which computer owns the settings being changed.
- [ ] Remove or clearly disable any copied Victim control that cannot or should not be used remotely.
- [ ] Ensure the remote UI never attempts host-local device inventory, pairing approval, trust-store reset or other host-owner-only operations.
- [ ] Verify unsaved settings, stale state and failed writes are visible and recoverable.
- [ ] Verify two controllers changing the same setting at once produce predictable, accurately refreshed results.
- [ ] Verify Villain remains useful with a single host, multiple saved hosts, a host that is offline and a host whose remote-control switch is disabled.

### 2.5 Villain local security and browser boundary

- [x] Bind the local Villain interface to loopback rather than LAN interfaces.
- [x] Use a per-process local session capability and an HttpOnly cookie.
- [x] Validate local Host and Origin and reject cross-origin state-changing requests.
- [x] Apply restrictive browser security headers and no-store responses.
- [x] Restrict local API functionality to named operations and the explicit host API allow-list.
- [x] Enforce a maximum proxied host-response size before returning a response to the Villain browser; test the exact limit and the first oversized byte.
- [ ] Test local API access from another LAN device, alternate loopback hostnames, hostile Origin values, malformed paths and unexpected HTTP methods.
- [ ] Test browser refresh, stale cookies, session expiry, app restart and concurrent local sessions.
- [ ] Verify no permissive CORS, open proxy, arbitrary URL fetch or path traversal can be introduced by future features.
- [ ] Verify that browser devtools, page source and network responses never reveal the host token or DPAPI vault contents.
- [ ] Verify all locally served assets are embedded, versioned and available without an internet connection.

## 3. Shared Victim ↔ Villain transport and trust

### 3.1 HTTPS transport

- [x] Keep the host-local dashboard on its existing host-only HTTP listener.
- [x] Add a distinct HTTPS listener for remote controller APIs.
- [x] Generate and persist a per-installation TLS identity.
- [x] Pin the certificate fingerprint in Villain and verify it for subsequent connections.
- [x] Use TLS-exporter-based comparison during the pairing flow.
- [x] Apply explicit API timeouts, bounded request handling and a narrow API allow-list in the current implementation.
- [ ] Physically verify HTTPS identity remains stable across normal host restarts and Windows updates.
- [ ] Test certificate corruption, replacement, mismatch and rotation; all untrusted changes must fail closed and require a new explicit trust flow.
- [ ] Test downgrade attempts, HTTP fallback, redirect handling, malformed discovery data and DNS/address changes.
- [ ] Verify only the intended same-network/private-network scenario is supported and that different routed networks fail with useful guidance.
- [ ] Verify no port-forwarding or public-internet access is needed or recommended.
- [ ] Review firewall prompts, private/public network profiles and the exact ports used by both apps.

### 3.2 Authorisation and revocation

- [x] Keep remote access disabled by default and controlled on Victim.
- [x] Require host approval for every new controller pairing.
- [x] Support individual and all-device revocation on Victim.
- [x] Keep controller credentials hashed on the host and protected locally on Villain.
- [x] Reject remote operations for an unauthorised or revoked controller.
- [ ] Verify revocation takes effect immediately for existing and new requests, not only after a future restart.
- [ ] Verify disabling remote control immediately terminates effective controller access and updates Villain's connection state.
- [ ] Verify host shutdown, app crash, network loss and token expiry all produce a bounded offline state.
- [ ] Confirm reconnect never silently re-pairs, ignores a certificate change or bypasses host approval.
- [ ] Test replay, stale-token, malformed-cookie, missing-Origin, unexpected-Host and cross-origin request cases.
- [x] Maintain an automated route-by-route authorisation matrix for local Victim, local Villain and remote Villain requests. `internal/apicapability` is the source of truth; Victim handler registration, Villain local routes and the remote proxy allow-list have parity tests.
- [ ] Have the final remote-control boundary independently reviewed before a stable release.

### 3.3 Connection lifecycle and heartbeat

- [x] Implement an authenticated process-owned heartbeat from Villain to Victim.
- [x] Keep live heartbeat state separate from persistent last-seen history.
- [x] Show Connecting, Connected, Reconnecting and Offline states.
- [x] Provide an immediate retry action and transition-based connection notifications in the current development UI.
- [ ] Verify the 10-second heartbeat cadence and 30-second expiry against real network interruptions.
- [ ] Test host sleep/resume, Villain sleep/resume, Wi-Fi changes, Ethernet unplug/replug, DHCP address changes and firewall changes.
- [x] Verify revoked or disabled controllers are shown offline immediately at the source level: host live-heartbeat state is cleared on revocation, logout, revoke-all, trust reset and remote-control disable. Physical multi-controller timing remains a separate QA check.
- [x] Back off Villain's browser-side connection-status polling during prolonged outages while leaving the app-owned authenticated heartbeat worker independent of the browser. Add privacy-safe last-attempt and last-success timestamps to controller status and display the age of the last successful secure host check.
- [x] Bound process-owned heartbeat retries: healthy cadence remains 10 seconds and failed attempts back off to 15/20/25 seconds maximum. Confirm network-volume and reconnection behaviour on physical Windows networks before release.
- [ ] Ensure browser closure does not stop the heartbeat worker.
- [ ] Ensure Villain exit stops the heartbeat and Victim clears live status after expiry.
- [ ] Test multiple simultaneous Villain controllers and ensure each has an independent live state.

## 4. Shared settings, state and data integrity

- [ ] Define which settings can be changed locally on Victim, remotely through Villain, or both.
- [ ] Define a predictable refresh/conflict policy for simultaneous local and remote changes.
- [ ] Verify settings migrations preserve both app identities and all user data across upgrades.
- [ ] Ensure a Villain cannot accidentally overwrite Victim-only settings or local trust data.
- [ ] Verify disconnecting Villain does not reset Victim settings, playback counters or sound files.
- [ ] Verify logging out revokes only the intended Villain credential and does not remove unrelated paired devices.
- [ ] Verify uninstalling Villain does not delete Victim data; uninstalling Victim does not leave a misleading live controller session.
- [ ] Verify renaming a computer, changing its network identity or reinstalling either app does not cause accidental trust transfer.
- [ ] Test disk-full, read-only folder, corrupt settings, corrupt vault and failed-write recovery on both apps.
- [ ] Define and test the backup/restore behaviour for Victim configuration, sounds, host identity and Villain saved hosts.

## 5. UI, UX, accessibility and browser compatibility

### Both applications

- [x] Use the canonical FartClock icon artwork across the current website, apps, tray, installer and package assets.
- [x] Establish a shared dark UI design baseline and original self-contained icon set.
- [x] Add basic Chromium dashboard coverage for navigation and key interactive flows.
- [ ] Review every screen in both apps at normal desktop size and narrow window sizes.
- [x] Test 320 px, 360 px, 390 px, tablet, landscape and desktop widths in both Victim and Villain. The browser suites visit every visible dashboard view at 320×740, 360×800, 390×844, 844×390, 768×1024, 1024×768, 1280×900 and 1920×1080 and assert orientation, no horizontal overflow, control bounds and 44 px navigation targets. PRs [#30](https://github.com/blobbyofficial/fartclock/pull/30) and [#31](https://github.com/blobbyofficial/fartclock/pull/31) plus Linux/Windows workflows [51043791552](https://github.com/blobbyofficial/fartclock/actions/runs/51043791552), [51044701930](https://github.com/blobbyofficial/fartclock/actions/runs/51044701930), [51043791551](https://github.com/blobbyofficial/fartclock/actions/runs/51043791551) and [51044702106](https://github.com/blobbyofficial/fartclock/actions/runs/51044702106) passed. Physical device and DPI testing remains separate.
- [ ] Test Windows display scaling, 100–200% DPI, browser zoom, text enlargement and resized windows.
- [ ] Test keyboard-only navigation, visible focus, logical tab order, screen-reader names and accessible status announcements.
- [ ] Test reduced-motion preferences and ensure no important state relies only on animation or colour.
- [ ] Verify text/control contrast in rendered states, including disabled, hover, error and warning states.
- [ ] Ensure buttons and touch targets are comfortably usable and forms do not overflow.
- [ ] Test long host names, device names, sound names, paths, versions and error messages.
- [ ] Verify no console errors, broken icons, missing assets or browser cache issues.
- [ ] Make loading states meaningful and bounded; never leave a spinner running forever after a failed request.
- [ ] Keep the two app interfaces visually related without misleading the user about which computer is being controlled.

### Villain-specific browser behaviour

- [ ] Verify first launch opens the correct loopback page in the default browser.
- [ ] Verify opening Villain again focuses or reopens its own interface without launching unnecessary duplicate tabs.
- [ ] Verify the interface recovers after a browser crash or browser update.
- [ ] Verify the UI explains that the browser can close while the controller app remains in the tray.
- [ ] Verify the app can recover if its local port or session becomes unavailable.
- [ ] Test Chrome, Edge and Firefox on Windows; document any unsupported browser.
- [ ] Treat Android/iOS access as unsupported until separately tested and deliberately designed; do not imply that the Windows Villain app is a phone app.

## 6. Windows reliability, performance and resilience

- [ ] Measure idle CPU and memory for Victim alone, Villain alone and both running together.
- [ ] Measure resource use during frequent triggers, repeated playback, active uploads, discovery scans and sustained heartbeat operation.
- [ ] Check for leaked goroutines, handles, sockets, hooks, tray icons, browser sessions and timers.
- [ ] Verify background behaviour after sleep/resume and network/display/session transitions.
- [ ] Ensure optional visual effects cannot destabilise playback.
- [ ] Ensure update, discovery or heartbeat failures cannot freeze either dashboard or tray.
- [ ] Exercise repeated start/stop, enable/disable, rapid setting changes and simultaneous local/remote controls.
- [ ] Run race detection and fix confirmed concurrency defects.
- [ ] Review ignored errors in startup, audio, discovery, pairing, tray, update and shutdown paths.
- [ ] Add regression coverage for every confirmed defect.
- [ ] Set measurable resource budgets for normal idle and active states, then add a regression check where practical.

## 7. Packaging, installation, updates and removal

### Victim package

- [x] Build a separate Victim Windows executable.
- [x] Build a Victim Setup installer.
- [x] Include the shared native app icon and required sound assets in the current Windows package workflow.
- [x] Test important installer lifecycle paths in hosted Windows CI.
- [ ] Verify a clean standard-user installation on a physical Windows 11 PC without unnecessary elevation.
- [ ] Verify install location, Start Menu shortcut, tray launch, startup preference and first-run behaviour.
- [ ] Verify upgrade from the published alpha.1 installer, settings/sound preservation and rollback on a real PC.
- [x] Verify ordinary uninstall preserves user settings/sounds and the optional explicit cleanup choice removes only the exact FartClock-owned data directory. Windows installer smoke CI checks settings, uploaded sounds and creator WAVs after normal uninstall, then runs `/PURGEUSERDATA` and verifies the exact `%APPDATA%\FartClock` directory is removed while a neighbouring application-data sentinel remains. The destructive test is skipped when pre-existing FartClock data is detected; physical clean-PC testing remains separate.
- [ ] Verify no duplicate shortcuts, startup entries, files or processes after repeated installs/upgrades.

### Villain package

- [x] Build a separate Villain executable.
- [x] Build a separate `FartClock-Villain.zip` containing the controller executable, icon and version file.
- [x] Verify the ZIP contents through `scripts/check-release-packages.ps1`: the archive must contain exactly `FartClock-Villain.exe`, `assets/icon.ico`, `VERSION.txt` and `README.txt`, and must not contain the Victim executable or other files. Windows package CI passed.
- [x] Decide whether the portable ZIP is the final distribution model or whether a dedicated Villain installer is needed. Keep the portable ZIP for the initial release; defer a separate installer until the product needs managed deployment or machine-wide integration.
- [ ] Verify extraction to a normal user-writable folder, first launch, browser launch, tray behaviour and removal.
- [ ] Verify Villain can be updated/replaced without corrupting its saved-host vault.
- [ ] Document how users back up, move or remove Villain's saved hosts and credentials.
- [ ] Ensure package metadata, executable properties, version, icon and filenames clearly identify Villain.

### Shared release and update behaviour

- [x] Build Victim and Villain as separate artifacts in the Windows package workflow.
- [x] Validate package contents and checksums in CI.
- [x] Keep preview and stable updater feeds separate.
- [x] Keep release creation behind the two-stage owner-controlled prepare/publish workflow.
- [x] Define how each app checks for and installs its own updates. Victim uses its verified Stable/Preview installer feeds; Villain remains a manual ZIP replacement for the initial release. Villain's remote Updates view explicitly operates on the selected Victim host and separately describes the local Villain ZIP workflow. The explicit channel choice is persisted on Victim.
- [ ] Verify both apps report their own version and update channel accurately.
- [ ] Verify package hashes, release assets, manifests, website links and release notes all match the exact same source/version.
- [ ] Verify failed downloads and failed updates leave the relevant app recoverable.
- [ ] Assess legitimate Authenticode signing; if unsigned, disclose publisher/signature status accurately and never instruct users to disable security tools.

## Implementation batch — 27 December 2026 (public Help and FAQ)

- [x] Add the separate public Help and FAQ page without expanding the approved one-line download landing page. The home page adds a small Help link; the FAQ covers release scope, Victim/Villain responsibilities, supported Windows, networking, pairing, offline recovery, privacy, WAV/Preview behaviour, updates, data preservation and support.
- [x] Add a four-step How it works explanation. It distinguishes the future Villain flow from the currently published host-only alpha.1.
- [x] Add responsive/keyboard-accessible FAQ disclosures, canonical and social-preview metadata, safe external links, and the README link to Help.
- [x] Add static website validation and Chromium coverage for Help/FAQ copy, disclosure behaviour, release-scope accuracy, keyboard order, external-link safety, social metadata, four responsive viewport widths and no horizontal overflow.

CI evidence on PR #36 application/code head `866ce9d2351c87440e0ad3c4508261878fe9c691`: [Linux CI 52167903955](https://github.com/blobbyofficial/fartclock/actions/runs/52167903955) and [Windows package CI 52167903924](https://github.com/blobbyofficial/fartclock/actions/runs/52167903924) both passed. These are hosted checks; they do not close the physical two-PC, Windows hardware, audio or accessibility QA items.

---

## 8. Website, onboarding, help and support

- [x] Provide the minimal Victim/Villain role-selection homepage.
- [x] Keep the initial published alpha.1 download accurate and labelled as host-only.
- [x] Prevent the website from treating development artifacts as public downloads.
- [x] Give Victim and Villain concise, distinct explanations that make their roles understandable. The public Help page distinguishes Victim as the playback host and Villain as the separate controller, while accurately noting that Villain is not in alpha.1.
- [x] Explain that Victim is installed on the computer that plays the sound and Villain is installed on the controller computer. The Help page states both responsibilities and explains that a release with Villain is required before the controller steps can be used.
- [x] Explain the local-network requirement, discovery, verification-code comparison and host approval. The Help page explains same trusted local network, guest/client-isolated Wi-Fi/VPN/firewall causes, HTTPS identity/pin checks, matching code comparison and explicit approval.
- [x] Add a short visual/text “How it works” sequence from Victim install to Villain pairing and remote control. Four ordered steps cover Victim install, separate Villain controller, trusted LAN discovery and secure code/host approval; the page flags this as unavailable in alpha.1.
- [x] Add a FAQ for installation, supported Windows versions, network discovery, pairing, offline hosts, privacy, custom sounds, updates and uninstall. The separate Help page has expandable answers for the published alpha scope, Windows 11 x64, mobile non-support, local networking, offline recovery, pairing, privacy, WAV limits, Preview, update ownership and data retention.
- [x] Explain that no cloud account or public remote-control server is required. The Help page describes direct trusted-LAN communication and clarifies that Internet is still needed for downloads and online release checks.
- [x] Explain which operations remain host-local and why. The FAQ states that playback, sound-device access, scheduling and Windows/application event monitoring stay on Victim, as do host-owner pairing approval and trust/revocation actions.
- [x] Add privacy/security and support/contact information. The FAQ describes monitoring/privacy boundaries, distinguishes local Forget from host-side revocation, warns users not to post secrets and links to the official GitHub issue tracker.
- [x] Add accurate release notes and version history links through the official GitHub Releases page; the Help page clearly separates the published host-only alpha.1 from development-only controller functionality.
- [x] Verify responsive layout, keyboard accessibility, favicon, social/canonical metadata and download links/states. `scripts/check-website.mjs` checks both site pages, local assets, CSP, metadata and release assets; Playwright Chromium covers 320/390/768/1280-pixel FAQ layouts, no horizontal overflow, keyboard order, disclosure behaviour and external-link safety. Responsive viewport tests do not claim Android/iOS browser support.
- [x] Keep release copy consistent with the actual app packages and remote-control state. The Help page states that alpha.1 is host-only, Finder is discovery-only, and Villain pairing is available only in a future official release containing Villain; static/browser assertions protect this boundary.
- [x] Never advertise remote control as available in alpha.1 or any release that does not include and validate Villain. The landing page keeps the alpha.1 Villain download disabled, and the Help page repeatedly distinguishes development design from shipped availability.

## 9. Documentation and repository hygiene

- [ ] Keep README feature claims aligned with the current source and actual published release.
- [ ] Document the separate responsibilities and install/run requirements of Victim and Villain.
- [ ] Document the HTTP dashboard port, HTTPS controller API port, UDP discovery port and firewall requirements.
- [ ] Document pairing, verification-code matching, host approval, certificate changes, disconnect, logout and revocation.
- [x] Document trigger behaviour, defaults, privacy limits and shutdown/logoff limitations. See [Windows and application event trigger guide](WINDOWS-EVENT-TRIGGER-GUIDE.md), README's event-trigger section and the expandable first-run onboarding guide. Shutdown/logoff is documented as best-effort and never delaying Windows.
- [ ] Document sound-library limits, storage paths, preservation and cleanup.
- [ ] Document Villain's browser-based loopback UI and clarify that it is not the Victim dashboard.
- [x] Document the Villain ZIP choice, installation, shortcut creation, manual in-place update, removal, retained user data and explicit host-side revocation distinction in `VILLAIN-PORTABLE-README.txt`.
- [ ] Keep the master development checklist and status page current.
- [ ] Remove stale Finder instructions only when they are genuinely superseded; preserve accurate references to the legacy alpha.1 Finder package.
- [ ] Keep secrets, private keys, local settings, user audio, build output and development artifacts out of public releases.
- [ ] Review dependency updates, GitHub Actions permissions and third-party action versions.
- [ ] Configure and verify branch protection/check requirements for `main`.
- [ ] Configure and verify required-reviewer protection for the `github-pages` deployment environment.

## 10. Automated verification gates

- [x] Linux CI runs Go tests, static analysis, race detection, Chromium/dashboard tests and a Windows cross-build.
- [x] Windows package CI builds both app binaries and checks installer/package integrity.
- [x] Current audited development HEAD `1e1ffd7` passed all four push/PR Linux and Windows workflows.
- [ ] Keep unit tests for scheduler, playback policy, configuration migration, event triggers and file quotas.
- [ ] Keep tests for Victim HTTP host-local restrictions and HTTPS controller authentication.
- [ ] Keep tests for TLS identity persistence, pinning, pairing-code comparison, approval, cancellation, expiry and revocation.
- [ ] Keep tests for Villain DPAPI vault parsing, local session security and API route allow-list.
- [ ] Keep tests for authenticated heartbeat, expiry, disconnect, reconnect and host shutdown.
- [ ] Add end-to-end browser tests for each Victim and Villain page and every user-facing action.
- [ ] Add explicit tests proving every host-only API is inaccessible to a remote controller.
- [ ] Add install/upgrade/uninstall tests for both packages, including failure injection and data preservation.
- [ ] Ensure workflow checks test the exact current branch head; do not reuse stale green CI from an older commit.
- [ ] Review the full diff and generated asset parity before each integration change.
- [ ] Report automated tests, hosted package tests and manual/physical tests as separate evidence.

## 11. Physical Windows and two-computer QA

> These checks cannot be completed by hosted CI alone. Record exact Windows builds, device roles, network setup, steps and outcomes. Do not mark a test complete based on source inspection.

### Victim on a real Windows PC

- [ ] Install as a standard user on a clean Windows 11 x64 machine.
- [ ] Launch, restart, tray-menu, startup, exit and duplicate-instance tests.
- [ ] Test all playback modes, cooldowns, pauses, disable state and quiet hours.
- [ ] Test keyboard, mouse, application, idle, session and shutdown triggers.
- [ ] Test audio output, mute/volume restoration, device changes and every bundled WAV.
- [ ] Test screen tint, multi-monitor behaviour and display changes.
- [ ] Test sound upload/preview/select/delete, quotas and persistence.
- [ ] Test update, interrupted update, rollback and uninstall.
- [ ] Test sleep/resume, Explorer restart, user lock/unlock and sustained background operation.

### Villain on a separate Windows PC

- [ ] Install/extract and run Villain without Victim installed locally.
- [ ] Verify discovery on a private Wi-Fi network.
- [ ] Verify discovery on private Ethernet.
- [ ] Verify firewall prompts and behaviour on Private versus Public network profiles.
- [ ] Verify empty scan, blocked multicast, slow response and host-unavailable messages.
- [ ] Verify the app opens its own loopback UI in the system browser.
- [ ] Close the browser and confirm Villain remains in the tray and heartbeat continues.
- [ ] Restart Villain and verify saved paired hosts are recovered safely.
- [ ] Verify multiple saved hosts can be selected and switched.
- [ ] Verify disconnect retains pairing and logout revokes/removes it.
- [ ] Verify the local UI cannot be opened from a second LAN computer.

### Victim + Villain end-to-end

- [ ] Pair two physical Windows PCs using matching codes and explicit Victim approval.
- [ ] Attempt a deliberately mismatched code and confirm pairing cannot complete.
- [ ] Test denied, cancelled and expired pairing requests.
- [ ] Test changed host certificate and confirm Villain refuses the connection until re-trusted.
- [ ] Verify remote enable/disable from Victim and immediate controller access changes.
- [ ] Revoke one device and verify its control stops immediately.
- [ ] Revoke all devices and verify every controller is disconnected.
- [ ] Exercise remote Overview, playback, pause/resume, triggers, schedule, sounds, effects, Activity and update operations.
- [ ] Change settings locally on Victim and confirm Villain refreshes correctly.
- [ ] Change settings remotely in Villain and confirm Victim persists them correctly.
- [ ] Test two controllers operating the same host.
- [ ] Test Wi-Fi disconnect/reconnect, Ethernet disconnect/reconnect, DHCP change and host sleep/resume.
- [ ] Confirm status transitions to Offline within the intended expiry window and returns to Connected only after authenticated recovery.
- [ ] Confirm remote controller access fails closed across different routed subnets and on Public network profiles.
- [ ] Run a sustained session and check CPU, memory, network traffic, audio reliability and stale connection state.
- [ ] Verify no controller token, private key, pairing code or sensitive audio enters browser storage, logs or diagnostics.

## 12. Preview release gate for the first two-app build

- [ ] Finish the source implementation and close the specific gaps that block a usable Victim/Villain pairing experience.
- [ ] Complete all security-critical route, pairing, revocation and credential-storage tests.
- [ ] Complete physical two-PC pairing, control, revocation and reconnect tests before describing Villain as validated.
- [ ] Complete clean-machine Victim install and Villain extraction/launch tests.
- [ ] Verify the exact Victim Setup and Villain ZIP, checksums, version files and release notes.
- [ ] Verify the website exposes the correct two downloads only after the approved release exists.
- [ ] Verify alpha.1 assets and historical links remain unchanged.
- [ ] Verify the release workflow owner-identity guard and required deployment approval configuration.
- [ ] Prepare the candidate through the release workflow; inspect the exact artifact and provenance.
- [ ] Obtain explicit project-owner approval before publishing or deploying.
- [ ] Label any preview honestly as alpha/experimental and list the remaining known limitations.
- [ ] Verify the public download, installation, first run, pairing and uninstall instructions on a fresh account.

## 13. Stable-release gate — later phase

- [ ] Complete all physical Windows, audio, tray, installer, network and sustained-operation QA.
- [ ] Fix all defects affecting security, data integrity, installation, pairing, control or core playback.
- [ ] Complete an independent security and dependency/workflow review.
- [ ] Complete accessibility and supported-browser checks.
- [ ] Complete upgrade and rollback tests from the previous public release.
- [ ] Verify signed binaries if signing is adopted, or disclose unsigned status accurately.
- [ ] Confirm release assets, update feeds, website, support docs and version history all agree.
- [ ] Confirm branch protection and Pages deployment approvals are configured and tested.
- [ ] Obtain explicit owner approval for the stable release.
- [ ] Do not call either application stable while any security, data-loss, core-functionality or installation blocker remains open.

## 14. Current priority order

1. **Close the product gaps:** finish shared trigger-policy consistency and tests; audit the Villain control surface against every Victim feature and intentionally host-only capability.
2. **Validate Villain as a separate app:** real two-PC pairing, connection lifecycle, local browser boundary, saved hosts, revocation and reconnect.
3. **Finish the Windows experience:** standard-user install/extraction, tray lifecycle, audio, startup, scaling, accessibility and recovery.
4. **Finish the two-app distribution experience:** settle Villain's package model, define its own update path, align versions/checksums and complete site/help content.
5. **Run the release gates:** current-head CI, package audit, physical QA, security review, owner approval. Do not merge to `main`, prepare a public candidate or publish without approval.

---

**Important current distinction:** this checklist describes what must be true before FartClock can honestly be presented as two complete applications. It does not authorise merging PR #36 into `development`, merging PR #16 into `main`, publishing a new release or deploying the website. The published `0.1.0-alpha.1` remains host-only until a separately approved later release includes Villain.
