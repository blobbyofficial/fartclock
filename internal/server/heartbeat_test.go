package server

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthenticatedHeartbeatDrivesLiveDeviceState(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)

	const controllerID = "0123456789abcdef0123456789abcdef"
	const token = "tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt"
	now := time.Now().UTC()
	api.auth.mu.Lock()
	api.auth.store.Controllers = []storedController{{
		ID: controllerID,
		Name: "Villain desktop",
		TokenHash: hashCredential(token),
		CreatedAt: now.Add(-time.Hour),
		LastSeenAt: now.Add(-time.Hour),
		ExpiresAt: now.Add(time.Hour),
	}}
	api.auth.mu.Unlock()

	sendHeartbeat := func(method string, includeCookie, secure bool) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "https://fartclock.local:47823/api/heartbeat", nil)
		request.RemoteAddr = "192.0.2.20:45678"
		if secure {
			request.TLS = &tls.ConnectionState{}
		} else {
			// httptest.NewRequest sets TLS automatically for an https:// URL.
			// Clear it explicitly for the negative plain-HTTP middleware case.
			request.TLS = nil
		}
		if includeCookie {
			request.AddCookie(&http.Cookie{Name: controllerCookieName, Value: token})
		}
		response := httptest.NewRecorder()
		api.authenticationRequired(http.HandlerFunc(api.heartbeat)).ServeHTTP(response, request)
		return response
	}

	if response := sendHeartbeat(http.MethodPost, false, true); response.Code != http.StatusUnauthorized {
		t.Fatalf("heartbeat without a credential returned %d, want 401", response.Code)
	}
	if response := sendHeartbeat(http.MethodPost, true, false); response.Code != http.StatusForbidden {
		t.Fatalf("plain-HTTP heartbeat returned %d, want 403", response.Code)
	}
	if response := sendHeartbeat(http.MethodGet, true, true); response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET heartbeat returned %d, want 405", response.Code)
	}
	if response := sendHeartbeat(http.MethodPost, true, true); response.Code != http.StatusOK {
		t.Fatalf("authenticated heartbeat returned %d: %s", response.Code, response.Body.String())
	}

	readConnected := func() bool {
		t.Helper()
		response := hostRequest(t, api, http.MethodGet, "/api/host/devices", "")
		if response.Code != http.StatusOK {
			t.Fatalf("host Devices returned %d: %s", response.Code, response.Body.String())
		}
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		var controllers []map[string]any
		if err := json.Unmarshal(payload["controllers"], &controllers); err != nil {
			t.Fatal(err)
		}
		if len(controllers) != 1 || controllers[0]["id"] != controllerID {
			t.Fatalf("unexpected trusted-device list: %#v", controllers)
		}
		connected, ok := controllers[0]["connected"].(bool)
		if !ok {
			t.Fatalf("device response omitted its connected state: %#v", controllers[0])
		}
		return connected
	}
	if !readConnected() {
		t.Fatal("fresh authenticated heartbeat was not shown as connected")
	}

	api.auth.mu.Lock()
	api.auth.heartbeats[controllerID] = time.Now().Add(-controllerHeartbeatTimeout - time.Second)
	api.auth.mu.Unlock()
	if readConnected() {
		t.Fatal("expired heartbeat was still shown as connected")
	}
}
