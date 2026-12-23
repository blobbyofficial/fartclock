package server

import (
	"bytes"
	"context"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
	"github.com/blobbyofficial/fartclock/internal/core"
	"github.com/blobbyofficial/fartclock/internal/update"
)

//go:embed web/* web/assets/*
var webContent embed.FS

const (
	maxSoundBytes      = 10 << 20
	maxTotalSoundBytes = 100 << 20
	maxSoundCount      = 64
	updateCheckCooldown = 30 * time.Second
)

type UpdateCheck func(context.Context, string, string) (update.Result, error)
type UpdateInstaller func(context.Context, update.Manifest) error

var (
	errUpdateCheckInProgress = errors.New("an update check is already in progress")
	errUpdateInstalling      = errors.New("an update is already installing")
)

type updateCheckRateLimitError struct {
	retryAfter time.Duration
}

func (e *updateCheckRateLimitError) Error() string {
	seconds := int((e.retryAfter + time.Second - 1) / time.Second)
	if seconds < 1 {
		seconds = 1
	}
	return fmt.Sprintf("update check is temporarily rate limited: try again in %ds", seconds)
}

type Server struct {
	manager         *core.Manager
	soundDir        string
	version         string
	hostname        string
	deviceName      string
	checkUpdate     UpdateCheck
	installUpdate   UpdateInstaller
	mu              sync.Mutex
	uploadMu        sync.Mutex
	pending         *update.Manifest
	updateStatus    UpdateStatus
	checkID         uint64
	lastUpdateCheckAt time.Time
	settingsChanged   func(config.Settings)
	startupEnabled    func() (bool, error)
	setStartupEnabled func(bool) error
	httpsPort         int
	tlsAvailable      bool
	tlsFingerprint    string
	auth              *controllerAuth
}

type UpdateStatus struct {
	Checked    bool          `json:"checked"`
	Checking   bool          `json:"checking"`
	Installing bool          `json:"installing"`
	Launched   bool          `json:"launched"`
	Result     update.Result `json:"result,omitempty"`
	Error      string        `json:"error,omitempty"`
}

func New(manager *core.Manager, soundDir, version string, install UpdateInstaller) *Server {
	return &Server{manager: manager, soundDir: soundDir, version: version, hostname: config.MDNSHostname, deviceName: "FartClock host", checkUpdate: update.Check, installUpdate: install, auth: newControllerAuth(filepath.Join(filepath.Dir(soundDir), "controllers.json"))}
}

// SetDeviceName records the local computer name for the dashboard. It is
// descriptive metadata only; the installation hostname remains the network identity.
func (s *Server) SetDeviceName(name string) {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return ' '
		}
		return r
	}, name))
	runes := []rune(name)
	if len(runes) > 64 {
		name = string(runes[:64])
	}
	if name == "" {
		return
	}
	s.mu.Lock()
	s.deviceName = name
	s.mu.Unlock()
}

func (s *Server) SetHostname(hostname string) {
	if strings.HasSuffix(strings.ToLower(hostname), ".local") && !strings.ContainsAny(hostname, "/\\:") {
		s.mu.Lock()
		s.hostname = strings.ToLower(hostname)
		s.mu.Unlock()
	}
}

// SetTLSIdentity records the already-bound remote HTTPS listener identity. It
// must only be called after the listener has successfully bound; until then
// host-side remote control remains unavailable.
func (s *Server) SetTLSIdentity(port int, fingerprint string) error {
	if port < 1024 || port > 65535 || len(fingerprint) != 64 {
		return errors.New("invalid remote HTTPS listener identity")
	}
	if _, err := hex.DecodeString(fingerprint); err != nil {
		return errors.New("TLS certificate fingerprint must be a SHA-256 hex digest")
	}
	s.mu.Lock()
	s.httpsPort = port
	s.tlsFingerprint = strings.ToUpper(fingerprint)
	s.tlsAvailable = true
	s.mu.Unlock()
	return nil
}

