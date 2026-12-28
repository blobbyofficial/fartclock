# FartClock — Master Development Status

**Latest two-app improvement batch — 27 December 2026:** PR [#36](https://github.com/blobbyofficial/fartclock/pull/36), branch `docs/system-requirements-windows11-x64`, targets `development` and remains open. It is proposed work on the PR branch, **not yet integrated into `development` or `main`**. Recent changes include explicit trusted/untrusted Villain host-picker states and strict HTTPS identity gating, saved-host credential/heartbeat isolation tests, unsaved-settings protection on refresh/disconnect/logout, a race fix for concurrent event-debounce timestamps, local-network recovery help, and a separate public Help/FAQ page linked from the minimal download landing page and README. The FAQ documents the host-only alpha.1 scope, Victim/Villain responsibilities, supported platforms, four-step pairing flow, local-network troubleshooting, offline recovery, host-local operations, privacy, WAV/Preview behaviour, update ownership, data retention and support. The branch checklist is **239 completed / 211 open (450 total)**; this is the two-app product checklist count, excluding implementation-batch evidence items.

**Latest fully verified application and site head for PR #36 is `866ce9d2351c87440e0ad3c4508261878fe9c691`:** Linux CI [52167903955](https://github.com/blobbyofficial/fartclock/actions/runs/52167903955) and Windows package CI [52167903924](https://github.com/blobbyofficial/fartclock/actions/runs/52167903924) both passed. Linux included the public website/Help FAQ and Victim/Villain Chromium suites, Go unit tests, static analysis, race detection, Windows x64 cross-build/icon checks and Windows-target static analysis. Windows included asset parity, Go tests/vet, native Victim/Villain builds, sound-library lifecycle, installer compilation, fresh install/uninstall, upgrade from the published alpha.1 installer, data-preservation and separate package/checksum verification. Later PR #36 commits through `b6305b2` refresh the checklists/status only; their CI runs are being rechecked separately.

**Still outstanding:** physical Windows sign-in/tray/audio behaviour, sleep/hibernate/timezone/WTS, ARM64, real two-computer discovery/pairing/revocation/outage recovery, clean-machine testing, DPI/multi-monitor checks and independent Defender/SmartScreen review. Hosted CI does not certify those hardware/network behaviours.

**Release and integration state:** PR #36 remains open, targeting `development`; it is not merged. No new release, deployment or update-feed publication is included. Explicit owner approval remains required before merging to `main`, publishing or deploying.

**Status:** Active development; `0.1.0-alpha.1` published with host-only scope; standalone Villain and HTTPS controller implemented on `development`  
**Default/release-integration branch:** `main`  
**Active development branch:** `development`  
**Latest integrated main commit:** `a08bf39c83d345eb110ff6e1e09af7125dac27fc` (post-PR #15 release-workflow integration)  
**Release workflow implementation:** `09b23d60e3ff50abbd463ecfe8c4e7084008ff53` (merged through PR #15). Current standalone Villain implementation is tracked in PR #16.  
**Latest application-code verification (source head `461cb7cac01b0469a70d61ba8318205ccff06018`, 20 December 2026):** all four push/PR workflows passed: Linux push CI [50637413382](https://github.com/blobbyofficial/fartclock/actions/runs/50637413382), Windows package push [50637413367](https://github.com/blobbyofficial/fartclock/actions/runs/50637413367), Linux PR CI [50637417688](https://github.com/blobbyofficial/fartclock/actions/runs/50637417688), and Windows package PR [50637417603](https://github.com/blobbyofficial/fartclock/actions/runs/50637417603). Linux verification passed Go unit tests, static analysis, race detection, Windows cross-build and Windows-target static analysis. Windows package verification passed Go tests/vet, native Victim and Villain builds and embedded-icon checks, Inno Setup, installer lifecycle, fresh-install/upgrade/uninstall smoke, upgrade from the published alpha.1 installer, and package/checksum generation. Later development commits are documentation-only. Hosted verification does not replace physical Windows/two-PC QA.
**20 December implementation batch (application code on `9c048ad`):** completed and tested a set of discrete Victim/Villain backlog items: Victim per-trigger sound/cooldown controls now disable correctly without losing saved values; Villain now has a safe local Forget-host action with a clear warning that this does not revoke host-side trust; verified rediscovery refreshes saved host name/address/HTTPS port without changing the pinned certificate or token; protected vault replacement now uses a recovery backup/rollback path and can restore a valid backup while preserving a corrupt primary; proxied host responses are bounded before reaching the Villain browser; Villain status exposes privacy-safe last-heartbeat attempt/success timestamps and the UI shows the age of the last successful secure check; browser-side status polling backs off during outages while the independent heartbeat continues. Focused Go, Windows-only vault and Chromium regression tests were added. The first CI attempt caught a missing encoding/json import in a new test; that was corrected before the passing four-workflow verification above. The two-app checklist records these implementation items separately from pending physical QA.  
**20 December second implementation batch (application code on `20b6829`):** closed additional heartbeat, trust-state and discovery reliability gaps. Host-side live sessions are now cleared immediately when remote control is disabled, an individual controller logs out or is revoked, all devices are revoked, the trust store is reset, or the HTTPS identity is stopped. Expiry pruning removes orphaned heartbeat records; the host only advertises a controller as connected when remote control, trust-store integrity and HTTPS are available, and stale/future heartbeat timestamps are rejected. Villain distinguishes host-owner-disabled access from a network outage, keeps the pairing while disabled, preserves the disabled state after a manual retry, and automatically returns to connected when access is re-enabled. The process-owned heartbeat uses a bounded 10/15/20/25-second retry cadence and host selection/pairing wakes an immediate check. Network discovery scans are serialized, and failed scans clear stale unpaired advertisements while saved hosts remain available. Regression coverage includes trust changes, persistence failures, expiry, TLS teardown, disabled/re-enabled access, immediate heartbeat wake, retry bounds and stale/overlapping scans. All four workflows passed on the application-code head above. Physical multi-PC/network and real playback tests remain open.
**20 December trigger-policy implementation (application code on `163e103`):** closed the shared playback-policy item. Keyboard, mouse and typed OS/application events now use the same locked policy/reservation path, with current trigger/master settings checked at the reservation point. Debounce is keyed by trigger identity, so one input type or unrelated event does not suppress another trigger; user-configured per-trigger cooldown is recorded only after successful audio completion. Failed audio playback no longer consumes that cooldown. Regression coverage exercises master disable, pause, quiet hours, overlap, global cooldown, hourly cap, per-trigger cooldown, unavailable trigger sounds, duplicate OS notifications and audio-failure recovery. All four Linux/Windows push/PR workflows passed on this source head. The next outstanding playback item is an explicit race test proving an event already queued behind the manager lock observes the latest settings before reservation.
**20 December queued-event/settings ownership hardening (application code on `9c67bde`):** completed the next playback-policy acceptance item. The core rechecks the current saved trigger/master state and uses the current per-trigger sound override at the moment it reserves playback. Regression tests simulate an OS event that was eligible when queued but is dispatched after the trigger is disabled or its sound override changes. The manager now deep-copies mutable settings maps and application lists when constructed and when settings are saved; its `Settings()` and `State()` accessors return independent copies. This prevents a retained caller value or UI state snapshot from mutating live settings without a locked save. Tests cover construction input mutation, post-save input mutation and mutations of accessor results. All four Linux/Windows push/PR workflows passed on this source head. The next playback acceptance item is to make all six Activity outcomes distinct and visible in the UI.
**20 December Activity outcome implementation (application code on `28e4843`):** closed the playback outcome visibility item. The core now records Accepted once all policy checks pass and the playback slot is reserved, Started when the audio worker enters the player, then Completed or Failed; scheduler overlap remains Skipped and policy rejection remains Blocked. Victim and Villain Activity views both display those six distinct badges alongside source, trigger, sound, controller and reason metadata. Victim's canonical dashboard script/styles were synchronised into its embedded assets. Tests verify Accepted precedes Started with attribution, all six Victim classes appear in Chromium, and Villain's bundled renderer and style classes are present. All four Linux/Windows push/PR workflows passed on this source head. Physical Windows audio output and two-computer QA remain separate open gates.
**20 December scheduler timer coverage (application code on `ee622d0`):** added live-loop tests for fixed and random scheduling, pause/resume, automatic timed-pause expiry, quiet-hours suppression and wake-up, master disable/enable, and rapid successive interval changes. The tests run real Go timers and permit bounded CI scheduling jitter; the rapid-update test verifies old deadlines are discarded and the latest saved interval is respected. Existing schedule-overlap, long-interval, random-range and timer-reset tests remain in place. All four Linux/Windows push/PR workflows passed on this source head. Physical sleep/hibernate/resume, wall-clock/timezone changes and actual Windows timer behaviour remain open QA gates.
**20 December Windows scheduler resynchronisation (application code on `d35de2f`):** added a coalesced core scheduler-wake method and connected Victim's hidden Windows tray window to `WM_TIMECHANGE`, `WM_SETTINGCHANGE` and recognised `WM_POWERBROADCAST` resume messages. On notification, the existing pending one-shot interval is discarded and the next scheduling decision is calculated against the current local clock; overdue scheduled events are not replayed in a burst. The message filter and host-only routing are unit-tested, including explicit proof that Villain does not forward these notifications, and a live core timer test verifies a pending deadline is reset. All four Linux/Windows push/PR workflows passed. This is code-level verification only: physical sleep/hibernate, clock adjustment, timezone transition and extended-idle testing remain open manual Windows QA gates.
**20 December timing-precision disclosure (application code on `b28be64`):** completed the requirement not to promise exact or real-time timer accuracy. Victim and Villain Schedule pages now display an explicit best-effort warning beside the interval controls: Windows load, sleep/resume and audio-device response may delay playback; 1 ms is a requested cadence, not a guarantee of one audible completed WAV every millisecond; ticks during an active sound are skipped. README also documents the scheduler as a target rather than an exact deadline and explains clock/power resynchronisation without catch-up bursts. Regression tests assert the visible wording in Chromium, the Victim embedded dashboard and the Villain bundle. All four Linux/Windows push/PR workflows passed on this source head.
**20 December trigger concurrency verification (application code on `feb032a`):** completed the explicit trigger race/regression item. A 32-goroutine burst of the same OS event can reserve only one audio worker; two different event types racing for the shared player remain independently debounced but exactly one reserves playback, while the other receives the normal busy result. A settings edit made while an earlier trigger sound is still playing does not alter that reserved sound, and the next event uses the new override. This complements existing queued-event, sequential duplicate and settings ownership tests. All four Linux/Windows push/PR workflows passed, including the Go race detector and installer smoke tests.
**20 December typed-trigger configuration audit (application code on `613f704`):** completed the code-level audit for all 12 typed triggers. Tests verify every ID exists and defaults disabled; explicit opt-in works; master disable overrides every trigger; every ID has a unique Activity label; and all 12 route through the keyboard, mouse or typed OS/application entry point to one completed, correctly attributed playback. Migration tests cover partial older settings files, defaulting missing IDs off while preserving existing enabled triggers, WAV overrides and cooldowns, legacy startup/manual launch migration, and consistency between keyboard/mouse dedicated compatibility switches and the typed map. Validation tests apply safe sound and cooldown bounds to all IDs and idle-threshold bounds only to the idle trigger. Four Linux/Windows push/PR workflows passed, including race detection and Windows package smoke. Physical Fast User Switching, repeated real WTS transitions and sleep/resume event QA remain open separately.
**20 December OS transition de-duplication (application code on `461cb7c`):** completed the code-level duplicate-event guard. Victim now tracks WTS session lock/unlock state in its tray window and ignores repeated notifications for the same state regardless of the time gap; real lock → unlock → lock transitions remain distinct. The core's per-trigger debounce remains a secondary notification-burst guard. Idle/activity-resumed uses one state transition only, while selected-application start/exit emits only when the process count changes, not on each unchanged poll. Regression tests cover WTS repeated-state broadcasts, initial unknown session state, Fast User Switching's distinct lock/unlock pair, repeated application snapshots and multi-process transitions. All four Linux/Windows push/PR workflows passed. Physical Fast User Switching and sleep/hibernate event delivery remain separate manual Windows QA.
**Two-app completion checklist:** [docs/TWO-APP-COMPLETION-CHECKLIST.md](TWO-APP-COMPLETION-CHECKLIST.md) is the app-by-app acceptance tracker added on 20 December 2026; the general feature backlog links to it. **Current PR:** [PR #16](https://github.com/blobbyofficial/fartclock/pull/16) remains open and unmerged against `main`. The published `0.1.0-alpha.1` and `main` are unchanged. No `0.1.0-alpha.2` candidate exists. Do not merge, publish or deploy without explicit owner approval.  
**Integration PR #15:** [merged](https://github.com/blobbyofficial/fartclock/pull/15). It established the owner-only release workflow used for the published preview alpha.  
**Main protection:** `main` is currently unprotected and the repository has no rulesets. Owner configuration of a pull-request/check-required ruleset is outstanding; see [REPOSITORY-SETUP.md](REPOSITORY-SETUP.md).  
**Publication status:** `v0.1.0-alpha.1` is published; its original host-only/Finder assets remain unchanged. No `0.1.0-alpha.2` candidate has been prepared. The `github-pages` required-reviewer policy is external configuration and remains unverified.  
**PR #11:** [merged](https://github.com/blobbyofficial/fartclock/pull/11); host-only security, runtime and preview-release hardening integrated at `208695a`. Post-merge Linux CI [49006400295](https://github.com/blobbyofficial/fartclock/actions/runs/49006400295) and Windows package CI [49006400275](https://github.com/blobbyofficial/fartclock/actions/runs/49006400275) passed.  
**PR #13:** [merged](https://github.com/blobbyofficial/fartclock/pull/13); established `development` as the active branch, added push CI on both branches and fixed the stale scheduled-timer/settings-wake race. Post-merge Linux [49011760371](https://github.com/blobbyofficial/fartclock/actions/runs/49011760371) and Windows package [49011760372](https://github.com/blobbyofficial/fartclock/actions/runs/49011760372) passed at `120132a`.  
**Creator audio:** four creator-supplied WAV files are committed; the strict four-file audio gate and real-file installer lifecycle tests pass. Physical playback/listening/audio-device tests remain manual QA and are not marked complete.  
**Last updated:** 2026-12-20

**Current development implementation (PR #16; application-code verification head `461cb7cac01b0469a70d61ba8318205ccff06018`; all four push/PR workflows green; physical QA pending):** the branch contains a separate `FartClock-Villain.exe`, loopback-only browser UI/server, distinct tray and process lifecycle, validated network discovery, a dedicated host HTTPS API on TCP 47823, certificate pinning, TLS-exporter pairing comparison, host-side approval, DPAPI-protected credential storage, and a separate `FartClock-Villain.zip` package. The Victim dashboard remains local on TCP 47821; UDP discovery remains on 47822. Disconnect retains the saved pairing; Log out revokes the host credential and removes the local pairing. Interrupted pairing can be resumed or cancelled; cancellation removes only the matching host request over pinned HTTPS and is bound to the original source IP. The local UI is opened in the controller computer's browser from Villain's own loopback service; it is not an embedded WebView. The latest Linux/Windows push and PR checks are recorded in the verification summary above. The Sound Library enforces 10 MB per WAV, 64 files and 100 MB total, serialises concurrent uploads and commits files atomically. The dashboard displays all three limits; regression tests cover quota boundaries, concurrent final-slot/final-byte races, duplicate names, 96-character filename truncation and Windows-reserved device names. All four Linux/Windows push/PR checks passed on the verified code head above. The Windows package run verified the native icon resource extracted from each EXE; release preparation is wired to the same verified builder. The Overview now displays the OS computer name separately from the installation's `.local` identity, the effective remote-control state and trusted-device count. `/api/connect` reports whether the request is genuinely host-local using the same server-side check as authorization, so the machine's own LAN interface is not mislabelled as a remote controller; remote sessions do not request the host-only device inventory. The responsive host status panel and both local/remote session labels are covered by Go and Chromium tests. Trusted-device rows show relative recent-activity timestamps, expiry and device identifiers; individual and all-device revocation are confirmed, and the all-device action is disabled when there are no controllers. Chromium tests cover the confirm/cancel paths. The authenticated process-owned heartbeat now has explicit trust-change cleanup, timestamp validation, a host-disabled policy state, bounded retry backoff and immediate selection wake-up; current source CI is green, but real two-PC network verification remains outstanding. On the Triggers page, keyboard and mouse option selectors are disabled whenever their own trigger is off and react immediately to each switch; Chromium verifies that the selectors do not enable one another. The controller now surfaces failed host-side revocation rather than silently orphaning a pairing, and tray/browser launch failures no longer exit Villain. PR #16 remains open and unmerged; `main` and the published alpha.1 remain unchanged. Physical two-PC Windows/network QA remains outstanding; do not prepare or publish alpha.2 without owner review and required QA gates.

> Historical status note (superseded): the release workflow was first implemented on `development` and later merged through PR #15. The first preview alpha `v0.1.0-alpha.1` is now published and remains unvalidated pending physical QA. Current release and Villain status is recorded in the summary above.

**PR #11:** [merged](https://github.com/blobbyofficial/fartclock/pull/11); host-only security, runtime and preview-release hardening integrated at `208695a`. Post-merge Linux CI [run 49006400295](https://github.com/blobbyofficial/fartclock/actions/runs/49006400295) and Windows package CI [run 49006400275](https://github.com/blobbyofficial/fartclock/actions/runs/49006400275) passed.  
**PR #13:** [merged](https://github.com/blobbyofficial/fartclock/pull/13); established `development` as the active branch, added push CI on both branches, and fixed the stale scheduled-timer/settings-wake race. Its Linux and Windows checks passed on the PR head, and main-branch post-merge Linux CI [run 49011760371](https://github.com/blobbyofficial/fartclock/actions/runs/49011760371) and Windows package CI [run 49011760372](https://github.com/blobbyofficial/fartclock/actions/runs/49011760372) passed at `120132a`.  
**Initial creator-audio integration verification:** Linux CI [run 49114801983](https://github.com/blobbyofficial/fartclock/actions/runs/49114801983) and Windows package CI [run 49114801982](https://github.com/blobbyofficial/fartclock/actions/runs/49114801982) passed on `d94c698`. Linux passed website/link and release-manifest checks, the release-workflow guard, release-note tests, both Chromium suites, updater tests, Go tests, static analysis, race detector and Windows cross-build/static analysis. Windows passed the strict four-file creator-WAV/Fart 1 parity gate, importer regression tests, Go tests/vet, native host/Finder builds, Inno Setup, actual creator-WAV installer lifecycle smoke, package/checksum validation and unpublished preview-manifest candidate validation. The Windows log confirms per-user sound copy/byte parity, upgrade user-edit/user-added preservation, uninstall preservation and component opt-out. The refreshed paired source/package verification on `909da0f` is recorded above; all artifacts remain CI artifacts, not releases.
**Last updated:** 2026-12-17

> Historical status note (superseded by the current summary at the top): PR #15 has since been merged and `v0.1.0-alpha.1` has been published. The standalone Villain application is now in PR #16 on `development`; it is not merged or released. The `github-pages` required-reviewer configuration remains an external owner task. Hosted CI does not replace physical two-computer QA.


**14 December implementation batch (on `development`; no release or deployment):**
- Hardened Villain's saved-token length validation and protected-vault JSON parsing; trailing JSON/data and out-of-range credentials are rejected. Regression tests cover both.
- Restricted Villain static asset routes to GET/HEAD; POST/DELETE no longer work on embedded UI assets.
- Added a host-only diagnostics JSON export that contains bounded application/configuration/status counts, not raw logs, host DNS name, controller identities, credentials, event messages, sound filenames or audio data.
- Added bounded startup-failure persistence; the next successful host launch surfaces the previous failure in Activity and clears the notice after it is recorded.
- Added discovery/update-feed failure-injection tests; the Villain local status endpoint remains responsive when discovery stalls, and dashboard state remains available after an update feed fails.
- Added dashboard browser coverage for phone-width layouts, keyboard navigation/focus, accessible control names, reduced motion and computed text contrast. The test found and drove a narrow-screen Schedule form layout fix.
- Added progress-aware WAV uploads with a 10 MB client-side limit and clear network/timeout/server-validation errors. Added file-size/PCM WAV duration metadata to the sound library, with a clear `Restore default` action for the built-in sound.
- Added host-side trusted-controller rename with validation and save rollback; renaming does not alter the controller identity or credential. Added server and browser regression coverage.
- Confirmed the sound deletion flow already asks for confirmation and the core rejects deleting the selected/currently playing sound; existing core tests cover those protections.
- Added structured playback Activity events with timestamp, source, trigger, selected sound, result (started/completed/blocked/skipped/failed) and an explanatory reason. The history stays in memory and capped at 60 entries; older free-text system events remain readable.
- Added trusted remote-controller attribution from the authenticated cookie: only the stored friendly device name is attached to playback context. Controller IDs, tokens, IP addresses, caller-supplied identity headers and foreground application names are not logged.
- Added source attribution for dashboard, tray, schedule, keyboard, mouse and remote playback, including sound previews. Added Core, server and Chromium regression tests for outcomes, input labels, remote controller identity, spoofed-name rejection and the legacy event layout.
- Added a confirmed host-only Clear history action. It clears only the current in-memory Activity list (still capped at 60); playback totals, settings and sound files are untouched. The endpoint rejects remote callers and non-POST methods, with server and browser regression tests.
- Preserved the scheduler's established silent-skip behaviour when scheduling is disabled, paused or quiet hours are active. A one-off scheduled tick overlapping active playback still creates a structured skipped event with its reason.
- Clarified sound preview as a one-off test: the Sound Library explains it does not change the selected sound, schedule or completed-playback totals, and the row action is labelled `Preview` rather than a play glyph. Browser coverage verifies the explanation and label; core tests cover quota/counter separation.

- Canonical dashboard HTML, CSS and JavaScript under `web/` are byte-identical to the copies embedded under `internal/server/web/`.

## 17 December implementation batch — settings migration, trigger grouping and rate-limit clarity

- Fixed a Go syntax error in `internal/config/config.go`: application-trigger list normalization had been placed outside a function. The normalization now lives in `MigrateEventTriggers`, and a regression test covers older settings with nil application lists.
- Repaired malformed dashboard markup that nested the System State heading and idle/activity-resumed cards inside the Windows session-ending card. The session-ending card now closes before the next category, and the idle/activity-resumed cards are direct items in the trigger grid.
- Exposed Input, Application Events & Filters, Windows Session and System State as accessible level-three category headings.
- Corrected schedule-page copy to match the core playback policy: global cooldown/hourly limits apply to manual and event-triggered playback but do not clamp timed playback; each trigger's own cooldown is additional.
- Expanded the Chromium dashboard suite to verify trigger category labels, heading semantics, grid structure and rate-limit wording. Canonical and embedded dashboard HTML are kept byte-identical.
- Hosted Linux CI and Windows package CI are triggered from the updated `development` head. Record their final conclusions from GitHub Actions before describing this batch as CI-verified. Physical Windows and two-PC QA remain outstanding.

## 17 December update cancellation state and dashboard feedback

- Added explicit `UpdateStatus.Launched` so the host distinguishes a verified download still in progress from a child installer that has actually started.
- The host now reports human-readable cancellation and timeout outcomes. When request cancellation reaches the downloader before process launch, the current installation remains running, the pending verified manifest is retained for a retry, and the dashboard can accurately state that Setup was not launched.
- The Updates page now exposes a Cancel download control only while the local install request is active and Setup has not been launched. Cancelling aborts the HTTP request, propagating cancellation into the server request context.
- After an interrupted install request, the dashboard re-reads host status. It reports confirmed cancellation, already-launched Setup, or an uncertain connection state separately; it never assumes aborting the browser request killed an installer that already started.
- A failed Setup process launch is also reported as a pre-launch failure: the UI says the current installation was left unchanged and retains the underlying platform error for diagnosis.
- Added server tests for cancelled downloads and successful-launch status, including an HTTP-handler integration test that cancels a real loopback POST and verifies the downloader context and status endpoint. Chromium covers cancellation, retry availability, failed Setup launch and confirmed launch. Source and embedded dashboard files are byte-identical.
- Latest source verification passed on `c7eb814`: [Linux CI](https://github.com/blobbyofficial/fartclock/actions/runs/50142099634) and [Windows package CI plus installer smoke](https://github.com/blobbyofficial/fartclock/actions/runs/50142099610). Current `development` head `0f4b8c8` adds this verification note only; no source code changed after the tested commit. Physical Windows install/upgrade/rollback and standard-user validation remain outstanding.

## 17 December updater staging and cancellation hardening

- Added age-gated cleanup for abandoned `FartClock-update-*.exe` staging files. Cleanup runs at host startup and every six hours while the host is open; it removes only regular matching installer files older than 24 hours from the dedicated updates directory.
- Cleanup does not create or recursively walk directories and does not remove settings, uploaded sounds, other executables, backups, folders, symlinks, or recent staged downloads. Symlink/non-directory staging paths are rejected.
- The download path now rejects a symlink or non-directory staging target before creating its temporary installer.
- The host checks the request context once more after a verified download and before launching Setup. If cancellation occurred in that gap, the unused file is removed. A failed process start also triggers immediate cleanup; successful launches remain eligible for age-gated cleanup on a later host start.
- Added tests for cancelled response bodies, interrupted response streams, stale-versus-recent file handling, unrelated files/directories, missing directories, and unsafe staging paths. The existing checksum and size-bound tests remain in place.
- Hosted Linux/Windows CI and physical Windows update/rollback checks must still be recorded separately; the latter are not replaced by unit tests.

## 17 December website correction — original alpha.1 host-only package set

- Verified the actual public `v0.1.0-alpha.1` release: `FartClock-Setup.exe` (7,966,651 bytes), legacy `FartClock-Finder.zip` (2,688,808 bytes) and `SHA256SUMS.txt` (175 bytes). No standalone `FartClock-Villain.zip` is published in alpha.1.
- Fixed the website loader's incorrect all-or-nothing requirement for alpha.1. The exact prerelease tag now has a narrowly scoped, fail-closed host-only path that validates the official Setup, legacy Finder and checksum URLs; enables the real Victim installer and checksum; and leaves Villain disabled with a clear explanation that the legacy Finder is discovery-only.
- Newer prereleases and stable releases still require the official Victim Setup, standalone Villain ZIP and checksum file together. An incomplete newer release cannot fall back to alpha.1.
- Added actual installer compatibility/size information to the available download's tooltip and accessible label.
- Updated the real-browser website suite to cover alpha.1's true asset layout, the unavailable Villain link, package metadata, later full releases and no-fallback behavior. CI on this commit must pass before this correction is called verified.

## 16 December implementation batch — Villain connection recovery UX

- Added a host-unreachable notice to the standalone Villain UI with checks for the host process, host remote-control setting and same trusted network.
- Added a Retry now button that invokes an immediate authenticated HTTPS heartbeat through the loopback-only Villain service. The recurring process-owned heartbeat continues as before.
- Added one-time toast notifications when an established connection is lost and when it returns; repeated failed heartbeats do not create repeated notifications.
- Added a mutex to prevent an immediate user retry and the background heartbeat from concurrently probing the same HostClient session.

## 16 December implementation batch — first-run welcome panel

- Added a non-modal Overview welcome panel explaining the local host/dashboard, system tray, optional default-off triggers, the Sound Library preview, startup preferences and secure Villain pairing.
- The Sound Library link opens the existing preview flow and explains that preview does not change selection, schedule or completed-playback totals.
- Added a persisted `onboardingCompleted` settings field. The panel can be skipped or completed; either action saves through the normal settings API and persists after restart.
- The panel does not cover or disable the master Disable control, tray access or normal dashboard navigation.

## 16 December implementation batch — per-trigger sound and cooldown controls

- Added a compact, expandable dashboard panel for per-trigger settings across keyboard, mouse and all system/application event IDs.
- Each trigger can inherit the current global WAV or select a sound-library WAV. A previously stored sound that is no longer in the library remains visible as a missing selection instead of silently changing.
- Each trigger can define a cooldown from 0–3600 seconds; 0 means no additional per-trigger cooldown. Core playback still applies the universal master-disable, pause, quiet-hours, single-playback and global rate-limit rules.
- Added the controls to the normal settings load/save flow. Validation remains server-side in the shared configuration layer.

## 16 December implementation batch — selected application start/exit triggers

- Added independent default-off application-start and application-exit event triggers with an explicit .exe basename allow-list and a separate exclusion list.
- Added a Windows Toolhelp process-snapshot monitor that runs every two seconds only while one of the triggers is enabled and the allow-list is non-empty. The first snapshot establishes a baseline; later count transitions emit one event per application name, preventing startup false positives and bursts from multiple copies.
- The monitor keeps only in-memory counts for selected application basenames. It does not inspect window titles, command lines, document names, file paths or application content. Process-listing failures leave the previous baseline intact rather than creating false exit events.
- Added executable-name validation and focused transition/filtering tests. Physical app start/exit, multi-instance and process restart QA remain pending.

## 16 December implementation batch — idle and activity-resumed triggers

- Added a Windows monitor that samples `GetLastInputInfo` and `GetTickCount` once per second only while at least one idle-related trigger is enabled. It stores only the current idle/active state and uses unsigned tick subtraction to handle the Windows counter wrap.
- Added a configurable idle threshold with a 300-second default and a validated range of 30–86400 seconds. Idle and activity-resumed triggers have independent default-off switches.
- Each idle-period entry and each return to active emits at most one event. No actual keystrokes, text, cursor coordinates, window titles or application data are collected.
- Added transition and config validation tests. Physical Windows idle/return, sleep/resume and multi-session QA remain for the later verification phase.

## 16 December implementation batch — Windows session-ending trigger

- The Victim tray window now handles confirmed `WM_ENDSESSION` and forwards a single best-effort session-ending event. A cancelled session-ending message (`wParam == FALSE`) is ignored. The callback never blocks or vetoes Windows shutdown.
- The event uses the typed `sessionEnding` trigger setting, with a separate default-off switch, Overview summary and Activity attribution.
- Added a pure decision helper test for confirmed versus cancelled session endings. Physical logoff/shutdown/restart timing remains in the later Windows QA phase.

## 16 December implementation batch — Windows session lock/unlock

- The Victim's hidden tray window now registers with `WTSRegisterSessionNotification` for the current Windows session and receives `WM_WTSSESSION_CHANGE` messages without a polling loop.
- Session lock and unlock messages are mapped to separate typed event IDs and forwarded through the existing tray event channel into the core event-trigger dispatcher. The registration is released when the tray window shuts down; the Villain tray does not register these Victim triggers.
- Added independent, default-off UI controls, Overview summaries and focused Windows session-code mapping tests. Physical Windows lock/unlock and sleep/resume checks remain outstanding.

## 16 December implementation batch — user sign-in event

- Added an independently configurable user sign-in event. The existing per-user Windows Run launch emits it only when FartClock is started automatically with the `--background` argument; manual launches do not emit a sign-in event.
- The user-sign-in trigger has its own Activity label and disabled-by-default typed configuration. The user can enable it alongside The Grand Entrance to request both sounds.
- Physical Windows sign-in/Fast User Switching checks remain in the later QA phase.

## 16 December implementation batch — authenticated controller heartbeat

- Added a dedicated POST /api/heartbeat endpoint. It is available only after the existing HTTPS middleware validates the paired controller credential; the handler rechecks the trust store when recording the heartbeat so concurrent revocation fails closed.
- Added an in-memory live-session timestamp per trusted controller. Host Devices reports a separate connected value with a 30-second freshness window; heartbeat pings are not persisted or confused with historical last-seen activity.
- Added a Villain-process heartbeat worker that starts with the standalone local controller service, checks immediately after selecting or pairing a host, and retries every 10 seconds. Requests have a four-second timeout and stop when the controller process shuts down.
- Added controller UI states for Connecting, Connected, Reconnecting and Offline, including a local status refresh independent of the browser tab's ability to reach the host. Host Devices rows now show Connected/Offline alongside last-seen information.
- Added focused Go coverage for authenticated/TLS-only heartbeats, expiry to offline, the controller route allow-list and the unpaired status state. Hosted CI and physical two-PC Windows/network QA remain outstanding.

## 16 December implementation batch — opt-in Windows startup trigger

- Added two persisted, default-off settings: enable the Windows-startup sound and separately opt into the same sound on manual application launches.
- The Victim app identifies the existing per-user Windows Run `--background` launch argument and invokes the new core startup-trigger path with an explicit launch type.
- Both launch types reuse the normal locked playback policy: master disable, pause, quiet hours, single-playback protection, manual/input cooldown, hourly limit and selected-sound availability remain in force. Activity distinguishes Windows startup from manual application launch.
- Added focused Go coverage for default-off behaviour, independent manual-launch opt-in, master-disable override and Activity attribution, plus Windows argument-classification tests. Linux CI and Windows package CI were still running at the time this entry was written; physical Windows sign-in verification remains for the later QA phase.

## Overall progress

**Full project score at the last pre-PR-#16 scoring snapshot: 76.88%**

`[███████████████░░░░░]` **76.88% — HISTORICAL FIXED-RUBRIC SCORE**

**Recalculation:** the fixed 40-package denominator, four packages per phase, all ten phase weights and every non-audio package credit are unchanged. In Phase 10, the creator-audio package moved from IN PROGRESS (0.25) to COMPLETE (1.00) after the four actual WAVs were committed, the strict sound-library CI gate passed, and the real creator WAVs passed installer copy/upgrade/uninstall/opt-out smoke checks. This increases Phase 10 by 0.75 package credits, from 2.25 to 3.00. No physical playback credit has been awarded.

### Calculation method — fixed baseline

The denominator is **40 work packages: four in each of the ten assignment phases**. Each package has equal value within its phase. The phase weights below reflect the relative scope and risk in the master assignment and total exactly 100%. The package inventory and weights must remain fixed between reports; add or remove work only with a written reason and a recalculation of the historical baseline.

Package credit:
- **COMPLETE** = 1.00. Implementation and its designated automated verification have evidence.
- **NEEDS TESTING** = 0.50. Implementation is present, but a required verification gate is outstanding.
- **IN PROGRESS** = 0.25. Work has started, but the package is not deliverable yet.
- **NOT STARTED / BLOCKED** = 0.00.

Full project phase completion = the four package credits divided by four. Full project completion = the sum of each phase completion multiplied by its fixed phase weight. The full project score keeps every testing package in the denominator and does not mark deferred tests complete. A separate pre-first-alpha scope metric below excludes testing-only packages by design.

| Assignment phase | Weight | Package credits | Phase progress | Progress bar | Status |
|---|---:|---:|---:|---|---|
| 1. Baseline audit | 8% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | STATIC SOURCE AUDIT COMPLETE; LOCAL BASELINE BUILD BLOCKED |
| 2. Core application/runtime | 17% | 3.50 / 4 | 87.50% | `██████████████████░░` | IMPLEMENTATION & AUTOMATED TESTS COMPLETE; PHYSICAL QA DEFERRED |
| 3. UI and UX | 10% | 2.00 / 4 | 50.00% | `██████████░░░░░░░░░░` | ACCESSIBILITY SOURCE FIXES COMPLETE; VISUAL QA DEFERRED |
| 4. Networking/device management | 12% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | SOURCE CHECKS AND PR INTEGRATION COMPLETE; LIVE NETWORK QA DEFERRED |
| 5. Website | 8% | 3.50 / 4 | 87.50% | `██████████████████░░` | IMPLEMENTED; PAGES APPROVAL CONFIG OUTSTANDING |
| 6. Installer/packaging | 10% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | PACKAGING IMPLEMENTED; PHYSICAL INSTALL QA DEFERRED |
| 7. Security/reliability | 12% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | SOURCE CONTROLS COMPLETE; INDEPENDENT REVIEW DEFERRED |
| 8. Testing/quality gates | 10% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | BROADER TESTING DEFERRED AFTER FIRST PREVIEW |
| 9. Documentation/project hygiene | 5% | 4.00 / 4 | 100.00% | `████████████████████` | COMPLETE |
| 10. Release readiness | 8% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | CREATOR AUDIO AND AUTOMATED PACKAGE CHECKS COMPLETE; FINAL CANDIDATE / OWNER GATES OUTSTANDING |

Weighted calculation:
`(8×75 + 17×87.5 + 10×50 + 12×75 + 8×87.5 + 10×75 + 12×75 + 10×75 + 5×100 + 8×75) ÷ 100 = 76.875% (76.88%).`

### Historical pre-first-alpha progress snapshot — testing-only tasks excluded

**Historical pre-release scope score at that snapshot: 96.67%**
`[███████████████████░]` **96.67% — HISTORICAL FIXED-RUBRIC SCORE**

This was a snapshot of implementation/configuration work before `0.1.0-alpha.1` was published and before PR #16. It is not a current completion percentage and has not been recalculated for the Villain controller, icon resource pipeline or work completed after publication. Physical Windows runtime, rendered UI, two-device networking, installer lifecycle and independent security/Defender checks remain open in the full-project backlog.

Current eligible phase scores, using the original weights and normalising over the 90% of phases in scope: P1 100%, P2 100%, P3 100%, P4 100%, P5 87.5%, P6 100%, P7 100%, P9 100%, P10 75.0%. Phase 10 increased only because the actual creator-audio integration package moved from 0.25 to 1.00; all other package credits are unchanged.

`(8×100 + 17×100 + 10×100 + 12×100 + 8×87.5 + 10×100 + 12×100 + 5×100 + 8×75) ÷ 90 = 96.6667% (96.67%).`

**Historical remainder at the time of that snapshot:** PR #15 was subsequently merged and `0.1.0-alpha.1` was published on 13 December 2026. Those first-preview actions are complete; the repository's external Pages approval configuration and branch ruleset still require owner verification. PR #16 is a separate current development change and is not included in this historical score.

This is a historical pre-release metric, not overall product completion or permission to publish. The 76.88% full-project score above is from the same earlier snapshot and is not a current score after PR #16. Deferred physical QA remains mandatory before stable release; the published alpha.1 remains clearly labelled experimental.

### Implementation and verification tracks

These are diagnostic tracks and are **not added a second time** to the weighted overall score.

| Track | Estimate | Evidence / limitation |
|---|---:|---|
| Source implementation | Not separately rescored | Core scheduler/configuration, Windows integrations, dashboard, networking/discovery, website, installer and release scripts are present. The current source commit checks both the original and triggering workflow actor against the repository owner, confirms the default branch has not moved since dispatch, and pins build/publication to the exact dispatch SHA. Physical listening and runtime QA remain deferred until after the first preview and required before stable. |
| Automated verification | PASS on source commit `09b23d6` | Linux push [49126760622](https://github.com/blobbyofficial/fartclock/actions/runs/49126760622), Windows package push [49126760616](https://github.com/blobbyofficial/fartclock/actions/runs/49126760616), Linux PR [49126767336](https://github.com/blobbyofficial/fartclock/actions/runs/49126767336), and Windows package PR [49126767343](https://github.com/blobbyofficial/fartclock/actions/runs/49126767343) all passed. Owner/rerun identity, stable default-branch SHA, exact candidate/artifact digest, tag target and publish-only Pages checks are enforced. Physical Windows/manual QA remains open. |
| Manual/physical verification | OUTSTANDING | Hosted Windows-runner smoke tests exist. No physical Windows 11 device, second-device network, audio-device, DPI/multi-monitor or clean-machine test was performed in this session. |

## Phase work packages

The following 40 packages are the denominator. Their scope and phase weights are the baseline and must not be silently changed.

### 1. Baseline audit — 8%

- [x] Read the master assignment, current status, README, security policy, development workflow, branch consolidation, readiness checklist, release checklist, repository setup and UI design-system documentation. **COMPLETE**
- [x] Map the complete recursive repository tree, build scripts, CI workflows, application entry points, web source/embedded assets and installer layout. **COMPLETE**
- [x] Complete the static source/security review of the host-only request boundary, Origin/Host checks, trust-store and pairing, updater validation/downloads, WAV upload/parser, discovery packet validation, dashboard HTML insertion points, Windows input/tray/audio lifecycle, and CI/release workflow permissions. No Critical/High source-level issue was confirmed. Fixed the Finder stale-window message path and a tray icon handle leak on startup failure; both fixes passed Linux and native Windows CI. **COMPLETE — STATIC REVIEW**
- [ ] Run local baseline tests/builds and record results from a local checkout. **BLOCKED in this execution environment:** GitHub-hosted CI is available, but the container could not resolve GitHub to clone the source. Do not record local commands as run.

### 2. Core application and runtime — 17%

**IMPLEMENTATION AND AUTOMATED VERIFICATION COMPLETE — PHYSICAL QA DEFERRED**

**Core application status:** implementation and existing automated test coverage are complete for the audited Phase 2 scope. The phase is **87.50%**, not 100%, because the remaining package is physical Windows runtime validation, now explicitly deferred until after the first preview alpha.

- [x] Settings validation, persistence, corrupt-file recovery and legacy interval migration have implementation and Go regression tests. **COMPLETE**
- [x] Scheduler interval handling, quiet hours, pause/disable overrides, cooldowns, non-overlapping playback, long-duration ranges and timer-reset behaviour have implementation and Go regression tests. **COMPLETE**
- [x] Windows audio restoration, tray action routing, input-hook settings/lifecycle, tint lifecycle, duplicate-instance mutex handling and persistent installation identity have source and automated test coverage. **COMPLETE**
- [ ] Physical Windows validation: real playback/mute restoration, tray recovery after Explorer restart, startup/session behaviour, sleep/resume, audio-device removal/change, unexpected shutdown, resource use and sustained operation. **DEFERRED UNTIL AFTER FIRST PREVIEW ALPHA; REQUIRED BEFORE STABLE** (50% full-project package credit; no physical device validation has been performed).

The package boundary remains explicit: package 3 covers implementation plus automated Windows integration tests; package 4 covers physical Windows behaviour. The user has directed that package 4 move to post-preview QA. It remains incomplete in the full-project score.

### 3. UI and UX — 10%

- [x] The dashboard has implemented views and a canonical `web/` source with embedded assets. **COMPLETE**
- [x] Correct dashboard small-text contrast and keep the canonical/embedded stylesheets byte-identical. `--dim` is now `#969184`: 6.01:1 on the page, 5.55:1 on the primary panel and 5.20:1 on the secondary panel; `.panel-mark` uses the same token. **SOURCE IMPLEMENTATION COMPLETE; VERIFICATION DEFERRED** (0.50 package credit in the full-project score; 1.00 in the pre-release implementation-only metric).
- [x] Expose the active dashboard section with `aria-current="page"` and give the sound-preview and sound-delete controls explicit accessible names. Canonical and embedded HTML/JavaScript copies are kept byte-identical. **SOURCE IMPLEMENTATION COMPLETE; RENDERED QA DEFERRED**.
- [x] Add/complete automated dashboard-specific responsive, keyboard and accessibility regression checks. Chromium now exercises every visible dashboard section at 320, 360 and 390 px, checks page overflow and navigation target sizes, keyboard focus/Enter activation, accessible names, reduced-motion behaviour and measured text contrast. **HOSTED CI COMPLETE; tablet, DPI, zoom, orientation and physical assistive-technology QA remain open**
- [ ] Manually verify keyboard navigation, focus, 320/360/390 px layouts, zoom, DPI scaling, window resizing and reduced motion. **DEFERRED UNTIL AFTER FIRST PREVIEW ALPHA**

### 4. Networking and device management — 12%

- [x] Host/Origin/subnet checks, host-only host-management endpoints and HTTP fail-closed controller API restrictions have source and regression tests. Host self-connections through mDNS are admitted only when the peer IP equals the listener's own local IP; other LAN peers remain denied. **SOURCE AND AUTOMATED TESTS MERGED TO `main` in PR #11; LIVE NETWORK QA DEFERRED**
- [x] Controller trust-store, pairing approval/denial, credential validation, revocation and rate-limiting logic have source and automated tests. The published alpha.1 remains host-only; PR #16 adds the secure Villain HTTPS controller on development. **SOURCE AND AUTOMATED TESTS COMPLETE; TWO-PC QA OPEN**
- [x] UDP discovery, mDNS name resolution and Finder discovery-only behaviour have source and unit tests. **COMPLETE**
- [x] Add targeted network failure-injection coverage: a stalled/failed discovery scan does not block the Villain local status endpoint, and an unavailable update feed leaves dashboard state and update status responsive. **GO TESTS AND RACE DETECTOR PASS IN RUNS 49244205176/49244219433**
- [ ] Verify Wi-Fi/Ethernet combinations, multiple hosts, firewall/client isolation, DHCP changes, certificate mismatch, revocation and discovery after reboot on real devices. **DEFERRED UNTIL AFTER FIRST PREVIEW ALPHA; REQUIRED BEFORE STABLE**. The development HTTPS/certificate model is implemented in PR #16; live network validation remains open.

### 5. Website — 8%

- [x] Product, installation, host-only scope, security warnings and release-state content are implemented. **COMPLETE**
- [x] Release loader checks the expected official installer, Villain ZIP and checksum assets and fails closed on incomplete releases. The published alpha.1's legacy Finder asset remains unchanged. **COMPLETE**
- [x] CI validates local links/assets, CSP and release state, and runs the website browser test. **COMPLETE**
- [ ] Confirm GitHub Pages environment required-reviewer protection and inspect the deployed site at desktop/mobile widths after owner-approved deployment. **OWNER CONFIGURATION / VERIFICATION OUTSTANDING** — no deployment was triggered.

### 6. Installer and packaging — 10%

- [x] Inno Setup per-user host installer, startup registration, shortcuts, upgrade handling and preservation of user settings/sounds are implemented. **COMPLETE**
- [x] The legacy Finder package was used for the alpha.1 release. PR #16 replaces it on development with a separate Villain ZIP containing its own executable, icon and matching `VERSION.txt`; Windows CI validates package contents and hashes. **DEVELOPMENT PACKAGE COMPLETE; PHYSICAL QA OPEN**
- [x] Windows CI builds Setup.exe and the separate Villain ZIP, and smoke-tests fresh install, upgrade, legacy cleanup and uninstall/data preservation. The alpha.1 legacy Finder asset remains historical. **COMPLETE on hosted runner; physical QA open**
- [ ] Verify clean standard-user Windows 11 install, update, interrupted upgrade/rollback, uninstall and preservation on physical machines. **DEFERRED UNTIL AFTER FIRST PREVIEW ALPHA; REQUIRED BEFORE STABLE**

### 7. Security and reliability — 12%

- [x] Host-only HTTP restrictions, loopback and verified host-interface self-connection boundaries for host-management APIs, request validation and relevant regression tests are implemented. **MERGED TO `main` in PR #11; post-merge CI passed**
- [x] Updater validates channels/versions/URLs, limits download size, constrains redirects and verifies SHA-256 before installer launch; Go tests cover these boundaries. **COMPLETE**
- [x] CI/release workflows include restrictive job permissions, pinned actions and manual release/deployment gates, with static checks. **COMPLETE**
- [ ] Complete the independent security review and Windows Defender/SmartScreen checks. **DEFERRED UNTIL AFTER FIRST PREVIEW ALPHA; REQUIRED BEFORE STABLE**. Release binaries remain unsigned. The development branch implements certificate-pinned HTTPS transport; independent review and real two-PC certificate/network validation remain open.

### 8. Testing and quality gates — 10%

- [x] Go unit tests and static analysis run in main/PR CI. **COMPLETE**
- [x] Node release-manifest/site-loader checks and the website Chromium browser test run in CI. **COMPLETE**
- [x] Windows x64 build, Windows-aware vet, Inno Setup build, package validation and installer smoke test pass in the Windows workflow. **COMPLETE**
- [x] Add targeted failure-injection regression tests for unavailable discovery and update-feed services; Linux CI runs the Go race detector and the browser suite covers the new dashboard workflows. **HOSTED CI PASSING**
- [ ] Add broader stress/load testing and complete physical Windows/manual QA. **OUTSTANDING; REQUIRED BEFORE STABLE**.

### 9. Documentation and project hygiene — 5%

- [x] README, SECURITY.md and the single-developer workflow describe the host-only alpha boundary and current development limitations. **COMPLETE**
- [x] Reviewed the readiness/release checklists and branch consolidation record; `main` remains the default/release-integration branch and `development` is the active working branch. The previous developer workstreams remain retired. **COMPLETE**
- [x] Establish this single authoritative progress tracker with fixed task inventory, weights, calculation and evidence log. **COMPLETE**
- [x] Finish the cross-document consistency and end-user troubleshooting review. README, SECURITY, setup, branch, readiness, release and status documents now agree on host-only alpha scope, the sound importer, the default-on/deselectable installer component, per-user sound path, CI evidence and outstanding owner gates. README now includes end-user sound-library troubleshooting. **COMPLETE**

### 10. Release readiness — 8%

- [x] Release and Pages workflows are manual-dispatch only; the owner-only release workflow now separates read-only candidate preparation from second-stage publication and requires the exact reviewed candidate run ID plus `PUBLISH`. Candidate provenance, package hashes, manifest and release notes are rechecked before publication. Linux and Windows CI passed on `7013deb7`; artifact SHA mismatch is a hard failure and the full sound importer/component suites are part of candidate preparation. **IMPLEMENTED AND CI-VERIFIED ON DEVELOPMENT; MAIN INTEGRATION AND EXTERNAL PAGES APPROVAL REMAIN**
- [x] Release manifest generation, version/channel validation and package/checksum integrity checks exist and run in CI. **COMPLETE**
- [x] Reuse the approved website icon as the canonical application icon. Host and Villain tray windows, installer, shortcuts and website favicon use the ICO artwork; website/server/controller SVGs embed its exact 256px PNG frame. The Windows build embeds native PE icon resources in both EXEs, extracts them and compares the artwork with the canonical ICO. **SOURCE AND HOSTED CI COMPLETE; physical DPI/rendering QA remains open**
- [x] Import all four normalized creator WAVs into `assets/sound-library/` and synchronize `assets/default.wav` plus `internal/builtins/default.wav` to Fart 1. Asset commit [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a) contains exactly the six validated WAVs. Windows CI runs `check-assets.ps1 -RequireSoundLibrary`; the actual creator WAVs were packaged and exercised by the installer lifecycle smoke test, including per-user copy/byte parity, edited/user-added preservation on upgrade, uninstall preservation and component opt-out. Linux CI and Windows package CI both passed on [d94c698](https://github.com/blobbyofficial/fartclock/commit/d94c698a985f7caa6b20df4fb3fd7c40c4232ed6). Physical listening/device QA remains deferred until after the first preview and required before stable. **AUTOMATED AUDIO INTEGRATION COMPLETE; PHYSICAL QA DEFERRED**.
- [ ] Review PR #16 and decide whether to merge its standalone Villain controller to `main`; no merge was performed in this session. Verify the `main` branch ruleset and `github-pages` environment policy, then owner-review any future versioned alpha.2 candidate before publication. **OPEN — PR #16 UNMERGED; NO ALPHA.2 CANDIDATE, RELEASE OR DEPLOYMENT IS APPROVED**. Two-PC/device QA remains required before stable.

## Integrated development change

### PR #11 — host-only application and preview-release hardening

**Branch:** `fix/host-only-dashboard-access`  
**PR:** https://github.com/blobbyofficial/fartclock/pull/11  
**Outcome:** merged into default branch `main` on 12 December 2026 as commit `208695add50c1634fea345f9d5d600559daadc1c`, with PR head `7d1e7252cf9d622d22b2c7d777c5e4c145280cab`. The `development` branch was created from this exact merge commit and is now the active working branch. PR-head and post-merge Linux/Windows workflows passed.

Finding: the original HTTP host-only guard treated every non-loopback peer as remote. That also blocked the tray's own `http://fartclock-<id>.local:<port>` URL when mDNS resolved it to the host's LAN interface address. The correction permits that request only when the TCP peer IP equals the accepted socket's actual local interface IP and Host matches the configured mDNS name or that same interface IP. Other LAN peers and forged Host headers remain rejected; this is a host self-connection exception, not remote access.

Changes on the feature branch:
- `internal/server/auth.go`: allow localhost/loopback HTTP requests or verified host self-connections through the configured mDNS/interface address; the latter requires exact peer-IP/local-socket-IP equality and an allowed Host. Other LAN peers remain blocked.
- `internal/server/auth_test.go`: add regressions for dashboard/assets/API access through host-local mDNS and direct interface addresses, while rejecting different LAN peers, missing local socket metadata and forged/unrecognised Host headers.
- `internal/core/core.go`: revalidate keyboard/mouse trigger enablement, key/button, foreground allow-list and exclusion rules under the same manager mutex used to reserve playback. This closes the stale-event window between input eligibility and playback.
- `internal/core/core.go`: reject non-WAV filenames in `PreviewSound`, matching the sound-library contract.
- `cmd/fartclock/main_windows.go`: validate persisted installation IDs as exactly 24 hexadecimal characters before reusing them; regenerate malformed/truncated IDs.
- `internal/core/core_test.go`: cover rejection of non-WAV previews.
- `internal/platform/windows/instance_windows_test.go`: exercise single-instance mutex acquire, duplicate rejection, release and reacquisition on Windows.
- `cmd/fartclock/main_windows_test.go`: verify installation ID persistence and malformed-ID recovery.
- `.github/workflows/ci.yml`: add `go test -race ./...`.
- `.github/workflows/release.yml`: split publication validation into an always-running, read-only `preflight` job; it explicitly fails on invalid branch/version/channel/acknowledgement/Pages conditions. The content-write release job runs only after preflight succeeds, so invalid inputs cannot make the publishing job silently skip as the only workflow job. The one-time `ALPHA-TESTING-DEFERRED` exception is preview-only, checked against the fully paginated release history (drafts ignored), and disabled after any release is published; stable and subsequent releases require `WINDOWS-TESTED`.
- `scripts/check-release-workflow.mjs`: require the preflight dependency, read-only preflight permissions and a single content-write publishing job.
- `internal/update/update.go`: accept manifest redirects only to the exact stable/preview feed paths on HTTPS `blobbyofficial.github.io`, reject alternate ports, user-info, queries, fragments and other paths; enforce stable-version/stable-channel and prerelease-version/preview-channel pairing both when checking a feed and immediately before installer download.
- `internal/update/update_test.go`: add regression cases for untrusted manifest redirects and stable/preview version-channel mismatches, including rejection before any installer request.
- `internal/config/config.go`: cap settings-file reads at 1 MiB with a limited reader; oversized files follow the existing corrupt-file preservation and backup-recovery path.
- `internal/config/config_test.go`: verify an oversized primary settings file is preserved and valid backup settings are recovered.
- `cmd/fartclock/main_windows.go`: cancel the input hooks and wait for the event consumer to close before the core manager is shut down.
- `internal/platform/windows/input_windows.go`: join the hook cancellation watcher before the hook worker exits; add a Windows regression test that verifies the event stream closes after context cancellation.
- `web/dashboard.js`, `web/index.html` and the embedded copies: label the current navigation section using `aria-current` and provide explicit accessible names for preview/delete sound actions.
- `SECURITY.md` and `README.md`: document the stricter updater redirect, channel/version and installer verification rules.
- `web/dashboard.css` and `internal/server/web/assets/dashboard.css`: correct the shared dashboard text contrast token and preserve byte-identical canonical/embedded CSS.
- `docs/site.js`, `docs/index.html` and website regression checks: visibly disclose experimental preview status and outstanding physical QA until stable.
- `web/dashboard.js` and `internal/server/web/assets/dashboard.js`: disable Play while an audio request is pending or a sound is active; show “Starting” and “Playing” states, poll state only while needed, reject duplicate UI dispatches, and report accepted playback versus rejected requests accurately.
- `web/index.html` and the embedded dashboard HTML: expose the playback state through an accessible live region and label the Play control as it changes state.
- `internal/server/server_test.go`: add `TestCommandRejectsRapidPlayRequestsWhilePlaybackIsActive`, verifying a second API request returns the busy error without restarting the sound or incrementing the completed-play count.
- `scripts/website-browser/dashboard-test.mjs` and `.github/workflows/ci.yml`: add a Chromium test of the real dashboard startup/navigation flow, in-progress button state, duplicate click rejection and re-enabling after playback ends.
- `README.md` and `docs/PROJECT-READINESS-CHECKLIST.md`: document the single-playback policy and skipped-scheduler-tick policy; record BUG-001/002/003 as source+automated-test complete while keeping physical Windows verification open.
- Merge current `main` into PR #11 without overwriting its changes; retain the redesigned minimal “victim or villain?” landing page, reference typography, character hover weighting, responsive layout and reduced-motion support. Add a visible, screen-reader-announced preview QA notice that appears only while a preview is unvalidated and clears once a stable release exists. Extend browser coverage for preview/incomplete/stable states and mobile notice/footer separation.
- Merge the next 12 current-main commits, preserving the latest cache-busted site assets, 1648×928 reference geometry, all-visible-text character hover, keyboard-inert unavailable downloads and hidden release metadata. Keep the preview QA notice, add it to the hidden/inert page contract, and test that it does not overlap the footer across responsive sizes.
- Update the master assignment, release checklist, readiness checklist, repository setup, README and UI design-system guidance to preserve the owner-approved testing sequence.


**Latest hosted verification on head `855c142`:**
- Linux CI — [run 48954322468](https://github.com/blobbyofficial/fartclock/actions/runs/48954322468): **passed**. Includes release-gate validation, website and Chromium checks, updater manifest tests, `go test ./...`, `go vet ./...`, `go test -race ./...`, Windows x64 cross-builds and Windows-target vet. This head includes the 1 MiB config-read limit and backup-recovery regression, strict updater feed redirects and version/channel enforcement, orderly input-hook shutdown and dashboard accessible names/current-section state.
- Windows package workflow — [run 48954322428](https://github.com/blobbyofficial/fartclock/actions/runs/48954322428): **passed**. Includes dashboard canonical/embedded asset parity, Windows regression tests (including hook cancellation), Windows-aware vet, host/Finder builds, Inno Setup, package/checksum validation and install/upgrade/uninstall smoke checks.


**Latest hosted verification on head `8e730b1`:**
- Linux CI — [run 48958829000](https://github.com/blobbyofficial/fartclock/actions/runs/48958829000): **passed**. Includes current-main static website/CSP/reference checks, release gate, Node release-loader tests, both Chromium suites (public-site layout/hover/preview/inert-download states and dashboard playback lifecycle), updater manifest tests, `go test ./...`, `go vet ./...`, `go test -race ./...`, Windows x64 cross-builds and Windows-target vet.
- Windows package workflow — [run 48958829020](https://github.com/blobbyofficial/fartclock/actions/runs/48958829020): **passed**. Includes dashboard canonical/embedded asset parity, Windows Go tests/vet (including the API rapid-play regression), host/Finder builds, Inno Setup compilation, Setup validation, fresh-install/legacy-cleanup/uninstall smoke test and package/checksum generation.
- Current branch contains main head `d1bc8e8` as a merge parent and is 0 commits behind `main`.

**Earlier core-runtime verification on head `da4bd8e`:**
- Linux CI run [48950119456](https://github.com/blobbyofficial/fartclock/actions/runs/48950119456): **passed**. This includes website/manifest checks, release-workflow checks, Node and Chromium tests, `go test ./...`, `go vet ./...`, the new `go test -race ./...` step, Windows x64 cross-builds and Windows-target `go vet -unsafeptr=false ./...`.
- Windows package run [48950119477](https://github.com/blobbyofficial/fartclock/actions/runs/48950119477): **passed**. This includes dashboard asset parity, Go tests (including the new mutex and installation-ID tests), Windows-aware vet, native host/Finder builds, Inno Setup compilation, package/checksum validation and installer lifecycle smoke test.
- The first PR attempt at `cf09293` failed because the website checker still required superseded security wording. The assertion was corrected; subsequent CI passed.
- Local Go tests/builds were not run because a local checkout could not be obtained in this environment.
- This verification note predates PR #11's integration. PR #11 was subsequently merged to `main` as `208695a`; post-merge Linux and Windows workflows passed (runs 49006400295 and 49006400275). No application release or Pages deployment was triggered during this task. Physical Windows audio/session/network checks remain outstanding by owner direction and are not recorded as passed.

## Five highest-priority outstanding tasks

| Priority | Task | Expected outcome | Verification | Status |
|---:|---|---|---|---|
| 1 | Review PR #16 for integration | Review the Villain controller, dedicated HTTPS transport, native icon-resource pipeline and the exact passing CI head before deciding whether to merge it into `main`. | Owner review of PR [#16](https://github.com/blobbyofficial/fartclock/pull/16), commit `cf0030f`, and all four Linux/Windows push/PR checks. | OPEN — PR #16 UNMERGED; NO MERGE PERFORMED |
| 2 | Verify GitHub Pages approval protection | Confirm the `github-pages` environment requires owner review (and prevents self-review where available) before any deployment. | Repository environment configuration inspection; no deploy needed to verify setting. | OWNER CONFIGURATION OUTSTANDING |
| 3 | Verify repository protections | Configure a pull-request/check-required branch ruleset for `main` and verify the `github-pages` environment's required-reviewer policy. | Owner configuration review; no release or deployment needed. | OWNER CONFIGURATION OUTSTANDING |
| 4 | Finish cross-document and end-user troubleshooting review | Reconcile README, SECURITY, setup, branch, readiness, release and status language; add end-user sound-library troubleshooting; keep CI/owner-gate claims current. | Static consistency review and docs CI. | COMPLETE |
| 5 | Complete post-preview physical validation | Test Windows audio/tray/session, clean-machine install/update/uninstall, second-device discovery and Defender/SmartScreen. | Physical Windows 11 and second-device evidence; all required before stable. | DEFERRED UNTIL AFTER FIRST PREVIEW ALPHA |

## Completed work and current work

**Completed in this session**
- Added a release-preflight identity check: only the authenticated GitHub Actions dispatcher whose login matches the repository owner's login can proceed to release publication; a typed `PUBLISH` value from another writer is insufficient. Added a static regression assertion in `scripts/check-release-workflow.mjs`.
- Linux CI [49116458567](https://github.com/blobbyofficial/fartclock/actions/runs/49116458567) and Windows package CI [49116458556](https://github.com/blobbyofficial/fartclock/actions/runs/49116458556) both passed on `909da0f`. The Windows artifact was downloaded and independently checked for package layout, Finder ZIP contents and exact SHA-256 checksum parity. This is still a development artifact, not a public release.

- Merged PR #11 into `main` as `208695a` after confirming the current PR head was unchanged, mergeability was true, latest review had no major findings and PR-head Linux/Windows CI passed.
- Merged PR #13 as squash commit `120132a`; its updated development head passed Linux and Windows PR checks and its main-branch post-merge Linux/Windows checks passed.
- Created the previously missing `development` branch from the exact PR #11 merge commit; verified both post-merge Linux CI and Windows package workflows passed at that commit.
- Read the two master documents and the required project/security/workflow/readiness/release/design documentation.
- Inspected the full 107-file repository tree and major application, server/authentication, discovery, dashboard, website, installer, update and workflow surfaces.
- Fixed the HTTP dashboard HTML/static asset exposure on the feature branch and corrected the related security wording and website assertion.
- Hardened core input handling so a queued keyboard/mouse event is revalidated under the playback-reservation lock after settings changes.
- Made host shutdown wait for the input consumer and hook cancellation watcher, preventing the event channel and core manager from being torn down out of order.
- Restricted updater manifest redirects to canonical feeds and enforced SemVer/channel consistency at feed validation and download time.
- Bounded settings-file reads to 1 MiB while preserving corrupt-file backup recovery.
- Made release preflight failures explicit and require preflight success before the content-write publishing job.
- Improved dashboard semantics for active navigation and icon-only sound actions.
- Preserved the latest minimal reference-style homepage from `main` while adding a visible experimental-preview/physical-QA notice and dynamic screen-reader link labels.
- Restricted sound preview requests to WAV files.
- Validated persisted installation IDs and regenerate malformed/truncated values.
- Added regression tests for the preview extension check, single-instance mutex lifecycle and installation-ID persistence/recovery.
- Added `go test -race ./...` to Linux CI.
- Passed Linux CI and Windows package workflows on merged-homepage head `b636348`; those runs include preview-disclosure browser checks, updater/release checks, Go tests and race detector, Windows tests, native builds and installer smoke tests.
- Fixed dashboard small-text contrast and updated design-system measurements; canonical and embedded dashboard CSS remain byte-identical.
- Added a preview-only testing deferral acknowledgement, restricted to the repository's first published release; the workflow paginates all releases and ignores drafts, while stable and later releases still require `WINDOWS-TESTED`.
- Updated site release-state logic and regression coverage so previews stay labelled experimental while physical QA is outstanding.
- Updated the master assignment, release/readiness/setup checklists, README and UI design system to record the owner-approved sequence.
- Prepared a separate pre-first-alpha progress metric without marking deferred testing packages complete.
- Fixed dashboard repeated-Play UX (BUG-001/003): the UI disables the control while starting/playing, distinguishes a request accepted by the host from a rejected request, avoids duplicate requests and refreshes only while playback is active. Core, API and Chromium regression coverage are in place.
- Confirmed and documented BUG-002 scheduler policy: scheduled ticks during active playback are skipped, never queued or overlapped; one blocked event is retained per active playback, then the scheduler re-arms using the current interval after completion. The test covers 32 skipped ticks, one event, interval changes and resumption.
- Preserved current `main`'s latest reference layout/inert-download/accessibility work while keeping the experimental preview QA notice and its release-state regression coverage.
- Passed complete Linux CI and Windows package workflows on PR head `8f7b13d` (runs [48967764392](https://github.com/blobbyofficial/fartclock/actions/runs/48967764392) and [48967764434](https://github.com/blobbyofficial/fartclock/actions/runs/48967764434)).
- Fixed the dashboard Play control markup/JavaScript contract so the playback label exists, made toast notifications resilient to a missing/detached live-region node, and strengthened initialisation/static regression checks.
- Fixed narrow-screen dashboard overflow by constraining the mobile sidebar/nav grid sizing while preserving internal horizontal navigation scrolling; retained 320px long-message and long-filename browser checks.
- Kept canonical dashboard source files and embedded runtime assets byte-identical after the UI fixes; the asset-parity workflow passes.
- Added a channel-specific release-note generator to the manual publication workflow. The first preview notes clearly state "EXPERIMENTAL PREVIEW — NOT A VALIDATED STABLE RELEASE", explain host-only scope and disclose physical Windows/audio/tray/session/second-device/installer QA still outstanding; later previews and stable releases use separate copy.
- Added five regression tests for initial-preview disclosure, later-preview wording, stable wording, invalid version/acknowledgement combinations and CLI file generation. Wired them into Linux CI, Windows package validation, Pages validation and the release preflight; all passed on PR head `b586933`.

**Currently in progress**
- Static security/source audit complete for the critical host-only, auth/trust-store, updater, WAV upload, discovery, dashboard rendering, Windows lifecycle and release-workflow paths. Broader cross-module reliability/troubleshooting review remains, but is no longer the first-alpha critical-path blocker.
- Physical Windows runtime validation: audio devices, tray/Explorer recovery, input hooks, tint, sleep/resume and sustained operation — **deferred until after first preview; required before stable**.
- Rendered dashboard accessibility, DPI and responsive review — **deferred until after first preview; required before stable**.
 - Complete pre-release implementation/configuration, verify GitHub Pages required-reviewer protection (and self-review prevention where available), prepare/review the exact preview candidate and obtain explicit owner publication approval. The creator sound library is now committed and its actual files passed the strict Windows asset gate and real-file installer lifecycle smoke test. Physical listening/audio-device, tray/session, clean-machine and second-device QA remain post-preview tasks under the owner-approved sequence; they are mandatory before stable.

## Verification log

| Date | Commit / ref | Command or procedure | Environment | Result |
|---|---|---|---|---|
| 2026-12-12 | PR #13 `0f8cd8e` | Linux CI: website/Chromium, updater, Go tests, vet, race detector, Windows x64 build and vet | GitHub-hosted Ubuntu runner | PASS — run [49011537152](https://github.com/blobbyofficial/fartclock/actions/runs/49011537152) |
| 2026-12-12 | PR #13 `0f8cd8e` | Windows Go tests/vet, asset parity, host/Finder builds, installer smoke tests and packages/checksums | GitHub-hosted Windows runner | PASS — run [49011537055](https://github.com/blobbyofficial/fartclock/actions/runs/49011537055) |
| 2026-12-12 | `main` `120132a` | Post-merge Linux CI after PR #13 squash merge | GitHub-hosted Ubuntu runner | PASS — run [49011760371](https://github.com/blobbyofficial/fartclock/actions/runs/49011760371) |
| 2026-12-12 | `main` `120132a` | Post-merge Windows package validation after PR #13 squash merge | GitHub-hosted Windows runner | PASS — run [49011760372](https://github.com/blobbyofficial/fartclock/actions/runs/49011760372) |
| 2026-12-12 | `main` / `development` `208695a` | Post-merge Linux CI, including website/security/release checks, Chromium suites, Go tests, vet, race detector and Windows cross-build/vet | GitHub-hosted Ubuntu runner | PASS — run [49006400295](https://github.com/blobbyofficial/fartclock/actions/runs/49006400295) |
| 2026-12-12 | `main` / `development` `208695a` | Post-merge Windows Go tests/vet, asset parity, native host/Finder builds, Inno Setup, installer smoke tests and package/checksum validation | GitHub-hosted Windows runner | PASS — run [49006400275](https://github.com/blobbyofficial/fartclock/actions/runs/49006400275) |
| 2026-12-12 | main `2cb6367` | Main CI workflow: website/release checks, Node/Chromium tests, `go test ./...`, `go vet ./...`, Windows x64 build and Windows-target vet | GitHub-hosted Ubuntu runner | PASS — run [48947978329](https://github.com/blobbyofficial/fartclock/actions/runs/48947978329) |
| 2026-12-12 | PR #11 `cf09293` | PR CI | GitHub-hosted Ubuntu runner | FAIL at website copy assertion before Go tests; corrected in `822e2e9` |
| 2026-12-12 | PR #11 `822e2e9` | CI including `go test ./...`, both vet paths, website/Chromium checks and cross-build | GitHub-hosted Ubuntu runner | PASS — run [48948424054](https://github.com/blobbyofficial/fartclock/actions/runs/48948424054) |
| 2026-12-12 | PR #11 `822e2e9` | Earlier CI and Windows package pass before core runtime hardening | GitHub-hosted Ubuntu and Windows runners | PASS — runs [48948424054](https://github.com/blobbyofficial/fartclock/actions/runs/48948424054) and [48948423997](https://github.com/blobbyofficial/fartclock/actions/runs/48948423997) |
| 2026-12-12 | PR #11 `da4bd8e` | Website/Node/Chromium tests, `go test ./...`, `go vet ./...`, `go test -race ./...`, Windows x64 cross-build and Windows-target vet | GitHub-hosted Ubuntu runner | PASS — run [48950119456](https://github.com/blobbyofficial/fartclock/actions/runs/48950119456) |
| 2026-12-12 | PR #11 `da4bd8e` | Dashboard asset parity, Go tests including Windows mutex/installation-ID tests, Windows vet, host/Finder builds, Inno Setup, package/checksum validation and installer lifecycle smoke test | GitHub-hosted Windows runner | PASS — run [48950119477](https://github.com/blobbyofficial/fartclock/actions/runs/48950119477) |
| 2026-12-12 | PR #11 `5917d0c` | Website/link/CSP checks, release-gate static checks including full-history guard, Node/Chromium site tests, updater manifest tests, `go test ./...`, `go vet ./...`, `go test -race ./...`, Windows x64 compile and vet | GitHub-hosted Ubuntu runner | PASS — run [48952750408](https://github.com/blobbyofficial/fartclock/actions/runs/48952750408) |
| 2026-12-12 | PR #11 `5917d0c` | Website/release checks, dashboard asset parity, Windows Go tests and vet, host/Finder builds, Inno Setup compilation, package/checksum validation and install/uninstall smoke test | GitHub-hosted Windows runner | PASS — run [48952750330](https://github.com/blobbyofficial/fartclock/actions/runs/48952750330) |
| 2026-12-12 | PR #11 `d99ff64` | Strict updater redirect policy, version/channel checks, settings-size recovery, website/browser/updater tests, `go test ./...`, `go vet ./...`, `go test -race ./...` and Windows compile/vet | GitHub-hosted Ubuntu runner | PASS — run [48953993453](https://github.com/blobbyofficial/fartclock/actions/runs/48953993453) |
| 2026-12-12 | PR #11 `d99ff64` | Windows tests and vet, dashboard asset parity, host/Finder build, Inno Setup, package/checksum generation and installer smoke test | GitHub-hosted Windows runner | PASS — run [48953993476](https://github.com/blobbyofficial/fartclock/actions/runs/48953993476) |
| 2026-12-12 | PR #11 `e99b758` | Dashboard source/embedded parity, accessible active-section and sound-action labels; website, updater, Go, race and Windows cross-build checks | GitHub-hosted Ubuntu runner | PASS — run [48954179231](https://github.com/blobbyofficial/fartclock/actions/runs/48954179231) |
| 2026-12-12 | PR #11 `e99b758` | Dashboard asset parity, Windows Go tests/vet, native host/Finder builds, Inno Setup and installer smoke test | GitHub-hosted Windows runner | PASS — run [48954179225](https://github.com/blobbyofficial/fartclock/actions/runs/48954179225) |
| 2026-12-12 | PR #11 `9e519df` | Input-hook shutdown worker/cancellation join and Windows regression test; website/browser/updater tests, Go unit/vet/race, Windows cross-build/vet | GitHub-hosted Ubuntu runner | PASS — run [48954294915](https://github.com/blobbyofficial/fartclock/actions/runs/48954294915) |
| 2026-12-12 | PR #11 `9e519df` | Windows input lifecycle test, full Windows tests/vet, native host/Finder build and installer smoke test | GitHub-hosted Windows runner | PASS — run [48954294991](https://github.com/blobbyofficial/fartclock/actions/runs/48954294991) |
| 2026-12-12 | PR #11 `855c142` | Final README/SECURITY copy consistency plus website, release-gate, Node/Chromium, updater, Go/race, Windows cross-build and vet checks | GitHub-hosted Ubuntu runner | PASS — run [48954322468](https://github.com/blobbyofficial/fartclock/actions/runs/48954322468) |
| 2026-12-12 | PR #11 `855c142` | README/SECURITY copy consistency, Windows tests/vet, dashboard asset parity, native builds, Inno Setup, package/checksum and installer smoke checks | GitHub-hosted Windows runner | PASS — run [48954322428](https://github.com/blobbyofficial/fartclock/actions/runs/48954322428) |
| 2026-12-12 | PR #11 `b636348` | Merged main landing page and visible preview QA notice; static website/release checks, Node release-loader tests, Chromium layout/hover/preview/mobile disclosure tests, updater tests, Go tests/vet/race detector, Windows cross-build and vet | GitHub-hosted Ubuntu runner | PASS — run [48955918590](https://github.com/blobbyofficial/fartclock/actions/runs/48955918590) |
| 2026-12-12 | PR #11 `b636348` | Merged landing-page parity, Windows Go tests/vet, native host/Finder builds, Inno Setup, package/checksum generation and install/upgrade/uninstall smoke test | GitHub-hosted Windows runner | PASS — run [48955918513](https://github.com/blobbyofficial/fartclock/actions/runs/48955918513) |
| 2026-12-12 | PR #11 `8e730b1` | Latest main/reference-site merge, inert downloads, preview QA states, dashboard Play controls, API/browser regression tests, updater/release checks, Go tests/vet/race, Windows cross-build/vet | GitHub-hosted Ubuntu runner | PASS — run [48958829000](https://github.com/blobbyofficial/fartclock/actions/runs/48958829000) |
| 2026-12-12 | PR #11 `8e730b1` | Dashboard/website asset parity, Windows Go tests/vet, host/Finder builds, Inno Setup, installer validation, install/upgrade/uninstall smoke tests and package/checksum generation | GitHub-hosted Windows runner | PASS — run [48958829020](https://github.com/blobbyofficial/fartclock/actions/runs/48958829020) |
| 2026-12-12 | PR #11 `b586933` | Release-note generator/tests, release workflow gates, public-site and dashboard Chromium tests, updater tests, Go unit/vet/race, Windows cross-build and Windows-target vet | GitHub-hosted Ubuntu runner | PASS — run [48980973524](https://github.com/blobbyofficial/fartclock/actions/runs/48980973524) |
| 2026-12-12 | PR #11 `b586933` | Release-note tests, dashboard asset parity, Windows tests/vet, host/Finder builds, Inno Setup, package/checksum validation and installer lifecycle smoke test | GitHub-hosted Windows runner | PASS — run [48980973534](https://github.com/blobbyofficial/fartclock/actions/runs/48980973534) |
| 2026-12-12 | PR #11 `e844f3d` | Website SVG/ICO parity, release-note and website browser checks, updater tests, Go unit/vet/race, Windows cross-build and Windows-target vet | GitHub-hosted Ubuntu runner | PASS — run [48987129084](https://github.com/blobbyofficial/fartclock/actions/runs/48987129084) |
| 2026-12-12 | PR #11 `e844f3d` | Expanded ICO/SVG/favicon and dashboard asset parity, Windows Go tests/vet, host/Finder builds, Inno Setup, installer validation/smoke tests and package/checksum generation | GitHub-hosted Windows runner | PASS — run [48987129097](https://github.com/blobbyofficial/fartclock/actions/runs/48987129097) |
| 2026-12-12 | PR #11 branch | `go test ./...`, build commands locally | Current execution environment | NOT RUN — GitHub DNS/network access prevented obtaining a local checkout |
| 2026-12-12 | PR #11 branch | Physical tray/audio/network/clean-machine checks | Physical Windows 11 hardware | NOT RUN in this session |


| 2026-12-13 | `32e91a7` | Linux CI: website/Chromium, release gates, Go tests, vet, race detector and Windows cross-build/vet | GitHub-hosted Ubuntu runner | PASS — run [49079605261](https://github.com/blobbyofficial/fartclock/actions/runs/49079605261) |
| 2026-12-13 | `32e91a7` | Windows package CI: importer tests, asset parity, native builds, Inno Setup, installer validation, fresh-install/upgrade/uninstall smoke test and package/checksum generation | GitHub-hosted Windows runner | PASS — run [49079605345](https://github.com/blobbyofficial/fartclock/actions/runs/49079605345). Creator WAVs are not yet in Git, so the sound-specific file-copy/opt-out branch was not executed. |


| 2026-12-13 | `96c8a36` | Sound handoff negative regression: tampered but structurally valid WAV must fail its SHA-256 manifest before any output path is written; website/browser, Go tests, vet, race detector and Windows cross-build/vet | GitHub-hosted Ubuntu runner | PASS — run [49080977468](https://github.com/blobbyofficial/fartclock/actions/runs/49080977468) |
| 2026-12-13 | `96c8a36` | Synthetic handoff importer tests, asset parity, Go tests/vet, host/Finder native builds, Inno Setup, installer validation, baseline installer smoke, release package/checksum generation | GitHub-hosted Windows runner | PASS — run [49080977465](https://github.com/blobbyofficial/fartclock/actions/runs/49080977465). Sound-specific per-user copy/opt-out path remains unexecuted because creator WAVs are absent from Git. |


| 2026-12-13 | `a9fd755` | Linux CI: website/Chromium, updater/release tests, Go tests/vet, race detector, Windows x64 cross-build and target vet | GitHub-hosted Ubuntu runner | PASS — run [49081770089](https://github.com/blobbyofficial/fartclock/actions/runs/49081770089) |
| 2026-12-13 | `a9fd755` | Importer regression tests; native host/Finder builds; Inno Setup; installer validation; synthetic-PCM install/upgrade/uninstall/opt-out component test; normal packages and checksums | GitHub-hosted Windows runner | PASS — run [49081770073](https://github.com/blobbyofficial/fartclock/actions/runs/49081770073). The log confirms the synthetic fixture smoke sequence passed and fixtures were removed before the standard package was built. |
| 2026-12-13 | `540957b` | Linux CI: website/release validation, both Chromium suites, updater/release tests, Go tests/vet/race, Windows x64 cross-build and target static analysis | GitHub-hosted Ubuntu runner | PASS — run [49103291472](https://github.com/blobbyofficial/fartclock/actions/runs/49103291472) |
| 2026-12-13 | `540957b` | Windows CI: bundled-asset validation, importer regression, native builds, Inno Setup, synthetic-PCM installer component lifecycle, baseline installer smoke, release packages and checksums | GitHub-hosted Windows runner | PASS — run [49103291448](https://github.com/blobbyofficial/fartclock/actions/runs/49103291448). The synthetic fixtures exercise the installer component but are not the creator WAVs. |
| 2026-12-13 | `2d3ba951` | Import the four creator-supplied WAVs and synchronize both Fart 1 default copies; commit only six validated WAV files | Development branch push | PASS — [asset commit](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a); branch head verified. Linux [49112414845](https://github.com/blobbyofficial/fartclock/actions/runs/49112414845) and Windows [49112414828](https://github.com/blobbyofficial/fartclock/actions/runs/49112414828) both passed. The Windows installer lifecycle smoke used the actual creator WAVs. |
| 2026-12-13 | `d94c698` | Enforce required creator sound library in normal Windows CI; update release-workflow guard; strict PCM/default-parity gate, real-WAV installer lifecycle, package/checksum and unpublished preview-manifest validation | GitHub-hosted Windows runner | PASS — [Windows run 49114801982](https://github.com/blobbyofficial/fartclock/actions/runs/49114801982); the log confirms the real WAVs were packaged and the lifecycle smoke passed. |
| 2026-12-13 | `d94c698` | Website/release workflow assertions, both Chromium suites, updater/release checks, Go tests, static analysis, race detector and Windows x64 compile/vet | GitHub-hosted Ubuntu runner | PASS — [Linux run 49114801983](https://github.com/blobbyofficial/fartclock/actions/runs/49114801983). |

## Known blockers and release gaps

- Physical Windows 11 and second-device validation remain outstanding by owner decision; these are post-first-preview QA tasks and must be completed before stable.
- Dashboard source contrast correction is complete. Rendered focus, border, DPI, zoom and responsive checks remain post-preview QA.
- The website's GitHub Pages required-reviewer environment setting is external to the workflow and still needs owner verification; no Pages deployment was triggered.
- Four creator-supplied WAV effects were normalized to mono 22.05 kHz PCM-16 at approximately -20 LUFS with peaks below 0 dBTP. All four files are committed in `assets/sound-library/`; `assets/default.wav`, `internal/builtins/default.wav` and `Fart 1.wav` are byte-identical (SHA-256 `5777af9836056c3f04764a96e8ecb2cb798a0b96bbfa60c87a4962d1729cc33e`). The full six-file asset commit is [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a). Regular Windows CI now enforces `check-assets.ps1 -RequireSoundLibrary`, and real creator WAVs passed Windows packaging and installer lifecycle smoke on [run 49114801982](https://github.com/blobbyofficial/fartclock/actions/runs/49114801982): setup bundled each WAV, copied it to `%APPDATA%\FartClock\sounds`, checked byte parity, preserved edited/user-added files on upgrade, preserved sounds on uninstall and passed component opt-out. Paired Linux CI [49114801983](https://github.com/blobbyofficial/fartclock/actions/runs/49114801983) also passed on `d94c698`. CI creates an unpublished package artifact only; there is no public release. Remaining release gates include owner verification of `github-pages` required-reviewer protection, explicit owner first-preview approval and final preview-candidate review. Real-device listening/runtime checks remain deferred until after preview and required before stable.
- Release binaries are unsigned. Code signing and Defender/SmartScreen reputation checks remain open.
- The published `0.1.0-alpha.1` remains host-only and its legacy Finder is discovery-only. PR #16 implements the separate Villain controller and pinned HTTPS API on `development`; it is not merged or released. Do not use plain HTTP for remote pairing or reusable credentials. Physical two-PC, network-isolation, certificate-change, revocation and reconnect QA remains outstanding.
- The `ALPHA-TESTING-DEFERRED` acknowledgement applied only to the already-published first preview. `0.1.0-alpha.1` remains explicitly unvalidated; no `0.1.0-alpha.2` candidate has been prepared or published.

## 17 December failed-upgrade rollback and recovery-copy cleanup

- An injected Windows installer failure initially demonstrated a real gap: Inno Setup could leave the newly copied host executable in place after a later file operation failed. The regression test failed on the previous host SHA-256, so the update was not treated as safe.
- Added an installer-owned `FartClock.exe.rollback` copy before replacing the installed host. If Setup exits before `ssDone`, `DeinitializeSetup` restores the previous executable and the exact per-user Windows Run command. If restoration itself fails, Setup logs the error, shows the retained backup path and keeps the backup for recovery rather than deleting it.
- At the next setup start, any leftover rollback copy is restored before a fresh backup is made. This covers a simulated abrupt-interruption state; it does not claim physical power-loss testing.
- After a successful install, the rollback copy is removed. The uninstaller has one explicit, narrow cleanup rule for this installer-owned file; its allow-list is checked and it does not expand deletion into user-data directories.
- The Windows smoke test now injects a failed upgrade after the host executable replacement and checks the original executable hash, icon, uninstaller, Start Menu shortcut, startup setting, settings sentinel, uploaded-sound sentinel, user-edited bundled WAV and user-added WAV. It then seeds a stale rollback copy, substitutes a different executable and runs Setup again to verify interrupted-update recovery and correct-version replacement. A separate uninstall assertion seeds a stale rollback file and verifies it is removed while settings and uploaded sounds remain.
- Hosted verification passed on `72d7a019d02918e3dc0913a5645dc7761e09b8d0`: Linux/Chromium/Go/static/race/Windows cross-build PR CI [50171993996](https://github.com/blobbyofficial/fartclock/actions/runs/50171993996) and Windows package/installer smoke PR CI [50171993746](https://github.com/blobbyofficial/fartclock/actions/runs/50171993746).
- The Windows package workflow additionally downloads the real `v0.1.0-alpha.1` Setup asset and verifies SHA-256 `b4257ebc7d8e3df0f7a6df0c97bd4f0eee60a1bb0ae01913caaa73a94578e00c` before installing it into an isolated directory and upgrading in place. The test confirms the new host hash, preservation of the disabled startup preference, settings and user sounds, and clean uninstall with user data retained.
- Physical clean Windows 11 standard-user install/upgrade/update/rollback/uninstall, actual power-loss/restart, Defender/SmartScreen, tray/audio and two-PC QA remain outstanding. The automated alpha.1 upgrade does not replace real-device validation.

## Constraints to preserve

- Commit ongoing work to `development`; promote reviewed, CI-passing work to default/release branch `main` through a pull request.
- Do not recreate the retired developer branches or separate workstreams.
- Keep host-management APIs host-only: allow localhost/loopback, and permit a non-loopback mDNS/interface request only when its TCP peer IP exactly matches the socket's local IP and Host is allow-listed.
- Do not permit non-loopback controller API access or remote pairing over plain HTTP.
- Finder discovery must not grant control.
- Do not publish releases or deploy Pages without explicit owner approval.
- Do not treat hosted CI or an installer smoke test as a substitute for physical Windows validation.
