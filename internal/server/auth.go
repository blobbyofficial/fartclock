package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/blobbyofficial/fartclock/internal/apicapability"
	"github.com/blobbyofficial/fartclock/internal/pairingcode"
)

const (
	controllerCookieName = "fartclock_controller"
	pairingRequestTTL = 2 * time.Minute
	controllerSessionTTL = 30 * 24 * time.Hour
	pairingRateWindow = 10 * time.Minute
	maxPairingRequestsPerWindow = 5
	maxPairingPollsPerWindow = 100
	maxPendingPairings = 32
	maxTrustedControllers = 24
	maxTrustStoreBytes = 1 << 20
	controllerHeartbeatTimeout = 30 * time.Second
)

type controllerStore struct {
	Version               int                    `json:"version"`
	RemoteControlEnabled  bool                   `json:"remoteControlEnabled"`
	Controllers           []storedController     `json:"controllers"`
}

type storedController struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	TokenHash  string    `json:"tokenHash"`
	CreatedAt  time.Time `json:"createdAt"`
	LastSeenAt time.Time `json:"lastSeenAt,omitempty"`
	ExpiresAt  time.Time `json:"expiresAt"`
}

type pendingPairing struct {
	ID               string
	Name             string
	RemoteIP         string
	CreatedAt        time.Time
	ExpiresAt        time.Time
	Status           string
	Token            string
	ControllerID     string
	VerificationCode string
}

type controllerAuth struct {
	mu            sync.Mutex
	path          string
	store         controllerStore
	pending       map[string]*pendingPairing
	attempts      map[string][]time.Time
	pollAttempts  map[string][]time.Time
	heartbeats    map[string]time.Time
	loadErr       error
}

type pairingRequestBody struct {
	Name string `json:"name"`
}

type pairingCompletionBody struct {
	RequestID string `json:"requestId"`
}

type pairingDecisionBody struct {
	RequestID string `json:"requestId"`
}

type revokeControllerBody struct {
	ControllerID string `json:"controllerId"`
}

type renameControllerBody struct {
	ControllerID string `json:"controllerId"`
	Name         string `json:"name"`
}

type remoteControlBody struct {
	Enabled *bool `json:"enabled"`
}

type authenticatedControllerContextKey struct{}

type authenticatedControllerIdentity struct {
	ID   string
	Name string
}

func authenticatedControllerFromContext(ctx context.Context) (authenticatedControllerIdentity, bool) {
	identity, ok := ctx.Value(authenticatedControllerContextKey{}).(authenticatedControllerIdentity)
	return identity, ok && strings.TrimSpace(identity.Name) != ""
}

