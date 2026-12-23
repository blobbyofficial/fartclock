param(
    [string]$PreviousSetupPath = 'build/previous/FartClock-Setup-alpha1.exe',
    [string]$SetupPath = 'build/installer/FartClock-Setup.exe'
)

$ErrorActionPreference = 'Stop'

$expectedPreviousSHA256 = 'b4257ebc7d8e3df0f7a6df0c97bd4f0eee60a1bb0ae01913caaa73a94578e00c'
$resolvedPreviousSetup = (Resolve-Path -LiteralPath $PreviousSetupPath -ErrorAction Stop).Path
$resolvedCurrentSetup = (Resolve-Path -LiteralPath $SetupPath -ErrorAction Stop).Path
$actualPreviousSHA256 = (Get-FileHash -LiteralPath $resolvedPreviousSetup -Algorithm SHA256).Hash.ToLowerInvariant()
if ($actualPreviousSHA256 -ne $expectedPreviousSHA256) {
    throw "Published alpha.1 installer SHA-256 mismatch: expected $expectedPreviousSHA256, got $actualPreviousSHA256."
}

$repoRoot = Split-Path -Parent $PSScriptRoot
$buildHostExe = Join-Path $repoRoot 'build/FartClock.exe'
if (-not (Test-Path -LiteralPath $buildHostExe -PathType Leaf)) {
    throw "Current build host executable is missing: $buildHostExe"
}
$expectedCurrentHostSHA256 = (Get-FileHash -LiteralPath $buildHostExe -Algorithm SHA256).Hash

$runKeyPath = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$runValueName = 'FartClock'
$programsPath = [Environment]::GetFolderPath([Environment+SpecialFolder]::Programs)
$appDataPath = Join-Path ([Environment]::GetFolderPath([Environment+SpecialFolder]::ApplicationData)) 'FartClock'
$soundsDir = Join-Path $appDataPath 'sounds'
$tempRoot = if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { [IO.Path]::GetTempPath() }
$testId = [guid]::NewGuid().ToString('N')
$testRoot = Join-Path $tempRoot ('FartClock-Alpha1-Upgrade-' + $testId)
$installDir = Join-Path $testRoot 'InstalledHost'
$groupDir = Join-Path $programsPath 'FartClock'
$hostExe = Join-Path $installDir 'FartClock.exe'
$iconPath = Join-Path $installDir 'assets\icon.ico'
$hostShortcut = Join-Path $groupDir 'FartClock.lnk'
$legacyFinderExe = Join-Path $installDir 'FartClock-Finder.exe'
$legacyFinderShortcut = Join-Path $groupDir 'FartClock Finder.lnk'
$uninstaller = Join-Path $installDir 'unins000.exe'
$rollbackBackup = Join-Path $installDir 'FartClock.exe.rollback'
$settingsSentinel = Join-Path $appDataPath ('alpha1-upgrade-settings-' + $testId + '.txt')
$soundSentinel = Join-Path $soundsDir ('alpha1-upgrade-user-sound-' + $testId + '.wav')
$editedSound = Join-Path $soundsDir 'Fart 1.wav'
$sourceEditedSound = Join-Path $repoRoot 'assets/sound-library/Fart 2.wav'
$sourceUserSound = Join-Path $repoRoot 'assets/sound-library/Fart 3.wav'
$soundLibraryNames = @('Fart 1.wav', 'Fart 2.wav', 'Fart 3.wav', 'Fart 4.wav')

$appDataDirectoryExisted = Test-Path -LiteralPath $appDataPath -PathType Container
$soundsDirectoryExisted = Test-Path -LiteralPath $soundsDir -PathType Container
$groupDirectoryOwned = $false
$soundLibraryOwned = $true
$uninstallStarted = $false

