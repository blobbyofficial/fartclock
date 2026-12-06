$ErrorActionPreference = 'Stop'
$script = Get-Content 'installer/FartClock.iss' -Raw
$required = @(
    'OutputDir=..\build\installer',
    'CloseApplications=yes',
    'RestartApplications=no',
    'SetupLogging=yes',
    'ValueName: "FartClock"',
    'CheckForMutexes(''FartClock.SingleInstance'')',
    'function IsUpdateInstall(): Boolean;',
    'for I := 1 to ParamCount do',
    "CompareText(ParamStr(I), '/UPDATE') = 0",
    'Parameters: "--background"',
    'PrivilegesRequired=lowest',
    'ArchitecturesAllowed=x64compatible',
    '[InstallDelete]',
    'FartClock-Finder.exe',
    'FartClock Finder.lnk'
)
foreach ($item in $required) {
    if (-not $script.Contains($item)) { throw "Installer script is missing required setting: $item" }
}
if ($script -match '(?m)^\s*AppMutex\s*=') {
    throw 'AppMutex must not block silent upgrades; Windows Restart Manager handles upgrade shutdown.'
}
$iconsSection = [regex]::Match($script, '(?ms)^\[Icons\]\s*(.*?)(?=^\[|\z)')
$finderFileBundled = $script -match '(?im)^\s*Source:\s*"[^"]*FartClock-Finder'
$finderShortcutPresent = $iconsSection.Success -and ($iconsSection.Groups[1].Value -match '(?i)FartClock Finder')
if ($finderFileBundled -or $finderShortcutPresent) {
    throw 'The Victim Setup installer must not bundle or create a Start Menu shortcut for FartClock Finder.'
}
foreach ($file in @('build/FartClock.exe', 'assets/icon.ico')) {
    if (-not (Test-Path $file)) { throw "Installer input is missing: $file" }
}
Write-Host 'Victim installer source and inputs verified.' -ForegroundColor Green
