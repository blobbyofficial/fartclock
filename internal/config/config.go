package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	DefaultHTTPPort = 47821
	DefaultHTTPSPort = 47823
	DiscoveryPort   = 47822
	MDNSHostname    = "fartclock.local"

	// MaxIntervalMilliseconds is the largest interval representable by a
	// time.Duration in whole milliseconds (approximately 292 years).
	MaxIntervalMilliseconds int64 = 9_223_372_036_854
	maxSettingsBytes = 1 << 20
)

const (
	EventTriggerKeyboard = "keyboard"
	EventTriggerMouse = "mouse"
	EventTriggerWindowsStartup = "windowsStartup"
	EventTriggerManualLaunch = "manualLaunch"
	EventTriggerUserSignIn = "userSignIn"
	EventTriggerSessionUnlock = "sessionUnlock"
	EventTriggerSessionLock = "sessionLock"
	EventTriggerSessionEnding = "sessionEnding"
	EventTriggerIdle = "idle"
	EventTriggerActivityResumed = "activityResumed"
	EventTriggerApplicationStart = "applicationStart"
	EventTriggerApplicationExit = "applicationExit"
)

type EventTriggerSettings struct {
	Enabled bool `json:"enabled"`
	Sound string `json:"sound,omitempty"`
	CooldownSeconds int `json:"cooldownSeconds,omitempty"`
	ThresholdSeconds int `json:"thresholdSeconds,omitempty"`
}

func defaultEventTriggerSettings() map[string]EventTriggerSettings {
	return map[string]EventTriggerSettings{
		EventTriggerKeyboard: {}, EventTriggerMouse: {},
		EventTriggerWindowsStartup: {}, EventTriggerManualLaunch: {},
		EventTriggerUserSignIn: {}, EventTriggerSessionUnlock: {},
		EventTriggerSessionLock: {}, EventTriggerSessionEnding: {},
		EventTriggerIdle: {ThresholdSeconds: 300}, EventTriggerActivityResumed: {},
		EventTriggerApplicationStart: {}, EventTriggerApplicationExit: {},
	}
}

type Settings struct {
	OnboardingCompleted bool `json:"onboardingCompleted"`
	Enabled            bool     `json:"enabled"`
	HourlyEnabled      bool     `json:"hourlyEnabled"`
	IntervalMilliseconds    int64 `json:"intervalMilliseconds"`
	RandomInterval          bool  `json:"randomInterval"`
	IntervalMinMilliseconds int64 `json:"intervalMinMilliseconds"`
	IntervalMaxMilliseconds int64 `json:"intervalMaxMilliseconds"`

	// Deprecated minute-based fields are retained solely to migrate settings
	// written by older FartClock versions and to accept an older dashboard.
	IntervalMinutes    int `json:"intervalMinutes,omitempty"`
	IntervalMinMinutes int `json:"intervalMinMinutes,omitempty"`
	IntervalMaxMinutes int `json:"intervalMaxMinutes,omitempty"`
	KeyboardEnabled    bool     `json:"keyboardEnabled"`
	KeyboardKey        string   `json:"keyboardKey"`
	MouseEnabled       bool     `json:"mouseEnabled"`
	MouseButton        string   `json:"mouseButton"`
	EventTriggers map[string]EventTriggerSettings `json:"eventTriggers"`
	StartupTriggerEnabled bool `json:"startupTriggerEnabled,omitempty"`
	StartupTriggerOnManualLaunch bool `json:"startupTriggerOnManualLaunch,omitempty"`
	TriggerScope       string   `json:"triggerScope"` // global or foreground
	AllowedApps        []string `json:"allowedApps"`
	ApplicationTriggerApps []string `json:"applicationTriggerApps"`
	ApplicationTriggerExcludedApps []string `json:"applicationTriggerExcludedApps"`
	MaxPerHour         int      `json:"maxPerHour"`
	CooldownSeconds    int      `json:"cooldownSeconds"`
	QuietHoursEnabled  bool     `json:"quietHoursEnabled"`
	QuietStart         string   `json:"quietStart"`
	QuietEnd           string   `json:"quietEnd"`
	ExcludedApps       []string `json:"excludedApps"`
	CurrentSound       string   `json:"currentSound"`
	VolumeProtection   bool     `json:"volumeProtection"`
	TintEnabled        bool     `json:"tintEnabled"`
	TintColour         string   `json:"tintColour"`
	TintOpacity        int      `json:"tintOpacity"`
	TintFadeInMS       int      `json:"tintFadeInMs"`
	TintFadeOutMS      int      `json:"tintFadeOutMs"`
	TintMonitor        string   `json:"tintMonitor"`
	UpdateMode         string   `json:"updateMode"` // manual, startup (ask), auto (install verified updates at startup)
	UpdateChannel         string `json:"updateChannel"`
	UpdateChannelExplicit bool   `json:"updateChannelExplicit"`
	HTTPPort              int    `json:"httpPort"`
	// Startup and LAN dashboard are intentionally not user-disableable.
}

