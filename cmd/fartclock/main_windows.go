//go:build windows

package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/blobbyofficial/fartclock/internal/builtins"
	"github.com/blobbyofficial/fartclock/internal/config"
	"github.com/blobbyofficial/fartclock/internal/core"
	"github.com/blobbyofficial/fartclock/internal/diagnostics"
	"github.com/blobbyofficial/fartclock/internal/discovery"
	"github.com/blobbyofficial/fartclock/internal/platform/windows"
	"github.com/blobbyofficial/fartclock/internal/server"
	"github.com/blobbyofficial/fartclock/internal/update"
)

var version = "0.0.0-dev"

func isWindowsStartupLaunch(args []string) bool {
	for _, argument := range args {
		if strings.EqualFold(strings.TrimSpace(argument), "--background") {
			return true
		}
	}
	return false
}

func main() {
	release, instanceErr := windows.AcquireSingleInstance()
	if errors.Is(instanceErr, windows.ErrAlreadyRunning) {
		return
	}
	if instanceErr != nil {
		persistStartupError(instanceErr)
		return
	}
	defer release()
	if err := run(); err != nil {
		persistStartupError(err)
	}
}

func persistStartupError(err error) {
	if dir, e := config.DataDir(); e == nil {
		_ = diagnostics.WriteStartupFailure(filepath.Join(dir, "startup-error.txt"), err)
	}
}

