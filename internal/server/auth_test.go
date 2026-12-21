package server

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
	"github.com/blobbyofficial/fartclock/internal/core"
	"github.com/blobbyofficial/fartclock/internal/pairingcode"
)

func newPairingTestServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { manager.Close() })
	api := New(manager, sounds, "test", nil)
	if err := api.SetTLSIdentity(config.DefaultHTTPSPort, strings.Repeat("A", 64)); err != nil {
		t.Fatal(err)
	}
	return api
}

func hostRequest(t *testing.T, api *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "http://127.0.0.1:47821"+path, strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:45678"
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Origin", "http://127.0.0.1:47821")
		req.Header.Set("Content-Type", "application/json")
	}
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	return res
}

func hostRequestOverHTTPS(t *testing.T, api *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "https://127.0.0.1:"+strconv.Itoa(config.DefaultHTTPSPort)+path, strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:45678"
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Origin", "https://127.0.0.1:"+strconv.Itoa(config.DefaultHTTPSPort))
		req.Header.Set("Content-Type", "application/json")
	}
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	return res
}

func enableRemoteControlForTest(t *testing.T, api *Server) {
	t.Helper()
	res := hostRequestOverHTTPS(t, api, http.MethodPost, "/api/host/remote-control", `{"enabled":true}`)
	if res.Code != http.StatusOK {
		t.Fatalf("enable remote control returned %d: %s", res.Code, res.Body.String())
	}
}

func testPairingTLSState(t *testing.T) *tls.ConnectionState {
	t.Helper()
	states := make(chan tls.ConnectionState, 1)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			t.Error("test HTTPS server received a request without TLS state")
			return
		}
		states <- *r.TLS
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	response, err := server.Client().Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	clientState := response.TLS
	serverState := <-states
	if clientState == nil {
		t.Fatal("test HTTPS client did not expose TLS state")
	}
	clientCode, err := pairingcode.FromTLSState(clientState, "0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	serverCode, err := pairingcode.FromTLSState(&serverState, "0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	if clientCode != serverCode {
		t.Fatalf("test TLS peer codes differ: client=%q server=%q", clientCode, serverCode)
	}
	return &serverState
}

func requestPairingForTest(t *testing.T, api *Server, remoteIP, name string) string {
	t.Helper()
	body, _ := json.Marshal(pairingRequestBody{Name: name})
	req := httptest.NewRequest(http.MethodPost, "https://fartclock.local:"+strconv.Itoa(config.DefaultHTTPSPort)+"/api/pair/request", strings.NewReader(string(body)))
	req.RemoteAddr = remoteIP + ":45678"
	req.TLS = testPairingTLSState(t)
	res := httptest.NewRecorder()
	api.pairRequest(res, req)
	if res.Code != http.StatusAccepted {
		t.Fatalf("pair request returned %d: %s", res.Code, res.Body.String())
	}
	var response struct {
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil || response.RequestID == "" {
		t.Fatalf("pair request did not return an opaque request ID: %s (%v)", res.Body.String(), err)
	}
	return response.RequestID
}

func TestPendingPairingPublishesTLSVerificationCodeToHostOnlyView(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Villain desktop")

	api.auth.mu.Lock()
	pending := api.auth.pending[requestID]
	if pending == nil {
		api.auth.mu.Unlock()
		t.Fatal("pairing request was not retained")
	}
	wantCode := pending.VerificationCode
	api.auth.mu.Unlock()
	if len(wantCode) != 9 || wantCode[4] != '-' {
		t.Fatalf("pending verification code has invalid format: %q", wantCode)
	}

	response := hostRequest(t, api, http.MethodGet, "/api/host/devices", "")
	if response.Code != http.StatusOK {
		t.Fatalf("host devices request returned %d: %s", response.Code, response.Body.String())
	}
	var data struct {
		Pending []publicPairing `json:"pending"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Pending) != 1 || data.Pending[0].ID != requestID {
		t.Fatalf("host pending list does not contain request %q: %#v", requestID, data.Pending)
	}
	if data.Pending[0].VerificationCode != wantCode {
		t.Fatalf("host view code=%q; want %q", data.Pending[0].VerificationCode, wantCode)
	}
}

func decidePairingForTest(t *testing.T, api *Server, path, requestID string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(pairingDecisionBody{RequestID: requestID})
	return hostRequest(t, api, http.MethodPost, path, string(body))
}

func completePairingForTest(t *testing.T, api *Server, requestID string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(pairingCompletionBody{RequestID: requestID})
	req := httptest.NewRequest(http.MethodPost, "https://fartclock.local:"+strconv.Itoa(config.DefaultHTTPSPort)+"/api/pair/complete", strings.NewReader(string(body)))
	req.RemoteAddr = "192.0.2.20:45678"
	res := httptest.NewRecorder()
	api.pairComplete(res, req)
	return res
}

func runRemoteAuthGate(api *Server, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "https://fartclock.local:47821/api/state", nil)
	req.RemoteAddr = "192.0.2.20:45678"
	if cookie != nil {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(res, req)
	return res
}

func TestDashboardBlocksNonLoopbackHTTPClients(t *testing.T) {
	api := newPairingTestServer(t)
	for _, path := range []string{"/", "/assets/dashboard.css", "/assets/dashboard.js"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://fartclock.local:47821"+path, nil)
			req.RemoteAddr = "192.0.2.20:45678"
			res := httptest.NewRecorder()
			api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})).ServeHTTP(res, req)
			if res.Code != http.StatusForbidden {
				t.Fatalf("remote HTTP request for %s returned %d, wanted 403: %s", path, res.Code, res.Body.String())
			}
		})
	}
}

func TestDashboardRemainsHostOnlyOnHTTPAndHTTPS(t *testing.T) {
	api := newPairingTestServer(t)
	tests := []struct {
		name       string
		url        string
		remoteAddr string
		wantStatus int
	}{
		{name: "host loopback HTTP", url: "http://127.0.0.1:47821/", remoteAddr: "127.0.0.1:45678", wantStatus: http.StatusNoContent},
		{name: "remote HTTPS never serves the host dashboard", url: "https://fartclock.local:47823/", remoteAddr: "192.0.2.20:45678", wantStatus: http.StatusForbidden},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, test.url, nil)
			req.RemoteAddr = test.remoteAddr
			res := httptest.NewRecorder()
			api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})).ServeHTTP(res, req)
			if res.Code != test.wantStatus {
				t.Fatalf("dashboard request returned %d, wanted %d: %s", res.Code, test.wantStatus, res.Body.String())
			}
		})
	}
}

func TestConnectUsesInstallationHostnameForHostInterfaceSelfConnection(t *testing.T) {
	api := newPairingTestServer(t)
	api.SetHostname("fartclock-0123456789ab.local")

	localIP := net.ParseIP("192.168.1.20")
	req := httptest.NewRequest(http.MethodGet, "http://192.168.1.20:47821/api/connect", nil)
	req.RemoteAddr = "192.168.1.20:45678"
	req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey,
		&net.TCPAddr{IP: localIP, Port: 47821}))

	res := httptest.NewRecorder()
	api.connect(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("host-interface connect returned %d: %s", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"url":"http://fartclock-0123456789ab.local:47821"`) {
		t.Fatalf("host self-connection did not receive the persistent installation hostname: %s", res.Body.String())
	}
}

func TestHostInterfaceCanOpenItsAdvertisedDashboardWithoutTrustingLANPeers(t *testing.T) {
	api := newPairingTestServer(t)
	api.SetHostname("fartclock-0123456789ab.local")

	localIP := net.ParseIP("192.168.1.20")
	localAddress := &net.TCPAddr{IP: localIP, Port: 47821}
	newRequest := func(host, remote string, includeLocalAddress bool) *http.Request {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
		req.RemoteAddr = remote
		if includeLocalAddress {
			req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, localAddress))
		}
		return req
	}
	serve := func(req *http.Request) int {
		res := httptest.NewRecorder()
		api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})).ServeHTTP(res, req)
		return res.Code
	}

	for _, path := range []string{"/", "/assets/dashboard.css", "/api/host/devices"} {
		t.Run("host self-connection "+path, func(t *testing.T) {
			req := newRequest("fartclock-0123456789ab.local:47821", "192.168.1.20:45678", true)
			req.URL.Path = path
			if got := serve(req); got != http.StatusNoContent {
				t.Fatalf("host self-connection returned %d, wanted 204", got)
			}
		})

		t.Run("LAN peer denied "+path, func(t *testing.T) {
			req := newRequest("fartclock-0123456789ab.local:47821", "192.168.1.21:45678", true)
			req.URL.Path = path
			if got := serve(req); got != http.StatusForbidden {
				t.Fatalf("LAN peer returned %d, wanted 403", got)
			}
		})
	}

	t.Run("host interface address is accepted when used directly", func(t *testing.T) {
		req := newRequest("192.168.1.20:47821", "192.168.1.20:45678", true)
		if got := serve(req); got != http.StatusNoContent {
			t.Fatalf("direct host-interface request returned %d, wanted 204", got)
		}
	})

	t.Run("a peer cannot spoof the host interface in Host", func(t *testing.T) {
		req := newRequest("192.168.1.20:47821", "192.168.1.21:45678", true)
		if got := serve(req); got != http.StatusForbidden {
			t.Fatalf("spoofed host-interface request returned %d, wanted 403", got)
		}
	})

	t.Run("an unrelated hostname is rejected even from the host", func(t *testing.T) {
		req := newRequest("attacker.local:47821", "192.168.1.20:45678", true)
		if got := serve(req); got != http.StatusForbidden {
			t.Fatalf("unrecognised host header returned %d, wanted 403", got)
		}
	})

	t.Run("non-loopback requests without local socket metadata fail closed", func(t *testing.T) {
		req := newRequest("fartclock-0123456789ab.local:47821", "192.168.1.20:45678", false)
		if got := serve(req); got != http.StatusForbidden {
			t.Fatalf("request without local socket metadata returned %d, wanted 403", got)
		}
	})
}