func (s *Server) TLSIdentity() (bool, int, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tlsAvailable, s.httpsPort, s.tlsFingerprint
}

func (s *Server) ClearTLSIdentity() {
	s.mu.Lock()
	s.tlsAvailable = false
	s.httpsPort = 0
	s.tlsFingerprint = ""
	s.mu.Unlock()
	// A stopped HTTPS listener cannot have live authenticated controller
	// sessions. Clear the process-local heartbeat state so a later listener
	// restart never inherits a stale Connected indicator.
	if s.auth != nil {
		s.auth.mu.Lock()
		s.auth.heartbeats = make(map[string]time.Time)
		s.auth.mu.Unlock()
	}
}

func (s *Server) SetSettingsChanged(fn func(config.Settings)) { s.settingsChanged = fn }

// SetStartupControl injects the local Windows startup preference operations.
// Its handler is registered under /api/host/ and receives the same host-only
// authorization checks as device management.
func (s *Server) SetStartupControl(get func() (bool, error), set func(bool) error) {
	s.startupEnabled = get
	s.setStartupEnabled = set
}

type apiHandlerRegistration struct {
	pattern string
	handler http.HandlerFunc
}

// apiHandlerRegistrations is the concrete Victim API handler registry. Its
// route patterns are checked against internal/apicapability so a newly added
// API handler cannot be exposed remotely without an explicit policy decision.
func (s *Server) apiHandlerRegistrations() []apiHandlerRegistration {
	return []apiHandlerRegistration{
		{"/api/state", s.state},
		{"/api/heartbeat", s.heartbeat},
		{"/api/settings", s.settings},
		{"/api/command", s.command},
		{"/api/sounds", s.sounds},
		{"/api/sounds/", s.soundItem},
		{"/api/update/check", s.updateCheck},
		{"/api/update/status", s.updateStatusHandler},
		{"/api/update/install", s.updateInstall},
		{"/api/connect", s.connect},
		{"/api/pair/request", s.pairRequest},
		{"/api/pair/complete", s.pairComplete},
		{"/api/pair/cancel", s.pairCancel},
		{"/api/logout", s.logout},
		{"/api/host/devices", s.hostDevices},
		{"/api/host/devices/rename", s.hostRenameController},
		{"/api/host/diagnostics", s.diagnostics},
		{"/api/host/activity/clear", s.hostClearActivity},
		{"/api/host/startup", s.startup},
		{"/api/host/remote-control", s.hostRemoteControl},
		{"/api/host/pairings/approve", s.hostApprovePairing},
		{"/api/host/pairings/deny", s.hostDenyPairing},
		{"/api/host/devices/revoke", s.hostRevokeController},
		{"/api/host/devices/revoke-all", s.hostRevokeAll},
		{"/api/host/reset", s.hostResetTrustStore},
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.dashboard)
	mux.HandleFunc("/assets/", s.staticAsset)
	for _, route := range s.apiHandlerRegistrations() {
		mux.HandleFunc(route.pattern, route.handler)
	}
	return securityHeaders(s.localOnly(s.authenticationRequired(mux)))
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	data, err := fs.ReadFile(webContent, "web/index.html")
	if err != nil {
		http.Error(w, "dashboard assets are missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *Server) staticAsset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/assets/")
	clean := path.Clean(name)
	if clean == "." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "\\") {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(webContent, path.Join("web", "assets", clean))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	contentType := "application/octet-stream"
	if strings.HasSuffix(clean, ".css") {
		contentType = "text/css; charset=utf-8"
	}
	if strings.HasSuffix(clean, ".js") {
		contentType = "text/javascript; charset=utf-8"
	}
	if strings.HasSuffix(clean, ".svg") {
		contentType = "image/svg+xml"
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = io.Copy(w, bytes.NewReader(data))
}

func (s *Server) hostClearActivity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if r.Body != nil && r.ContentLength > 0 {
		writeError(w, http.StatusBadRequest, "activity clear does not accept a request body")
		return
	}
	s.manager.ClearEvents()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, s.manager.State())
}

