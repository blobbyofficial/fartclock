package server

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
	"github.com/blobbyofficial/fartclock/internal/core"
	"github.com/blobbyofficial/fartclock/internal/update"
)

func pcmWAV() []byte {
	// RIFF + WAVE, followed by PCM fmt and one stereo frame.
	b := make([]byte, 46)
	copy(b[0:4], "RIFF")
	binary.LittleEndian.PutUint32(b[4:8], uint32(len(b)-8))
	copy(b[8:12], "WAVE")
	copy(b[12:16], "fmt ")
	binary.LittleEndian.PutUint32(b[16:20], 16)
	binary.LittleEndian.PutUint16(b[20:22], 1)
	binary.LittleEndian.PutUint16(b[22:24], 1)
	binary.LittleEndian.PutUint32(b[24:28], 44100)
	binary.LittleEndian.PutUint32(b[28:32], 88200)
	binary.LittleEndian.PutUint16(b[32:34], 2)
	binary.LittleEndian.PutUint16(b[34:36], 16)
	copy(b[36:40], "data")
	binary.LittleEndian.PutUint32(b[40:44], 2)
	binary.LittleEndian.PutUint16(b[44:46], 0)
	return b
}

func TestValidatePCMWave(t *testing.T) {
	if err := validatePCMWave(pcmWAV()); err != nil {
		t.Fatalf("valid PCM WAV rejected: %v", err)
	}
}

func TestValidatePCMWaveRejectsMalformedChunks(t *testing.T) {
	bad := pcmWAV()
	binary.LittleEndian.PutUint32(bad[16:20], 0xffffffff)
	if err := validatePCMWave(bad); err == nil {
		t.Fatal("expected invalid chunk size to be rejected")
	}
}

func TestValidatePCMWaveRejectsNonPCM(t *testing.T) {
	bad := pcmWAV()
	binary.LittleEndian.PutUint16(bad[20:22], 3)
	if err := validatePCMWave(bad); err == nil {
		t.Fatal("expected non-PCM audio to be rejected")
	}
}

func TestEmbeddedDashboardAndAssetsAreServed(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), pcmWAV(), 0o600); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	handler := New(manager, sounds, "test", nil).Handler()
	for _, test := range []struct{ path, wantType, wantBody string }{
		{"/", "text/html; charset=utf-8", "FartClock"},
		{"/assets/dashboard.css", "text/css; charset=utf-8", ".sidebar"},
		{"/assets/dashboard.js", "text/javascript; charset=utf-8", "previewSound"},
		{"/assets/icon.svg", "image/svg+xml", "<svg"},
	} {
		req := httptest.NewRequest("GET", "http://127.0.0.1:47821"+test.path, nil)
		req.RemoteAddr = "127.0.0.1:12345"
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != 200 {
			t.Fatalf("GET %s returned %d: %s", test.path, res.Code, res.Body.String())
		}
		if got := res.Header().Get("Content-Type"); got != test.wantType {
			t.Errorf("GET %s content type=%q want %q", test.path, got, test.wantType)
		}
		if got := res.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET %s Cache-Control=%q, want no-store", test.path, got)
		}
		if !strings.Contains(res.Body.String(), test.wantBody) {
			t.Errorf("GET %s body missing %q", test.path, test.wantBody)
		}
	}
}

func TestSchedulePageDisclosesBestEffortTiming(t *testing.T) {
	data, err := webContent.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, expected := range []string{
		"id=\"scheduleAccuracyNote\"",
		"best-effort, not real-time",
		"sleep/resume",
		"requested timer cadence",
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("Victim Schedule page is missing timing disclosure %q", expected)
		}
	}
}

func TestDiagnosticsExportOmitsPrivateDataAndSecrets(t *testing.T) {
	api := newPairingTestServer(t)
	api.SetHostname("fartclock-test-install.local")
	if err := api.SetTLSIdentity(config.DefaultHTTPSPort, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}

	const controllerToken = "controller-secret-that-must-never-be-exported"
	const controllerName = "Private Controller Name"
	const privateSoundName = "private-user-recording.wav"
	const privateEventMessage = "private event text must never be exported"
	api.auth.mu.Lock()
	api.auth.store.RemoteControlEnabled = true
	api.auth.store.Controllers = []storedController{{
		ID: "0123456789abcdef0123456789abcdef",
		Name: controllerName,
		TokenHash: hashCredential(controllerToken),
		CreatedAt: time.Now().Add(-time.Hour),
		LastSeenAt: time.Now(),
		ExpiresAt: time.Now().Add(time.Hour),
	}}
	api.auth.mu.Unlock()
	if err := os.WriteFile(filepath.Join(api.soundDir, privateSoundName), pcmWAV(), 0o600); err != nil {
		t.Fatal(err)
	}
	api.manager.RecordEvent("warning", privateEventMessage)

	response := hostRequest(t, api, http.MethodGet, "/api/host/diagnostics", "")
	if response.Code != http.StatusOK {
		t.Fatalf("diagnostics export returned %d: %s", response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("diagnostics content type=%q", got)
	}
	if got := response.Header().Get("Content-Disposition"); !strings.Contains(got, "fartclock-diagnostics.json") {
		t.Fatalf("diagnostics Content-Disposition=%q", got)
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("diagnostics Cache-Control=%q, want no-store", got)
	}

	var report diagnosticsReport
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode diagnostics report: %v", err)
	}
	if report.SchemaVersion != 1 || report.Application.Version != "test" {
		t.Fatalf("diagnostics report omitted its schema or app version: %#v", report)
	}
	if !report.Host.HostnameConfigured ||
		!report.Host.ControllerHTTPSAvailable ||
		!report.Host.RemoteControlEnabled ||
		report.Host.TrustedDeviceCount != 1 ||
		!report.Host.TrustStoreHealthy {
		t.Fatalf("diagnostics report omitted host status: %#v", report.Host)
	}
	if report.Activity.WarningCount < 1 {
		t.Fatalf("diagnostics report omitted warning count: %#v", report.Activity)
	}

	body := response.Body.String()
	for _, privateValue := range []string{
		controllerToken,
		hashCredential(controllerToken),
		controllerName,
		"fartclock-test-install.local",
		privateSoundName,
		privateEventMessage,
		api.soundDir,
		filepath.Join(filepath.Dir(api.soundDir), "controllers.json"),
	} {
		if strings.Contains(body, privateValue) {
			t.Fatalf("diagnostics export leaked private value %q: %s", privateValue, body)
		}
	}
}

func TestDiagnosticsExportIsHostOnlyAndReadOnly(t *testing.T) {
	api := newPairingTestServer(t)

	remote := httptest.NewRequest(http.MethodGet, "http://fartclock-test-install.local:47821/api/host/diagnostics", nil)
	remote.RemoteAddr = "192.0.2.25:45678"
	blocked := httptest.NewRecorder()
	api.authenticationRequired(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(blocked, remote)
	if blocked.Code != http.StatusForbidden {
		t.Fatalf("non-host diagnostics request returned %d, wanted 403", blocked.Code)
	}

	wrongMethod := hostRequest(t, api, http.MethodPost, "/api/host/diagnostics", "{}")
	if wrongMethod.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST diagnostics returned %d, wanted 405: %s", wrongMethod.Code, wrongMethod.Body.String())
	}
}

func TestUnavailableUpdateFeedLeavesDashboardResponsive(t *testing.T) {
	api := newPairingTestServer(t)
	api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
		return update.Result{}, fmt.Errorf("simulated update feed unavailable")
	}

	check := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
	if check.Code != http.StatusBadGateway {
		t.Fatalf("unavailable update feed returned %d, wanted 502: %s", check.Code, check.Body.String())
	}
	if !strings.Contains(check.Body.String(), "simulated update feed unavailable") {
		t.Fatalf("update failure did not explain the problem: %s", check.Body.String())
	}

	statusResponse := hostRequest(t, api, http.MethodGet, "/api/update/status", "")
	if statusResponse.Code != http.StatusOK {
		t.Fatalf("update status became unavailable after feed failure: %d: %s", statusResponse.Code, statusResponse.Body.String())
	}
	var status UpdateStatus
	if err := json.Unmarshal(statusResponse.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if !status.Checked || status.Checking || status.Error != "simulated update feed unavailable" {
		t.Fatalf("update status did not retain the failed check: %#v", status)
	}

	stateResponse := hostRequest(t, api, http.MethodGet, "/api/state", "")
	if stateResponse.Code != http.StatusOK {
		t.Fatalf("dashboard state became unavailable after update failure: %d: %s", stateResponse.Code, stateResponse.Body.String())
	}
}

