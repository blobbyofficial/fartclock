$ErrorActionPreference = 'Stop'

$installerScript = Get-Content 'installer/FartClock.iss' -Raw

function Get-InnoSection([string]$Name) {
    $escaped = [regex]::Escape($Name)
    $pattern = "(?ms)^\[$escaped\]\s*(.*?)(?=^\[|\z)"
    $match = [regex]::Match($installerScript, $pattern)
    if (-not $match.Success) {
        throw "Installer is missing required [$Name] section."
    }
    return $match.Groups[1].Value
}

function Remove-InnoComments([string]$Text) {
    return [regex]::Replace($Text, '(?m)^\s*;.*$', '')
}

$setup = Remove-InnoComments (Get-InnoSection 'Setup')
$files = Remove-InnoComments (Get-InnoSection 'Files')
$components = Remove-InnoComments (Get-InnoSection 'Components')
$icons = Remove-InnoComments (Get-InnoSection 'Icons')
$registry = Remove-InnoComments (Get-InnoSection 'Registry')
$run = Remove-InnoComments (Get-InnoSection 'Run')
$installDelete = Remove-InnoComments (Get-InnoSection 'InstallDelete')
$uninstallDelete = Remove-InnoComments (Get-InnoSection 'UninstallDelete')
$code = Remove-InnoComments (Get-InnoSection 'Code')

$requiredSetupSettings = @(
    'AppId={{C4E83F23-9A7B-4C19-9E34-5E7F7F3AE231}',
    'AppName={#MyAppName}',
    'AppVersion={#MyAppVersion}',
    'DefaultDirName={localappdata}\Programs\FartClock',
    'PrivilegesRequired=lowest',
    'ArchitecturesAllowed=x64compatible',
    'ArchitecturesInstallIn64BitMode=x64',
    'MinVersion=10.0',
    'OutputDir=..\build\installer',
    'OutputBaseFilename=FartClock-Setup',
    'CloseApplications=yes',
    'RestartApplications=no',
    'UsePreviousAppDir=yes'
)
foreach ($setting in $requiredSetupSettings) {
    if (-not $setup.Contains($setting)) {
        throw "Installer [Setup] section is missing required setting: $setting"
    }
}

if ($files -notmatch '(?m)^\s*Source:\s*"\.\.\\build\\FartClock\.exe"') {
    throw 'Victim Setup must install build/FartClock.exe.'
}
if ($files -notmatch '(?m)^\s*Source:\s*"\.\.\\assets\\icon\.ico"') {
    throw 'Victim Setup must install its required icon asset.'
}
if ($files -match '(?i)FartClock-Finder|FartClock-Finder\.exe') {
    throw 'Victim Setup [Files] section must not bundle Finder.'
}