// heartbeat is reached only after authenticationRequired validates the
// controller's credential over the dedicated HTTPS listener.
func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	identity, ok := authenticatedControllerFromContext(r.Context())
	if !ok || identity.ID == "" || !s.auth.recordHeartbeat(identity.ID, time.Now().UTC()) {
		writeError(w, http.StatusUnauthorized, "controller session is no longer authorised")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true, "connected": true})
}

type settingsRequest struct {
	Settings config.Settings `json:"settings"`
}

func (s *Server) settings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req settingsRequest
	if err := decodeJSON(w, r, &req, 32<<10); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	req.Settings.MigrateLegacyIntervals()
	// Keep the install-state check and settings write under the same lock used
	// by startPendingUpdate. Otherwise an installer can start after the check
	// but before UpdateSettings writes to disk.
	s.mu.Lock()
	if s.updateStatus.Installing {
		s.mu.Unlock()
		writeError(w, http.StatusConflict, "settings cannot be changed while an update is installing")
		return
	}
	current := s.manager.Settings()
	// A channel change submitted from the Update preferences is an explicit
	// user choice. Other settings saves must preserve the existing marker.
	if current.UpdateChannel != req.Settings.UpdateChannel {
		req.Settings.UpdateChannelExplicit = true
	} else {
		req.Settings.UpdateChannelExplicit = current.UpdateChannelExplicit || req.Settings.UpdateChannelExplicit
	}
	// Fixed runtime ports and startup behaviour are not remotely configurable.
	req.Settings.HTTPPort = current.HTTPPort
	if err := s.manager.UpdateSettings(req.Settings); err != nil {
		s.mu.Unlock()
		writeError(w, 400, err.Error())
		return
	}
	s.pending = nil
	s.updateStatus = UpdateStatus{}
	s.checkID++ // Ignore any older in-flight check started with prior settings.
	if current.UpdateChannel != req.Settings.UpdateChannel {
		s.lastUpdateCheckAt = time.Time{}
	}
	s.mu.Unlock()
	if s.settingsChanged != nil {
		s.settingsChanged(s.manager.Settings())
	}
	writeJSON(w, 200, map[string]any{"ok": true, "settings": s.manager.Settings()})
}

type startupPreferenceRequest struct {
	Enabled *bool `json:"enabled"`
}

func (s *Server) startup(w http.ResponseWriter, r *http.Request) {
	if s.startupEnabled == nil || s.setStartupEnabled == nil {
		writeError(w, http.StatusServiceUnavailable, "Windows startup controls are unavailable in this build")
		return
	}
	switch r.Method {
	case http.MethodGet:
		enabled, err := s.startupEnabled()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not read the Windows startup preference")
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"enabled": enabled})
	case http.MethodPost:
		var req startupPreferenceRequest
		if err := decodeJSON(w, r, &req, 4<<10); err != nil || req.Enabled == nil {
			writeError(w, http.StatusBadRequest, "enabled must be true or false")
			return
		}
		if err := s.setStartupEnabled(*req.Enabled); err != nil {
			writeError(w, http.StatusInternalServerError, "could not save the Windows startup preference")
			return
		}
		enabled, err := s.startupEnabled()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "startup preference was changed but could not be verified")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "enabled": enabled})
	default:
		methodNotAllowed(w)
	}
}

type commandRequest struct {
	Action  string `json:"action"`
	Minutes int    `json:"minutes"`
	Name    string `json:"name"`
}

