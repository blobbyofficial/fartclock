package server

import (
	"reflect"
	"sort"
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
		t.Fatalf("Victim handlers and capability policies differ.
registered: %#v
policy: %#v", got, want)
	}
}
