// Package apicapability defines the explicit HTTP capability boundary between
// FartClock Victim's host API and Villain's loopback-only local API.
package apicapability

import "strings"

// Surface identifies which application owns an API route.
type Surface string

const (
	SurfaceVictim  Surface = "victim"
	SurfaceVillain Surface = "villain"
)

// Access describes the trust boundary required before a handler may run.
type Access string

const (
	// AccessHostLocal is available only to a request originating on the Victim
	// host computer. It must never be exposed to a remote controller.
	AccessHostLocal Access = "host-local"
	// AccessRemotePairing is deliberately unauthenticated so a new controller
	// can request pairing, but it is available remotely only over HTTPS.
	AccessRemotePairing Access = "remote-pairing"
	// AccessRemoteController requires the dedicated HTTPS listener and a
	// currently trusted controller credential.
	AccessRemoteController Access = "remote-controller"
	// AccessControllerLocal is available only through Villain's loopback
	// server after its local browser session has been authenticated.
	AccessControllerLocal Access = "controller-local"
)

// Policy describes one API route. Prefix routes match descendants of Pattern;
// exact routes match only Pattern. Methods contains the explicitly supported
// HTTP methods for that operation.
type Policy struct {
	Surface Surface
	Pattern string
	Prefix  bool
	Access  Access
	Methods []string
}

var policyTable = []Policy{
	// Victim host API: authenticated remote-controller operations.
	{Surface: SurfaceVictim, Pattern: "/api/state", Access: AccessRemoteController, Methods: []string{"GET"}},
	{Surface: SurfaceVictim, Pattern: "/api/heartbeat", Access: AccessRemoteController, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/settings", Access: AccessRemoteController, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/command", Access: AccessRemoteController, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/sounds", Access: AccessRemoteController, Methods: []string{"GET", "POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/sounds/", Prefix: true, Access: AccessRemoteController, Methods: []string{"DELETE"}},
	{Surface: SurfaceVictim, Pattern: "/api/update/check", Access: AccessRemoteController, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/update/status", Access: AccessRemoteController, Methods: []string{"GET"}},
	{Surface: SurfaceVictim, Pattern: "/api/update/install", Access: AccessRemoteController, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/logout", Access: AccessRemoteController, Methods: []string{"POST"}},

	// Victim host API: narrowly scoped unauthenticated HTTPS discovery/pairing.
	{Surface: SurfaceVictim, Pattern: "/api/connect", Access: AccessRemotePairing, Methods: []string{"GET"}},
	{Surface: SurfaceVictim, Pattern: "/api/pair/request", Access: AccessRemotePairing, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/pair/complete", Access: AccessRemotePairing, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/pair/cancel", Access: AccessRemotePairing, Methods: []string{"POST"}},

	// Victim host API: local-only management and sensitive diagnostics.
	{Surface: SurfaceVictim, Pattern: "/api/host/devices", Access: AccessHostLocal, Methods: []string{"GET"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/devices/rename", Access: AccessHostLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/diagnostics", Access: AccessHostLocal, Methods: []string{"GET"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/activity/clear", Access: AccessHostLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/startup", Access: AccessHostLocal, Methods: []string{"GET", "POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/remote-control", Access: AccessHostLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/pairings/approve", Access: AccessHostLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/pairings/deny", Access: AccessHostLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/devices/revoke", Access: AccessHostLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/devices/revoke-all", Access: AccessHostLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVictim, Pattern: "/api/host/reset", Access: AccessHostLocal, Methods: []string{"POST"}},

	// Villain local API: these routes never leave the controller computer.
	{Surface: SurfaceVillain, Pattern: "/api/local/status", Access: AccessControllerLocal, Methods: []string{"GET"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/startup", Access: AccessControllerLocal, Methods: []string{"GET", "POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/heartbeat", Access: AccessControllerLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/scan", Access: AccessControllerLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/select", Access: AccessControllerLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/pair/start", Access: AccessControllerLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/pair/confirm", Access: AccessControllerLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/pair/check", Access: AccessControllerLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/pair/cancel", Access: AccessControllerLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/disconnect", Access: AccessControllerLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/local/forget", Access: AccessControllerLocal, Methods: []string{"POST"}},
	{Surface: SurfaceVillain, Pattern: "/api/connect", Access: AccessControllerLocal, Methods: []string{"GET"}},
	{Surface: SurfaceVillain, Pattern: "/api/logout", Access: AccessControllerLocal, Methods: []string{"POST"}},
}

// Policies returns a defensive copy of the policies for a surface.
func Policies(surface Surface) []Policy {
	out := make([]Policy, 0)
	for _, policy := range policyTable {
		if policy.Surface != surface {
			continue
		}
		copyOfPolicy := policy
		copyOfPolicy.Methods = append([]string(nil), policy.Methods...)
		out = append(out, copyOfPolicy)
	}
	return out
}

// Match returns the policy for a path, without deciding whether the method is
// allowed. Call AllowsMethod separately so a known route can still return 405.
func Match(surface Surface, requestPath string) (Policy, bool) {
	for _, policy := range policyTable {
		if policy.Surface != surface || policy.Prefix {
			continue
		}
		if requestPath == policy.Pattern {
			copyOfPolicy := policy
			copyOfPolicy.Methods = append([]string(nil), policy.Methods...)
			return copyOfPolicy, true
		}
	}
	for _, policy := range policyTable {
		if policy.Surface != surface || !policy.Prefix {
			continue
		}
		if strings.HasPrefix(requestPath, policy.Pattern) && len(requestPath) > len(policy.Pattern) {
			copyOfPolicy := policy
			copyOfPolicy.Methods = append([]string(nil), policy.Methods...)
			return copyOfPolicy, true
		}
	}
	return Policy{}, false
}

// AllowsMethod reports whether method is explicitly listed for policy.
func AllowsMethod(policy Policy, method string) bool {
	for _, allowed := range policy.Methods {
		if method == allowed {
			return true
		}
	}
	return false
}

// Allows reports whether a path belongs to access and explicitly permits the
// supplied method on the selected application surface.
func Allows(surface Surface, method, requestPath string, access Access) bool {
	policy, ok := Match(surface, requestPath)
	return ok && policy.Access == access && AllowsMethod(policy, method)
}
