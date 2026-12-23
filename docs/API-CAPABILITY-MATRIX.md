# FartClock API capability matrix

**Implementation:** `internal/apicapability/routes.go`  
**Scope:** Victim host API and Villain loopback-local API  
**Status:** Merged into `development` on 21 December 2026 via [PR #19](https://github.com/blobbyofficial/fartclock/pull/19); Linux CI and the full Windows package workflow passed.

This document explains the trust boundaries encoded in the Go policy table. The code is the source of truth; route-registration parity tests fail when the Victim handler registry or Villain local route switch drifts from that table.

## Access classes

| Class | Meaning |
|---|---|
| `host-local` | Victim host computer only. Remote controller sessions must never receive these operations. |
| `remote-pairing` | Narrow onboarding/discovery routes. No controller credential is required, but remote use is HTTPS-only and pairing remains subject to source binding, verification-code comparison and explicit host approval. |
| `remote-controller` | Dedicated Victim HTTPS endpoint only, with a valid trusted-controller credential. The TLS certificate is pinned by Villain. |
| `controller-local` | Villain's own loopback server only, after its per-process browser session has been established. |

The Victim UI and static assets remain host-local. Villain does not serve the Victim UI: it serves its own interface from a loopback-only listener.

## Feature ownership

| Feature area | Owner | Villain capability | Boundary |
|---|---|---|---|
| Audio playback, WAV decoding, output-device handling and volume restoration | Victim | Request play, pause, resume and other allowed playback commands | Audio always executes on Victim; Villain never plays a second copy locally. |
| Timed schedule, quiet hours, global disable and global rate limits | Victim | Read and edit the host's schedule and limits | Values persist in Victim settings and affect the host computer only. |
| Keyboard, mouse, Windows session, idle/resume and selected-application triggers | Victim | Read and edit typed trigger settings, per-trigger sound overrides, cooldowns, idle threshold and application watch/exclusion lists | Trigger monitoring and event collection run on Victim. Villain does not monitor the controller computer or collect its input/activity. |
| Global sound selection and sound library files | Victim | Select, preview, upload and delete through the allow-listed remote sound operations | Sound files are validated and stored on Victim; Villain stores no duplicate host library. |
| Visual tint, volume protection and other playback effects | Victim | Read and edit host effect settings | Effects are applied on the computer that plays the sound. |
| Host tray, Windows startup registration and host-local dashboard | Victim | Not remotely configurable | These are local host lifecycle controls and remain host-only. |
| Host pairing approval, trusted-device inventory, rename/revoke, trust-store reset and host diagnostics | Victim | Request pairing and use only the trusted remote API after host approval | Approval, trust administration and sensitive diagnostics remain host-local. |
| Host identity, pairing requests and controller credential validation | Shared | Discover hosts, compare the TLS verification code and request approval | Villain initiates; Victim presents the request and a person at Victim approves it. |
| Saved hosts, protected controller credentials, scan/select/forget, local browser session and controller tray | Villain | Local-only management | These belong to the controller computer and are not endpoints on Victim. |
| Connection heartbeat and connected/offline/reconnecting presentation | Shared | Maintain a controller-owned heartbeat and display host liveness | Victim owns the live-session authority; Villain reports its own connection state. |
| Victim application updates | Victim | Check and install an authenticated host update through the remote update API | This updates Victim, not the Villain executable. |
| Villain executable, its local UI and its own process lifecycle | Villain | Operate the standalone controller | Updating/replacing Villain must remain a separate controller-package operation. |

The remote-operation column is implemented by the route allow-list below. An operation not listed as `remote-controller` or `remote-pairing` is not exposed to Villain. This table describes feature ownership; it does not claim that the separate physical two-PC acceptance tests have passed.

## Victim API

| Route | Method | Access |
|---|---|---|
| `/api/state` | GET | remote-controller |
| `/api/heartbeat` | POST | remote-controller |
| `/api/settings` | POST | remote-controller |
| `/api/command` | POST | remote-controller |
| `/api/sounds` | GET, POST | remote-controller |
| `/api/sounds/{name}` | DELETE | remote-controller |
| `/api/update/check` | POST | remote-controller |
| `/api/update/status` | GET | remote-controller |
| `/api/update/install` | POST | remote-controller |
| `/api/logout` | POST | remote-controller |
| `/api/connect` | GET | remote-pairing |
| `/api/pair/request` | POST | remote-pairing |
| `/api/pair/complete` | POST | remote-pairing |
| `/api/pair/cancel` | POST | remote-pairing |
| `/api/host/devices` | GET | host-local |
| `/api/host/devices/rename` | POST | host-local |
| `/api/host/diagnostics` | GET | host-local |
| `/api/host/activity/clear` | POST | host-local |
| `/api/host/startup` | GET, POST | host-local |
| `/api/host/remote-control` | POST | host-local |
| `/api/host/pairings/approve` | POST | host-local |
| `/api/host/pairings/deny` | POST | host-local |
| `/api/host/devices/revoke` | POST | host-local |
| `/api/host/devices/revoke-all` | POST | host-local |
| `/api/host/reset` | POST | host-local |

`/api/logout` is a dedicated `HostClient.Logout` operation and is intentionally excluded from Villain's generic proxy allow-list.

## Villain local API

Every route below is `controller-local`; none is a Victim API route and none may be proxied to a host.

| Route | Method |
|---|---|
| `/api/local/status` | GET |
| `/api/local/heartbeat` | POST |
| `/api/local/scan` | POST |
| `/api/local/select` | POST |
| `/api/local/pair/start` | POST |
| `/api/local/pair/confirm` | POST |
| `/api/local/pair/check` | POST |
| `/api/local/pair/cancel` | POST |
| `/api/local/disconnect` | POST |
| `/api/local/forget` | POST |
| `/api/connect` | GET |
| `/api/logout` | POST |

## Fail-closed rules

- A non-host request to an unlisted Victim `/api/` route receives 404; it does not inherit authenticated controller access.
- A known route with an unlisted HTTP method receives 405.
- A remote host-local operation receives 403.
- Remote pairing is denied on plain HTTP.
- Remote controller operations require the dedicated HTTPS endpoint, remote control to be enabled, and a currently valid trusted-controller credential.
- Villain's local API requires a loopback peer, the expected loopback Host header, a valid local session cookie and a same-origin request for mutations.
- The controller client independently permits only the explicit remote-controller operations and validates sound item names.
- The matrix is not a substitute for transport checks, TLS pin verification, authentication or handler-level input validation. It provides an explicit capability boundary in addition to those controls.

## Regression coverage

- Matrix entries are unique and every route has an explicit access class and method set.
- Victim HTTP handler registrations must exactly match the Victim matrix.
- Villain local route handlers must exactly match the Villain matrix.
- The generic controller proxy allow-list must exactly match the remote-controller capabilities, excluding the dedicated logout operation.
- Tests cover host-only/pairing/controller separation, unknown routes, methods, prefix matching and defensive copies of the policy data.
