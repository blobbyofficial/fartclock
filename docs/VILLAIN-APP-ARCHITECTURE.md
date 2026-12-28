# FartClock Villain — Standalone Controller Architecture

**Status:** Implemented in source on `development`; Linux and Windows hosted CI pass on the current PR head. Physical two-computer and Windows UI/network QA remain outstanding.
**Working branch:** `development`
**Related product:** The existing FartClock host (the “Victim” application).

## Product requirement

The Villain must be a real, separately distributed and independently launched Windows application. It must not depend on opening or loading the Victim's dashboard, and the Victim must not serve the Villain's interface. The Villain owns its process, interface, local state, host discovery, connection lifecycle, saved devices and controller credentials.

The intended experience is comparable to the host application: a dedicated Windows app with its own tray/window lifecycle and a complete control interface. Its interface may use the same local-dashboard technology as the host, but all UI assets and the local UI server must be packaged with and run on the Villain PC. The browser, when used as the rendering surface, connects only to the Villain's loopback server.

## Application boundaries

### Victim / host

- Runs the existing FartClock playback engine, scheduler, input triggers, sound library and Windows integrations.
- Keeps its current dashboard and host-management UI local to the host computer.
- Exposes remote controller APIs only through a dedicated HTTPS listener.
- Owns the pairing trust store, approval/denial, remote-control enable switch and immediate device revocation.
- Never accepts remote control over plain HTTP.
- Remains independently usable if no Villain is installed or connected.

### Villain / controller

- Ships as a distinct `FartClock-Villain.exe` package and launches independently of the host.
- Discovers FartClock hosts on the local network and displays their names, versions and connection status.
- Provides its own connection, pairing, overview, playback, schedule, triggers, sound-library and screen/audio controls.
- Serves its own bundled UI from a loopback-only local endpoint, opened in the controller computer's system browser. It is a distinct Windows process/tray app, not an embedded WebView window. It proxies a narrow, explicit API allow-list to the selected host; it does not proxy arbitrary URLs or expose an open proxy.
- Stores the selected host identity, certificate pin and controller token in a per-user protected vault. On Windows, use DPAPI; never store controller tokens in browser local storage, a plaintext JSON file or the executable.
- Provides clear disconnect, forget-device and sign-out/revoke behaviour. Revoking on the host must immediately make subsequent requests fail.

## Secure connection and pairing

The published `0.1.0-alpha.1` remains host-only and does not gain remote control retroactively. The current development implementation keeps the host dashboard on its local HTTP listener and adds a separate HTTPS API listener. Hosted CI passes; the transport and app still need physical two-computer QA before a later release.

1. Keep the host dashboard on its existing local-only HTTP listener. Add a distinct HTTPS listener for remote APIs on a separately documented port (initial target: TCP 47823; retain UDP discovery on 47822).
2. Generate a per-installation ECDSA P-256 TLS certificate and private key on the host, persist them in the host's per-user data directory, and reuse them across restarts. Protect the private key with the user's Windows data-directory ACLs. Do not silently replace an unreadable or mismatched identity.
3. Include a validated stable host DNS identity and HTTPS port in the local discovery advertisement. The controller must still validate the source address and must never trust a host/IP supplied only inside an untrusted discovery payload.
4. During first pairing, the controller may establish a provisional TLS connection only to run the explicit verification flow. The host and controller independently derive an eight-character comparison code (displayed as four characters, a hyphen, then four characters) from that TLS session's exporter and the pairing request ID. The app must show the same code on the Villain and in the host's local pending-pairing view.
5. The Villain must require the user to confirm that the codes match before it polls for approval/completes pairing. A mismatch must never be accepted; it may be re-entered before expiry, but no pairing completion request is sent until the code matches.
6. The person at the host must still explicitly approve the named pending controller on the local host UI. Discovery or a matching code alone grants no access.
7. On successful pairing, the controller pins the exact host certificate fingerprint and saves the controller token using DPAPI. Every later TLS connection must validate the pinned certificate and expected host identity; a changed certificate requires a new explicit trust/pairing flow.
8. The host stores only a hash of the controller token, as it does today. The host's remote-control switch defaults off; disabling it or revoking a device must invalidate access immediately.
9. Use TLS 1.2 or newer, bounded request/response sizes, explicit API timeouts, same-subnet restrictions, strict Host/Origin checks and no-store responses. Do not expose a listener to the public internet or recommend port forwarding.

## Local Villain UI boundary

- Bind only to loopback, preferably an ephemeral port.
- Generate a fresh random local capability token per process and require it on every state-changing local UI API request.
- Validate the Host and Origin against the exact local origin; send no permissive CORS headers.
- The local API exposes only named operations (discovery, select host, pairing, state, settings, commands, sound upload/delete and logout). It does not accept arbitrary target URLs or arbitrary proxy paths.
- Keep controller credentials exclusively in the app process and protected vault. The browser receives neither the host token nor the certificate private key.
- The app must show which host is selected and provide an obvious sign-out/disconnect action. A connection failure must not fall back to insecure HTTP.

## Authenticated live connection state

