//go:build windows

package windows

import (
	"testing"
	"time"
)

func TestHandleTaskbarCreatedReAddsTrayIcon(t *testing.T) {
	registered := uint32(0xC123)
	calls := 0
	handled, restored := handleTaskbarCreated(registered, registered, func() bool {
		calls++
		return true
	})
	if !handled || !restored || calls != 1 {
		t.Fatalf("handleTaskbarCreated() = handled %t restored %t calls %d; want true, true, 1",
			handled, restored, calls)
	}
}

func TestHandleTaskbarCreatedReportsFailedIconRestoration(t *testing.T) {
	registered := uint32(0xC124)
	calls := 0
	handled, restored := handleTaskbarCreated(registered, registered, func() bool {
		calls++
		return false
	})
	if !handled || restored || calls != 1 {
		t.Fatalf("handleTaskbarCreated() = handled %t restored %t calls %d; want true, false, 1",
			handled, restored, calls)
	}
}

func TestHandleTaskbarCreatedIgnoresUnrelatedOrUnregisteredMessages(t *testing.T) {
	tests := []struct {
		name       string
		message    uint32
		registered uint32
	}{
		{name: "unrelated message", message: 0xC125, registered: 0xC126},
		{name: "message registration failed", message: 0xC125, registered: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			handled, restored := handleTaskbarCreated(tt.message, tt.registered, func() bool {
				calls++
				return true
			})
			if handled || restored || calls != 0 {
				t.Fatalf("handleTaskbarCreated() = handled %t restored %t calls %d; want false, false, 0",
					handled, restored, calls)
			}
		})
	}
}

func TestTrayActionForCommandMapsEveryMenuCommand(t *testing.T) {
	tests := []struct {
		name    string
		command uintptr
		want    string
	}{
		{name: "play", command: cmdPlay, want: "play"},
		{name: "toggle", command: cmdToggle, want: "toggle"},
		{name: "pause 15", command: cmdPause15, want: "pause15"},
		{name: "pause 60", command: cmdPause60, want: "pause60"},
		{name: "resume", command: cmdResume, want: "resume"},
		{name: "open dashboard", command: cmdOpen, want: "open"},
		{name: "copy dashboard address", command: cmdCopy, want: "copy"},
		{name: "manage devices", command: cmdManageDevices, want: "manage_devices"},
		{name: "toggle startup", command: cmdStartup, want: "toggle_startup"},
		{name: "exit", command: cmdExit, want: "exit"},
		{name: "unknown command", command: 0xffff, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := trayActionForCommand(tt.command); got != tt.want {
				t.Fatalf("trayActionForCommand(%d) = %q, want %q", tt.command, got, tt.want)
			}
		})
	}
}

func TestManageDevicesCommandDoesNotAliasDashboardActions(t *testing.T) {
	manage := trayActionForCommand(cmdManageDevices)
	if manage == "" {
		t.Fatal("Manage devices command has no application event")
	}
	if manage == trayActionForCommand(cmdOpen) || manage == trayActionForCommand(cmdCopy) {
		t.Fatalf("Manage devices must be distinct from normal dashboard actions: %q", manage)
	}
}

func TestSendTrayDeliversManageDevicesEvent(t *testing.T) {
	previous := activeTrayEvents
	events := make(chan string, 1)
	activeTrayEvents = events
	t.Cleanup(func() { activeTrayEvents = previous })

	sendTray(trayActionForCommand(cmdManageDevices))

	select {
	case got := <-events:
		if got != "manage_devices" {
			t.Fatalf("sendTray() delivered %q, want manage_devices", got)
		}
	default:
		t.Fatal("Manage devices event was not delivered")
	}
}

func TestVillainTrayActionForCommandMapsControllerActionsOnly(t *testing.T) {
	previous := activeTrayVillain
	activeTrayVillain = true
	t.Cleanup(func() { activeTrayVillain = previous })
	tests := []struct {
		name string
		command uintptr
		want string
	}{
		{name: "open Villain", command: cmdVillainOpen, want: "open"},
		{name: "scan for hosts", command: cmdVillainScan, want: "scan"},
		{name: "exit Villain", command: cmdVillainExit, want: "exit"},
		{name: "toggle Villain startup", command: cmdVillainStartup, want: "toggle_startup"},
		{name: "host playback action is not in the Villain menu", command: cmdPlay, want: ""},
		{name: "host startup action is not in the Villain menu", command: cmdStartup, want: ""},
		{name: "unknown controller action", command: 0xffff, want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := trayActionForCommand(test.command); got != test.want {
				t.Fatalf("trayActionForCommand(%d) = %q, want %q", test.command, got, test.want)
			}
		})
	}
}



func TestSessionEventForWTSCode(t *testing.T) {
	for _, test := range []struct {
		name string
		code uintptr
		want string
	}{
		{name:"session locked",code:wtsSessionLock,want:"session_lock"},
		{name:"session unlocked",code:wtsSessionUnlock,want:"session_unlock"},
		{name:"logon is handled by startup launch",code:0x5,want:""},
		{name:"logoff is handled by session-ending trigger",code:0x6,want:""},
		{name:"unrelated session event",code:0x9,want:""},
	} {
		t.Run(test.name,func(t *testing.T){
			if got:=sessionEventForWTSCode(test.code);got!=test.want {
				t.Fatalf("sessionEventForWTSCode(%d)=%q, want %q",test.code,got,test.want)
			}
		})
	}
}


