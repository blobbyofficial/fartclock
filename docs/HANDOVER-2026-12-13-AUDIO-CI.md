# FartClock development handover — 13 December 2026

## Current verified repository state

Repository: https://github.com/blobbyofficial/fartclock  
Active branch: `development`  
Latest paired application/package verification baseline: `d94c698a985f7caa6b20df4fb3fd7c40c4232ed6` (Linux and Windows passed). The live `development` branch includes subsequent documentation-only handover updates; verify the current branch head before editing.
Default/release branch: `main`  
Verified main head: `120132a8e3adbaf49a7912bed484dd5acfa04d58` (unchanged; do not update it without approval).

The four creator-supplied audio assets are no longer pending. They were imported from the original checksum-verified ZIP in commit [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a). That commit contains exactly six WAV files:

- `assets/default.wav`
- `internal/builtins/default.wav`
- `assets/sound-library/Fart 1.wav`
- `assets/sound-library/Fart 2.wav`
- `assets/sound-library/Fart 3.wav`
- `assets/sound-library/Fart 4.wav`

All are mono 22.05 kHz PCM-16. `assets/default.wav`, `internal/builtins/default.wav` and `Fart 1.wav` are byte-identical, SHA-256 `32c63ae3b2199c72639cf0e1b3f953d233778a28`. Fart 1 is the intended fresh-install default.

## CI and package evidence

Both required workflows passed on `d94c698`:

- Linux CI: https://github.com/blobbyofficial/fartclock/actions/runs/49114801983
- Windows package CI: https://github.com/blobbyofficial/fartclock/actions/runs/49114801982

Linux passed website/release checks, both Chromium suites, updater/release tests, Go tests, static analysis, race detection, Windows x64 cross-build and Windows-target static analysis.

Windows passed:
- `scripts/check-assets.ps1 -RequireSoundLibrary` in the regular Windows workflow (four actual creator files and Fart 1/default parity).
- Sound importer regression tests.
- Go tests and Windows-aware `go vet`.
- Native host and Finder builds; Inno Setup compilation.
- The actual creator WAVs were detected by the installer lifecycle test; it skipped synthetic WAV generation, bundled all four real files in Setup.exe, copied them into the per-user sound directory and checked byte parity.
- Upgrade preservation of an edited existing sound and a user-added sound.
- Sound preservation after uninstall.
- Custom installation with the sound component deselected.
- Installer/package checks, SHA-256 checksums and an unpublished preview-manifest candidate.

The Windows workflow artifact is a CI build artifact, not a public release. No GitHub release or Pages deployment has been published. The original ZIP does not need to be re-imported.

The CI reliability follow-up added the strict sound gate to `.github/workflows/build-windows.yml` and updated `scripts/check-release-workflow.mjs`. The first versions of this change failed Linux validation due an outdated workflow-name assertion and then a reference-order bug; both were fixed. The final paired runs listed above pass. Do not revert these changes.

## Remaining gates and constraints

1. Verify the external GitHub Pages `github-pages` environment has the repository owner as a required reviewer, and enable self-review prevention where available. This is GitHub repository configuration, not established by workflow YAML. It has not been verified.
2. Finish reviewing the exact preview package, release notes, public website state, release metadata and checksums for a candidate version.
3. The repository owner must explicitly approve first-preview publication. The first preview may use the exact `ALPHA-TESTING-DEFERRED` acknowledgement under the existing release workflow's first-preview-only rule. Never supply this acknowledgement or the `PUBLISH` confirmation on the owner's behalf.
4. Physical Windows 11 playback/listening, audio/mute restoration, tray/session, clean-machine install/update/uninstall, second-device/network and Defender/SmartScreen checks are deliberately sequenced after the first preview by the owner. They are not passed; they are mandatory before stable release.
5. Keep remote LAN control, pairing and phone-as-controller disabled/fail-closed for the host-only alpha. Do not weaken the HTTP security boundary.
6. Never publish a release or deploy Pages without explicit owner approval. Work on `development`, never directly on `main`; no force-pushes.

## Progress metrics

The master tracker previously showed 75.38% full-project completion and 95.00% pre-first-alpha scope. Those were calculated before the creator WAVs were committed and before the real-file installer smoke passed. They are now historical baselines, not current figures. Recalculate against the existing fixed 40-package inventory, fixed phase weights and documented credit rules. Do not change the denominator or guess task credits.

## First actions for the receiving developer

1. Read `docs/MASTER-DEVELOPMENT-STATUS.md`, `docs/PROJECT-READINESS-CHECKLIST.md`, `docs/RELEASE-CHECKLIST.md`, `docs/REPOSITORY-SETUP.md` and `docs/MASTER-DEVELOPER-ASSIGNMENT.md`.
2. Verify the current branch head and both CI runs still correspond to the evidence above; inspect any newer commits before touching files.
3. Confirm there is no public release; check current environment configuration if repository permissions permit. Do not confuse an Actions artifact with a release.
4. Recalculate progress metrics transparently, preserving the fixed scoring rubric.
5. Continue useful development/release-preparation work on `development`, focusing on exact candidate/site/package review and documented owner gates. Do not stop at a status report where a safe implementation or verification task is available.
6. Update stale references to the now-completed audio import only if any remain. Do not ask the user to download/import the ZIP or run the prior PowerShell importer again.
7. Do not ask the user to repeat information in this handover. Keep the owner approval boundary explicit.
