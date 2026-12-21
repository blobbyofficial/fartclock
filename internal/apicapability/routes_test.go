package apicapability

import "testing"

func TestCapabilityPoliciesAreUniqueAndExplicit(t *testing.T) {
	seen := make(map[string]struct{})
	for _, surface := range []Surface{SurfaceVictim, SurfaceVillain} {
		policies := Policies(surface)
		if len(policies) == 0 {
			t.Fatalf("surface %q has no API capability policies", surface)
		}
		for _, policy := range policies {
			key := string(surface) + ":" + policy.Pattern
			if _, exists := seen[key]; exists {
				t.Fatalf("duplicate capability policy for %s", key)
			}
			seen[key] = struct{}{}
			if policy.Pattern == "" || policy.Access == "" || len(policy.Methods) == 0 {
				t.Fatalf("incomplete capability policy: %#v", policy)
			}
			if policy.Prefix && policy.Pattern[len(policy.Pattern)-1] != '/' {
				t.Fatalf("prefix policy must end in slash: %#v", policy)
			}
			methods := make(map[string]struct{})
			for _, method := range policy.Methods {
				if method == "" {
					t.Fatalf("empty method in policy %#v", policy)
				}
				if _, exists := methods[method]; exists {
					t.Fatalf("duplicate method %q in policy %#v", method, policy)
				}
				methods[method] = struct{}{}
			}
		}
	}
}

func TestVictimCapabilityBoundaries(t *testing.T) {
	cases := []struct {
		name   string
		method string
		path   string
		access Access
		want   bool
	}{
		{"remote state read", "GET", "/api/state", AccessRemoteController, true},
		{"remote playback", "POST", "/api/command", AccessRemoteController, true},
		{"remote sound upload", "POST", "/api/sounds", AccessRemoteController, true},
		{"remote sound delete", "DELETE", "/api/sounds/custom.wav", AccessRemoteController, true},
		{"remote logout", "POST", "/api/logout", AccessRemoteController, true},
		{"pairing request is public pairing only", "POST", "/api/pair/request", AccessRemotePairing, true},
		{"connect is public pairing only", "GET", "/api/connect", AccessRemotePairing, true},
		{"host device list is host-only", "GET", "/api/host/devices", AccessHostLocal, true},
		{"host diagnostics is host-only", "GET", "/api/host/diagnostics", AccessHostLocal, true},
		{"host reset is host-only", "POST", "/api/host/reset", AccessHostLocal, true},
		{"wrong method denied", "GET", "/api/command", AccessRemoteController, false},
		{"host route not remotely authenticated", "GET", "/api/host/devices", AccessRemoteController, false},
		{"pairing not controller-proxyable", "POST", "/api/pair/request", AccessRemoteController, false},
		{"unknown endpoint denied", "GET", "/api/host/export-all", AccessHostLocal, false},
		{"unknown remote endpoint denied", "POST", "/api/admin/exec", AccessRemoteController, false},
		{"unmatched prefix denied", "DELETE", "/api/sounds", AccessRemoteController, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := Allows(SurfaceVictim, test.method, test.path, test.access); got != test.want {
				t.Fatalf("Allows(%q, %q, %q, %q)=%t, want %t", SurfaceVictim, test.method, test.path, test.access, got, test.want)
			}
		})
	}
}

func TestVillainAPIIsLoopbackSessionOnly(t *testing.T) {
	for _, policy := range Policies(SurfaceVillain) {
		if policy.Access != AccessControllerLocal {
			t.Fatalf("Villain route %q unexpectedly has access class %q", policy.Pattern, policy.Access)
		}
		for _, method := range policy.Methods {
			if !Allows(SurfaceVillain, method, policy.Pattern, AccessControllerLocal) {
				t.Fatalf("Villain local operation %s %s is absent from the capability matrix", method, policy.Pattern)
			}
			if Allows(SurfaceVillain, method, policy.Pattern, AccessRemoteController) {
				t.Fatalf("Villain local operation %s %s was classified as remotely callable", method, policy.Pattern)
			}
		}
	}
}

func TestReturnedPoliciesCannotMutateCapabilityMatrix(t *testing.T) {
	policies := Policies(SurfaceVictim)
	if len(policies) == 0 || len(policies[0].Methods) == 0 {
		t.Fatal("Victim capability matrix is unexpectedly empty")
	}
	policies[0].Pattern = "/api/attacker"
	policies[0].Methods[0] = "DELETE"

	if Allows(SurfaceVictim, "GET", "/api/state", AccessRemoteController) != true {
		t.Fatal("caller mutation changed the shared capability matrix")
	}
	if _, ok := Match(SurfaceVictim, "/api/attacker"); ok {
		t.Fatal("caller mutation introduced an API route")
	}
}

func TestSoundCollectionAndItemRoutesHaveDistinctPolicies(t *testing.T) {
	collection, ok := Match(SurfaceVictim, "/api/sounds")
	if !ok || collection.Prefix || collection.Access != AccessRemoteController ||
		!AllowsMethod(collection, "GET") || !AllowsMethod(collection, "POST") ||
		AllowsMethod(collection, "DELETE") {
		t.Fatalf("sound collection route has an invalid policy: %#v, matched=%t", collection, ok)
	}

	item, ok := Match(SurfaceVictim, "/api/sounds/custom.wav")
	if !ok || !item.Prefix || item.Access != AccessRemoteController ||
		!AllowsMethod(item, "DELETE") || AllowsMethod(item, "GET") {
		t.Fatalf("sound item route has an invalid policy: %#v, matched=%t", item, ok)
	}
}
