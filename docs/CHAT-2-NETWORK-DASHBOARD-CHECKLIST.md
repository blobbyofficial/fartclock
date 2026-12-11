# Developer 2 — Security, networking, Finder & dashboard checklist

**Owner:** Chat 2  
**Integration:** PR #5 merged into `main` at `b19fff3826e198db1d1446428ce643036b345063`. The old feature branch is historical; do not continue development on it.  
**Checklist status:** Source implementation is integrated. The HTTP-only host now fails closed for remote pairing and non-loopback controller API access; automated checks passed on the exact integrated PR head. HTTPS/certificate trust is intentionally deferred. Windows ACL, physical host, mobile and mixed-network validation remain open.
**Primary scope:** `internal/server/`, `internal/discovery/`, `cmd/fartclock-finder/`, canonical dashboard `web/`, generated dashboard `internal/server/web/` and tests in those packages.

Read **docs/MULTI-CHAT-DEVELOPMENT-PLAN.md**, **docs/PROJECT-READINESS-CHECKLIST.md**, **docs/DEVELOPMENT-STATUS.md** and **SECURITY.md** before starting.

## 1. Critical security gap — pairing and controller authentication

The original pre-integration security gap was that a device on an allowed local subnet could issue commands and change settings without host-approved controller authentication. The current HTTP-only build now rejects non-loopback remote-controller API requests and both pairing endpoints over plain HTTP, and refuses to enable remote control over HTTP. Host-management APIs remain loopback-only. This closes the plain-HTTP access path for the host-only alpha; it does not provide an HTTPS transport or make remote pairing available. Local-network checks remain defence in depth, not a substitute for a properly trusted transport.

- [ ] Map every route and classify it as public read-only, pairing, authenticated read or authenticated state-changing action.
- [ ] Threat-model a hostile or compromised device on the same Wi-Fi, a guest network peer, DNS rebinding, a stale controller, a replayed pairing request and a brute-force pairing attempt.
- [ ] Design a host-approved pairing flow before implementing it. A device must never become trusted simply because it discovered the host or opened the dashboard.
- [ ] Use cryptographically secure randomness for pairing codes and controller credentials.
- [ ] Make pairing codes short-lived, single-use, rate-limited and resistant to guessing.
- [ ] Show the host a meaningful approval action that identifies the requesting controller. Coordinate with Developer 1 if the approval must be surfaced by the Windows tray process or native UI.
- [ ] Do not substitute an approval page served to every LAN client for genuine host-side approval.
- [ ] Issue a separate credential to each approved controller.
- [ ] Store only the information needed to validate/revoke credentials; protect persisted host secrets appropriately for Windows.
- [ ] Do not put bearer tokens, pairing codes or reusable credentials in URLs, query strings, browser history, ordinary logs or error messages.
- [ ] Authenticate every state-changing route, including play/preview commands, settings changes, sound upload/deletion and update installation.
- [ ] Protect read routes that expose sensitive device details or configuration where appropriate.
- [ ] Preserve same-origin/Origin checks and other existing local-only protections as defence in depth.
- [ ] Add a clear remote-control master switch on the host; when off, remote controllers must not be able to act.
- [ ] Support revoking one controller and revoking all controllers, with immediate invalidation.
- [ ] Support safe credential rotation/reset and clear the trust list when the host owner requests a full reset.
- [ ] Rate-limit failed pairing attempts and avoid revealing whether a guessed code or device identity was nearly correct.
- [ ] Choose safe browser credential storage and cookie/session protections. Explicitly assess CSRF, XSS, SameSite, HttpOnly and the fact that the dashboard uses local HTTP rather than assuming HTTPS.
- [ ] Ensure an unpaired device cannot trigger a sound, alter settings or upload/delete files.
- [ ] Add negative tests for expired, reused, malformed, revoked, guessed and missing credentials.
- [ ] Add concurrency tests for simultaneous pairing approvals and revocations.
- [ ] Do not mark the security gate complete until the host-approval path has been exercised on physical Windows hardware.