func (s *Server) command(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req commandRequest
	if err := decodeJSON(w, r, &req, 8<<10); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	var err error
	attribution := core.PlaybackAttribution{
		Source: "dashboard",
		Trigger: "Dashboard play",
	}
	if controller, ok := authenticatedControllerFromContext(r.Context()); ok {
		attribution.Source = "remote"
		attribution.Trigger = "Remote play"
		attribution.ControllerName = controller.Name
	}
	switch req.Action {
	case "play":
		err = s.manager.PlayWithAttribution(attribution)
	case "enable":
		err = s.manager.SetEnabled(true)
	case "disable":
		err = s.manager.SetEnabled(false)
	case "pause":
		if req.Minutes < 1 || req.Minutes > 1440 {
			err = errors.New("pause duration must be 1–1440 minutes")
		} else {
			s.manager.Pause(time.Duration(req.Minutes) * time.Minute)
		}
	case "resume":
		s.manager.Pause(0)
	case "selectSound":
		err = s.manager.SetCurrentSound(req.Name)
	case "previewSound":
		attribution.Trigger = "Sound preview"
		if attribution.Source == "remote" {
			attribution.Trigger = "Remote sound preview"
		}
		err = s.manager.PreviewSoundWithAttribution(req.Name, attribution)
	default:
		err = errors.New("unknown action")
	}
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "state": s.manager.State()})
}

func (s *Server) sounds(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, 200, s.manager.State().Sounds)
	case http.MethodPost:
		s.uploadSound(w, r)
	default:
		methodNotAllowed(w)
	}
}

var safeName = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func sanitiseSoundBase(filename string) string {
	originalName := filepath.Base(filename)
	base := strings.TrimSuffix(originalName, filepath.Ext(originalName))
	base = safeName.ReplaceAllString(base, "_")
	base = strings.Trim(base, "._-")
	if base == "" {
		base = "custom-sound"
	}
	// Keep filenames short enough for Windows filesystems and error messages.
	// safeName leaves ASCII only, so this byte limit is also a character limit.
	if len(base) > 96 {
		base = base[:96]
	}

	// Windows reserves device names even when an extension is present. Prefix
	// them so uploads such as CON.wav and AUX.wav remain usable on the host.
	upper := strings.ToUpper(base)
	reserved := upper == "CON" || upper == "PRN" || upper == "AUX" || upper == "NUL"
	if len(upper) == 4 && (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) {
		last := upper[3]
		reserved = reserved || (last >= '1' && last <= '9')
	}
	if reserved {
		base = "sound-" + base
	}
	return base
}

func (s *Server) uploadSound(w http.ResponseWriter, r *http.Request) {
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	r.Body = http.MaxBytesReader(w, r.Body, maxSoundBytes+(64<<10))
	if err := r.ParseMultipartForm(maxSoundBytes); err != nil {
		writeError(w, 413, "sound upload is too large or invalid")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if r.MultipartForm == nil || len(r.MultipartForm.File) != 1 ||
		len(r.MultipartForm.File["file"]) != 1 || len(r.MultipartForm.Value) != 0 {
		writeError(w, http.StatusBadRequest, "upload must contain exactly one WAV file and no extra fields")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, 400, "select a WAV file to upload")
		return
	}
	defer file.Close()
	if header.Size > maxSoundBytes {
		writeError(w, 413, "each sound must be 10 MB or smaller")
		return
	}
	base := sanitiseSoundBase(header.Filename)
	name := base + ".wav"
	data, err := io.ReadAll(io.LimitReader(file, maxSoundBytes+1))
	if err != nil {
		writeError(w, 400, "could not read upload")
		return
	}
	if int64(len(data)) > maxSoundBytes {
		writeError(w, 413, "each sound must be 10 MB or smaller")
		return
	}
	if err := validatePCMWave(data); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	entries, err := os.ReadDir(s.soundDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not inspect the sound library")
		return
	}
	total := int64(0)
	count := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".wav") {
			continue
		}
		count++
		info, infoErr := entry.Info()
		if infoErr != nil {
			writeError(w, http.StatusInternalServerError, "could not inspect an existing sound")
			return
		}
		total += info.Size()
	}
	if count >= maxSoundCount {
		writeError(w, 400, "sound library is full (64 sounds maximum)")
		return
	}
	if total+int64(len(data)) > maxTotalSoundBytes {
		writeError(w, 400, "sound library would exceed 100 MB")
		return
	}
	target := filepath.Join(s.soundDir, name)
	if _, err := os.Stat(target); err == nil {
		for i := 2; i < maxSoundCount+2; i++ {
			candidate := fmt.Sprintf("%s-%d.wav", base, i)
			candidatePath := filepath.Join(s.soundDir, candidate)
			_, statErr := os.Stat(candidatePath)
			if os.IsNotExist(statErr) {
				name = candidate
				target = candidatePath
				break
			}
			if statErr != nil {
				writeError(w, http.StatusInternalServerError, "could not check sound filename availability")
				return
			}
		}
		if name == base+".wav" {
			writeError(w, http.StatusConflict, "could not allocate a unique sound filename")
			return
		}
	} else if !os.IsNotExist(err) {
		writeError(w, http.StatusInternalServerError, "could not check sound filename availability")
		return
	}
	if err := saveSoundAtomically(s.soundDir, target, data); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save sound")
		return
	}
	writeJSON(w, 201, map[string]any{"ok": true, "name": name, "state": s.manager.State()})
}

