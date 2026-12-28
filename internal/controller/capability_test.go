package controller

import (
	"reflect"
	"sort"
	"testing"

	"github.com/blobbyofficial/fartclock/internal/apicapability"
)

func TestVillainLocalRouteSwitchMatchesCapabilityMatrix(t *testing.T) {
	// Keep this list next to the route switch. The parity assertion forces a
	// capability decision whenever an operation is added, removed or renamed.
	registered := []string{
		"/api/local/status",
		"/api/local/startup",
		"/api/local/heartbeat",
		"/api/local/scan",
		"/api/local/select",
		"/api/local/pair/start",
		"/api/local/pair/confirm",
		"/api/local/pair/check",
		"/api/local/pair/cancel",
		"/api/local/disconnect",
		"/api/local/forget",
		"/api/connect",
		"/api/logout",
	}
	want := make([]string, 0)
	for _, policy := range apicapability.Policies(apicapability.SurfaceVillain) {
		if policy.Access != apicapability.AccessControllerLocal {
			t.Fatalf("Villain local route %q has unexpected access class %q", policy.Pattern, policy.Access)
		}
		if policy.Prefix {
			t.Fatalf("unexpected prefix in Villain local route matrix: %#v", policy)
		}
		want = append(want, policy.Pattern)
	}
	sort.Strings(registered)
	sort.Strings(want)
	if !reflect.DeepEqual(registered, want) {
		t.Fatalf("Villain local route switch and capability policies differ.\nregistered: %#v\npolicy: %#v", registered, want)
	}
}

func TestControllerProxyAllowlistMatchesRemoteCapabilityMatrix(t *testing.T) {
	for _, policy := range apicapability.Policies(apicapability.SurfaceVictim) {
		route := policy.Pattern
		if policy.Prefix {
			route += "example.wav"
		}
		for _, method := range policy.Methods {
			want := policy.Access == apicapability.AccessRemoteController && route != "/api/logout"
			if got := allowedControllerRoute(method, route); got != want {
				t.Errorf("allowedControllerRoute(%q, %q)=%t, want %t for policy %#v", method, route, got, want, policy)
			}
		}
	}
}