func TestRemoteControlDisabledByDefault(t *testing.T) {
	api := newPairingTestServer(t)
	res := runRemoteAuthGate(api, nil)
	if res.Code != http.StatusForbidden {
		t.Fatalf("unpaired LAN request returned %d, wanted 403: %s", res.Code, res.Body.String())
	}
}

func TestRemoteControlCannotBeEnabledWithoutHTTPSListener(t *testing.T) {
	api := newPairingTestServer(t)
	api.ClearTLSIdentity()
	res := hostRequest(t, api, http.MethodPost, "/api/host/remote-control", `{"enabled":true}`)
	if res.Code != http.StatusConflict {
		t.Fatalf("enable without HTTPS returned %d, wanted 409: %s", res.Code, res.Body.String())
	}
	if api.auth.remoteEnabled() {
		t.Fatal("remote control was enabled without a secure HTTPS listener")
	}
}

func TestRemoteControlAPIFailsClosedOverPlainHTTP(t *testing.T) {
	api := newPairingTestServer(t)
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	api.auth.mu.Unlock()
	req := httptest.NewRequest(http.MethodGet, "http://fartclock.local:47821/api/state", nil)
	req.RemoteAddr = "192.0.2.20:45678"
	res := httptest.NewRecorder()
	api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(res, req)
	if res.Code != http.StatusForbidden || !strings.Contains(res.Body.String(), "dedicated HTTPS endpoint") || !strings.Contains(res.Body.String(), "TCP 47823") {
		t.Fatalf("plain-HTTP remote API request returned %d: %s", res.Code, res.Body.String())
	}
}

func TestPairingRequestFailsClosedOverPlainHTTP(t *testing.T) {
	api := newPairingTestServer(t)
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	api.auth.mu.Unlock()
	body := `{"name":"Untrusted browser"}`
	req := httptest.NewRequest(http.MethodPost, "http://fartclock.local:47821/api/pair/request", strings.NewReader(body))
	req.RemoteAddr = "192.0.2.20:45678"
	res := httptest.NewRecorder()
	api.pairRequest(res, req)
	if res.Code != http.StatusForbidden || !strings.Contains(res.Body.String(), "dedicated HTTPS endpoint") || !strings.Contains(res.Body.String(), "TCP 47823") {
		t.Fatalf("plain-HTTP pairing request returned %d, wanted a helpful dedicated-HTTPS error: %s", res.Code, res.Body.String())
	}
	api.auth.mu.Lock()
	pending := len(api.auth.pending)
	api.auth.mu.Unlock()
	if pending != 0 {
		t.Fatalf("plain-HTTP pairing request created %d pending entries", pending)
	}
}

func TestPairingCompletionFailsClosedOverPlainHTTP(t *testing.T) {
	api := newPairingTestServer(t)
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	api.auth.pending["test-request"] = &pendingPairing{
		ID: "test-request", Name: "Test device", RemoteIP: "192.0.2.20",
		CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute),
		Status: "approved", Token: "test-credential", ControllerID: "00112233445566778899aabbccddeeff",
	}
	api.auth.mu.Unlock()
	body := `{"requestId":"test-request"}`
	req := httptest.NewRequest(http.MethodPost, "http://fartclock.local:47821/api/pair/complete", strings.NewReader(body))
	req.RemoteAddr = "192.0.2.20:45678"
	res := httptest.NewRecorder()
	api.pairComplete(res, req)
	if res.Code != http.StatusForbidden || len(res.Result().Cookies()) != 0 || !strings.Contains(res.Body.String(), "dedicated HTTPS endpoint") || !strings.Contains(res.Body.String(), "TCP 47823") {
		t.Fatalf("plain-HTTP completion returned %d and cookies %v", res.Code, res.Result().Cookies())
	}
}


func TestPairingRequiresApprovalAndIssuesHttpOnlyCredential(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)

	requestID := requestPairingForTest(t, api, "192.0.2.20", "Living room tablet")
	waiting := completePairingForTest(t, api, requestID)
	if waiting.Code != http.StatusAccepted || len(waiting.Result().Cookies()) != 0 {
		t.Fatalf("unapproved device should remain pending, got %d and cookies %v", waiting.Code, waiting.Result().Cookies())
	}

	approved := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID)
	if approved.Code != http.StatusOK {
		t.Fatalf("host approval returned %d: %s", approved.Code, approved.Body.String())
	}
	completed := completePairingForTest(t, api, requestID)
	if completed.Code != http.StatusOK {
		t.Fatalf("approved pairing completion returned %d: %s", completed.Code, completed.Body.String())
	}
	cookies := completed.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected one controller cookie, got %d", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != controllerCookieName || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" {
		t.Fatalf("controller cookie has unsafe attributes: %#v", cookie)
	}
	if strings.Contains(completed.Body.String(), cookie.Value) {
		t.Fatal("controller credential must not be returned in response JSON")
	}
	if got := runRemoteAuthGate(api, cookie); got.Code != http.StatusNoContent {
		t.Fatalf("approved controller was not authenticated: %d %s", got.Code, got.Body.String())
	}
	if got := completePairingForTest(t, api, requestID); got.Code != http.StatusGone {
		t.Fatalf("pairing completion replay returned %d, wanted 410", got.Code)
	}
	store, err := os.ReadFile(api.auth.path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(store), cookie.Value) {
		t.Fatal("the host trust store must contain only a credential hash, not the raw token")
	}
	if !strings.Contains(string(store), hashCredential(cookie.Value)) {
		t.Fatal("the host trust store is missing the credential hash")
	}
}

func TestPairingRequestCannotBeClaimedFromAnotherDevice(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Original device")
	body, _ := json.Marshal(pairingCompletionBody{RequestID: requestID})
	req := httptest.NewRequest(http.MethodPost, "https://fartclock.local:47821/api/pair/complete", strings.NewReader(string(body)))
	req.RemoteAddr = "192.0.2.99:45678"
	res := httptest.NewRecorder()
	api.pairComplete(res, req)
	if res.Code != http.StatusGone {
		t.Fatalf("pairing request claimed from a different IP returned %d, wanted the same 410 response as an unknown ID", res.Code)
	}
	if original := completePairingForTest(t, api, requestID); original.Code != http.StatusAccepted {
		t.Fatalf("original device pairing request was damaged by rejected claim: %d", original.Code)
	}
}

func TestDeniedPairingCannotCreateAController(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Unknown laptop")
	denied := decidePairingForTest(t, api, "/api/host/pairings/deny", requestID)
	if denied.Code != http.StatusOK {
		t.Fatalf("host denial returned %d: %s", denied.Code, denied.Body.String())
	}
	completed := completePairingForTest(t, api, requestID)
	if completed.Code != http.StatusForbidden || len(completed.Result().Cookies()) != 0 {
		t.Fatalf("denied device was not rejected: %d", completed.Code)
	}
	if res := runRemoteAuthGate(api, nil); res.Code != http.StatusUnauthorized {
		t.Fatalf("unpaired device returned %d, wanted 401 while remote control is enabled", res.Code)
	}
	api.auth.mu.Lock()
	count := len(api.auth.store.Controllers)
	api.auth.mu.Unlock()
	if count != 0 {
		t.Fatalf("denied pairing created %d trusted controllers", count)
	}
}