if ($setup -notmatch 'AlwaysShowComponentsList=yes') {
    throw 'Installer must display the optional sound-library component choice.'
}
if ($components -notmatch '(?m)^\s*Name:\s*"soundlibrary";\s*Description:\s*"Additional sound effects \(4 WAV files\)";\s*Types:\s*full\s*
$iconEntries = @([regex]::Matches($icons, '(?im)^\s*Name:\s*"([^"]+)"') | ForEach-Object { $_.Groups[1].Value })
if ($iconEntries.Count -ne 1 -or $iconEntries[0] -ne '{group}\FartClock') {
    throw 'Victim Setup must create only the FartClock Start Menu shortcut; Finder must remain separate.'
}

if ($registry -notmatch 'Software\\Microsoft\\Windows\\CurrentVersion\\Run' -or
    $registry -notmatch 'ValueName:\s*"FartClock"' -or
    $registry -notmatch 'uninsdeletevalue') {
    throw 'Installer must register the per-user Run entry and remove it on uninstall.'
}
if ($run -notmatch 'Parameters:\s*"--background"') {
    throw 'Installer must launch the host in the tray.'
}
if ($run -notmatch '(?s)Parameters:\s*"--background"[\s\S]*?Check:\s*IsUpdateInstall' -or
    $setup -notmatch 'CloseApplications=yes' -or
    $setup -notmatch 'RestartApplications=no') {
    throw 'Updates must close the previous host and relaunch it only through the /UPDATE run entry.'
}
if ($code -notmatch 'function IsUpdateInstall\(\): Boolean;' -or
    $code -notmatch 'for I := 1 to ParamCount do' -or
    $code -notmatch 'CompareText\(ParamStr\(I\),\s*''/UPDATE''\)\s*=\s*0') {
    throw 'Installer must preserve the silent-update restart path.'
}
if ($installDelete -notmatch 'FartClock-Finder\.exe' -or
    $installDelete -notmatch 'FartClock Finder\.lnk') {
    throw 'Installer must remove the legacy bundled Finder executable and Start Menu shortcut during upgrade.'
}

$uninstallDeleteNames = @([regex]::Matches($uninstallDelete, '(?i)\bName:\s*"([^"]+)"') | ForEach-Object { $_.Groups[1].Value })
if ($uninstallDeleteNames.Count -ne 1 -or $uninstallDeleteNames[0] -ne '{app}\*.old') {
    throw 'Ordinary uninstall may only remove stale .old update backups; user settings and uploaded sounds must be preserved.'
}
if ($code -notmatch 'function InitializeUninstall\(\): Boolean;' -or
    $code -notmatch 'CheckForMutexes\(''FartClock\.SingleInstance''\)' -or
    $code -notmatch 'SuppressibleMsgBox\(') {
    throw 'Uninstall must refuse to remove files while the host process is running and suppress the warning safely in silent mode.'
}

$hostInstance = Get-Content 'internal/platform/windows/instance_windows.go' -Raw
$smokeTest = Get-Content 'scripts/test-installer-smoke.ps1' -Raw
$installerMutex = [regex]::Match($code, "CheckForMutexes\('([^']+)'\)")
$hostMutex = [regex]::Match($hostInstance, 'UTF16PtrFromString\("([^"]+)"\)')
$smokeMutex = [regex]::Match($smokeTest, 'Mutex\]::new\(\$false,\s*''([^'']+)''\)')
if (-not $installerMutex.Success -or -not $hostMutex.Success -or -not $smokeMutex.Success -or
    $installerMutex.Groups[1].Value -ne $hostMutex.Groups[1].Value -or
    $installerMutex.Groups[1].Value -ne $smokeMutex.Groups[1].Value) {
    throw 'Host, installer and smoke test must use the exact same single-instance mutex name.'
}
if ($installerScript -match '(?m)^\s*AppMutex\s*=') {
    throw 'AppMutex must not block silent upgrades; Windows Restart Manager handles upgrade shutdown.'
}

foreach ($file in @('build/FartClock.exe', 'assets/icon.ico')) {
    if (-not (Test-Path -LiteralPath $file -PathType Leaf)) {
        throw "Installer input is missing: $file"
    }
}

Write-Host 'Victim installer source, lifecycle rules and build inputs verified.' -ForegroundColor Green
) {
    throw 'Installer must provide one default-selected, user-deselectable sound-library component.'
}
if ($components -match '(?i)Name:\s*"soundlibrary"[^\r\n]*Flags:\s*[^\r\n]*fixed') {
    throw 'The optional sound-library component must remain deselectable.'
}
if ($files -notmatch '(?is)Source:\s*"\.\.\\assets\\sound-library\\\*\.wav";\s*DestDir:\s*"{userappdata}\\FartClock\\sounds";\s*Components:\s*soundlibrary;\s*Flags:\s*[^\r\n]*onlyifdoesntexist[^\r\n]*uninsneveruninstall') {
    throw 'Installer must seed the per-user sound library without overwriting or uninstalling user sounds.'
}

