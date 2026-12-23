package server

import (
	"net/http"
	"runtime"
	"strings"
	"time"
)

type diagnosticsReport struct {
	SchemaVersion int       `json:"schemaVersion"`
	GeneratedAt   time.Time `json:"generatedAt"`
	Application   struct {
		Version             string `json:"version"`
		Enabled             bool   `json:"enabled"`
		Playing             bool   `json:"playing"`
		CompletedPlaybacks  uint64 `json:"completedPlaybacks"`
	} `json:"application"`
	Platform struct {
		OS         string `json:"os"`
		Architecture string `json:"architecture"`
		GoVersion  string `json:"goVersion"`
	} `json:"platform"`
	Host struct {
		HostnameConfigured          bool   `json:"hostnameConfigured"`
		DashboardHTTPPort           int    `json:"dashboardHttpPort"`
		ControllerHTTPSAvailable    bool   `json:"controllerHttpsAvailable"`
		ControllerHTTPSPort         int    `json:"controllerHttpsPort,omitempty"`
		RemoteControlEnabled        bool   `json:"remoteControlEnabled"`
		TrustedDeviceCount          int    `json:"trustedDeviceCount"`
		TrustStoreHealthy           bool   `json:"trustStoreHealthy"`
	} `json:"host"`
	Configuration struct {
		ScheduleEnabled     bool   `json:"scheduleEnabled"`
		RandomInterval      bool   `json:"randomInterval"`
		KeyboardTrigger     bool   `json:"keyboardTriggerEnabled"`
		MouseTrigger        bool   `json:"mouseTriggerEnabled"`
		TriggerScope        string `json:"triggerScope"`
		QuietHoursEnabled   bool   `json:"quietHoursEnabled"`
		VolumeProtection    bool   `json:"volumeProtectionEnabled"`
		ScreenTintEnabled   bool   `json:"screenTintEnabled"`
		UpdateMode          string `json:"updateMode"`
		UpdateChannel       string `json:"updateChannel"`
	} `json:"configuration"`
	Activity struct {
		RetainedEventCount int `json:"retainedEventCount"`
		WarningCount       int `json:"warningCount"`
		ErrorCount         int `json:"errorCount"`
	} `json:"activity"`
}

// diagnostics returns a deliberately small support report. It excludes user
// sound files and names, raw event messages, logs, application allow-lists,
// filesystem paths, controller names, credentials and trust-store contents.
func (s *Server) diagnostics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}

	state := s.manager.State()
	settings := state.Settings
	tlsAvailable, httpsPort, _ := s.TLSIdentity()

	s.mu.Lock()
	hostnameConfigured := strings.TrimSpace(s.hostname) != ""
	s.mu.Unlock()

	s.auth.mu.Lock()
	trustedDeviceCount := len(s.auth.store.Controllers)
	trustStoreHealthy := s.auth.loadErr == nil
	remoteControlEnabled := s.auth.store.RemoteControlEnabled && trustStoreHealthy
	s.auth.mu.Unlock()

	report := diagnosticsReport{
		SchemaVersion: 1,
		GeneratedAt:   time.Now().UTC(),
	}
	report.Application.Version = state.Version
	report.Application.Enabled = state.Enabled
	report.Application.Playing = state.Playing
	report.Application.CompletedPlaybacks = state.TotalFarts
	report.Platform.OS = runtime.GOOS
	report.Platform.Architecture = runtime.GOARCH
	report.Platform.GoVersion = runtime.Version()
	report.Host.HostnameConfigured = hostnameConfigured
	report.Host.DashboardHTTPPort = settings.HTTPPort
	report.Host.ControllerHTTPSAvailable = tlsAvailable
	if tlsAvailable {
		report.Host.ControllerHTTPSPort = httpsPort
	}
	report.Host.RemoteControlEnabled = remoteControlEnabled
	report.Host.TrustedDeviceCount = trustedDeviceCount
	report.Host.TrustStoreHealthy = trustStoreHealthy
	report.Configuration.ScheduleEnabled = settings.HourlyEnabled
	report.Configuration.RandomInterval = settings.RandomInterval
	report.Configuration.KeyboardTrigger = settings.KeyboardEnabled
	report.Configuration.MouseTrigger = settings.MouseEnabled
	report.Configuration.TriggerScope = settings.TriggerScope
	report.Configuration.QuietHoursEnabled = settings.QuietHoursEnabled
	report.Configuration.VolumeProtection = settings.VolumeProtection
	report.Configuration.ScreenTintEnabled = settings.TintEnabled
	report.Configuration.UpdateMode = settings.UpdateMode
	report.Configuration.UpdateChannel = settings.UpdateChannel
	report.Activity.RetainedEventCount = len(state.Events)
	for _, event := range state.Events {
		switch event.Kind {
		case "warning":
			report.Activity.WarningCount++
		case "error":
			report.Activity.ErrorCount++
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="fartclock-diagnostics.json"`)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, report)
}