func Defaults() Settings {
	return Settings{
		Enabled: true, HourlyEnabled: true, IntervalMilliseconds: 3_600_000,
		IntervalMinMilliseconds: 1_200_000, IntervalMaxMilliseconds: 3_600_000,
		KeyboardEnabled: false, KeyboardKey: "F8",
		MouseEnabled: false, MouseButton: "left", EventTriggers: defaultEventTriggerSettings(), TriggerScope: "global", AllowedApps: []string{}, ApplicationTriggerApps: []string{}, ApplicationTriggerExcludedApps: []string{},
		MaxPerHour: 8, CooldownSeconds: 30,
		QuietStart: "22:00", QuietEnd: "08:00",
		ExcludedApps: []string{}, CurrentSound: "default.wav",
		VolumeProtection: true,
		TintEnabled:      true, TintColour: "#5b321d", TintOpacity: 9,
		TintFadeInMS: 100, TintFadeOutMS: 1200, TintMonitor: "all",
		UpdateMode: "manual", UpdateChannel: "stable", HTTPPort: DefaultHTTPPort,
	}
}


// ApplyBuildUpdateChannelDefault selects the matching release channel for a
// fresh or legacy installation. Prerelease builds use the preview feed; stable
// builds use the stable feed. A channel explicitly selected in the dashboard is
// never overwritten. Older settings that already selected preview are treated
// as explicit, while the old implicit stable default is migrated for alpha builds.
func (s *Settings) ApplyBuildUpdateChannelDefault(isPreviewBuild bool) bool {
	if s == nil || s.UpdateChannelExplicit {
		return false
	}
	if s.UpdateChannel != "" && s.UpdateChannel != "stable" && s.UpdateChannel != "preview" {
		return false
	}
	if s.UpdateChannel == "preview" {
		s.UpdateChannelExplicit = true
		return true
	}
	defaultChannel := "stable"
	if isPreviewBuild {
		defaultChannel = "preview"
	}
	if s.UpdateChannel == defaultChannel {
		return false
	}
	s.UpdateChannel = defaultChannel
	return true
}

func validateExecutableNameList(names []string, field string) error {
	if len(names) > 64 {
		return fmt.Errorf("%s must contain no more than 64 executable names", field)
	}
	for _, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" || name != raw || len(name) > 128 ||
			strings.ContainsAny(name, `/\\:`) || strings.Contains(name, "..") ||
			!strings.EqualFold(filepath.Ext(name), ".exe") {
			return fmt.Errorf("%s entries must be simple executable basenames ending in .exe", field)
		}
	}
	return nil
}