func saveSoundAtomically(soundDir, target string, data []byte) error {
	if filepath.Clean(filepath.Dir(target)) != filepath.Clean(soundDir) || filepath.Base(target) == "." || filepath.Base(target) == "" {
		return errors.New("invalid sound destination")
	}
	file, err := os.CreateTemp(soundDir, ".fartclock-sound-*.tmp")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	// The temporary file is created in the destination directory, keeping the
	// replacement on the same volume and preventing readers seeing partial WAVs.
	return os.Rename(tempPath, target)
}

func validatePCMWave(data []byte) error {
	if len(data) < 44 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return errors.New("file is not a valid WAV audio file")
	}
	declared := int64(binary.LittleEndian.Uint32(data[4:8])) + 8
	if declared != int64(len(data)) || declared < 44 {
		return errors.New("WAV file has an invalid RIFF size")
	}
	var format, channels, bits, blockAlign uint16
	var rate, byteRate uint32
	var dataBytes int64
	hasFmt, hasData := false, false
	pos := int64(12)
	for pos+8 <= declared {
		chunkSize := int64(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		chunkStart := pos + 8
		chunkEnd := chunkStart + chunkSize
		if chunkEnd > declared || chunkEnd > int64(len(data)) {
			return errors.New("WAV file contains an invalid chunk")
		}
		switch string(data[pos : pos+4]) {
		case "fmt ":
			if hasFmt || chunkSize < 16 {
				return errors.New("WAV format chunk is missing, duplicated or too short")
			}
			f := data[chunkStart:chunkEnd]
			format = binary.LittleEndian.Uint16(f[0:2])
			channels = binary.LittleEndian.Uint16(f[2:4])
			rate = binary.LittleEndian.Uint32(f[4:8])
			byteRate = binary.LittleEndian.Uint32(f[8:12])
			blockAlign = binary.LittleEndian.Uint16(f[12:14])
			bits = binary.LittleEndian.Uint16(f[14:16])
			hasFmt = true
		case "data":
			if hasData {
				return errors.New("WAV file contains multiple audio data chunks")
			}
			dataBytes = chunkSize
			hasData = chunkSize > 0
		}
		pos = chunkEnd + (chunkSize & 1)
		if pos > declared {
			return errors.New("WAV chunk padding is incomplete")
		}
	}
	if pos != declared {
		return errors.New("WAV file contains an incomplete trailing chunk header")
	}
	if !hasFmt || !hasData {
		return errors.New("WAV file must contain format and audio data chunks")
	}
	if format != 1 {
		return errors.New("only uncompressed PCM WAV files are supported")
	}
	if channels < 1 || channels > 2 || rate < 8000 || rate > 96000 || (bits != 8 && bits != 16 && bits != 24 && bits != 32) {
		return errors.New("WAV must be mono/stereo PCM at 8–96 kHz and 8/16/24/32-bit")
	}
	expectedAlign := channels * (bits / 8)
	if bits%8 != 0 || blockAlign != expectedAlign || byteRate != rate*uint32(expectedAlign) || dataBytes%int64(blockAlign) != 0 {
		return errors.New("WAV audio format has inconsistent sample alignment or byte rate")
	}
	return nil
}

