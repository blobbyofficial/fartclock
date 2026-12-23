# FartClock public alpha release gate

> **Published `0.1.0-alpha.1` scope:** the first alpha shipped the Windows host and its local dashboard only. Its legacy Finder companion is discovery-only and remote control is unavailable in that release. The published alpha is unchanged.

**Current development update (23 December 2026):** PR [#16](https://github.com/blobbyofficial/fartclock/pull/16) implements the separate Villain controller, dedicated host HTTPS API, certificate pinning, TLS-exporter pairing verification, host-side approval, DPAPI-protected controller vault, authenticated heartbeat and separate `FartClock-Villain.zip`. Its latest source head is `9f5ec64bce84e38304ad8f772890575f048ec1cb`. All four hosted checks passed on that exact head: Linux push [51171336889](https://github.com/blobbyofficial/fartclock/actions/runs/51171336889), Windows package push [51171336901](https://github.com/blobbyofficial/fartclock/actions/runs/51171336901), Linux PR [51171355228](https://github.com/blobbyofficial/fartclock/actions/runs/51171355228) and Windows package PR [51171355220](https://github.com/blobbyofficial/fartclock/actions/runs/51171355220). Coverage includes website/dashboard/Villain Chromium tests, Go unit tests, static analysis, race detection, Windows x64 build/vet, native Windows packaging, icon parity, fresh-install/upgrade/uninstall smoke tests and release-package checks. The host-only dashboard denial now directs remote users to launch Villain; a regression test covers that exact response. The first test attempt exposed a test-harness setup error (the outer subnet guard ran before the dashboard authorization gate); the test was corrected and all four checks passed on the final head. The Windows CI artifact from run [51171336901](https://github.com/blobbyofficial/fartclock/actions/runs/51171336901), artifact ID `17595011998`, contains Setup.exe, Villain.zip and SHA256SUMS.txt; both package hashes were independently checked against the checksum file. It is a `0.0.0-dev` build artifact, not a public release candidate. Two-physical-Windows-PC QA is still outstanding and must pass before the next preview release. The eight proposed extra triggers remain deferred.



**Corrected release status (23 December 2026):** The installed `v0.1.0-alpha.2` build is still the old host-only implementation. The `v0.1.0-alpha.2` tag resolves to the same HTTP-only source as `main`: `internal/server/web/index.html` still disables remote control because HTTPS is unavailable; `internal/server/auth.go` still returns the old host-only HTTP dashboard denial; `cmd/fartclock/main_windows.go` has no HTTPS listener; and the tag does not contain `internal/server/tls_identity.go`, `internal/controller/client.go` or `cmd/fartclock-villain/main_windows.go`. The working HTTPS/Villain implementation exists on PR #16's `development` branch, but PR #16 is not merged. Do not try to replace or reuse the existing alpha.2 tag. Once PR #16 passes its final checks, is reviewed and merged, and real two-PC testing is complete, the next version must be `0.1.0-alpha.3` (tag `v0.1.0-alpha.3`). Since alpha.1 is already published and alpha.2 has an existing tag, the first-alpha-only `ALPHA-TESTING-DEFERRED` exception cannot be used; alpha.3 requires the explicit `WINDOWS-TESTED` acknowledgement supported by actual physical validation. Complete two-PC discovery, successful pairing and mismatch rejection, certificate-change/pin rejection, host approval/denial, remote playback/settings, disconnect/reconnect, remote-control disable, individual/revoke-all/logout, firewall profiles, and install/upgrade/uninstall checks. Then run the owner-only release workflow from the merged default-branch head in `prepare` mode, inspect the exact candidate artifact and provenance, and start a separate `publish` run with that preparation run ID and the exact `PUBLISH` confirmation. Preparation does not publish; publishing creates the GitHub prerelease, updates the preview feed and then runs the Pages deployment job. The `github-pages` environment approval gates website deployment after the GitHub release/feed update, not the GitHub release itself.


**Updater channel correction (23 December 2026):** The published alpha.2 build inherited `stable` as its default update channel, even though alpha releases are published only to `preview`. The stable feed is deliberately `published: false`; the checker treated that valid but empty feed as a successful no-update result, and the dashboard misleadingly displayed “up to date”. This is why alpha builds could silently miss later alpha updates unless the user manually selected Preview. Development now selects Preview by default for prerelease builds unless a channel choice was explicitly saved, migrates the old implicit Stable default for alpha builds, preserves explicit Stable/Preview choices, marks an unpublished feed as unpublished in the API, explains this state in the UI, and sends no-cache headers when checking the feed. Config, updater and server regression tests cover the migration, explicit override, feed status and cache policy. Alpha.2 itself cannot receive this source fix through its updater because it is already checking the stable feed; install alpha.3 manually once it has passed release gates. After that, alpha3-and-later preview updates will be discoverable through the Preview feed by default.\n\n**Deployment approval detail:** the `github-pages` environment is referenced by the later `deploy-site` job, after the release job has published the GitHub release and updated the update-feed file on `main`. The environment's required-reviewer approval therefore gates the website deployment, not publication of the GitHub release assets. If that approval is rejected or remains pending, the release may already exist while the updated site/feed is not yet live. With **Prevent self-review** enabled, GitHub does not let the workflow initiator approve their own deployment—even if they are a required reviewer. Enable that setting only when a second trusted reviewer is available; otherwise leave it disabled for a sole-owner project. [GitHub's documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments#required-reviewers) confirms this behaviour.

**Current release-workflow verification (13 December 2026):** The two-stage owner-only release workflow implementation at `09b23d6` passed Linux/Windows push and PR CI ([49126760622](https://github.com/blobbyofficial/fartclock/actions/runs/49126760622), [49126760616](https://github.com/blobbyofficial/fartclock/actions/runs/49126760616), [49126767336](https://github.com/blobbyofficial/fartclock/actions/runs/49126767336), [49126767343](https://github.com/blobbyofficial/fartclock/actions/runs/49126767343)). `prepare` builds an unpublished candidate (Setup.exe, Finder.zip, checksums, updater manifest, release notes and provenance) and cannot publish or deploy. A separate `publish` run must identify that successful owner-run preparation, use matching version/channel/testing acknowledgement, include `PUBLISH`, download the exact candidate with pinned `actions/download-artifact` v8.0.2 and `digest-mismatch: error`, and revalidate provenance, each file hash, package/version, manifest and notes. The release tag is targeted to and verified against the exact reviewed candidate commit. Pages deployment is skipped for preparation and only follows successful publication. PR #15 is merged. `main` is currently at `a08bf39c83d345eb110ff6e1e09af7125dac27fc`. `main` is currently unprotected and the repository has no rulesets; the owner must configure the branch ruleset described in [REPOSITORY-SETUP.md](REPOSITORY-SETUP.md). The `github-pages` environment reviewer setting remains unverified. It gates Pages deployment after the GitHub release assets/feed update, not release asset publication itself. `v0.1.0-alpha.1` has been published. No `v0.1.0-alpha.2` candidate has been prepared; PR #16 has not been merged or released.

**Shared icon/audio status (13 December 2026):** The website FartClock icon remains canonical across host, Villain, installer and website assets. On development, all SVG copies embed the exact 256px PNG frame from the canonical ICO; the asset gate compares that artwork, and the Windows build now extracts the native PE icon resources from both Host and Villain executables and verifies their image bytes against the ICO. Current PR #16 Windows package PR [49161551492](https://github.com/blobbyofficial/fartclock/actions/runs/49161551492) and push [49161547103](https://github.com/blobbyofficial/fartclock/actions/runs/49161547103) passed this check on `83821c8`. The release workflow is also guarded to use the same icon-verifying build script. Linux push [49161547115](https://github.com/blobbyofficial/fartclock/actions/runs/49161547115) and PR [49161551491](https://github.com/blobbyofficial/fartclock/actions/runs/49161551491) also passed after the controller cleanup and tray fixes. The published alpha.1 has not been changed. Four creator-supplied SFX WAVs are committed in `assets/sound-library/` as mono 22.05 kHz PCM-16. Fart 1 is the intended embedded default; `assets/default.wav`, `internal/builtins/default.wav` and `Fart 1.wav` are byte-identical. Asset commit [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a). The Windows package workflow enforces `check-assets.ps1 -RequireSoundLibrary`. The original creator-WAV package lifecycle passed on [Windows run 49114801982](https://github.com/blobbyofficial/fartclock/actions/runs/49114801982); the subsequent owner-guard hardening also passed paired Linux [49116458567](https://github.com/blobbyofficial/fartclock/actions/runs/49116458567) and Windows [49116458556](https://github.com/blobbyofficial/fartclock/actions/runs/49116458556) CI on `909da0f`. The latter Windows run again passed the real creator-WAV asset gate and installer lifecycle. These are hosted automation results; physical playback/listening/audio-device QA remains deferred until after the first preview and is required before stable.

**First preview-alpha sequencing decision (12 December 2026):** physical Windows, second-device and manual runtime QA will be completed after the first preview-alpha publication. This is an explicit owner-directed deferral, not a passed test or a claim that the build is validated. The release workflow permits this only when the exact `ALPHA-TESTING-DEFERRED` acknowledgement is supplied for a `preview` release. A stable release must use `WINDOWS-TESTED` and complete the outstanding QA. Do not weaken the host-only HTTP security boundary.

Before the first preview alpha, all source-level security restrictions, automated CI/package checks, package integrity, release/site metadata and explicit owner approval remain required. The physical checks listed below remain open and must be completed immediately after publication; do not mark them passed or describe the alpha as validated.

## Historical CI evidence — PR #4

The following items are historical evidence from the original host-only/Finder packaging pipeline. PR #16 replaces the discovery-only Finder companion on development with the standalone Villain controller ZIP; the next candidate must use the current Villain package, not copy the old artifact. These automated checks do not replace post-publication physical QA or explicit owner approval:

- Historical baseline: Windows CI built the host-only Setup.exe and a separate legacy Finder ZIP with a matching VERSION.txt. On current development, PR #16 builds a separate Villain ZIP instead.
- The Windows-hosted installer smoke test performs a fresh install, same-AppId reinstall/upgrade, legacy Finder cleanup, startup/shortcut checks and uninstall; settings/sounds sentinel files survive ordinary uninstall.
- The smoke test also verifies uninstall is refused while a separate process holds the `FartClock.SingleInstance` named mutex, preserving host files, shortcut and startup registration. It releases the mutex and then completes normal uninstall; a physical test with the actual tray process is still required.
- Historical artifact [16677640345](https://github.com/blobbyofficial/fartclock/actions/runs/49116458556/artifacts/16677640345) was downloaded and inspected. It contains only Setup.exe, the legacy Finder.zip and SHA256SUMS.txt, with matching package hashes. Its version is `0.0.0-dev`, so it is not a publishable preview and must not be reused for the next candidate.
- CI tests exercise stable and preview manifest generation, exact package-byte hashing and rejection of malformed/tampered manifest values. The Windows package workflow generates and validates a preview manifest candidate from the actual Setup.exe without publishing a release or update feed. Before a future manifest commit, the release workflow checks GitHub's published release tag/channel and confirms exactly the expected three uploaded assets, URLs and byte sizes. This does not replace verification against a real approved release.

The actual public release must still be rebuilt and revalidated using the owner-selected alpha version and the exact release assets. The creator default WAV is already selected and committed; no further audio import is required. Clean-machine and standard-user testing remains mandatory.

## Downloaded Windows CI artifact audit — 13 December 2026

Source run: [Windows package CI 49116458556](https://github.com/blobbyofficial/fartclock/actions/runs/49116458556), commit `909da0f07e84d5d1e40c7e7160f880c77c180fc6`. Artifact: [FartClock-Windows-x64, ID 16677640345](https://github.com/blobbyofficial/fartclock/actions/runs/49116458556/artifacts/16677640345), 10,150,564 bytes. GitHub's artifact digest and the downloaded ZIP's SHA-256 both equal `3255d95804415e056818aa97d090cf24edc435a00cc7520492a8ed8c12e8bea3`. The artifact is retained by GitHub until 13 March 2027 13:38 UTC.

The outer ZIP contains exactly three files:

| File | Bytes | SHA-256 |
|---|---:|---|
| `FartClock-Setup.exe` | 7,966,684 | `e872180b4a9e63ae3ec5e47df2d0a156dc94eb84fc73aa46ad4fcbb8e6ba8ffb` |
| `FartClock-Finder.zip` | 2,688,800 | `efee5154b8c60210b0e91f302ce729f7152ef31f5b41684e15ed1c3d745cd262` |
| `SHA256SUMS.txt` | 175 | `e363ab49a40e8f0d4cf454e896c74223c7d370bc62e11f55945c8594013e324f` |

The checksum file's two recorded hashes match the exact extracted Setup and Finder ZIP bytes. Finder.zip contains only `FartClock-Finder.exe` (4,580,864 bytes), `assets/icon.ico` (9,830 bytes) and `VERSION.txt` (9 bytes). The version file contains exactly `0.0.0-dev`; its executable, icon and version file SHA-256 values were also checked during inspection. The Setup executable contains the same `0.0.0-dev` version metadata. This is consistent with the development build workflow and is not an alpha candidate.

The earlier development workflow generated and validated an unpublished preview-manifest candidate but did not include it in the uploaded three-file artifact. That historical artifact was `0.0.0-dev` and must never be reused as a release. The new two-stage candidate workflow now builds a versioned six-file review artifact from the default branch and the later publish operation uses only the selected, revalidated artifact. Both update feeds remain unpublished until the explicit publish operation.

The website source keeps downloads disabled unless the official GitHub release loader validates all expected release assets. The current feed JSON supports the no-release state. The deployed public site itself and the GitHub Releases API were not independently reachable through this audit session, so live visual/download verification remains part of the candidate review.



## Development source/security review — 12 December 2026

The static source review covered the host-only HTTP access boundary, Host/Origin validation, trust-store persistence and pairing/authentication gates, updater feed/download verification, WAV upload and RIFF parsing, discovery/mDNS packet validation, dashboard HTML insertion points, Windows input/tray/audio integration and CI/release workflow permissions. No Critical or High source-level vulnerability was confirmed. Two lower-severity Windows lifecycle issues were corrected in development commit `c83d337`: Finder now serializes the final scan-result post with window destruction, and the tray releases its process-owned icon handle if Explorer rejects tray registration. Linux CI [run 49035687481](https://github.com/blobbyofficial/fartclock/actions/runs/49035687481) and native Windows package CI [run 49035687394](https://github.com/blobbyofficial/fartclock/actions/runs/49035687394) passed. This is a static source review, not an independent penetration test or physical network/audio assessment.

## Integrated candidate CI evidence — PR #11

**Latest reviewed PR head:** `7d1e7252cf9d622d22b2c7d777c5e4c145280cab`. PR #11 was merged into `main` on 12 December 2026 as merge commit `208695add50c1634fea345f9d5d600559daadc1c`. The active `development` branch was created from that exact commit.

- [x] Linux CI passed on this candidate: [run 48987129084](https://github.com/blobbyofficial/fartclock/actions/runs/48987129084). This includes release workflow/static checks, the five channel-specific release-note tests, website Chromium checks, updater manifest tests, Go unit tests, static analysis, the race detector, Windows x64 compilation and Windows-target vet.
- [x] Windows package workflow passed on the PR head: [run 49005091548](https://github.com/blobbyofficial/fartclock/actions/runs/49005091548). This includes expanded ICO/SVG/favicon and dashboard source/embedded asset parity, Go tests and Windows-aware vet, host/Finder builds, Inno Setup, installer validation, hosted install/upgrade/legacy-cleanup/uninstall smoke tests, separate package/checksum validation and artifact creation.
- [x] Post-merge Linux CI passed on the exact `main` merge commit: [run 49006400295](https://github.com/blobbyofficial/fartclock/actions/runs/49006400295).
- [x] Post-merge Windows package workflow passed on the exact `main` merge commit: [run 49006400275](https://github.com/blobbyofficial/fartclock/actions/runs/49006400275).
- [x] The release workflow generates channel-specific customer-facing notes. The initial preview path prominently states that the build is experimental and not a validated stable release, explains the host-only scope, and lists the physical QA still outstanding. Later previews and stable releases use distinct wording. The generator and its invalid-input cases are covered by automated tests.
**Publication status:** Current release-workflow source and full automation passed on `7013deb704b4e7d4d9c1e3533896102234472be6`: Linux push [49125852949](https://github.com/blobbyofficial/fartclock/actions/runs/49125852949), Windows package push [49125853007](https://github.com/blobbyofficial/fartclock/actions/runs/49125853007), Linux PR [49125862234](https://github.com/blobbyofficial/fartclock/actions/runs/49125862234), and Windows package PR [49125862218](https://github.com/blobbyofficial/fartclock/actions/runs/49125862218). The owner-only two-stage prepare/publish flow, exact source-commit guard, strict artifact digest validation and candidate package checks are implemented and covered by CI. The change is in open, ready-for-review [PR #15](https://github.com/blobbyofficial/fartclock/pull/15); it is not merged, and `main` remains `120132a8e3adbaf49a7912bed484dd5acfa04d58`. The prior downloaded `0.0.0-dev` artifact remains development-only. No release candidate has yet been prepared, both update feeds remain `published: false`, and no release or Pages deployment has been triggered. Before the first run, the owner must review/merge PR #15 and verify the `github-pages` environment requires owner approval (and self-review prevention where supported). After merge, prepare and inspect the exact candidate; only a separate owner-run publish operation with explicit `PUBLISH` can publish it. Physical Windows playback/audio-device/tray/session, clean-machine and second-device QA remain deferred until after the first preview and must be completed before stable.

These checks demonstrate that the development source change and hosted package pipeline pass their current automated gates. They do not verify the external Pages environment reviewers, public deployed-site appearance, owner-versioned release candidate, owner sign-off or post-publication physical QA.

## Build and installer

- [x] Victim Setup contains only the FartClock host executable and required host icon/assets; it does not bundle Finder. Static installer validation and the Windows hosted installer smoke test verify the separate host-only install (run 48980973534).
- [x] Historical Finder ZIP validation confirms the old discovery-only companion contained only its executable, icon and matching `VERSION.txt`. The current development Villain ZIP has its own package-validation gate in PR #16's Windows workflow.
- [x] The historical `SHA256SUMS.txt` matched Setup.exe and the legacy Finder.zip on run 48980973534. Current development candidate checksums must cover Setup.exe and the Villain ZIP; final hashes are regenerated and checked during publication.
- [x] Release workflow rejects non-default-branch and non-owner dispatches (including non-owner re-runs). Candidate preparation is read-only; only the separate publish job gets content-write permission after the exact successful owner-built candidate has been selected and revalidated. Static workflow-gate tests and the full Linux/Windows CI passed on `661a3829`.
- [x] Windows x64 CI passes tests, Windows-aware `go vet` and native host/Finder builds (run 48980973534).
- [x] Inno Setup produces `FartClock-Setup.exe` with the configured candidate version and icon. The current development `prepare` operation builds the owner-versioned installer and Villain ZIP once, uploads the unpublished candidate and records its hashes; the separate `publish` operation downloads and revalidates that exact reviewed artifact instead of silently rebuilding different binaries.
- [ ] Fresh install works as a standard user without elevation.
- [ ] Upgrade over an older build works without duplicate Run entries or shortcuts.
- [x] The hosted installer smoke test verifies uninstall removes program files and the startup entry while preserving user settings and uploaded-sound sentinel files (run 48980973534). This is CI smoke-test evidence, not a physical clean-machine test.
- [ ] Silent update install closes the existing app, upgrades it, then starts exactly one new instance.
- [ ] Setup and Villain checksums are attached to the next release; retain the alpha.1 legacy Finder assets unchanged.

## Application behaviour

- [ ] Starts at user sign-in and remains tray-only.
- [ ] Double-clicking the tray icon plays exactly one sound.
- [ ] Right-click menu commands work and the tray icon recovers after Explorer restarts.
- [ ] Hourly, fixed interval, random interval, quiet hours, pause and disabled states work.
- [ ] Cooldown and maximum-per-hour limits prevent bursts and overlapping playback.
- [ ] Keyboard hotkey receives only the configured key; no text or key history is recorded.
- [ ] Mouse trigger is not installed while disabled.
- [ ] Foreground allow-list and exclusion lists behave correctly.
- [ ] WAV validation rejects malformed, oversized and unsupported audio.
- [ ] Muted volume is temporarily set to 50%, then the exact volume and mute state are restored.
- [ ] Unmuted volume is never changed by playback.
- [ ] Brown overlay is click-through, fades cleanly and respects all/primary/random monitor selection.

## Local network and dashboard

- [ ] Villain host discovery works on Wi-Fi and Ethernet private networks.
- [ ] Villain remains responsive during discovery and clearly identifies the selected host.
- [x] Villain discovery does not grant access or control. A secure host selection, a matching TLS-exporter comparison code and explicit host approval are required; source and regression tests cover the pairing and host-only management boundary.
- [ ] The local dashboard remains usable on the Windows host computer.
- [x] Remote pairing and controller API calls fail closed over plain HTTP. Current development uses a separate HTTPS API listener with certificate pinning and explicit host approval; physical routed-subnet/client-isolation testing remains outstanding.
- [ ] State-changing dashboard routes reject unauthorised remote requests, including unexpected Host headers, DNS-rebinding hostnames, non-local peers and cross-origin or Origin-less requests.
- [ ] Dashboard is not reachable from a different routed subnet or the public internet.
- [ ] Settings save and persist across restarts; upload/delete operations remain safe under concurrent requests.

## Updates and public website

- [ ] For the next release, ensure website download links point only to the matching release's Setup.exe, Villain ZIP and checksum file; the existing alpha.1 downloads must remain unchanged.
- [x] Website release-loader tests cover no release, incomplete releases, wrong-repository/wrong-tag assets and API errors; Linux CI passes these tests.
- [x] Stable and preview manifest generation/validation tests verify channel, version, HTTPS URL and exact installer checksum; Linux and Windows CI pass.
- [x] Updater validation distinguishes prerelease and stable versions; regression tests pass in Linux and Windows CI.
- [x] Wrong hash, wrong host, malformed manifest and oversized downloads are rejected by source validation/regression tests in CI.
- [ ] Update installer rollback/recovery is tested after interruption.
- [ ] Website download cards resolve to the exact installer and Villain assets attached to the next public release; keep the existing alpha.1 links unchanged.
- [ ] GitHub Pages is enabled for GitHub Actions after the repository is public.
- [ ] Privacy, security and support copy receive final owner review. The release-note generator is implemented and tested, but the exact candidate notes and final release communication still require owner review.
- [x] The canonical icon is reused by website favicon, installer, Start Menu shortcut, host/Villain tray and native PE application resources. CI checks the 256px artwork across ICO/SVG and extracts/verifies the native icon resources from both Windows executables. High-DPI rendering still needs physical Windows verification.
- [x] Import all four supplied SFX as built-in selectable sounds and synchronize the embedded default. The actual creator WAVs are committed in [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a); Windows CI enforces the four-file PCM/default-parity gate and passed the real-file installer smoke for copy, upgrade preservation, uninstall preservation and component opt-out ([run 49114801982](https://github.com/blobbyofficial/fartclock/actions/runs/49114801982)). Physical listening/audio-device verification is part of deferred post-preview QA, not a passed test.

## First preview-alpha publication sign-off

- [x] The exact `ALPHA-TESTING-DEFERRED` acknowledgement was supplied for the initial `preview` alpha; physical/manual QA was not represented as passed.
- [x] The published alpha.1 release notes clearly label it as experimental and not physically validated, and explain the host-only scope.
- [x] Repository owner reviewed the known risks and approved publication of the initial preview alpha.

## Post-publication validation — complete before any stable release

- [ ] Clean Windows 11 x64 machine test completed, including install, startup, core playback, settings, update and uninstall.
- [ ] Two-PC Windows testing of Villain discovery, TLS pairing-code match/mismatch, certificate pin changes, host approval/revocation, reconnect and remote control completed.
- [ ] Audio/mute restoration, tray/Explorer recovery, input hooks, tint overlays, sleep/resume and sustained-operation checks completed.
- [ ] Defender/SmartScreen status reviewed; no attempt is made to bypass security tools. Any false positive is submitted to Microsoft/vendor for review.
- [ ] All post-release defects affecting security, data integrity, installation or core functionality are fixed before a stable release.

## Not included in alpha.1 / remaining future work

- The standalone Villain controller is not part of published alpha.1; its implementation is in PR #16 and must complete physical QA before inclusion in a later release.
- Android/iOS controller workflows remain future work.
- The eight proposed additional Windows/application triggers.
- Optional decorative motion and advanced installer presentation that do not affect usability.

Do not ship any deferred feature in a partially enabled or insecure state. Never defer security vulnerabilities, data loss, broken installation/uninstallation or inaccurate release claims.


## GitHub Pages deployment safety

- [x] Pages workflow remains manual-dispatch only; a docs push or PR merge cannot deploy the site automatically. Static workflow checks enforce this.
- [ ] Obtain explicit owner approval before dispatching Pages deployment.
- [x] Upload and deploy use the same artifact name, unique to `github.run_id` and `github.run_attempt`, so reruns cannot select multiple stale artifacts with the default name. Static workflow checks enforce this.
- [x] Both Pages and release deployment jobs wait until exactly one matching artifact is visible through the Actions API before calling deploy-pages. Static workflow checks enforce this.
- [x] Validate workflow gates and package manifests without running the deploy job during routine PR validation. CI validates both workflows without dispatching Pages or release publication.

- [ ] Configure and verify the `github-pages` environment with the repository owner as a required reviewer (and self-review prevention where available); manual dispatch alone is not an owner-approval gate.