func TestRevocationImmediatelyInvalidatesController(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Tablet")
	if res := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); res.Code != http.StatusOK {
		t.Fatalf("approval failed: %d %s", res.Code, res.Body.String())
	}
	cookie := completePairingForTest(t, api, requestID).Result().Cookies()[0]
	if res := runRemoteAuthGate(api, cookie); res.Code != http.StatusNoContent {
		t.Fatalf("controller did not authenticate before revocation: %d", res.Code)
	}

	api.auth.mu.Lock()
	controllerID := api.auth.store.Controllers[0].ID
	api.auth.mu.Unlock()
	body, _ := json.Marshal(revokeControllerBody{ControllerID: controllerID})
	revoked := hostRequest(t, api, http.MethodPost, "/api/host/devices/revoke", string(body))
	if revoked.Code != http.StatusOK {
		t.Fatalf("revoke returned %d: %s", revoked.Code, revoked.Body.String())
	}
	if res := runRemoteAuthGate(api, cookie); res.Code != http.StatusUnauthorized {
		t.Fatalf("revoked cookie returned %d, wanted 401", res.Code)
	}
}

func TestTurningRemoteControlOffBlocksExistingSessions(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Laptop")
	if res := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); res.Code != http.StatusOK {
		t.Fatalf("approval failed: %d %s", res.Code, res.Body.String())
	}
	cookie := completePairingForTest(t, api, requestID).Result().Cookies()[0]
	disabled := hostRequest(t, api, http.MethodPost, "/api/host/remote-control", `{"enabled":false}`)
	if disabled.Code != http.StatusOK {
		t.Fatalf("disable remote control returned %d: %s", disabled.Code, disabled.Body.String())
	}
	if res := runRemoteAuthGate(api, cookie); res.Code != http.StatusForbidden {
		t.Fatalf("existing controller returned %d after remote control was disabled", res.Code)
	}
}

func TestPairingRequestsExpire(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Old request")
	api.auth.mu.Lock()
	api.auth.pending[requestID].ExpiresAt = time.Now().Add(-time.Second)
	api.auth.mu.Unlock()
	if res := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); res.Code != http.StatusGone {
		t.Fatalf("expired pairing approval returned %d, wanted 410", res.Code)
	}
	if res := completePairingForTest(t, api, requestID); res.Code != http.StatusGone {
		t.Fatalf("expired pairing completion returned %d, wanted 410", res.Code)
	}
}

func TestPairingRequestsAreRateLimited(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	for i := 0; i < maxPairingRequestsPerWindow; i++ {
		requestPairingForTest(t, api, "192.0.2.25", "Repeated requester")
	}
	body := `{"name":"Repeated requester"}`
	req := httptest.NewRequest(http.MethodPost, "https://fartclock.local:47821/api/pair/request", strings.NewReader(body))
	req.RemoteAddr = "192.0.2.25:45678"
	res := httptest.NewRecorder()
	api.pairRequest(res, req)
	if res.Code != http.StatusTooManyRequests {
		t.Fatalf("sixth pairing request returned %d, wanted 429", res.Code)
	}
}

func TestHostDeviceManagementCannotBeUsedFromLAN(t *testing.T) {
	api := newPairingTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "http://fartclock.local:47821/api/host/devices", nil)
	req.RemoteAddr = "192.0.2.26:45678"
	res := httptest.NewRecorder()
	api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("remote host-management request returned %d, wanted 403", res.Code)
	}
}

func TestCorruptTrustStoreFailsClosedAndCanBeResetLocally(t *testing.T) {
	api := newPairingTestServer(t)
	if err := os.WriteFile(api.auth.path, []byte("{not-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Reload the server-side trust state to simulate a corrupt store at startup.
	api.auth = newControllerAuth(api.auth.path)
	if api.auth.loadErr == nil || api.auth.remoteEnabled() {
		t.Fatal("corrupt trust store must disable remote control")
	}
	res := hostRequest(t, api, http.MethodPost, "/api/host/reset", `{}`)
	if res.Code != http.StatusOK {
		t.Fatalf("local reset returned %d: %s", res.Code, res.Body.String())
	}
	if api.auth.loadErr != nil || api.auth.remoteEnabled() {
		t.Fatal("reset should leave remote control disabled without a storage error")
	}
}


func TestConcurrentApprovalIsSingleUse(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Concurrent tablet")

	var wg sync.WaitGroup
	codes := make(chan int, 2)
	body, _ := json.Marshal(pairingDecisionBody{RequestID: requestID})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := hostRequest(t, api, http.MethodPost, "/api/host/pairings/approve", string(body))
			codes <- res.Code
		}()
	}
	wg.Wait()
	close(codes)

	successes, rejected := 0, 0
	for code := range codes {
		switch code {
		case http.StatusOK:
			successes++
		case http.StatusGone:
			rejected++
		default:
			t.Fatalf("concurrent approval returned unexpected status %d", code)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("concurrent approval results: %d succeeded, %d rejected; wanted exactly one of each", successes, rejected)
	}
}

func TestRevokeAllImmediatelyInvalidatesEveryController(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	var cookies []*http.Cookie
	for _, name := range []string{"Tablet", "Laptop"} {
		requestID := requestPairingForTest(t, api, "192.0.2.20", name)
		if res := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); res.Code != http.StatusOK {
			t.Fatalf("approval for %s failed: %d %s", name, res.Code, res.Body.String())
		}
		completed := completePairingForTest(t, api, requestID)
		if completed.Code != http.StatusOK || len(completed.Result().Cookies()) != 1 {
			t.Fatalf("pairing for %s failed: %d %s", name, completed.Code, completed.Body.String())
		}
		cookies = append(cookies, completed.Result().Cookies()[0])
	}
	revoked := hostRequest(t, api, http.MethodPost, "/api/host/devices/revoke-all", `{}`)
	if revoked.Code != http.StatusOK {
		t.Fatalf("revoke all returned %d: %s", revoked.Code, revoked.Body.String())
	}
	for _, cookie := range cookies {
		if res := runRemoteAuthGate(api, cookie); res.Code != http.StatusUnauthorized {
			t.Fatalf("controller %q remained valid after revoke all: %d", cookie.Name, res.Code)
		}
	}
}

func TestExpiredControllerCredentialIsRejected(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Expired device")
	if res := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); res.Code != http.StatusOK {
		t.Fatalf("approval failed: %d %s", res.Code, res.Body.String())
	}
	cookie := completePairingForTest(t, api, requestID).Result().Cookies()[0]
	api.auth.mu.Lock()
	api.auth.store.Controllers[0].ExpiresAt = time.Now().Add(-time.Second)
	api.auth.mu.Unlock()
	if res := runRemoteAuthGate(api, cookie); res.Code != http.StatusUnauthorized {
		t.Fatalf("expired controller returned %d, wanted 401", res.Code)
	}
}

func TestDisablingRemoteControlCancelsPendingApprovals(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Pending device")
	disabled := hostRequest(t, api, http.MethodPost, "/api/host/remote-control", `{"enabled":false}`)
	if disabled.Code != http.StatusOK {
		t.Fatalf("disabling remote control returned %d: %s", disabled.Code, disabled.Body.String())
	}
	// Even if remote access is re-enabled, a request that was pending during
	// the disabled period must not silently become valid again.
	enableRemoteControlForTest(t, api)
	if res := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); res.Code != http.StatusGone {
		t.Fatalf("old pairing request could still be approved after disable/re-enable: %d", res.Code)
	}
	if res := completePairingForTest(t, api, requestID); res.Code != http.StatusForbidden {
		t.Fatalf("old pairing request completed after disable/re-enable: %d", res.Code)
	}
}

func TestRemoteControlSaveFailureRollsBackInMemorySetting(t *testing.T) {
	api := newPairingTestServer(t)
	if err := os.Mkdir(api.auth.path, 0o700); err != nil {
		t.Fatal(err)
	}
	res := hostRequestOverHTTPS(t, api, http.MethodPost, "/api/host/remote-control", `{"enabled":true}`)
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("failed trust-store write returned %d, wanted 500", res.Code)
	}
	if api.auth.remoteEnabled() {
		t.Fatal("remote control became enabled in memory after its trust-store write failed")
	}
}


func TestEveryRemoteAPIRequiresAnApprovedController(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/state"},
		{http.MethodPost, "/api/settings"},
		{http.MethodPost, "/api/command"},
		{http.MethodGet, "/api/sounds"},
		{http.MethodPost, "/api/sounds"},
		{http.MethodDelete, "/api/sounds/example.wav"},
		{http.MethodPost, "/api/update/check"},
		{http.MethodGet, "/api/update/status"},
		{http.MethodPost, "/api/update/install"},
	}
	for _, test := range cases {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			req := httptest.NewRequest(test.method, "https://fartclock.local:47821"+test.path, strings.NewReader("{}"))
			req.RemoteAddr = "192.0.2.20:45678"
			res := httptest.NewRecorder()
			api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})).ServeHTTP(res, req)
			if res.Code != http.StatusUnauthorized {
				t.Fatalf("%s %s returned %d without a controller credential, wanted 401", test.method, test.path, res.Code)
			}
		})
	}
}

