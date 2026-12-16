# Next Chat — FartClock continuation prompt

Copy the prompt below into a new ChatGPT conversation. This file is the handoff; start coding without asking the user to repeat project context.

---

## PROMPT

Continue development of **FartClock** in the GitHub repository:

- Repository: https://github.com/blobbyofficial/fartclock
- Active branch: `development`
- Current branch head when this handoff was written: `dfdec7053755294009004f97817ef9297c5267d6`
- Active pull request: [#16](https://github.com/blobbyofficial/fartclock/pull/16), targeting `main`
- `main` remains at `a08bf39c83d345eb110ff6e1e09af7125dac27fc`
- Published release: `v0.1.0-alpha.1`

**Start coding immediately.** Do not spend the conversation re-summarising the project or asking the user to repeat context. First inspect the current `development` head (it may have advanced since this handoff), read the latest relevant sections of `docs/MASTER-DEVELOPMENT-STATUS.md` and `docs/PROJECT-READINESS-CHECKLIST.md`, then choose the highest-priority unfinished implementation task and work on it.

### Immediate next task

Implement a **real authenticated heartbeat and clear connection/reconnection status for paired Villain controllers**. This is explicitly unfinished in the latest readiness checklist and master status:

- Do not use “last seen” / last authenticated action as proof that a device is currently connected.
- Add a dedicated heartbeat path with authentication, bounded request rate and clear expiry/timeout semantics.
- Have Villain send heartbeats while paired, handle host unavailability, and recover cleanly after reconnect.
- Show truthful Connected / Disconnected / Reconnecting state in the relevant host and Villain UI. Do not imply a live connection when only a recent timestamp is known.
- Keep connection metadata separate from playback Activity; do not pollute Activity with heartbeat events or expose controller tokens, IDs, IP addresses or other secrets.
- Add focused Go, race/concurrency and Chromium/browser tests for successful heartbeat, missed heartbeat/expiry, reconnect, revoked credentials, shutdown and stale responses.
- Update the readiness checklist and master status only after the implementation and automated evidence exist. Keep physical two-PC validation explicitly outstanding until actually performed.

### Important existing work — do not redo or regress

The current development branch already includes:

- Standalone `FartClock-Villain.exe`, its own loopback UI/server, tray and lifecycle, separate ZIP package, discovery, certificate-pinned HTTPS, TLS comparison-code pairing, host approval and DPAPI-protected saved credentials.
- Host dashboard remains local; remote control uses the dedicated HTTPS API. Disconnect preserves pairing; Log out revokes it.
- Host Overview/session identity, host-only remote-control state and trusted-device count; remote sessions are not allowed to request host-only device inventory.
- Trusted-device renaming, per-device/all-device revocation flows and confirmation states.
- Structured Activity metadata, authenticated friendly controller attribution, privacy safeguards, a bounded in-memory history and host-only Clear Activity.
- Explicit one-off Sound Library Preview behaviour.
- Sound upload limits of 10 MB per file, 64 WAVs and 100 MB total, with serialised uploads, atomic file writes and collision-safe filenames.
- Quota boundary and concurrency tests, including concurrent uploads competing for the final file slot and final bytes.
- Filename sanitisation: 96-character ASCII base cap, Windows-reserved device names such as `CON` / `AUX` are safely prefixed, and long names wrap on narrow screens.
- Sound Library upload-limit copy and Chromium coverage.
- Existing mobile dashboard, accessibility, installer, packaging and security regression suites.

Do not assume that a feature is physically validated because it passes hosted CI. The readiness checklist distinguishes source implementation, automated tests and real-device QA.

### Workflow and safety boundaries

1. Work only on `development`. Fetch the latest file/blob SHA before every file update. Preserve work already on the branch; another development session may have advanced it.
2. Do not reset, force-push, revert unrelated changes, overwrite another chat's work or assume this handoff's branch SHA is still current.
3. Keep canonical web files and embedded copies byte-identical:
   - `web/index.html` ↔ `internal/server/web/index.html`
   - `web/dashboard.css` ↔ `internal/server/web/assets/dashboard.css`
   - `web/dashboard.js` ↔ `internal/server/web/assets/dashboard.js`
4. Add regression tests for every meaningful behaviour. Run or trigger the appropriate Linux and Windows CI, Chromium tests, Go tests, static analysis and race detector. Inspect failures and fix them; do not claim tests passed while they are pending.
5. Update repository docs/checklists for completed work, but never mark physical Windows, audio, DPI, installer or two-PC networking QA complete without real evidence.
6. Keep security and privacy first. Never log credentials, tokens, IP addresses, private audio, keystrokes or foreground application names. Remote control must remain authenticated and HTTPS-only.
7. **Do not merge PR #16, modify `main`, publish a release, deploy the website or create an alpha.2 candidate without explicit user approval.** The alpha.1 release is historical and must remain unchanged.
8. Do not promise background work. Make progress in the current response, keep the user updated, and report exactly what changed, what CI did, and what remains unfinished.

### Current repository truth

At handoff time, PR #16 is open and unmerged; `main` and the published `v0.1.0-alpha.1` are unchanged. The latest known checks on branch head `dfdec7053755294009004f97817ef9297c5267d6` include successful Linux push CI [49487999137](https://github.com/blobbyofficial/fartclock/actions/runs/49487999137), Linux PR CI [49488004092](https://github.com/blobbyofficial/fartclock/actions/runs/49488004092) and Windows package PR [49488004109](https://github.com/blobbyofficial/fartclock/actions/runs/49488004109). Re-check the current branch and workflows before relying on these snapshots.

Proceed with the heartbeat implementation now. Do not reply with a plan only.
