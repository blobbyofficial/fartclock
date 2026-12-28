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
$repoRoot = Split-Path -Parent $PSScriptRoot
$buildDir = Join-Path $repoRoot 'build'
$installerDir = Join-Path $repoRoot 'installer'
$programFilesX86 = [Environment]::GetFolderPath([Environment+SpecialFolder]::ProgramFilesX86)
$rollbackProbeScript = Join-Path $installerDir ('.FartClock-Rollback-' + $testId + '.iss')
$rollbackProbePayload = Join-Path $buildDir ('FartClock-Rollback-Missing-' + $testId + '.dat')
$rollbackProbeOutputDir = Join-Path $buildDir ('installer-rollback-' + $testId)
$rollbackProbeExe = Join-Path $rollbackProbeOutputDir 'FartClock-Rollback-Probe.exe'
$rollbackProbeLog = Join-Path $tempRoot ('FartClock-Rollback-' + $testId + '.log')
$installDir = Join-Path $testRoot 'InstalledHost'
$groupName = 'FartClock'
$groupDir = Join-Path $programsPath $groupName
$hostExe = Join-Path $installDir 'FartClock.exe'
$rollbackBackup = Join-Path $installDir 'FartClock.exe.rollback'
$iconPath = Join-Path $installDir 'assets\icon.ico'
$finderExe = Join-Path $installDir 'FartClock-Finder.exe'
$hostShortcut = Join-Path $groupDir 'FartClock.lnk'
$legacyFinderShortcut = Join-Path $groupDir 'FartClock Finder.lnk'
$runValueName = 'FartClock'
$uninstaller = Join-Path $installDir 'unins000.exe'
$sentinelName = 'installer-smoke-' + $testId + '.txt'
$soundsDir = Join-Path $appDataPath 'sounds'
$appDataDirectoryExisted = Test-Path -LiteralPath $appDataPath -PathType Container
$soundsDirectoryExisted = Test-Path -LiteralPath $soundsDir -PathType Container
$settingsSentinel = Join-Path $appDataPath $sentinelName
$soundSentinel = Join-Path $soundsDir $sentinelName
$soundLibraryNames = @('Fart 1.wav', 'Fart 2.wav', 'Fart 3.wav', 'Fart 4.wav')
$soundLibraryOwned = $false
$customSoundSentinel = Join-Path $soundsDir ('FartClock-user-sound-' + $testId + '.wav')
$purgeInstallDir = Join-Path $testRoot 'InstalledWithExplicitPurge'
$purgeUninstaller = Join-Path $purgeInstallDir 'unins000.exe'
$unrelatedUserDataDir = Join-Path ([Environment]::GetFolderPath([Environment+SpecialFolder]::ApplicationData)) ('FartClock-Installer-Smoke-Unrelated-' + $testId)
$unrelatedUserDataSentinel = Join-Path $unrelatedUserDataDir 'keep.txt'
$purgeUserSoundSentinel = Join-Path $soundsDir ('FartClock-purge-test-' + $testId + '.wav')
$purgeTestEligible = -not $appDataDirectoryExisted
$uninstallStarted = $false
$mutexProcess = $null
$groupDirectoryOwned = $false

