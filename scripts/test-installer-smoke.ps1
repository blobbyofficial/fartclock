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
$groupName = 'FartClock'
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
$appDataDirectoryExisted = Test-Path -LiteralPath $appDataPath -PathType Container
$soundsDirectoryExisted = Test-Path -LiteralPath $soundsDir -PathType Container
$settingsSentinel = Join-Path $appDataPath $sentinelName
$soundSentinel = Join-Path $soundsDir $sentinelName
$soundLibraryNames = @('Fart 1.wav', 'Fart 2.wav', 'Fart 3.wav', 'Fart 4.wav')
$soundLibraryOwned = $false
$customSoundSentinel = Join-Path $soundsDir ('FartClock-user-sound-' + $testId + '.wav')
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

    $runEntry = Get-ItemProperty -LiteralPath $runKeyPath -Name $runValueName -ErrorAction Stop
    $runCommand = [string]$runEntry.$runValueName
    if ($runCommand -notlike "*$hostExe*" -or $runCommand -notlike '*--background*') {
        throw "Per-user startup entry does not target the installed host in background mode: $runCommand"
    }

    [IO.File]::WriteAllText($settingsSentinel, 'Installer must preserve this user-data file.')
    [IO.File]::WriteAllBytes($soundSentinel, [byte[]]@(0x52, 0x49, 0x46, 0x46))

    # Seed the files created by the previous combined installer, then run Setup
    # again over the same AppId, install directory and default Start Menu group.
    Set-Content -LiteralPath $finderExe -Value 'legacy Finder executable placeholder'
    Set-Content -LiteralPath $legacyFinderShortcut -Value 'legacy Finder shortcut placeholder'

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
    Write-Host 'Windows installer lifecycle smoke test passed: fresh install, default sound-library selection, upgrade preservation, deselected custom installation, legacy cleanup, uninstall and user-data preservation.' -ForegroundColor Green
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
