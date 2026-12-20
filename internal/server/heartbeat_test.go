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


func addLiveControllerForHeartbeatTest(t *testing.T, api *Server, id, token string, expires time.Time) {
	t.Helper()
	now := time.Now().UTC()
	api.auth.mu.Lock()
	api.auth.store.Controllers = append(api.auth.store.Controllers, storedController{
		ID: id,
		Name: id,
		TokenHash: hashCredential(token),
		CreatedAt: now.Add(-time.Hour),
		LastSeenAt: now.Add(-time.Minute),
		ExpiresAt: expires,
	})
	if api.auth.heartbeats == nil {
		api.auth.heartbeats = make(map[string]time.Time)
	}
	api.auth.heartbeats[id] = now
	api.auth.mu.Unlock()
}

func readHeartbeatDeviceStates(t *testing.T, api *Server) map[string]bool {
	t.Helper()
	response := hostRequest(t, api, http.MethodGet, "/api/host/devices", "")
	if response.Code != http.StatusOK {
		t.Fatalf("read trusted devices returned %d: %s", response.Code, response.Body.String())
	}
	var payload struct {
		Controllers []struct {
			ID        string `json:"id"`
			Connected bool   `json:"connected"`
		} `json:"controllers"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode trusted devices: %v", err)
	}
	states := make(map[string]bool, len(payload.Controllers))
	for _, device := range payload.Controllers {
		states[device.ID] = device.Connected
	}
	return states
}

func TestDisablingRemoteControlImmediatelyClearsLiveHeartbeats(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	const id = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	addLiveControllerForHeartbeatTest(t, api, id, "disable-token-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", time.Now().Add(time.Hour))
	if !readHeartbeatDeviceStates(t, api)[id] {
		t.Fatal("test precondition failed: controller should initially be connected")
	}

	response := hostRequest(t, api, http.MethodPost, "/api/host/remote-control", `{"enabled":false}`)
	if response.Code != http.StatusOK {
		t.Fatalf("disable remote control returned %d: %s", response.Code, response.Body.String())
	}
	if states := readHeartbeatDeviceStates(t, api); states[id] {
		t.Fatalf("controller remained connected after remote control was disabled: %#v", states)
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.heartbeats) != 0 {
		t.Fatalf("disabling remote control left live heartbeat entries: %#v", api.auth.heartbeats)
	}
	if len(api.auth.store.Controllers) != 1 {
		t.Fatal("disabling remote control unexpectedly removed the saved controller")
	}
}

func TestRevokingOneControllerClearsOnlyItsLiveHeartbeat(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	expiry := time.Now().Add(time.Hour)
	addLiveControllerForHeartbeatTest(t, api, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "revoke-token-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa1", expiry)
	addLiveControllerForHeartbeatTest(t, api, "cccccccccccccccccccccccccccccccc", "keep-token-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", expiry)

	response := hostRequest(t, api, http.MethodPost, "/api/host/devices/revoke", `{"controllerId":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("revoke controller returned %d: %s", response.Code, response.Body.String())
	}
	states := readHeartbeatDeviceStates(t, api)
	if _, exists := states["bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"]; exists {
		t.Fatalf("revoked controller remained in trusted-device list: %#v", states)
	}
	if !states["cccccccccccccccccccccccccccccccc"] {
		t.Fatalf("revoking one controller incorrectly cleared another live controller: %#v", states)
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if _, exists := api.auth.heartbeats["bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"]; exists {
		t.Fatal("revoked controller left an orphaned heartbeat")
	}
	if _, exists := api.auth.heartbeats["cccccccccccccccccccccccccccccccc"]; !exists {
		t.Fatal("revoking one controller removed another controller's heartbeat")
	}
}

func TestRevokeAllImmediatelyClearsEveryLiveHeartbeat(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	expiry := time.Now().Add(time.Hour)
	addLiveControllerForHeartbeatTest(t, api, "dddddddddddddddddddddddddddddddd", "revoke-all-token-aaaaaaaaaaaaaaaaaaaaaaa1", expiry)
	addLiveControllerForHeartbeatTest(t, api, "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", "revoke-all-token-aaaaaaaaaaaaaaaaaaaaaaa2", expiry)

	response := hostRequest(t, api, http.MethodPost, "/api/host/devices/revoke-all", `{}`)
	if response.Code != http.StatusOK {
		t.Fatalf("revoke-all returned %d: %s", response.Code, response.Body.String())
	}
	if states := readHeartbeatDeviceStates(t, api); len(states) != 0 {
		t.Fatalf("revoke-all left trusted devices visible: %#v", states)
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.heartbeats) != 0 {
		t.Fatalf("revoke-all left live heartbeat entries: %#v", api.auth.heartbeats)
	}
}

func TestTrustStoreResetClearsLiveHeartbeatState(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	addLiveControllerForHeartbeatTest(t, api, "ffffffffffffffffffffffffffffffff", "reset-token-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa1", time.Now().Add(time.Hour))

	response := hostRequest(t, api, http.MethodPost, "/api/host/reset", `{}`)
	if response.Code != http.StatusOK {
		t.Fatalf("reset trust store returned %d: %s", response.Code, response.Body.String())
	}
	if states := readHeartbeatDeviceStates(t, api); len(states) != 0 {
		t.Fatalf("trust-store reset left trusted devices visible: %#v", states)
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.heartbeats) != 0 || api.auth.store.RemoteControlEnabled {
		t.Fatalf("trust-store reset did not clear live state and disable remote access: heartbeats=%#v enabled=%v", api.auth.heartbeats, api.auth.store.RemoteControlEnabled)
	}
}

func TestLogoutClearsOnlyTheLoggingOutControllersHeartbeat(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	expiry := time.Now().Add(time.Hour)
	logoutToken := "logout-token-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa01"
	addLiveControllerForHeartbeatTest(t, api, "0123456789abcdef0123456789abcdef", logoutToken, expiry)
	addLiveControllerForHeartbeatTest(t, api, "1123456789abcdef0123456789abcdef", "stay-token-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa01", expiry)

	request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:47821/api/logout", nil)
	request.RemoteAddr = "127.0.0.1:45678"
	request.Header.Set("Origin", "http://127.0.0.1:47821")
	request.AddCookie(&http.Cookie{Name: controllerCookieName, Value: logoutToken})
	response := httptest.NewRecorder()
	api.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("controller logout returned %d: %s", response.Code, response.Body.String())
	}
	states := readHeartbeatDeviceStates(t, api)
	if _, exists := states["0123456789abcdef0123456789abcdef"]; exists {
		t.Fatalf("logged-out controller remained trusted: %#v", states)
	}
	if !states["1123456789abcdef0123456789abcdef"] {
		t.Fatalf("logging out one controller cleared another controller's heartbeat: %#v", states)
	}
}

func TestExpiredControllerPruningRemovesItsHeartbeat(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	addLiveControllerForHeartbeatTest(t, api, "2123456789abcdef0123456789abcdef", "expired-token-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa01", time.Now().Add(-time.Minute))
	addLiveControllerForHeartbeatTest(t, api, "3123456789abcdef0123456789abcdef", "valid-token-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa001", time.Now().Add(time.Hour))

	states := readHeartbeatDeviceStates(t, api)
	if _, exists := states["2123456789abcdef0123456789abcdef"]; exists {
		t.Fatalf("expired controller remained in trusted-device list: %#v", states)
	}
	if !states["3123456789abcdef0123456789abcdef"] {
		t.Fatalf("pruning an expired controller disturbed a valid live session: %#v", states)
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if _, exists := api.auth.heartbeats["2123456789abcdef0123456789abcdef"]; exists {
		t.Fatal("expired controller left an orphaned heartbeat")
	}
}

func TestRecordHeartbeatRejectsStaleAndFutureTimestamps(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	const id = "4123456789abcdef0123456789abcdef"
	addLiveControllerForHeartbeatTest(t, api, id, "timestamp-token-aaaaaaaaaaaaaaaaaaaaaaa1", time.Now().Add(time.Hour))

	if api.auth.recordHeartbeat(id, time.Now().Add(-controllerHeartbeatTimeout-time.Second)) {
		t.Fatal("stale heartbeat timestamp was accepted")
	}
	if api.auth.recordHeartbeat(id, time.Now().Add(2*time.Second)) {
		t.Fatal("future heartbeat timestamp was accepted")
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if _, exists := api.auth.heartbeats[id]; exists {
		t.Fatal("invalid timestamp replaced or preserved a live heartbeat")
	}
}


func TestClearingTLSIdentityImmediatelyClearsLiveHeartbeats(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	const id = "5123456789abcdef0123456789abcdef"
	addLiveControllerForHeartbeatTest(t, api, id, "tls-stop-token-aaaaaaaaaaaaaaaaaaaaaaaa", time.Now().Add(time.Hour))
	if !readHeartbeatDeviceStates(t, api)[id] {
		t.Fatal("test precondition failed: controller should initially be connected")
	}

	api.ClearTLSIdentity()
	if states := readHeartbeatDeviceStates(t, api); states[id] {
		t.Fatalf("controller remained connected after the HTTPS listener identity was cleared: %#v", states)
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.heartbeats) != 0 {
		t.Fatalf("clearing TLS identity left process-local live sessions: %#v", api.auth.heartbeats)
	}
}