func TestUpdateInstallFailureMessageExplainsSafeRecovery(t *testing.T) {
	got := updateInstallFailureMessage(errors.New("launch verified installer: access is denied"))
	if !strings.Contains(got, "The current installation was left unchanged") {
		t.Fatalf("failure message does not explain installation preservation: %q", got)
	}
	if !strings.Contains(got, "access is denied") {
		t.Fatalf("failure message dropped the underlying launch detail: %q", got)
	}
}

func TestUpdateInstallHTTPRequestCancellationReachesDownloader(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port

	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.HTTPPort = port
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "0.1.0", settings, nil, nil)
	if err != nil {
		listener.Close()
		t.Fatal(err)
	}
	defer manager.Close()

	manifest := update.Manifest{
		Version: "0.1.1", Channel: "stable", Published: true,
		InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.1.1/FartClock-Setup.exe",
		SHA256: strings.Repeat("a", 64),
	}
	started := make(chan struct{})
	api := New(manager, sounds, "0.1.0", nil)
	api.pending = &manifest
	api.installUpdate = func(ctx context.Context, _ update.Manifest) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}

	requestFinished := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.Handler().ServeHTTP(w, r)
		if r.URL.Path == "/api/update/install" {
			close(requestFinished)
		}
	})
	httpServer := &http.Server{Handler: handler}
	go func() { _ = httpServer.Serve(listener) }()
	defer httpServer.Close()

	baseURL := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	ctx, cancel := context.WithCancel(context.Background())
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/update/install", nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	request.Header.Set("Origin", baseURL)
	requestDone := make(chan error, 1)
	go func() {
		response, requestErr := http.DefaultClient.Do(request)
		if response != nil {
			response.Body.Close()
		}
		requestDone <- requestErr
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("HTTP update request did not reach the installer callback")
	}
	cancel()
	select {
	case <-requestDone:
	case <-time.After(2 * time.Second):
		t.Fatal("cancelled HTTP update request did not return promptly")
	}
	select {
	case <-requestFinished:
	case <-time.After(2 * time.Second):
		t.Fatal("HTTP update handler did not finish after request cancellation")
	}

	statusRequest, err := http.NewRequest(http.MethodGet, baseURL+"/api/update/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	statusResponse, err := http.DefaultClient.Do(statusRequest)
	if err != nil {
		t.Fatalf("read update status after cancellation: %v", err)
	}
	defer statusResponse.Body.Close()
	if statusResponse.StatusCode != http.StatusOK {
		t.Fatalf("update status returned %d", statusResponse.StatusCode)
	}
	var status UpdateStatus
	if err := json.NewDecoder(statusResponse.Body).Decode(&status); err != nil {
		t.Fatal(err)
	}
	if status.Installing || status.Launched {
		t.Fatalf("cancelled HTTP request left unsafe update state: %#v", status)
	}
	if status.Error != "Update download was cancelled. The installer was not launched; your current installation was left unchanged." {
		t.Fatalf("HTTP cancellation did not reach downloader/status: %q", status.Error)
	}
	api.mu.Lock()
	pending := api.pending
	api.mu.Unlock()
	if pending == nil || pending.Version != manifest.Version {
		t.Fatal("HTTP cancellation discarded the verified pending manifest")
	}
}

func TestCancelledUpdateInstallReportsSafeStatusAndKeepsPendingManifest(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "0.1.0", config.Defaults(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	manifest := update.Manifest{
		Version: "0.1.1", Channel: "stable", Published: true,
		InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.1.1/FartClock-Setup.exe",
		SHA256: strings.Repeat("a", 64),
	}
	started := make(chan struct{})
	api := New(manager, sounds, "0.1.0", nil)
	api.pending = &manifest
	api.installUpdate = func(ctx context.Context, _ update.Manifest) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, installErr := api.startPendingUpdate(ctx)
		done <- installErr
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("update installer callback did not start")
	}
	cancel()
	select {
	case installErr := <-done:
		if !errors.Is(installErr, context.Canceled) {
			t.Fatalf("cancelled update returned %v, want context.Canceled", installErr)
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled update did not return promptly")
	}

	api.mu.Lock()
	status := api.updateStatus
	pending := api.pending
	api.mu.Unlock()
	if status.Installing || status.Launched {
		t.Fatalf("cancelled update was reported as active/launched: %#v", status)
	}
	if status.Error != "Update download was cancelled. The installer was not launched; your current installation was left unchanged." {
		t.Fatalf("cancelled update has unclear recovery status: %q", status.Error)
	}
	if pending == nil || pending.Version != manifest.Version {
		t.Fatal("cancelling a download discarded the verified update manifest")
	}
}

func TestUpdateInstallerCannotBeLaunchedTwiceConcurrently(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), pcmWAV(), 0o600); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "0.1.0", config.Defaults(), func(string, bool) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	started := make(chan struct{})
	finish := make(chan struct{})
	var installs atomic.Int32
	api := New(manager, sounds, "0.1.0", func(context.Context, update.Manifest) error {
		installs.Add(1)
		select {
		case <-started:
		default:
			close(started)
		}
		<-finish
		return nil
	})
	api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
		return update.Result{Available: true, Manifest: update.Manifest{Version: "0.1.1", Channel: "stable", Published: true, InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.1.1/FartClock-Setup.exe", SHA256: strings.Repeat("a", 64)}}, nil
	}
	checkReq := httptest.NewRequest("POST", "http://127.0.0.1:47821/api/update/check", nil)
	checkReq.RemoteAddr = "127.0.0.1:12345"
	checkReq.Header.Set("Origin", "http://127.0.0.1:47821")
	checkRes := httptest.NewRecorder()
	api.Handler().ServeHTTP(checkRes, checkReq)
	if checkRes.Code != 200 {
		t.Fatalf("check returned %d: %s", checkRes.Code, checkRes.Body.String())
	}
	firstDone := make(chan int, 1)
	go func() {
		req := httptest.NewRequest("POST", "http://127.0.0.1:47821/api/update/install", nil)
		req.RemoteAddr = "127.0.0.1:12345"
		req.Header.Set("Origin", "http://127.0.0.1:47821")
		res := httptest.NewRecorder()
		api.Handler().ServeHTTP(res, req)
		firstDone <- res.Code
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("installer callback did not start")
	}
	secondReq := httptest.NewRequest("POST", "http://127.0.0.1:47821/api/update/install", nil)
	secondReq.RemoteAddr = "127.0.0.1:12345"
	secondReq.Header.Set("Origin", "http://127.0.0.1:47821")
	secondRes := httptest.NewRecorder()
	api.Handler().ServeHTTP(secondRes, secondReq)
	if secondRes.Code != 409 {
		t.Fatalf("second install returned %d, wanted 409", secondRes.Code)
	}

	// Settings writes must be rejected while the installer is active. This
	// guards the same server mutex boundary used to start an installation.
	beforeSettings := manager.Settings()
	changedSettings := beforeSettings
	changedSettings.UpdateChannel = "beta"
	settingsBody, err := json.Marshal(map[string]any{"settings": changedSettings})
	if err != nil {
		t.Fatal(err)
	}
	settingsReq := httptest.NewRequest("POST", "http://127.0.0.1:47821/api/settings", bytes.NewReader(settingsBody))
	settingsReq.RemoteAddr = "127.0.0.1:12345"
	settingsReq.Header.Set("Origin", "http://127.0.0.1:47821")
	settingsReq.Header.Set("Content-Type", "application/json")
	settingsRes := httptest.NewRecorder()
	api.Handler().ServeHTTP(settingsRes, settingsReq)
	if settingsRes.Code != http.StatusConflict {
		t.Fatalf("settings update during install returned %d, wanted 409: %s", settingsRes.Code, settingsRes.Body.String())
	}
	if got := manager.Settings().UpdateChannel; got != beforeSettings.UpdateChannel {
		t.Fatalf("settings changed during installation: update channel=%q, want %q", got, beforeSettings.UpdateChannel)
	}
	close(finish)
	select {
	case code := <-firstDone:
		if code != 200 {
			t.Fatalf("first install returned %d", code)
		}
	case <-time.After(time.Second):
		t.Fatal("first install handler did not complete")
	}
	if installs.Load() != 1 {
		t.Fatalf("installer called %d times, wanted 1", installs.Load())
	}
	api.mu.Lock()
	launched := api.updateStatus.Launched
	api.mu.Unlock()
	if !launched {
		t.Fatal("successful installer callback was not reflected as launched")
	}
}

func TestLocalOnlyRejectsOutsideSubnet(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	handler := New(manager, sounds, "test", nil).Handler()
	req := httptest.NewRequest("GET", "http://fartclock.local:47821/", nil)
	req.RemoteAddr = "198.51.100.22:12345"
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != 403 {
		t.Fatalf("outside-subnet request returned %d, wanted 403", res.Code)
	}
}

