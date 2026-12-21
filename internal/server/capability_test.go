package server

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/blobbyofficial/fartclock/internal/apicapability"
)

func TestVictimHandlerRegistryMatchesCapabilityMatrix(t *testing.T) {
	registrations := (&Server{}).apiHandlerRegistrations()
	got := make([]string, 0, len(registrations))
	seen := make(map[string]struct{}, len(registrations))
	for _, registration := range registrations {
		if registration.pattern == "" || registration.handler == nil {
			t.Fatalf("invalid API handler registration: %#v", registration)
		}
		if _, exists := seen[registration.pattern]; exists {
			t.Fatalf("duplicate API handler registration for %q", registration.pattern)
		}
		seen[registration.pattern] = struct{}{}
		got = append(got, registration.pattern)
	}
	want := make([]string, 0)
	for _, policy := range apicapability.Policies(apicapability.SurfaceVictim) {
		want = append(want, policy.Pattern)
	}
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Victim handlers and capability policies differ.\nregistered: %#v\npolicy: %#v", got, want)
	}
}

func TestUnknownRemoteAPIRoutesFailClosed(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)

	req := httptest.NewRequest(http.MethodGet, "https://fartclock.local:47823/api/internal/debug", nil)
	req.RemoteAddr = "127.0.0.1:45678"
	req.Header.Set("Origin", "https://fartclock.local:47823")
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusNotFound {
		t.Fatalf("unlisted remote API route returned %d, want 404: %s", res.Code, res.Body.String())
	}
}

func TestRemotePairingRoutesRequireHTTPS(t *testing.T) {
	api := newPairingTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "http://fartclock.local:47821/api/pair/request", strings.NewReader(`{"name":"test controller"}`))
	req.RemoteAddr = "127.0.0.1:45678"
	req.Header.Set("Origin", "http://fartclock.local:47821")
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("unencrypted remote pairing request returned %d, want 403: %s", res.Code, res.Body.String())
	}
}