type publicController struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"createdAt"`
	LastSeenAt time.Time `json:"lastSeenAt,omitempty"`
	ExpiresAt  time.Time `json:"expiresAt"`
	Connected  bool      `json:"connected"`
}

type publicPairing struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	RemoteIP         string    `json:"remoteIP"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"createdAt"`
	ExpiresAt        time.Time `json:"expiresAt"`
	VerificationCode string    `json:"verificationCode"`
}

func newControllerAuth(path string) *controllerAuth {
	a := &controllerAuth{
		path: path,
		store: controllerStore{Version: 1, RemoteControlEnabled: false, Controllers: []storedController{}},
		pending: make(map[string]*pendingPairing),
		attempts: make(map[string][]time.Time),
		pollAttempts: make(map[string][]time.Time),
		heartbeats: make(map[string]time.Time),
	}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return a
	}
	if err != nil {
		a.loadErr = err
		return a
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		a.loadErr = err
		return a
	}
	if info.Size() > maxTrustStoreBytes {
		a.loadErr = errors.New("controller trust store exceeds the maximum supported size")
		return a
	}
	data, err := io.ReadAll(io.LimitReader(file, maxTrustStoreBytes+1))
	if err != nil {
		a.loadErr = err
		return a
	}
	if len(data) > maxTrustStoreBytes {
		a.loadErr = errors.New("controller trust store exceeds the maximum supported size")
		return a
	}
	var saved controllerStore
	if err := json.Unmarshal(data, &saved); err != nil {
		a.loadErr = fmt.Errorf("controller trust store is unreadable: %w", err)
		return a
	}
	if saved.Version != 1 || len(saved.Controllers) > maxTrustedControllers {
		a.loadErr = errors.New("controller trust store has an unsupported version or invalid size")
		return a
	}
	seenIDs := make(map[string]struct{}, len(saved.Controllers))
	seenHashes := make(map[string]struct{}, len(saved.Controllers))
	for _, controller := range saved.Controllers {
		if !validStoredController(controller) {
			a.loadErr = errors.New("controller trust store contains an invalid entry")
			return a
		}
		if _, duplicate := seenIDs[controller.ID]; duplicate {
			a.loadErr = errors.New("controller trust store contains duplicate device IDs")
			return a
		}
		if _, duplicate := seenHashes[controller.TokenHash]; duplicate {
			a.loadErr = errors.New("controller trust store contains duplicate credential hashes")
			return a
		}
		seenIDs[controller.ID] = struct{}{}
		seenHashes[controller.TokenHash] = struct{}{}
	}
	if saved.Controllers == nil {
		saved.Controllers = []storedController{}
	}
	a.store = saved
	return a
}

func randomSecret(byteCount int) (string, error) {
	b := make([]byte, byteCount)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func randomID(byteCount int) (string, error) {
	b := make([]byte, byteCount)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashCredential(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func sanitiseControllerName(name string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name))
	runes := []rune(name)
	if len(runes) > 48 {
		name = string(runes[:48])
	}
	if name == "" {
		return "Unnamed device"
	}
	return name
}

func remoteAddressIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "unknown"
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.String()
	}
	return "unknown"
}

func (a *controllerAuth) saveLocked() error {
	if a.loadErr != nil {
		return errors.New("controller trust store must be reset locally before it can be changed")
	}
	a.store.Version = 1
	data, err := json.MarshalIndent(a.store, "", "  ")
	if err != nil {
		return err
	}
	return writeTrustStoreAtomically(a.path, data)
}

func validStoredController(c storedController) bool {
	if len(c.ID) != 32 || c.Name == "" || len(c.TokenHash) != sha256.Size*2 ||
		c.CreatedAt.IsZero() || c.ExpiresAt.IsZero() || !c.ExpiresAt.After(c.CreatedAt) {
		return false
	}
	if _, err := hex.DecodeString(c.ID); err != nil {
		return false
	}
	if _, err := hex.DecodeString(c.TokenHash); err != nil {
		return false
	}
	return sanitiseControllerName(c.Name) == c.Name
}

// writeTrustStoreAtomically writes a complete replacement beside the current
// trust store and then renames it into place. A crash during serialization or
// disk I/O therefore leaves the previous valid controller list untouched.
func writeTrustStoreAtomically(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".controllers-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := replaceTrustStoreFile(tmpPath, path); err != nil {
		return fmt.Errorf("replace controller trust store: %w", err)
	}
	return nil
}

func (a *controllerAuth) remoteEnabled() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.store.RemoteControlEnabled && a.loadErr == nil
}

func (a *controllerAuth) allowPairingAttempt(remoteIP string, now time.Time) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.attempts) >= 128 {
		for ip, attempts := range a.attempts {
			if len(attempts) == 0 || now.Sub(attempts[len(attempts)-1]) > pairingRateWindow {
				delete(a.attempts, ip)
			}
		}
		if len(a.attempts) >= 128 {
			return false
		}
	}
	recent := a.attempts[remoteIP][:0]
	for _, at := range a.attempts[remoteIP] {
		if now.Sub(at) < pairingRateWindow {
			recent = append(recent, at)
		}
	}
	if len(recent) >= maxPairingRequestsPerWindow {
		a.attempts[remoteIP] = recent
		return false
	}
	a.attempts[remoteIP] = append(recent, now)
	return true
}

// allowPairingPoll bounds repeated completion checks without blocking the
// dashboard's normal 1.5-second approval polling loop.
func (a *controllerAuth) allowPairingPoll(remoteIP string, now time.Time) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.pollAttempts) >= 128 {
		for ip, attempts := range a.pollAttempts {
			if len(attempts) == 0 || now.Sub(attempts[len(attempts)-1]) >= pairingRequestTTL {
				delete(a.pollAttempts, ip)
			}
		}
		if len(a.pollAttempts) >= 128 {
			return false
		}
	}
	recent := a.pollAttempts[remoteIP][:0]
	for _, at := range a.pollAttempts[remoteIP] {
		if now.Sub(at) < pairingRequestTTL {
			recent = append(recent, at)
		}
	}
	if len(recent) >= maxPairingPollsPerWindow {
		a.pollAttempts[remoteIP] = recent
		return false
	}
	a.pollAttempts[remoteIP] = append(recent, now)
	return true
}

// isHostLocalRequest accepts loopback requests addressed to localhost/loopback,
// or a same-process connection whose peer and destination are the same concrete
// host interface address. The latter is required when this computer opens its
// own advertised .local dashboard URL: mDNS resolves that name to a LAN address,
// so RemoteAddr is not a loopback address. A LAN peer has a different source IP
// and cannot satisfy the peer-equals-local-address check.
func (s *Server) isHostLocalRequest(r *http.Request) bool {
	remoteHost, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	remoteIP := net.ParseIP(remoteHost)
	if remoteIP == nil {
		return false
	}

	requestHost, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		return false
	}
	requestHost = strings.Trim(strings.ToLower(requestHost), "[]")
	requestIP := net.ParseIP(requestHost)

	if remoteIP.IsLoopback() {
		return requestHost == "localhost" || (requestIP != nil && requestIP.IsLoopback())
	}

	localAddress, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok || localAddress == nil {
		return false
	}
	localHost, _, err := net.SplitHostPort(localAddress.String())
	if err != nil {
		return false
	}
	localIP := net.ParseIP(localHost)
	if localIP == nil || localIP.IsLoopback() || localIP.IsUnspecified() || !remoteIP.Equal(localIP) {
		return false
	}

	if requestIP != nil {
		return requestIP.Equal(localIP)
	}
	s.mu.Lock()
	advertisedHostname := strings.TrimSuffix(strings.ToLower(s.hostname), ".")
	s.mu.Unlock()
	return advertisedHostname != "" && requestHost == advertisedHostname
}

func (s *Server) authenticationRequired(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The Victim dashboard and its assets are never sent to remote clients.
		if r.URL.Path == "/" || strings.HasPrefix(r.URL.Path, "/assets/") {
			if !s.isHostLocalRequest(r) {
				writeError(w, http.StatusForbidden, "This is the host-only HTTP dashboard. To control this computer from another device, launch FartClock-Villain.exe on that device; it connects securely over the host controller service on TCP 47823. Do not open this dashboard URL remotely.")
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		// The host computer may use every registered handler, including the
		// local-management and pairing routes. Remote requests are classified
		// explicitly below; an unknown API path is denied by default.
		if s.isHostLocalRequest(r) {
			next.ServeHTTP(w, r)
			return
		}

		policy, known := apicapability.Match(apicapability.SurfaceVictim, r.URL.Path)
		if !known {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				writeError(w, http.StatusNotFound, "unknown API route")
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		// Do not disclose host-local route methods to remote callers. The
		// host-only capability is rejected regardless of the supplied method.
		if policy.Access == apicapability.AccessHostLocal {
			writeError(w, http.StatusForbidden, "this API operation is available only from the host computer")
			return
		}

		if !apicapability.AllowsMethod(policy, r.Method) {
			methodNotAllowed(w)
			return
		}

		switch policy.Access {
		case apicapability.AccessRemotePairing:
			// Pairing is the only deliberately unauthenticated remote surface.
			// It remains HTTPS-only so the comparison code and credentials
			// cannot be exposed over the Victim's plain-HTTP dashboard port.
			if r.TLS == nil {
				writeError(w, http.StatusForbidden, "remote pairing and discovery require HTTPS on the dedicated controller port")
				return
			}
			next.ServeHTTP(w, r)
			return

		case apicapability.AccessRemoteController:
			// Never accept remote controller credentials over unencrypted HTTP.
			if r.TLS == nil {
				writeError(w, http.StatusForbidden, "remote controller requests must use the dedicated HTTPS endpoint on TCP 47823")
				return
			}
			if !s.auth.remoteEnabled() {
				writeError(w, http.StatusForbidden, "remote control is disabled on the host")
				return
			}
			cookie, err := r.Cookie(controllerCookieName)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "pair this device with the host before using the dashboard")
				return
			}
			identity, ok := s.controllerIdentityForCredential(cookie.Value)
			if !ok {
				writeError(w, http.StatusUnauthorized, "pair this device with the host before using the dashboard")
				return
			}
			ctx := context.WithValue(r.Context(), authenticatedControllerContextKey{}, identity)
			next.ServeHTTP(w, r.WithContext(ctx))
			return

		default:
			// Any capability added without a known enforcement rule is denied.
			writeError(w, http.StatusForbidden, "API operation has no remote access policy")
			return
		}
	})
}

func (s *Server) validControllerCredential(token string) bool {
	_, ok := s.controllerNameForCredential(token)
	return ok
}

// controllerNameForCredential is retained for older internal callers. The
// middleware uses controllerIdentityForCredential to bind heartbeat updates
// to the exact trusted device without trusting caller-controlled headers.
func (s *Server) controllerNameForCredential(token string) (string, bool) {
	identity, ok := s.controllerIdentityForCredential(token)
	return identity.Name, ok
}

func (s *Server) controllerIdentityForCredential(token string) (authenticatedControllerIdentity, bool) {
	if token == "" || len(token) > 128 {
		return authenticatedControllerIdentity{}, false
	}
	hash := hashCredential(token)
	now := time.Now()
	s.auth.mu.Lock()
	defer s.auth.mu.Unlock()
	if !s.auth.store.RemoteControlEnabled || s.auth.loadErr != nil {
		return authenticatedControllerIdentity{}, false
	}
	for i := range s.auth.store.Controllers {
		controller := &s.auth.store.Controllers[i]
		if subtle.ConstantTimeCompare([]byte(hash), []byte(controller.TokenHash)) != 1 {
			continue
		}
		if !controller.ExpiresAt.After(now) {
			return authenticatedControllerIdentity{}, false
		}
		if now.Sub(controller.LastSeenAt) >= time.Minute || controller.LastSeenAt.IsZero() {
			previousLastSeen := controller.LastSeenAt
			controller.LastSeenAt = now
			if err := s.auth.saveLocked(); err != nil {
				// Authentication must not depend on metadata persistence, but
				// the visible in-memory value must not claim an unsaved update.
				controller.LastSeenAt = previousLastSeen
			}
		}
		return authenticatedControllerIdentity{ID: controller.ID, Name: controller.Name}, true
	}
	return authenticatedControllerIdentity{}, false
}

// recordHeartbeat updates ephemeral live-session state only for a trusted,
// unexpired controller while remote access remains enabled.
func (a *controllerAuth) recordHeartbeat(controllerID string, at time.Time) bool {
	if controllerID == "" {
		return false
	}
	now := time.Now()
	if at.IsZero() || at.After(now.Add(time.Second)) || now.Sub(at) > controllerHeartbeatTimeout {
		a.mu.Lock()
		delete(a.heartbeats, controllerID)
		a.mu.Unlock()
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.store.RemoteControlEnabled || a.loadErr != nil {
		delete(a.heartbeats, controllerID)
		return false
	}
	for _, controller := range a.store.Controllers {
		if controller.ID != controllerID || !controller.ExpiresAt.After(at) {
			continue
		}
		if a.heartbeats == nil {
			a.heartbeats = make(map[string]time.Time)
		}
		a.heartbeats[controllerID] = at.UTC()
		return true
	}
	delete(a.heartbeats, controllerID)
	return false
}

func controllerHeartbeatIsFresh(lastHeartbeat, now time.Time) bool {
	if lastHeartbeat.IsZero() || lastHeartbeat.After(now.Add(time.Second)) {
		return false
	}
	return now.Sub(lastHeartbeat) <= controllerHeartbeatTimeout
}

func (s *Server) pairRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if r.TLS == nil {
		writeError(w, http.StatusForbidden, "remote pairing must use the host's dedicated HTTPS endpoint on TCP 47823")
		return
	}
	if !s.auth.remoteEnabled() {
		writeError(w, http.StatusForbidden, "remote control is disabled; enable it from the host computer first")
		return
	}
	var req pairingRequestBody
	if err := decodeJSON(w, r, &req, 4<<10); err != nil {
		writeError(w, http.StatusBadRequest, "invalid pairing request")
		return
	}
	remoteIP := remoteAddressIP(r)
	now := time.Now()
	if !s.auth.allowPairingAttempt(remoteIP, now) {
		writeError(w, http.StatusTooManyRequests, "too many pairing requests; try again later")
		return
	}
	id, err := randomID(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create a pairing request")
		return
	}
	verificationCode, err := pairingcode.FromTLSState(r.TLS, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not derive the pairing verification code")
		return
	}
	pending := &pendingPairing{
		ID: id, Name: sanitiseControllerName(req.Name), RemoteIP: remoteIP,
		CreatedAt: now, ExpiresAt: now.Add(pairingRequestTTL), Status: "pending",
		VerificationCode: verificationCode,
	}
	s.auth.mu.Lock()
	s.prunePendingPairingsLocked(now)
	if !s.auth.store.RemoteControlEnabled || s.auth.loadErr != nil {
		s.auth.mu.Unlock()
		writeError(w, http.StatusForbidden, "remote control is unavailable on the host")
		return
	}
	if len(s.auth.pending) >= maxPendingPairings {
		s.auth.mu.Unlock()
		writeError(w, http.StatusTooManyRequests, "the host has too many pending pairing requests")
		return
	}
	s.auth.pending[id] = pending
	s.auth.mu.Unlock()
	writeJSON(w, http.StatusAccepted, map[string]any{
		"ok": true, "requestId": id, "expiresAt": pending.ExpiresAt,
		"expiresInMs": time.Until(pending.ExpiresAt).Milliseconds(),
	})
}

func (s *Server) pairCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if r.TLS == nil {
		writeError(w, http.StatusForbidden, "remote pairing cancellation requires HTTPS")
		return
	}
	var req pairingCompletionBody
	if err := decodeJSON(w, r, &req, 4<<10); err != nil || req.RequestID == "" {
		writeError(w, http.StatusBadRequest, "invalid pairing cancellation request")
		return
	}
	remoteIP := remoteAddressIP(r)
	if !s.auth.allowPairingPoll(remoteIP, time.Now()) {
		writeError(w, http.StatusTooManyRequests, "too many pairing status requests; try again shortly")
		return
	}
	s.auth.mu.Lock()
	pending := s.auth.pending[req.RequestID]
	if pending == nil {
		// Idempotent cancellation: a host approval may already have timed out
		// or been completed. No other device can discover a request by ID.
		s.auth.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if pending.RemoteIP != remoteIP {
		// Do not reveal whether a request ID belongs to another device.
		s.auth.mu.Unlock()
		writeError(w, http.StatusGone, "pairing request expired or already used")
		return
	}
	delete(s.auth.pending, req.RequestID)
	s.auth.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) pairComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if r.TLS == nil {
		writeError(w, http.StatusForbidden, "remote pairing must use the host's dedicated HTTPS endpoint on TCP 47823")
		return
	}
	var req pairingCompletionBody
	if err := decodeJSON(w, r, &req, 4<<10); err != nil || req.RequestID == "" {
		writeError(w, http.StatusBadRequest, "invalid pairing completion request")
		return
	}
	now := time.Now()
	if !s.auth.allowPairingPoll(remoteAddressIP(r), now) {
		writeError(w, http.StatusTooManyRequests, "too many pairing status checks; try again shortly")
		return
	}
	s.auth.mu.Lock()
	pending := s.auth.pending[req.RequestID]
	if pending == nil {
		s.auth.mu.Unlock()
		writeError(w, http.StatusGone, "pairing request expired or already used")
		return
	}
	if pending.RemoteIP != remoteAddressIP(r) {
		// Do not reveal whether a pairing ID exists to a different device.
		s.auth.mu.Unlock()
		writeError(w, http.StatusGone, "pairing request expired or already used")
		return
	}
	if !pending.ExpiresAt.After(now) {
		delete(s.auth.pending, req.RequestID)
		s.auth.mu.Unlock()
		writeError(w, http.StatusGone, "pairing request expired")
		return
	}
	switch pending.Status {
	case "pending":
		s.auth.mu.Unlock()
		writeJSON(w, http.StatusAccepted, map[string]any{"status": "pending"})
		return
	case "denied":
		delete(s.auth.pending, req.RequestID)
		s.auth.mu.Unlock()
		writeError(w, http.StatusForbidden, "the host denied this pairing request")
		return
	case "approved":
		if pending.Token == "" || !s.auth.store.RemoteControlEnabled {
			delete(s.auth.pending, req.RequestID)
			s.auth.mu.Unlock()
			writeError(w, http.StatusForbidden, "remote control is disabled or this pairing request is no longer valid")
			return
		}
		if err := s.pruneExpiredControllersLocked(now); err != nil {
			s.auth.mu.Unlock()
			writeError(w, http.StatusInternalServerError, "could not update the trusted-device list")
			return
		}
		if len(s.auth.store.Controllers) >= maxTrustedControllers {
			delete(s.auth.pending, req.RequestID)
			s.auth.mu.Unlock()
			writeError(w, http.StatusConflict, "the host has reached its trusted-device limit")
			return
		}
		controller := storedController{
			ID: pending.ControllerID, Name: pending.Name, TokenHash: hashCredential(pending.Token),
			CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(controllerSessionTTL),
		}
		s.auth.store.Controllers = append(s.auth.store.Controllers, controller)
		if err := s.auth.saveLocked(); err != nil {
			s.auth.store.Controllers = s.auth.store.Controllers[:len(s.auth.store.Controllers)-1]
			s.auth.mu.Unlock()
			writeError(w, http.StatusInternalServerError, "could not save the trusted-device list")
			return
		}
		token := pending.Token
		delete(s.auth.pending, req.RequestID)
		s.auth.mu.Unlock()
		http.SetCookie(w, &http.Cookie{
			Name: controllerCookieName, Value: token, Path: "/", HttpOnly: true,
			Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: int(controllerSessionTTL.Seconds()),
		})
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	default:
		delete(s.auth.pending, req.RequestID)
		s.auth.mu.Unlock()
		writeError(w, http.StatusGone, "pairing request is no longer valid")
	}
}

// pruneExpiredControllersLocked removes expired credentials from the persisted
// device list. The caller must hold auth.mu. If persistence fails, the original
// slice is restored so in-memory and on-disk trust state do not diverge.
func (s *Server) pruneExpiredControllersLocked(now time.Time) error {
	controllers := s.auth.store.Controllers
	kept := make([]storedController, 0, len(controllers))
	for _, controller := range controllers {
		if controller.ExpiresAt.After(now) {
			kept = append(kept, controller)
		}
	}
	if len(kept) != len(controllers) {
		s.auth.store.Controllers = kept
		if err := s.auth.saveLocked(); err != nil {
			s.auth.store.Controllers = controllers
			return err
		}
	}

	// Heartbeats are process-local. Remove any entry whose credential is no
	// longer present so expired or previously revoked devices cannot leave
	// orphaned live-session state behind.
	valid := make(map[string]struct{}, len(s.auth.store.Controllers))
	for _, controller := range s.auth.store.Controllers {
		valid[controller.ID] = struct{}{}
	}
	for id := range s.auth.heartbeats {
		if _, ok := valid[id]; !ok {
			delete(s.auth.heartbeats, id)
		}
	}
	return nil
}

func (s *Server) hostDevices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	tlsAvailable, _, tlsFingerprint := s.TLSIdentity()
	now := time.Now()
	s.auth.mu.Lock()
	s.prunePendingPairingsLocked(now)
	pruneErr := s.pruneExpiredControllersLocked(now)
	for id, lastHeartbeat := range s.auth.heartbeats {
		if !controllerHeartbeatIsFresh(lastHeartbeat, now) {
			delete(s.auth.heartbeats, id)
		}
	}
	controllers := make([]publicController, 0, len(s.auth.store.Controllers))
	for _, c := range s.auth.store.Controllers {
		controllers = append(controllers, publicController{
			ID: c.ID, Name: c.Name, CreatedAt: c.CreatedAt, LastSeenAt: c.LastSeenAt,
			ExpiresAt: c.ExpiresAt, Connected: s.auth.store.RemoteControlEnabled && s.auth.loadErr == nil && tlsAvailable && controllerHeartbeatIsFresh(s.auth.heartbeats[c.ID], now),
		})
	}
	pending := make([]publicPairing, 0, len(s.auth.pending))
	for _, p := range s.auth.pending {
		if p.Status != "pending" && p.Status != "approved" {
			continue
		}
		pending = append(pending, publicPairing{ID: p.ID, Name: p.Name, RemoteIP: p.RemoteIP, Status: p.Status, CreatedAt: p.CreatedAt, ExpiresAt: p.ExpiresAt, VerificationCode: p.VerificationCode})
	}
	sort.Slice(controllers, func(i, j int) bool {
		left, right := strings.ToLower(controllers[i].Name), strings.ToLower(controllers[j].Name)
		if left == right {
			return controllers[i].ID < controllers[j].ID
		}
		return left < right
	})
	sort.Slice(pending, func(i, j int) bool {
		if pending[i].CreatedAt.Equal(pending[j].CreatedAt) {
			return pending[i].ID < pending[j].ID
		}
		return pending[i].CreatedAt.Before(pending[j].CreatedAt)
	})
	response := map[string]any{
		"remoteControlAvailable": tlsAvailable,
		"remoteControlEnabled": s.auth.store.RemoteControlEnabled && tlsAvailable,
		"controllers": controllers,
		"pending": pending,
	}
	if tlsFingerprint != "" {
		response["tlsFingerprint"] = tlsFingerprint
	}
	if s.auth.loadErr != nil {
		response["storageError"] = "The local controller trust data cannot be read, so remote control is blocked. Resetting it removes every paired controller and pending pairing request, disables remote control and requires each device to pair again."
	}
	if pruneErr != nil {
		response["storageWarning"] = "Expired controller entries could not be removed from disk; the host must resolve its storage issue before approving new devices."
	}
	s.auth.mu.Unlock()
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) hostRemoteControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req remoteControlBody
	if err := decodeJSON(w, r, &req, 4<<10); err != nil || req.Enabled == nil {
		writeError(w, http.StatusBadRequest, "enabled must be true or false")
		return
	}
	tlsAvailable, _, _ := s.TLSIdentity()
	if *req.Enabled && !tlsAvailable {
		writeError(w, http.StatusConflict, "remote control cannot be enabled until the HTTPS listener is available")
		return
	}
	s.auth.mu.Lock()
	if s.auth.loadErr != nil {
		s.auth.mu.Unlock()
		writeError(w, http.StatusConflict, "controller trust data must be reset locally first")
		return
	}
	previous := s.auth.store.RemoteControlEnabled
	s.auth.store.RemoteControlEnabled = *req.Enabled
	if err := s.auth.saveLocked(); err != nil {
		s.auth.store.RemoteControlEnabled = previous
		s.auth.mu.Unlock()
		writeError(w, http.StatusInternalServerError, "could not save remote-control setting")
		return
	}
	if !*req.Enabled {
		for id, pending := range s.auth.pending {
			pending.Status = "denied"
			pending.Token = ""
			s.auth.pending[id] = pending
		}
		// A disabled host must stop presenting every paired controller as live
		// immediately, not wait for each controller's next heartbeat attempt.
		s.auth.heartbeats = make(map[string]time.Time)
	}
	s.auth.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "enabled": *req.Enabled})
}

func (s *Server) hostApprovePairing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req pairingDecisionBody
	if err := decodeJSON(w, r, &req, 4<<10); err != nil || req.RequestID == "" {
		writeError(w, http.StatusBadRequest, "invalid pairing approval")
		return
	}
	token, err := randomSecret(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create controller credentials")
		return
	}
	controllerID, err := randomID(16)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create controller identity")
		return
	}
	now := time.Now()
	s.auth.mu.Lock()
	defer s.auth.mu.Unlock()
	pending := s.auth.pending[req.RequestID]
	if pending == nil || pending.Status != "pending" || !pending.ExpiresAt.After(now) {
		writeError(w, http.StatusGone, "pairing request expired or already handled")
		return
	}
	if !s.auth.store.RemoteControlEnabled || s.auth.loadErr != nil {
		writeError(w, http.StatusConflict, "enable remote control and resolve the local trust store before approving devices")
		return
	}
	if err := s.pruneExpiredControllersLocked(now); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update the trusted-device list")
		return
	}
	reservations := s.approvedPairingReservationsLocked(req.RequestID, now)
	if len(s.auth.store.Controllers)+reservations >= maxTrustedControllers {
		writeError(w, http.StatusConflict, "the host has reached its trusted-device limit")
		return
	}
	pending.Status = "approved"
	pending.Token = token
	pending.ControllerID = controllerID
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// approvedPairingReservationsLocked counts unclaimed approved pairings so
// concurrent host approvals cannot promise more controller slots than exist.
// The caller must hold auth.mu.
func (s *Server) approvedPairingReservationsLocked(excludeRequestID string, now time.Time) int {
	reservations := 0
	for id, pending := range s.auth.pending {
		if id == excludeRequestID || pending.Status != "approved" || pending.Token == "" {
			continue
		}
		if pending.ExpiresAt.After(now) {
			reservations++
		}
	}
	return reservations
}

func (s *Server) hostDenyPairing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req pairingDecisionBody
	if err := decodeJSON(w, r, &req, 4<<10); err != nil || req.RequestID == "" {
		writeError(w, http.StatusBadRequest, "invalid pairing denial")
		return
	}
	s.auth.mu.Lock()
	pending := s.auth.pending[req.RequestID]
	if pending == nil || (pending.Status != "pending" && pending.Status != "approved") || !pending.ExpiresAt.After(time.Now()) {
		s.auth.mu.Unlock()
		writeError(w, http.StatusGone, "pairing request expired or already handled")
		return
	}
	pending.Status = "denied"
	pending.Token = ""
	s.auth.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) hostRenameController(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req renameControllerBody
	if err := decodeJSON(w, r, &req, 4<<10); err != nil || req.ControllerID == "" || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "enter a valid controller name")
		return
	}
	if len([]rune(strings.TrimSpace(req.Name))) > 48 {
		writeError(w, http.StatusBadRequest, "controller names must be 48 characters or fewer")
		return
	}
	name := sanitiseControllerName(req.Name)
	if name == "Unnamed device" && strings.TrimSpace(req.Name) != "Unnamed device" {
		writeError(w, http.StatusBadRequest, "controller name must contain a visible character")
		return
	}

	s.auth.mu.Lock()
	defer s.auth.mu.Unlock()
	for index := range s.auth.store.Controllers {
		if s.auth.store.Controllers[index].ID != req.ControllerID {
			continue
		}
		previousName := s.auth.store.Controllers[index].Name
		if previousName == name {
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": name})
			return
		}
		s.auth.store.Controllers[index].Name = name
		if err := s.auth.saveLocked(); err != nil {
			s.auth.store.Controllers[index].Name = previousName
			writeError(w, http.StatusInternalServerError, "could not save the trusted-device name")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": name})
		return
	}
	writeError(w, http.StatusNotFound, "controller not found")
}

func (s *Server) hostRevokeController(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req revokeControllerBody
	if err := decodeJSON(w, r, &req, 4<<10); err != nil || req.ControllerID == "" {
		writeError(w, http.StatusBadRequest, "invalid controller revocation")
		return
	}
	s.auth.mu.Lock()
	defer s.auth.mu.Unlock()
	controllers := s.auth.store.Controllers
	found := false
	kept := make([]storedController, 0, len(controllers))
	for _, c := range controllers {
		if c.ID == req.ControllerID {
			found = true
			continue
		}
		kept = append(kept, c)
	}
	if !found {
		writeError(w, http.StatusNotFound, "controller not found")
		return
	}
	s.auth.store.Controllers = kept
	if err := s.auth.saveLocked(); err != nil {
		s.auth.store.Controllers = controllers
		writeError(w, http.StatusInternalServerError, "could not save the trusted-device list")
		return
	}
	delete(s.auth.heartbeats, req.ControllerID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) hostRevokeAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct{}
	if err := decodeJSON(w, r, &req, 4<<10); err != nil {
		writeError(w, http.StatusBadRequest, "invalid revoke-all request")
		return
	}
	s.auth.mu.Lock()
	defer s.auth.mu.Unlock()
	previous := s.auth.store.Controllers
	s.auth.store.Controllers = []storedController{}
	if err := s.auth.saveLocked(); err != nil {
		s.auth.store.Controllers = previous
		writeError(w, http.StatusInternalServerError, "could not save the trusted-device list")
		return
	}
	s.auth.heartbeats = make(map[string]time.Time)
	for id, p := range s.auth.pending {
		if p.Status == "pending" || p.Status == "approved" {
			p.Status = "denied"
			p.Token = ""
			s.auth.pending[id] = p
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) hostResetTrustStore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct{}
	if err := decodeJSON(w, r, &req, 4<<10); err != nil {
		writeError(w, http.StatusBadRequest, "invalid trust-store reset request")
		return
	}
	s.auth.mu.Lock()
	defer s.auth.mu.Unlock()
	s.auth.store = controllerStore{Version: 1, RemoteControlEnabled: false, Controllers: []storedController{}}
	s.auth.loadErr = nil
	if err := s.auth.saveLocked(); err != nil {
		s.auth.loadErr = err
		writeError(w, http.StatusInternalServerError, "could not reset the controller trust store")
		return
	}
	s.auth.pending = make(map[string]*pendingPairing)
	s.auth.heartbeats = make(map[string]time.Time)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if err := requireEmptyBody(w, r, 4<<10); err != nil {
		writeError(w, http.StatusBadRequest, "logout does not accept a request body")
		return
	}

	// Logging out is also an explicit "forget this browser" action. Remove its
	// individual trust record so the device cannot keep using a copied cookie
	// and does not consume one of the host's trusted-device slots.
	cookie, cookieErr := r.Cookie(controllerCookieName)
	if cookieErr == nil && cookie.Value != "" && len(cookie.Value) <= 128 {
		hash := hashCredential(cookie.Value)
		s.auth.mu.Lock()
		if s.auth.loadErr == nil {
			controllers := s.auth.store.Controllers
			kept := make([]storedController, 0, len(controllers))
			for _, controller := range controllers {
				if subtle.ConstantTimeCompare([]byte(hash), []byte(controller.TokenHash)) == 1 {
					continue
				}
				kept = append(kept, controller)
			}
			if len(kept) != len(controllers) {
				s.auth.store.Controllers = kept
				if err := s.auth.saveLocked(); err != nil {
					s.auth.store.Controllers = controllers
					s.auth.mu.Unlock()
					writeError(w, http.StatusInternalServerError, "could not revoke this browser's controller credential")
					return
				}
				for _, controller := range controllers {
					if subtle.ConstantTimeCompare([]byte(hash), []byte(controller.TokenHash)) == 1 {
						delete(s.auth.heartbeats, controller.ID)
					}
				}
			}
		}
		s.auth.mu.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name: controllerCookieName, Value: "", Path: "/", HttpOnly: true,
		Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: -1,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) prunePendingPairingsLocked(now time.Time) {
	for id, pending := range s.auth.pending {
		if !pending.ExpiresAt.After(now) {
			delete(s.auth.pending, id)
		}
	}
}