func TestCheckOnStartupInstallsOnlyInAutoMode(t *testing.T) {
	for _, mode := range []string{"startup", "auto"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			sounds := filepath.Join(dir, "sounds")
			if err := os.MkdirAll(sounds, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(sounds, "default.wav"), pcmWAV(), 0o600); err != nil {
				t.Fatal(err)
			}
			settings := config.Defaults()
			settings.UpdateMode = mode
			manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "0.1.0", settings, func(string, bool) error { return nil }, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer manager.Close()

			checked := make(chan struct{}, 1)
			installed := make(chan struct{}, 1)
			api := New(manager, sounds, "0.1.0", func(context.Context, update.Manifest) error {
				installed <- struct{}{}
				return nil
			})
			api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
				checked <- struct{}{}
				return update.Result{Available: true, Manifest: update.Manifest{
					Version: "0.1.1", Channel: "stable", Published: true,
					InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.1.1/FartClock-Setup.exe",
					SHA256:       strings.Repeat("a", 64),
				}}, nil
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			api.CheckOnStartup(ctx)

			select {
			case <-checked:
			case <-time.After(time.Second):
				t.Fatal("startup update check did not run")
			}
			if mode == "auto" {
				select {
				case <-installed:
				case <-time.After(time.Second):
					t.Fatal("auto mode did not launch the verified installer callback")
				}
				api.mu.Lock()
				installing := api.updateStatus.Installing
				api.mu.Unlock()
				if !installing {
					t.Fatal("update status should remain installing after installer launch")
				}
			} else {
				select {
				case <-installed:
					t.Fatal("startup-check mode must not install without user confirmation")
				case <-time.After(40 * time.Millisecond):
				}
			}
		})
	}
}


func TestLocalOnlyRejectsUntrustedHostOnLoopback(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	api := New(manager, sounds, "test", nil)
	req := httptest.NewRequest("GET", "http://attacker.example:47821/", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != 403 {
		t.Fatalf("untrusted Host returned %d, wanted 403", res.Code)
	}
}

func TestLocalOnlyRejectsDNSRebindingHostFromLocalInterfaceAddress(t *testing.T) {
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	var localIP net.IP
	for _, address := range addresses {
		ipNet, ok := address.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipNet.IP.To4()
		if ip != nil && !ip.IsLoopback() {
			localIP = ip
			break
		}
	}
	if localIP == nil {
		t.Skip("no non-loopback IPv4 interface is available on this runner")
	}

	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	api := New(manager, sounds, "test", nil)
	req := httptest.NewRequest(http.MethodGet, "http://attacker.example:47821/", nil)
	// Use an address assigned to this computer so the source-IP/subnet check
	// would pass. The untrusted Host must still be rejected independently.
	req.RemoteAddr = net.JoinHostPort(localIP.String(), "12345")
	res := httptest.NewRecorder()
	api.localOnly(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("DNS-rebinding Host from local interface address returned %d, wanted 403: %s", res.Code, res.Body.String())
	}
}

func TestLocalOnlyRejectsCrossOriginAndOriginlessMutations(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	api := New(manager, sounds, "test", nil)
	for name, origin := range map[string]string{
		"cross-origin": "http://attacker.example:47821",
		"missing-origin": "",
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "http://127.0.0.1:47821/api/command", strings.NewReader(`{"action":"disable"}`))
			req.RemoteAddr = "127.0.0.1:12345"
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			res := httptest.NewRecorder()
			api.Handler().ServeHTTP(res, req)
			if res.Code != 403 {
				t.Fatalf("unsafe request returned %d, wanted 403: %s", res.Code, res.Body.String())
			}
		})
	}
}

func TestLocalOnlyAllowsSameOriginMutation(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	api := New(manager, sounds, "test", nil)
	req := httptest.NewRequest("POST", "http://127.0.0.1:47821/api/command", strings.NewReader(`{"action":"disable"}`))
	req.Header.Set("Origin", "http://127.0.0.1:47821")
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:12345"
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != 200 {
		t.Fatalf("same-origin request returned %d: %s", res.Code, res.Body.String())
	}
}

func TestConnectReturnsPersistentInstallationHostname(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	api := New(manager, sounds, "test", nil)
	api.SetHostname("fartclock-0123456789ab.local")
	req := httptest.NewRequest("GET", "http://localhost:47821/api/connect", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != 200 {
		t.Fatalf("connect returned %d: %s", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"url":"http://fartclock-0123456789ab.local:47821"`) {
		t.Fatalf("connect response did not contain the persistent host and port: %s", res.Body.String())
	}
}


func newUploadSoundRequest(filename string, data []byte) (*http.Request, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	if _, err := file.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:47821/api/sounds", &body)
	req.RemoteAddr = "127.0.0.1:45678"
	req.Header.Set("Origin", "http://127.0.0.1:47821")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req, nil
}

func uploadSoundRequest(t *testing.T, api *Server, filename string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	req, err := newUploadSoundRequest(filename, data)
	if err != nil {
		t.Fatal(err)
	}
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	return res
}

func TestSoundUploadSanitisesFilenameAndKeepsFileInsideLibrary(t *testing.T) {
	api := newPairingTestServer(t)
	res := uploadSoundRequest(t, api, "../../../../outside name.wav", pcmWAV())
	if res.Code != http.StatusCreated {
		t.Fatalf("upload returned %d: %s", res.Code, res.Body.String())
	}
	var response struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Name != "outside_name.wav" {
		t.Fatalf("sanitised filename=%q, wanted outside_name.wav", response.Name)
	}
	if data, err := os.ReadFile(filepath.Join(api.soundDir, response.Name)); err != nil || !bytes.Equal(data, pcmWAV()) {
		t.Fatalf("uploaded file was not stored correctly: %v", err)
	}
	outside := filepath.Join(filepath.Dir(api.soundDir), "outside_name.wav")
	if _, err := os.Stat(outside); !os.IsNotExist(err) {
		t.Fatalf("upload escaped the sound library; outside path stat error=%v", err)
	}
}

func TestSoundUploadSanitisesWindowsReservedFilenames(t *testing.T) {
	api := newPairingTestServer(t)
	tests := []struct {
		filename string
		want     string
	}{
		{filename: "CON.wav", want: "sound-CON.wav"},
		{filename: "prn.wav", want: "sound-prn.wav"},
		{filename: "AUX.wav", want: "sound-AUX.wav"},
		{filename: "NUL.wav", want: "sound-NUL.wav"},
		{filename: "COM1.wav", want: "sound-COM1.wav"},
		{filename: "lpt9.wav", want: "sound-lpt9.wav"},
	}
	for _, test := range tests {
		t.Run(test.filename, func(t *testing.T) {
			res := uploadSoundRequest(t, api, test.filename, pcmWAV())
			if res.Code != http.StatusCreated {
				t.Fatalf("reserved-name upload returned %d: %s", res.Code, res.Body.String())
			}
			var response struct {
				Name string `json:"name"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if response.Name != test.want {
				t.Fatalf("sanitised name=%q, want %q", response.Name, test.want)
			}
			if _, err := os.Stat(filepath.Join(api.soundDir, response.Name)); err != nil {
				t.Fatalf("sanitised file does not exist: %v", err)
			}
		})
	}
}

func TestSoundUploadTruncatesVeryLongFilenamesSafely(t *testing.T) {
	api := newPairingTestServer(t)
	filename := strings.Repeat("x", 120) + ".wav"
	res := uploadSoundRequest(t, api, filename, pcmWAV())
	if res.Code != http.StatusCreated {
		t.Fatalf("long filename upload returned %d: %s", res.Code, res.Body.String())
	}
	var response struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(strings.TrimSuffix(response.Name, ".wav")) != 96 {
		t.Fatalf("sanitised base filename has %d characters, want 96: %q", len(strings.TrimSuffix(response.Name, ".wav")), response.Name)
	}
	if _, err := os.Stat(filepath.Join(api.soundDir, response.Name)); err != nil {
		t.Fatalf("truncated sound file does not exist: %v", err)
	}
}

func TestSoundUploadRejectsInvalidWAVWithoutWritingFile(t *testing.T) {
	api := newPairingTestServer(t)
	res := uploadSoundRequest(t, api, "broken.wav", []byte("not a wav"))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid WAV upload returned %d, wanted 400: %s", res.Code, res.Body.String())
	}
	entries, err := os.ReadDir(api.soundDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("invalid WAV upload left %d files behind", len(entries))
	}
}

func TestSoundUploadRejectsOversizedFile(t *testing.T) {
	api := newPairingTestServer(t)
	payload := make([]byte, maxSoundBytes+1)
	res := uploadSoundRequest(t, api, "too-large.wav", payload)
	if res.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized upload returned %d, wanted 413: %s", res.Code, res.Body.String())
	}
	entries, err := os.ReadDir(api.soundDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("oversized upload left %d files behind", len(entries))
	}
}