func (s Settings) Validate() error {
	if s.IntervalMilliseconds < 1 || s.IntervalMilliseconds > MaxIntervalMilliseconds {
		return errors.New("intervalMilliseconds must be between 1 millisecond and the maximum supported timer duration")
	}
	if s.IntervalMinMilliseconds < 1 || s.IntervalMaxMilliseconds < s.IntervalMinMilliseconds ||
		s.IntervalMaxMilliseconds > MaxIntervalMilliseconds {
		return errors.New("random interval must be between 1 millisecond and the maximum supported timer duration, with maximum greater than or equal to minimum")
	}
	if !validKeyboardKey(s.KeyboardKey) {
		return errors.New("keyboardKey must be a function key from F1–F11 or F13–F24 (F12 is reserved by Windows)")
	}
	if s.MouseButton != "left" && s.MouseButton != "right" && s.MouseButton != "middle" {
		return errors.New("mouseButton must be left, right or middle")
	}
	for id, trigger := range s.EventTriggers {
		if _, ok := defaultEventTriggerSettings()[id]; !ok {
			return fmt.Errorf("unsupported event trigger %q", id)
		}
		if id == EventTriggerIdle {
			if trigger.ThresholdSeconds < 30 || trigger.ThresholdSeconds > 86400 {
				return errors.New("idle thresholdSeconds must be between 30 and 86400")
			}
		} else if trigger.ThresholdSeconds != 0 {
			return fmt.Errorf("thresholdSeconds is supported only by the idle event trigger")
		}
		if trigger.CooldownSeconds < 0 || trigger.CooldownSeconds > 3600 {
			return fmt.Errorf("event trigger %q cooldownSeconds must be between 0 and 3600", id)
		}
		if trigger.Sound != "" && (trigger.Sound == "." || trigger.Sound == ".." ||
			strings.ContainsAny(trigger.Sound, `/\\:`) || strings.Contains(trigger.Sound, "..") ||
			!strings.EqualFold(filepath.Ext(trigger.Sound), ".wav")) {
			return fmt.Errorf("event trigger %q sound must be a simple WAV filename or empty to inherit the global sound", id)
		}
	}
	if err := validateExecutableNameList(s.ApplicationTriggerApps, "applicationTriggerApps"); err != nil {
		return err
	}
	if err := validateExecutableNameList(s.ApplicationTriggerExcludedApps, "applicationTriggerExcludedApps"); err != nil {
		return err
	}
	if s.TriggerScope != "global" && s.TriggerScope != "foreground" {
		return errors.New("triggerScope must be global or foreground")
	}
	if s.TintMonitor != "all" && s.TintMonitor != "primary" && s.TintMonitor != "random" {
		return errors.New("tintMonitor must be all, primary or random")
	}
	if s.MaxPerHour < 0 || s.MaxPerHour > 120 {
		return errors.New("maxPerHour must be between 0 and 120 (0 means unlimited)")
	}
	if s.CooldownSeconds < 0 || s.CooldownSeconds > 3600 {
		return errors.New("cooldownSeconds must be between 0 and 3600")
	}
	if s.TintOpacity < 0 || s.TintOpacity > 20 {
		return errors.New("tintOpacity must be between 0 and 20")
	}
	if s.TintFadeInMS < 0 || s.TintFadeInMS > 5000 || s.TintFadeOutMS < 0 || s.TintFadeOutMS > 10000 {
		return errors.New("invalid tint fade duration")
	}
	if s.HTTPPort < 1024 || s.HTTPPort > 65535 {
		return errors.New("httpPort must be between 1024 and 65535")
	}
	if s.UpdateMode != "manual" && s.UpdateMode != "startup" && s.UpdateMode != "auto" {
		return errors.New("updateMode must be manual, startup or auto")
	}
	if s.UpdateChannel != "stable" && s.UpdateChannel != "preview" {
		return errors.New("updateChannel must be stable or preview")
	}
	if _, err := time.Parse("15:04", s.QuietStart); err != nil {
		return fmt.Errorf("invalid quietStart: %w", err)
	}
	if _, err := time.Parse("15:04", s.QuietEnd); err != nil {
		return fmt.Errorf("invalid quietEnd: %w", err)
	}
	if s.CurrentSound == "" || s.CurrentSound == "." || s.CurrentSound == ".." ||
		strings.ContainsAny(s.CurrentSound, `/\\:`) || strings.Contains(s.CurrentSound, "..") ||
		!strings.EqualFold(filepath.Ext(s.CurrentSound), ".wav") {
		return errors.New("currentSound must be a simple WAV filename")
	}
	for _, app := range append(append([]string{}, s.ExcludedApps...), s.AllowedApps...) {
		if strings.TrimSpace(app) == "" || strings.ContainsAny(app, `/\\`) || strings.Contains(app, "..") {
			return errors.New("application lists must contain executable basenames only")
		}
	}
	return nil
}

