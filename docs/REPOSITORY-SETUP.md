# Repository and website setup

The public source repository is [blobbyofficial/fartclock](https://github.com/blobbyofficial/fartclock). The project website is built from the `/docs` directory and is deployed with the GitHub Actions workflow at `.github/workflows/pages.yml`.

## Enable GitHub Pages (one-time repository setting)

1. Open [FartClock → Settings → Pages](https://github.com/blobbyofficial/fartclock/settings/pages).
2. Under **Build and deployment**, set **Source** to **GitHub Actions**.
3. Save the setting if GitHub displays a Save button.
4. Open [GitHub Actions](https://github.com/blobbyofficial/fartclock/actions).
5. Select **Deploy FartClock website**, choose `main`, then select **Run workflow**.
6. Confirm the deployment job succeeds and visit [https://blobbyofficial.github.io/fartclock/](https://blobbyofficial.github.io/fartclock/).

The workflow checks the Pages setting before uploading. If Pages is not enabled, it stops with an explicit message rather than failing later with a missing deployment artifact.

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
- `WINDOWS-TESTED` acknowledgement after the required physical Windows testing.
- Explicit `PUBLISH` confirmation.

Do not provide the release acknowledgements until the release checklist is genuinely complete. The workflow builds the Windows apps and Inno Setup installer, runs tests, creates checksums, publishes release assets and refreshes the correct update feed.

## Maintainer tasks

- Review [DEVELOPMENT-STATUS.md](DEVELOPMENT-STATUS.md) for implementation and verification status.
- Complete [RELEASE-CHECKLIST.md](RELEASE-CHECKLIST.md) before publishing alpha.
- Replace the provisional sound and icon in `assets/` with the final user-supplied assets before release, then run `scripts/check-assets.ps1`.
- Configure a legitimate Authenticode signing certificate when one is available. Do not pack or obfuscate the executables to try to evade antivirus detection.