func TestAPIResponsesAreNotCached(t *testing.T) {
	api := newPairingTestServer(t)
	res := hostRequest(t, api, http.MethodGet, "/api/state", "")
	if res.Code != http.StatusOK {
		t.Fatalf("host state request returned %d: %s", res.Code, res.Body.String())
	}
	if got := res.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("API Cache-Control=%q, wanted no-store", got)
	}
}


func TestHostCanCancelApprovedPairingBeforeCredentialIssue(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Wrong tablet")
	if res := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); res.Code != http.StatusOK {
		t.Fatalf("approval failed: %d %s", res.Code, res.Body.String())
	}
	if res := decidePairingForTest(t, api, "/api/host/pairings/deny", requestID); res.Code != http.StatusOK {
		t.Fatalf("host cancellation failed: %d %s", res.Code, res.Body.String())
	}
	if res := completePairingForTest(t, api, requestID); res.Code != http.StatusForbidden {
		t.Fatalf("cancelled pairing completed with status %d, wanted 403", res.Code)
	}
	api.auth.mu.Lock()
	count := len(api.auth.store.Controllers)
	api.auth.mu.Unlock()
	if count != 0 {
		t.Fatalf("cancelled pairing created %d trusted controllers", count)
	}
}


func TestTrustStoreAtomicSaveCanBeReloaded(t *testing.T) {
	api := newPairingTestServer(t)
	now := time.Now().UTC().Truncate(time.Second)
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	api.auth.store.Controllers = []storedController{{
		ID: "00112233445566778899aabbccddeeff",
		Name: "Living room tablet",
		TokenHash: strings.Repeat("a", 64),
		CreatedAt: now,
		ExpiresAt: now.Add(controllerSessionTTL),
	}}
	if err := api.auth.saveLocked(); err != nil {
		api.auth.mu.Unlock()
		t.Fatalf("save controller trust store: %v", err)
	}
	api.auth.mu.Unlock()

	reloaded := newControllerAuth(api.auth.path)
	if reloaded.loadErr != nil {
		t.Fatalf("reload trust store: %v", reloaded.loadErr)
	}
	if !reloaded.remoteEnabled() {
		t.Fatal("remote-control state did not survive a successful store replacement")
	}
	reloaded.mu.Lock()
	defer reloaded.mu.Unlock()
	if len(reloaded.store.Controllers) != 1 || reloaded.store.Controllers[0].Name != "Living room tablet" {
		t.Fatalf("reloaded controller list is incorrect: %#v", reloaded.store.Controllers)
	}
	entries, err := os.ReadDir(filepath.Dir(api.auth.path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".controllers-") && strings.HasSuffix(entry.Name(), ".tmp") {
			t.Fatalf("temporary trust-store file was left behind: %s", entry.Name())
		}
	}
}

func TestAtomicTrustStoreWritePreservesExistingTargetOnFailure(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "controllers.json")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(marker, []byte("preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeTrustStoreAtomically(target, []byte(`{"version":1}`)); err == nil {
		t.Fatal("replacing a directory with a trust-store file should fail")
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "preserve" {
		t.Fatalf("failed atomic replacement damaged the existing target: %q, %v", data, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".controllers-") && strings.HasSuffix(entry.Name(), ".tmp") {
			t.Fatalf("failed atomic write left temporary file %s", entry.Name())
		}
	}
}

func TestTrustStoreRejectsDuplicateControllerIDsAndHashes(t *testing.T) {
	for _, duplicateField := range []string{"id", "hash"} {
		t.Run(duplicateField, func(t *testing.T) {
			dir := t.TempDir()
			now := time.Now().UTC()
			controllers := []storedController{
				{ID: "00112233445566778899aabbccddeeff", Name: "Tablet", TokenHash: strings.Repeat("a", 64), CreatedAt: now, ExpiresAt: now.Add(time.Hour)},
				{ID: "ffeeddccbbaa99887766554433221100", Name: "Laptop", TokenHash: strings.Repeat("b", 64), CreatedAt: now, ExpiresAt: now.Add(time.Hour)},
			}
			if duplicateField == "id" {
				controllers[1].ID = controllers[0].ID
			} else {
				controllers[1].TokenHash = controllers[0].TokenHash
			}
			store := controllerStore{Version: 1, RemoteControlEnabled: true, Controllers: controllers}
			data, err := json.Marshal(store)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "controllers.json")
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			loaded := newControllerAuth(path)
			if loaded.loadErr == nil || loaded.remoteEnabled() {
				t.Fatal("duplicate trust entries should fail closed")
			}
		})
	}
}


func expiredControllerFixtures(count int) []storedController {
	expiredAt := time.Now().Add(-time.Hour)
	controllers := make([]storedController, 0, count)
	for i := 0; i < count; i++ {
		controllers = append(controllers, storedController{
			ID: fmt.Sprintf("%032x", i+1),
			Name: fmt.Sprintf("Expired device %d", i+1),
			TokenHash: fmt.Sprintf("%064x", i+1),
			CreatedAt: expiredAt.Add(-24 * time.Hour),
			ExpiresAt: expiredAt,
		})
	}
	return controllers
}

func TestExpiredControllersArePrunedBeforeNewPairing(t *testing.T) {
	api := newPairingTestServer(t)
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	api.auth.store.Controllers = expiredControllerFixtures(maxTrustedControllers)
	if err := api.auth.saveLocked(); err != nil {
		api.auth.mu.Unlock()
		t.Fatal(err)
	}
	api.auth.mu.Unlock()

	requestID := requestPairingForTest(t, api, "192.0.2.20", "New tablet")
	if approved := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); approved.Code != http.StatusOK {
		t.Fatalf("approval with expired devices present returned %d: %s", approved.Code, approved.Body.String())
	}
	completed := completePairingForTest(t, api, requestID)
	if completed.Code != http.StatusOK {
		t.Fatalf("pairing completion returned %d: %s", completed.Code, completed.Body.String())
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.store.Controllers) != 1 || api.auth.store.Controllers[0].Name != "New tablet" {
		t.Fatalf("expired devices were not pruned before creating a new controller: %#v", api.auth.store.Controllers)
	}
	reloaded := newControllerAuth(api.auth.path)
	if reloaded.loadErr != nil || len(reloaded.store.Controllers) != 1 {
		t.Fatalf("persisted trust store did not contain only the new device: %v (%d entries)", reloaded.loadErr, len(reloaded.store.Controllers))
	}
}

