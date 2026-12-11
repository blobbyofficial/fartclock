//go:build windows

package main

import "testing"

func TestDashboardURLsKeepAdvertisedAndHostOnlyDestinationsSeparate(t *testing.T) {
	tests := []struct {
		port       int
		advertised string
		hostOnly   string
	}{
		{
			port:       47821,
			advertised: "http://fartclock-abc123.local:47821",
			hostOnly:   "http://localhost:47821/",
		},
		{
			port:       49152,
			advertised: "http://fartclock-abc123.local:49152",
			hostOnly:   "http://localhost:49152/",
		},
	}
	for _, tt := range tests {
		if got := advertisedDashboardURL("fartclock-abc123.local", tt.port); got != tt.advertised {
			t.Errorf("advertisedDashboardURL() = %q, want %q", got, tt.advertised)
		}
		if got := hostDevicesURL(tt.port); got != tt.hostOnly {
			t.Errorf("hostDevicesURL() = %q, want %q", got, tt.hostOnly)
		}
	}
}
