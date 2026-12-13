#define MyAppName "FartClock"
#ifndef MyAppVersion
  #define MyAppVersion "0.0.0-dev"
#endif
#define MyAppPublisher "BlobbyOfficial"
#define MyAppURL "https://github.com/blobbyofficial/fartclock"
#define MyAppExeName "FartClock.exe"

[Setup]
AppId={{C4E83F23-9A7B-4C19-9E34-5E7F7F3AE231}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}/issues
AppUpdatesURL={#MyAppURL}/releases
UninstallDisplayName={#MyAppName}
DefaultDirName={localappdata}\Programs\FartClock
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
AlwaysShowComponentsList=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64
MinVersion=10.0
OutputDir=..\build\installer
OutputBaseFilename=FartClock-Setup
SetupIconFile=..\assets\icon.ico
UninstallDisplayIcon={app}\assets\icon.ico
WizardStyle=modern
SetupLogging=yes
WizardSizePercent=100
Compression=lzma2/ultra64
SolidCompression=yes
CloseApplications=yes
RestartApplications=no
Uninstallable=yes
UsePreviousAppDir=yes
UsePreviousGroup=yes
DisableWelcomePage=no
DisableDirPage=no
DisableReadyPage=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[InstallDelete]
; Remove the legacy Finder files and shortcut left by an upgrade from older combined installers.
Type: files; Name: "{app}\FartClock-Finder.exe"
Type: files; Name: "{group}\FartClock Finder.lnk"

[Components]
; Install optional creator-supplied sounds by default; the Custom type omits them.
Name: "soundlibrary"; Description: "Additional sound effects (4 WAV files)"; Types: full

[Files]
; Victim package: host executable and its installer icon only.
; Finder is distributed separately as FartClock-Finder.zip.
Source: "..\build\FartClock.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\assets\icon.ico"; DestDir: "{app}\assets"; Flags: ignoreversion
; User sounds live beside uploads in %APPDATA%\FartClock\sounds.
; onlyifdoesntexist protects user edits on every upgrade; keep files on uninstall.
Source: "..\assets\sound-library\*.wav"; DestDir: "{userappdata}\FartClock\sounds"; Components: soundlibrary; Flags: ignoreversion onlyifdoesntexist uninsneveruninstall skipifsourcedoesntexist

[Icons]
Name: "{group}\FartClock"; Filename: "{app}\{#MyAppExeName}"; Parameters: "--background"; IconFilename: "{app}\assets\icon.ico"

[Run]
Filename: "{app}\{#MyAppExeName}"; Parameters: "--background"; Description: "Launch FartClock in the system tray"; Flags: nowait postinstall skipifsilent
Filename: "{app}\{#MyAppExeName}"; Parameters: "--background"; Flags: nowait skipifdoesntexist; Check: IsUpdateInstall

[UninstallDelete]
; User settings and uploaded sounds are intentionally preserved on uninstall.
Type: files; Name: "{app}\*.old"

[Code]
const
  StartupRunKey = 'Software\Microsoft\Windows\CurrentVersion\Run';
  PreviousInstallKey = 'Software\Microsoft\Windows\CurrentVersion\Uninstall\{C4E83F23-9A7B-4C19-9E34-5E7F7F3AE231}_is1';

var
  StartupOptionsPage: TInputOptionWizardPage;

procedure InitializeWizard;
begin
  StartupOptionsPage := CreateInputOptionPage(wpSelectComponents,
    'Startup preferences',
    'Choose whether FartClock should start automatically',
    'You can change this later from the dashboard or the notification-area icon.',
    False, False);
  StartupOptionsPage.Add('Start FartClock automatically when I sign in to Windows');

  { New installations default to enabled. Upgrades mirror the current Run
    entry so a preference changed in the dashboard or tray is preserved. }
  if RegKeyExists(HKCU, PreviousInstallKey) then
    StartupOptionsPage.Values[0] := RegValueExists(HKCU, StartupRunKey, 'FartClock')
  else
    StartupOptionsPage.Values[0] := True;
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  StartupCommand: string;
begin
  if CurStep = ssPostInstall then
  begin
    if StartupOptionsPage.Values[0] then
    begin
      StartupCommand := '"' + ExpandConstant('{app}\{#MyAppExeName}') + '" --background';
      if not RegWriteStringValue(HKCU, StartupRunKey, 'FartClock', StartupCommand) then
        RaiseException('Could not save the Windows startup preference.');
    end
    else if RegValueExists(HKCU, StartupRunKey, 'FartClock') then
    begin
      if not RegDeleteValue(HKCU, StartupRunKey, 'FartClock') then
        RaiseException('Could not remove the Windows startup preference.');
    end;
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if (CurUninstallStep = usPostUninstall) and
     RegValueExists(HKCU, StartupRunKey, 'FartClock') then
    RegDeleteValue(HKCU, StartupRunKey, 'FartClock');
end;

function IsUpdateInstall(): Boolean;
var
  I: Integer;
begin
  Result := False;
  for I := 1 to ParamCount do
  begin
    if CompareText(ParamStr(I), '/UPDATE') = 0 then
    begin
      Result := True;
      Exit;
    end;
  end;
end;

function InitializeUninstall(): Boolean;
begin
  { Setup uses Windows Restart Manager to close the app during upgrades.
    For uninstall, stop rather than deleting files while the tray app is open. }
  Result := not CheckForMutexes('FartClock.SingleInstance');
  if not Result then
    SuppressibleMsgBox('FartClock is still running. Exit it from the notification area, then run the uninstaller again.', mbError, MB_OK, IDOK);
end;