func TestSoundUploadSerialisesDuplicateFilenames(t *testing.T) {
	api := newPairingTestServer(t)
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	requests := make([]*http.Request, 2)
	for i := range requests {
		req, err := newUploadSoundRequest("same.wav", pcmWAV())
		if err != nil {
			t.Fatal(err)
		}
		requests[i] = req
	}
	for _, req := range requests {
		wg.Add(1)
		go func(request *http.Request) {
			defer wg.Done()
			res := httptest.NewRecorder()
			api.Handler().ServeHTTP(res, request)
			codes <- res.Code
		}(req)
	}
	wg.Wait()
	close(codes)
	for code := range codes {
		if code != http.StatusCreated {
			t.Fatalf("concurrent upload returned %d, wanted 201", code)
		}
	}
	entries, err := os.ReadDir(api.soundDir)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, entry := range entries {
		found[entry.Name()] = true
	}
	if !found["same.wav"] || !found["same-2.wav"] {
		t.Fatalf("duplicate uploads should receive unique names, found %#v", found)
	}
}

func TestSoundUploadEnforcesTotalStorageLimit(t *testing.T) {
	api := newPairingTestServer(t)
	largeFile := filepath.Join(api.soundDir, "existing-large.wav")
	file, err := os.Create(largeFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(maxTotalSoundBytes); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	res := uploadSoundRequest(t, api, "would-exceed-library.wav", pcmWAV())
	if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "sound library would exceed 100 MB") {
		t.Fatalf("upload beyond storage quota returned %d: %s", res.Code, res.Body.String())
	}
	info, err := os.Stat(largeFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != maxTotalSoundBytes {
		t.Fatalf("rejected upload changed existing sound size to %d", info.Size())
	}
	entries, err := os.ReadDir(api.soundDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("rejected upload left an extra file behind: found %d entries", len(entries))
	}
}

func TestConcurrentSoundUploadsCannotExceedStorageLimit(t *testing.T) {
	api := newPairingTestServer(t)
	payload := pcmWAV()
	reservedFile := filepath.Join(api.soundDir, "reserved-space.wav")
	file, err := os.Create(reservedFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(maxTotalSoundBytes - int64(len(payload))); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	requests := make([]*http.Request, 2)
	for i, name := range []string{"last-bytes-one.wav", "last-bytes-two.wav"} {
		req, err := newUploadSoundRequest(name, payload)
		if err != nil {
			t.Fatal(err)
		}
		requests[i] = req
	}

	var wg sync.WaitGroup
	type uploadResult struct {
		code int
		body string
	}
	results := make(chan uploadResult, len(requests))
	for _, req := range requests {
		wg.Add(1)
		go func(request *http.Request) {
			defer wg.Done()
			res := httptest.NewRecorder()
			api.Handler().ServeHTTP(res, request)
			results <- uploadResult{code: res.Code, body: res.Body.String()}
		}(req)
	}
	wg.Wait()
	close(results)

	created, rejected := 0, 0
	for result := range results {
		switch result.code {
		case http.StatusCreated:
			created++
		case http.StatusBadRequest:
			rejected++
			if !strings.Contains(result.body, "sound library would exceed 100 MB") {
				t.Fatalf("rejected concurrent upload had an unexpected response: %s", result.body)
			}
		default:
			t.Fatalf("concurrent upload returned unexpected status %d: %s", result.code, result.body)
		}
	}
	if created != 1 || rejected != 1 {
		t.Fatalf("concurrent uploads at the final storage allowance: created=%d rejected=%d, wanted one of each", created, rejected)
	}

	entries, err := os.ReadDir(api.soundDir)
	if err != nil {
		t.Fatal(err)
	}
	var total int64
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		total += info.Size()
	}
	if total != maxTotalSoundBytes {
		t.Fatalf("sound library size after concurrent uploads=%d, want exactly %d", total, maxTotalSoundBytes)
	}
}

func TestConcurrentSoundUploadsCannotExceedSoundCountLimit(t *testing.T) {
	api := newPairingTestServer(t)
	for i := 0; i < maxSoundCount-1; i++ {
		name := filepath.Join(api.soundDir, fmt.Sprintf("existing-%02d.wav", i))
		if err := os.WriteFile(name, []byte("existing"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	requests := make([]*http.Request, 2)
	for i, name := range []string{"final-slot-one.wav", "final-slot-two.wav"} {
		req, err := newUploadSoundRequest(name, pcmWAV())
		if err != nil {
			t.Fatal(err)
		}
		requests[i] = req
	}

	var wg sync.WaitGroup
	type uploadResult struct {
		code int
		body string
	}
	results := make(chan uploadResult, len(requests))
	for _, req := range requests {
		wg.Add(1)
		go func(request *http.Request) {
			defer wg.Done()
			res := httptest.NewRecorder()
			api.Handler().ServeHTTP(res, request)
			results <- uploadResult{code: res.Code, body: res.Body.String()}
		}(req)
	}
	wg.Wait()
	close(results)

	created, rejected := 0, 0
	for result := range results {
		switch result.code {
		case http.StatusCreated:
			created++
		case http.StatusBadRequest:
			rejected++
			if !strings.Contains(result.body, "sound library is full") {
				t.Fatalf("rejected concurrent upload had an unexpected response: %s", result.body)
			}
		default:
			t.Fatalf("concurrent upload returned unexpected status %d: %s", result.code, result.body)
		}
	}
	if created != 1 || rejected != 1 {
		t.Fatalf("concurrent uploads at the final slot: created=%d rejected=%d, wanted one of each", created, rejected)
	}
	entries, err := os.ReadDir(api.soundDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != maxSoundCount {
		t.Fatalf("concurrent uploads exceeded or under-filled the sound count limit: got %d files, want %d", len(entries), maxSoundCount)
	}
}
	
func TestSoundUploadEnforcesSoundCountLimit(t *testing.T) {
	api := newPairingTestServer(t)
	for i := 0; i < maxSoundCount; i++ {
		name := filepath.Join(api.soundDir, fmt.Sprintf("existing-%02d.wav", i))
		if err := os.WriteFile(name, []byte("existing"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	res := uploadSoundRequest(t, api, "one-too-many.wav", pcmWAV())
	if res.Code != http.StatusBadRequest {
		t.Fatalf("upload beyond sound count limit returned %d, wanted 400: %s", res.Code, res.Body.String())
	}
	entries, err := os.ReadDir(api.soundDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != maxSoundCount {
		t.Fatalf("rejected upload changed file count to %d", len(entries))
	}
}

func TestSoundDeleteRejectsPathTraversal(t *testing.T) {
	api := newPairingTestServer(t)
	req := httptest.NewRequest(http.MethodDelete, "http://127.0.0.1:47821/api/sounds/%252e%252e%252fsettings.json", nil)
	req.RemoteAddr = "127.0.0.1:45678"
	req.Header.Set("Origin", "http://127.0.0.1:47821")
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("path traversal delete returned %d, wanted 400: %s", res.Code, res.Body.String())
	}
}


func TestLocalOnlyAllowsHTTPSOriginOnTLSConnection(t *testing.T) {
	api := newPairingTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "https://127.0.0.1:47823/api/command", strings.NewReader(`{"action":"disable"}`))
	req.RemoteAddr = "127.0.0.1:12345"
	req.TLS = &tls.ConnectionState{}
	req.Header.Set("Origin", "https://127.0.0.1:47823")
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("same-origin HTTPS request returned %d: %s", res.Code, res.Body.String())
	}
}


func TestFullRouterRequiresControllerForEveryRemoteAPI(t *testing.T) {
	api := newPairingTestServer(t)
	enableRemoteControlForTest(t, api)
	cases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/state", ""},
		{http.MethodPost, "/api/settings", `{}`},
		{http.MethodPost, "/api/command", `{"action":"disable"}`},
		{http.MethodGet, "/api/sounds", ""},
		{http.MethodPost, "/api/sounds", ""},
		{http.MethodDelete, "/api/sounds/default.wav", ""},
		{http.MethodPost, "/api/update/check", `{}`},
		{http.MethodGet, "/api/update/status", ""},
		{http.MethodPost, "/api/update/install", `{}`},
		{http.MethodPost, "/api/logout", ""},
	}
	for _, test := range cases {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			req := httptest.NewRequest(test.method, "https://fartclock.local:47823"+test.path, strings.NewReader(test.body))
			req.RemoteAddr = "127.0.0.1:45678"
			req.Header.Set("Origin", "https://fartclock.local:47823")
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()
			api.Handler().ServeHTTP(res, req)
			if res.Code != http.StatusUnauthorized {
				t.Fatalf("full router returned %d without controller credentials, wanted 401: %s", res.Code, res.Body.String())
			}
		})
	}
	if !api.manager.State().Enabled {
		t.Fatal("unauthorised command changed host state")
	}
}

func TestFullRouterRestrictsHostManagementToLoopbackHostURL(t *testing.T) {
	api := newPairingTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "http://fartclock.local:47821/api/host/devices", nil)
	req.RemoteAddr = "127.0.0.1:45678"
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("remote host-management route returned %d, wanted 403: %s", res.Code, res.Body.String())
	}
}

func TestDashboardAndPairingEndpointsRemainPublicForUnpairedBrowsers(t *testing.T) {
	api := newPairingTestServer(t)
	for _, path := range []string{"/", "/assets/dashboard.js", "/api/connect", "/api/pair/request"} {
		method := http.MethodGet
		if path == "/api/pair/request" {
			method = http.MethodPost
		}
		req := httptest.NewRequest(method, "http://fartclock.local:47821"+path, strings.NewReader(`{"name":"Test device"}`))
		req.RemoteAddr = "127.0.0.1:45678"
		if method == http.MethodPost {
			req.Header.Set("Origin", "http://fartclock.local:47821")
			req.Header.Set("Content-Type", "application/json")
		}
		res := httptest.NewRecorder()
		api.Handler().ServeHTTP(res, req)
		if res.Code == http.StatusUnauthorized {
			t.Fatalf("unpaired browser cannot reach public onboarding endpoint %s: %s", path, res.Body.String())
		}
	}
}


func TestSecurityHeadersApplyToAcceptedAndRejectedRequests(t *testing.T) {
	api := newPairingTestServer(t)
	cases := []struct {
		name string
		request func() *http.Request
		wantStatus int
	}{
		{
			name: "accepted dashboard request",
			request: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:47821/", nil)
				req.RemoteAddr = "127.0.0.1:12345"
				return req
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "rejected cross-origin mutation",
			request: func() *http.Request {
				req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:47821/api/command", strings.NewReader(`{"action":"disable"}`))
				req.RemoteAddr = "127.0.0.1:12345"
				req.Header.Set("Origin", "http://attacker.example")
				req.Header.Set("Content-Type", "application/json")
				return req
			},
			wantStatus: http.StatusForbidden,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			api.Handler().ServeHTTP(res, test.request())
			if res.Code != test.wantStatus {
				t.Fatalf("request returned %d, wanted %d: %s", res.Code, test.wantStatus, res.Body.String())
			}
			for header, expected := range map[string]string{
				"X-Content-Type-Options": "nosniff",
				"Referrer-Policy": "no-referrer",
				"X-Frame-Options": "DENY",
				"Cross-Origin-Resource-Policy": "same-origin",
				"Cross-Origin-Opener-Policy": "same-origin",
				"Permissions-Policy": "camera=(), microphone=(), geolocation=(), payment=(), usb=()",
			} {
				if got := res.Header().Get(header); got != expected {
					t.Errorf("%s=%q, wanted %q", header, got, expected)
				}
			}
			if !strings.Contains(res.Header().Get("Content-Security-Policy"), "form-action 'self'") {
				t.Error("Content-Security-Policy is missing form-action restriction")
			}
		})
	}
}

