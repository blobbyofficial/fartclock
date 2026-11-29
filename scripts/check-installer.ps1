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
    'Parameters: "--background"'
)
foreach ($item in $required) {
    if (-not $script.Contains($item)) { throw "Installer script is missing required setting: $item" }
}
if ($script -match '(?m)^\s*AppMutex\s*=') {
    throw 'AppMutex must not block silent upgrades; Windows Restart Manager handles upgrade shutdown.'
}
foreach ($file in @('build/FartClock.exe', 'build/FartClock-Finder.exe', 'assets/icon.ico')) {
    if (-not (Test-Path $file)) { throw "Installer input is missing: $file" }
}
Write-Host 'Installer source checks passed.' -ForegroundColor Green