try {
    if (Test-Path -LiteralPath $runKeyPath) {
        $existingRun = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
        if ($null -ne $existingRun) {
            throw 'Installer smoke test requires a clean HKCU Run entry named FartClock; refusing to overwrite an existing startup entry.'
        }
    }
    if (Test-Path -LiteralPath $groupDir) {
        throw "Installer smoke test requires no existing Start Menu group at '$groupDir'; refusing to overwrite user shortcuts."
    }

    foreach ($name in $soundLibraryNames) {
        $existingSound = Join-Path $soundsDir $name
        if (Test-Path -LiteralPath $existingSound) {
            throw "Installer smoke test requires no pre-existing '$name' so it cannot alter a user's sound library."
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

    # Pass 1: fresh install. The installer uses DefaultGroupName=FartClock;
    # DisableProgramGroupPage means the interactive group picker is not shown.
    $setupProcess = Start-Process -FilePath $resolvedSetup -ArgumentList ($setupArgs -join ' ') -Wait -PassThru -WindowStyle Hidden
    if ($setupProcess.ExitCode -ne 0) {
        throw "Victim Setup fresh install returned exit code $($setupProcess.ExitCode)."
    }

    if (Test-Path -LiteralPath $groupDir) {
        $groupDirectoryOwned = $true
    }

    foreach ($path in @($hostExe, $iconPath, $uninstaller, $hostShortcut)) {
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
            throw "Fresh install did not create required file: $path"
        }
    }
    if (Test-Path -LiteralPath $finderExe) {
        throw 'Victim Setup installed the Finder executable; the packages must remain separate.'
    }

    $soundSources = @(Get-ChildItem -LiteralPath 'assets\sound-library' -Filter 'Fart *.wav' -File -ErrorAction SilentlyContinue |
        Where-Object { $_.Name -in $soundLibraryNames })
    if ($soundSources.Count -gt 0 -and $soundSources.Count -ne 4) {
        throw "Installer source sound library is incomplete; expected four WAVs, found $($soundSources.Count)."
    }
    if ($soundSources.Count -eq 4) {
        $soundLibraryOwned = $true
        foreach ($source in $soundSources) {
            $installedSound = Join-Path $soundsDir $source.Name
            if (-not (Test-Path -LiteralPath $installedSound -PathType Leaf)) {
                throw "Default installation did not install optional sound '$($source.Name)'."
            }
            if ((Get-FileHash -LiteralPath $source.FullName -Algorithm SHA256).Hash -ne
                (Get-FileHash -LiteralPath $installedSound -Algorithm SHA256).Hash) {
                throw "Installed sound '$($source.Name)' differs from the bundled asset."
            }
        }

        # Simulate a user edit to one bundled file and add a fifth user sound.
        # A later setup must preserve both rather than silently replace/remove them.
        Copy-Item -LiteralPath (Join-Path 'assets\sound-library' 'Fart 2.wav') -Destination (Join-Path $soundsDir 'Fart 1.wav') -Force
        [IO.File]::WriteAllBytes($customSoundSentinel, [byte[]]@(0x52,0x49,0x46,0x46,0x55,0x53,0x45,0x52))
    }

    $shortcutFiles = @(Get-ChildItem -LiteralPath $groupDir -Filter '*.lnk' -File -ErrorAction SilentlyContinue)
    if ($shortcutFiles.Count -ne 1 -or $shortcutFiles[0].Name -ne 'FartClock.lnk') {
        throw "Fresh install must create exactly one FartClock Start Menu shortcut. Found: $($shortcutFiles.Name -join ', ')."
    }

    $shell = New-Object -ComObject WScript.Shell
    $shortcut = $shell.CreateShortcut($hostShortcut)
    if ([string]::IsNullOrWhiteSpace($shortcut.TargetPath) -or
        [IO.Path]::GetFullPath($shortcut.TargetPath) -ine [IO.Path]::GetFullPath($hostExe)) {
        throw "FartClock shortcut does not target the installed host executable: $($shortcut.TargetPath)"
    }

    $freshRunEntry = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
    if ($null -ne $freshRunEntry) {
        throw 'Fresh installation unexpectedly enabled Windows auto-start. New users must explicitly opt in.'
    }
    Write-Host 'Fresh-install startup default passed: automatic Windows launch is off until the user opts in.' -ForegroundColor Green

    # Simulate the user explicitly enabling Start with Windows in Startup
    # settings. The failed and successful upgrade tests must preserve this choice.
    New-Item -Path $runKeyPath -Force | Out-Null
    $runCommand = '"' + $hostExe + '" --background'
    New-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -Value $runCommand -PropertyType String -Force | Out-Null

    [IO.File]::WriteAllText($settingsSentinel, 'Installer must preserve this user-data file.')
    [IO.File]::WriteAllBytes($soundSentinel, [byte[]]@(0x52, 0x49, 0x46, 0x46))

    # Seed legacy files before a deliberately failed upgrade. The test checks
    # whether Inno Setup restores InstallDelete targets during its rollback.
    Set-Content -LiteralPath $finderExe -Value 'legacy Finder executable placeholder'
    Set-Content -LiteralPath $legacyFinderShortcut -Value 'legacy Finder shortcut placeholder'

    # Compile an isolated probe from a temporary copy of the production script.
    # It replaces the host executable, then fails on a missing external file.
    # This adds no test-only switch or behaviour to the real release installer.
    $isccPath = Join-Path $programFilesX86 'Inno Setup 6\ISCC.exe'
    if (-not (Test-Path -LiteralPath $isccPath -PathType Leaf)) {
        throw "Inno Setup compiler was not found at '$isccPath'."
    }
    $villainExe = Join-Path $buildDir 'FartClock-Villain.exe'
    if (-not (Test-Path -LiteralPath $villainExe -PathType Leaf)) {
        throw "Rollback probe requires the separately built Villain binary at '$villainExe'."
    }
    [IO.File]::WriteAllBytes($rollbackProbePayload, [byte[]](1..32))
    $probeSource = [IO.File]::ReadAllText((Join-Path $installerDir 'FartClock.iss'))
    $originalHostEntry = 'Source: "..\build\FartClock.exe"; DestDir: "{app}"; Flags: ignoreversion'
    $probeHostEntry = 'Source: "..\build\FartClock-Villain.exe"; DestDir: "{app}"; DestName: "FartClock.exe"; Flags: ignoreversion'
    $missingExternalEntry = 'Source: "' + $rollbackProbePayload + '"; DestDir: "{app}"; ExternalSize: 32; Flags: external ignoreversion'
    $replacements = @(
        @{ Old = $originalHostEntry; New = $probeHostEntry + [Environment]::NewLine + $missingExternalEntry },
        @{ Old = 'OutputDir=..\build\installer'; New = 'OutputDir=..\build\installer-rollback-' + $testId },
        @{ Old = 'OutputBaseFilename=FartClock-Setup'; New = 'OutputBaseFilename=FartClock-Rollback-Probe' }
    )
    foreach ($replacement in $replacements) {
        if (($probeSource.Split([string]$replacement.Old).Length - 1) -ne 1) {
            throw "Could not uniquely prepare rollback probe setting: $($replacement.Old)"
        }
        $probeSource = $probeSource.Replace([string]$replacement.Old, [string]$replacement.New)
    }
    [IO.File]::WriteAllText($rollbackProbeScript, $probeSource, [Text.UTF8Encoding]::new($false))
    & $isccPath '/DMyAppVersion=0.0.0-dev' $rollbackProbeScript
    if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $rollbackProbeExe -PathType Leaf)) {
        throw "Could not compile the isolated rollback probe installer (exit code $LASTEXITCODE)."
    }

    # Keep the payload present while compiling, then remove it so Setup fails
    # only after the preceding host executable replacement has started.
    Remove-Item -LiteralPath $rollbackProbePayload -Force
    $hostHashBeforeRollback = (Get-FileHash -LiteralPath $hostExe -Algorithm SHA256).Hash
    $iconHashBeforeRollback = (Get-FileHash -LiteralPath $iconPath -Algorithm SHA256).Hash
    $settingsTextBeforeRollback = [IO.File]::ReadAllText($settingsSentinel)
    $soundSentinelHashBeforeRollback = (Get-FileHash -LiteralPath $soundSentinel -Algorithm SHA256).Hash
    $startupBeforeRollback = [string](Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction Stop).$runValueName
    $customisedSoundHashBeforeRollback = $null
    $customSoundHashBeforeRollback = $null
    if ($soundLibraryOwned) {
        $customisedSoundHashBeforeRollback = (Get-FileHash -LiteralPath (Join-Path $soundsDir 'Fart 1.wav') -Algorithm SHA256).Hash
        $customSoundHashBeforeRollback = (Get-FileHash -LiteralPath $customSoundSentinel -Algorithm SHA256).Hash
    }

    $rollbackArgs = @(
        '/VERYSILENT',
        '/SUPPRESSMSGBOXES',
        '/NORESTART',
        '/SP-',
        "/DIR=$installDir",
        "/LOG=`"$rollbackProbeLog`""
    )
    $rollbackProcess = Start-Process -FilePath $rollbackProbeExe -ArgumentList ($rollbackArgs -join ' ') -PassThru -WindowStyle Hidden
    if (-not $rollbackProcess.WaitForExit(60000)) {
        Stop-Process -Id $rollbackProcess.Id -Force -ErrorAction SilentlyContinue
        throw 'The deliberately failing rollback probe did not finish within 60 seconds.'
    }
    $rollbackProcess.Refresh()
    if ($rollbackProcess.ExitCode -eq 0) {
        throw 'The rollback probe unexpectedly succeeded although its external payload was missing.'
    }
    if (-not (Test-Path -LiteralPath $hostExe -PathType Leaf) -or
        (Get-FileHash -LiteralPath $hostExe -Algorithm SHA256).Hash -ne $hostHashBeforeRollback) {
        throw "A failed upgrade did not restore the previous FartClock.exe (Setup exit code $($rollbackProcess.ExitCode))."
    }
    if ((Get-FileHash -LiteralPath $iconPath -Algorithm SHA256).Hash -ne $iconHashBeforeRollback) {
        throw 'A failed upgrade changed the installed FartClock icon.'
    }
    # These are the working installation's required files. Obsolete Finder
    # files are intentionally removed by InstallDelete and are checked after
    # the subsequent successful upgrade below, not treated as user data.
    foreach ($requiredPath in @($hostExe, $iconPath, $uninstaller, $hostShortcut)) {
        if (-not (Test-Path -LiteralPath $requiredPath -PathType Leaf)) {
            throw "A failed upgrade left a required FartClock installation file missing: $requiredPath"
        }
    }
    if ([IO.File]::ReadAllText($settingsSentinel) -ne $settingsTextBeforeRollback -or
        (Get-FileHash -LiteralPath $soundSentinel -Algorithm SHA256).Hash -ne $soundSentinelHashBeforeRollback) {
        throw 'A failed upgrade changed the settings or uploaded-sound preservation sentinels.'
    }
    if ($soundLibraryOwned) {
        if ((Get-FileHash -LiteralPath (Join-Path $soundsDir 'Fart 1.wav') -Algorithm SHA256).Hash -ne $customisedSoundHashBeforeRollback -or
            (Get-FileHash -LiteralPath $customSoundSentinel -Algorithm SHA256).Hash -ne $customSoundHashBeforeRollback) {
            throw 'A failed upgrade changed a user-edited bundled sound or removed a user-added sound.'
        }
    }
    $startupAfterRollback = [string](Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction Stop).$runValueName
    if ($startupAfterRollback -ne $startupBeforeRollback) {
        throw 'A failed upgrade changed the existing Windows startup preference.'
    }
    if (Test-Path -LiteralPath $rollbackBackup) {
        throw 'A failed upgrade restored the host but left its temporary rollback backup behind.'
    }
    Write-Host 'Rollback probe passed: failed upgrade restored the previous host, legacy files, startup preference and user data.' -ForegroundColor Green

    # A successful repair/upgrade must also preserve an explicitly enabled
    # startup preference, not merely preserve the disabled case tested below.
    $startupBeforeEnabledUpgrade = [string](Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction Stop).$runValueName
    $enabledUpgradeProcess = Start-Process -FilePath $resolvedSetup -ArgumentList ($setupArgs -join ' ') -Wait -PassThru -WindowStyle Hidden
    if ($enabledUpgradeProcess.ExitCode -ne 0) {
        throw "Victim Setup upgrade with startup enabled returned exit code $($enabledUpgradeProcess.ExitCode)."
    }
    $startupAfterEnabledUpgrade = [string](Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction Stop).$runValueName
    if ($startupAfterEnabledUpgrade -ne $startupBeforeEnabledUpgrade) {
        throw 'A successful upgrade changed the explicitly enabled Windows startup preference.'
    }

    # Simulate a hard interruption after an executable swap: leave the
    # previous host in the recovery slot and a different binary at FartClock.exe.
    # The next successful Setup must recover the known-good host before replacing it.
    Copy-Item -LiteralPath $hostExe -Destination $rollbackBackup -Force
    Copy-Item -LiteralPath $villainExe -Destination $hostExe -Force

    # Simulate the user disabling startup from the dashboard/tray. An upgrade
    # must read that current Run-key state and leave it disabled.
    Remove-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction Stop
    # Pass 2: upgrade/repair existing installation. Do not pass /UPDATE here:
    # this test validates replacement/cleanup without starting a host process.
    $upgradeProcess = Start-Process -FilePath $resolvedSetup -ArgumentList ($setupArgs -join ' ') -Wait -PassThru -WindowStyle Hidden
    if ($upgradeProcess.ExitCode -ne 0) {
        throw "Victim Setup upgrade returned exit code $($upgradeProcess.ExitCode)."
    }

    foreach ($path in @($hostExe, $iconPath, $uninstaller, $hostShortcut)) {
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
            throw "Upgrade did not preserve/recreate required host file: $path"
        }
    }
    if (Test-Path -LiteralPath $rollbackBackup) {
        throw 'A successful upgrade left its temporary rollback backup behind.'
    }
    $expectedHostHash = (Get-FileHash -LiteralPath (Join-Path $buildDir 'FartClock.exe') -Algorithm SHA256).Hash
    $actualHostHash = (Get-FileHash -LiteralPath $hostExe -Algorithm SHA256).Hash
    if ($actualHostHash -ne $expectedHostHash) {
        throw 'A successful upgrade did not replace a recovered interrupted host with the current FartClock executable.'
    }
    if (Test-Path -LiteralPath $finderExe) {
        throw 'Upgrade did not remove the legacy bundled Finder executable.'
    }
    if (Test-Path -LiteralPath $legacyFinderShortcut) {
        throw 'Upgrade did not remove the legacy Finder Start Menu shortcut.'
    }

    $shortcutFiles = @(Get-ChildItem -LiteralPath $groupDir -Filter '*.lnk' -File -ErrorAction SilentlyContinue)
    if ($shortcutFiles.Count -ne 1 -or $shortcutFiles[0].Name -ne 'FartClock.lnk') {
        throw "Upgrade must leave exactly one FartClock Start Menu shortcut. Found: $($shortcutFiles.Name -join ', ')."
    }

    $runEntryAfterUpgrade = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
    if ($null -ne $runEntryAfterUpgrade) {
        throw 'Upgrade re-enabled Windows startup after the user had disabled it.'
    }

    if (-not (Test-Path -LiteralPath $settingsSentinel -PathType Leaf) -or
        -not (Test-Path -LiteralPath $soundSentinel -PathType Leaf)) {
        throw 'Fresh install or upgrade modified user-data sentinels outside the application install directory.'
    }

    if ($soundLibraryOwned) {
        $customisedSound = Join-Path $soundsDir 'Fart 1.wav'
        $expectedUserHash = (Get-FileHash -LiteralPath (Join-Path 'assets\sound-library' 'Fart 2.wav') -Algorithm SHA256).Hash
        if ((Get-FileHash -LiteralPath $customisedSound -Algorithm SHA256).Hash -ne $expectedUserHash) {
            throw 'Upgrade overwrote a user-edited bundled sound despite onlyifdoesntexist.'
        }
        if (-not (Test-Path -LiteralPath $customSoundSentinel -PathType Leaf)) {
            throw 'Upgrade removed a user-added sound from the per-user library.'
        }
    }

    # Re-enable startup to verify the uninstaller refuses to remove the Run
    # entry while FartClock is running, then cleans it on ordinary uninstall.
    $startupCommand = '"' + $hostExe + '" --background'
    New-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -Value $startupCommand -PropertyType String -Force | Out-Null

    # Hold the exact named mutex used by the real host process, then prove the
    # Inno Setup uninstaller refuses to remove the installation while it exists.
    # This is an automated guard test; it does not replace a physical test with
    # the actual tray process running.
    $mutexReady = Join-Path $testRoot 'mutex-ready.txt'
    $mutexScript = Join-Path $testRoot 'hold-single-instance-mutex.ps1'
    @'
param([Parameter(Mandatory = $true)][string]$ReadyPath)
$mutex = [System.Threading.Mutex]::new($false, 'FartClock.SingleInstance')
try {
    [IO.File]::WriteAllText($ReadyPath, 'ready')
    Start-Sleep -Seconds 45
}
finally {
    $mutex.Dispose()
}
'@ | Set-Content -LiteralPath $mutexScript -Encoding utf8

    $powershellPath = (Get-Process -Id $PID).Path
    $mutexArguments = '-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "' +
        $mutexScript + '" -ReadyPath "' + $mutexReady + '"'
    $mutexProcess = Start-Process -FilePath $powershellPath -ArgumentList $mutexArguments -PassThru -WindowStyle Hidden

    $mutexDeadline = (Get-Date).AddSeconds(10)
    while (-not (Test-Path -LiteralPath $mutexReady -PathType Leaf) -and
        -not $mutexProcess.HasExited -and (Get-Date) -lt $mutexDeadline) {
        Start-Sleep -Milliseconds 100
        $mutexProcess.Refresh()
    }
    if (-not (Test-Path -LiteralPath $mutexReady -PathType Leaf)) {
        throw 'Could not start the test process that holds FartClock.SingleInstance.'
    }

    $guardAttempt = Start-Process -FilePath $uninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru -WindowStyle Hidden
    if (-not (Test-Path -LiteralPath $hostExe -PathType Leaf) -or
        -not (Test-Path -LiteralPath $hostShortcut -PathType Leaf)) {
        throw 'Uninstall removed program files while FartClock.SingleInstance was held.'
    }
    $guardRunEntry = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
    if ($null -eq $guardRunEntry -or ([string]$guardRunEntry.$runValueName) -ne $startupCommand) {
        throw 'Uninstall removed or altered the per-user startup entry while FartClock.SingleInstance was held.'
    }
    Write-Host 'Uninstall guard passed: installation and startup registration survived while FartClock.SingleInstance was held.' -ForegroundColor Green

    Stop-Process -Id $mutexProcess.Id -Force -ErrorAction Stop
    Wait-Process -Id $mutexProcess.Id -Timeout 10 -ErrorAction SilentlyContinue
    $mutexProcess = $null

    # Seed only the installer-owned recovery filename so ordinary uninstall
    # proves it removes this backup without touching user settings or sounds.
    Set-Content -LiteralPath $rollbackBackup -Value 'installer smoke stale rollback backup'
    $uninstallProcess = Start-Process -FilePath $uninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru -WindowStyle Hidden
    if ($uninstallProcess.ExitCode -ne 0) {
        throw "Silent uninstaller returned exit code $($uninstallProcess.ExitCode)."
    }
    $uninstallStarted = $true

    foreach ($path in @($hostExe, $iconPath, $hostShortcut)) {
        if (Test-Path -LiteralPath $path) {
            throw "Uninstall did not remove installed file/shortcut: $path"
        }
    }
    if (Test-Path -LiteralPath $rollbackBackup) {
        throw 'Uninstall did not remove the installer-owned rollback executable backup.'
    }

    $remainingRun = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction SilentlyContinue
    if ($null -ne $remainingRun) {
        throw 'Uninstall did not remove the per-user FartClock startup entry.'
    }

    if (-not (Test-Path -LiteralPath $settingsSentinel -PathType Leaf) -or
        -not (Test-Path -LiteralPath $soundSentinel -PathType Leaf)) {
        throw 'Uninstall removed user settings or uploaded sounds; ordinary uninstall must preserve user data.'
    }

    if ($soundLibraryOwned) {
        foreach ($name in $soundLibraryNames) {
            if (-not (Test-Path -LiteralPath (Join-Path $soundsDir $name) -PathType Leaf)) {
                throw "Uninstall removed the per-user sound '$name'; sound library files must be preserved."
            }
        }
        if (-not (Test-Path -LiteralPath $customSoundSentinel -PathType Leaf)) {
            throw 'Uninstall removed a user-added sound file.'
        }

        # Remove only the four files this smoke test proved were absent beforehand.
        foreach ($name in $soundLibraryNames) {
            Remove-Item -LiteralPath (Join-Path $soundsDir $name) -Force
        }
        Remove-Item -LiteralPath $customSoundSentinel -Force
        $soundLibraryOwned = $false
    }

    if ($purgeTestEligible) {
        # Only exercise recursive data removal when this test began with no
        # existing %APPDATA%\FartClock directory. Never use the purge switch
        # against a developer's or runner's pre-existing user data.
        New-Item -ItemType Directory -Path $unrelatedUserDataDir -Force | Out-Null
        [IO.File]::WriteAllText($unrelatedUserDataSentinel, 'This sibling data must survive FartClock cleanup.')
        [IO.File]::WriteAllBytes($purgeUserSoundSentinel, [byte[]]@(0x52,0x49,0x46,0x46,0x50,0x55,0x52,0x47))

        try {
            $purgeSetupArgs = @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART','/SP-',"/DIR=$purgeInstallDir")
            $purgeSetup = Start-Process -FilePath $resolvedSetup -ArgumentList ($purgeSetupArgs -join ' ') -Wait -PassThru -WindowStyle Hidden
            if ($purgeSetup.ExitCode -ne 0 -or -not (Test-Path -LiteralPath $purgeUninstaller -PathType Leaf)) {
                throw "Explicit-cleanup test installation failed (exit code $($purgeSetup.ExitCode))."
            }
            if (-not (Test-Path -LiteralPath $settingsSentinel -PathType Leaf) -or
                -not (Test-Path -LiteralPath $purgeUserSoundSentinel -PathType Leaf)) {
                throw 'The explicit-cleanup test did not begin with its settings and uploaded-sound sentinels.'
            }

            $purgeRemoval = Start-Process -FilePath $purgeUninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /PURGEUSERDATA' -Wait -PassThru -WindowStyle Hidden
            if ($purgeRemoval.ExitCode -ne 0) {
                throw "Explicit user-data cleanup returned exit code $($purgeRemoval.ExitCode)."
            }
            if (Test-Path -LiteralPath $appDataPath) {
                throw 'The explicit /PURGEUSERDATA uninstall left the FartClock per-user data directory behind.'
            }
            if (-not (Test-Path -LiteralPath $unrelatedUserDataSentinel -PathType Leaf)) {
                throw 'The explicit /PURGEUSERDATA uninstall removed a neighbouring application-data directory.'
            }
            Write-Host 'Explicit cleanup passed: /PURGEUSERDATA removed only the FartClock per-user data directory and preserved neighbouring data.' -ForegroundColor Green
        }
        finally {
            # This directory did not exist before the smoke test, so any
            # remaining contents are exclusively test-owned if a purge fails.
            if (Test-Path -LiteralPath $purgeUninstaller -PathType Leaf) {
                try {
                    $cleanupPurge = Start-Process -FilePath $purgeUninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /PURGEUSERDATA' -Wait -PassThru -WindowStyle Hidden
                    if ($cleanupPurge.ExitCode -ne 0) {
                        Write-Warning "Explicit-cleanup test uninstall retry returned $($cleanupPurge.ExitCode)."
                    }
                }
                catch {
                    Write-Warning ('Explicit-cleanup test uninstall retry failed: ' + $_.Exception.Message)
                }
            }
            if (-not $appDataDirectoryExisted -and (Test-Path -LiteralPath $appDataPath)) {
                Remove-Item -LiteralPath $appDataPath -Recurse -Force -ErrorAction SilentlyContinue
            }
            Remove-Item -LiteralPath $purgeInstallDir -Recurse -Force -ErrorAction SilentlyContinue
            Remove-Item -LiteralPath $unrelatedUserDataDir -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
    else {
        Write-Host 'Explicit cleanup test skipped: pre-existing %APPDATA%\\FartClock data was detected and will be preserved.' -ForegroundColor Yellow
    }

    if ($soundSources.Count -eq 4) {
        # Explicitly select no optional components. This also avoids reusing the
        # full-install component selection retained from the earlier AppId install.
        $customInstallDir = Join-Path $testRoot 'InstalledWithoutSoundLibrary'
        $customHostExe = Join-Path $customInstallDir 'FartClock.exe'
        $customArgs = @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART','/SP-',"/DIR=$customInstallDir",'/COMPONENTS=')
        $customSetup = Start-Process -FilePath $resolvedSetup -ArgumentList ($customArgs -join ' ') -Wait -PassThru -WindowStyle Hidden
        if ($customSetup.ExitCode -ne 0 -or -not (Test-Path -LiteralPath $customHostExe -PathType Leaf)) {
            throw 'Custom installer type did not install the host application.'
        }
        foreach ($name in $soundLibraryNames) {
            if (Test-Path -LiteralPath (Join-Path $soundsDir $name)) {
                throw "Custom installation should let users deselect the sound library, but '$name' was installed."
            }
        }
        $customUninstaller = Join-Path $customInstallDir 'unins000.exe'
        $customRemoval = Start-Process -FilePath $customUninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru -WindowStyle Hidden
        if ($customRemoval.ExitCode -ne 0) { throw 'Custom-type installer cleanup failed.' }
    }
    Write-Host 'Windows installer lifecycle smoke test passed: fresh install, failed-upgrade rollback, upgrade preservation, deselected custom installation, legacy cleanup, uninstall and user-data preservation.' -ForegroundColor Green
}
finally {
    # Best-effort cleanup is confined to this uniquely named CI smoke-test installation.
    if ($null -ne $mutexProcess) {
        Stop-Process -Id $mutexProcess.Id -Force -ErrorAction SilentlyContinue
    }

    if ((Test-Path -LiteralPath $uninstaller -PathType Leaf) -and -not $uninstallStarted) {
        try {
            $cleanupProcess = Start-Process -FilePath $uninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru -WindowStyle Hidden
            if ($cleanupProcess.ExitCode -ne 0) {
                throw "Cleanup uninstaller returned exit code $($cleanupProcess.ExitCode)."
            }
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

    if ($groupDirectoryOwned) {
        Remove-Item -LiteralPath $groupDir -Recurse -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -LiteralPath $testRoot -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $rollbackProbeScript -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $rollbackProbePayload -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $rollbackProbeOutputDir -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $rollbackProbeLog -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $settingsSentinel -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $soundSentinel -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $customSoundSentinel -Force -ErrorAction SilentlyContinue

    if (-not $soundsDirectoryExisted -and (Test-Path -LiteralPath $soundsDir) -and
        -not (Get-ChildItem -LiteralPath $soundsDir -Force -ErrorAction SilentlyContinue | Select-Object -First 1)) {
        Remove-Item -LiteralPath $soundsDir -Force -ErrorAction SilentlyContinue
    }
    if (-not $appDataDirectoryExisted -and (Test-Path -LiteralPath $appDataPath) -and
        -not (Get-ChildItem -LiteralPath $appDataPath -Force -ErrorAction SilentlyContinue | Select-Object -First 1)) {
        Remove-Item -LiteralPath $appDataPath -Force -ErrorAction SilentlyContinue
    }
}
