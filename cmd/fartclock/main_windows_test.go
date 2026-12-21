//go:build windows

package main

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestDashboardURLsKeepHostLocalAndAdvertisedDestinationsSeparate(t *testing.T) {
	tests := []struct {
		port       int
		dashboard  string
		advertised string
		hostOnly   string
	}{
		{
			port:       47821,
			dashboard:  "http://127.0.0.1:47821/",
			advertised: "http://fartclock-abc123.local:47821",
			hostOnly:   "http://localhost:47821/?view=devices",
		},
		{
			port:       49152,
			dashboard:  "http://127.0.0.1:49152/",
			advertised: "http://fartclock-abc123.local:49152",
			hostOnly:   "http://localhost:49152/?view=devices",
		},
	}
	for _, tt := range tests {
		if got := hostDashboardURL(tt.port); got != tt.dashboard {
			t.Errorf("hostDashboardURL() = %q, want %q", got, tt.dashboard)
		}
		if got := advertisedDashboardURL("fartclock-abc123.local", tt.port); got != tt.advertised {
			t.Errorf("advertisedDashboardURL() = %q, want %q", got, tt.advertised)
		}
		if got := hostDevicesURL(tt.port); got != tt.hostOnly {
			t.Errorf("hostDevicesURL() = %q, want %q", got, tt.hostOnly)
		}
	}
}

func TestLoadOrCreateIDPersistsStableInstallationID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.id")
	first, err := loadOrCreateID(path)
	if err != nil {
		t.Fatalf("create installation ID: %v", err)
	}
	if len(first) != 24 {
		t.Fatalf("installation ID length=%d, want 24 hexadecimal characters", len(first))
	}
	if _, err := hex.DecodeString(first); err != nil {
		t.Fatalf("installation ID is not hexadecimal: %v", err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read persisted installation ID: %v", err)
	}
	if string(saved) != first {
		t.Fatalf("persisted installation ID=%q, want %q", saved, first)
	}
	second, err := loadOrCreateID(path)
	if err != nil {
		t.Fatalf("reload installation ID: %v", err)
	}
	if second != first {
		t.Fatalf("installation ID changed between runs: first=%q second=%q", first, second)
	}
}

func TestLoadOrCreateIDReplacesInvalidStoredValue(t *testing.T) {
	for _, invalid := range []string{
		"short",
		"zzzzzzzzzzzzzzzzzzzzzzzz",
		"0123456789abcdef0123456789",
	} {
		t.Run(invalid, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "instance.id")
			if err := os.WriteFile(path, []byte(invalid), 0o600); err != nil {
				t.Fatal(err)
			}
			id, err := loadOrCreateID(path)
			if err != nil {
				t.Fatalf("replace invalid installation ID: %v", err)
			}
			if len(id) != 24 {
				t.Fatalf("replacement ID length=%d, want 24 hexadecimal characters", len(id))
			}
			if _, err := hex.DecodeString(id); err != nil {
				t.Fatalf("replacement ID is not hexadecimal: %v", err)
			}
			if id == invalid {
				t.Fatal("invalid installation ID was retained")
			}
		})
	}
}


func TestIsWindowsStartupLaunch(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		want bool
	}{
		{name: "Windows Run background launch", args: []string{"--background"}, want: true},
		{name: "background flag after other args", args: []string{"--safe-mode", "--background"}, want: true},
		{name: "normal manual launch", args: nil, want: false},
		{name: "unrelated flag", args: []string{"--version"}, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := isWindowsStartupLaunch(test.args); got != test.want {
				t.Fatalf("isWindowsStartupLaunch(%v)=%t, want %t", test.args, got, test.want)
			}
		})
	}
}
