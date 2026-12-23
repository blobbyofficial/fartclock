package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRemoteHostDashboardExplainsVillainController(t *testing.T) {
	api := newPairingTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "http://localhost:47821/", nil)
	req.RemoteAddr = "192.168.1.25:45678"

	response := httptest.NewRecorder()
	api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })).ServeHTTP(response, req)

	if response.Code != http.StatusForbidden {
		t.Fatalf("remote host dashboard returned %d, want 403: %s", response.Code, response.Body.String())
	}
	for _, expected := range []string{
		"host-only HTTP dashboard",
		"FartClock-Villain.exe",
		"TCP 47823",
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("remote dashboard denial does not explain the Villain route; missing %q in %s", expected, response.Body.String())
		}
	}
}
