$ErrorActionPreference = 'Stop'

# Make the script safe to launch from any working directory.
Set-Location (Join-Path $PSScriptRoot '..')

$repo = 'blobbyofficial/fartclock'
$remoteUrl = "https://github.com/$repo.git"

function Invoke-Git {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$GitArgs)
    & git @GitArgs
    if ($LASTEXITCODE -ne 0) {
        throw "git $($GitArgs -join ' ') failed with exit code $LASTEXITCODE"
    }
}

function Invoke-Gh {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$GhArgs)
    & gh @GhArgs
    if ($LASTEXITCODE -ne 0) {
        throw "gh $($GhArgs -join ' ') failed with exit code $LASTEXITCODE"
    }
}

if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
    throw 'Git is required. Install Git for Windows, then run this script again.'
}
if (-not (Get-Command gh -ErrorAction SilentlyContinue)) {
    throw 'GitHub CLI is required. Install GitHub CLI and run `gh auth login`, then run this script again.'
}

Invoke-Gh auth status | Out-Null

if (-not (Test-Path '.git')) {
    Invoke-Git init -b main
}

$existingVisibility = ''
& gh repo view $repo --json visibility --jq .visibility 2>$null | ForEach-Object { $existingVisibility = $_ }
$viewExit = $LASTEXITCODE
if ($viewExit -eq 0) {
    if ($existingVisibility.Trim() -ne 'PRIVATE') {
        throw "Refusing to push: $repo already exists with visibility '$existingVisibility'. This project must remain private."
    }
    Write-Host "Using existing private repository $repo" -ForegroundColor Green
} else {
    Invoke-Gh repo create $repo --private --description 'FartClock: a lightweight Windows tray sound utility with local-network controls.'
    Write-Host "Created private repository $repo" -ForegroundColor Green
}

$origin = ''
& git remote get-url origin 2>$null | ForEach-Object { $origin = $_ }
$remoteExit = $LASTEXITCODE
if ($remoteExit -eq 0) {
    if ($origin -notmatch '^https://github\.com/blobbyofficial/fartclock(?:\.git)?$' -and $origin -notmatch '^git@github\.com:blobbyofficial/fartclock\.git$') {
        throw "Refusing to replace existing origin '$origin'. Inspect it and change it manually if appropriate."
    }
} else {
    Invoke-Git remote add origin $remoteUrl
}

$branch = (& git branch --show-current).Trim()
if (-not $branch) {
    Invoke-Git checkout -b main
    $branch = 'main'
}

$head = & git rev-parse --verify HEAD 2>$null
if ($LASTEXITCODE -ne 0) {
    Invoke-Git add -A
    Write-Host 'Creating the initial commit. Configure git user.name and user.email first if Git requests them.'
    Invoke-Git commit -m 'chore: initialise FartClock source project'
}

Invoke-Git push -u origin $branch
$finalVisibility = (& gh repo view $repo --json visibility --jq .visibility).Trim()
if ($finalVisibility -ne 'PRIVATE') {
    throw "Repository visibility check failed after push: expected PRIVATE, got '$finalVisibility'."
}
Write-Host "Pushed $branch to $repo. Repository remains PRIVATE; no public release was created." -ForegroundColor Green
