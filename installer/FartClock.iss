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
MinVersion=10.0.22000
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
; Preserve the previous host executable across an interrupted or failed upgrade.
; This file is deliberately excluded from uninstall rollback so DeinitializeSetup can restore it.
Source: "{app}\{#MyAppExeName}"; DestDir: "{app}"; DestName: "{#MyAppExeName}.rollback"; Flags: external skipifsourcedoesntexist ignoreversion uninsneveruninstall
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
Type: files; Name: "{app}\FartClock.exe.rollback"

[Code]
const
  StartupRunKey = 'Software\Microsoft\Windows\CurrentVersion\Run';
  PreviousInstallKey = 'Software\Microsoft\Windows\CurrentVersion\Uninstall\{C4E83F23-9A7B-4C19-9E34-5E7F7F3AE231}_is1';
  RollbackBackupName = 'FartClock.exe.rollback';

var
  StartupOptionsPage: TInputOptionWizardPage;
  InstallSucceeded: Boolean;
  StartupStateCaptured: Boolean;
  StartupWasEnabled: Boolean;
  StartupPreviousCommand: string;
  RemoveUserData: Boolean;

procedure InitializeWizard;
begin
  StartupOptionsPage := CreateInputOptionPage(wpSelectComponents,
    'Startup preferences',
    'Choose whether FartClock should start automatically',
    'You can change this later from the dashboard or the notification-area icon.',
    False, False);
  StartupOptionsPage.Add('Start FartClock automatically when I sign in to Windows');

  { Automatic startup is an explicit opt-in on a fresh installation.
    Upgrades mirror the current Run entry so an existing user preference
    changed in the dashboard or tray is preserved. }
  if RegKeyExists(HKCU, PreviousInstallKey) then
    StartupOptionsPage.Values[0] := RegValueExists(HKCU, StartupRunKey, 'FartClock')
  else
    StartupOptionsPage.Values[0] := False;
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  StartupCommand: string;
  RollbackBackupPath: string;
  HostExePath: string;
