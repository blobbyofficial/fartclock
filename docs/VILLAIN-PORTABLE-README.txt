FartClock Villain — Portable Windows application
=================================================

Distribution model
------------------
Villain is intentionally distributed as a portable ZIP for the initial standalone release. There is no separate Villain installer. It runs as the current Windows user and does not need administrator access, a Windows service, or a cloud account.

The ZIP contains:
- FartClock-Villain.exe
- assets\icon.ico
- VERSION.txt
- README.txt

System requirements
-------------------
Use a currently serviced Windows 11 x64 release. Windows on ARM64 is not an officially supported configuration; x64 emulation may work but has not been validated. See the project's System requirements page: https://github.com/blobbyofficial/fartclock/blob/development/docs/SYSTEM-REQUIREMENTS.md

Install
-------
1. Download FartClock-Villain.zip and SHA256SUMS.txt from the same GitHub release. Check the ZIP's SHA-256 against the matching line in SHA256SUMS.txt before running it.
2. In File Explorer, right-click the ZIP and choose Extract All. Do not run the executable from inside the ZIP preview.
3. Create this per-user application folder if it does not already exist:
   %LOCALAPPDATA%\Programs\FartClock\Villain
4. Move the extracted files and the assets folder into that location. Keep the folder at this stable path so shortcuts continue to work.
5. Double-click FartClock-Villain.exe to start the controller. Villain opens its own local interface in the Windows default browser and keeps running in the notification area.

Create a Start Menu shortcut
----------------------------
1. Press Win+R, enter shell:Programs, and press Enter. This opens your personal Start Menu Programs folder.
2. Create a folder named FartClock if it does not already exist.
3. Right-click an empty area inside that folder, choose New > Shortcut, and browse to:
   %LOCALAPPDATA%\Programs\FartClock\Villain\FartClock-Villain.exe
4. Name the shortcut FartClock Villain.

For a Desktop shortcut, right-click FartClock-Villain.exe, choose Show more options > Send to > Desktop (create shortcut). You can also pin the Start Menu shortcut to Start. Shortcuts point to the fixed application path; if you move the folder later, recreate them.

Use and exit
------------
Open Villain from its shortcut or executable. To close it fully before an update or removal, open its notification-area icon menu and choose Exit. Closing the browser tab alone does not exit the controller process.

Villain offers an optional **Start Villain when I sign in** setting in its Startup page and notification-area menu. It is off by default. Turning it on creates a per-user Windows startup entry for Villain only; it does not change Victim's startup preference and does not require administrator access. At sign-in Villain starts quietly in the notification area with no browser window opened.

Update
------
Villain's **Updates** page controls update checks and the release channel for the selected Victim host only. Its version label is the connected host version. Checking for or installing an update there does not replace the Villain executable running on this computer.

Villain itself is updated manually; it does not currently have an automatic in-app updater.


1. Download the new FartClock-Villain.zip and its matching SHA256SUMS.txt from the same release. Verify the ZIP checksum.
2. Exit Villain from its notification-area menu.
3. Extract the new ZIP and copy its contents into the same %LOCALAPPDATA%\Programs\FartClock\Villain folder.
4. Allow Windows to replace the previous FartClock-Villain.exe, VERSION.txt, README.txt and assets\icon.ico.
5. Start Villain again using the existing shortcut.

The shortcut remains valid because the executable path does not change. Saved hosts and controller credentials are stored separately from the application files in:
   %APPDATA%\FartClock\Villain\
Replacing the ZIP does not overwrite this folder or its DPAPI-protected controller vault, so updates preserve saved pairings and local logs.

Remove the application
----------------------
1. Open Villain's Startup page or notification-area menu and turn **Start Villain when I sign in** off. Confirm the setting shows Disabled.
2. Exit Villain from its notification-area menu.
3. Delete the FartClock Villain shortcut from the personal Start Menu folder opened with shell:Programs, and delete any Desktop shortcut you created.
4. Delete the application folder:
   %LOCALAPPDATA%\Programs\FartClock\Villain

This removes the program files but deliberately leaves controller data and logs under %APPDATA% so a later reinstall can reuse them.

Remove saved controller data
----------------------------
Only do this after deciding what should happen to each paired host. The local data folder is:
   %APPDATA%\FartClock\Villain

It contains the DPAPI-protected controller vault, its recovery copies when present, and the Villain log. Exit Villain before deleting the folder.

Important: deleting this local folder does NOT revoke the controller's approval on a Victim host. To revoke access, use Log out in Villain while connected to each host, or have the host owner revoke the controller from the Victim Devices page. Deleting the local vault or using a local Forget action alone does not remove host-side trust. If a host is offline, its owner may need to revoke the saved controller when it is available again.

Portable package scope
----------------------
The portable package does not register automatic startup by itself, install a service, modify system-wide settings, or add an automatic updater. Users can explicitly opt in to per-user start-at-sign-in from Villain's Startup page or tray menu. The preference is off by default and should be disabled before deleting or moving the application folder.

For support and current release status, use the FartClock repository:
https://github.com/blobbyofficial/fartclock
