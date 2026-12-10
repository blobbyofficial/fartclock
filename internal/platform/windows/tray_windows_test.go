//go:build windows

package windows

import "testing"

func TestTrayActionForCommandKeepsManageDevicesDistinct(t *testing.T) {
	tests := []struct {
		name    string
		command uintptr
		want    string
	}{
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
