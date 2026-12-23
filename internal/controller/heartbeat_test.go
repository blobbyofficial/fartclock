package controller

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/blobbyofficial/fartclock/internal/discovery"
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
		"latest.connection?.remoteControlDisabled === true",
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


type heartbeatTestRoundTripper func(*http.Request) (*http.Response, error)

func (f heartbeatTestRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestHeartbeatDistinguishesHostRemoteControlDisabledAndReenabled(t *testing.T) {
	responseStatus := http.StatusForbidden
	client := &HostClient{
		advertisement: discovery.Advertisement{
			Name: "Test host", TLSName: "fartclock-test.local", HTTPSPort: 47823,
		},
		fingerprint: strings.Repeat("A", 64),
		token:       strings.Repeat("t", 64),
		httpClient: &http.Client{
			Transport: heartbeatTestRoundTripper(func(request *http.Request) (*http.Response, error) {
				if request.Method != http.MethodPost || request.URL.Path != "/api/heartbeat" {
					t.Errorf("unexpected heartbeat request: %s %s", request.Method, request.URL.Path)
				}
				body := `{"error":"remote control is disabled on the host"}`
				if responseStatus == http.StatusOK {
					body = `{"ok":true,"connected":true}`
				}
				return &http.Response{
					StatusCode: responseStatus,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(body)),
					Request:    request,
				}, nil
			}),
		},
	}
	app := &Application{
		vault:         NewVault(),
		selected:      client,
		selectedAd:    discovery.Advertisement{ID: "0123456789abcdef01234567"},
		selectedPaired: true,
	}

	if err := app.Heartbeat(context.Background()); err == nil {
		t.Fatal("heartbeat unexpectedly succeeded while the host had remote control disabled")
	}
	connection, ok := app.Status()["connection"].(map[string]any)
	if !ok {
		t.Fatalf("controller status omitted connection state: %#v", app.Status())
	}
	if connection["connected"] != false || connection["remoteControlDisabled"] != true {
		t.Fatalf("host-disabled access was not distinguished from a network failure: %#v", connection)
	}
	if app.Status()["paired"] != true {
		t.Fatal("temporary host-side disable unexpectedly discarded the saved pairing")
	}

	responseStatus = http.StatusOK
	if err := app.Heartbeat(context.Background()); err != nil {
		t.Fatalf("heartbeat did not recover after remote control was re-enabled: %v", err)
	}
	connection, ok = app.Status()["connection"].(map[string]any)
	if !ok || connection["connected"] != true || connection["remoteControlDisabled"] != false {
		t.Fatalf("successful heartbeat did not clear the host-disabled state: %#v", connection)
	}
}


func TestHeartbeatMarksTransportOutageWithoutDiscardingPairingAndRecovers(t *testing.T) {
	online := false
	client := &HostClient{
		advertisement: discovery.Advertisement{
			Name: "Test host", TLSName: "fartclock-test.local", HTTPSPort: 47823,
		},
		fingerprint: strings.Repeat("A", 64),
		token:       strings.Repeat("t", 64),
		httpClient: &http.Client{
			Transport: heartbeatTestRoundTripper(func(request *http.Request) (*http.Response, error) {
				if request.Method != http.MethodPost || request.URL.Path != "/api/heartbeat" {
					t.Errorf("unexpected heartbeat request: %s %s", request.Method, request.URL.Path)
				}
				if !online {
					return nil, errors.New("simulated host network outage")
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(`{"ok":true,"connected":true}`)),
					Request:    request,
				}, nil
			}),
		},
	}
	lastSuccess := time.Now().UTC().Add(-time.Minute)
	app := &Application{
		vault:          NewVault(),
		selected:       client,
		selectedAd:     discovery.Advertisement{ID: "0123456789abcdef01234567"},
		selectedPaired: true,
		connected:      true,
		lastHeartbeatAt: lastSuccess,
	}

	if err := app.Heartbeat(context.Background()); err == nil {
		t.Fatal("heartbeat unexpectedly succeeded while the host was unreachable")
	}
	status := app.Status()
	connection := status["connection"].(map[string]any)
	if connection["connected"] != false || connection["remoteControlDisabled"] != false ||
		connection["heartbeatFailures"] != 1 || status["paired"] != true {
		t.Fatalf("network failure should mark the host offline without discarding pairing: status=%#v", status)
	}
	if connection["lastSuccessAt"] != heartbeatTimestamp(lastSuccess) {
		t.Fatalf("network failure must retain the last successful host-check time: %#v", connection)
	}
	if connection["lastAttemptAt"] == "" {
		t.Fatalf("network failure did not record the attempted heartbeat: %#v", connection)
	}

	online = true
	if err := app.Heartbeat(context.Background()); err != nil {
		t.Fatalf("heartbeat did not recover after the host became reachable: %v", err)
	}
	status = app.Status()
	connection = status["connection"].(map[string]any)
	if connection["connected"] != true || connection["remoteControlDisabled"] != false ||
		connection["heartbeatFailures"] != 0 || status["paired"] != true {
		t.Fatalf("successful heartbeat did not restore the paired connection: status=%#v", status)
	}
	if connection["lastSuccessAt"] == heartbeatTimestamp(lastSuccess) {
		t.Fatalf("successful heartbeat did not advance the last-success timestamp: %#v", connection)
	}
}

