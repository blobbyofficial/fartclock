# Private GitHub repository setup

The source tree and website are prepared for `blobbyofficial/fartclock`. The connected GitHub actions available during this build can read existing repositories and write files inside them, but do not expose a repository-creation action. No remote repository has been created by this build.

## Create the private repository

1. Install Git for Windows and GitHub CLI.
2. Sign in with `gh auth login`.
3. Open this project folder in PowerShell.
4. Configure your Git author identity if it is not already configured:

   ```powershell
   git config --global user.name "Your GitHub name"
   git config --global user.email "your-noreply-address-from-GitHub"
   ```

5. Run:

   ```powershell
   .\scripts\create-private-repo.ps1
   ```

The script creates `blobbyofficial/fartclock` as **private**, or uses the existing repository only if GitHub reports it is already private. It refuses to push if the remote exists as public or if an unrelated `origin` is configured. It pushes the current branch and verifies visibility afterward.

If you prefer the GitHub website, create a new repository named `fartclock`, select **Private**, and do not initialise it with a README, license or `.gitignore`. Then add it as `origin` and push the `main` branch.

## Website readiness

The product website is in `/docs`. It is deliberately not a README copy and it keeps its download links disabled until a public GitHub release is available. The Pages workflow skips deployment while the repository is private. When the repository is intentionally made public:

1. Open **Settings → Pages** and set the source to **GitHub Actions**.
2. Run the **Prepare project website** workflow or push a change under `docs/`.
3. Confirm the deployed page and both release asset links before announcing the website.

The intended address is `https://blobbyofficial.github.io/fartclock/`.

## Alpha release gate

No release is created by this setup script or by normal pushes. The manual release workflow requires the repository to be public, a valid SemVer version, `PUBLISH`, and a separate `WINDOWS-TESTED` acknowledgement. Complete `RELEASE-CHECKLIST.md` first. The real setup installer is compiled on a Windows GitHub Actions runner with Inno Setup; a Linux cross-build does not produce a genuine `Setup.exe`.

The original user-supplied fart sound and icon were not available in the current source session. Replace the provisional assets in `assets/` and run the asset checks before publishing alpha.