The standalone Villain process sends a dedicated authenticated heartbeat to the host over its already pinned HTTPS connection every 10 seconds. The host accepts heartbeats only for an unexpired trusted controller while remote control is enabled. Live timestamps are held in memory and expire after 30 seconds; they are not written to the persistent last-seen activity field. The host Devices page therefore distinguishes a live controller from a device that merely made a recent request.

The Villain's local service owns the heartbeat worker, so the connection indicator continues updating when the local browser tab is closed. A four-second request timeout prevents a stalled network from holding up the worker. The UI distinguishes connecting/reconnecting from offline, and credential rejection returns the controller to its pairing gate. These source-level protections still require physical two-PC Windows/network QA, including sleep/resume and firewall changes.

## Distribution decision — portable ZIP

**Decision (22 December 2026): keep Villain as a portable ZIP for the initial standalone release; do not add a second Windows installer at this stage.**

This fits the current architecture: Villain is a per-user desktop process with no Windows service, driver, machine-wide integration or administrator-only operation. Its DPAPI-protected controller vault and logs live separately under the current user's configuration directory, so replacing or removing the program files does not have to alter saved controller data. A second installer would duplicate lifecycle and rollback machinery without currently providing a required host capability.

The supported portable workflow is documented in [the package README](VILLAIN-PORTABLE-README.txt), and that same `README.txt` is included in each Villain ZIP. It covers extraction into a stable per-user folder, Start Menu/Desktop shortcuts, manual in-place ZIP updates, ordinary program removal, optional local-data removal, and the important distinction between deleting a local credential and revoking host-side trust.

- Install into `%LOCALAPPDATA%\\Programs\\FartClock\\Villain`; no administrator access is required.
- Create shortcuts manually; the ZIP itself does not add registry entries or a startup task.
- Offer optional **Start Villain when I sign in**, disabled by default. It is a per-user HKCU Run value named `FartClock Villain`, separate from Victim's `FartClock` entry. The command uses the installed executable path with `--background`, so Villain creates its tray/local service without automatically opening a browser. The setting is controllable from the local Startup page and the tray menu; no administrator access is required.
- Updates are manual: exit Villain and replace the package files at the same path. The existing shortcut and separately stored vault remain intact; the optional Run entry continues to point to the stable executable path.
- The Villain Updates page is a remote host-management surface: it checks and installs updates for the selected Victim host only. It must label the host version and must not imply that it updates Villain locally. Villain's own release channel is the separate manual ZIP workflow in `VILLAIN-PORTABLE-README.txt`.
- Removing the application deletes its folder and shortcuts. Users must disable the Villain Run entry first so Windows does not retain a stale path. User data is retained by default; local vault removal is an explicit separate step.
- Deleting the Villain vault does not revoke approval on a Victim host. The host owner must revoke it, or the controller must use Log out while connected.
- Automatic Villain updating is not part of this distribution decision. Optional start-at-sign-in is implemented but remains off until the user explicitly enables it.

Revisit the decision if the product later needs machine-wide deployment, managed start-at-sign-in, signed automatic updates, or an installer-based support experience. Any change must update the ZIP/installer contract and its lifecycle tests together.

## Packaging and release

- Replace the discovery-only Finder product identity with the standalone Villain controller identity.
- Build and test host and Villain as separate executables.
- The Victim installer must contain only Victim files. The Villain package must contain only Villain files and its required icon/assets.
- Release metadata, website labels, filenames, versions and checksums must consistently use “Villain” rather than “Finder” once the implementation is actually ready.
- Do not make the website advertise remote control as available until the secure listener, pairing, controller UI, package and second-device tests pass.

## Implementation order and acceptance gates

The first four source slices are now present on `development`: host TLS identity/listener and discovery metadata; TLS-exporter pairing display and approval; the Villain executable, tray, local UI server and DPAPI vault; and an explicit host API allow-list. The Windows package workflow now emits a separate `FartClock-Villain.zip`. CI does not replace physical validation. The remaining gate is manual testing on two real Windows PCs, including TLS mismatch/revocation, offline/reconnect behaviour, firewall profiles, install/update/uninstall and accessibility.

1. **Host TLS identity/listener:** certificate creation/recovery, distinct HTTPS listener, secure API gating, discovery metadata, host-side fingerprint/code display.
2. **Controller security/client:** validated discovery, provisional TLS pairing, exporter-code comparison, certificate pinning, DPAPI vault, revocation handling.
3. **Standalone Villain application:** its own process/tray/local UI server, bundled UI, connection picker, local-origin/CSRF boundary and no Victim dashboard dependency.
4. **Control parity:** map existing allowed host API capabilities into the Villain UI; handle reconnect, timeouts, offline hosts, upload errors and host shutdown.
5. **Packaging/QA:** separate package and checksum tests, installer/package smoke tests, network security regressions, physical two-PC pairing/revocation tests and UI accessibility checks.

### Must remain true

- The host user stays in control and must explicitly enable remote control and approve every new controller.
- A discovered host is not an authorised host.
- A same-LAN address is not sufficient authorisation.
- Plain HTTP never carries remote controller credentials or commands.
- A stale certificate, revoked token, failed pin check or mismatched verification code fails closed.
