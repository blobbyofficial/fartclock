# Repository and website setup

The public source repository is [blobbyofficial/fartclock](https://github.com/blobbyofficial/fartclock). The project website is built from the `/docs` directory and is deployed with the GitHub Actions workflow at `.github/workflows/pages.yml`.

## Enable GitHub Pages (one-time repository setting)

1. Open [FartClock → Settings → Pages](https://github.com/blobbyofficial/fartclock/settings/pages).
2. Under **Build and deployment**, set **Source** to **GitHub Actions**.
3. Save the setting if GitHub displays a Save button.
4. Obtain explicit owner approval before any deployment.
5. Open [GitHub Actions](https://github.com/blobbyofficial/fartclock/actions).
6. Select **Deploy FartClock website**, choose `main`, then select **Run workflow**.
7. Confirm the deployment job succeeds and visit [https://blobbyofficial.github.io/fartclock/](https://blobbyofficial.github.io/fartclock/).

The workflow is **manual-dispatch only**. Documentation pushes and PR merges do not deploy Pages automatically; obtain explicit owner approval before selecting Run workflow. The upload artifact name includes the workflow run ID and attempt number so reruns cannot collide with an artifact left by an earlier attempt. A post-upload Actions API check waits for exactly one matching artifact to become visible before deploy-pages runs. The workflow checks the Pages setting before uploading and stops with an explicit message if Pages is not configured.

The website is intentionally different from the README. It contains its own product introduction, feature explanations, installation overview and dynamic download cards. Download links remain disabled until a public GitHub release contains the expected assets.

## Downloads and update feeds

The website reads the public GitHub Releases API and enables links only when the matching release assets exist:

- `FartClock-Setup.exe`
- `FartClock-Setup.exe` for the Victim host.
- `FartClock-Villain.zip` for the standalone controller.

The already-published `0.1.0-alpha.1` predates Villain and contains the legacy `FartClock-Finder.zip`. The new release workflow expects `FartClock-Villain.zip`; it does not silently relabel or reuse the old Finder executable.

The updater feeds are:

- [Preview feed](https://blobbyofficial.github.io/fartclock/updates/preview.json)
- [Stable feed](https://blobbyofficial.github.io/fartclock/updates/stable.json)

The release workflow publishes the release assets, writes the SHA-256-verified update manifest, and then explicitly deploys Pages. This last deployment is necessary because commits made by a workflow using the default `GITHUB_TOKEN` do not start a second `push` workflow.

## Release policy

Normal pushes never publish a release. The release workflow can only be started by the repository owner from the default branch, and it has two separate operations:

### 1. Prepare a candidate — does not publish anything

1. Open [GitHub Actions](https://github.com/blobbyofficial/fartclock/actions) and choose **Prepare or publish FartClock release**.
2. Choose **Run workflow** on `main`.
3. Select **prepare**. Enter the intended SemVer version, choose **preview**, and use `ALPHA-TESTING-DEFERRED` only for the first preview alpha under the previously agreed testing sequence.
4. Start the run and wait for the Windows package job to pass.
5. Download the artifact named `FartClock-Release-Candidate-<run>-<attempt>`. It contains Setup.exe, Villain.zip, SHA256SUMS.txt, the unpublished updater manifest, release notes and candidate provenance/hashes.

**A preparation run does not create a GitHub release or tag, publish the update feed, or deploy the website.** Inspect the candidate and keep its run ID. The candidate expires after 30 days, so use it before that.

### 2. Publish the exact reviewed candidate

Start the same workflow again on `main`, select **publish**, and enter exactly the same version, channel and testing acknowledgement. Enter the successful preparation run ID and type `PUBLISH` only after you have reviewed and approved that candidate. The workflow downloads that exact run's artifact, confirms it was built by the repository owner from the current `main` commit, and rechecks the package files, SHA-256 values, manifest, notes and provenance before publication.

Only after those checks pass does the workflow create the GitHub release, update the matching preview/stable feed and start the dependent Pages deployment. The `github-pages` environment should require owner approval before deployment. A stale candidate must be prepared again against the latest `main` commit.

The workflow requires:
- The repository to be public and GitHub Pages configured with **GitHub Actions** as its source.
- A valid semantic version and the `preview` or `stable` channel.
- `WINDOWS-TESTED` after physical QA for a validated release, or `ALPHA-TESTING-DEFERRED` for the first `preview` alpha only.
- The owner account to start both runs; re-runs by another account are rejected.
- Explicit `PUBLISH` confirmation and the owner's review of the unvalidated-alpha risk.

The two-stage workflow is implemented on `development` commit `7013deb704b4e7d4d9c1e3533896102234472be6`. All four current checks passed: [Linux push CI 49125852949](https://github.com/blobbyofficial/fartclock/actions/runs/49125852949), [Windows package push CI 49125853007](https://github.com/blobbyofficial/fartclock/actions/runs/49125853007), [Linux PR CI 49125862234](https://github.com/blobbyofficial/fartclock/actions/runs/49125862234), and [Windows package PR CI 49125862218](https://github.com/blobbyofficial/fartclock/actions/runs/49125862218). Candidate preparation also reruns the sound importer and installer-component lifecycle tests. The publish job uses pinned `actions/download-artifact` v8.0.2 with `digest-mismatch: error`, then independently checks each candidate file. This change is ready for owner review in [PR #15](https://github.com/blobbyofficial/fartclock/pull/15) but is not active on `main` until merged. The `github-pages` required-reviewer rule is external repository configuration and has not been verified. **Do not run either operation until PR #15 is integrated and the environment protection is confirmed.**

The first preview alpha is deliberately unvalidated if `ALPHA-TESTING-DEFERRED` is used; physical Windows, audio, tray/session, clean-machine installer and second-device discovery QA remain open and must be completed before stable. Villain remote control is available only through the dedicated HTTPS API after TLS-code comparison and explicit host approval; plain HTTP remains host-only.

## Maintainer tasks

- Review [MASTER-DEVELOPMENT-STATUS.md](MASTER-DEVELOPMENT-STATUS.md) for implementation and verification status.
- Complete [RELEASE-CHECKLIST.md](RELEASE-CHECKLIST.md) before publishing alpha.
- The icon is already canonical. The four creator-supplied WAVs and synchronized Fart 1 defaults are now committed in [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a); no import is needed for the current development head. Windows CI runs `check-assets.ps1 -RequireSoundLibrary` and the real-WAV installer lifecycle smoke (per-user copy/byte parity, upgrade/uninstall preservation and component opt-out). To intentionally replace the sound library in a future update, use the existing checksum-verified importer with the original prepared ZIP, then run both asset checks. Commit only the six validated WAV files, never the ZIP handoff.
- Configure a legitimate Authenticode signing certificate when one is available. Do not pack or obfuscate the executables to try to evade antivirus detection.


## Protect the default branch

**Current state checked 13 December 2026:** GitHub reports `main` as unprotected and the repository has no rulesets. The GitHub connection used for this development work can inspect this state but cannot create or edit repository rulesets. This is an owner settings task, not a code or CI failure.

Before merging the first integration PR, configure a branch ruleset for `main`:

1. Open **Settings → Rules → Rulesets** and create a branch ruleset targeting `main`.
2. Require changes to enter through a pull request and require the successful Linux **CI** and Windows **Build Windows packages** checks before merging.
3. Block force pushes and branch deletion.
4. Add the **GitHub Actions app** to the ruleset's bypass list using **Always allow**. This narrow exception is needed because the successful publish job writes the verified updater manifest directly to `docs/updates/preview.json` or `docs/updates/stable.json` on `main` using `GITHUB_TOKEN`. Without this bypass, the workflow can create the public GitHub release and then fail when it tries to update the feed. The release job is the only job granted `contents: write`; preflight and all other workflows retain read-only contents permissions. Do not add broad administrator/writer bypasses just to accommodate this one automated write.
5. Require PR approval only if a separate reviewer is available. A solo maintainer cannot approve their own PR; don't set a review count that makes owner-authored changes impossible to merge.

If the GitHub Actions app cannot be selected as a bypass actor, do not weaken the ruleset or grant broad bypass. The alternative is to redesign manifest publication as a separate reviewed PR before enabling the direct update.

GitHub's [ruleset documentation](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/creating-rulesets-for-a-repository) explains the bypass list and eligible GitHub Apps. Keep routine source work on `development`; promote it through PRs. The release workflow separately insists that manual release dispatches originate from the repository owner on the current default-branch commit.

## Required approval protection

Before the first manually dispatched deployment, open **Settings → Environments → github-pages** and configure an appropriate required reviewer. This setting is external repository configuration and has not been verified through this development work.

**Important: this environment approval gates the website deployment, not the GitHub release itself.** In the current workflow, the owner-approved publish job creates the GitHub release and updates the matching feed first. The later `deploy-site` job references `github-pages`; that is where the environment approval is requested. If it is rejected or never approved, the GitHub release assets may already be public, but the updated website/feed will not be deployed by that run. The owner-only `PUBLISH` confirmation remains the gate for publishing the release assets.

GitHub prevents a user from approving a deployment they initiated when **Prevent self-review** is enabled—even when that user is on the required-reviewer list. Therefore:
- If another trusted maintainer/reviewer is available, add them as a required reviewer and enable **Prevent self-review**.
- If the repository owner is the only reviewer, leave **Prevent self-review** disabled so the owner can approve the website deployment. Otherwise the workflow will wait for an approval the owner cannot give.

Manual dispatch prevents automatic docs-push deployment; the protected environment is an additional approval gate for the website job. The workflow files name the `github-pages` environment, but the required-reviewer rule has not been verified or configured through this development work. See the [GitHub environment approval documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments#required-reviewers).
