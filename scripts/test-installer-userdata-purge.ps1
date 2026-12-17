param(
    [string]$SetupPath = 'build/installer/FartClock-Setup.exe'
)

$ErrorActionPreference = 'Stop'
$resolvedSetup = (Resolve-Path -LiteralPath $SetupPath -ErrorAction Stop).Path
$appDataPath = Join-Path ([Environment]::GetFolderPath([Environment+SpecialFolder]::ApplicationData)) 'FartClock'
$runKeyPath = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$programsPath = [Environment]::GetFolderPath([Environment+SpecialFolder]::Programs)
$groupDir = Join-Path $programsPath 'FartClock'
$tempRoot = if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { [IO.Path]::GetTempPath() }
$testId = [guid]::NewGuid().ToString('N')
$testRoot = Join-Path $tempRoot ('FartClock-UserData-Purge-' + $testId)
$installDir = Join-Path $testRoot 'InstalledHost'
$hostExe = Join-Path $installDir 'FartClock.exe'
$uninstaller = Join-Path $installDir 'unins000.exe'
$settingsSentinel = Join-Path $appDataPath ('purge-settings-' + $testId + '.txt')
$soundDir = Join-Path $appDataPath 'sounds'
$soundSentinel = Join-Path $soundDir ('purge-user-sound-' + $testId + '.wav')
$groupDirectoryOwned = $false
$dataDirectoryOwned = $false

try {
    # This test deletes the complete per-user FartClock data directory. Refuse
    # to start if it exists so a hosted runner or developer's data is untouched.
    if (Test-Path -LiteralPath $appDataPath) {
        throw "Refusing purge test because user data already exists at '$appDataPath'."
    }
    if (Test-Path -LiteralPath $groupDir) {
        throw "Refusing purge test because a Start Menu group already exists at '$groupDir'."
    }
    if (Test-Path -LiteralPath $runKeyPath) {
        $existingRun = Get-ItemProperty -LiteralPath $runKeyPath -Name 'FartClock' -ErrorAction SilentlyContinue
        if ($null -ne $existingRun) {
            throw 'Refusing purge test because the FartClock startup entry already exists.'
        }
    }

    # The app-data path was confirmed absent; this test now owns any folder it creates.
    $dataDirectoryOwned = $true

    # The Start Menu group was also confirmed absent; this test owns its creation.
    $groupDirectoryOwned = $true

    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    $arguments = @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART','/SP-',"/DIR=$installDir")
    $install = Start-Process -FilePath $resolvedSetup -ArgumentList ($arguments -join ' ') -Wait -PassThru -WindowStyle Hidden
    if ($install.ExitCode -ne 0) {
        throw "FartClock Setup returned exit code $($install.ExitCode)."
    }
    $groupDirectoryOwned = Test-Path -LiteralPath $groupDir -PathType Container

    foreach ($path in @($hostExe,$uninstaller)) {
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
            throw "Fresh install did not create required file: $path"
        }
    }

    New-Item -ItemType Directory -Path $soundDir -Force | Out-Null
    [IO.File]::WriteAllText($settingsSentinel,'Explicit cleanup test settings marker.')
    [IO.File]::WriteAllBytes($soundSentinel,[byte[]]@(0x52,0x49,0x46,0x46,0x50,0x55,0x52,0x47,0x45))
    if (-not (Test-Path -LiteralPath $settingsSentinel -PathType Leaf) -or
        -not (Test-Path -LiteralPath $soundSentinel -PathType Leaf)) {
        throw 'Could not create the user-data cleanup sentinels.'
    }

    # This switch selects the same opt-in path as choosing Yes in the
    # interactive uninstall prompt, while keeping CI deterministic and silent.
    $remove = Start-Process -FilePath $uninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /PURGEUSERDATA' -Wait -PassThru -WindowStyle Hidden
    if ($remove.ExitCode -ne 0) {
        throw "Purge uninstall returned exit code $($remove.ExitCode)."
    }
    if (Test-Path -LiteralPath $appDataPath) {
        throw "Explicit purge uninstall left the per-user data directory behind: $appDataPath"
    }
    if ((Test-Path -LiteralPath $hostExe) -or (Test-Path -LiteralPath $uninstaller)) {
        throw 'Explicit purge uninstall left installed application files behind.'
    }
    if (Test-Path -LiteralPath $groupDir) {
        throw 'Explicit purge uninstall left the Start Menu group behind.'
    }
    if (Test-Path -LiteralPath $runKeyPath) {
        $leftover = Get-ItemProperty -LiteralPath $runKeyPath -Name 'FartClock' -ErrorAction SilentlyContinue
        if ($null -ne $leftover) {
            throw 'Explicit purge uninstall left the FartClock startup entry behind.'
        }
    }

    Write-Host 'Explicit user-data cleanup passed: /PURGEUSERDATA removed only the owned %APPDATA%\FartClock directory and normal application files.' -ForegroundColor Green
}
finally {
    if (Test-Path -LiteralPath $uninstaller -PathType Leaf) {
        try {
            $cleanup = Start-Process -FilePath $uninstaller -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /PURGEUSERDATA' -Wait -PassThru -WindowStyle Hidden
            if ($cleanup.ExitCode -ne 0) {
                Write-Warning "Purge-test cleanup uninstaller returned exit code $($cleanup.ExitCode)."
            }
        }
        catch {
            Write-Warning ('Purge-test cleanup failed: ' + $_.Exception.Message)
        }
    }
    if (Test-Path -LiteralPath $runKeyPath) {
        $leftover = Get-ItemProperty -LiteralPath $runKeyPath -Name 'FartClock' -ErrorAction SilentlyContinue
        if ($null -ne $leftover -and ([string]$leftover.FartClock).Contains($installDir)) {
            Remove-ItemProperty -LiteralPath $runKeyPath -Name 'FartClock' -ErrorAction SilentlyContinue
        }
    }
    if ($groupDirectoryOwned) {
        Remove-Item -LiteralPath $groupDir -Recurse -Force -ErrorAction SilentlyContinue
    }
    if ($dataDirectoryOwned -and (Test-Path -LiteralPath $appDataPath)) {
        Remove-Item -LiteralPath $appDataPath -Recurse -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -LiteralPath $testRoot -Recurse -Force -ErrorAction SilentlyContinue
}