func TestStrictTransportSecurityOnlySetForTLS(t *testing.T) {
	api := newPairingTestServer(t)
	for _, secure := range []bool{false, true} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:47821/", nil)
		req.RemoteAddr = "127.0.0.1:12345"
		if secure {
			req.TLS = &tls.ConnectionState{}
		}
		res := httptest.NewRecorder()
		api.Handler().ServeHTTP(res, req)
		got := res.Header().Get("Strict-Transport-Security")
		if secure && got != "max-age=31536000" {
			t.Errorf("TLS response HSTS=%q", got)
		}
		if !secure && got != "" {
			t.Errorf("plain HTTP response unexpectedly set HSTS=%q", got)
		}
	}
}


func TestConnectReportsHTTPSWhenTransportIsTLS(t *testing.T) {
	api := newPairingTestServer(t)
	api.SetHostname("fartclock-0123456789ab.local")
	req := httptest.NewRequest(http.MethodGet, "https://fartclock-0123456789ab.local:47823/api/connect", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.TLS = &tls.ConnectionState{}
	res := httptest.NewRecorder()
	api.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("TLS connect returned %d: %s", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"url":"https://fartclock-0123456789ab.local:47823"`) {
		t.Fatalf("connect response did not reflect HTTPS transport: %s", res.Body.String())
	}
}


func TestValidatePCMWaveRejectsTrailingBytesAndIncompleteChunkHeader(t *testing.T) {
	valid := pcmWAV()
	withTrailingByte := append(append([]byte(nil), valid...), 0x42)
	if err := validatePCMWave(withTrailingByte); err == nil {
		t.Fatal("WAV with bytes beyond the declared RIFF size should be rejected")
	}
	withIncompleteChunkHeader := append(append([]byte(nil), valid...), 0x52, 0x49, 0x46)
	binary.LittleEndian.PutUint32(withIncompleteChunkHeader[4:8], uint32(len(withIncompleteChunkHeader)-8))
	if err := validatePCMWave(withIncompleteChunkHeader); err == nil {
		t.Fatal("WAV with an incomplete trailing chunk header should be rejected")
	}
}

func TestSoundUploadDoesNotFollowPredictableTemporarySymlink(t *testing.T) {
	api := newPairingTestServer(t)
	outside := filepath.Join(t.TempDir(), "important.txt")
	original := []byte("must not be overwritten")
	if err := os.WriteFile(outside, original, 0o600); err != nil {
		t.Fatal(err)
	}
	symlink := filepath.Join(api.soundDir, "safe.wav.tmp")
	if err := os.Symlink(outside, symlink); err != nil {
		t.Skipf("symlinks are not available in this test environment: %v", err)
	}
	res := uploadSoundRequest(t, api, "safe.wav", pcmWAV())
	if res.Code != http.StatusCreated {
		t.Fatalf("upload returned %d: %s", res.Code, res.Body.String())
	}
	if got, err := os.ReadFile(outside); err != nil || !bytes.Equal(got, original) {
		t.Fatalf("upload followed a planted temporary symlink: %q, %v", got, err)
	}
	if data, err := os.ReadFile(filepath.Join(api.soundDir, "safe.wav")); err != nil || !bytes.Equal(data, pcmWAV()) {
		t.Fatalf("uploaded WAV missing or corrupt: %v", err)
	}
	if info, err := os.Lstat(symlink); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("predictable symlink should not be followed or removed: %v", err)
	}
}

func TestSaveSoundAtomicallyRejectsPathOutsideSoundDirectory(t *testing.T) {
	dir := t.TempDir()
	other := filepath.Join(filepath.Dir(dir), "escape.wav")
	if err := saveSoundAtomically(dir, other, pcmWAV()); err == nil {
		t.Fatal("sound write outside the library directory should be rejected")
	}
	if _, err := os.Stat(other); !os.IsNotExist(err) {
		t.Fatalf("out-of-directory target was created: %v", err)
	}
}


func TestSettingsRejectsMalformedAndOversizedRequestsWithoutMutation(t *testing.T) {
	api := newPairingTestServer(t)
	before := api.manager.Settings()
	cases := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{"settings":`},
		{"unknown top-level field", `{"settings":{},"unknown":true}`},
		{"trailing JSON", `{"settings":{}}{}`},
		{"oversized request", strings.Repeat("x", (32<<10)+1)},
		{"out-of-range setting", `{"settings":{"intervalMilliseconds":0}}`},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			res := hostRequest(t, api, http.MethodPost, "/api/settings", test.body)
			if res.Code != http.StatusBadRequest {
				t.Fatalf("settings request returned %d, wanted 400: %s", res.Code, res.Body.String())
			}
		})
	}
	after := api.manager.Settings()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("rejected settings requests partially changed the configuration\nbefore: %#v\nafter: %#v", before, after)
	}
}

func TestCommandRejectsRapidPlayRequestsWhilePlaybackIsActive(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), pcmWAV(), 0o600); err != nil {
		t.Fatal(err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	finish := func() { releaseOnce.Do(func() { close(release) }) }
	var calls atomic.Int32
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		finish()
		manager.Close()
	}()

	api := New(manager, sounds, "test", nil)
	first := hostRequest(t, api, http.MethodPost, "/api/command", `{"action":"play"}`)
	if first.Code != http.StatusOK {
		t.Fatalf("first play command returned %d: %s", first.Code, first.Body.String())
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first play command did not reach the audio player")
	}

	second := hostRequest(t, api, http.MethodPost, "/api/command", `{"action":"play"}`)
	if second.Code != http.StatusBadRequest {
		t.Fatalf("rapid second play command returned %d, wanted 400: %s", second.Code, second.Body.String())
	}
	if !strings.Contains(second.Body.String(), core.ErrPlaybackBusy.Error()) {
		t.Fatalf("rapid second play response does not explain the busy state: %s", second.Body.String())
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("audio player called %d times while first request was active, want exactly 1", got)
	}
	if !manager.State().Playing {
		t.Fatal("rejected second request changed the active playback state")
	}

	finish()
	deadline := time.Now().Add(time.Second)
	for manager.State().Playing && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if manager.State().Playing {
		t.Fatal("playback did not finish after the player was released")
	}
	if got := manager.State().TotalFarts; got != 1 {
		t.Fatalf("completed playback count = %d, want 1", got)
	}
}

