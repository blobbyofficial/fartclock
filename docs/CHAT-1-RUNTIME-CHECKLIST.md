# Developer 1 — Runtime & Windows checklist

**Owner:** Chat 1  
**Branch:** `work/chat-1-runtime`  
**Checklist status:** Not started as a dedicated workstream  
**Primary scope:** `cmd/fartclock/`, `internal/core/`, `internal/config/`, `internal/platform/windows/` and tests in those packages.

Read **docs/MULTI-CHAT-DEVELOPMENT-PLAN.md** and **docs/PROJECT-READINESS-CHECKLIST.md** before starting. This checklist is intentionally focused on the Windows process, sound engine, scheduler, triggers and runtime behaviour.

## 1. Audit the current engine before changing it

- [ ] Trace the path from a dashboard Play Fart action and a tray/manual action to the core playback manager and Windows audio API.
- [ ] Trace normal playback, preview playback and scheduled playback separately; confirm which paths share state and which limits apply.
- [ ] Read the existing tests before changing the playback policy.
- [ ] Inspect how the scheduler is stopped, restarted and updated when settings change.
- [ ] Inspect how settings are migrated and validated. Preserve compatibility with the existing minute-based settings migration.
- [ ] Confirm the app still runs as one tray process, uses the single-instance mutex and does not install a Windows service.
- [ ] Record any bugs found in your PR rather than silently expanding scope.

## 2. Critical bug — BUG-001: rapid repeated Play Fart clicks

The user reported that rapidly clicking **Play Fart** causes the same sound to restart rather than producing a fresh playback. This remains unresolved in the project checklist.

- [ ] Reproduce the issue through the dashboard, not only through a direct unit test.
- [ ] Reproduce it with the same WAV selected and with two different WAV files.
- [ ] Trace whether repeated requests reach the core manager, whether Windows PlaySound interrupts an existing synchronous playback, and whether the request is preview or normal playback.
- [ ] Decide and document the intended repeated-click policy: for example, a small bounded queue, explicit rejection while busy, or another predictable policy. Do not create unlimited pending playback.
- [ ] Ensure an accepted press cannot silently restart/cut off an already playing sound.
- [ ] Ensure the dashboard can distinguish accepted, queued, rejected, started, completed and failed requests as applicable. Do not contact Developer 2 directly. Record the runtime's expected playback result/error semantics in your own PR/report. If a genuinely missing interface blocks implementation, use one concise note under docs/developer-handoffs/ as a last resort; do not edit server/dashboard paths.
- [ ] Handle queue overflow or busy-state rejection with clear feedback; do not leave requests hanging.
- [ ] Ensure manual playback, previews, scheduled playback and input triggers all follow a deliberate and documented concurrency policy.
- [ ] Ensure shutdown does not deadlock while waiting for playback workers.
- [ ] Add regression tests that fail against the old behaviour.
- [ ] Record physical Windows results separately from unit-test results.

## 3. Scheduler reliability and interval behaviour

The source already supports one-shot and random intervals from 1 millisecond up to the largest representable timer duration, including year-scale values. This work is about correctness and realistic behaviour, not re-implementing the existing unit selector.

- [ ] Review fixed and random interval calculation for overflow, invalid ranges and off-by-one errors.
- [ ] Test the 1 ms lower boundary, ordinary values, day/week/year-scale values and maximum supported duration.
- [ ] Ensure changing interval settings wakes/reconfigures the scheduler promptly and safely.
- [ ] Ensure disabling scheduling, pausing, quiet hours and shutdown behave consistently.
- [ ] Confirm scheduler ticks do not busy-loop or create excessive CPU use at very small intervals.
- [ ] Preserve the rule that a scheduled tick during active playback is skipped unless a deliberate, bounded alternative is implemented and tested.
- [ ] Preserve the distinction between schedule timing and manual/input cooldown or hourly limits.
- [ ] Do not claim that Windows will finish a separate WAV every millisecond. Record timer granularity and single-playback limitations honestly.
- [ ] Add unit tests for scheduler state changes and boundary values.
- [ ] Run repeated timing trials on real Windows hardware and record observed accuracy, load and skipped ticks.

## 4. Playback, audio safety and sound handling

- [ ] Test valid PCM WAV variations supported by the app: mono/stereo, bit depth and sample rate.
- [ ] Test malformed, truncated, zero-length and unexpectedly long WAV files through the playback boundary.
- [ ] Verify a failed playback releases the busy state and does not poison later playback.
- [ ] Verify only completed playback consumes the relevant cooldown/hourly accounting.
- [ ] Verify mute protection reads the actual default output device state before playing.
- [ ] Verify the exact original volume and mute state are restored after playback, including error paths.
- [ ] Verify unmuted volume is not changed.
- [ ] Test default output device changes while FartClock is running.
- [ ] Test unavailable devices, COM failures and device removal.
- [ ] Test two or more rapid playback requests to confirm the chosen concurrency policy.
- [ ] Ensure app shutdown waits safely for audio workers without hanging indefinitely.
- [ ] Ensure the active sound cannot be deleted while it is being played or previewed.