func TestShouldTriggerSessionEndingOnlyWhenWindowsConfirmsEnd(t *testing.T) {
	if shouldTriggerSessionEnding(false) {
		t.Fatal("cancelled session end must not trigger playback")
	}
	if !shouldTriggerSessionEnding(true) {
		t.Fatal("confirmed session end should trigger best-effort playback")
	}
}

func TestDispatchSessionEndingOnlyQueuesConfirmedWindowsEnd(t *testing.T) {
	previousEvents := activeTrayEvents
	defer func() { activeTrayEvents = previousEvents }()

	activeTrayEvents = make(chan string, 2)
	dispatchSessionEnding(false)
	if len(activeTrayEvents) != 0 {
		t.Fatal("cancelled session ending queued a playback event")
	}

	dispatchSessionEnding(true)
	select {
	case got := <-activeTrayEvents:
		if got != "session_ending" {
			t.Fatalf("confirmed session ending queued %q, want session_ending", got)
		}
	default:
		t.Fatal("confirmed Windows session ending did not queue its best-effort event")
	}
}

func TestSendTrayDoesNotBlockWhenEventQueueIsFull(t *testing.T) {
	previousEvents := activeTrayEvents
	defer func() { activeTrayEvents = previousEvents }()

	activeTrayEvents = make(chan string, 1)
	activeTrayEvents <- "already_queued"

	done := make(chan struct{})
	go func() {
		sendTray("session_ending")
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		// Release a sender that would block if sendTray lost its non-blocking
		// default branch, then fail the regression test cleanly.
		<-activeTrayEvents
		<-done
		t.Fatal("sendTray blocked on a full queue and could delay WM_ENDSESSION")
	}

	if got := <-activeTrayEvents; got != "already_queued" {
		t.Fatalf("full queue content changed to %q; best-effort notification should have been dropped", got)
	}
}


func TestShouldWakeSchedulerForClockTimezoneAndResumeMessages(t *testing.T) {
	tests := []struct {
		name    string
		message uint32
		wparam  uintptr
		want    bool
	}{
		{name: "wall clock changed", message: wmTimeChange, want: true},
		{name: "system settings or timezone changed", message: wmSettingChange, want: true},
		{name: "automatic resume", message: wmPowerBroadcast, wparam: pbtApmResumeAutomatic, want: true},
		{name: "manual resume", message: wmPowerBroadcast, wparam: pbtApmResumeSuspend, want: true},
		{name: "critical resume", message: wmPowerBroadcast, wparam: pbtApmResumeCritical, want: true},
		{name: "system entering suspend", message: wmPowerBroadcast, wparam: 0x0004, want: false},
		{name: "AC power source changed", message: wmPowerBroadcast, wparam: 0x000A, want: false},
		{name: "unrelated tray message", message: wmCommand, wparam: cmdPlay, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := shouldWakeSchedulerForWindowsMessage(test.message, test.wparam); got != test.want {
				t.Fatalf("shouldWakeSchedulerForWindowsMessage(%#x, %#x) = %v, want %v",
					test.message, test.wparam, got, test.want)
			}
		})
	}
}

func TestSchedulerNotificationsAreHostOnly(t *testing.T) {
	tests := []struct {
		message uint32
		wparam  uintptr
	}{
		{message: wmTimeChange},
		{message: wmSettingChange},
		{message: wmPowerBroadcast, wparam: pbtApmResumeAutomatic},
	}
	for _, test := range tests {
		if !shouldNotifyHostScheduler(false, test.message, test.wparam) {
			t.Errorf("Victim tray did not forward scheduler message %#x", test.message)
		}
		if shouldNotifyHostScheduler(true, test.message, test.wparam) {
			t.Errorf("Villain tray incorrectly requested a host scheduler wake for message %#x", test.message)
		}
	}
}


func TestSessionEventTransitionForWTSCodeIgnoresDuplicateStates(t *testing.T) {
	stateKnown, locked := false, false
	transition := func(code uintptr, wantEvent string, wantKnown, wantLocked bool) {
		t.Helper()
		event, nextKnown, nextLocked := sessionEventTransitionForWTSCode(code, stateKnown, locked)
		if event != wantEvent || nextKnown != wantKnown || nextLocked != wantLocked {
			t.Fatalf("transition(%d, known=%v, locked=%v)=(%q,%v,%v), want (%q,%v,%v)",
				code, stateKnown, locked, event, nextKnown, nextLocked,
				wantEvent, wantKnown, wantLocked)
		}
		stateKnown, locked = nextKnown, nextLocked
	}

	transition(wtsSessionLock, "session_lock", true, true)
	// A repeated WTS lock must be ignored even if it arrives outside the
	// core's short event-debounce window.
	transition(wtsSessionLock, "", true, true)
	transition(wtsSessionUnlock, "session_unlock", true, false)
	transition(wtsSessionUnlock, "", true, false)
	transition(0x9, "", true, false)
	// A later real transition back to lock remains valid.
	transition(wtsSessionLock, "session_lock", true, true)
}

func TestSessionEventTransitionAcceptsFirstKnownStateAfterTrayLaunch(t *testing.T) {
	event, known, locked := sessionEventTransitionForWTSCode(wtsSessionUnlock, false, false)
	if event != "session_unlock" || !known || locked {
		t.Fatalf("first observed unlock=(%q,%v,%v), want unlock, known, unlocked", event, known, locked)
	}
	event, known, locked = sessionEventTransitionForWTSCode(wtsSessionUnlock, known, locked)
	if event != "" || !known || locked {
		t.Fatalf("duplicate first-state unlock=(%q,%v,%v), want no event and same state", event, known, locked)
	}
}