func TestRemotePlaybackActivityUsesAuthenticatedControllerName(t *testing.T) {
	api := newPairingTestServer(t)
	if err := os.WriteFile(filepath.Join(api.soundDir, "default.wav"), pcmWAV(), 0o600); err != nil {
		t.Fatal(err)
	}
	enableRemoteControlForTest(t, api)
	_, cookie := createTrustedControllerForTest(t, api, "192.0.2.20", "Kitchen tablet")

	request := httptest.NewRequest(
		http.MethodPost,
		"https://fartclock.local:47823/api/command",
		strings.NewReader(`{"action":"play"}`),
	)
	request.RemoteAddr = "192.0.2.20:45678"
	request.TLS = testPairingTLSState(t)
	request.AddCookie(cookie)
	// A caller-controlled header must never be accepted as device identity.
	request.Header.Set("X-FartClock-Controller-Name", "Spoofed laptop")

	response := httptest.NewRecorder()
	api.authenticationRequired(http.HandlerFunc(api.command)).ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("authenticated remote playback returned %d: %s", response.Code, response.Body.String())
	}

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		for _, event := range api.manager.State().Events {
			if event.Result != "completed" || event.Source != "remote" {
				continue
			}
			if event.ControllerName != "Kitchen tablet" {
				t.Fatalf("remote playback used an untrusted controller name: %#v", event)
			}
			if event.Trigger != "Remote play" || event.Sound != "default.wav" {
				t.Fatalf("remote playback event is missing trigger or sound metadata: %#v", event)
			}
			encoded, err := json.Marshal(event)
			if err != nil {
				t.Fatal(err)
			}
			for _, privateValue := range []string{cookie.Value, "192.0.2.20", "Spoofed laptop"} {
				if strings.Contains(string(encoded), privateValue) {
					t.Fatalf("remote playback event leaked private/untrusted value %q: %s", privateValue, encoded)
				}
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("completed remote playback event was not recorded")
}

func TestHostClearActivityOnlyClearsInMemoryHistory(t *testing.T) {
	api := newPairingTestServer(t)
	api.manager.RecordEvent("system", "startup message")
	api.manager.RecordEvent("error", "test failure")
	before := api.manager.State()

	wrongMethod := hostRequest(t, api, http.MethodGet, "/api/host/activity/clear", "")
	if wrongMethod.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET activity clear returned %d, wanted 405", wrongMethod.Code)
	}
	invalidBody := hostRequest(t, api, http.MethodPost, "/api/host/activity/clear", "{}")
	if invalidBody.Code != http.StatusBadRequest {
		t.Fatalf("activity clear with a body returned %d, wanted 400", invalidBody.Code)
	}
	if got := len(api.manager.State().Events); got != len(before.Events) {
		t.Fatalf("invalid requests changed Activity history: got %d events, want original %d", got, len(before.Events))
	}

	response := hostRequest(t, api, http.MethodPost, "/api/host/activity/clear", "")
	if response.Code != http.StatusOK {
		t.Fatalf("host Activity clear returned %d: %s", response.Code, response.Body.String())
	}
	after := api.manager.State()
	if len(after.Events) != 0 {
		t.Fatalf("Activity history still contains %d entries after clear", len(after.Events))
	}
	if after.TotalFarts != before.TotalFarts ||
		after.FartsThisHour != before.FartsThisHour ||
		after.CurrentSound != before.CurrentSound ||
		!reflect.DeepEqual(after.Settings, before.Settings) {
		t.Fatalf("clearing Activity changed app state: before=%#v after=%#v", before, after)
	}

	remote := httptest.NewRequest(http.MethodPost, "https://fartclock.local:47823/api/host/activity/clear", nil)
	remote.RemoteAddr = "192.0.2.20:45678"
	blocked := httptest.NewRecorder()
	api.authenticationRequired(http.HandlerFunc(api.hostClearActivity)).ServeHTTP(blocked, remote)
	if blocked.Code != http.StatusForbidden {
		t.Fatalf("remote Activity clear returned %d, wanted 403", blocked.Code)
	}
}

func TestCommandRejectsMalformedInputAndWrongMethods(t *testing.T) {
	api := newPairingTestServer(t)
	before := api.manager.State()
	for _, body := range []string{
		`{"action":"disable","unexpected":true}`,
		`{"action":"disable"}{}`,
		`{"action":`,
	} {
		res := hostRequest(t, api, http.MethodPost, "/api/command", body)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("malformed command %q returned %d, wanted 400: %s", body, res.Code, res.Body.String())
		}
	}
	wrongMethod := hostRequest(t, api, http.MethodGet, "/api/command", "")
	if wrongMethod.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/command returned %d, wanted 405", wrongMethod.Code)
	}
	after := api.manager.State()
	if before.Enabled != after.Enabled || before.PauseUntil != after.PauseUntil || before.CurrentSound != after.CurrentSound {
		t.Fatal("rejected command requests changed host state")
	}
}

func TestUpdateEndpointsRejectUnexpectedBodiesBeforeStartingWork(t *testing.T) {
	api := newPairingTestServer(t)
	var checks, installs atomic.Int32
	api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
		checks.Add(1)
		return update.Result{}, nil
	}
	api.installUpdate = func(context.Context, update.Manifest) error {
		installs.Add(1)
		return nil
	}
	api.pending = &update.Manifest{Version: "0.1.1", Channel: "stable"}
	api.updateStatus = UpdateStatus{Checked: true}

	check := hostRequest(t, api, http.MethodPost, "/api/update/check", `{}`)
	if check.Code != http.StatusBadRequest {
		t.Fatalf("update check with an unused body returned %d, wanted 400: %s", check.Code, check.Body.String())
	}
	install := hostRequest(t, api, http.MethodPost, "/api/update/install", `{}`)
	if install.Code != http.StatusBadRequest {
		t.Fatalf("update install with an unused body returned %d, wanted 400: %s", install.Code, install.Body.String())
	}
	if checks.Load() != 0 || installs.Load() != 0 {
		t.Fatalf("unexpected body started background work: checks=%d installs=%d", checks.Load(), installs.Load())
	}

	validCheck := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
	if validCheck.Code != http.StatusOK {
		t.Fatalf("bodyless update check returned %d: %s", validCheck.Code, validCheck.Body.String())
	}
	if checks.Load() != 1 {
		t.Fatalf("valid update check called checker %d times, wanted once", checks.Load())
	}
}

func TestUpdateEndpointsRejectOversizedBodies(t *testing.T) {
	api := newPairingTestServer(t)
	body := strings.Repeat("x", (4<<10)+1)
	for _, path := range []string{"/api/update/check", "/api/update/install"} {
		res := hostRequest(t, api, http.MethodPost, path, body)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("oversized body for %s returned %d, wanted 400", path, res.Code)
		}
	}
}


func TestSoundDeleteRejectsUnexpectedBodyWithoutDeletingFile(t *testing.T) {
	api := newPairingTestServer(t)
	soundPath := filepath.Join(api.soundDir, "keep.wav")
	if err := os.WriteFile(soundPath, pcmWAV(), 0o600); err != nil {
		t.Fatal(err)
	}
	res := hostRequest(t, api, http.MethodDelete, "/api/sounds/keep.wav", `{}`)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("sound deletion with a body returned %d, wanted 400: %s", res.Code, res.Body.String())
	}
	if _, err := os.Stat(soundPath); err != nil {
		t.Fatalf("unexpected body deleted the sound: %v", err)
	}
}


func TestUpdateCheckCooldownRejectsRepeatedRequests(t *testing.T) {
	api := newPairingTestServer(t)
	var calls atomic.Int32
	api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
		calls.Add(1)
		return update.Result{}, nil
	}
	first := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
	if first.Code != http.StatusOK {
		t.Fatalf("first update check returned %d: %s", first.Code, first.Body.String())
	}
	second := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("immediate repeated update check returned %d, wanted 429: %s", second.Code, second.Body.String())
	}
	if got := second.Header().Get("Retry-After"); got != "30" {
		t.Fatalf("Retry-After=%q, wanted 30 seconds", got)
	}
	if calls.Load() != 1 {
		t.Fatalf("update checker was called %d times, wanted exactly once", calls.Load())
	}
}