$iconEntries = @([regex]::Matches($icons, '(?im)^\s*Name:\s*"([^"]+)"') | ForEach-Object { $_.Groups[1].Value })
if ($iconEntries.Count -ne 1 -or $iconEntries[0] -ne '{group}\FartClock') {
    throw 'Victim Setup must create only the FartClock Start Menu shortcut; Finder must remain separate.'
}

if ($registry -notmatch 'Software\\Microsoft\\Windows\\CurrentVersion\\Run' -or
    $registry -notmatch 'ValueName:\s*"FartClock"' -or
    $registry -notmatch 'uninsdeletevalue') {
    throw 'Installer must register the per-user Run entry and remove it on uninstall.'
}
if ($run -notmatch 'Parameters:\s*"--background"') {
    throw 'Installer must launch the host in the tray.'
}
if ($run -notmatch '(?s)Parameters:\s*"--background"[\s\S]*?Check:\s*IsUpdateInstall' -or
    $setup -notmatch 'CloseApplications=yes' -or
    $setup -notmatch 'RestartApplications=no') {
    throw 'Updates must close the previous host and relaunch it only through the /UPDATE run entry.'
}
if ($code -notmatch 'function IsUpdateInstall\(\): Boolean;' -or
    $code -notmatch 'for I := 1 to ParamCount do' -or
    $code -notmatch 'CompareText\(ParamStr\(I\),\s*''/UPDATE''\)\s*=\s*0') {
    throw 'Installer must preserve the silent-update restart path.'
}
if ($installDelete -notmatch 'FartClock-Finder\.exe' -or
    $installDelete -notmatch 'FartClock Finder\.lnk') {
    throw 'Installer must remove the legacy bundled Finder executable and Start Menu shortcut during upgrade.'
}

$uninstallDeleteNames = @([regex]::Matches($uninstallDelete, '(?i)\bName:\s*"([^"]+)"') | ForEach-Object { $_.Groups[1].Value })
if ($uninstallDeleteNames.Count -ne 1 -or $uninstallDeleteNames[0] -ne '{app}\*.old') {
    throw 'Ordinary uninstall may only remove stale .old update backups; user settings and uploaded sounds must be preserved.'
}
if ($code -notmatch 'function InitializeUninstall\(\): Boolean;' -or
    $code -notmatch 'CheckForMutexes\(''FartClock\.SingleInstance''\)' -or
    $code -notmatch 'SuppressibleMsgBox\(') {
    throw 'Uninstall must refuse to remove files while the host process is running and suppress the warning safely in silent mode.'
}

$hostInstance = Get-Content 'internal/platform/windows/instance_windows.go' -Raw
$smokeTest = Get-Content 'scripts/test-installer-smoke.ps1' -Raw
$installerMutex = [regex]::Match($code, "CheckForMutexes\('([^']+)'\)")
$hostMutex = [regex]::Match($hostInstance, 'UTF16PtrFromString\("([^"]+)"\)')
$smokeMutex = [regex]::Match($smokeTest, 'Mutex\]::new\(\$false,\s*''([^'']+)''\)')
if (-not $installerMutex.Success -or -not $hostMutex.Success -or -not $smokeMutex.Success -or
    $installerMutex.Groups[1].Value -ne $hostMutex.Groups[1].Value -or
    $installerMutex.Groups[1].Value -ne $smokeMutex.Groups[1].Value) {
    throw 'Host, installer and smoke test must use the exact same single-instance mutex name.'
}
if ($installerScript -match '(?m)^\s*AppMutex\s*=') {
    throw 'AppMutex must not block silent upgrades; Windows Restart Manager handles upgrade shutdown.'
}

foreach ($file in @('build/FartClock.exe', 'assets/icon.ico')) {
    if (-not (Test-Path -LiteralPath $file -PathType Leaf)) {
        throw "Installer input is missing: $file"
    }
}

Write-Host 'Victim installer source, lifecycle rules and build inputs verified.' -ForegroundColor Green
