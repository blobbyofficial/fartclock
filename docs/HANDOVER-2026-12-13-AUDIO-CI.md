# FartClock development handover — 13 December 2026

## Latest verified release-preparation state

**Current `development` head:** `2d24173d379bb2cf1b5f20af7b455a7067b4dc3c`.  
**Latest source implementation:** `09b23d60e3ff50abbd463ecfe8c4e7084008ff53`.  
**`main`:** unchanged at `120132a8e3adbaf49a7912bed484dd5acfa04d58`.  
**Integration PR:** [#15](https://github.com/blobbyofficial/fartclock/pull/15), open/ready for review, 89 commits ahead, zero behind, 27 files (1,337 additions, 78 deletions).

Latest head checks all passed:
- Linux push CI [49127153784](https://github.com/blobbyofficial/fartclock/actions/runs/49127153784).
- Linux PR CI [49127161833](https://github.com/blobbyofficial/fartclock/actions/runs/49127161833).
- Windows package PR CI [49127161847](https://github.com/blobbyofficial/fartclock/actions/runs/49127161847).

The release workflow implementation on `09b23d6` also passed all four Linux/Windows push and PR checks: [49126760622](https://github.com/blobbyofficial/fartclock/actions/runs/49126760622), [49126760616](https://github.com/blobbyofficial/fartclock/actions/runs/49126760616), [49126767336](https://github.com/blobbyofficial/fartclock/actions/runs/49126767336), and [49126767343](https://github.com/blobbyofficial/fartclock/actions/runs/49126767343).

### Two-stage release workflow
- **Prepare** builds Setup.exe, Finder.zip, checksums, an unpublished update manifest, release notes and candidate provenance/hashes; it uploads a run-specific CI artifact and cannot create a tag/release, update the feed or deploy Pages.
- **Publish** must be a separate owner-only run using the successful preparation run ID and matching version/channel/testing acknowledgement plus `PUBLISH`. Preflight rejects non-owner dispatches/re-runs, stale default-branch commits, non-owner candidates and invalid/expired/missing artifacts.
- Publication downloads the exact artifact with pinned `actions/download-artifact` v8.0.2 and `digest-mismatch: error`, rechecks all six filenames and individual package/manifest/note hashes, revalidates the manifest and regenerates release notes.
- The GitHub release tag is targeted to the reviewed candidate commit and the workflow resolves the resulting tag to verify the same commit before updating the updater feed.
- Pages deployment only runs after successful publication; the `github-pages` environment review applies to the website deployment, not the GitHub release asset publication.

### Current owner-controlled items
- PR #15 is not merged. `main` remains unchanged. The PR is mergeable and latest Linux and Windows checks pass.
- GitHub reports `main` unprotected and the repository currently has no rulesets. Configure the PR/check-required ruleset in Settings → Rules → Rulesets before merging. See [REPOSITORY-SETUP.md](REPOSITORY-SETUP.md).
- The `github-pages` required-reviewer setting is not verified. With **Prevent self-review** enabled, the workflow initiator cannot approve their own deployment, even if they are a required reviewer. Enable it only if another trusted reviewer can approve; for a sole-owner repository, leave it disabled so the owner can approve the website deployment. See the [GitHub environment documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments#required-reviewers).
- Both update feeds remain `published: false`; the GitHub Releases list is empty. No versioned candidate has been prepared and no Pages deployment occurred.
- Physical Windows/audio/tray/session/clean-machine/second-device QA remains deferred until after the first preview by the existing owner decision; it must be completed before stable release.

---



## Follow-up audit and release-guard hardening — 13 December 2026

This section supersedes earlier handover statements below where the verification baseline, progress figures or remaining release gates have since changed.

### Repository and CI state

- The live `development` pointer at the start of this audit was `0624ae856dc3d793615e42fa9f9c939e71e7c685`; `main` remains unchanged at `120132a8e3adbaf49a7912bed484dd5acfa04d58`.
- Documentation-only Linux CI [run 49115517931](https://github.com/blobbyofficial/fartclock/actions/runs/49115517931) completed successfully on `0624ae8`.
- A release-preflight owner-identity check and static regression assertion were committed on `development` in [`909da0f`](https://github.com/blobbyofficial/fartclock/commit/909da0f07e84d5d1e40c7e7160f880c77c180fc6). Only the authenticated GitHub Actions actor whose login matches the repository owner's login may proceed through release preflight; a `PUBLISH` input from another writer is insufficient.
- Both workflows passed on that code commit: Linux CI [49116458567](https://github.com/blobbyofficial/fartclock/actions/runs/49116458567) and Windows package CI [49116458556](https://github.com/blobbyofficial/fartclock/actions/runs/49116458556). Windows logs confirm the release-workflow guard and package contracts passed, the creator-WAV asset gate passed, the installer lifecycle smoke passed, checksums were verified and an unpublished preview-manifest candidate was generated and validated.
- The later commits updating this handover and related project documents are documentation-only. Always query the live branch pointer before the next source change.

**Important default-branch limitation:** release dispatch is required to run from the repository's default branch, `main`. The owner-identity check is currently on `development` only. It must be reviewed and merged to `main` through a PR before the actual default-branch release workflow benefits from this protection. Do not dispatch publication while that integration is outstanding. `main` was not modified directly.

### Downloaded Windows artifact review

Artifact: [FartClock-Windows-x64, ID 16677640345](https://github.com/blobbyofficial/fartclock/actions/runs/49116458556/artifacts/16677640345), from run 49116458556 and commit `909da0f`. Size: 10,150,564 bytes. GitHub's artifact digest and the locally downloaded archive both matched SHA-256:

`3255d95804415e056818aa97d090cf24edc435a00cc7520492a8ed8c12e8bea3`

The archive contains exactly three files:

| File | Bytes | SHA-256 |
|---|---:|---|
| `FartClock-Setup.exe` | 7,966,684 | `e872180b4a9e63ae3ec5e47df2d0a156dc94eb84fc73aa46ad4fcbb8e6ba8ffb` |
| `FartClock-Finder.zip` | 2,688,800 | `efee5154b8c60210b0e91f302ce729f7152ef31f5b41684e15ed1c3d745cd262` |
| `SHA256SUMS.txt` | 175 | `e363ab49a40e8f0d4cf454e896c74223c7d370bc62e11f55945c8594013e324f` |

Both package hashes match the checksum file. Finder.zip contains only `FartClock-Finder.exe` (4,580,864 bytes), `assets/icon.ico` (9,830 bytes) and `VERSION.txt` (9 bytes). Its version is exactly `0.0.0-dev`; the Setup executable also contains `0.0.0-dev` version metadata. This is a development CI artifact, not a preview release and not a candidate to publish. The build workflow generated/validated an unpublished manifest candidate but did not upload it or change an update feed.

On the inspected `development` branch, `docs/updates/preview.json` and `docs/updates/stable.json` both remain `published: false`, with empty installer URLs, hashes and publication timestamps. The deployed public website and GitHub Releases API could not be independently reached during this audit; live visual/download review remains part of the versioned preview-candidate review.

### Recalculated progress — fixed 40-package rubric

The 40-package denominator, four packages per phase, ten phase weights and all non-audio package credits remain fixed. In Phase 10, the creator-audio integration package moved from IN PROGRESS (0.25) to COMPLETE (1.00): the four creator WAVs are committed, the regular Windows workflow requires the real sound library and the actual WAVs passed the installer lifecycle smoke. This adds 0.75 credit to the previous Phase 10 score of 2.25, producing 3.00 / 4 (75.00%). No physical listening or hardware QA credit was awarded.

- Full project: `(8×75 + 17×87.5 + 10×50 + 12×75 + 8×87.5 + 10×75 + 12×75 + 10×75 + 5×100 + 8×75) ÷ 100 = 76.875% (76.88%)`.
- First-preview implementation/configuration scope: the testing-only Phase 8 and testing-only packages elsewhere remain excluded; eligible phase scores are P1 100%, P2 100%, P3 100%, P4 100%, P5 87.5%, P6 100%, P7 100%, P9 100% and P10 75%. `(8×100 + 17×100 + 10×100 + 12×100 + 8×87.5 + 10×100 + 12×100 + 5×100 + 8×75) ÷ 90 = 96.6667% (96.67%)`.

These are weighted project-progress measures, not a release-readiness declaration. Remaining first-preview gates include required-reviewer/self-review verification for the external `github-pages` environment, the owner-versioned candidate and live-site review, owner-only guard integration into `main`, and explicit owner publication approval. Physical Windows 11, audio/tray/session, clean-machine installer, second-device and Defender/SmartScreen QA remain post-preview tasks and mandatory before stable.

### Repository-tree and integration-PR audit

The complete recursive Git tree was retrieved for development head `8de4283fb3762a6333074bc813f92aecc717e5cc` (the later archive-status edit changes documentation contents only, not file count). GitHub returned an untruncated tree with **152 entries: 123 files and 29 directories**. Top-level entries are `.editorconfig`, `.github/`, `.gitignore`, `README.md`, `SECURITY.md`, `assets/`, `cmd/`, `docs/`, `go.mod`, `installer/`, `internal/`, `scripts/` and `web/`. The tree includes all six requested current docs, the new audio handover, the four creator WAVs, the synchronized embedded default, and the current CI/release/Pages workflows.

The live branch inventory at this review was:

- `main`
- `development`
- `feature/minimal-fartclock-homepage` (historical)
- `fix/host-only-dashboard-access` (historical)
- `dependabot/github_actions/actions/setup-node-7.2.0` (Dependabot)
  
No branch was deleted or modified other than the existing `development` head. Open PR #14 is an unrelated Dependabot `actions/setup-node` update and was left untouched.

Draft integration PR [#15](https://github.com/blobbyofficial/fartclock/pull/15) was opened from `development` to `main`. At creation it contained 45 commits, 27 changed files, 936 additions and 59 deletions; GitHub reported it mergeable. The branch compare reported 45 commits ahead and zero behind. The PR remains **draft, open and unmerged**; `main` remains at `120132a8e3adbaf49a7912bed484dd5acfa04d58`. PR CI on head `8de4283` passed: Linux [49117249762](https://github.com/blobbyofficial/fartclock/actions/runs/49117249762) and Windows package [49117250084](https://github.com/blobbyofficial/fartclock/actions/runs/49117250084). The later archive-warning clarification is a documentation-only commit and the normal CI re-runs on the refreshed head.

The GitHub connection does not expose the repository Environments API. An attempt to query `/repos/blobbyofficial/fartclock/environments` was rejected as an unsupported endpoint, so the `github-pages` protection rules could not be verified. The repository owner must inspect the environment settings manually; no claim is made that reviewer protection is configured.

### Updated owner-controlled blockers

1. Verify `Settings → Environments → github-pages` has the repository owner as a required reviewer and self-review prevention enabled where available. This setting is external to workflow YAML and remains unverified.
2. Review and merge the owner-identity release-preflight guard from `development` to `main` via a reviewed PR. No direct main-branch update was made.
3. Choose the exact alpha SemVer, review the exact rebuilt packages, checksums, generated release notes, preview manifest and public website state.
4. The owner alone must supply the exact `ALPHA-TESTING-DEFERRED` first-preview acknowledgement and `PUBLISH` confirmation. No release or Pages deployment was triggered during this work.
5. After preview publication, complete physical/manual QA and fix critical issues before any stable release.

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

All are mono 22.05 kHz PCM-16. `assets/default.wav`, `internal/builtins/default.wav` and `Fart 1.wav` are byte-identical, SHA-256 `5777af9836056c3f04764a96e8ecb2cb798a0b96bbfa60c87a4962d1729cc33e`. Fart 1 is the intended fresh-install default.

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