func TestUpdateCheckCooldownDoesNotMaskAnInProgressCheck(t *testing.T) {
	api := newPairingTestServer(t)
	started := make(chan struct{})
	release := make(chan struct{})
	api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
		close(started)
		<-release
		return update.Result{}, nil
	}
	done := make(chan int, 1)
	go func() {
		res := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
		done <- res.Code
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("update check did not start")
	}
	second := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
	if second.Code != http.StatusConflict || !strings.Contains(second.Body.String(), "already in progress") {
		t.Fatalf("concurrent update check returned %d: %s", second.Code, second.Body.String())
	}
	close(release)
	select {
	case code := <-done:
		if code != http.StatusOK {
			t.Fatalf("first update check returned %d", code)
		}
	case <-time.After(time.Second):
		t.Fatal("first update check did not complete")
	}
}


func TestSoundUploadRejectsMultipleFilesAndExtraFields(t *testing.T) {
	api := newPairingTestServer(t)
	for _, mode := range []string{"multiple files", "extra field"} {
		t.Run(mode, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			for i := 0; i < 2; i++ {
				part, err := writer.CreateFormFile("file", fmt.Sprintf("sound-%d.wav", i))
				if err != nil {
					t.Fatal(err)
				}
				if _, err := part.Write(pcmWAV()); err != nil {
					t.Fatal(err)
				}
				if mode == "extra field" && i == 0 {
					if err := writer.WriteField("ignored", "unexpected"); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:47821/api/sounds", &body)
			req.RemoteAddr = "127.0.0.1:45678"
			req.Header.Set("Origin", "http://127.0.0.1:47821")
			req.Header.Set("Content-Type", writer.FormDataContentType())
			res := httptest.NewRecorder()
			api.Handler().ServeHTTP(res, req)
			if res.Code != http.StatusBadRequest {
				t.Fatalf("upload with %s returned %d, wanted 400: %s", mode, res.Code, res.Body.String())
			}
			entries, err := os.ReadDir(api.soundDir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 0 {
				t.Fatalf("rejected multipart request created %d sound files", len(entries))
			}
		})
	}
}


func TestConnectPreservesValidatedHostIdentityForVillain(t *testing.T) {
	api := newPairingTestServer(t)
	api.SetHostname("fartclock-0123456789ab.local")
	req := httptest.NewRequest(http.MethodGet, "https://fartclock-0123456789ab.local:47823/api/connect", nil)
	req.RemoteAddr = "192.0.2.21:45678"
	req.TLS = &tls.ConnectionState{}
	res := httptest.NewRecorder()
	api.connect(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("connect returned %d: %s", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"url":"https://fartclock-0123456789ab.local:47823"`) {
		t.Fatalf("remote connection response did not preserve the verified host identity: %s", res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"hostSession":false`) {
		t.Fatalf("remote controller must not be identified as a host session: %s", res.Body.String())
	}
}


func TestConnectIncludesFriendlyComputerName(t *testing.T) {
	api := newPairingTestServer(t)
	api.SetHostname("fartclock-0123456789ab.local")
	api.SetDeviceName("Office desktop")

	req := httptest.NewRequest(http.MethodGet, "http://localhost:47821/api/connect", nil)
	req.RemoteAddr = "127.0.0.1:45678"
	res := httptest.NewRecorder()
	api.connect(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("connect returned %d: %s", res.Code, res.Body.String())
	}
	var response struct {
		DeviceName  string `json:"deviceName"`
		Hostname    string `json:"hostname"`
		HostSession bool   `json:"hostSession"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.DeviceName != "Office desktop" {
		t.Fatalf("deviceName=%q, want Office desktop", response.DeviceName)
	}
	if response.Hostname != "fartclock-0123456789ab.local" {
		t.Fatalf("network hostname=%q, want stable installation hostname", response.Hostname)
	}
	if !response.HostSession {
		t.Fatal("loopback host session was not identified as local")
	}
}

func TestConnectIdentifiesHostInterfaceSession(t *testing.T) {
	api := newPairingTestServer(t)
	api.SetHostname("fartclock-0123456789ab.local")

	localIP := net.ParseIP("192.168.1.20")
	req := httptest.NewRequest(http.MethodGet, "http://fartclock-0123456789ab.local:47821/api/connect", nil)
	req.RemoteAddr = "192.168.1.20:45678"
	req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey,
		&net.TCPAddr{IP: localIP, Port: 47821}))
	res := httptest.NewRecorder()
	api.connect(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("host-interface connect returned %d: %s", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"hostSession":true`) {
		t.Fatalf("host-interface browser must be identified as a local host session: %s", res.Body.String())
	}
}

func TestConnectUsesInstallationHostnameForLoopbackHostDashboard(t *testing.T) {
	api := newPairingTestServer(t)
	api.SetHostname("fartclock-0123456789ab.local")
	req := httptest.NewRequest(http.MethodGet, "http://localhost:47821/api/connect", nil)
	req.RemoteAddr = "127.0.0.1:45678"
	res := httptest.NewRecorder()
	api.connect(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("connect returned %d: %s", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"url":"http://fartclock-0123456789ab.local:47821"`) {
		t.Fatalf("host dashboard did not receive the stable installation hostname: %s", res.Body.String())
	}
}


func TestDashboardSwitchesAndUploadControlAreKeyboardAccessible(t *testing.T) {
	html, err := webContent.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	css, err := webContent.ReadFile("web/assets/dashboard.css")
	if err != nil {
		t.Fatal(err)
	}
	js, err := webContent.ReadFile("web/assets/dashboard.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), `id="playButtonLabel"`) ||
		!strings.Contains(string(html), `id="toast"`) ||
		!strings.Contains(string(js), `$('playButtonLabel').textContent`) {
		t.Fatal("dashboard Play button label or live notification region is missing from the embedded document")
	}
	if !strings.Contains(string(html), `id="hostIdentity"`) ||
		!strings.Contains(string(js), `$('hostIdentity').textContent`) {
		t.Fatal("host Devices page does not display the installation identity from /api/connect")
	}
	if !strings.Contains(string(html), `id="deviceActionGuide"`) ||
		!strings.Contains(string(html), "changes only the label shown here") ||
		!strings.Contains(string(html), "removes every controller approval and cancels all pending pairing requests") ||
		!strings.Contains(string(html), "is a recovery action shown only when local trust data cannot be read") {
		t.Fatal("host Devices page does not explain the scope and consequences of trusted-device actions")
	}
	for _, warning := range []string{
		"device ID and credentials stay the same",
		"new pairing request and be approved again before reconnecting",
		"pending pairing request(s) will also be cancelled",
		"requires every controller to pair and be approved again",
		"cannot be undone",
	} {
		if !strings.Contains(string(js), warning) {
			t.Errorf("trusted-device action confirmation is missing %q", warning)
		}
	}
	if !strings.Contains(string(css), ".device-action-guide") {
		t.Fatal("trusted-device action guidance has no dedicated responsive styling")
	}
	if !strings.Contains(string(html), `id="overviewHostName"`) ||
		!strings.Contains(string(js), `$('overviewHostName').textContent = displayName`) ||
		!strings.Contains(string(js), `$('overviewRemoteControl').textContent`) ||
		!strings.Contains(string(js), `$('overviewTrustedDevices').textContent`) {
		t.Fatal("Overview does not display the host computer name, remote-access state and trusted-device count")
	}
	if !strings.Contains(string(html), `id="sessionRole" class="session-role" role="status" aria-live="polite"`) ||
		!strings.Contains(string(js), `let isHostBrowser = false`) ||
		!strings.Contains(string(js), `let sessionModeVerified = false`) ||
		!strings.Contains(string(js), `$('sessionRole').textContent = isHostBrowser ? 'Local host session' : 'Authenticated remote controller'`) ||
		!strings.Contains(string(js), `applySessionMode(connection.hostSession)`) ||
		!strings.Contains(string(js), `setSessionStatusUnavailable()`) {
		t.Fatal("dashboard does not wait for server-confirmed local or authenticated remote session classification")
	}
	if !strings.Contains(string(js), "const requestedView = new URLSearchParams(location.search).get('view')") ||
		!strings.Contains(string(js), "switchView('overview')") ||
		!strings.Contains(string(js), "refresh().then(() => {") ||
		!strings.Contains(string(js), "if (sessionModeVerified && isHostBrowser && requestedView === 'devices')") ||
		!strings.Contains(string(js), "switchView('devices')") {
		t.Fatal("dashboard must open Overview first and apply the host-only Devices route only after server-confirmed local session classification")
	}
	if strings.Contains(string(js), "function isLoopbackHostname(hostname)") ||
		strings.Contains(string(js), "let isHostBrowser = isLoopbackHostname(") {
		t.Fatal("dashboard must not infer host-local authorization from the browser URL")
	}
	for _, id := range []string{
		"keyboardEnabled", "mouseEnabled", "hourlyEnabled", "randomInterval",
		"quietHoursEnabled", "tintEnabled", "volumeProtection", "remoteControlEnabled",
	} {
		if !strings.Contains(string(html), `id="`+id+`" aria-label="`) {
			t.Errorf("checkbox %q has no explicit accessible name", id)
		}
	}
	if !strings.Contains(string(html), `<input id="soundUpload" type="file"`) ||
		!strings.Contains(string(html), `<label class="button button-primary upload-button" for="soundUpload">Choose WAV file</label>`) {
		t.Fatal("WAV upload input is not associated with its visible label")
	}
	for _, id := range []string{"pairStatus", "statusPill", "uploadStatus", "updateStatus", "trustStoreWarning"} {
		if !strings.Contains(string(html), `id="`+id+`"`) {
			t.Errorf("expected live status element %q to exist", id)
		}
	}
	for _, id := range []string{"statusPill", "uploadStatus", "updateStatus", "trustStoreWarning"} {
		fragmentStart := strings.Index(string(html), `id="`+id+`"`)
		if fragmentStart < 0 {
			continue
		}
		fragment := string(html)[fragmentStart:]
		if !strings.Contains(fragment[:min(len(fragment), 180)], `role="status"`) ||
			!strings.Contains(fragment[:min(len(fragment), 180)], `aria-live="polite"`) {
			t.Errorf("dynamic status element %q is not announced politely", id)
		}
	}
	if strings.Contains(string(css), ".upload-panel input[type=file]{display:none}") {
		t.Fatal("WAV upload input must remain keyboard focusable")
	}
	for _, rule := range []string{
		":focus-visible",
		"#soundUpload:focus-visible+.upload-button",
		"@media(prefers-reduced-motion:reduce)",
		"@media(max-width:1120px),(pointer:coarse)",
		".button,.mini-button,.icon-button,.nav-item,.text-button{min-height:44px;min-width:44px}",
		".switch{width:48px;height:44px}",
		".text-input,.select-input,.textarea-input,.colour-input{min-height:44px}",
		".topbar{height:auto;min-height:83px;flex-wrap:wrap;gap:10px;padding:12px 0}",
		".top-actions{gap:7px;flex-wrap:wrap;justify-content:flex-end}",
		
	} {
		if !strings.Contains(string(css), rule) {
			t.Errorf("dashboard stylesheet is missing accessibility rule %q", rule)
		}
	}
	if !cssRuleHasDeclaration(string(css), ".session-role", "border", "1px solid var(--line)") {
		t.Error("dashboard .session-role rule is missing its visible border declaration")
	}
}

// cssRuleHasDeclaration checks a CSS declaration inside the body of a specific
// selector. It deliberately ignores declaration order and insignificant
// whitespace so the test protects the styling rather than a minifier's output.
func cssRuleHasDeclaration(css, selector, property, expectedValue string) bool {
	remaining := css
	for {
		selectorIndex := strings.Index(remaining, selector)
		if selectorIndex < 0 {
			return false
		}

		afterSelector := strings.TrimLeft(remaining[selectorIndex+len(selector):], " 	\r\n")
		if len(afterSelector) == 0 || afterSelector[0] != '{' {
			remaining = remaining[selectorIndex+len(selector):]
			continue
		}

		body := afterSelector[1:]
		closingBrace := strings.IndexByte(body, '}')
		if closingBrace < 0 {
			return false
		}
		for _, declaration := range strings.Split(body[:closingBrace], ";") {
			parts := strings.SplitN(declaration, ":", 2)
			if len(parts) != 2 || strings.TrimSpace(parts[0]) != property {
				continue
			}
			if normalizeCSSValue(parts[1]) == normalizeCSSValue(expectedValue) {
				return true
			}
		}
		return false
	}
}

func normalizeCSSValue(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	value = strings.ReplaceAll(value, "( ", "(")
	value = strings.ReplaceAll(value, " )", ")")
	return value
}


func TestUpdateCheckRetryAfterReflectsRemainingCooldown(t *testing.T) {
	api := newPairingTestServer(t)
	api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
		return update.Result{}, nil
	}
	if first := hostRequest(t, api, http.MethodPost, "/api/update/check", ""); first.Code != http.StatusOK {
		t.Fatalf("first update check returned %d: %s", first.Code, first.Body.String())
	}
	api.mu.Lock()
	api.lastUpdateCheckAt = time.Now().Add(-(updateCheckCooldown - 2500*time.Millisecond))
	api.mu.Unlock()

	retry := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
	if retry.Code != http.StatusTooManyRequests {
		t.Fatalf("partway cooldown retry returned %d, wanted 429: %s", retry.Code, retry.Body.String())
	}
	if got := retry.Header().Get("Retry-After"); got != "3" {
		t.Fatalf("Retry-After=%q, wanted 3 seconds for a 2.5-second remaining cooldown", got)
	}
	if !strings.Contains(retry.Body.String(), "try again in 3s") {
		t.Fatalf("rate-limit message disagrees with Retry-After: %s", retry.Body.String())
	}
}


func TestStartupUpdateCheckDoesNotConsumeManualCooldown(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.UpdateMode = "startup"
	manager, err := core.New(filepath.Join(dir, "settings.json"), sounds, "test", settings, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	var calls atomic.Int32
	startupChecked := make(chan struct{}, 1)
	api := New(manager, sounds, "test", nil)
	api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
		calls.Add(1)
		startupChecked <- struct{}{}
		return update.Result{}, nil
	}
	api.CheckOnStartup(context.Background())
	select {
	case <-startupChecked:
	case <-time.After(time.Second):
		t.Fatal("startup update check did not run")
	}
	deadline := time.Now().Add(time.Second)
	for {
		api.mu.Lock()
		checking := api.updateStatus.Checking
		api.mu.Unlock()
		if !checking {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("startup update check did not finish")
		}
		time.Sleep(time.Millisecond)
	}

	manual := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
	if manual.Code != http.StatusOK {
		t.Fatalf("manual update check immediately after startup returned %d: %s", manual.Code, manual.Body.String())
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("update checker was called %d times, wanted startup and manual calls", got)
	}
}


func TestChangingUpdateChannelClearsManualCheckCooldown(t *testing.T) {
	api := newPairingTestServer(t)
	var calls atomic.Int32
	api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
		calls.Add(1)
		return update.Result{}, nil
	}
	api.mu.Lock()
	api.lastUpdateCheckAt = time.Now()
	api.mu.Unlock()

	settings := api.manager.Settings()
	settings.UpdateChannel = "preview"
	body, err := json.Marshal(settingsRequest{Settings: settings})
	if err != nil {
		t.Fatal(err)
	}
	updated := hostRequest(t, api, http.MethodPost, "/api/settings", string(body))
	if updated.Code != http.StatusOK {
		t.Fatalf("changing update channel returned %d: %s", updated.Code, updated.Body.String())
	}
	if !api.manager.Settings().UpdateChannelExplicit {
		t.Fatal("changing the update channel did not persist the explicit user-choice marker")
	}
	api.mu.Lock()
	cooldownCleared := api.lastUpdateCheckAt.IsZero()
	api.mu.Unlock()
	if !cooldownCleared {
		t.Fatal("changing release channel should clear the previous channel's manual-check cooldown")
	}
	checked := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
	if checked.Code != http.StatusOK {
		t.Fatalf("update check on newly selected channel returned %d: %s", checked.Code, checked.Body.String())
	}
	if calls.Load() != 1 {
		t.Fatalf("new channel checker ran %d times, wanted once", calls.Load())
	}
}


func TestUpdateInstallCannotUseStaleManifestDuringNewCheck(t *testing.T) {
	api := newPairingTestServer(t)
	started := make(chan struct{})
	release := make(chan struct{})
	var installs atomic.Int32
	api.pending = &update.Manifest{Version: "0.1.1", Channel: "stable"}
	api.installUpdate = func(context.Context, update.Manifest) error {
		installs.Add(1)
		return nil
	}
	api.checkUpdate = func(context.Context, string, string) (update.Result, error) {
		close(started)
		<-release
		return update.Result{}, nil
	}

	checkDone := make(chan int, 1)
	go func() {
		res := hostRequest(t, api, http.MethodPost, "/api/update/check", "")
		checkDone <- res.Code
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("update check did not start")
	}

	install := hostRequest(t, api, http.MethodPost, "/api/update/install", "")
	if install.Code != http.StatusConflict || !strings.Contains(install.Body.String(), "already in progress") {
		t.Fatalf("install during an update check returned %d: %s", install.Code, install.Body.String())
	}
	if installs.Load() != 0 {
		t.Fatal("stale pending manifest was installed while a new check was running")
	}
	close(release)
	select {
	case code := <-checkDone:
		if code != http.StatusOK {
			t.Fatalf("update check returned %d", code)
		}
	case <-time.After(time.Second):
		t.Fatal("update check did not finish")
	}
}