func (s *Server) soundItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		methodNotAllowed(w)
		return
	}
	if err := requireEmptyBody(w, r, 4<<10); err != nil {
		writeError(w, http.StatusBadRequest, "sound deletion does not accept a request body")
		return
	}
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	name := strings.TrimPrefix(r.URL.Path, "/api/sounds/")
	if name == "" || filepath.Base(name) != name || strings.Contains(name, "..") {
		writeError(w, 400, "invalid sound name")
		return
	}
	if err := s.manager.DeleteSound(name); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "state": s.manager.State()})
}

func (s *Server) connect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	s.mu.Lock()
	hostname := s.hostname
	deviceName := s.deviceName
	s.mu.Unlock()
	hostSession := s.isHostLocalRequest(r)
	if hostname == "" {
		hostname = config.MDNSHostname
	}
	settings := s.manager.Settings()
	scheme := "http"
	port := settings.HTTPPort
	if r.TLS != nil {
		available, httpsPort, _ := s.TLSIdentity()
		if !available {
			writeError(w, http.StatusServiceUnavailable, "remote HTTPS listener is unavailable")
			return
		}
		scheme = "https"
		port = httpsPort
		if requestHost, _, err := net.SplitHostPort(r.Host); err == nil && requestHost != "" {
			hostname = requestHost
		}
	} else if !s.isHostLocalRequest(r) {
		writeError(w, http.StatusForbidden, "remote connections require HTTPS")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"url":         fmt.Sprintf("%s://%s:%d", scheme, hostname, port),
		"hostname":    hostname,
		"deviceName":  deviceName,
		"hostSession": hostSession,
	})
}

