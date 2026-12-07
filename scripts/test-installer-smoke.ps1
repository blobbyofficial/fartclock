param(
    [string]$SetupPath = 'build/installer/FartClock-Setup.exe'
)

$ErrorActionPreference = 'Stop'

$resolvedSetup = (Resolve-Path -LiteralPath $SetupPath -ErrorAction Stop).Path
$runKeyPath = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$programsPath = [Environment]::GetFolderPath([Environment+SpecialFolder]::Programs)
$appDataPath = Join-Path ([Environment]::GetFolderPath([Environment+SpecialFolder]::ApplicationData)) 'FartClock'
$tempRoot = if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { [IO.Path]::GetTempPath() }
$testId = [guid]::NewGuid().ToString('N')
$testRoot = Join-Path $tempRoot ('FartClock-Installer-Smoke-' + $testId)
$installDir = Join-Path $testRoot 'InstalledHost'
$groupName = 'FartClock-Installer-Smoke-' + $testId
$groupDir = Join-Path $programsPath $groupName
$hostExe = Join-Path $installDir 'FartClock.exe'
$iconPath = Join-Path $installDir 'assets\icon.ico'
$finderExe = Join-Path $installDir 'FartClock-Finder.exe'
$hostShortcut = Join-Path $groupDir 'FartClock.lnk'
$legacyFinderShortcut = Join-Path $groupDir 'FartClock Finder.lnk'
$runValueName = 'FartClock'
$uninstaller = Join-Path $installDir 'unins000.exe'
$sentinelName = 'installer-smoke-' + $testId + '.txt'
$soundsDir = Join-Path $appDataPath 'sounds'
$settingsSentinel = Join-Path $appDataPath $sentinelName
$soundSentinel = Join-Path $soundsDir $sentinelName
$uninstallStarted = $false

try {
    if (Test-Path -LiteralPath $runKeyPath) {
        $existingRun = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
        if ($null -ne $existingRun) {
            throw 'Installer smoke test requires a clean HKCU Run entry named FartClock; refusing to overwrite an existing startup entry.'
        }
    }

    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    New-Item -ItemType Directory -Path $groupDir -Force | Out-Null
    New-Item -ItemType Directory -Path $appDataPath -Force | Out-Null
    New-Item -ItemType Directory -Path $soundsDir -Force | Out-Null

    # Simulate the two legacy Finder leftovers from the former combined installer.
    Set-Content -LiteralPath (Join-Path $installDir 'FartClock-Finder.exe') -Value 'legacy finder placeholder'
    Set-Content -LiteralPath $legacyFinderShortcut -Value 'legacy finder shortcut placeholder'

    [IO.File]::WriteAllText($settingsSentinel, 'Installer must preserve this user-data file.')
    [IO.File]::WriteAllBytes($soundSentinel, [byte[]]@(0x52, 0x49, 0x46, 0x46))

    $setupArgs = @(
        '/VERYSILENT',
        '/SUPPRESSMSGBOXES',
        '/NORESTART',
        '/SP-',
        "/DIR=$installDir",
        "/GROUP=$groupName"
    )
    $setupProcess = Start-Process -FilePath $resolvedSetup -ArgumentList ($setupArgs -join ' ') -Wait -PassThru -WindowStyle Hidden
    if ($setupProcess.ExitCode -ne 0) {
        throw "Victim Setup returned exit code $($setupProcess.ExitCode)."
    }

    foreach ($path in @($hostExe, $iconPath, $uninstaller, $hostShortcut)) {
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
            throw "Fresh install did not create required file: $path"
        }
    }
    if (Test-Path -LiteralPath $finderExe) {
        throw 'Victim Setup installed the Finder executable; the packages must remain separate.'
    }
    if (Test-Path -LiteralPath $legacyFinderShortcut) {
        throw 'Upgrade cleanup did not remove the legacy Finder Start Menu shortcut.'
    }

    $runEntry = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction Stop
    $runCommand = [string]$runEntry.$runValueName
    if ($runCommand -notlike "*$hostExe*" -or $runCommand -notlike '*--background*') {
        throw "Per-user startup entry does not target the installed host in background mode: $runCommand"
    }

    if (-not (Test-Path -LiteralPath $settingsSentinel -PathType Leaf) -or
        -not (Test-Path -LiteralPath $soundSentinel -PathType Leaf)) {
        throw 'Fresh installation modified user-data sentinels outside the application install directory.'
    }

    $uninstallProcess = Start-Process -FilePath $uninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru -WindowStyle Hidden
    if ($uninstallProcess.ExitCode -ne 0) {
        throw "Silent uninstaller returned exit code $($uninstallProcess.ExitCode)."
    }
    $uninstallStarted = $true

    if (Test-Path -LiteralPath $hostExe) {
        throw 'Uninstall did not remove FartClock.exe.'
    }
    if (Test-Path -LiteralPath $iconPath) {
        throw 'Uninstall did not remove the installed host icon.'
    }
    if (Test-Path -LiteralPath $hostShortcut) {
        throw 'Uninstall did not remove the FartClock Start Menu shortcut.'
    }

    $remainingRun = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
    if ($null -ne $remainingRun) {
        throw 'Uninstall did not remove the per-user FartClock startup entry.'
    }

    if (-not (Test-Path -LiteralPath $settingsSentinel -PathType Leaf) -or
        -not (Test-Path -LiteralPath $soundSentinel -PathType Leaf)) {
        throw 'Uninstall removed user settings or uploaded sounds; ordinary uninstall must preserve user data.'
    }

    Write-Host 'Windows installer smoke test passed: install, host-only contents, startup registration, shortcuts, legacy Finder cleanup, uninstall and user-data preservation.' -ForegroundColor Green
}
finally {
    # Best-effort cleanup is confined to this uniquely named CI smoke-test installation.
    if ((Test-Path -LiteralPath $uninstaller -PathType Leaf) -and -not $uninstallStarted) {
        try {
            $cleanupProcess = Start-Process -FilePath $uninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru -WindowStyle Hidden
            if ($cleanupProcess.ExitCode -ne 0) { throw "Cleanup uninstaller returned exit code $($cleanupProcess.ExitCode)." }
        }
        catch {
            Write-Warning ('Smoke-test cleanup uninstall failed: ' + $_.Exception.Message)
        }
    }

    if (Test-Path -LiteralPath $runKeyPath) {
        $leftoverRun = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
        if ($null -ne $leftoverRun -and ([string]$leftoverRun.$runValueName).Contains($installDir)) {
            Remove-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
        }
    }

    Remove-Item -LiteralPath $testRoot -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $groupDir -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $settingsSentinel -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $soundSentinel -Force -ErrorAction SilentlyContinue

    if ((Test-Path -LiteralPath $soundsDir) -and
        -not (Get-ChildItem -LiteralPath $soundsDir -Force -ErrorAction SilentlyContinue | Select-Object -First 1)) {
        Remove-Item -LiteralPath $soundsDir -Force -ErrorAction SilentlyContinue
    }
    if ((Test-Path -LiteralPath $appDataPath) -and
        -not (Get-ChildItem -LiteralPath $appDataPath -Force -ErrorAction SilentlyContinue | Select-Object -First 1)) {
        Remove-Item -LiteralPath $appDataPath -Force -ErrorAction SilentlyContinue
    }
}
