$ErrorActionPreference = 'Stop'

$script = Get-Content 'installer/FartClock.iss' -Raw

function Get-InnoSection([string]$Name) {
    $escaped = [regex]::Escape($Name)
    $match = [regex]::Match($script, "(?ms)^\[$escaped\]\s*(.*?)(?=^\[|\z)")
    if (-not $match.Success) {
        throw "Installer is missing required [$Name] section."
    }
    return $match.Groups[1].Value
}

function Remove-InnoComments([string]$Text) {
    return [regex]::Replace($Text, '(?m)^\s*;.*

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
if ($icons -match '(?i)FartClock Finder|FartClock-Finder') {
    throw 'Victim Setup [Icons] section must not create a Finder shortcut.'
}
if ($icons -notmatch '(?m)^\s*Name:\s*"\{group\}\\FartClock"') {
    throw 'Victim Setup must create the FartClock Start Menu shortcut.'
}
if ($registry -notmatch 'Software\\Microsoft\\Windows\\CurrentVersion\\Run' -or
    $registry -notmatch 'ValueName:\s*"FartClock"' -or
    $registry -notmatch 'uninsdeletevalue') {
    throw 'Installer must register the per-user Run entry and remove it on uninstall.'
}
if ($run -notmatch 'Parameters:\s*"--background"') {
    throw 'Installer must launch the host in the tray.'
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
if ($uninstallDelete -notmatch '\{app\}\\\*\.old') {
    throw 'Installer must keep the explicit cleanup rule for stale update backups.'
}
$uninstallRules = [regex]::Replace($uninstallDelete, '(?m)^\s*;.*
if ($code -notmatch 'function InitializeUninstall\(\): Boolean;' -or
    $code -notmatch 'CheckForMutexes\(''FartClock\.SingleInstance''\)') {
    throw 'Uninstall must refuse to remove files while the host process is running.'
}
if ($script -match '(?m)^\s*AppMutex\s*=') {
    throw 'AppMutex must not block silent upgrades; Windows Restart Manager handles upgrade shutdown.'
}

foreach ($file in @('build/FartClock.exe', 'assets/icon.ico')) {
    if (-not (Test-Path -LiteralPath $file -PathType Leaf)) {
        throw "Installer input is missing: $file"
    }
}

Write-Host 'Victim installer source, lifecycle rules and build inputs verified.' -ForegroundColor Green
, '')
if ($uninstallRules -match '(?i)AppData|userappdata|sound|settings|config') {
    throw 'Installer must not delete user settings or uploaded sounds during ordinary uninstall.'
}
if ($code -notmatch 'function InitializeUninstall\(\): Boolean;' -or
    $code -notmatch 'CheckForMutexes\(''FartClock\.SingleInstance''\)') {
    throw 'Uninstall must refuse to remove files while the host process is running.'
}
if ($script -match '(?m)^\s*AppMutex\s*=') {
    throw 'AppMutex must not block silent upgrades; Windows Restart Manager handles upgrade shutdown.'
}

foreach ($file in @('build/FartClock.exe', 'assets/icon.ico')) {
    if (-not (Test-Path -LiteralPath $file -PathType Leaf)) {
        throw "Installer input is missing: $file"
    }
}

Write-Host 'Victim installer source, lifecycle rules and build inputs verified.' -ForegroundColor Green
, '')
}

$setup = Remove-InnoComments (Get-InnoSection 'Setup')
$files = Remove-InnoComments (Get-InnoSection 'Files')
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
if ($icons -match '(?i)FartClock Finder|FartClock-Finder') {
    throw 'Victim Setup [Icons] section must not create a Finder shortcut.'
}
if ($icons -notmatch '(?m)^\s*Name:\s*"\{group\}\\FartClock"') {
    throw 'Victim Setup must create the FartClock Start Menu shortcut.'
}
if ($registry -notmatch 'Software\\Microsoft\\Windows\\CurrentVersion\\Run' -or
    $registry -notmatch 'ValueName:\s*"FartClock"' -or
    $registry -notmatch 'uninsdeletevalue') {
    throw 'Installer must register the per-user Run entry and remove it on uninstall.'
}
if ($run -notmatch 'Parameters:\s*"--background"') {
    throw 'Installer must launch the host in the tray.'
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
if ($uninstallDelete -notmatch '\{app\}\\\*\.old') {
    throw 'Installer must keep the explicit cleanup rule for stale update backups.'
}
$uninstallRules = [regex]::Replace($uninstallDelete, '(?m)^\s*;.*
if ($code -notmatch 'function InitializeUninstall\(\): Boolean;' -or
    $code -notmatch 'CheckForMutexes\(''FartClock\.SingleInstance''\)') {
    throw 'Uninstall must refuse to remove files while the host process is running.'
}
if ($script -match '(?m)^\s*AppMutex\s*=') {
    throw 'AppMutex must not block silent upgrades; Windows Restart Manager handles upgrade shutdown.'
}

foreach ($file in @('build/FartClock.exe', 'assets/icon.ico')) {
    if (-not (Test-Path -LiteralPath $file -PathType Leaf)) {
        throw "Installer input is missing: $file"
    }
}

Write-Host 'Victim installer source, lifecycle rules and build inputs verified.' -ForegroundColor Green
, '')
if ($uninstallRules -match '(?i)AppData|userappdata|sound|settings|config') {
    throw 'Installer must not delete user settings or uploaded sounds during ordinary uninstall.'
}
if ($code -notmatch 'function InitializeUninstall\(\): Boolean;' -or
    $code -notmatch 'CheckForMutexes\(''FartClock\.SingleInstance''\)') {
    throw 'Uninstall must refuse to remove files while the host process is running.'
}
if ($script -match '(?m)^\s*AppMutex\s*=') {
    throw 'AppMutex must not block silent upgrades; Windows Restart Manager handles upgrade shutdown.'
}

foreach ($file in @('build/FartClock.exe', 'assets/icon.ico')) {
    if (-not (Test-Path -LiteralPath $file -PathType Leaf)) {
        throw "Installer input is missing: $file"
    }
}

Write-Host 'Victim installer source, lifecycle rules and build inputs verified.' -ForegroundColor Green