## 5. Existing keyboard and mouse trigger reliability

- [ ] Confirm keyboard input still uses RegisterHotKey and never records arbitrary keystrokes or typed text.
- [ ] Confirm the global hotkey is only registered while enabled and is unregistered when disabled or when the app exits.
- [ ] Test unsupported/reserved hotkeys and conflicts with other applications.
- [ ] Confirm the mouse hook is installed only while the mouse trigger is enabled.
- [ ] Test left/right/middle mouse configuration and the intended event edge (press/release).
- [ ] Verify foreground allow-list and exclusions use executable names only, not window titles or document contents.
- [ ] Verify duplicate hook messages are debounced.
- [ ] Verify a disabled trigger cannot cause playback.
- [ ] Verify trigger errors appear in useful activity messages without collecting unnecessary input data.

## 6. New Windows and application triggers

Implement the eight proposals recorded in the project readiness checklist. Treat each as independent, opt-in and testable. Do not enable new triggers by default.

- [ ] **The Grand Entrance — FartClock process starts:** trigger once when the tray process starts, with protection against duplicate process starts.
- [ ] **The Main Character Arrives — Windows user signs in:** distinguish this from app-process startup. If Windows Run startup makes them the same event, deduplicate or clearly document the overlap instead of playing twice.
- [ ] **The Return From Exile — session unlock:** trigger once when the interactive Windows session unlocks.
- [ ] **Do Not Disturb — session lock:** trigger once when the interactive Windows session locks.
- [ ] **The Final Fartwell — logoff, shutdown or restart:** implement only if the event can be observed safely; clearly mark playback as best-effort because Windows may terminate the process before audio finishes.
- [ ] **The Abandoned Throne — idle detection:** detect an idle duration without storing keys, typed text or mouse coordinates.
- [ ] **The Great Return — activity resumes:** trigger once after the configured idle period ends; prevent repeated bursts.
- [ ] **Entering/Leaving the Chat — selected application starts/exits:** use an explicit process allow-list, support exclusions and avoid collecting window titles or document content.
- [ ] Give each trigger an individual enable/disable setting and a clear default-off state.
- [ ] Where suitable, support per-trigger sound selection and a cooldown/debounce.
- [ ] Keep the global disable, pause and quiet-hours behaviour as universal overrides unless a documented safety reason requires otherwise.
- [ ] Record the trigger source in activity history.
- [ ] Test sleep/resume, lock/unlock, Fast User Switching, multiple user sessions and application restarts.
- [ ] Keep runtime setting names and field semantics explicit in the source and your own checklist. Do not contact Developer 2 directly; only use the last-resort repository handoff process for a genuinely blocking mismatch.

## 7. Tint and display integration

- [ ] Test click-through behaviour on every overlay window.
- [ ] Test fade-in/fade-out timing and disabling while a fade is active.
- [ ] Test all-monitor, primary-monitor and random-monitor targeting.
- [ ] Test high-DPI scaling and mixed-DPI monitor layouts.
- [ ] Test display unplug/replug, rotation, sleep and wake.
- [ ] Verify the overlay does not steal focus or block ordinary clicks.
- [ ] Verify all overlay windows are destroyed on disable and app exit.

## 8. Test, document evidence and hand off

- [ ] Run `go test ./...`.
- [ ] Run the Windows-aware static analysis command documented in the README.
- [ ] Build both Windows x64 GUI executables.
- [ ] Add regression tests for every bug fixed.
- [ ] Test the runtime on a physical Windows 11 x64 machine; list its Windows build and audio device.
- [ ] Update this checklist only where evidence supports the status.
- [ ] Give Developer 2 the exact API/state/setting contract required by the new triggers and playback feedback.
- [ ] Open a PR against main with a concise scope, test results, physical validation still needed and remaining blockers.
- [ ] Do not edit dashboard/server/Finder/installer/site files, merge another chat's PR or publish a release.

## Completion report required in the PR

State: BUG-001 reproduction and resolution; chosen repeat-click policy; trigger options implemented; settings migration impact; test commands/results; Windows hardware tests completed/not completed; remaining checklist items; any work needed from Developer 2.

## Release scope and blocker handling

**First alpha:** host-only Windows application and local dashboard.

- [ ] Finish BUG-001 reject-while-busy integration and physical Windows verification.
- [ ] Verify audio restoration, settings recovery, tray lifecycle, existing keyboard/mouse triggers and tint on Windows.
- [ ] Record physical-only tests that cannot yet be run; continue automated tests and independent fixes.
- [ ] Treat the eight proposed new Windows/application triggers as **DEFERRED — FUTURE UPDATE**. Do not implement them in this alpha unless the owner explicitly promotes a trigger.
- [ ] Do not wait for HTTPS/certificate work, mobile controller support or optional UI polish.
- [ ] If a runtime task is blocked by an external decision, document the exact blocker and continue another independent runtime task.
- [ ] Do not defer core playback defects, data-loss risks, unsafe behaviour or failures that make the host app unusable.
