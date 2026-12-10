//go:build windows

package windows

import "testing"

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