func TestHostDevicesPrunesExpiredControllers(t *testing.T) {
	api := newPairingTestServer(t)
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	api.auth.store.Controllers = expiredControllerFixtures(1)
	if err := api.auth.saveLocked(); err != nil {
		api.auth.mu.Unlock()
		t.Fatal(err)
	}
	api.auth.mu.Unlock()

	res := hostRequest(t, api, http.MethodGet, "/api/host/devices", "")
	if res.Code != http.StatusOK {
		t.Fatalf("device list returned %d: %s", res.Code, res.Body.String())
	}
	var response struct {
		Controllers []publicController `json:"controllers"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Controllers) != 0 {
		t.Fatalf("expired controller remained visible: %#v", response.Controllers)
	}
	reloaded := newControllerAuth(api.auth.path)
	if reloaded.loadErr != nil || len(reloaded.store.Controllers) != 0 {
		t.Fatalf("expired controller remained in persisted trust store: %v (%d entries)", reloaded.loadErr, len(reloaded.store.Controllers))
	}
}

func TestExpiredControllerPruneFailureBlocksPairingWithoutLosingMemoryState(t *testing.T) {
	api := newPairingTestServer(t)
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	api.auth.store.Controllers = expiredControllerFixtures(maxTrustedControllers)
	api.auth.mu.Unlock()
	// A directory at the trust-store filename makes atomic replacement fail.
	if err := os.Mkdir(api.auth.path, 0o700); err != nil {
		t.Fatal(err)
	}
	requestID := requestPairingForTest(t, api, "192.0.2.20", "New tablet")
	approved := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID)
	if approved.Code != http.StatusInternalServerError {
		t.Fatalf("approval with an unwritable trust store returned %d, wanted 500: %s", approved.Code, approved.Body.String())
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.store.Controllers) != maxTrustedControllers {
		t.Fatalf("failed prune should restore the prior in-memory store, got %d entries", len(api.auth.store.Controllers))
	}
	if api.auth.pending[requestID].Status != "pending" {
		t.Fatal("failed approval should leave the pairing request pending for a retry")
	}
}


func TestRevokeAllRejectsMalformedOrUnexpectedBody(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Keep this device")
	if approved := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); approved.Code != http.StatusOK {
		t.Fatalf("approval failed: %d %s", approved.Code, approved.Body.String())
	}
	if complete := completePairingForTest(t, api, requestID); complete.Code != http.StatusOK {
		t.Fatalf("pairing failed: %d %s", complete.Code, complete.Body.String())
	}
	api.auth.mu.Lock()
	before := len(api.auth.store.Controllers)
	api.auth.mu.Unlock()
	for _, body := range []string{"", `{"unexpected":true}`, `{}{}`} {
		res := hostRequest(t, api, http.MethodPost, "/api/host/devices/revoke-all", body)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("malformed revoke-all body %q returned %d, wanted 400", body, res.Code)
		}
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.store.Controllers) != before {
		t.Fatal("malformed revoke-all request changed the trusted-device list")
	}
}


func TestPairingStatusPollingIsRateLimitedWithoutExpiringRequest(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Polling device")
	for i := 0; i < maxPairingPollsPerWindow; i++ {
		res := completePairingForTest(t, api, requestID)
		if res.Code != http.StatusAccepted {
			t.Fatalf("poll %d returned %d, wanted pending 202: %s", i+1, res.Code, res.Body.String())
		}
	}
	limited := completePairingForTest(t, api, requestID)
	if limited.Code != http.StatusTooManyRequests {
		t.Fatalf("poll after the limit returned %d, wanted 429: %s", limited.Code, limited.Body.String())
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if api.auth.pending[requestID] == nil || api.auth.pending[requestID].Status != "pending" {
		t.Fatal("rate-limited polling should not consume or deny the pending pairing request")
	}
}


func TestTrustStoreResetRejectsMalformedPayloadBeforeResetting(t *testing.T) {
	api := newPairingTestServer(t)
	if err := os.WriteFile(api.auth.path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	api.auth = newControllerAuth(api.auth.path)
	if api.auth.loadErr == nil {
		t.Fatal("test trust store should be corrupt before reset")
	}
	for _, body := range []string{`{"unknown":true}`, `{}{}`, strings.Repeat("x", (4<<10)+1)} {
		res := hostRequest(t, api, http.MethodPost, "/api/host/reset", body)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("malformed trust reset body returned %d, wanted 400: %s", res.Code, res.Body.String())
		}
		if api.auth.loadErr == nil {
			t.Fatal("invalid reset request cleared the trust-store error")
		}
	}
	res := hostRequest(t, api, http.MethodPost, "/api/host/reset", `{}`)
	if res.Code != http.StatusOK {
		t.Fatalf("valid trust-store reset returned %d: %s", res.Code, res.Body.String())
	}
	if api.auth.loadErr != nil || api.auth.remoteEnabled() {
		t.Fatal("valid reset should clear the storage error and leave remote control disabled")
	}
}


func TestTrustStoreResetClearsApprovalsPendingPairingsAndHeartbeats(t *testing.T) {
	api := newPairingTestServer(t)
	now := time.Now()
	api.auth.mu.Lock()
	api.auth.store = controllerStore{
		Version:              1,
		RemoteControlEnabled: true,
		Controllers: []storedController{{
			ID:         "0123456789abcdef0123456789abcdef",
			Name:       "Kitchen tablet",
			TokenHash:  strings.Repeat("a", 64),
			CreatedAt:  now,
			LastSeenAt: now,
			ExpiresAt:  now.Add(24 * time.Hour),
		}},
	}
	if err := api.auth.saveLocked(); err != nil {
		api.auth.mu.Unlock()
		t.Fatalf("save initial trust store: %v", err)
	}
	api.auth.loadErr = fmt.Errorf("simulated unreadable trust data")
	api.auth.pending = map[string]*pendingPairing{
		"pending-request":  {ID: "pending-request", Status: "pending"},
		"approved-request": {ID: "approved-request", Status: "approved", Token: "temporary-token"},
	}
	api.auth.heartbeats = map[string]time.Time{
		"0123456789abcdef0123456789abcdef": now,
	}
	api.auth.mu.Unlock()

	res := hostRequest(t, api, http.MethodPost, "/api/host/reset", `{}`)
	if res.Code != http.StatusOK {
		t.Fatalf("trust-store reset returned %d: %s", res.Code, res.Body.String())
	}

	api.auth.mu.Lock()
	if api.auth.loadErr != nil || api.auth.store.RemoteControlEnabled || len(api.auth.store.Controllers) != 0 {
		t.Fatalf("reset left trust data enabled or present: loadErr=%v store=%#v", api.auth.loadErr, api.auth.store)
	}
	if len(api.auth.pending) != 0 || len(api.auth.heartbeats) != 0 {
		t.Fatalf("reset retained pending or live state: pending=%d heartbeats=%d", len(api.auth.pending), len(api.auth.heartbeats))
	}
	api.auth.mu.Unlock()

	data, err := os.ReadFile(api.auth.path)
	if err != nil {
		t.Fatal(err)
	}
	var persisted controllerStore
	if err := json.Unmarshal(data, &persisted); err != nil {
		t.Fatalf("decode reset trust store: %v", err)
	}
	if persisted.Version != 1 || persisted.RemoteControlEnabled || len(persisted.Controllers) != 0 {
		t.Fatalf("persisted trust store was not empty and disabled after reset: %#v", persisted)
	}
}

func TestLogoutRejectsUnexpectedBody(t *testing.T) {
	api := newPairingTestServer(t)
	res := hostRequest(t, api, http.MethodPost, "/api/logout", `{}`)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("logout with an unexpected body returned %d, wanted 400", res.Code)
	}
	if cookies := res.Result().Cookies(); len(cookies) != 0 {
		t.Fatalf("invalid logout request unexpectedly changed the controller cookie: %#v", cookies)
	}
}


func TestTrustStoreRejectsOversizedFileBeforeDecoding(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "controllers.json")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), maxTrustStoreBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded := newControllerAuth(path)
	if loaded.loadErr == nil || loaded.remoteEnabled() {
		t.Fatal("oversized controller trust store should fail closed")
	}
}

func TestTrustStoreRejectsInvalidControllerTimestamps(t *testing.T) {
	now := time.Now().UTC()
	cases := []struct {
		name string
		edit func(*storedController)
	}{
		{"missing creation time", func(c *storedController) { c.CreatedAt = time.Time{} }},
		{"expiry before creation", func(c *storedController) { c.ExpiresAt = c.CreatedAt.Add(-time.Second) }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			controller := storedController{
				ID: "00112233445566778899aabbccddeeff",
				Name: "Tablet",
				TokenHash: strings.Repeat("a", 64),
				CreatedAt: now,
				ExpiresAt: now.Add(time.Hour),
			}
			test.edit(&controller)
			store := controllerStore{Version: 1, RemoteControlEnabled: true, Controllers: []storedController{controller}}
			data, err := json.Marshal(store)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "controllers.json")
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			loaded := newControllerAuth(path)
			if loaded.loadErr == nil || loaded.remoteEnabled() {
				t.Fatal("invalid controller timestamps should fail closed")
			}
		})
	}
}


func createTrustedControllerForTest(t *testing.T, api *Server, remoteIP, name string) (string, *http.Cookie) {
	t.Helper()
	requestID := requestPairingForTest(t, api, remoteIP, name)
	if approved := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); approved.Code != http.StatusOK {
		t.Fatalf("approval returned %d: %s", approved.Code, approved.Body.String())
	}
	completed := completePairingForTest(t, api, requestID)
	if completed.Code != http.StatusOK || len(completed.Result().Cookies()) != 1 {
		t.Fatalf("pairing completion returned %d: %s", completed.Code, completed.Body.String())
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.store.Controllers) == 0 {
		t.Fatal("pairing did not persist a trusted controller")
	}
	return api.auth.store.Controllers[len(api.auth.store.Controllers)-1].ID, completed.Result().Cookies()[0]
}

func TestConcurrentRevocationIsSerializedAndInvalidatesCredential(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	controllerID, cookie := createTrustedControllerForTest(t, api, "192.0.2.20", "Concurrent tablet")
	body, _ := json.Marshal(revokeControllerBody{ControllerID: controllerID})

	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := hostRequest(t, api, http.MethodPost, "/api/host/devices/revoke", string(body))
			statuses <- res.Code
		}()
	}
	wg.Wait()
	close(statuses)

	successes, missing := 0, 0
	for code := range statuses {
		switch code {
		case http.StatusOK:
			successes++
		case http.StatusNotFound:
			missing++
		default:
			t.Fatalf("concurrent revoke returned unexpected status %d", code)
		}
	}
	if successes != 1 || missing != 1 {
		t.Fatalf("concurrent revocations: %d succeeded and %d returned not found; wanted one of each", successes, missing)
	}
	if res := runRemoteAuthGate(api, cookie); res.Code != http.StatusUnauthorized {
		t.Fatalf("controller credential remained valid after concurrent revocation: %d", res.Code)
	}
	reloaded := newControllerAuth(api.auth.path)
	if reloaded.loadErr != nil || len(reloaded.store.Controllers) != 0 {
		t.Fatalf("revocation did not persist: load error=%v, controllers=%d", reloaded.loadErr, len(reloaded.store.Controllers))
	}
}

func TestRevocationPersistenceFailuresRestoreTrustedController(t *testing.T) {
	for _, route := range []string{"/api/host/devices/revoke", "/api/host/devices/revoke-all"} {
		t.Run(route, func(t *testing.T) {
			api := newPairingTestServer(t)
			enableRemoteControlForTest(t, api)
			controllerID, cookie := createTrustedControllerForTest(t, api, "192.0.2.20", "Keep tablet")
			api.auth.mu.Lock()
			api.auth.heartbeats[controllerID] = time.Now().UTC()
			api.auth.mu.Unlock()
			if err := os.Remove(api.auth.path); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(api.auth.path, 0o700); err != nil {
				t.Fatal(err)
			}
			body := `{}`
			if route == "/api/host/devices/revoke" {
				encoded, err := json.Marshal(revokeControllerBody{ControllerID: controllerID})
				if err != nil {
					t.Fatal(err)
				}
				body = string(encoded)
			}
			res := hostRequest(t, api, http.MethodPost, route, body)
			if res.Code != http.StatusInternalServerError {
				t.Fatalf("revocation with an unwritable trust store returned %d, wanted 500: %s", res.Code, res.Body.String())
			}
			api.auth.mu.Lock()
			remaining := len(api.auth.store.Controllers)
			api.auth.mu.Unlock()
			if remaining != 1 {
				t.Fatalf("failed persistence changed in-memory trusted-device count to %d, wanted 1", remaining)
			}
			if states := readHeartbeatDeviceStates(t, api); !states[controllerID] {
				t.Fatalf("failed persistence incorrectly cleared the controller's live session: %#v", states)
			}
			if auth := runRemoteAuthGate(api, cookie); auth.Code != http.StatusNoContent {
				t.Fatalf("failed persistence invalidated the original credential: %d %s", auth.Code, auth.Body.String())
			}
		})
	}
}


func TestUnknownAndWrongSourcePairingIDsHaveIndistinguishableResponses(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	validID := requestPairingForTest(t, api, "192.0.2.20", "Bound device")

	request := func(id, remoteIP string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(pairingCompletionBody{RequestID: id})
		req := httptest.NewRequest(http.MethodPost, "https://fartclock.local:47821/api/pair/complete", strings.NewReader(string(body)))
		req.RemoteAddr = remoteIP + ":45678"
		res := httptest.NewRecorder()
		api.pairComplete(res, req)
		return res
	}
	wrongSource := request(validID, "192.0.2.99")
	unknownID := request(strings.Repeat("f", 64), "192.0.2.99")
	if wrongSource.Code != unknownID.Code || wrongSource.Body.String() != unknownID.Body.String() {
		t.Fatalf("pairing ID existence leaked: wrong-source=%d %q, unknown=%d %q",
			wrongSource.Code, wrongSource.Body.String(), unknownID.Code, unknownID.Body.String())
	}
	if wrongSource.Code != http.StatusGone {
		t.Fatalf("uniform invalid pairing response returned %d, wanted 410", wrongSource.Code)
	}
}


func TestDisablingRemoteControlCancelsApprovedButUnclaimedPairing(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Approved but not claimed")
	if approved := decidePairingForTest(t, api, "/api/host/pairings/approve", requestID); approved.Code != http.StatusOK {
		t.Fatalf("host approval returned %d: %s", approved.Code, approved.Body.String())
	}
	disabled := hostRequest(t, api, http.MethodPost, "/api/host/remote-control", "{\"enabled\":false}")
	if disabled.Code != http.StatusOK {
		t.Fatalf("remote-control disable returned %d: %s", disabled.Code, disabled.Body.String())
	}
	enableRemoteControlForTest(t, api)
	completion := completePairingForTest(t, api, requestID)
	if completion.Code != http.StatusForbidden || len(completion.Result().Cookies()) != 0 {
		t.Fatalf("previously approved request was claimable after disable/re-enable: %d %s", completion.Code, completion.Body.String())
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.store.Controllers) != 0 {
		t.Fatalf("cancelled approval created %d trusted devices", len(api.auth.store.Controllers))
	}
	if pending := api.auth.pending[requestID]; pending != nil && pending.Token != "" {
		t.Fatal("remote-control disable did not clear the unclaimed pairing credential")
	}
}


func TestNewlyPairedControllerStartsWithLastSeenTimestamp(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	_, _ = createTrustedControllerForTest(t, api, "192.0.2.20", "Recently paired")
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.store.Controllers) != 1 || api.auth.store.Controllers[0].LastSeenAt.IsZero() {
		t.Fatal("newly paired controller should have an initial last-seen timestamp")
	}
}


func sendLogoutForTest(t *testing.T, api *Server, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:47821/api/logout", nil)
	req.RemoteAddr = "127.0.0.1:45678"
	req.Header.Set("Origin", "http://127.0.0.1:47821")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	return res
}

func TestLogoutRevokesCurrentControllerCredential(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	_, cookie := createTrustedControllerForTest(t, api, "192.0.2.20", "Browser to forget")

	if before := runRemoteAuthGate(api, cookie); before.Code != http.StatusNoContent {
		t.Fatalf("controller did not authenticate before logout: %d %s", before.Code, before.Body.String())
	}
	res := sendLogoutForTest(t, api, cookie)
	if res.Code != http.StatusOK {
		t.Fatalf("logout returned %d: %s", res.Code, res.Body.String())
	}
	cookies := res.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != controllerCookieName || cookies[0].MaxAge >= 0 {
		t.Fatalf("logout did not expire the controller cookie: %#v", cookies)
	}
	if after := runRemoteAuthGate(api, cookie); after.Code != http.StatusUnauthorized {
		t.Fatalf("logged-out controller credential remained valid: %d %s", after.Code, after.Body.String())
	}
	reloaded := newControllerAuth(api.auth.path)
	if reloaded.loadErr != nil || len(reloaded.store.Controllers) != 0 {
		t.Fatalf("logout was not persisted: load error=%v, controllers=%d", reloaded.loadErr, len(reloaded.store.Controllers))
	}
}

func TestLogoutPersistenceFailureKeepsControllerAndCookie(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	_, cookie := createTrustedControllerForTest(t, api, "192.0.2.20", "Do not forget yet")

	if err := os.Remove(api.auth.path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(api.auth.path, 0o700); err != nil {
		t.Fatal(err)
	}
	res := sendLogoutForTest(t, api, cookie)
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("logout with an unwritable trust store returned %d, wanted 500: %s", res.Code, res.Body.String())
	}
	if cookies := res.Result().Cookies(); len(cookies) != 0 {
		t.Fatalf("failed logout unexpectedly cleared the controller cookie: %#v", cookies)
	}
	api.auth.mu.Lock()
	remaining := len(api.auth.store.Controllers)
	api.auth.mu.Unlock()
	if remaining != 1 {
		t.Fatalf("failed logout changed in-memory controller count to %d, wanted 1", remaining)
	}
	if auth := runRemoteAuthGate(api, cookie); auth.Code != http.StatusNoContent {
		t.Fatalf("failed logout invalidated the still-persisted controller session: %d %s", auth.Code, auth.Body.String())
	}
}


func TestLastSeenSaveFailureDoesNotChangeInMemoryTimestamp(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	_, cookie := createTrustedControllerForTest(t, api, "192.0.2.20", "Last seen rollback")
	oldLastSeen := time.Now().Add(-2 * time.Minute).UTC().Truncate(time.Second)

	api.auth.mu.Lock()
	api.auth.store.Controllers[0].LastSeenAt = oldLastSeen
	if err := api.auth.saveLocked(); err != nil {
		api.auth.mu.Unlock()
		t.Fatal(err)
	}
	api.auth.mu.Unlock()

	if err := os.Remove(api.auth.path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(api.auth.path, 0o700); err != nil {
		t.Fatal(err)
	}
	if res := runRemoteAuthGate(api, cookie); res.Code != http.StatusNoContent {
		t.Fatalf("metadata persistence failure should not deny a valid controller: %d %s", res.Code, res.Body.String())
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if got := api.auth.store.Controllers[0].LastSeenAt; !got.Equal(oldLastSeen) {
		t.Fatalf("in-memory LastSeenAt=%s after failed write, wanted unchanged %s", got, oldLastSeen)
	}
}


func TestApprovedPairingsReserveRemainingControllerSlots(t *testing.T) {
	api := newPairingTestServer(t)
	now := time.Now().UTC()
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	for i := 0; i < maxTrustedControllers-1; i++ {
		api.auth.store.Controllers = append(api.auth.store.Controllers, storedController{
			ID: fmt.Sprintf("%032x", i+1),
			Name: fmt.Sprintf("Existing device %d", i+1),
			TokenHash: fmt.Sprintf("%064x", i+1),
			CreatedAt: now.Add(-time.Hour),
			LastSeenAt: now.Add(-time.Minute),
			ExpiresAt: now.Add(24 * time.Hour),
		})
	}
	if err := api.auth.saveLocked(); err != nil {
		api.auth.mu.Unlock()
		t.Fatal(err)
	}
	api.auth.mu.Unlock()

	firstID := requestPairingForTest(t, api, "192.0.2.20", "Final slot device")
	secondID := requestPairingForTest(t, api, "192.0.2.20", "Extra device")
	if approved := decidePairingForTest(t, api, "/api/host/pairings/approve", firstID); approved.Code != http.StatusOK {
		t.Fatalf("first approval for the last available slot returned %d: %s", approved.Code, approved.Body.String())
	}
	if approved := decidePairingForTest(t, api, "/api/host/pairings/approve", secondID); approved.Code != http.StatusConflict {
		t.Fatalf("second approval should respect the outstanding reservation; got %d: %s", approved.Code, approved.Body.String())
	}
	if waiting := completePairingForTest(t, api, secondID); waiting.Code != http.StatusAccepted {
		t.Fatalf("unapproved second request should remain pending, got %d: %s", waiting.Code, waiting.Body.String())
	}
	if completed := completePairingForTest(t, api, firstID); completed.Code != http.StatusOK {
		t.Fatalf("approved final-slot pairing failed to complete: %d: %s", completed.Code, completed.Body.String())
	}

	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	if len(api.auth.store.Controllers) != maxTrustedControllers {
		t.Fatalf("trusted controller count=%d, wanted max %d", len(api.auth.store.Controllers), maxTrustedControllers)
	}
	if pending := api.auth.pending[secondID]; pending == nil || pending.Status != "pending" || pending.Token != "" {
		t.Fatal("rejected approval should not reserve a slot or issue a credential")
	}
}


func TestConcurrentDifferentPairingApprovalsCannotOverbookFinalSlot(t *testing.T) {
	api := newPairingTestServer(t)
	now := time.Now().UTC()
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	for i := 0; i < maxTrustedControllers-1; i++ {
		api.auth.store.Controllers = append(api.auth.store.Controllers, storedController{
			ID: fmt.Sprintf("%032x", i+1),
			Name: fmt.Sprintf("Existing device %d", i+1),
			TokenHash: fmt.Sprintf("%064x", i+1),
			CreatedAt: now.Add(-time.Hour),
			LastSeenAt: now.Add(-time.Minute),
			ExpiresAt: now.Add(24 * time.Hour),
		})
	}
	if err := api.auth.saveLocked(); err != nil {
		api.auth.mu.Unlock()
		t.Fatal(err)
	}
	api.auth.mu.Unlock()

	requestIDs := []string{
		requestPairingForTest(t, api, "192.0.2.20", "Concurrent final slot A"),
		requestPairingForTest(t, api, "192.0.2.20", "Concurrent final slot B"),
	}
	type result struct {
		code int
		body string
	}
	results := make(chan result, len(requestIDs))
	var wg sync.WaitGroup
	for _, requestID := range requestIDs {
		body, _ := json.Marshal(pairingDecisionBody{RequestID: requestID})
		wg.Add(1)
		go func(body string) {
			defer wg.Done()
			res := hostRequest(t, api, http.MethodPost, "/api/host/pairings/approve", body)
			results <- result{code: res.Code, body: res.Body.String()}
		}(string(body))
	}
	wg.Wait()
	close(results)

	approved, full := 0, 0
	for result := range results {
		switch result.code {
		case http.StatusOK:
			approved++
		case http.StatusConflict:
			full++
		default:
			t.Fatalf("concurrent approval returned %d: %s", result.code, result.body)
		}
	}
	if approved != 1 || full != 1 {
		t.Fatalf("concurrent final-slot approvals: approved=%d full=%d, wanted exactly one each", approved, full)
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	reservations := api.approvedPairingReservationsLocked("", time.Now())
	if reservations != 1 {
		t.Fatalf("pending approved reservations=%d, wanted exactly 1", reservations)
	}
	if len(api.auth.store.Controllers)+reservations != maxTrustedControllers {
		t.Fatalf("controller slots are over/under-booked: controllers=%d reservations=%d limit=%d",
			len(api.auth.store.Controllers), reservations, maxTrustedControllers)
	}
}


func TestPairingResponseIncludesRelativeExpiryForRemoteClockSkew(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	body, _ := json.Marshal(pairingRequestBody{Name: "Clock-skew tablet"})
	req := httptest.NewRequest(http.MethodPost, "https://fartclock.local:47821/api/pair/request", strings.NewReader(string(body)))
	req.RemoteAddr = "192.0.2.44:45678"
	req.TLS = testPairingTLSState(t)
	res := httptest.NewRecorder()
	api.pairRequest(res, req)
	if res.Code != http.StatusAccepted {
		t.Fatalf("pair request returned %d: %s", res.Code, res.Body.String())
	}
	var response struct {
		RequestID   string    `json:"requestId"`
		ExpiresAt   time.Time `json:"expiresAt"`
		ExpiresInMS int64     `json:"expiresInMs"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.RequestID == "" || response.ExpiresAt.IsZero() {
		t.Fatalf("pairing response omitted request identity or absolute expiry: %s", res.Body.String())
	}
	if response.ExpiresInMS <= 0 || response.ExpiresInMS > pairingRequestTTL.Milliseconds() {
		t.Fatalf("relative expiry %d ms outside the valid request window", response.ExpiresInMS)
	}
	absoluteRemaining := time.Until(response.ExpiresAt).Milliseconds()
	if delta := absoluteRemaining - response.ExpiresInMS; delta < -100 || delta > 100 {
		t.Fatalf("relative expiry disagrees with absolute expiry by %d ms", delta)
	}
}

func TestHostManagementRequiresLocalhostURLAndLoopbackClient(t *testing.T) {
	api := newPairingTestServer(t)

	tests := []struct {
		name       string
		host       string
		remoteAddr string
		wantStatus int
	}{
		{
			name:       "host tray opens localhost",
			host:       "localhost:47821",
			remoteAddr: "127.0.0.1:45678",
			wantStatus: http.StatusOK,
		},
		{
			name:       "loopback client using advertised hostname is remote",
			host:       "fartclock-0123456789ab.local:47821",
			remoteAddr: "127.0.0.1:45678",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "LAN client cannot claim localhost host header",
			host:       "localhost:47821",
			remoteAddr: "192.0.2.25:45678",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "LAN client using advertised hostname is remote",
			host:       "fartclock-0123456789ab.local:47821",
			remoteAddr: "192.0.2.25:45678",
			wantStatus: http.StatusForbidden,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://"+test.host+"/api/host/devices", nil)
			req.RemoteAddr = test.remoteAddr
			res := httptest.NewRecorder()
			api.Handler().ServeHTTP(res, req)
			if res.Code != test.wantStatus {
				t.Fatalf("host-management request returned %d, wanted %d: %s", res.Code, test.wantStatus, res.Body.String())
			}
		})
	}
}