begin
  if CurStep = ssInstall then
  begin
    { Capture the exact existing startup command before any file or registry changes. }
    StartupWasEnabled := RegValueExists(HKCU, StartupRunKey, 'FartClock');
    StartupPreviousCommand := '';
    if StartupWasEnabled and not RegQueryStringValue(HKCU, StartupRunKey, 'FartClock', StartupPreviousCommand) then
      RaiseException('Could not preserve the existing Windows startup preference before updating.');
    StartupStateCaptured := True;

    { Recover a backup left by an abruptly terminated Setup before making a
      fresh copy of the executable that is currently installed. }
    RollbackBackupPath := ExpandConstant('{app}\' + RollbackBackupName);
    HostExePath := ExpandConstant('{app}\{#MyAppExeName}');
    if FileExists(RollbackBackupPath) then
    begin
      if not CopyFile(RollbackBackupPath, HostExePath, False) then
        RaiseException('Could not recover the previous FartClock executable. The backup remains at: ' + RollbackBackupPath);
      if not DeleteFile(RollbackBackupPath) then
        RaiseException('Could not clear the recovered FartClock executable backup: ' + RollbackBackupPath);
    end;
  end
  else if CurStep = ssPostInstall then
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
  end
  else if CurStep = ssDone then
  begin
    { ssDone is reached only after a successful install. Keep the backup until
      this point so DeinitializeSetup can restore it after any earlier failure. }
    InstallSucceeded := True;
    RollbackBackupPath := ExpandConstant('{app}\' + RollbackBackupName);
    if FileExists(RollbackBackupPath) and not DeleteFile(RollbackBackupPath) then
    begin
      { If cleanup is blocked, refresh the retained copy to the newly installed
        executable so a future Setup never mistakes an old version for current. }
      HostExePath := ExpandConstant('{app}\{#MyAppExeName}');
      if not CopyFile(HostExePath, RollbackBackupPath, False) then
        Log('WARNING: could not refresh the retained rollback backup: ' + RollbackBackupPath)
      else
        Log('WARNING: retained an up-to-date rollback backup because cleanup was blocked: ' + RollbackBackupPath);
    end;
  end;
end;

procedure DeinitializeSetup;
var
  RollbackBackupPath: string;
  HostExePath: string;
  ErrorMessage: string;
begin
  if InstallSucceeded then
    Exit;

  RollbackBackupPath := ExpandConstant('{app}\' + RollbackBackupName);
  HostExePath := ExpandConstant('{app}\{#MyAppExeName}');
  if FileExists(RollbackBackupPath) then
  begin
    if CopyFile(RollbackBackupPath, HostExePath, False) then
    begin
      if DeleteFile(RollbackBackupPath) then
        Log('Restored the previous FartClock executable after an unsuccessful installation.')
      else
        Log('WARNING: restored the previous FartClock executable but could not remove its backup: ' + RollbackBackupPath);
    end
    else
    begin
      ErrorMessage := 'FartClock could not restore its previous executable after the update failed. The backup has been kept at: ' + RollbackBackupPath;
      Log('ERROR: ' + ErrorMessage);
      SuppressibleMsgBox(ErrorMessage, mbError, MB_OK, IDOK);
    end;
  end;

  { Setup rollback may invoke the previous uninstaller's code. Restore the
    exact per-user startup state captured before installation began. }
  if StartupStateCaptured then
  begin
    if StartupWasEnabled then
    begin
      if not RegWriteStringValue(HKCU, StartupRunKey, 'FartClock', StartupPreviousCommand) then
        Log('ERROR: could not restore the previous FartClock Windows startup command.');
    end
    else if RegValueExists(HKCU, StartupRunKey, 'FartClock') then
    begin
      if not RegDeleteValue(HKCU, StartupRunKey, 'FartClock') then
        Log('ERROR: could not restore the disabled FartClock Windows startup preference.');
    end;
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  UserDataPath: string;
begin
  if (CurUninstallStep = usPostUninstall) and
     RegValueExists(HKCU, StartupRunKey, 'FartClock') then
    RegDeleteValue(HKCU, StartupRunKey, 'FartClock');

  if (CurUninstallStep = usPostUninstall) and RemoveUserData then
  begin
    { DataDir() resolves to the per-user Application Data directory on Windows. Only
      remove this exact application-owned directory after an explicit choice. }
    UserDataPath := ExpandConstant('{userappdata}\FartClock');
    if DirExists(UserDataPath) and not DelTree(UserDataPath, True, True, True) then
    begin
      Log('ERROR: could not remove all FartClock user data from: ' + UserDataPath);
      SuppressibleMsgBox('FartClock could not remove all user data. Remaining files may be deleted manually from:' + #13#10 + UserDataPath, mbError, MB_OK, IDOK);
    end;
  end;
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

function IsPurgeUserDataRequested(): Boolean;
var
  I: Integer;
begin
  Result := False;
  for I := 1 to ParamCount do
  begin
    if CompareText(ParamStr(I), '/PURGEUSERDATA') = 0 then
    begin
      Result := True;
      Exit;
    end;
  end;
end;

function InitializeUninstall(): Boolean;
var
  RemoveUserDataResponse: Integer;
begin
  { Setup uses Windows Restart Manager to close the app during upgrades.
    For uninstall, stop rather than deleting files while the tray app is open. }
  Result := not CheckForMutexes('FartClock.SingleInstance');
  if not Result then
  begin
    SuppressibleMsgBox('FartClock is still running. Exit it from the notification area, then run the uninstaller again.', mbError, MB_OK, IDOK);
    Exit;
  end;

  RemoveUserData := IsPurgeUserDataRequested();
  if not RemoveUserData then
  begin
    { Silent/default uninstall preserves user data. In interactive mode the
      second button (No) is the default to avoid accidental data loss. }
    RemoveUserDataResponse := SuppressibleMsgBox(
      'Do you also want to permanently delete your FartClock settings, uploaded sounds, paired-device data, local identity and logs?' + #13#10 + #13#10 +
      'Choose No to keep this data for a future reinstall. This action cannot be undone.',
      mbConfirmation, MB_YESNO or MB_DEFBUTTON2, IDNO);
    RemoveUserData := RemoveUserDataResponse = IDYES;
  end;
end;
