# Developer 2 Progress Report

**Assessment date:** 7 December 2026  
**Role:** Security, networking, Finder and dashboard  
**Branch:** `work/chat-2-network-dashboard`  
**Implementation head assessed (before this report commit):** [`f15b0f61d2bb771c8f9f58a3eace333b9908e83c`](https://github.com/blobbyofficial/fartclock/commit/f15b0f61d2bb771c8f9f58a3eace333b9908e83c)  
**Pull request:** [#5 — Secure LAN controllers and harden discovery](https://github.com/blobbyofficial/fartclock/pull/5) (open, draft)

## A. Overview

This report assesses the branch against `main` at the time of writing. The branch is 89 commits ahead of `main`, with 15 changed files (4,162 additions and 96 deletions in the PR comparison). Changes are confined to Developer 2's assigned server, discovery, Finder and dashboard paths. The PR is not merged. The assigned checklist has not been updated and still displays every task as unchecked; the status judgements below are this independent assessment, not a claim that the checklist itself has been completed.

## B. Work completed

The following implementation is present in this branch relative to `main`:

- **Per-controller pairing and authentication** — added `internal/server/auth.go`, `auth_replace_windows.go` and `auth_replace_nonwindows.go`. Remote access is disabled by default. Pairing requests are short-lived, single-use, rate-limited and host-approved through a loopback-only management interface. Credentials are cryptographically random, stored as hashes, delivered in HttpOnly/SameSite cookies, expire, and can be revoked individually or collectively.
- **Trust-store resilience** — validates persisted controller records, fails closed on corrupt state, bounds stored data, prunes expired entries and uses temporary-file replacement. Windows uses `MoveFileExW` with replace/write-through flags; other platforms use same-directory rename. Persistence failure and rollback cases have test coverage. Windows ACL protection of the trust-store directory/file has not been demonstrated and must not be inferred from Unix-style file modes.
- **Server route protection and request hardening** — updated `internal/server/server.go` to protect remote API routes, retain Host/Origin/subnet protections, restrict host-management APIs to loopback, add security headers/no-store responses, and harden update-check/install concurrency and cooldown handling. Existing upload validation was extended/tested for malformed WAVs, size/count limits, filename/path safety, multiple files and temporary-file symlink attacks.
- **Discovery hardening** — updated `internal/discovery/discovery.go` and its tests to validate advertisements and source addresses, ignore untrusted advertised host values in favour of packet source, handle multi-interface hosts, reject conflicting advertisements, validate DNS/mDNS queries and sort results deterministically.
- **Dashboard pairing and device management** — updated canonical `web/index.html`, `dashboard.js` and `dashboard.css`, plus their embedded copies under `internal/server/web/`. The UI has an unpaired-device gate, host-only Devices view, pairing approval/denial/cancellation, controller listing and revocation, remote-control switch, trust-store reset, session-role and host-identity labels, connection/pairing feedback and mobile/accessibility refinements.
- **Regression coverage** — added `internal/server/auth_test.go`, expanded `internal/server/server_test.go`, and expanded `internal/discovery/discovery_test.go`. Coverage includes pairing denial/replay/expiry/source binding, missing or revoked credentials, rate limits, concurrent approvals/revocations, trust-store corruption and write failures, API route protection, uploads, update races, discovery spoofing/malformed packets and interface handling.

**Pre-existing functionality, not claimed as new work:** the Go host/server, baseline dashboard and embedded asset structure, local-only Host/Origin/subnet checks, basic sound upload/delete and updater flows, and the lightweight Windows Finder application already existed on `main`. This branch hardens or extends those areas; it did not create the whole application or redesign the Finder from scratch. The Finder source diff itself is only a small two-line change.

## C. Checklist assessment

Statuses are grouped by the checklist's sections. “Complete” is reserved for work implemented and adequately verified by available automated evidence; physical validation remains separately identified.

| Checklist area | Assessment | Evidence / remaining work |
|---|---|---|
| 1. Pairing and controller authentication | **Partially complete** | Pairing, per-device credentials, route protection, expiry, rate limits, revocation, reset, negative and concurrency tests exist. Security gate is not complete: local dashboard transport is still plain HTTP; Windows trust-store ACL behaviour and real host approval are unverified. No full written threat-model artifact was added. |
| 2. Host/device management | **Partially complete** | Devices page, host identity, session role, approvals, denials, device list, remote-control switch and revocation are implemented. Confirm-before-revoke-all and usability of host approval on a real Windows machine still need verification. |
| 3. Developer 1 API/runtime contract | **Partially complete** | Existing settings validation and command contracts are retained; server-side request and update-operation checks were added. The cross-chat playback busy/queued/completed contract and new Windows trigger contract still require explicit agreement/verification with Developer 1. No runtime/config files were changed. |
| 4. Discovery/network reliability | **Partially complete** | Advertisement parsing, source validation, conflict handling, multi-interface handling, mDNS query validation and deterministic ordering have unit tests. Real Wi-Fi/Ethernet, DHCP, client isolation, guest network, multicast-blocked and reboot scenarios have not been exercised. |
| 5. Finder | **Needs manual validation** | Existing Finder remains a discovery/open-dashboard utility and cannot bypass pairing. Its small source change compiles in CI. Clean Windows 11 interactive scan/select/rescan/error-state testing remains outstanding; this branch did not deliver a substantial Finder redesign. |
| 6. Dashboard usability/accessibility | **Partially complete** | Pairing/device-management UI, labels, focus/touch/accessibility rules and responsive header changes have source/test coverage. Actual 320/360/390 px, tablet, landscape, Android Chrome/Samsung Internet and iOS Safari testing has not been done. |
| 7. API safety/server resilience | **Partially complete** | Automated tests cover request bounds/validation, security headers, uploads/path safety and update concurrency/cooldown. Full endpoint-by-endpoint operational/resource review and real concurrent load testing remain outstanding. |
| 8. Tests, assets and handoff | **Partially complete** | Large automated test additions; embedded dashboard files verified byte-identical to canonical files in a branch check; Windows build/package workflow passed. Latest CI is currently failing (see section D). Physical host/phone/network tests are outstanding. |

**Most important unfinished checklist items:** HTTPS and a workable certificate/trust model; physical Windows host approval and Windows trust-store ACL validation; mobile and mixed-interface network tests; confirmation of the Developer 1 playback/trigger API contract; and resolution of the latest CI failure.

## D. Testing and verification

No local Go test or build command was run in this assessment session. Test/build results below are GitHub Actions results, not local execution or proof of physical runtime behaviour.

- **CI workflow** — [run 47777026093](https://github.com/blobbyofficial/fartclock/actions/runs/47777026093), PR head `f15b0f61d2bb771c8f9f58a3eace333b9908e83c`: **failed** at `go test ./...`. The specific failure is `TestDashboardSwitchesAndUploadControlAreKeyboardAccessible`: expected CSS rule `.session-role{border:1px solid var(--line)` was not found. Static analysis and subsequent compile steps were skipped because unit tests failed. This is a real outstanding branch failure, not a flaky test assumed away.
- **Windows package workflow** — [run 47777026001](https://github.com/blobbyofficial/fartclock/actions/runs/47777026001), same PR head: **passed** all listed steps: embedded dashboard asset verification, tests and Windows-aware static analysis, Windows application and Finder builds, Inno Setup installation, Setup.exe build, installer verification, packaging and artifact upload. This does not validate Windows runtime behaviour or filesystem ACLs.
- Earlier CI passed on commit `0a4ea8eec5fa9aa3cb9c61c74eeb9f058dbea11b` ([CI run](https://github.com/blobbyofficial/fartclock/actions/runs/47776697713)); later changes were made after that commit, so this does not supersede the failing latest-head CI.
- The Windows package workflow also previously failed during an intermediate dashboard asset-sync mismatch; a later run passed the asset check. At the assessed head, the package workflow confirms the canonical and embedded dashboard assets pass its verification step.
- **Not tested:** live pairing on a physical Windows host; cookie interception/HTTPS; Windows ACL permissions and atomic replacement under real filesystem conditions; actual LAN packet behaviour; DHCP/IP changes; Wi-Fi/Ethernet combinations; guest/client-isolated networks; Android/iOS browsers; responsive layout on physical devices; long-running/concurrent network load.

## E. Problems and risks

1. **Plain HTTP is a release blocker.** HttpOnly and SameSite do not prevent an on-path LAN attacker from intercepting a controller cookie over HTTP. A robust HTTPS and cross-platform certificate/trust design is still absent.
2. **Windows trust-store permissions are not proven.** The branch adds Windows-specific atomic replacement, but no demonstrated restrictive Windows ACL setup/verification. POSIX mode bits are not a Windows security boundary.
3. **Host approval is browser-based and local-only.** The owner must open `http://localhost:47821` on the host and use Devices. No native tray approval notification or tray “Manage devices” shortcut is included; this depends on Developer 1.
4. **Pairing is bound to source IP.** This reduces request theft/claim risk but a phone changing IP during the two-minute window must restart pairing.
5. **Latest CI is red.** The keyboard/accessibility regression test expects a CSS selector that does not match the actual stylesheet. The test failure must be fixed and CI rerun before review readiness.
6. **Checklist drift.** The assigned checklist still shows all boxes unchecked despite the implementation. The report records a more accurate assessment, but the checklist itself was not modified in this assessment.
7. **No real device/network evidence.** Automated tests cannot establish that the Windows host approval workflow, mobile pairing, discovery or session behaviour works on actual networks.
8. **Cross-developer dependency.** Developer 1 must provide/confirm the host tray entry point and align playback/trigger API states. Developer 3 owns installer/site/release paths; no changes were made to those paths and no release is claimed.

## F. Recommended next steps

1. **Fix the latest failing CSS assertion and rerun both workflows.** Restore green unit tests, vet and Windows compile checks on the exact current PR head.
2. **Design and implement authenticated HTTPS for the LAN dashboard.** Agree a practical Windows/Android/iOS certificate provisioning and trust experience; do not treat plain-HTTP pairing as release-safe.
3. **Validate host approval and trust-store security on physical Windows.** Add/verify restrictive ACLs, test first-run/approval/deny/revoke/reset/restart behaviour, and coordinate a tray “Manage devices” action with Developer 1.
4. **Run a structured two-device network test matrix.** Test paired/unpaired phones, Wi-Fi/Ethernet combinations, DHCP/IP changes, multiple hosts, multicast restrictions and client isolation; record results.
5. **Complete dashboard/API contract and mobile validation.** Agree playback and trigger states with Developer 1, then test mobile browsers and target viewport sizes, including confirm-before-revoke-all and error/empty states.

## G. Overall assessment

The workstream has substantial source implementation and broad automated regression coverage for pairing/authentication, server hardening, discovery and dashboard device management. The Windows package pipeline currently passes, including Windows-target build/package steps. However, the latest general CI is failing on a dashboard CSS assertion, and no physical Windows, mobile or multi-network validation has been performed. Plain HTTP remains a fundamental credential-security blocker, and Windows trust-store ACL protection is unverified. The workstream is therefore **not complete and not release-ready**. It is ready for focused code review after the latest CI failure is fixed, but security and real-device validation must precede any claim that LAN controller authentication is production-safe.

## H. Next-round update — 10 December 2026

This section supersedes the 7 December CI status above for the current branch head. The original assessment remains as a point-in-time record; its statement that latest CI was failing is no longer current.

**Current implementation head:** `66148a8875a056b90f8cbe660146f70d04a494a5` (latest source/test changes). Documentation updates for this round are committed separately below.

### Changes made

- **CSS regression test fixed** — `internal/server/server_test.go` no longer assumes the `.session-role` border property is the first declaration. It now extracts the selector rule body and checks the `border: 1px solid var(--line)` declaration independently of property order and insignificant whitespace. The requirement was not removed or weakened. Commit: [25bc07b](https://github.com/blobbyofficial/fartclock/commit/25bc07b0948bf3359561fea0dfc74eeefcf5ee7c).
- **Host-only route boundary covered** — `internal/server/auth_test.go` now tests four combinations: loopback client + `localhost` host (allowed), loopback + advertised `.local` host (denied), LAN client + `localhost` host (denied), and LAN + advertised `.local` host (denied). This aligns the tested server classification with the separate host tray action requested from Developer 1. Commit: [3ccdf0a](https://github.com/blobbyofficial/fartclock/commit/3ccdf0ab1b7e0b95c18642bb21012f955d1fce6c).
- **Host-local Devices landing implemented** — `web/dashboard.js` selects the Devices view when the browser is opened through loopback/localhost and keeps LAN clients on Overview/pairing. The embedded `internal/server/web/assets/dashboard.js` was updated byte-for-byte with the canonical file. A dashboard regression assertion covers the landing behaviour. Commits: [9344b34](https://github.com/blobbyofficial/fartclock/commit/9344b34ee3b54f729cd3eb50bce77acc5eb0c2d6), [2ebd677](https://github.com/blobbyofficial/fartclock/commit/2ebd6772b37feeed0e88647aaa9c9ed45a815965), and [66148a8](https://github.com/blobbyofficial/fartclock/commit/66148a8875a056b90f8cbe660146f70d04a494a5). This makes Developer 1's separate Manage devices tray command useful once PR #5 is integrated.
- **Playback-busy interface proposed to Developer 1** — posted a contract comment on [PR #3](https://github.com/blobbyofficial/fartclock/pull/3): map `errors.Is(err, core.ErrPlaybackBusy)` to HTTP 409 and JSON `{\"ok\":false,\"code\":\"playback_busy\",\"error\":\"a sound is already playing; this request was not started\"}` for both play and preview, then display that explicit message in the dashboard. The runtime symbol currently exists on Developer 1's unmerged branch, not `main`. No server dependency was added and no Developer 1 files were changed. The contract still needs Developer 1 confirmation or the runtime PR merge before implementation.
- **HTTPS/trust options posted for owner review** — added a proposal comment to [PR #5](https://github.com/blobbyofficial/fartclock/pull/5). It compares public-CA DNS infrastructure, per-install private CA trust onboarding, and remaining HTTP-only. It recommends investigating a per-install CA only as a proof-of-concept, with host-side key protection, out-of-band fingerprint verification, leaf renewal and explicit root rotation. It requires actual Windows, Android Chrome/Samsung Internet and iOS Safari validation; no TLS code or transport change was shipped. Remote-control HTTP interception remains a security blocker.

### Verification on the exact source head

- [CI run 48620724082](https://github.com/blobbyofficial/fartclock/actions/runs/48620724082), head `66148a8875a056b90f8cbe660146f70d04a494a5`: **passed**. GitHub Actions completed `go test ./...`, `go vet ./...`, Windows x64 compile and Windows-target `go vet -unsafeptr=false ./...` successfully.
- [Windows package run 48620724140](https://github.com/blobbyofficial/fartclock/actions/runs/48620724140), same head: **passed**. Dashboard/embedded asset verification, tests and Windows-aware static analysis, host and Finder builds, Inno Setup installation, Setup.exe build, installer verification, packaging and artifact upload all completed successfully.
- [Earlier exact-head CI run 48618865440](https://github.com/blobbyofficial/fartclock/actions/runs/48618865440) and [package run 48618865271](https://github.com/blobbyofficial/fartclock/actions/runs/48618865271) also passed at the CSS-fix-only commit `25bc07b0948bf3359561fea0dfc74eeefcf5ee7c`; they are superseded by the later runs above.
- No local Go command was run in this session because the repository could not be cloned in the available runtime. All passing command results above are from GitHub Actions.

### Remaining blockers and boundaries

1. **Playback feedback integration is not yet implemented.** Wait for `core.ErrPlaybackBusy` to land on `main` or an explicitly reviewed dependency; then add HTTP 409, stable `playback_busy` code, dashboard message and endpoint/UI tests. Do not edit `internal/core/` or Windows runtime paths.
2. **TLS is not implemented.** Cookies and all dashboard traffic are still plain HTTP. HttpOnly/SameSite do not prevent LAN on-path interception. Do not claim LAN controller security is complete; do not silently fall back to HTTP or enable public port forwarding.
3. **Certificate usability is unproven.** Manual CA installation and browser trust must be validated on supported Android and iOS devices. iOS requires explicit full SSL trust for a manually installed root profile; Android installation steps are also manual. No claim is made that the proposed CA onboarding works in all target browsers.
4. **Windows trust-store security is unverified.** Physical ACL and private-key protection tests are still required, alongside host approval, revocation and reset on a real Windows installation.
5. **Physical network and mobile tests are outstanding.** Wi-Fi/Ethernet combinations, mDNS blocking, DHCP changes, guest/client isolation, Android/iOS pairing and responsive/landscape browser checks have not been performed.
6. **Tray integration is split across PRs #5 and #6.** Developer 1's [PR #6](https://github.com/blobbyofficial/fartclock/pull/6) adds the separate Manage devices action and opens localhost using the configured port. This branch now selects the Devices view for loopback sessions, while its host/remote route tests protect the boundary. PR #5 must be merged before PR #6 (or PR #6 must be updated to include this dashboard work). Actual tray interaction still needs a physical Windows test.
7. **Branch update status:** `main` contains one documentation-only next-round assignment commit beyond the current branch's merge base. No conflicting implementation file was identified, but the branch still reports one commit behind `main`; no force-push or rebase was attempted.

**Current assessment:** the originally failing general CI gate is fixed, the host/remote landing integration is tested, and both required workflows are green at the latest source head.

## I. Assignment progress checkpoint — 10 December 2026

**Estimated completion of the current Developer 2 assignment: 85%.** This is a workstream implementation estimate only; it is not a claim that the product is secure or release-ready.

The independent assigned work is complete: the brittle CSS test is corrected, latest source/test CI and Windows package workflows pass, host-only route classification is tested, localhost dashboard sessions land on Trusted devices, and the LAN HTTPS/certificate options have been posted for owner review. The proposed BUG-001 response contract (HTTP 409, `code: "playback_busy"`, explicit not-started message) is documented on PR #3.

### Verified dependency state

- Current `main` at this checkpoint: `4bd505b11a058dc4d0376ddf8396f1f027b30919`.
- `internal/core/core.go` on `main` does **not** export `ErrPlaybackBusy`; the current main implementation returns a plain `errors.New("a sound is already playing")`.
- `work/chat-1-runtime` does export `core.ErrPlaybackBusy` with the intended explicit message, but [PR #3](https://github.com/blobbyofficial/fartclock/pull/3) remains open and unmerged.
- Therefore the final HTTP/dashboard mapping is intentionally not implemented yet. It will use `errors.Is(err, core.ErrPlaybackBusy)` after the symbol is available on main or an explicitly reviewed dependency is agreed. I will not use brittle string matching or introduce a hidden dependency that makes PR #5 fail against main.
- [PR #5](https://github.com/blobbyofficial/fartclock/pull/5) remains open and draft. Its latest source/test head `66148a8875a056b90f8cbe660146f70d04a494a5` passed [CI](https://github.com/blobbyofficial/fartclock/actions/runs/48620724082) and [Windows packaging](https://github.com/blobbyofficial/fartclock/actions/runs/48620724140); subsequent PR-head commits were documentation-only.

### Remaining 15%

1. Integrate the playback-busy HTTP 409 + stable JSON code and dashboard handling after the runtime sentinel is available on the base branch; add server tests for both play and preview and dashboard regression coverage.
2. Obtain the owner's transport/trust decision and implement only an approved TLS design after its Windows, Android and iOS trust path is demonstrated.
3. Complete physical Windows tray/host approval/trust-store checks, paired and unpaired mobile browser tests, and the real LAN network matrix. These are not evidenced by GitHub Actions.

**Security status remains unchanged:** dashboard traffic is plain HTTP. The LAN interception risk remains a release blocker; this 85% assignment estimate must not be used as a security-readiness percentage.

## J. Final source review and additional fix — 10 December 2026

### Review finding fixed

During a final pass over the server/update coordination code, I found a race in `settings`: it checked `updateStatus.Installing` under `s.mu`, released the mutex, and only then persisted settings. An installer could start between the check and the settings write, allowing a settings change during installation despite the intended 409 guard.

Fixed in [f07e433](https://github.com/blobbyofficial/fartclock/commit/f07e43381b246d79f98127ef7addba351a9d2f4e): the settings handler now holds the same server mutex from the install-state check through `Manager.UpdateSettings` and update-state invalidation. This serializes the settings write against `startPendingUpdate` without changing Developer 1's runtime code.

Added a regression case in [93cd7b6](https://github.com/blobbyofficial/fartclock/commit/93cd7b603d3d986fbdb7114cc192f8f5cce8c4ac) to the concurrent-installer test. While the installer callback is held active, a settings update must return HTTP 409 and the update channel must remain unchanged.

### Other code areas reviewed

- **Pairing/authentication:** checked request IP binding, expiry, one-time completion, credential hashing/comparison, revocation, master disable, reset, capacity reservation and trust-store rollback paths. No additional confirmed defect was identified in this pass. HTTP interception and Windows ACL concerns remain real unresolved security risks, not code-review sign-offs.
- **Host-only route boundary:** checked server loopback + Host classification against browser hostname classification and the four route regression cases. Remote LAN requests cannot use host-management routes merely by sending `Host: localhost`.
- **Dashboard rendering:** reviewed dynamic text/HTML insertion paths. User/device-controlled strings used in generated HTML pass through `esc`; ordinary state/error labels use `textContent`. No confirmed injection defect was identified in this pass.
- **WAV upload and discovery:** reviewed bounded upload parsing, PCM chunk validation, filename handling, temporary-file finalisation, source-address validation and DNS question parsing. Existing tests cover the principal malformed-input and boundary cases. This is a source review, not a fuzzing or live-network certification.
- **Update coordination:** in addition to the settings/install race above, checked update-check cooldown, concurrent check/install exclusion and stale-check invalidation when settings change.

### Verification of the review fix

- [CI run 48632283434](https://github.com/blobbyofficial/fartclock/actions/runs/48632283434), source/test head `93cd7b603d3d986fbdb7114cc192f8f5cce8c4ac`: **passed** (`go test ./...`, `go vet ./...`, Windows x64 compile and Windows-target vet).
- [Windows package run 48632283530](https://github.com/blobbyofficial/fartclock/actions/runs/48632283530), same source/test head: **passed**. Embedded dashboard verification, tests/static analysis, Windows host and Finder builds, installer generation/verification and package artifact upload completed successfully.
- No local Go commands or physical-device tests were run in this review session.

### Still not complete

The new `docs/NEXT-DEVELOPMENT-ROUND.md` assignment on main explicitly requires the playback-busy HTTP 409/dashboard contract once Developer 1's sentinel is available on the base branch. At the time of this review, main still has only the generic `errors.New("a sound is already playing")`; `core.ErrPlaybackBusy` exists only on `work/chat-1-runtime`, and PR #3 is still open. I did not add a brittle string comparison or an unreviewed dependency.

HTTPS implementation is also not complete and remains owner-decision-dependent. Physical Windows trust-store ACL, host approval/tray, mobile browser and real network validation remain outstanding. Therefore PR #5 stays draft and the workstream is not release-ready.


## K. Final integration closeout — 11 December 2026

Developer 2's source work is integrated into canonical `main` through PR #5. The final tested PR head was `ecd45b6850f80d7158f61622224fcab6998bc750`; the normal merge commit is `b19fff3826e198db1d1446428ce643036b345063`.

### Integrated security boundary

- The current Windows host serves plain HTTP. Non-loopback remote-controller API requests are rejected unless TLS is present.
- Pairing request and completion endpoints reject plain HTTP. The host cannot enable remote control over HTTP.
- Host device-management APIs remain loopback-only.
- The Devices response reports whether remote control is available over the current transport. The dashboard disables remote-control controls and displays the HTTPS requirement when the host is HTTP-only.
- Regression tests cover attempts to enable remote control, invoke protected controller APIs, start pairing and complete pairing over HTTP.
- Positive-path pairing/authentication tests exercise HTTPS and verify the controller cookie is Secure, HttpOnly and SameSite=Strict.
- Canonical and embedded dashboard HTML/JavaScript copies were verified byte-identical during integration.

### Exact-head verification

- [CI run 48891484645](https://github.com/blobbyofficial/fartclock/actions/runs/48891484645) — **success**.
- [Windows package run 48891484758](https://github.com/blobbyofficial/fartclock/actions/runs/48891484758) — **success**.

The host-only Manage devices tray shortcut dependency was subsequently integrated via PR #6 (merge commit `a983b925fef1800edb8132f9b33e2624f6668a32`). That does not constitute physical Windows tray validation.

### Still outstanding

A proper HTTPS listener and a supported Windows/Android/iOS certificate trust flow are not implemented. Therefore remote pairing and remote controller functions remain unavailable, not release-ready. Windows trust-store ACL verification, physical Windows approval/revoke/reset testing, real Wi-Fi/Ethernet and mDNS tests, and manual mobile/browser checks remain open. The earlier sections describing branch-only code, PR #5 draft status and pre-integration CI failures are historical snapshots superseded by this closeout.