func TestHostStartupPreferenceCanBeReadAndChanged(t *testing.T) {
	api := newPairingTestServer(t)
	enabled := true
	api.SetStartupControl(
		func() (bool, error) { return enabled, nil },
		func(value bool) error { enabled = value; return nil },
	)

	read := hostRequest(t, api, http.MethodGet, "/api/host/startup", "")
	if read.Code != http.StatusOK {
		t.Fatalf("read startup preference returned %d: %s", read.Code, read.Body.String())
	}
	var initial struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(read.Body.Bytes(), &initial); err != nil || !initial.Enabled {
		t.Fatalf("initial startup preference = %#v, %v; want enabled", initial, err)
	}

	for _, requested := range []bool{false, true} {
		body := fmt.Sprintf(`{"enabled":%t}`, requested)
		changed := hostRequest(t, api, http.MethodPost, "/api/host/startup", body)
		if changed.Code != http.StatusOK {
			t.Fatalf("set startup preference to %t returned %d: %s", requested, changed.Code, changed.Body.String())
		}
		var response struct {
			OK      bool `json:"ok"`
			Enabled bool `json:"enabled"`
		}
		if err := json.Unmarshal(changed.Body.Bytes(), &response); err != nil { t.Fatal(err) }
		if !response.OK || response.Enabled != requested || enabled != requested {
			t.Fatalf("set startup preference to %t returned %#v and stored %t", requested, response, enabled)
		}
	}
}

