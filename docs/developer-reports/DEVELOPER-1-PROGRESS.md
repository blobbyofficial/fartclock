# Developer 1 Progress Report — Runtime & Windows

**Assessment date:** 7 December 2026  
**Developer:** 1 — Runtime & Windows  
**Branch:** `work/chat-1-runtime`  
**Implementation head assessed (before this report was committed):** `bfb17aebf10c393d1881cea97ef1875881ad2c7b`  
**Pull request:** [#3 — Fix rapid repeated playback interruption (BUG-001)](https://github.com/blobbyofficial/fartclock/pull/3)  
**PR state:** Open, not merged. GitHub currently reports it as mergeable.  
**Comparison with main at assessment time:** 73 commits ahead, 0 behind; 11 changed runtime files (+2,246 / −222 lines). The only change made after that review was this report file.

## A. Overview

This report assesses the current contents of `work/chat-1-runtime`, not the original task list or earlier progress messages. The branch contains runtime changes across the assigned core, config, Windows platform and tray-app paths. The latest commit adds a test for preserving both corrupt settings files; it does not change application behaviour.

## B. Work completed

The following changes are present in the branch diff against `main`:

- **Single-playback policy for BUG-001** — `internal/core/core.go`, `internal/platform/windows/audio_windows.go`. A new request while playback is active is rejected with `core.ErrPlaybackBusy`; preview follows the same busy policy. Scheduled ticks are skipped during active playback rather than queued. Windows WinMM playback includes `SND_NOSTOP` as an additional interruption safeguard. Regression tests cover concurrent requests and preview while busy.
- **Playback cleanup and effect isolation** — `internal/core/core.go`. Player panics are converted into playback errors, and visual-effect panics are recorded as warnings so an optional tint failure does not prevent audio playback or leave the manager reserved as busy. Tests cover playback and preview panic paths.
- **Windows audio protection** — `internal/platform/windows/audio_windows.go`, `audio_windows_test.go`. Native playback and endpoint operations are injectable in tests. When the default endpoint was muted, both original volume and mute restoration are attempted, including when a temporary change or playback fails. Playback/restoration errors are retained; unreadable or invalid endpoint state fails closed.
- **Scheduler regression coverage** — `internal/core/core_test.go`, `internal/config/config_test.go`. Added fixed/random interval boundary tests, invalid in-memory fallback tests, pending-timer reset coverage, and busy-tick/skip behaviour coverage. This is primarily additional verification of existing millisecond-to-long-duration interval support, not a new interval feature.
- **Input-trigger reliability** — `internal/platform/windows/input_windows.go`, `input_windows_test.go`, `internal/core/core.go`. The Windows input thread rechecks current settings before delivering queued keyboard/mouse events; mouse button-down mapping is isolated and tested; event-channel sends are synchronized with shutdown; core-side settings gates and the 700 ms duplicate-input debounce have regression coverage.
- **Tint lifecycle and timing** — `internal/platform/windows/tint_windows.go`, `tint_windows_test.go`, `cmd/fartclock/main_windows.go`. Fade timing helpers cover zero/short durations and exact endpoints; disabling tint invalidates the active generation; requests use a consistent settings/generation snapshot. The tray app now updates tint settings alongside input settings.
- **Settings recovery and persistence** — `internal/config/config.go`, `config_test.go`, `cmd/fartclock/main_windows.go`. Added `LoadWithRecovery` to distinguish backup recovery, startup warnings for recovery/default fallback, preservation of malformed settings as `.corrupt`/numbered copies, and a synced temporary-file write before replacement. Tests cover backup recovery, corrupt primary/backup preservation and a failed temporary write not replacing valid settings.

**Pre-existing functionality not claimed as new work:** the project plan explicitly records that millisecond/year-scale interval support already existed. The existing minute-to-millisecond migration, tray application model, single-instance behaviour, keyboard `RegisterHotKey` approach, foreground executable allow-list/exclusions, dashboard routes and sound-library structure predate this branch. This work adds reliability checks or integrations around some of those paths; it did not create those features.

## C. Checklist assessment

Statuses below are an independent assessment. The assigned checklist itself remains unchanged and its boxes are still unchecked.

| Checklist area | Assessment | Evidence / remaining work |
|---|---|---|
| Runtime and settings audit | **Partially complete** | Core, scheduler, input, settings migration/recovery and shutdown paths were inspected. Real tray/dashboard flows and single-instance behaviour were not physically exercised. |
| BUG-001 repeat-click handling | **Needs manual validation** | Explicit reject-while-busy policy, `ErrPlaybackBusy`, `SND_NOSTOP` and concurrent core/native-flag tests are implemented. Same/different WAV rapid-click reproduction through the real dashboard, tray and physical Windows audio path is outstanding. |
| Scheduler reliability | **Partially complete** | Fixed/random boundaries, maximum duration, defensive fallback, interval-change wake/reset and busy-tick skip have automated coverage. Windows timing accuracy, CPU/load and skipped-tick trials have not been measured. |
| Playback and audio safety | **Partially complete** | Busy-state cleanup, panic handling, mocked endpoint restoration/error paths and shutdown waiting have tests. Real PCM variants, malformed/truncated WAVs through the Windows API, device switching/removal, actual COM failures and physical mute/volume restoration remain untested. |
| Existing keyboard/mouse triggers | **Partially complete** | Current-setting gates, press-vs-release mapping, debounce and channel shutdown safety have tests. Real hotkey registration conflicts, Windows hook installation/uninstallation, foreground scope and session transitions need Windows testing. |
| Eight proposed new Windows/application triggers | **Not started** | No process-start, sign-in, lock/unlock, logoff/shutdown, idle/resume or selected-application start/exit trigger implementation is present in this branch. |
| Tint/display integration | **Partially complete** | Fade calculations, generation cancellation and settings snapshot have unit tests. Click-through, focus, multi-monitor, mixed-DPI, unplug/replug, sleep/wake and window destruction require physical Windows validation. |
| Test and handoff | **Partially complete** | Latest CI and package workflow pass; PR is open. The assigned checklist has not been updated, physical QA is outstanding, and the busy response contract needs coordination with Developer 2. |

Most important unfinished items: real BUG-001 reproduction and user-visible busy feedback; physical audio/device validation; physical input/tint validation; and all eight new triggers.

## D. Testing and verification

The following results are from GitHub Actions for the **latest branch head** `bfb17aebf10c393d1881cea97ef1875881ad2c7b`:

- [CI run 47774000921](https://github.com/blobbyofficial/fartclock/actions/runs/47774000921) — **success**. Steps passed: `go test ./...`, `go vet ./...`, Windows x64 builds of `cmd/fartclock` and `cmd/fartclock-finder`, and Windows-target `go vet -unsafeptr=false ./...`.
- [Windows package run 47774000908](https://github.com/blobbyofficial/fartclock/actions/runs/47774000908) — **success**. Dashboard/assets verification, tests and Windows-aware static analysis, both executable builds, Inno Setup installation, `Setup.exe` build, installer-input/output verification and artifact packaging all passed.

The CI workflow uses Go 1.27.x. The Windows compile/static-analysis steps run with `GOOS=windows` and `GOARCH=amd64`. The package workflow builds the GUI executables and installer in CI.

Automated tests added/expanded include:
- Core busy-playback, preview, scheduler timer/boundary, panic-recovery, shutdown, input gating and debounce tests.
- Config interval validation, legacy migration regression, backup/corrupt-file recovery and failed-save preservation tests.
- Windows audio flag, mute/volume restoration and fail-closed tests.
- Windows input mapping, latest-settings delivery and concurrent shutdown tests.
- Tint fade timing, cancellation and settings-snapshot tests.

**Not tested:** no physical Windows 11 machine, real audio endpoint, actual dashboard rapid-click session, real keyboard/mouse hook conflict, multi-monitor/DPI setup, network pairing session, or timer-accuracy/load trial was available for this assessment. CI compilation and mocked Windows API tests do not establish those runtime behaviours. No claim is made that the app is release-ready.

## E. Problems and risks

1. **BUG-001 feedback is not fully integrated.** I inspected the existing `internal/server/server.go` handler (outside my owned edit scope): the `play` and `previewSound` routes pass core errors to a generic HTTP 400 response. `ErrPlaybackBusy` is not specially mapped to HTTP 409 or a distinct busy response. Developer 2 should agree and implement the API/dashboard feedback; I did not edit their files.
2. **No real reproduction evidence.** The core tests demonstrate the intended concurrency policy, but the original user-visible dashboard issue has not been reproduced or verified on Windows with same and different WAV files.
3. **Shutdown can wait indefinitely.** `Manager.Close` waits for synchronous playback workers. If a native audio call never returns, shutdown/update teardown can remain blocked; there is no bounded timeout or cancellation mechanism in this branch.
4. **Hardware-dependent audio protection remains uncertain.** Endpoint restoration is tested with injected functions, not against actual Windows COM/audio devices, device changes or removal.
5. **Input and tint are not physically validated.** Hook registration, OS message delivery, focus/click-through, monitor geometry and DPI behaviour can differ from the pure/helper tests.
6. **The eight new triggers are absent.** They remain substantial checklist work and require a settings/API contract with Developer 2 before dashboard integration.
7. **Settings recovery needs Windows failure-path QA.** Corrupt files are now preserved and the temporary file is flushed, but interrupted replacement, permission/rename failures and power-loss durability have not been exercised on Windows.
8. **The branch has not been merged or reviewed as integrated product behaviour.** Developer 2's busy-response mapping and any later API contract changes need cross-PR review. No release or deployment was performed.

## F. Recommended next steps

1. **Coordinate BUG-001 response semantics with Developer 2.** Map `ErrPlaybackBusy` to an explicit conflict/busy response and useful dashboard feedback, then verify same/different WAV rapid clicks end-to-end on Windows.
2. **Run physical Windows audio QA.** Record Windows build and output device; test muted/unmuted restoration, playback failure, device switching/removal, previews and shutdown while a sound is active.
3. **Validate existing input hooks and tint on Windows.** Exercise registration conflicts, disable/exit cleanup, debounce, click-through, mixed DPI and multi-monitor changes.
4. **Agree the trigger settings/API contract with Developer 2, then implement the eight opt-in triggers.** Keep each independently configurable and default-off; add tests for duplicate/session transitions.
5. **Measure scheduler behaviour and harden shutdown.** Run short/long interval trials with CPU/skipped-tick observations, and decide how to bound or diagnose a playback worker that does not return.

## G. Overall assessment

The runtime branch has meaningful automated reliability work and its latest CI and Windows package workflows pass. The BUG-001 core policy, scheduler regression coverage, settings recovery, input-channel shutdown protection and mocked Windows audio/tint paths are ready for code review, not yet for a claim of end-to-end correctness. The workstream is **not complete**: the dashboard busy-response contract is still generic, all physical Windows/audio/display/input validation remains outstanding, and the eight new triggers have not been implemented. These gaps must be addressed before Developer 1's runtime workstream or the application can be considered release-ready.
