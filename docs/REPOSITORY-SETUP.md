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
- `FartClock-Finder.zip` (preferred) or `FartClock-Finder.exe`

The updater feeds are:

- [Preview feed](https://blobbyofficial.github.io/fartclock/updates/preview.json)
- [Stable feed](https://blobbyofficial.github.io/fartclock/updates/stable.json)

The release workflow publishes the release assets, writes the SHA-256-verified update manifest, and then explicitly deploys Pages. This last deployment is necessary because commits made by a workflow using the default `GITHUB_TOKEN` do not start a second `push` workflow.

## Release policy

No release is created by normal pushes or by the website deployment workflow. The manual release workflow requires:

- The repository to be public and GitHub Pages configured with **GitHub Actions** as its source.
- A valid semantic version and the `preview` or `stable` channel.
- `WINDOWS-TESTED` after physical QA for a validated release, or `ALPHA-TESTING-DEFERRED` for the first `preview` alpha only.
- Explicit `PUBLISH` confirmation and the repository owner's review of the unvalidated-alpha risk.

Do not provide the release acknowledgements until the pre-release implementation, security, automated CI/package and owner-approval gates are complete. The first preview alpha is deliberately unvalidated if `ALPHA-TESTING-DEFERRED` is used; all physical QA remains open and must be completed before stable. The release-preflight change on `development` now checks the authenticated dispatch actor against the repository owner's login; a typed `PUBLISH` value from another writer is rejected. **This change is not active for default-branch release dispatches until it has been reviewed and merged to `main`.** Do not dispatch a release while that default-branch integration and the external `github-pages` required-reviewer configuration remain outstanding. The workflow builds the Windows apps and Inno Setup installer, runs automated checks, creates checksums, publishes release assets and refreshes the correct update feed.

## Maintainer tasks

- Review [MASTER-DEVELOPMENT-STATUS.md](MASTER-DEVELOPMENT-STATUS.md) for implementation and verification status.
- Complete [RELEASE-CHECKLIST.md](RELEASE-CHECKLIST.md) before publishing alpha.
- The icon is already canonical. The four creator-supplied WAVs and synchronized Fart 1 defaults are now committed in [2d3ba951](https://github.com/blobbyofficial/fartclock/commit/2d3ba951a803ee9a8584677a10b90306402f8d4a); no import is needed for the current development head. Windows CI runs `check-assets.ps1 -RequireSoundLibrary` and the real-WAV installer lifecycle smoke (per-user copy/byte parity, upgrade/uninstall preservation and component opt-out). To intentionally replace the sound library in a future update, use the existing checksum-verified importer with the original prepared ZIP, then run both asset checks. Commit only the six validated WAV files, never the ZIP handoff.
- Configure a legitimate Authenticode signing certificate when one is available. Do not pack or obfuscate the executables to try to evade antivirus detection.


## Required approval protection

Before the first manually dispatched deployment, open **Settings → Environments → github-pages** and configure the repository owner as a required reviewer. Enable the environment's self-review restriction where available. Manual dispatch prevents automatic docs-push deployment; the protected environment is the separate approval gate that prevents another maintainer from deploying without owner review. Confirm the protection rule in repository settings before dispatching. The workflow files name the `github-pages` environment, but its required-reviewer rule is external repository configuration and has not been verified or configured through this development work.