// MigrateEventTriggers fills in newly introduced disabled defaults and
// migrates transitional startup booleans from earlier development builds.
// It also normalizes optional application-trigger lists for older settings.
func (s *Settings) MigrateEventTriggers() {
	if s.ApplicationTriggerApps == nil {
		s.ApplicationTriggerApps = []string{}
	}
	if s.ApplicationTriggerExcludedApps == nil {
		s.ApplicationTriggerExcludedApps = []string{}
	}
	if s.EventTriggers == nil {
		s.EventTriggers = defaultEventTriggerSettings()
	}
	for id, value := range defaultEventTriggerSettings() {
		if _, exists := s.EventTriggers[id]; !exists {
			s.EventTriggers[id] = value
		}
	}
	if idle := s.EventTriggers[EventTriggerIdle]; idle.ThresholdSeconds == 0 {
		idle.ThresholdSeconds = 300
		s.EventTriggers[EventTriggerIdle] = idle
	}
	// Keyboard and mouse keep their dedicated legacy enable fields because
	// older dashboard clients still write them. Mirror those authoritative
	// values into the typed trigger map so exported/saved trigger state never
	// reports an enabled input trigger as disabled.
	keyboard := s.EventTriggers[EventTriggerKeyboard]
	keyboard.Enabled = s.KeyboardEnabled
	s.EventTriggers[EventTriggerKeyboard] = keyboard
	mouse := s.EventTriggers[EventTriggerMouse]
	mouse.Enabled = s.MouseEnabled
	s.EventTriggers[EventTriggerMouse] = mouse

	if s.StartupTriggerEnabled {
		value := s.EventTriggers[EventTriggerWindowsStartup]
		value.Enabled = true
		s.EventTriggers[EventTriggerWindowsStartup] = value
	}
	if s.StartupTriggerOnManualLaunch {
		value := s.EventTriggers[EventTriggerManualLaunch]
		value.Enabled = true
		s.EventTriggers[EventTriggerManualLaunch] = value
	}
	s.StartupTriggerEnabled = false
	s.StartupTriggerOnManualLaunch = false
}

// MigrateLegacyIntervals converts minute-based fields from older settings
// documents or older dashboard clients into the current millisecond fields.
// It is safe to call for current settings; already-populated millisecond
// values always take precedence.
func (s *Settings) MigrateLegacyIntervals() {
	if s.IntervalMilliseconds == 0 && s.IntervalMinutes > 0 {
		s.IntervalMilliseconds = int64(s.IntervalMinutes) * 60_000
	}
	if s.IntervalMinMilliseconds == 0 && s.IntervalMinMinutes > 0 {
		s.IntervalMinMilliseconds = int64(s.IntervalMinMinutes) * 60_000
	}
	if s.IntervalMaxMilliseconds == 0 && s.IntervalMaxMinutes > 0 {
		s.IntervalMaxMilliseconds = int64(s.IntervalMaxMinutes) * 60_000
	}
	s.IntervalMinutes = 0
	s.IntervalMinMinutes = 0
	s.IntervalMaxMinutes = 0
}

func validKeyboardKey(key string) bool {
	// F12 is reserved by Windows for debugging. Other ordinary keys can
	// disrupt typing when registered globally without modifiers, so only
	// function keys are accepted as safe, predictable triggers.
	k := strings.ToUpper(strings.TrimSpace(key))
	if len(k) < 2 || len(k) > 3 || k[0] != 'F' {
		return false
	}
	n := 0
	for _, c := range k[1:] {
		if c < '0' || c > '9' {
			return false
		}
		n = n*10 + int(c-'0')
	}
	return n >= 1 && n <= 24 && n != 12
}

func Load(path string) (Settings, error) {
	settings, _, err := LoadWithRecovery(path)
	return settings, err
}

// LoadWithRecovery loads settings and reports whether it had to use the .bak
// file. Callers can keep the recovered preferences while making the recovery
// visible to the user instead of silently resetting or hiding the event.
func LoadWithRecovery(path string) (Settings, bool, error) {
	settings, err := loadFile(path)
	if err == nil {
		return settings, false, nil
	}

	backupPath := path + ".bak"
	backupSettings, backupErr := loadFile(backupPath)
	if errors.Is(err, os.ErrNotExist) {
		if backupErr == nil {
			// If moving the backup fails, the caller can still use the recovered
			// in-memory settings and write a fresh primary file.
			if renameErr := os.Rename(backupPath, path); renameErr != nil {
				return backupSettings, true, nil
			}
			return backupSettings, true, nil
		}
		if errors.Is(backupErr, os.ErrNotExist) {
			return Defaults(), false, nil
		}
		return Settings{}, false, backupErr
	}

	// A malformed primary file must not be silently discarded when defaults
	// are saved during startup. Preserve it before restoring a backup or
	// allowing the caller to create a fresh settings file.
	if backupErr == nil {
		if _, preserveErr := preserveCorruptSettings(path); preserveErr != nil {
			return Settings{}, false, fmt.Errorf("recover settings backup; preserve corrupt primary: %w", preserveErr)
		}
		// The backup remains available if the rename fails. The caller receives
		// the valid settings and can write a fresh primary file at startup.
		_ = os.Rename(backupPath, path)
		return backupSettings, true, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		if _, preserveErr := preserveCorruptSettings(path); preserveErr != nil {
			return Settings{}, false, fmt.Errorf("%v; preserve corrupt settings: %w", err, preserveErr)
		}
	}
	return Settings{}, false, err
}

