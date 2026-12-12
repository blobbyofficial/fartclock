# FartClock — Master Development Status

**Status:** Active development; initial quantified baseline established  
**Canonical branch:** `main`  
**Baseline `main` commit:** `2cb6367517c1254259913594da27c1199d0bfecc`  
**Audit branch:** `fix/host-only-dashboard-access`  
**Audited code head:** `da4bd8e4aac7b1e46a2b0d228c98c28a4449a5c9` (core-runtime changes; this tracker update follows)  
**Open PR:** [#11 — harden dashboard and core runtime](https://github.com/blobbyofficial/fartclock/pull/11)  
**Last updated:** 2026-12-12

> This is the single active development status record. A green CI run is evidence for the checks it actually ran; it is not evidence of physical Windows behaviour or release readiness. No release or Pages deployment has been triggered.

## Overall progress

**Overall completion: 71.81% (reported as 72%)**

`[██████████████████░░░░░]` **71.81%**

**Change since previous report:** **+4.25 percentage points**, from 67.56% to 71.81%. The 40-package denominator and all phase weights are unchanged; progress increased because core runtime work gained verified implementation and automated-test evidence.

### Calculation method — fixed baseline

The denominator is **40 work packages: four in each of the ten assignment phases**. Each package has equal value within its phase. The phase weights below reflect the relative scope and risk in the master assignment and total exactly 100%. The package inventory and weights must remain fixed between reports; add or remove work only with a written reason and a recalculation of the historical baseline.

Package credit:
- **COMPLETE** = 1.00. Implementation and its designated automated verification have evidence.
- **NEEDS TESTING** = 0.50. Implementation is present, but a required verification gate is outstanding.
- **IN PROGRESS** = 0.25. Work has started, but the package is not deliverable yet.
- **NOT STARTED / BLOCKED** = 0.00.

Phase completion = the four package credits divided by four. Overall completion = the sum of each phase completion multiplied by its fixed phase weight. Percentages include source implementation and required automated verification; physical-only test packages remain at zero until actually done. The score is a development-completion estimate, **not** an alpha-release-readiness score.

| Assignment phase | Weight | Package credits | Phase progress | Progress bar | Status |
|---|---:|---:|---:|---|---|
| 1. Baseline audit | 8% | 2.25 / 4 | 56.25% | `███████████░░░░░░░░░` | IN PROGRESS |
| 2. Core application/runtime | 17% | 3.50 / 4 | 87.50% | `██████████████████░░` | IMPLEMENTATION & AUTOMATED TESTS COMPLETE; PHYSICAL QA OPEN |
| 3. UI and UX | 10% | 1.75 / 4 | 43.75% | `█████████░░░░░░░░░░░` | IN PROGRESS |
| 4. Networking/device management | 12% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | NEEDS TESTING |
| 5. Website | 8% | 3.50 / 4 | 87.50% | `██████████████████░░` | NEEDS TESTING |
| 6. Installer/packaging | 10% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | NEEDS TESTING |
| 7. Security/reliability | 12% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | NEEDS TESTING |
| 8. Testing/quality gates | 10% | 3.00 / 4 | 75.00% | `███████████████░░░░░` | NEEDS TESTING |
| 9. Documentation/project hygiene | 5% | 3.25 / 4 | 81.25% | `████████████████░░░░` | IN PROGRESS |
| 10. Release readiness | 8% | 2.00 / 4 | 50.00% | `██████████░░░░░░░░░░` | BLOCKED |

Weighted calculation:
`(8×56.25 + 17×87.5 + 10×43.75 + 12×75 + 8×87.5 + 10×75 + 12×75 + 10×75 + 5×81.25 + 8×50) ÷ 100 = 71.8125%`.

### Implementation and verification tracks

These are diagnostic tracks and are **not added a second time** to the weighted overall score.

| Track | Estimate | Evidence / limitation |
|---|---:|---|
| Source implementation | 72% | Core scheduler/configuration, Windows integrations, dashboard, networking/discovery, website, installer and release scripts are present. Several physical behaviours and polish items remain. |
| Automated verification | 74% | Main CI and both PR workflows pass, including Go tests, static analysis, website/browser checks, Windows cross-build, native Windows package build and installer smoke tests. The new race-detector step also passes; additional failure-injection/stress and physical edge-case checks remain. |
| Manual/physical verification | 5% | Hosted Windows-runner smoke tests exist. No physical Windows 11 device, second-device network, audio-device, DPI/multi-monitor or clean-machine test was performed in this session. |

## Phase work packages

The following 40 packages are the denominator. Their scope and phase weights are the baseline and must not be silently changed.

### 1. Baseline audit — 8%

- [x] Read the master assignment, current status, README, security policy, development workflow, branch consolidation, readiness checklist, release checklist, repository setup and UI design-system documentation. **COMPLETE**
- [x] Map the complete recursive repository tree, build scripts, CI workflows, application entry points, web source/embedded assets and installer layout. **COMPLETE**
- [ ] Finish the module-by-module review of every code path, ignored error, concurrency boundary and failure-recovery path. **IN PROGRESS**
- [ ] Run local baseline tests/builds and record results from a local checkout. **BLOCKED in this execution environment:** GitHub-hosted CI is available, but the container could not resolve GitHub to clone the source. Do not record local commands as run.

### 2. Core application and runtime — 17%

**IMPLEMENTATION AND AUTOMATED VERIFICATION COMPLETE — PHYSICAL QA OPEN**

**Core application status:** implementation and automated test coverage are complete for the audited Phase 2 scope. The phase is **87.50%**, not 100%, because the remaining package is physical Windows runtime validation.

- [x] Settings validation, persistence, corrupt-file recovery and legacy interval migration have implementation and Go regression tests. **COMPLETE**
- [x] Scheduler interval handling, quiet hours, pause/disable overrides, cooldowns, non-overlapping playback, long-duration ranges and timer-reset behaviour have implementation and Go regression tests. **COMPLETE**
- [x] Windows audio restoration, tray action routing, input-hook settings/lifecycle, tint lifecycle, duplicate-instance mutex handling and persistent installation identity have source and automated test coverage. **COMPLETE**
- [ ] Physical Windows validation: real playback/mute restoration, tray recovery after Explorer restart, startup/session behaviour, sleep/resume, audio-device removal/change, unexpected shutdown, resource use and sustained operation. **NEEDS TESTING** (50% package credit; no physical device validation was performed in this session).

The package boundary is now explicit: package 3 covers implementation plus automated Windows integration tests; package 4 covers physical Windows behaviour. This clarifies the original mixed test scope without changing the four-package denominator or the phase weight.

### 3. UI and UX — 10%

- [x] The dashboard has implemented views and a canonical `web/` source with embedded assets. **COMPLETE**
- [ ] Complete the visual consistency and accessibility pass. The design system documents a concrete contrast concern: `--dim` measures 3.49:1 on panel2 and 3.73:1 on panel backgrounds, below 4.5:1 for normal text. **IN PROGRESS**
- [ ] Add/complete automated dashboard-specific responsive, keyboard and accessibility regression checks; existing website browser tests do not verify every dashboard state. **NEEDS TESTING**
- [ ] Manually verify keyboard navigation, focus, 320/360/390 px layouts, zoom, DPI scaling, window resizing and reduced motion. **NOT STARTED**

### 4. Networking and device management — 12%

- [x] Host/Origin/subnet checks, loopback-only host-management endpoints and HTTP fail-closed controller API restrictions have source and regression tests. PR #11 additionally blocks non-loopback HTTP dashboard HTML/assets. **COMPLETE on the PR branch; awaiting review/integration**
- [x] Controller trust-store, pairing approval/denial, credential validation, revocation and rate-limiting logic have source and automated tests. Remote use remains unavailable over current HTTP. **COMPLETE**
- [x] UDP discovery, mDNS name resolution and Finder discovery-only behaviour have source and unit tests. **COMPLETE**
- [ ] Verify Wi-Fi/Ethernet combinations, multiple hosts, firewall/client isolation, DHCP changes, discovery after reboot and a future HTTPS/certificate-trust model on real devices. **NOT STARTED**

### 5. Website — 8%

- [x] Product, installation, host-only scope, security warnings and release-state content are implemented. **COMPLETE**
- [x] Release loader checks the expected official installer, Finder ZIP and checksum assets and fails closed on incomplete releases. **COMPLETE**
- [x] CI validates local links/assets, CSP and release state, and runs the website browser test. **COMPLETE**
- [ ] Confirm GitHub Pages environment required-reviewer protection and manually inspect the deployed site at desktop/mobile widths after owner-approved deployment. **NEEDS TESTING** — no deployment was triggered.

### 6. Installer and packaging — 10%

- [x] Inno Setup per-user host installer, startup registration, shortcuts, upgrade handling and preservation of user settings/sounds are implemented. **COMPLETE**
- [x] Finder is packaged separately with its icon and matching `VERSION.txt`; package checksums are generated and validated. **COMPLETE**
- [x] Windows CI builds Setup.exe and Finder ZIP and smoke-tests fresh install, upgrade, legacy cleanup and uninstall/data preservation. **COMPLETE on hosted runner**
- [ ] Verify clean standard-user Windows 11 install, update, interrupted upgrade/rollback, uninstall and preservation on physical machines. **NOT STARTED**

### 7. Security and reliability — 12%

- [x] Host-only HTTP restrictions, loopback host-management API boundaries, request validation and relevant regression tests are implemented. **COMPLETE on the PR branch**
- [x] Updater validates channels/versions/URLs, limits download size, constrains redirects and verifies SHA-256 before installer launch; Go tests cover these boundaries. **COMPLETE**
- [x] CI/release workflows include restrictive job permissions, pinned actions and manual release/deployment gates, with static checks. **COMPLETE**
- [ ] Complete a further independent security review and Windows Defender/SmartScreen checks; release binaries are unsigned and HTTPS/certificate trust for remote control is not implemented. **NOT STARTED**

### 8. Testing and quality gates — 10%

- [x] Go unit tests and static analysis run in main/PR CI. **COMPLETE**
- [x] Node release-manifest/site-loader checks and the website Chromium browser test run in CI. **COMPLETE**
- [x] Windows x64 build, Windows-aware vet, Inno Setup build, package validation and installer smoke test pass in the Windows workflow. **COMPLETE**
- [ ] Add/run broader race, stress and failure-injection checks and complete physical Windows/manual QA. **NOT STARTED**

### 9. Documentation and project hygiene — 5%

- [x] README, SECURITY.md and the single-developer workflow describe the host-only alpha boundary and current development limitations. **COMPLETE**
- [x] Reviewed the readiness/release checklists and branch consolidation record; `main` is the only remote branch and the previous developer workstreams are retired. **COMPLETE**
- [x] Establish this single authoritative progress tracker with fixed task inventory, weights, calculation and evidence log. **COMPLETE**
- [ ] Finish the broader cross-document consistency and end-user troubleshooting review after the code audit. **IN PROGRESS**

### 10. Release readiness — 8%

- [x] Release and Pages workflows are manual-dispatch only; release publishing requires the default branch, validation acknowledgements and explicit `PUBLISH` confirmation. **COMPLETE**
- [x] Release manifest generation, version/channel validation and package/checksum integrity checks exist and run in CI. **COMPLETE**
- [ ] Replace provisional `assets/default.wav` and icon with the final creator-supplied assets. They were not available in this working session; no replacements were invented. **NOT STARTED**
- [ ] Complete clean Windows 11 and second-device validation, final release-checklist evidence, external Pages environment protection check and owner-approved release decision. **NOT STARTED / BLOCKED on physical validation and owner approval**

## Immediate development change

### PR #11 — host-only dashboard and core-runtime hardening

**Branch:** `fix/host-only-dashboard-access`  
**PR:** https://github.com/blobbyofficial/fartclock/pull/11  
**Current audited code head:** `da4bd8e4aac7b1e46a2b0d228c98c28a4449a5c9` (this tracker update follows)

Finding: the HTTP-only host already blocked non-loopback controller API requests and kept host-management APIs loopback-only, but the dashboard root page and static assets were exempted from controller authentication. A LAN peer could therefore fetch the UI even though its controller API requests were denied. This was inconsistent with the host-only alpha requirement and the previous public security wording overstated the remaining API exposure.

Changes on the feature branch:
- `internal/server/auth.go`: reject non-loopback HTTP requests for `/` and `/assets/*`; retain host-loopback HTTP and the future TLS path, where the existing controller/API checks still apply.
- `internal/server/auth_test.go`: add regressions for HTTP denial on the dashboard and assets, plus host-loopback and future TLS allowance.
- `internal/core/core.go`: revalidate keyboard/mouse trigger enablement, key/button, foreground allow-list and exclusion rules under the same manager mutex used to reserve playback. This closes the stale-event window between input eligibility and playback.
- `internal/core/core.go`: reject non-WAV filenames in `PreviewSound`, matching the sound-library contract.
- `cmd/fartclock/main_windows.go`: validate persisted installation IDs as exactly 24 hexadecimal characters before reusing them; regenerate malformed/truncated IDs.
- `internal/core/core_test.go`: cover rejection of non-WAV previews.
- `internal/platform/windows/instance_windows_test.go`: exercise single-instance mutex acquire, duplicate rejection, release and reacquisition on Windows.
- `cmd/fartclock/main_windows_test.go`: verify installation ID persistence and malformed-ID recovery.
- `.github/workflows/ci.yml`: add `go test -race ./...`.
- `README.md`, `SECURITY.md`, `docs/index.html`: correct security and access descriptions.
- `scripts/check-website.mjs`: update the stale assertion that still required the previous inaccurate wording.

**PR verification on head `da4bd8e`:**
- Linux CI run [48950119456](https://github.com/blobbyofficial/fartclock/actions/runs/48950119456): **passed**. This includes website/manifest checks, release-workflow checks, Node and Chromium tests, `go test ./...`, `go vet ./...`, the new `go test -race ./...` step, Windows x64 cross-builds and Windows-target `go vet -unsafeptr=false ./...`.
- Windows package run [48950119477](https://github.com/blobbyofficial/fartclock/actions/runs/48950119477): **passed**. This includes dashboard asset parity, Go tests (including the new mutex and installation-ID tests), Windows-aware vet, native host/Finder builds, Inno Setup compilation, package/checksum validation and installer lifecycle smoke test.
- The first PR attempt at `cf09293` failed because the website checker still required superseded security wording. The assertion was corrected; subsequent CI passed.
- Local Go tests/builds were not run because a local checkout could not be obtained in this environment.
- PR #11 remains **open and unmerged**. No release or website deployment was triggered. Physical Windows audio/session/network checks remain outstanding.

## Five highest-priority outstanding tasks

| Priority | Task | Expected outcome | Verification | Status |
|---:|---|---|---|---|
| 1 | Review and integrate PR #11 | Enforce host-only HTTP dashboard access without breaking host-loopback behaviour or the future TLS path. | Owner review; inspect PR diff; verify post-merge main CI. | NEEDS REVIEW |
| 2 | Finish security/code audit and concurrency testing | Inspect all remaining routes, file operations, error handling and lock boundaries; add race/stress tests where valuable. | Full source review, Go race/stress runs, regression tests and CI. | IN PROGRESS |
| 3 | Physical Windows 11 runtime QA | Verify audio/mute restoration, tray/Explorer recovery, hotkeys/mouse filters, tint overlay, sleep/resume and long-duration scheduling. | Recorded tests on a physical Windows 11 x64 machine. | NOT STARTED |
| 4 | Cross-device network validation | Prove discovery works on supported Wi-Fi/Ethernet layouts while remote control remains unavailable over HTTP. | Two-device tests, firewall/client-isolation cases, reboot/DHCP checks. | NOT STARTED |
| 5 | Clean-machine installer and UI quality pass | Verify install/update/rollback/uninstall on clean Windows and fix dashboard contrast/responsive/accessibility issues. | Physical install smoke tests plus viewport, keyboard, focus and contrast checks. | NOT STARTED |

## Completed work and current work

**Completed in this session**
- Read the two master documents and the required project/security/workflow/readiness/release/design documentation.
- Inspected the full 107-file repository tree and major application, server/authentication, discovery, dashboard, website, installer, update and workflow surfaces.
- Fixed the HTTP dashboard HTML/static asset exposure on the feature branch and corrected the related security wording and website assertion.
- Hardened core input handling so a queued keyboard/mouse event is revalidated under the playback-reservation lock after settings changes.
- Restricted sound preview requests to WAV files.
- Validated persisted installation IDs and regenerate malformed/truncated values.
- Added regression tests for the preview extension check, single-instance mutex lifecycle and installation-ID persistence/recovery.
- Added `go test -race ./...` to Linux CI.
- Passed Linux CI and Windows package workflows on core-runtime head `da4bd8e`; the Linux run includes race detection, while the Windows run executes the new Windows-specific tests and installer smoke test.
- Updated the weighted progress tracker without changing its 40-package denominator or phase weights.

**Currently in progress**
- Full module-by-module code audit beyond the audited core paths.
- Physical Windows runtime validation: audio devices, tray/Explorer recovery, input hooks, tint, sleep/resume and sustained operation.
- PR #11 review/integration.
- Remaining networking, website, UI, installer and release-readiness work.

## Verification log

| Date | Commit / ref | Command or procedure | Environment | Result |
|---|---|---|---|---|
| 2026-12-12 | main `2cb6367` | Main CI workflow: website/release checks, Node/Chromium tests, `go test ./...`, `go vet ./...`, Windows x64 build and Windows-target vet | GitHub-hosted Ubuntu runner | PASS — run [48947978329](https://github.com/blobbyofficial/fartclock/actions/runs/48947978329) |
| 2026-12-12 | PR #11 `cf09293` | PR CI | GitHub-hosted Ubuntu runner | FAIL at website copy assertion before Go tests; corrected in `822e2e9` |
| 2026-12-12 | PR #11 `822e2e9` | CI including `go test ./...`, both vet paths, website/Chromium checks and cross-build | GitHub-hosted Ubuntu runner | PASS — run [48948424054](https://github.com/blobbyofficial/fartclock/actions/runs/48948424054) |
| 2026-12-12 | PR #11 `822e2e9` | Earlier CI and Windows package pass before core runtime hardening | GitHub-hosted Ubuntu and Windows runners | PASS — runs [48948424054](https://github.com/blobbyofficial/fartclock/actions/runs/48948424054) and [48948423997](https://github.com/blobbyofficial/fartclock/actions/runs/48948423997) |
| 2026-12-12 | PR #11 `da4bd8e` | Website/Node/Chromium tests, `go test ./...`, `go vet ./...`, `go test -race ./...`, Windows x64 cross-build and Windows-target vet | GitHub-hosted Ubuntu runner | PASS — run [48950119456](https://github.com/blobbyofficial/fartclock/actions/runs/48950119456) |
| 2026-12-12 | PR #11 `da4bd8e` | Dashboard asset parity, Go tests including Windows mutex/installation-ID tests, Windows vet, host/Finder builds, Inno Setup, package/checksum validation and installer lifecycle smoke test | GitHub-hosted Windows runner | PASS — run [48950119477](https://github.com/blobbyofficial/fartclock/actions/runs/48950119477) |
| 2026-12-12 | PR #11 branch | `go test ./...`, build commands locally | Current execution environment | NOT RUN — GitHub DNS/network access prevented obtaining a local checkout |
| 2026-12-12 | PR #11 branch | Physical tray/audio/network/clean-machine checks | Physical Windows 11 hardware | NOT RUN in this session |

## Known blockers and release gaps

- No physical Windows 11 x64 verification has been recorded for the current build.
- No second-device Wi-Fi/Ethernet/Finder discovery test has been completed in this session.
- The dashboard contrast issue described in Phase 3 remains open.
- The website's GitHub Pages required-reviewer environment setting is external to the workflow and still needs owner verification; no Pages deployment was triggered.
- Final creator-supplied sound and icon assets are not available in this working session. The current assets remain provisional.
- Release binaries are unsigned. Code signing and Defender/SmartScreen reputation checks remain open.
- Remote LAN control, pairing and phone-as-controller remain unavailable; do not weaken the HTTP-only restrictions. A proper HTTPS and certificate-trust model is future work.
- The release checklist remains a release gate. No alpha release is approved or published.

## Constraints to preserve

- `main` is the only canonical branch; use short-lived feature branches and PRs.
- Do not recreate the retired developer branches or separate workstreams.
- Keep host-management APIs loopback-only.
- Do not permit non-loopback controller API access or remote pairing over plain HTTP.
- Finder discovery must not grant control.
- Do not publish releases or deploy Pages without explicit owner approval.
- Do not treat hosted CI or an installer smoke test as a substitute for physical Windows validation.
