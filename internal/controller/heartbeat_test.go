package controller

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestHeartbeatRouteIsExplicitlyAllowedOnlyForPOST(t *testing.T) {
	if !allowedControllerRoute("POST", "/api/heartbeat") {
		t.Fatal("controller client rejected the heartbeat POST route")
	}
	if allowedControllerRoute("GET", "/api/heartbeat") {
		t.Fatal("controller client accepted a non-POST heartbeat request")
	}
}

func TestUnpairedControllerStatusStartsDisconnected(t *testing.T) {
	app := &Application{vault: &Vault{}}
	status := app.Status()
	connection, ok := status["connection"].(map[string]any)
	if !ok {
		t.Fatalf("controller status omitted connection details: %#v", status)
	}
	if connection["connected"] != false || connection["heartbeatFailures"] != 0 {
		t.Fatalf("new controller session should start disconnected: %#v", connection)
	}
	if err := app.Heartbeat(context.Background()); err == nil {
		t.Fatal("heartbeat succeeded without a selected paired host")
	}
}

func TestVillainDashboardIncludesConnectionAndReconnectionStates(t *testing.T) {
	data, err := controllerUI.ReadFile("ui/dashboard.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, expected := range []string{
		"renderControllerConnection",
		"Host connected",
		"Reconnecting…",
		"Host offline",
		"Remote control disabled",
		"remoteControlDisabled",
		"startControllerStatusRefresh",
	} {
		if !strings.Contains(script, expected) {
			t.Errorf("Villain dashboard is missing connection state %q", expected)
		}
	}
}


func TestControllerHeartbeatRetryDelayIsBounded(t *testing.T) {
	tests := []struct {
		failures int
		want     time.Duration
	}{
		{failures: -5, want: 10 * time.Second},
		{failures: 0, want: 10 * time.Second},
		{failures: 1, want: 15 * time.Second},
		{failures: 2, want: 20 * time.Second},
		{failures: 3, want: 25 * time.Second},
		{failures: 100, want: 25 * time.Second},
	}
	for _, test := range tests {
		if got := controllerHeartbeatRetryDelay(test.failures); got != test.want {
			t.Errorf("controllerHeartbeatRetryDelay(%d) = %s, want %s", test.failures, got, test.want)
		}
	}
}