## 2. Host/device management experience

- [ ] Add a Devices or Connections page/section to the dashboard.
- [ ] Show the host identity and whether remote control is enabled.
- [ ] Show each trusted controller using a friendly device name and useful last-seen/connected status.
- [ ] Clearly distinguish the local host dashboard from a remote controller session.
- [ ] Allow the host to approve or deny a pending controller.
- [ ] Allow revoking one controller and revoking all controllers.
- [ ] Confirm before revoking all devices.
- [ ] Make the result of pairing, denial, disconnection and revocation clear.
- [ ] Make it obvious that discovery is not permission.
- [ ] Provide a visible route to disable all remote control quickly.
- [ ] Do not collect more client data than needed to show and manage trusted devices.

## 3. API and dashboard contract with Developer 1

Developer 1 owns the runtime and settings model; Developer 2 owns the server and dashboard.

- [ ] Agree the data/API contract for new Windows triggers with Developer 1 before finalising dashboard controls.
- [ ] Agree how playback busy/queued/rejected/completed states are represented, especially for BUG-001.
- [ ] Do not independently edit `internal/config/` or `internal/core/`. Send the exact field names, validation rules and expected API response to Developer 1.
- [ ] Ensure the server validates submitted settings through the existing configuration validation path.
- [ ] Ensure malformed, unknown or out-of-range input returns a clear error without partially applying settings.
- [ ] Ensure long-running update or file operations cannot be abused to bypass pairing or hold server resources indefinitely.

## 4. Local network and discovery reliability

- [ ] Review the current UDP discovery and mDNS implementation before changing it.
- [ ] Test discovery with host and Finder on the same Wi-Fi.
- [ ] Test host Ethernet / Finder Wi-Fi and the reverse.
- [ ] Test multiple FartClock installations on one network and verify unique host identity.
- [ ] Test after host reboot, Finder restart and DHCP address change.
- [ ] Test when mDNS multicast is blocked and verify the UDP/Finder fallback remains understandable.
- [ ] Test client isolation, guest Wi-Fi, multiple network adapters and inactive interfaces.
- [ ] Test stale, duplicate, malformed and spoofed discovery responses.
- [ ] Ensure replies are accepted only from appropriate local sources.
- [ ] Ensure the dashboard uses the expected installation hostname or a validated local address, not an arbitrary discovered URL.
- [ ] Preserve the current local-subnet and Host validation protections.
- [ ] Do not add router port-forwarding or public-internet control.
- [ ] Give clear empty, timeout and unsupported-network states.

## 5. Finder application

- [ ] Review the current Finder flow before redesigning it; it is a lightweight discovery/open-dashboard utility, not a second host app.
- [ ] Make scan, rescan, host selection and open-dashboard behaviour reliable.
- [ ] Show each discovered host distinctly, including enough information to avoid opening the wrong one.
- [ ] Handle no hosts, multiple hosts, stale hosts and network errors clearly.
- [ ] Ensure Finder cannot bypass host pairing or authentication.
- [ ] Ensure Finder does not expose controller credentials in logs or command-line arguments.
- [ ] Test the standalone Finder executable on clean Windows 11 x64.
- [ ] Coordinate required Finder output names/locations with Developer 3; Developer 3 owns packaging and installer workflow.

## 6. Dashboard usability and accessibility