// preserveCorruptSettings moves an invalid settings document aside without
// overwriting an earlier diagnostic copy. This gives startup recovery a safe
// path to create a new settings.json when no valid backup is available.
func preserveCorruptSettings(path string) (string, error) {
	for suffix := 0; suffix < 1000; suffix++ {
		corruptPath := path + ".corrupt"
		if suffix > 0 {
			corruptPath = fmt.Sprintf("%s.corrupt.%d", path, suffix)
		}
		_, statErr := os.Lstat(corruptPath)
		if statErr == nil {
			continue
		}
		if !errors.Is(statErr, os.ErrNotExist) {
			return "", fmt.Errorf("inspect recovery copy %q: %w", corruptPath, statErr)
		}
		if err := os.Rename(path, corruptPath); err != nil {
			return "", fmt.Errorf("preserve invalid settings at %q: %w", corruptPath, err)
		}
		return corruptPath, nil
	}
	return "", errors.New("could not find an unused corrupt-settings backup filename")
}

func loadFile(path string) (Settings, error) {
	file, err := os.Open(path)
	if err != nil {
		return Settings{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxSettingsBytes+1))
	if err != nil {
		return Settings{}, err
	}
	if len(data) > maxSettingsBytes {
		return Settings{}, fmt.Errorf("settings file exceeds the %d-byte safety limit", maxSettingsBytes)
	}
	s := Defaults()
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}
	// Detect whether each newer duration field was present. Loading into
	// Defaults alone would otherwise make the new default mask an old value.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return Settings{}, fmt.Errorf("read settings fields: %w", err)
	}
	if _, ok := fields["intervalMilliseconds"]; !ok && s.IntervalMinutes > 0 {
		s.IntervalMilliseconds = int64(s.IntervalMinutes) * 60_000
	}
	if _, ok := fields["intervalMinMilliseconds"]; !ok && s.IntervalMinMinutes > 0 {
		s.IntervalMinMilliseconds = int64(s.IntervalMinMinutes) * 60_000
	}
	if _, ok := fields["intervalMaxMilliseconds"]; !ok && s.IntervalMaxMinutes > 0 {
		s.IntervalMaxMilliseconds = int64(s.IntervalMaxMinutes) * 60_000
	}
	s.MigrateLegacyIntervals()
	s.MigrateEventTriggers()
	// Migrate older configurations that used ordinary keys such as A or
	// Space. Do not discard the user's other settings because of this change.
	if !validKeyboardKey(s.KeyboardKey) {
		s.KeyboardEnabled = false
		s.KeyboardKey = Defaults().KeyboardKey
	}
	if err := s.Validate(); err != nil {
		return Settings{}, err
	}
	return s, nil
}

func Save(path string, s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := writeSyncedSettingsFile(tmp, data); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("write temporary settings: %w", err)
	}
	if err := replaceFile(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func writeSyncedSettingsFile(path string, data []byte) (writeErr error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if err := file.Close(); writeErr == nil && err != nil {
			writeErr = err
		}
	}()
	if err := file.Chmod(0o600); err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	return nil
}

// replaceFile handles Windows' refusal to rename over an existing file while
// retaining a recoverable backup if the second rename fails.
func replaceFile(tmp, target string) error {
	if err := os.Rename(tmp, target); err == nil {
		return nil
	}
	if _, err := os.Stat(target); err != nil {
		return err
	}
	backup := target + ".bak"
	_ = os.Remove(backup)
	if err := os.Rename(target, backup); err != nil {
		return fmt.Errorf("prepare settings replacement: %w", err)
	}
	if err := os.Rename(tmp, target); err != nil {
		rollbackErr := os.Rename(backup, target)
		if rollbackErr != nil {
			return fmt.Errorf("replace settings failed: %v; restore backup failed: %w", err, rollbackErr)
		}
		return err
	}
	_ = os.Remove(backup)
	return nil
}

func DataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "FartClock"), nil
}
