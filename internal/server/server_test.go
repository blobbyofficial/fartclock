package server

import (
	"context"
	"encoding/binary"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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
		if !strings.Contains(res.Body.String(), test.wantBody) {
			t.Errorf("GET %s body missing %q", test.path, test.wantBody)
		}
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
	req := httptest.NewRequest("GET", "http://fartclock-0123456789ab.local:47821/api/connect", nil)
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