The canonical dashboard is **web/**. The copy at **internal/server/web/** is embedded into the Go server.

- [ ] Preserve the existing clean information architecture unless testing shows a concrete reason to change it.
- [ ] Integrate pairing, device management and connection status without making the dashboard confusing.
- [ ] Keep scheduler and trigger controls aligned with the existing backend contract.
- [ ] Make disabled, paused, disconnected, unauthorised, busy, queued, skipped and failed states visually distinct.
- [ ] Ensure the UI never claims a sound played when the server merely accepted a request.
- [ ] Test widths around 320, 360, 390 px and tablet/desktop widths.
- [ ] Test portrait and landscape on mobile browsers.
- [ ] Test Android Chrome/Samsung Internet and iOS Safari where available.
- [ ] Check keyboard navigation, focus states, labels, accessible names and sufficient contrast.
- [ ] Ensure touch targets and file upload controls work on phones.
- [ ] Test long filenames, device names, error messages and empty states.
- [ ] Avoid adding unnecessary animation, visual clutter or hidden security state.

## 7. API safety and server resilience

- [ ] Review request body limits and validation for every endpoint.
- [ ] Test upload size/count/total storage limits under concurrent requests.
- [ ] Prevent path traversal and unsafe filenames for sound uploads/deletes.
- [ ] Test malformed JSON, wrong methods, missing fields and oversized bodies.
- [ ] Ensure update install/check paths cannot race or be triggered by unauthorised devices.
- [ ] Ensure security headers remain present and are appropriate for the dashboard.
- [ ] Ensure errors do not leak credentials, secrets, file-system paths or internal stack details.
- [ ] Ensure long polling/scans/timeouts do not leak goroutines or sockets.
- [ ] Review logs and activity data for unnecessary device/network information.

## 8. Tests, embedded assets and handoff

- [ ] Add tests for pairing creation, approval, denial, expiry, single-use, revocation and every protected endpoint.
- [ ] Add discovery tests for malformed and out-of-network advertisements.
- [ ] Add API regression tests for settings, commands, sound upload/deletion and update routes.
- [x] Run `go test ./...` (verified on the latest source head by GitHub Actions CI).
- [x] Run the Windows-aware static analysis and Windows x64 build checks (verified on the latest source head by GitHub Actions CI).
- [ ] After changing `web/`, run **scripts/sync-dashboard.ps1**.
- [x] Verify `web/` and `internal/server/web/` are byte-identical after synchronising (verified by the Windows package workflow on the latest source head).
- [ ] Test on physical Windows hardware and at least one second device on a separate network interface.
- [ ] Test a paired and an unpaired phone/browser separately.
- [ ] Update this checklist honestly and open a PR against main.
- [ ] Do not edit Developer 1's runtime/config paths or Developer 3's installer/site/workflow paths; coordinate dependencies in the PR.
- [ ] Do not expose the dashboard publicly or publish a release.

## Completion report required in the PR

State: threat model; pairing and approval flow; routes protected; credential storage and revocation behaviour; negative security tests; network/device tests; mobile dashboard tests; Windows host-approval validation; API changes needed from Developer 1; package outputs needed by Developer 3; remaining blockers.

## 9. Next-round execution record — 10 December 2026

The following records only work verified for this development round. The broader checklist above remains intentionally incomplete where physical validation, cross-developer integration or transport design is outstanding.

- [x] Replace the brittle session-role CSS substring assertion with a selector-rule declaration check that is independent of declaration order and insignificant whitespace. The test still requires the `.session-role` border declaration.
- [x] Add host-only route classification regression coverage for loopback + `localhost`, loopback + advertised `.local`, LAN + `localhost`, and LAN + advertised `.local`. Only the loopback + `localhost` case is accepted.
- [x] Make loopback/localhost dashboard sessions land directly on the host-only Devices view; LAN sessions continue to Overview/pairing. Canonical and embedded JavaScript copies match. Commits: [9344b34](https://github.com/blobbyofficial/fartclock/commit/9344b34ee3b54f729cd3eb50bce77acc5eb0c2d6), [2ebd677](https://github.com/blobbyofficial/fartclock/commit/2ebd6772b37feeed0e88647aaa9c9ed45a815965), [66148a8](https://github.com/blobbyofficial/fartclock/commit/66148a8875a056b90f8cbe660146f70d04a494a5).
- [x] Latest-head CI passed on commit `66148a8875a056b90f8cbe660146f70d04a494a5`: [run 48620724082](https://github.com/blobbyofficial/fartclock/actions/runs/48620724082). Unit tests, `go vet ./...`, Windows x64 compile and `go vet -unsafeptr=false ./...` passed.
- [x] Latest-head Windows package workflow passed on the same commit: [run 48620724140](https://github.com/blobbyofficial/fartclock/actions/runs/48620724140). Dashboard/embedded asset verification, tests and Windows-aware static analysis, application and Finder builds, Inno Setup, Setup.exe generation, installer verification and artifact upload passed.
- [x] Post the proposed playback-busy HTTP contract on [PR #3](https://github.com/blobbyofficial/fartclock/pull/3) for Developer 1 confirmation.
- [x] Post a LAN HTTPS/certificate-trust options analysis on [PR #5](https://github.com/blobbyofficial/fartclock/pull/5) for owner review.

### Still outstanding

- [ ] Do not add a dependency on `core.ErrPlaybackBusy` until the symbol is merged to `main` or a reviewed cross-branch dependency is agreed. Then implement HTTP 409 + `code: "playback_busy"` for play and preview, with a dashboard-specific message and regression tests.
- [ ] Merge PR #5 before PR #6 (or update PR #6 to include PR #5's dashboard landing change), then test the Manage devices tray action on a physical Windows host. PR #6 already contains the localhost command, but it is not merged or physically tested.
- [ ] Obtain owner approval for a TLS/trust design. No TLS implementation is included; current dashboard traffic is still plain HTTP and is not secure against on-path LAN interception.
- [ ] Prove the selected certificate/trust flow on Windows, Android Chrome/Samsung Internet and iOS Safari before enabling remote sessions over HTTPS by default.
- [ ] Verify Windows trust-store ACLs and pairing, revocation and reset on physical Windows hardware.
- [ ] Run the real network matrix (Wi-Fi/Ethernet, multiple hosts, mDNS blocked, DHCP changes, guest/client isolation) and real mobile viewport/browser tests.
- [ ] Keep PR #5 in draft and do not publish a release until its security and physical validation gates are complete.

**Verification limitation:** the commands above were run by GitHub Actions, not in a local checkout in this session. Passing automated builds do not demonstrate physical Windows, Android, iOS or network behaviour.

## 10. Current assignment progress — 10 December 2026

**Developer 2 next-round implementation progress: 85% complete.** This is an estimate of the assigned implementation, automated regression and proposal work, not a security-readiness or release-readiness score.

- [x] CSS regression test repaired without weakening its accessibility assertion; latest CI and Windows package workflows passed on source/test head `66148a8875a056b90f8cbe660146f70d04a494a5`.
- [x] Host-only Devices route and dashboard landing are aligned with Developer 1's tray action: loopback + `localhost` opens Devices; LAN/mDNS sessions remain remote and use the pairing gate. Four route-classification combinations are covered.
- [x] HTTPS/trust options compared and posted for owner review on PR #5. No unapproved TLS scheme has been shipped.
- [x] BUG-001 HTTP response contract proposed on PR #3: HTTP 409, stable `playback_busy` code and explicit not-started message for both play and preview.
- [ ] Implement and test the BUG-001 server/dashboard response. **Blocked on the runtime dependency:** current `main` (`4bd505b11a058dc4d0376ddf8396f1f027b30919`) does not export `core.ErrPlaybackBusy`; the symbol exists on `work/chat-1-runtime`, but PR #3 remains open and unmerged. Do not use brittle error-string matching or create an unreviewed branch dependency. Implement with `errors.Is(err, core.ErrPlaybackBusy)` once the symbol is on `main` or an explicitly reviewed dependency is agreed.
- [ ] Obtain owner decision on the HTTPS/trust proposal, then implement only an approved design with a demonstrated Windows + Android + iOS trust flow.
- [ ] Complete physical Windows host/tray/trust-store validation, paired/unpaired phone tests and the real network matrix when suitable hardware is available.

**Why this was 85%, not 100% at the 10 December checkpoint:** the independent code/test work, host-route handoff and transport proposal were complete. The remaining work then included runtime integration and owner/device verification. The 11 December closeout below supersedes that checkpoint: the plain-HTTP remote-control path now fails closed, while remote sessions remain unavailable until HTTPS is implemented.

## 11. Final source review — 10 December 2026

- [x] Review pairing/authentication, host-only route classification, dashboard dynamic rendering, WAV upload validation, discovery/DNS parsing and update coordination. No further confirmed defects were found in those reviewed paths; physical testing and fuzzing remain separate requirements.
- [x] Fix a settings/update-install race: serialize the install-state check and settings persistence under the same server mutex used by update start. Commit: [f07e433](https://github.com/blobbyofficial/fartclock/commit/f07e43381b246d79f98127ef7addba351a9d2f4e).
- [x] Add regression coverage that settings changes return HTTP 409 and leave the update channel unchanged while the installer is active. Commit: [93cd7b6](https://github.com/blobbyofficial/fartclock/commit/93cd7b603d3d986fbdb7114cc192f8f5cce8c4ac).
- [x] Verify the review fix with [CI run 48632283434](https://github.com/blobbyofficial/fartclock/actions/runs/48632283434) and [Windows package run 48632283530](https://github.com/blobbyofficial/fartclock/actions/runs/48632283530); both passed on source/test head `93cd7b603d3d986fbdb7114cc192f8f5cce8c4ac`.
- [ ] Implement playback-busy HTTP 409/dashboard feedback after `core.ErrPlaybackBusy` is available on main or an explicitly reviewed dependency. At this checkpoint it remains only on Developer 1's unmerged branch.
- [ ] Implement an owner-approved HTTPS/certificate-trust design and validate it on supported Windows/Android/iOS devices.
- [ ] Complete physical Windows ACL/tray/approval checks and real mobile/LAN network testing.


## 12. Main integration closeout — 11 December 2026

- [x] Integrate the security, networking, Finder and dashboard implementation into `main` via PR #5; merge commit `b19fff3826e198db1d1446428ce643036b345063`.
- [x] Make HTTP-only remote access fail closed at the server boundary: non-loopback controller API requests, pairing requests and pairing completion are rejected unless TLS is present; attempts to enable remote control over HTTP return a conflict. Host-management routes remain loopback-only.
- [x] Reflect transport availability in the Devices API and dashboard. On this HTTP-only build the remote-control controls are unavailable and the page explains that HTTPS is required.
- [x] Add regression tests for HTTP remote-enable, controller API, pairing request and pairing completion rejection. Positive-path pairing/authentication fixtures use HTTPS and the controller cookie asserts the Secure attribute.
- [x] Keep canonical `web/` dashboard files byte-identical to the embedded `internal/server/web/` copies.
- [x] Verify exact PR #5 head `ecd45b6850f80d7158f61622224fcab6998bc750`: CI run [48891484645](https://github.com/blobbyofficial/fartclock/actions/runs/48891484645) and Windows package run [48891484758](https://github.com/blobbyofficial/fartclock/actions/runs/48891484758) both passed.
- [x] Integrate the host-only Manage devices tray dependency through PR #6; merge commit `a983b925fef1800edb8132f9b33e2624f6668a32`. Physical tray use remains to be tested.
- [ ] Implement and validate a proper HTTPS listener and certificate/trust model before enabling remote pairing or phone-as-controller.
- [ ] Validate Windows trust-store ACLs, host approval/reset/revocation and the real Wi-Fi/Ethernet discovery matrix on physical machines. Mobile controller support remains deferred.

Earlier percentage estimates and unchecked planning items in this checklist are point-in-time planning records; they are not a statement that the integrated source is absent from `main`. The remaining unchecked items above are real manual/future-transport work, not branch-integration work.