try {
    if (Test-Path -LiteralPath $runKeyPath) {
        $existingRun = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
        if ($null -ne $existingRun) {
            throw 'Alpha.1 upgrade test requires a clean FartClock startup entry; refusing to overwrite an existing value.'
        }
    }
    if (Test-Path -LiteralPath $groupDir) {
        throw "Alpha.1 upgrade test requires no existing Start Menu group at '$groupDir'."
    }
    foreach ($name in $soundLibraryNames) {
        $existingSound = Join-Path $soundsDir $name
        if (Test-Path -LiteralPath $existingSound) {
            throw "Alpha.1 upgrade test requires no pre-existing '$name'; refusing to overwrite a user's sound."
        }
    }

    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    New-Item -ItemType Directory -Path $appDataPath -Force | Out-Null
    New-Item -ItemType Directory -Path $soundsDir -Force | Out-Null

    $setupArgs = @(
        '/VERYSILENT',
        '/SUPPRESSMSGBOXES',
        '/NORESTART',
        '/SP-',
        "/DIR=$installDir"
    )

    # Install the exact published alpha.1 package, not a locally rebuilt approximation.
    $previousInstall = Start-Process -FilePath $resolvedPreviousSetup -ArgumentList ($setupArgs -join ' ') -Wait -PassThru -WindowStyle Hidden
    if ($previousInstall.ExitCode -ne 0) {
        throw "Published alpha.1 Setup returned exit code $($previousInstall.ExitCode)."
    }
    $groupDirectoryOwned = Test-Path -LiteralPath $groupDir -PathType Container

    foreach ($requiredPath in @($hostExe, $iconPath, $uninstaller, $hostShortcut)) {
        if (-not (Test-Path -LiteralPath $requiredPath -PathType Leaf)) {
            throw "Published alpha.1 install did not create required file: $requiredPath"
        }
    }
    $previousHostSHA256 = (Get-FileHash -LiteralPath $hostExe -Algorithm SHA256).Hash
    if ($previousHostSHA256 -eq $expectedCurrentHostSHA256) {
        throw 'The published alpha.1 install unexpectedly matches the current host binary; this would not exercise an upgrade.'
    }

    $previousRun = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
    if ($null -eq $previousRun) {
        throw 'Published alpha.1 Setup did not create its expected per-user startup entry.'
    }
    $previousRunCommand = [string]$previousRun.$runValueName
    if ($previousRunCommand -notlike "*$hostExe*" -or $previousRunCommand -notlike '*--background*') {
        throw "Published alpha.1 startup entry does not target this test installation: $previousRunCommand"
    }

    # Disable startup, edit an existing sound and add user data before upgrading.
    Remove-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction Stop
    [IO.File]::WriteAllText($settingsSentinel, 'Settings created before the alpha.1 upgrade must survive.')
    Copy-Item -LiteralPath $sourceEditedSound -Destination $editedSound -Force
    Copy-Item -LiteralPath $sourceUserSound -Destination $soundSentinel -Force
    $settingsSHA256 = (Get-FileHash -LiteralPath $settingsSentinel -Algorithm SHA256).Hash
    $editedSoundSHA256 = (Get-FileHash -LiteralPath $editedSound -Algorithm SHA256).Hash
    $userSoundSHA256 = (Get-FileHash -LiteralPath $soundSentinel -Algorithm SHA256).Hash

    # Upgrade the real alpha.1 installation in place with the current build.
    $currentInstall = Start-Process -FilePath $resolvedCurrentSetup -ArgumentList ($setupArgs -join ' ') -Wait -PassThru -WindowStyle Hidden
    if ($currentInstall.ExitCode -ne 0) {
        throw "Current Setup upgrade over published alpha.1 returned exit code $($currentInstall.ExitCode)."
    }
    $groupDirectoryOwned = $groupDirectoryOwned -or (Test-Path -LiteralPath $groupDir -PathType Container)

    foreach ($requiredPath in @($hostExe, $iconPath, $uninstaller, $hostShortcut)) {
        if (-not (Test-Path -LiteralPath $requiredPath -PathType Leaf)) {
            throw "Upgrade from published alpha.1 left a required installation file missing: $requiredPath"
        }
    }

    $currentHostSHA256 = (Get-FileHash -LiteralPath $hostExe -Algorithm SHA256).Hash
    if ($currentHostSHA256 -ne $expectedCurrentHostSHA256) {
        throw 'Upgrade from published alpha.1 did not install the current FartClock.exe.'
    }
    if ($currentHostSHA256 -eq $previousHostSHA256) {
        throw 'Upgrade from published alpha.1 did not replace the previous host executable.'
    }
    if (Test-Path -LiteralPath $rollbackBackup) {
        throw 'Upgrade from published alpha.1 left its temporary rollback backup behind.'
    }
    if ((Test-Path -LiteralPath $legacyFinderExe) -or (Test-Path -LiteralPath $legacyFinderShortcut)) {
        throw 'Upgrade from published alpha.1 did not remove obsolete Finder files.'
    }

    $shortcuts = @(Get-ChildItem -LiteralPath $groupDir -Filter '*.lnk' -File -ErrorAction SilentlyContinue)
    if ($shortcuts.Count -ne 1 -or $shortcuts[0].Name -ne 'FartClock.lnk') {
        throw "Upgrade from published alpha.1 must leave exactly one host shortcut. Found: $($shortcuts.Name -join ', ')."
    }

    $runAfterUpgrade = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
    if ($null -ne $runAfterUpgrade) {
        throw 'Upgrade from published alpha.1 re-enabled Windows startup after the user had disabled it.'
    }
    if ((Get-FileHash -LiteralPath $settingsSentinel -Algorithm SHA256).Hash -ne $settingsSHA256 -or
        (Get-FileHash -LiteralPath $editedSound -Algorithm SHA256).Hash -ne $editedSoundSHA256 -or
        (Get-FileHash -LiteralPath $soundSentinel -Algorithm SHA256).Hash -ne $userSoundSHA256) {
        throw 'Upgrade from published alpha.1 modified settings, an edited bundled sound or a user-added sound.'
    }

    foreach ($name in $soundLibraryNames) {
        if (-not (Test-Path -LiteralPath (Join-Path $soundsDir $name) -PathType Leaf)) {
            throw "Upgrade from published alpha.1 did not leave the sound library entry '$name' in place."
        }
    }

    # A normal uninstall removes only program files/startup registration; user data stays.
    $remove = Start-Process -FilePath $uninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru -WindowStyle Hidden
    if ($remove.ExitCode -ne 0) {
        throw "Uninstaller after alpha.1 upgrade returned exit code $($remove.ExitCode)."
    }
    $uninstallStarted = $true

    foreach ($path in @($hostExe, $iconPath, $hostShortcut, $uninstaller, $rollbackBackup)) {
        if (Test-Path -LiteralPath $path) {
            throw "Uninstall after alpha.1 upgrade left installed file/shortcut behind: $path"
        }
    }
    $runAfterUninstall = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
    if ($null -ne $runAfterUninstall) {
        throw 'Uninstall after alpha.1 upgrade did not remove the FartClock startup entry.'
    }
    foreach ($path in @($settingsSentinel, $editedSound, $soundSentinel)) {
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
            throw "Uninstall after alpha.1 upgrade removed preserved user data: $path"
        }
    }

    Write-Host 'Published alpha.1 upgrade passed: original installer verified by SHA-256, host replaced with current build, startup preference and user data preserved, and uninstall kept settings/sounds.' -ForegroundColor Green
}
finally {
    if ((Test-Path -LiteralPath $uninstaller -PathType Leaf) -and -not $uninstallStarted) {
        try {
            $cleanup = Start-Process -FilePath $uninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru -WindowStyle Hidden
            if ($cleanup.ExitCode -ne 0) {
                Write-Warning "Alpha.1 upgrade-test cleanup uninstaller returned exit code $($cleanup.ExitCode)."
            }
        }
        catch {
            Write-Warning ('Alpha.1 upgrade-test cleanup failed: ' + $_.Exception.Message)
        }
    }

    if (Test-Path -LiteralPath $runKeyPath) {
        $leftoverRun = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
        if ($null -ne $leftoverRun -and ([string]$leftoverRun.$runValueName).Contains($installDir)) {
            Remove-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
        }
    }
    if ($groupDirectoryOwned) {
        Remove-Item -LiteralPath $groupDir -Recurse -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -LiteralPath $testRoot -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $settingsSentinel -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $soundSentinel -Force -ErrorAction SilentlyContinue

    if ($soundLibraryOwned) {
        foreach ($name in $soundLibraryNames) {
            Remove-Item -LiteralPath (Join-Path $soundsDir $name) -Force -ErrorAction SilentlyContinue
        }
    }
    if (-not $soundsDirectoryExisted -and (Test-Path -LiteralPath $soundsDir) -and
        -not (Get-ChildItem -LiteralPath $soundsDir -Force -ErrorAction SilentlyContinue | Select-Object -First 1)) {
        Remove-Item -LiteralPath $soundsDir -Force -ErrorAction SilentlyContinue
    }
    if (-not $appDataDirectoryExisted -and (Test-Path -LiteralPath $appDataPath) -and
        -not (Get-ChildItem -LiteralPath $appDataPath -Force -ErrorAction SilentlyContinue | Select-Object -First 1)) {
        Remove-Item -LiteralPath $appDataPath -Force -ErrorAction SilentlyContinue
    }
}
