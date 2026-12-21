# Windows and application event triggers

This guide describes the event-trigger behaviour in the current `development` build. The published `0.1.0-alpha.1` remains the older host-only release; do not assume it contains the newer trigger system or Villain.

All optional event triggers are **off by default**. Enable only the events you want on the Victim computer, in the Triggers page. Villain can edit those settings remotely after secure pairing, but event monitoring and playback still happen on Victim.

## Windows startup, sign-in and manual launch

There are two separate controls:

- **Start with Windows** is in the Startup page. It adds or removes FartClock's per-user Windows startup entry. When enabled, Windows launches FartClock for that account at sign-in, quietly in the notification area.
- **The Grand Entrance** is an event trigger. It plays when FartClock is started by that automatic Windows startup entry. It does not itself install or enable the startup entry.

**The Main Character Arrives** is a separate sign-in event that is also raised during that Windows-started launch. The two triggers are intentionally independent: enabling both can play both selected sounds during the same sign-in launch. To hear either sign-in sound, FartClock must actually be launched at sign-in, normally by enabling **Start with Windows**.

The optional **Manual application launch** setting is nested under The Grand Entrance. It plays when you open or restart FartClock yourself rather than through its Windows startup entry. It is a separate event from the automatic-start sound.

Changing an event trigger does not change the Windows startup preference. Turning off **Start with Windows** stops automatic launching; it does not close a running FartClock process.

## Session lock and unlock

**Do Not Disturb** can play when the current Windows user session becomes locked. **The Return From Exile** can play when that session becomes unlocked again.

These use Windows session notifications, not keystroke monitoring. They respond to session-state transitions, are deduplicated when Windows repeats a notification, and are scoped to the current user session. A lock/unlock cycle can raise each relevant event once.

## Idle and activity resumed

**The Abandoned Throne** can play once when Windows reports that the user has been inactive for the configured idle period. **The Great Return** can play once when activity resumes after that period.

The shared threshold defaults to five minutes and can be set between 30 seconds and 24 hours. FartClock checks Windows' aggregate last-input timestamp once per second while at least one of these two triggers is enabled. It does not capture individual keys, typed text, mouse coordinates or an input history. Repeated input while active does not produce repeated resume events; only the transition out of the idle state does.

## Selected application start and exit

**Entering the Chat** and **Leaving the Chat** can play when an executable in your selected watch list starts or exits. Add executable names (for example, `notepad.exe`) to the application trigger list. Exclusions always take priority over the watch list.

The monitor takes a process snapshot every two seconds only while at least one application trigger is enabled and the watch list is non-empty. Its first snapshot is a baseline, so an app that was already open when monitoring began does not create a false start event. FartClock keeps only in-memory counts for the selected executable names; it does not collect window titles, command-line arguments, document names, file paths or application content.

## Sign-out, shutdown and restart

**The Final Fartwell** makes one best-effort playback attempt after Windows confirms that the current session is ending. It does not run for a cancelled shutdown request and never delays sign-out, shutdown or restart. Windows may terminate FartClock or the audio output before the sound finishes, so completion is not guaranteed.

## Playback rules and privacy

All event triggers use the same core playback policy. Master Disable, temporary pause, quiet hours, single-sound playback, the global cooldown and hourly limit still apply. A per-trigger cooldown adds further spacing; it does not bypass the global limits. Each trigger can inherit the global selected sound or use its own sound override. Events and their outcomes appear in Activity.

Keyboard input uses Windows' registered-hotkey API and receives only the configured function key. The mouse hook is installed only while the mouse trigger is enabled. Windows idle monitoring uses aggregate last-input time, and application monitoring uses only the selected executable names described above. FartClock does not record typed text, mouse coordinates, passwords or window contents.
