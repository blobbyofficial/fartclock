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
    'MinVersion=10.0.22000',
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

if (-not $setup.Contains('AlwaysShowComponentsList=yes')) {
    throw 'Installer must display the optional sound-library component choice.'
}
$componentEntry = 'Name: "soundlibrary"; Description: "Additional sound effects (4 WAV files)"; Types: full'
if (-not $components.Contains($componentEntry)) {
    throw 'Installer must provide one default-selected, user-deselectable sound-library component.'
}
if ($components -match '(?i)Name:\s*"soundlibrary"[^\r\n]*Flags:[^\r\n]*fixed') {
    throw 'The optional sound-library component must remain deselectable.'
}
$soundLibraryEntry = 'Source: "..\assets\sound-library\*.wav"; DestDir: "{userappdata}\FartClock\sounds"; Components: soundlibrary; Flags: ignoreversion onlyifdoesntexist uninsneveruninstall skipifsourcedoesntexist'
if (-not $files.Contains($soundLibraryEntry)) {
    throw 'Installer must seed the per-user sound library without overwriting or uninstalling user sounds.'
}

$iconEntries = @([regex]::Matches($icons, '(?im)^\s*Name:\s*"([^"]+)"') | ForEach-Object { $_.Groups[1].Value })
if ($iconEntries.Count -ne 1 -or $iconEntries[0] -ne '{group}\FartClock') {
    throw 'Victim Setup must create only the FartClock Start Menu shortcut; Finder must remain separate.'
}

if ($code -notmatch 'CreateInputOptionPage\(wpSelectComponents' -or
    $code -notmatch 'StartupOptionsPage\.Add\(''Start FartClock automatically when I sign in to Windows''\)' -or
    $code -notmatch 'RegKeyExists\(HKCU,\s*PreviousInstallKey\)' -or
    $code -notmatch 'RegValueExists\(HKCU,\s*StartupRunKey,\s*''FartClock''\)') {
    throw 'Installer must provide a startup options page that preserves the existing per-user preference on upgrades.'
}
if ($code -notmatch 'StartupOptionsPage\.Values\[0\]\s*:=\s*False' -or
    $code -notmatch 'RegWriteStringValue\(HKCU,\s*StartupRunKey,\s*''FartClock''') {
    throw 'New installations must default to startup disabled; the selected opt-in must still write the per-user Run entry.'
}
if ($code -notmatch 'RegDeleteValue\(HKCU,\s*StartupRunKey,\s*''FartClock''\)' -or
    $code -notmatch 'CurUninstallStepChanged\(CurUninstallStep: TUninstallStep\)') {
    throw 'Installer must remove only FartClock''s startup value when disabled or uninstalled.'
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
$expectedUninstallDeleteNames = @('{app}\*.old', '{app}\FartClock.exe.rollback')
if ($uninstallDeleteNames.Count -ne $expectedUninstallDeleteNames.Count -or
    @($expectedUninstallDeleteNames | Where-Object { $uninstallDeleteNames -notcontains $_ }).Count -ne 0) {
    throw 'Ordinary uninstall may only remove stale .old files and the known FartClock rollback executable; user settings and uploaded sounds must be preserved.'
}
if ($code -notmatch 'function InitializeUninstall\(\): Boolean;' -or
    $code -notmatch 'CheckForMutexes\(''FartClock\.SingleInstance''\)' -or
    $code -notmatch 'SuppressibleMsgBox\(') {
    throw 'Uninstall must refuse to remove files while the host process is running and suppress the warning safely in silent mode.'
}
if ($code -notmatch 'function IsPurgeUserDataRequested\(\): Boolean;' -or
    $code -notmatch 'CompareText\(ParamStr\(I\),\s*''/PURGEUSERDATA''\)\s*=\s*0' -or
    $code -notmatch 'MB_YESNO or MB_DEFBUTTON2, IDNO' -or
    $code -notmatch 'RemoveUserData := RemoveUserDataResponse = IDYES') {
    throw 'Interactive uninstall must offer optional user-data cleanup with No as the safe default; silent uninstall must preserve data.'
}
if ($code -notmatch "UserDataPath := ExpandConstant\('\{userappdata\}\\FartClock'\)" -or
    $code -notmatch 'DelTree\(UserDataPath, True, True, True\)' -or
    $code -notmatch 'CurUninstallStepChanged\(CurUninstallStep: TUninstallStep\)[\s\S]*?CurUninstallStep = usPostUninstall\) and RemoveUserData') {
    throw 'Optional data cleanup must be restricted to the exact per-user %APPDATA%\FartClock directory.'
}
if ([regex]::Matches($code, 'DelTree\(').Count -ne 1) {
    throw 'Installer must not add any additional recursive deletion target.'
}

$hostInstance = Get-Content 'internal/platform/windows/instance_windows.go' -Raw
$smokeTest = Get-Content 'scripts/test-installer-smoke.ps1' -Raw
$requiredPurgeSmokeAssertions = @(
    '$purgeTestEligible = -not $appDataDirectoryExisted',
    "ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /PURGEUSERDATA'",
    'if (Test-Path -LiteralPath $appDataPath)',
    'if (-not (Test-Path -LiteralPath $unrelatedUserDataSentinel -PathType Leaf))'
)
foreach ($assertion in $requiredPurgeSmokeAssertions) {
    if (-not $smokeTest.Contains($assertion)) {
        throw "Installer smoke test is missing safe explicit-data-cleanup coverage: $assertion"
    }
}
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
