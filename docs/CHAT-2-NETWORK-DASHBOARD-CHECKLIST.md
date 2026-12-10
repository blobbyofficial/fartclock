# Developer 2 — Security, networking, Finder & dashboard checklist

**Owner:** Chat 2  
**Branch:** `work/chat-2-network-dashboard`  
**Checklist status:** Not started as a dedicated workstream  
**Primary scope:** `internal/server/`, `internal/discovery/`, `cmd/fartclock-finder/`, dashboard structure/JavaScript in `web/` and generated `internal/server/web/` (excluding Developer 4's CSS and UI icon paths), and tests in those packages.

Read **docs/MULTI-CHAT-DEVELOPMENT-PLAN.md**, **docs/PROJECT-READINESS-CHECKLIST.md**, **docs/DEVELOPMENT-STATUS.md** and **SECURITY.md** before starting.

## 1. Host-only alpha security boundary

The first alpha is host-only. The local dashboard is used on the FartClock computer. Remote pairing, remote API control and phone-as-controller are deferred until a workable HTTPS/certificate-trust model is implemented and tested. Plain HTTP is not an acceptable temporary transport for reusable controller credentials.

- [ ] Ensure remote pairing and every remote control/API route are disabled or fail-closed in the alpha build.
- [ ] Preserve local Host/Origin validation, DNS-rebinding protections, local-peer restrictions, request validation and safe upload handling.
- [ ] Keep local dashboard operations reliable and ensure busy playback/error responses are clear.
- [ ] Keep Finder discovery-only; discovery must never grant control.
- [ ] Document current local-only security boundaries accurately.
- [ ] Keep the HTTPS/certificate proposal and remote pairing design as **DEFERRED — FUTURE UPDATE**. Continue unrelated alpha work rather than waiting for certificate UX.
- [ ] Do not defer security vulnerabilities, unauthorised local access, credential leakage or unsafe file operations.

## 2. Host/device management experience — future update except local diagnostics

Remote device pairing, approvals, controller listing and revocation are not part of the host-only alpha. Do not expose these controls as active alpha functionality. Preserve only local host diagnostics or settings that are independently useful and safe.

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

## 3. API and dashboard contract — derive from committed runtime source

Developer 1 owns the runtime and settings model; Developer 2 owns the server and dashboard.

- [ ] Derive dashboard trigger fields from the committed config/runtime source. Do not contact Developer 1 directly. Do not expose controls for runtime fields that are not implemented; use the last-resort repository handoff process only if an essential contract is genuinely missing.
- [ ] Derive playback busy/rejected/completed states from the committed runtime behaviour, especially for BUG-001. Do not imply requests are queued when the runtime rejects them.
- [ ] Do not edit `internal/config/` or `internal/core/`. Keep the server's field expectations and validation explicit in your own source/tests. Do not contact Developer 1; use the last-resort handoff note only if an essential interface is genuinely missing.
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
- [ ] Use the Finder executable names and output paths already committed in the repository and Developer 3's published package workflow. Do not contact Developer 3 directly.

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
- [ ] Run `go test ./...`.
- [ ] Run the Windows-aware static analysis and Windows x64 build checks.
- [ ] After changing `web/`, run **scripts/sync-dashboard.ps1**.
- [ ] Verify `web/` and `internal/server/web/` are byte-identical after synchronising.
- [ ] Test on physical Windows hardware and at least one second device on a separate network interface.
- [ ] Defer paired/unpaired phone-browser tests until the HTTPS/certificate-trust future update. For alpha, verify remote controller access is disabled/fail-closed.
- [ ] Update this checklist honestly and open a PR against main.
- [ ] Do not edit Developer 1's runtime/config paths or Developer 3's installer/site/workflow paths. Do not use PR comments for inter-developer coordination; only a genuinely blocking dependency may use one concise note under docs/developer-handoffs/ as a last resort.
- [ ] Do not expose the dashboard publicly or publish a release.

## Completion report required in the PR

State: host-only security boundary; routes and local-peer protections; upload/request safety tests; discovery-only behaviour; local dashboard tests; Windows/network tests completed/not completed; confirmation that remote control is disabled/fail-closed; deferred HTTPS/pairing/mobile-control items; remaining blockers.

## Release scope and blocker handling

**First alpha:** host-only dashboard on the FartClock computer. The first alpha does not offer phone-as-controller or remote LAN control.

- [ ] Ensure remote pairing and every remote control/API route are disabled or fail-closed in the alpha build.
- [ ] Do not treat HttpOnly/SameSite cookies as a substitute for HTTPS; do not ship remote control over plain HTTP.
- [ ] Keep local Host/Origin/subnet protections, request validation, upload safety and discovery hardening in scope.
- [ ] Keep Finder discovery-only. Discovery must never imply permission or grant control.
- [ ] Complete the local dashboard's busy-playback feedback and other core usability/error states.
- [ ] Keep the HTTPS/certificate-trust proposal as **DEFERRED — FUTURE UPDATE**. Do not let cross-platform certificate UX block unrelated host-only work.
- [ ] Defer remote pairing, remote sessions, mobile browser control and their full network/device QA until secure transport is available.
- [ ] Do not defer vulnerabilities, unauthorised local access, credential leakage, unsafe uploads or other critical security defects.