func TestHeartbeatWakeRunsImmediateCheckAfterHostSelection(t *testing.T) {
	attempted := make(chan struct{}, 1)
	client := &HostClient{
		advertisement: discovery.Advertisement{
			Name: "Test host", TLSName: "fartclock-test.local", HTTPSPort: 47823,
		},
		fingerprint: strings.Repeat("A", 64),
		token:       strings.Repeat("t", 64),
		httpClient: &http.Client{
			Transport: heartbeatTestRoundTripper(func(request *http.Request) (*http.Response, error) {
				select {
				case attempted <- struct{}{}:
				default:
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(`{"ok":true,"connected":true}`)),
					Request:    request,
				}, nil
			}),
		},
	}
	app := &Application{vault: NewVault()}
	local := &LocalServer{app: app, heartbeatWake: make(chan struct{}, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		local.heartbeatLoop(ctx)
	}()

	// Let the worker consume its initial empty/unpaired check and enter its
	// normal timer wait before selecting the saved host.
	time.Sleep(30 * time.Millisecond)
	app.mu.Lock()
	app.selected = client
	app.selectedAd = discovery.Advertisement{ID: "0123456789abcdef01234567"}
	app.selectedPaired = true
	app.mu.Unlock()
	local.wakeHeartbeat()

	select {
	case <-attempted:
	case <-time.After(2 * time.Second):
		cancel()
		<-done
		t.Fatal("selecting a paired host did not trigger an immediate heartbeat")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("heartbeat worker did not stop after its context was cancelled")
	}
}


func TestVillainActivityDisplaysAllPlaybackOutcomes(t *testing.T) {
	script, err := controllerUI.ReadFile("ui/dashboard.js")
	if err != nil {
		t.Fatal(err)
	}
	styles, err := controllerUI.ReadFile("ui/dashboard.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"accepted: 'Accepted'",
		"started: 'Started'",
		"completed: 'Completed'",
		"skipped: 'Skipped'",
		"blocked: 'Blocked'",
		"failed: 'Failed'",
		"event.source",
		"event.trigger",
		"event.sound",
		"event.reason",
		"event.controllerName",
	} {
		if !strings.Contains(string(script), expected) {
			t.Errorf("Villain Activity renderer is missing %q", expected)
		}
	}
	for _, expected := range []string{
		".event-result-accepted",
		".event-result-started",
		".event-result-completed",
		".event-result-skipped",
		".event-result-blocked",
		".event-result-failed",
		".event-reason",
	} {
		if !strings.Contains(string(styles), expected) {
			t.Errorf("Villain Activity styling is missing %q", expected)
		}
	}
}


func TestVillainSchedulePageDisclosesBestEffortTiming(t *testing.T) {
	data, err := controllerUI.ReadFile("ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, expected := range []string{
		"id=" + "\"" + "scheduleAccuracyNote" + "\"",
		"best-effort, not real-time",
		"sleep/resume",
		"requested timer cadence",
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("Villain Schedule page is missing timing disclosure %q", expected)
		}
	}
}