func TestHostStartupPreferenceRejectsInvalidMethodsAndBodies(t *testing.T) {
	api := newPairingTestServer(t)
	enabled := true
	api.SetStartupControl(
		func() (bool, error) { return enabled, nil },
		func(value bool) error { enabled = value; return nil },
	)
	for _, test := range []struct { name, method, body string; want int }{
		{"missing enabled", http.MethodPost, `{}`, http.StatusBadRequest},
		{"invalid JSON", http.MethodPost, `{"enabled":`, http.StatusBadRequest},
		{"unknown field", http.MethodPost, `{"enabled":false,"other":true}`, http.StatusBadRequest},
		{"wrong method", http.MethodPut, `{"enabled":false}`, http.StatusMethodNotAllowed},
	} {
		t.Run(test.name, func(t *testing.T) {
			res := hostRequest(t, api, test.method, "/api/host/startup", test.body)
			if res.Code != test.want { t.Fatalf("startup request returned %d, want %d: %s", res.Code, test.want, res.Body.String()) }
			if !enabled { t.Fatal("invalid request unexpectedly changed the startup preference") }
		})
	}
}

func TestHostStartupPreferenceRejectsRemoteRequests(t *testing.T) {
	api := newPairingTestServer(t)
	api.SetStartupControl(
		func() (bool, error) { return true, nil },
		func(bool) error { return nil },
	)
	req := httptest.NewRequest(http.MethodGet, "https://fartclock.local:47821/api/host/startup", nil)
	req.RemoteAddr = "192.0.2.20:45678"
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("remote startup-preference request returned %d, want 403: %s", res.Code, res.Body.String())
	}
}