func (s *Server) updateCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if err := requireEmptyBody(w, r, 4<<10); err != nil {
		writeError(w, http.StatusBadRequest, "update check does not accept a request body")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	result, err := s.performUpdateCheck(ctx)
	if err != nil {
		var rateLimitErr *updateCheckRateLimitError
		if errors.As(err, &rateLimitErr) {
			retryAfter := int((rateLimitErr.retryAfter + time.Second - 1) / time.Second)
			if retryAfter < 1 {
				retryAfter = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			writeError(w, http.StatusTooManyRequests, err.Error())
			return
		}
		if errors.Is(err, errUpdateCheckInProgress) || errors.Is(err, errUpdateInstalling) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, 502, err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) performUpdateCheck(ctx context.Context) (update.Result, error) {
	return s.performUpdateCheckWithCooldown(ctx, true)
}

func (s *Server) performUpdateCheckWithCooldown(ctx context.Context, enforceCooldown bool) (update.Result, error) {
	settings := s.manager.Settings()
	s.mu.Lock()
	if s.updateStatus.Checking {
		s.mu.Unlock()
		return update.Result{}, errUpdateCheckInProgress
	}
	if s.updateStatus.Installing {
		s.mu.Unlock()
		return update.Result{}, errUpdateInstalling
	}
	now := time.Now()
	if enforceCooldown && !s.lastUpdateCheckAt.IsZero() && now.Sub(s.lastUpdateCheckAt) < updateCheckCooldown {
		wait := updateCheckCooldown - now.Sub(s.lastUpdateCheckAt)
		s.mu.Unlock()
		return update.Result{}, &updateCheckRateLimitError{retryAfter: wait}
	}
	s.checkID++
	checkID := s.checkID
	if enforceCooldown {
		s.lastUpdateCheckAt = now
	}
	s.updateStatus = UpdateStatus{Checking: true}
	s.mu.Unlock()
	result, err := s.checkUpdate(ctx, s.version, settings.UpdateChannel)
	s.mu.Lock()
	defer s.mu.Unlock()
	if checkID != s.checkID {
		return update.Result{}, errors.New("update settings changed during the check; please try again")
	}
	if err != nil {
		s.pending = nil
		s.updateStatus = UpdateStatus{Checked: true, Error: err.Error()}
		return update.Result{}, err
	}
	if settings.UpdateChannel != s.manager.Settings().UpdateChannel {
		s.pending = nil
		s.updateStatus = UpdateStatus{}
		return update.Result{}, errors.New("update channel changed during the check; please try again")
	}
	if result.Available {
		m := result.Manifest
		s.pending = &m
	} else {
		s.pending = nil
	}
	s.updateStatus = UpdateStatus{Checked: true, Result: result}
	return result, nil
}

// CheckOnStartup performs the configured startup check without holding up the tray UI.
func (s *Server) CheckOnStartup(ctx context.Context) {
	go func() {
		checkCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		result, err := s.performUpdateCheckWithCooldown(checkCtx, false)
		cancel()
		if err != nil || !result.Available || s.manager.Settings().UpdateMode != "auto" {
			return
		}
		installCtx, installCancel := context.WithTimeout(ctx, 5*time.Minute)
		defer installCancel()
		// Automatic installation is explicitly opt-in in the dashboard. The
		// same trusted-host and SHA-256 checks run before Setup.exe is launched.
		_, _ = s.startPendingUpdate(installCtx)
	}()
}

func (s *Server) updateStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	s.mu.Lock()
	status := s.updateStatus
	s.mu.Unlock()
	writeJSON(w, 200, status)
}

func (s *Server) updateInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if err := requireEmptyBody(w, r, 4<<10); err != nil {
		writeError(w, http.StatusBadRequest, "update installation does not accept a request body")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	started, err := s.startPendingUpdate(ctx)
	if !started {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, updateInstallFailureMessage(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Verified installer launched. FartClock will close for the upgrade."})
}

func updateInstallFailureMessage(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "Update download was cancelled. The installer was not launched; your current installation was left unchanged."
	case errors.Is(err, context.DeadlineExceeded):
		return "The update download timed out. The installer was not launched; your current installation was left unchanged."
	default:
		return "The verified update installer could not be prepared or started. The current installation was left unchanged. Details: " + err.Error()
	}
}

// startPendingUpdate serialises all update-install paths, including a dashboard
// click and an explicitly enabled automatic startup update.
func (s *Server) startPendingUpdate(ctx context.Context) (bool, error) {
	s.mu.Lock()
	manifest := s.pending
	if s.updateStatus.Checking {
		s.mu.Unlock()
		return false, errUpdateCheckInProgress
	}
	if s.updateStatus.Installing {
		s.mu.Unlock()
		return false, errUpdateInstalling
	}
	if manifest == nil {
		s.mu.Unlock()
		return false, errors.New("check for an update first; no verified update is pending")
	}
	if s.installUpdate == nil {
		s.mu.Unlock()
		return false, errors.New("automatic installation is not available in this build")
	}
	s.updateStatus.Installing = true
	s.updateStatus.Launched = false
	s.updateStatus.Error = ""
	s.mu.Unlock()
	if err := s.installUpdate(ctx, *manifest); err != nil {
		s.mu.Lock()
		s.updateStatus.Installing = false
		s.updateStatus.Launched = false
		s.updateStatus.Error = updateInstallFailureMessage(err)
		s.mu.Unlock()
		return true, err
	}
	s.mu.Lock()
	s.updateStatus.Launched = true
	s.mu.Unlock()
	return true, nil
}

func (s *Server) localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Validate Host independently of the source IP. A loopback/LAN client
		// must not be able to reach this handler through an attacker-controlled
		// DNS-rebinding hostname.
		if !s.allowedRequestHost(r.Host, r.TLS != nil) {
			http.Error(w, "unrecognised FartClock host", http.StatusForbidden)
			return
		}

		remoteHost, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "invalid remote address", http.StatusBadRequest)
			return
		}
		remoteIP := net.ParseIP(remoteHost)
		if remoteIP == nil || (!remoteIP.IsLoopback() && !isLocalSubnet(remoteIP)) {
			http.Error(w, "FartClock only accepts same-network connections", http.StatusForbidden)
			return
		}

		origin := r.Header.Get("Origin")
		if origin == "" {
			// Browser fetches for state-changing methods carry Origin. Requiring
			// it prevents cross-site form submissions from controlling the app.
			if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
				http.Error(w, "same-origin request required", http.StatusForbidden)
				return
			}
		} else {
			u, parseErr := neturl(origin)
			expectedScheme := "http"
			if r.TLS != nil {
				expectedScheme = "https"
			}
			if parseErr != nil || u.Scheme != expectedScheme || u.User != nil || u.Path != "" ||
				u.RawQuery != "" || u.Fragment != "" || !sameHost(u, r.Host) {
				http.Error(w, "cross-origin request blocked", http.StatusForbidden)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

// allowedRequestHost accepts only the installation's advertised mDNS name or
// an address assigned directly to this computer, on the matching HTTP dashboard
// or dedicated HTTPS controller port. It deliberately rejects arbitrary hostnames
// or every address in the local subnet.
func (s *Server) allowedRequestHost(raw string, secure bool) bool {
	host, port, err := net.SplitHostPort(raw)
	if err != nil {
		return false
	}
	tlsAvailable, httpsPort, _ := s.TLSIdentity()
	httpPort := s.manager.Settings().HTTPPort
	if !secure {
		if port != strconv.Itoa(httpPort) {
			return false
		}
	} else if !tlsAvailable || port != strconv.Itoa(httpsPort) {
		return false
	}
	host = strings.TrimSuffix(strings.ToLower(strings.Trim(host, "[]")), ".")
	s.mu.Lock()
	expectedHostname := strings.TrimSuffix(strings.ToLower(s.hostname), ".")
	s.mu.Unlock()
	if host == expectedHostname || host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	return isLocalInterfaceAddress(ip)
}

func isLocalInterfaceAddress(target net.IP) bool {
	interfaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			localIP, _, parseErr := net.ParseCIDR(addr.String())
			if parseErr == nil && localIP.Equal(target) {
				return true
			}
		}
	}
	return false
}