func run() error {
	dataDir, err := config.DataDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return err
	}
	logFile, err := os.OpenFile(filepath.Join(dataDir, "fartclock.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err == nil {
		defer logFile.Close()
		log.SetOutput(logFile)
	}
	updateDir := filepath.Join(dataDir, "updates")
	if err := update.CleanupStaleDownloads(updateDir); err != nil {
		log.Printf("stale updater downloads could not all be cleaned up: %v", err)
	}
	settingsPath := filepath.Join(dataDir, "settings.json")
	startupFailurePath := filepath.Join(dataDir, "startup-error.txt")
	previousStartupFailure, startupFailureReadErr := diagnostics.ReadStartupFailure(startupFailurePath)
	var startupWarnings []string
	if startupFailureReadErr != nil {
		log.Printf("previous startup diagnostic could not be read: %v", startupFailureReadErr)
		startupWarnings = append(startupWarnings, "FartClock could not start successfully the previous time. Its diagnostic could not be read; see fartclock.log.")
	} else if previousStartupFailure != "" {
		startupWarnings = append(startupWarnings, "FartClock could not start successfully the previous time: "+previousStartupFailure)
	}
	settings, settingsRecovered, err := config.LoadWithRecovery(settingsPath)
	if err != nil {
		log.Printf("settings ignored: %v", err)
		settings = config.Defaults()
		startupWarnings = append(startupWarnings, "Settings could not be loaded; FartClock is using defaults. See fartclock.log for details.")
	} else if settingsRecovered {
		warning := "FartClock recovered your settings from its backup. Please review your saved preferences."
		log.Print(warning)
		startupWarnings = append(startupWarnings, warning)
	}
	if settings.ApplyBuildUpdateChannelDefault(strings.Contains(version, "-")) {
		log.Printf("defaulted update channel to %s for build %s", settings.UpdateChannel, version)
	}
	settings.HTTPPort = config.DefaultHTTPPort
	if err := config.Save(settingsPath, settings); err != nil {
		return err
	}
	soundDir := filepath.Join(dataDir, "sounds")
	if err := os.MkdirAll(soundDir, 0o700); err != nil {
		return err
	}
	defaultSound := filepath.Join(soundDir, "default.wav")
	if _, err := os.Stat(defaultSound); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(defaultSound, builtins.DefaultSound, 0o600); err != nil {
			return err
		}
	}
	instanceID, err := loadOrCreateID(filepath.Join(dataDir, "instance.id"))
	if err != nil {
		return err
	}
	manager, err := core.New(settingsPath, soundDir, version, settings, windows.PlayWAV, windows.ShowTint)
	if err != nil {
		return err
	}
	defer manager.Close()
	if err := manager.HandleStartupTrigger(isWindowsStartupLaunch(os.Args[1:])); err != nil {
		log.Printf("startup trigger was not played: %v", err)
	}
	if isWindowsStartupLaunch(os.Args[1:]) {
		if err := manager.HandleEventTrigger(config.EventTriggerUserSignIn); err != nil {
			log.Printf("user sign-in trigger was not played: %v", err)
		}
	}
	windows.UpdateTintSettings(settings)
	for _, warning := range startupWarnings {
		manager.RecordEvent("warning", warning)
	}
	if startupFailureReadErr == nil && previousStartupFailure != "" {
		if err := diagnostics.ClearStartupFailure(startupFailurePath); err != nil {
			log.Printf("could not clear the reported startup diagnostic: %v", err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		ticker := time.NewTicker(update.StaleInstallerCleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := update.CleanupStaleDownloads(updateDir); err != nil {
					log.Printf("periodic stale updater download cleanup incomplete: %v", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	inputEvents := windows.RunInputHooks(ctx, settings)
	inputEventsDone := make(chan struct{})
	// Stop the hook thread and wait for the input consumer before Manager.Close.
	// Otherwise an event already in flight can race the core shutdown path.
	defer func() {
		cancel()
		<-inputEventsDone
	}()
	go func() {
		defer close(inputEventsDone)
		for event := range inputEvents {
			if event.Kind == "status" {
				manager.RecordEvent("input", event.Key)
				continue
			}
			if !manager.InputMatches(event.Kind, event.Key) {
				continue
			}
			cfg := manager.Settings()
			foreground := ""
			if (event.Kind == "keyboard" || event.Kind == "mouse") && cfg.TriggerScope == "foreground" {
				foreground = windows.ForegroundExecutable()
			}
			manager.HandleInput(event.Kind, event.Key, foreground)
		}
	}()

	host, _ := os.Hostname()
	if host == "" {
		host = "FartClock"
	}
	dashboardHost := discovery.HostnameForID(instanceID)
	if err := discovery.StartMDNS(ctx, dashboardHost); err != nil {
		log.Printf("mDNS hostname unavailable: %v", err)
	}

	shutdown := make(chan struct{}, 1)
	installUpdate := func(ctx context.Context, m update.Manifest) error {
		path, err := update.DownloadVerified(ctx, m, updateDir)
		if err != nil {
			return err
		}
		removeStagedInstaller := func() {
			if removeErr := os.Remove(path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				log.Printf("could not remove unused staged installer %q: %v", path, removeErr)
			}
		}
		if err := ctx.Err(); err != nil {
			removeStagedInstaller()
			return fmt.Errorf("update installation cancelled before launch: %w", err)
		}
		cmd := exec.Command(path, "/SILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/SP-", "/UPDATE")
		cmd.Dir = dataDir
		if err := cmd.Start(); err != nil {
			removeStagedInstaller()
			return fmt.Errorf("launch verified installer: %w", err)
		}
		// Give net/http a moment to return the accepted response. The installer
		// uses Windows Restart Manager (not AppMutex) to close the old process
		// before replacing files; this shutdown also releases our instance mutex.
		go func() {
			time.Sleep(500 * time.Millisecond)
			select {
			case shutdown <- struct{}{}:
			default:
			}
		}()
		return nil
	}
	api := server.New(manager, soundDir, version, installUpdate)
	api.SetHostname(dashboardHost)
	if deviceName, nameErr := os.Hostname(); nameErr == nil {
		api.SetDeviceName(deviceName)
	}
	api.SetSettingsChanged(func(s config.Settings) {
		windows.UpdateInputSettings(s)
		windows.UpdateTintSettings(s)
	})
	api.SetStartupControl(windows.StartupEnabled, windows.SetStartupEnabled)
	if settings.UpdateMode == "startup" || settings.UpdateMode == "auto" {
		api.CheckOnStartup(ctx)
	}
	httpServer := &http.Server{Addr: fmt.Sprintf("0.0.0.0:%d", settings.HTTPPort), Handler: api.Handler(), ReadHeaderTimeout: 4 * time.Second, IdleTimeout: 90 * time.Second, MaxHeaderBytes: 1 << 20}
	listener, err := net.Listen("tcp4", httpServer.Addr)
	if err != nil {
		return fmt.Errorf("dashboard could not bind %s: %w", httpServer.Addr, err)
	}
	go func() {
		if e := httpServer.Serve(listener); e != nil && !errors.Is(e, http.ErrServerClosed) {
			log.Printf("dashboard server stopped: %v", e)
		}
	}()

	// The local dashboard remains on HTTP. Remote controller APIs use a
	// dedicated HTTPS listener with a persistent per-installation identity.
	var httpsServer *http.Server
	advertisement := discovery.Advertisement{
		ID: instanceID, Name: host, Host: dashboardHost,
		HTTPPort: settings.HTTPPort, Version: version,
	}
	tlsIdentity, tlsIdentityErr := server.LoadOrCreateTLSIdentity(dataDir, dashboardHost)
	if tlsIdentityErr != nil {
		log.Printf("remote HTTPS identity unavailable; remote control stays disabled: %v", tlsIdentityErr)
	} else {
		httpsAddress := fmt.Sprintf("0.0.0.0:%d", config.DefaultHTTPSPort)
		httpsListener, listenErr := net.Listen("tcp4", httpsAddress)
		if listenErr != nil {
			log.Printf("remote HTTPS listener unavailable; remote control stays disabled: %v", listenErr)
		} else if err := api.SetTLSIdentity(config.DefaultHTTPSPort, tlsIdentity.Fingerprint); err != nil {
			_ = httpsListener.Close()
			log.Printf("remote HTTPS identity could not be registered: %v", err)
		} else {
			httpsServer = &http.Server{
				Addr: httpsAddress,
				Handler: api.Handler(),
				TLSConfig: &tls.Config{
					MinVersion: tls.VersionTLS12,
					Certificates: []tls.Certificate{tlsIdentity.Certificate},
					CurvePreferences: []tls.CurveID{tls.CurveP256},
				},
				ReadHeaderTimeout: 4 * time.Second,
				IdleTimeout: 90 * time.Second,
				MaxHeaderBytes: 1 << 20,
			}
			go func() {
				if e := httpsServer.ServeTLS(httpsListener, "", ""); e != nil && !errors.Is(e, http.ErrServerClosed) {
					api.ClearTLSIdentity()
					log.Printf("remote HTTPS listener stopped; remote control is now unavailable: %v", e)
				}
			}()
			advertisement.HTTPSPort = config.DefaultHTTPSPort
			advertisement.TLSName = tlsIdentity.Hostname
			advertisement.TLSFingerprint = tlsIdentity.Fingerprint
			log.Printf("remote controller HTTPS listener: https://%s:%d (certificate SHA-256 %s)",
				tlsIdentity.Hostname, config.DefaultHTTPSPort, tlsIdentity.Fingerprint)
		}
	}
	if err := discovery.StartUDPResponder(ctx, advertisement); err != nil {
		log.Printf("UDP discovery unavailable: %v", err)
	}

	iconPath := filepath.Join(filepath.Dir(mustExecutable()), "assets", "icon.ico")
	tray, err := windows.StartTray(iconPath)
	if err != nil {
		log.Printf("tray unavailable: %v", err)
		return err
	}
	defer tray.Stop()
	log.Printf("FartClock %s started. Dashboard: http://%s:%d", version, dashboardHost, settings.HTTPPort)

	for {
		select {
		case action := <-tray.Events:
			switch action {
			case "schedule_clock_change":
				manager.NotifyScheduleClockChange()
			case "session_lock":
				if err := manager.HandleEventTrigger(config.EventTriggerSessionLock); err != nil {
					log.Printf("session-lock trigger: %v", err)
				}
			case "session_unlock":
				if err := manager.HandleEventTrigger(config.EventTriggerSessionUnlock); err != nil {
					log.Printf("session-unlock trigger: %v", err)
				}
			case "session_ending":
				if err := manager.HandleEventTrigger(config.EventTriggerSessionEnding); err != nil {
					log.Printf("session-ending trigger (best effort): %v", err)
				}
			case "play":
				if err := manager.Play("tray double-click"); err != nil {
					log.Printf("tray playback: %v", err)
				}
			case "toggle":
				if err := manager.SetEnabled(!manager.Settings().Enabled); err != nil {
					log.Printf("toggle: %v", err)
				} else {
					// Release/re-register OS input hooks with the master state.
					windows.UpdateInputSettings(manager.Settings())
				}
			case "pause15":
				manager.Pause(15 * time.Minute)
			case "pause60":
				manager.Pause(time.Hour)
			case "resume":
				manager.Pause(0)
			case "open":
				if err := windows.OpenURL(hostDashboardURL(settings.HTTPPort)); err != nil {
					reportTrayActionFailure("Windows could not open the FartClock dashboard. Check that a default browser is configured, then try again.", err)
				}
			case "copy":
				if err := windows.CopyText(advertisedDashboardURL(dashboardHost, settings.HTTPPort)); err != nil {
					reportTrayActionFailure("Windows could not copy the dashboard address. Try again or open the dashboard from the tray menu.", err)
				}
			case "manage_devices":
				if err := windows.OpenURL(hostDevicesURL(settings.HTTPPort)); err != nil {
					reportTrayActionFailure("Windows could not open device management. Check that a default browser is configured, then try again.", err)
				}
			case "toggle_startup":
				enabled, err := windows.ToggleStartupEnabled()
				if err != nil {
					log.Printf("could not change Windows startup preference: %v", err)
				} else {
					log.Printf("start FartClock when signing in: %t", enabled)
				}
			case "exit":
				cancel()
				shutdownHTTP(httpServer)
				if httpsServer != nil {
					shutdownHTTP(httpsServer)
				}
				return nil
			}
		case <-shutdown:
			cancel()
			shutdownHTTP(httpServer)
			if httpsServer != nil {
				shutdownHTTP(httpsServer)
			}
			return nil
		case <-ctx.Done():
			shutdownHTTP(httpServer)
			return nil
		}
	}
}

func reportTrayActionFailure(message string, err error) {
	log.Printf("tray action failed: %v", err)
	windows.ShowMessage(message, "FartClock")
}

// hostDashboardURL opens Overview on the host's own dashboard through
// loopback so first-run onboarding and normal controls are immediately visible.
func hostDashboardURL(port int) string {
	return fmt.Sprintf("http://127.0.0.1:%d/", port)
}

// advertisedDashboardURL returns the advertised local-network dashboard URL.
func advertisedDashboardURL(host string, port int) string {
	return fmt.Sprintf("http://%s:%d", host, port)
}

// hostDevicesURL deliberately targets loopback and opts into the host-only
// Devices view because only a local host session may manage trusted devices.
func hostDevicesURL(port int) string {
	return fmt.Sprintf("http://localhost:%d/?view=devices", port)
}

func shutdownHTTP(s *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = s.Shutdown(ctx)
}
func mustExecutable() string {
	p, e := os.Executable()
	if e != nil {
		return "."
	}
	return p
}
func loadOrCreateID(path string) (string, error) {
	if b, err := os.ReadFile(path); err == nil {
		v := strings.TrimSpace(string(b))
		// IDs written by this application are exactly 12 random bytes encoded
		// as 24 hexadecimal characters. Do not retain a truncated or malformed
		// value: it can produce invalid discovery identities or collisions.
		if len(v) == 24 {
			if _, decodeErr := hex.DecodeString(v); decodeErr == nil {
				return strings.ToLower(v), nil
			}
		}
	}
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	if err := os.WriteFile(path, []byte(id), 0o600); err != nil {
		return "", err
	}
	return id, nil
}