func TestPairCancelRequiresTLSAndOnlyCancelsTheRequestingIP(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	requestID := requestPairingForTest(t, api, "192.0.2.20", "Villain desktop")

	cancel := func(remoteIP, scheme string, withTLS bool) *httptest.ResponseRecorder {
		body, _ := json.Marshal(pairingCompletionBody{RequestID: requestID})
		req := httptest.NewRequest(http.MethodPost, scheme+"://fartclock.local:"+strconv.Itoa(config.DefaultHTTPSPort)+"/api/pair/cancel", bytes.NewReader(body))
		req.RemoteAddr = remoteIP + ":45678"
		if withTLS {
			req.TLS = testPairingTLSState(t)
		}
		res := httptest.NewRecorder()
		api.pairCancel(res, req)
		return res
	}

	plainHTTP := cancel("192.0.2.20", "http", false)
	if plainHTTP.Code != http.StatusForbidden {
		t.Fatalf("plain HTTP cancellation returned %d, wanted 403: %s", plainHTTP.Code, plainHTTP.Body.String())
	}
	api.auth.mu.Lock()
	stillPending := api.auth.pending[requestID] != nil
	api.auth.mu.Unlock()
	if !stillPending {
		t.Fatal("plain HTTP cancellation removed the pending request")
	}

	otherIP := cancel("192.0.2.21", "https", true)
	if otherIP.Code != http.StatusGone {
		t.Fatalf("different source IP cancellation returned %d, wanted 410: %s", otherIP.Code, otherIP.Body.String())
	}
	api.auth.mu.Lock()
	stillPending = api.auth.pending[requestID] != nil
	api.auth.mu.Unlock()
	if !stillPending {
		t.Fatal("a different source IP cancelled the pending request")
	}

	owner := cancel("192.0.2.20", "https", true)
	if owner.Code != http.StatusOK {
		t.Fatalf("request owner cancellation returned %d, wanted 200: %s", owner.Code, owner.Body.String())
	}
	api.auth.mu.Lock()
	_, stillPending = api.auth.pending[requestID]
	api.auth.mu.Unlock()
	if stillPending {
		t.Fatal("request owner cancellation did not remove the pending request")
	}

	repeated := cancel("192.0.2.20", "https", true)
	if repeated.Code != http.StatusOK {
		t.Fatalf("repeated cancellation returned %d, wanted idempotent 200: %s", repeated.Code, repeated.Body.String())
	}
}



func TestHostCanRenameTrustedControllerWithoutChangingCredential(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	controllerID, cookie := createTrustedControllerForTest(t, api, "192.0.2.20", "Old tablet name")

	api.auth.mu.Lock()
	before := api.auth.store.Controllers[0]
	api.auth.mu.Unlock()

	body, _ := json.Marshal(renameControllerBody{
		ControllerID: controllerID,
		Name: "Kitchen tablet",
	})
	response := hostRequest(t, api, http.MethodPost, "/api/host/devices/rename", string(body))
	if response.Code != http.StatusOK {
		t.Fatalf("rename returned %d: %s", response.Code, response.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["ok"] != true || payload["name"] != "Kitchen tablet" {
		t.Fatalf("rename response=%#v", payload)
	}

	api.auth.mu.Lock()
	after := api.auth.store.Controllers[0]
	api.auth.mu.Unlock()
	if after.ID != before.ID || after.TokenHash != before.TokenHash ||
		!after.CreatedAt.Equal(before.CreatedAt) || !after.ExpiresAt.Equal(before.ExpiresAt) {
		t.Fatalf("renaming changed controller identity or credentials: before=%#v after=%#v", before, after)
	}
	if after.Name != "Kitchen tablet" {
		t.Fatalf("persisted controller name=%q, want Kitchen tablet", after.Name)
	}

	remote := httptest.NewRequest(http.MethodGet, "https://fartclock.local:47823/api/state", nil)
	remote.RemoteAddr = "192.0.2.20:45678"
	remote.TLS = testPairingTLSState(t)
	remote.AddCookie(cookie)
	access := httptest.NewRecorder()
	api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(access, remote)
	if access.Code != http.StatusNoContent {
		t.Fatalf("renamed controller's existing credential stopped working: %d %s", access.Code, access.Body.String())
	}
}

func TestControllerRenameRejectsInvalidInputAndUnknownDevices(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	controllerID, _ := createTrustedControllerForTest(t, api, "192.0.2.20", "Existing name")
	makeBody := func(id, name string) string {
		body, _ := json.Marshal(renameControllerBody{ControllerID: id, Name: name})
		return string(body)
	}

	cases := []struct {
		name string
		body string
		want int
	}{
		{name: "empty name", body: makeBody(controllerID, "   "), want: http.StatusBadRequest},
		{name: "name too long", body: makeBody(controllerID, strings.Repeat("a", 49)), want: http.StatusBadRequest},
		{name: "unknown device", body: makeBody("00000000000000000000000000000000", "New name"), want: http.StatusNotFound},
		{name: "unknown JSON field", body: "{\"controllerId\":\"" + controllerID + "\",\"name\":\"New name\",\"token\":\"secret\"}", want: http.StatusBadRequest},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			response := hostRequest(t, api, http.MethodPost, "/api/host/devices/rename", test.body)
			if response.Code != test.want {
				t.Fatalf("rename returned %d, want %d: %s", response.Code, test.want, response.Body.String())
			}
		})
	}
}

func TestControllerRenameRollsBackWhenTrustStoreSaveFails(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	controllerID, _ := createTrustedControllerForTest(t, api, "192.0.2.20", "Original name")

	api.auth.mu.Lock()
	originalPath := api.auth.path
	api.auth.path = t.TempDir()
	api.auth.mu.Unlock()

	body, _ := json.Marshal(renameControllerBody{
		ControllerID: controllerID,
		Name: "Unsaved name",
	})
	response := hostRequest(t, api, http.MethodPost, "/api/host/devices/rename", string(body))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("rename save failure returned %d, want 500: %s", response.Code, response.Body.String())
	}
	api.auth.mu.Lock()
	defer api.auth.mu.Unlock()
	api.auth.path = originalPath
	if len(api.auth.store.Controllers) != 1 || api.auth.store.Controllers[0].Name != "Original name" {
		t.Fatalf("failed rename was not rolled back: %#v", api.auth.store.Controllers)
	}
}


func TestControllerRenameEndpointCannotBeUsedRemotely(t *testing.T) {
	api := newPairingTestServer(t)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		req := httptest.NewRequest(method, "https://fartclock.local:47823/api/host/devices/rename", strings.NewReader("{}"))
		req.RemoteAddr = "192.0.2.25:45678"
		req.TLS = testPairingTLSState(t)
		res := httptest.NewRecorder()
		api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})).ServeHTTP(res, req)
		if res.Code != http.StatusForbidden {
			t.Fatalf("remote %s rename request returned %d, want 403", method, res.Code)
		}
	}
}