func isLocalSubnet(remote net.IP) bool {
	interfaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			_, subnet, err := net.ParseCIDR(addr.String())
			if err == nil && subnet.Contains(remote) {
				return true
			}
		}
	}
	return remote.IsLinkLocalUnicast()
}

func neturl(raw string) (*url.URL, error)   { return url.Parse(raw) }
func sameHost(u *url.URL, host string) bool { return strings.EqualFold(u.Host, host) }
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'; font-src 'self' data:; object-src 'none'; base-uri 'none'; form-action 'self'; frame-src 'none'; frame-ancestors 'none'")
		if r.TLS != nil {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		if r.URL.Path == "/" || strings.HasPrefix(r.URL.Path, "/assets/") ||
			strings.HasPrefix(r.URL.Path, "/api/") {
			// The dashboard assets are intentionally unversioned, and API
			// responses may contain controller/device state. Do not let browsers
			// keep stale UI files or cache local control data between sessions.
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func requireEmptyBody(w http.ResponseWriter, r *http.Request, max int64) error {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, max))
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(body)) != 0 {
		return errors.New("request body must be empty")
	}
	return nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, max int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, max)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		return errors.New("request must contain one JSON object")
	}
	return nil
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}
func methodNotAllowed(w http.ResponseWriter) {
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}
