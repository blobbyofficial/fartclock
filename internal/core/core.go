package core

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
)

type Event struct {
	At             time.Time `json:"at"`
	Kind           string    `json:"kind"`
	Message        string    `json:"message"`
	Source         string    `json:"source,omitempty"`
	Trigger        string    `json:"trigger,omitempty"`
	Sound          string    `json:"sound,omitempty"`
	Result         string    `json:"result,omitempty"`
	Reason         string    `json:"reason,omitempty"`
	ControllerName string    `json:"controllerName,omitempty"`
}

// PlaybackAttribution contains only the user-facing origin of a playback
// request. It deliberately excludes controller IDs, credentials, IP addresses
// and foreground application names.
type PlaybackAttribution struct {
	Source         string
	Trigger        string
	ControllerName string
}

type Sound struct {
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	DurationMS int64  `json:"durationMs,omitempty"`
}

type State struct {
	Version       string          `json:"version"`
	Enabled       bool            `json:"enabled"`
	Playing       bool            `json:"playing"`
	NextFart      string          `json:"nextFart,omitempty"`
	LastFart      string          `json:"lastFart,omitempty"`
	TotalFarts    uint64          `json:"totalFarts"`
	FartsThisHour int             `json:"fartsThisHour"`
	CurrentSound  string          `json:"currentSound"`
	Sounds        []Sound         `json:"sounds"`
	Events        []Event         `json:"events"`
	Settings      config.Settings `json:"settings"`
	PauseUntil    string          `json:"pauseUntil,omitempty"`
}

type Player func(path string, volumeProtection bool) error

// ErrPlaybackBusy means a playback request was rejected because another sound
// is already active. Requests are deliberately not queued or allowed to replace it.
var ErrPlaybackBusy = errors.New("a sound is already playing; this request was not started")

// triggerDebounceInterval filters duplicate hook/OS notifications for the
// same configured trigger. It is separate from user-configured per-trigger
// cooldown, which begins only after successful audio completion.
const triggerDebounceInterval = 700 * time.Millisecond

type VisualEffect func(config.Settings)

// cloneSettings gives Manager exclusive ownership of the maps and slices in a
// Settings value. A struct copy alone would leave callers able to mutate the
// trigger map or application lists without the manager lock or a disk save.
func cloneSettings(settings config.Settings) config.Settings {
	if settings.EventTriggers != nil {
		triggers := make(map[string]config.EventTriggerSettings, len(settings.EventTriggers))
		for id, trigger := range settings.EventTriggers {
			triggers[id] = trigger
		}
		settings.EventTriggers = triggers
	}
	settings.AllowedApps = cloneStringSlice(settings.AllowedApps)
	settings.ExcludedApps = cloneStringSlice(settings.ExcludedApps)
	settings.ApplicationTriggerApps = cloneStringSlice(settings.ApplicationTriggerApps)
	settings.ApplicationTriggerExcludedApps = cloneStringSlice(settings.ApplicationTriggerExcludedApps)
	return settings
}

func cloneStringSlice(values []string) []string {
	if values == nil {
		return nil
	}
	cloned := make([]string, len(values))
	copy(cloned, values)
	return cloned
}

// Manager owns all application state. A single timer drives scheduled playback;
// input hooks only enqueue qualifying events and never poll in a loop.
type Manager struct {
	mu              sync.RWMutex
	settingsWriteMu sync.Mutex
	settings        config.Settings
	settingsPath    string
	soundDir        string
	version         string
	player          Player
	effect          VisualEffect
	playing         bool
	playingSound    string
	scheduledSkipLoggedForCurrentPlayback bool
	closed          bool
	playbackWG      sync.WaitGroup
	lastPlayed      time.Time
	lastPreview     time.Time
	nextFart        time.Time
	pauseUntil      time.Time
	total           uint64
	played          []time.Time
	events          []Event
	lastTriggerEvent map[string]time.Time
	lastTriggerPlayback map[string]time.Time
	wake            chan struct{}
	stop            chan struct{}
	stopped         chan struct{}
	playbackDone    chan struct{}
}

func New(settingsPath, soundDir, version string, initial config.Settings, player Player, effect VisualEffect) (*Manager, error) {
	initial = cloneSettings(initial)
	if err := initial.Validate(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(soundDir, 0o700); err != nil {
		return nil, err
	}
	if player == nil {
		player = func(string, bool) error { return errors.New("audio playback is unavailable on this platform") }
	}
	m := &Manager{settings: initial, lastTriggerEvent: make(map[string]time.Time), lastTriggerPlayback: make(map[string]time.Time), settingsPath: settingsPath, soundDir: soundDir, version: version,
		player: player, effect: effect, wake: make(chan struct{}, 1), stop: make(chan struct{}), stopped: make(chan struct{}), playbackDone: make(chan struct{}, 1)}
	m.addEventLocked("system", "FartClock started")
	go m.scheduler()
	return m, nil
}

func (m *Manager) Close() {
	m.mu.Lock()
	if !m.closed {
		m.closed = true
		close(m.stop)
	}
	m.mu.Unlock()
	<-m.stopped
	// Audio playback is synchronous on its worker. Waiting here gives the
	// Windows audio layer time to restore the original mute/volume state before
	// an update or normal shutdown releases the process mutex.
	m.playbackWG.Wait()
}

func (m *Manager) Settings() config.Settings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return cloneSettings(m.settings)
}

func (m *Manager) UpdateSettings(next config.Settings) error {
	return m.writeSettings(next, "Dashboard settings updated")
}

func (m *Manager) writeSettings(next config.Settings, event string) error {
	// Take ownership before migration/validation. Callers often start from
	// Settings(), but this boundary must remain safe even if a caller later
	// reuses or mutates its input value.
	next = cloneSettings(next)
	// Older open dashboard tabs may POST a settings object without the newer
	// eventTriggers map. Refill disabled defaults and migrate legacy fields so
	// a routine settings save cannot erase event-trigger configuration.
	next.MigrateEventTriggers()
	if err := next.Validate(); err != nil {
		return err
	}
	m.settingsWriteMu.Lock()
	defer m.settingsWriteMu.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("FartClock is shutting down")
	}
	if err := config.Save(m.settingsPath, next); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	m.settings = next
	m.addEventLocked("settings", event)
	select {
	case m.wake <- struct{}{}:
	default:
	}
	return nil
}

func (m *Manager) SetEnabled(enabled bool) error {
	m.settingsWriteMu.Lock()
	defer m.settingsWriteMu.Unlock()
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return errors.New("FartClock is shutting down")
	}
	next := m.settings
	next.Enabled = enabled
	if err := config.Save(m.settingsPath, next); err != nil {
		m.mu.Unlock()
		return fmt.Errorf("save settings: %w", err)
	}
	m.settings = next
	if enabled {
		m.addEventLocked("status", "Farting enabled")
	} else {
		m.addEventLocked("status", "Farting disabled; background app remains active")
	}
	m.mu.Unlock()
	select {
	case m.wake <- struct{}{}:
	default:
	}
	return nil
}

func (m *Manager) Pause(d time.Duration) {
	if d < 0 {
		d = 0
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.pauseUntil = time.Now().Add(d)
	if d == 0 {
		m.pauseUntil = time.Time{}
	}
	m.addEventLocked("status", pauseMessage(d))
	m.mu.Unlock()
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// NotifyScheduleClockChange asks the scheduler to recompute its next deadline
// after Windows reports a clock, timezone/settings, or resume transition.
// The deadline is recalculated from the current local time; overdue intervals
// are not replayed as a burst after a long sleep.
func (m *Manager) NotifyScheduleClockChange() {
	m.mu.RLock()
	closed := m.closed
	m.mu.RUnlock()
	if closed {
		return
	}
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

func pauseMessage(d time.Duration) string {
	if d == 0 {
		return "Pause cleared"
	}
	return "Farts paused for " + d.Round(time.Minute).String()
}

func (m *Manager) play(reason string, bypassMaster, bypassRateLimits bool) error {
	return m.playWithPolicy(PlaybackAttribution{Source: "manual", Trigger: reason}, bypassMaster, bypassRateLimits, false, nil)
}

func (m *Manager) Play(reason string) error {
	source := "manual"
	trigger := cleanActivityLabel(reason, 64)
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "dashboard":
		source = "dashboard"
		trigger = "Dashboard play"
	case "tray double-click":
		source = "tray"
		trigger = "Tray double-click"
	case "scheduled":
		source = "schedule"
		trigger = "Schedule"
	}
	return m.PlayWithAttribution(PlaybackAttribution{Source: source, Trigger: trigger})
}

// PlayWithAttribution starts a normal playback and records its trusted origin.
// Remote callers must receive attribution from the server's authenticated
// request context; callers must never copy it from request JSON or headers.
func (m *Manager) PlayWithAttribution(attribution PlaybackAttribution) error {
	return m.playWithPolicy(normalizePlaybackAttribution(attribution), false, false, false, nil)
}

func (m *Manager) playScheduled() error {
	return m.playWithPolicy(PlaybackAttribution{Source: "schedule", Trigger: "Schedule"}, false, true, true, nil)
}

type inputTrigger struct {
	kind          string
	key           string
	foregroundApp string
}

func triggerSettingsID(trigger *inputTrigger) string {
	if trigger == nil { return "" }
	switch strings.ToLower(trigger.kind) {
	case "keyboard": return config.EventTriggerKeyboard
	case "mouse": return config.EventTriggerMouse
	case "event": return strings.TrimSpace(trigger.key)
	default: return ""
	}
}

func eventTriggerActivityLabel(id string) string {
	switch id {
	case config.EventTriggerKeyboard: return "Keyboard"
	case config.EventTriggerMouse: return "Mouse"
	case config.EventTriggerWindowsStartup: return "Windows startup"
	case config.EventTriggerManualLaunch: return "Manual application launch"
	case config.EventTriggerUserSignIn: return "Windows user sign-in"
	case config.EventTriggerSessionUnlock: return "Windows session unlock"
	case config.EventTriggerSessionLock: return "Windows session lock"
	case config.EventTriggerSessionEnding: return "Windows session ending"
	case config.EventTriggerIdle: return "Computer idle"
	case config.EventTriggerActivityResumed: return "Activity resumed"
	case config.EventTriggerApplicationStart: return "Selected application started"
	case config.EventTriggerApplicationExit: return "Selected application exited"
	default: return "System event"
	}
}

func normalizePlaybackAttribution(attribution PlaybackAttribution) PlaybackAttribution {
	source := strings.ToLower(strings.TrimSpace(attribution.Source))
	switch source {
	case "dashboard", "tray", "schedule", "keyboard", "mouse", "system", "remote", "manual":
	default:
		source = "manual"
	}
	attribution.Source = source
	attribution.Trigger = cleanActivityLabel(attribution.Trigger, 64)
	if attribution.Trigger == "" {
		switch source {
		case "dashboard":
			attribution.Trigger = "Dashboard play"
		case "tray":
			attribution.Trigger = "Tray play"
		case "schedule":
			attribution.Trigger = "Schedule"
		case "keyboard":
			attribution.Trigger = "Keyboard"
		case "mouse":
			attribution.Trigger = "Mouse"
		case "remote":
			attribution.Trigger = "Remote play"
		default:
			attribution.Trigger = "Manual play"
		}
	}
	if source == "remote" {
		attribution.ControllerName = cleanActivityLabel(attribution.ControllerName, 48)
		if attribution.ControllerName == "" {
			attribution.ControllerName = "Unnamed paired device"
		}
	} else {
		attribution.ControllerName = ""
	}
	return attribution
}

func cleanActivityLabel(value string, maxRunes int) string {
	value = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value))
	runes := []rune(value)
	if len(runes) > maxRunes {
		value = string(runes[:maxRunes])
	}
	return strings.TrimSpace(value)
}

func (m *Manager) addPlaybackEventLocked(kind, message string, attribution PlaybackAttribution, sound, result, reason string) {
	attribution = normalizePlaybackAttribution(attribution)
	m.addStructuredEventLocked(Event{
		At: time.Now(), Kind: kind, Message: message,
		Source: attribution.Source, Trigger: attribution.Trigger,
		Sound: cleanActivityLabel(sound, 96), Result: result,
		Reason: cleanActivityLabel(reason, 160), ControllerName: attribution.ControllerName,
	})
}

// runVisualEffect isolates optional desktop effects from the audio lifecycle.
// A panic in tint/display code must not leave the playback reservation active or
// prevent the sound from reaching the audio worker.
// invokePlayer converts a backend panic into a playback error. A panic in a
// platform audio wrapper must not crash the process or leave Manager.playing
// stuck forever.
func invokePlayer(player Player, path string, volumeProtection bool) (playErr error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			playErr = fmt.Errorf("audio player panicked: %v", recovered)
		}
	}()
	return player(path, volumeProtection)
}

func (m *Manager) runVisualEffect(settings config.Settings) {
	if m.effect == nil {
		return
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			m.mu.Lock()
			if !m.closed {
				m.addEventLocked("warning", fmt.Sprintf("Visual effect failed; continuing audio playback: %v", recovered))
			}
			m.mu.Unlock()
		}
	}()
	m.effect(settings)
}

func (m *Manager) playWithPolicy(attribution PlaybackAttribution, bypassMaster, bypassRateLimits, scheduled bool, trigger *inputTrigger) error {
	attribution = normalizePlaybackAttribution(attribution)
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return errors.New("FartClock is shutting down")
	}
	// Capture time after taking the policy lock. Concurrent notifications can
	// acquire this lock in a different order from their call timestamps; taking
	// time before locking can make a duplicate event look older and let it
	// bypass the debounce window.
	now := time.Now()

	// Input eligibility and the playback reservation share this lock. Checking
	// settings in HandleInput and then calling Play separately allowed an input
	// event already queued by Windows to slip through after its trigger was
	// disabled.
	triggerID := triggerSettingsID(trigger)
	if trigger != nil {
		kind := strings.ToLower(strings.TrimSpace(trigger.kind))
		if !inputTriggerEnabled(m.settings, kind, trigger.key) {
			m.mu.Unlock()
			return nil
		}
		switch kind {
		case "keyboard", "mouse":
			switch m.settings.TriggerScope {
			case "global":
			case "foreground":
				if !inputForegroundAllowed(m.settings, trigger.foregroundApp) {
					m.mu.Unlock()
					return nil
				}
			default:
				m.mu.Unlock()
				return nil
			}
			attribution.Source = kind
			if kind == "keyboard" {
				attribution.Trigger = "Keyboard"
				if key := cleanActivityLabel(trigger.key, 24); key != "" {
					attribution.Trigger += " · " + key
				}
			} else {
				attribution.Trigger = "Mouse"
				if button := cleanActivityLabel(trigger.key, 24); button != "" {
					attribution.Trigger += " · " + button
				}
			}
		case "event":
			attribution.Source = "system"
			attribution.Trigger = eventTriggerActivityLabel(trigger.key)
		default:
			m.mu.Unlock()
			return nil
		}
		// Debounce identical trigger notifications independently. A keyboard
		// hotkey cannot suppress a mouse click, an application-start event
		// cannot suppress an application-exit event, and separate configured
		// event triggers retain independent debounce windows.
		if triggerID != "" {
			last := m.lastTriggerEvent[triggerID]
			elapsed := now.Sub(last)
			if !last.IsZero() && elapsed >= 0 && elapsed < triggerDebounceInterval {
				m.mu.Unlock()
				return nil
			}
			if m.lastTriggerEvent == nil {
				m.lastTriggerEvent = make(map[string]time.Time)
			}
			m.lastTriggerEvent[triggerID] = now
		}
		attribution = normalizePlaybackAttribution(attribution)
	}

	name := m.settings.CurrentSound
	triggerSettings := m.settings.EventTriggers[triggerID]
	if triggerSettings.Sound != "" { name = triggerSettings.Sound }
	if scheduled {
		// A timer can expire while a settings writer holds m.mu. The writer
		// queues wake before releasing this lock, but the scheduler may already
		// have selected timer.C and be waiting to enter this method. Re-check
		// the wake here, under the same lock as the settings snapshot and
		// playback reservation, so a stale deadline cannot fire immediately
		// after an interval change has been committed.
		select {
		case <-m.wake:
			m.mu.Unlock()
			return nil
		default:
		}
		// A scheduled tick is a one-shot opportunity. Settings, pause and
		// quiet-hours overrides are intentionally silent; only an overlap with
		// an already-playing sound creates the bounded "skipped" Activity entry.
		if !m.settings.HourlyEnabled || !m.settings.Enabled ||
			(!m.pauseUntil.IsZero() && now.Before(m.pauseUntil)) || m.isQuietLocked(now) {
			m.mu.Unlock()
			return nil
		}
		if m.playing {
			// Retain one useful activity record rather than generating one event
			// for every tick while the current sound is playing.
			if !m.scheduledSkipLoggedForCurrentPlayback {
				m.addPlaybackEventLocked("blocked", "Scheduled playback skipped because a sound is already playing", attribution, name, "skipped", "Another sound was already playing")
				m.scheduledSkipLoggedForCurrentPlayback = true
			}
			m.mu.Unlock()
			return nil
		}
	} else {
		if !m.settings.Enabled && !bypassMaster {
			m.addPlaybackEventLocked("blocked", "Playback blocked", attribution, name, "blocked", "FartClock is disabled")
			m.mu.Unlock()
			return errors.New("farting is disabled")
		}
		if !m.pauseUntil.IsZero() && now.Before(m.pauseUntil) {
			m.addPlaybackEventLocked("blocked", "Playback blocked", attribution, name, "blocked", "Playback is paused")
			m.mu.Unlock()
			return errors.New("farting is temporarily paused")
		}
		if m.isQuietLocked(now) {
			m.addPlaybackEventLocked("blocked", "Playback blocked", attribution, name, "blocked", "Quiet hours are active")
			m.mu.Unlock()
			return errors.New("quiet hours are active")
		}
		if m.playing {
			m.addPlaybackEventLocked("blocked", "Playback request rejected", attribution, name, "blocked", "Another sound was already playing")
			m.mu.Unlock()
			return ErrPlaybackBusy
		}
	}

	m.trimPlayedLocked(now)
	// These two controls intentionally govern manual and input-triggered
	// playback only. The schedule interval is the user's chosen timing and
	// must not be silently overridden by a separate cooldown or hourly cap.
	if !bypassRateLimits {
		if !m.lastPlayed.IsZero() && now.Sub(m.lastPlayed) < time.Duration(m.settings.CooldownSeconds)*time.Second {
			m.addPlaybackEventLocked("blocked", "Playback blocked", attribution, name, "blocked", "The manual playback cooldown is active")
			m.mu.Unlock()
			return errors.New("playback cooldown is active")
		}
		if m.settings.MaxPerHour > 0 && len(m.played) >= m.settings.MaxPerHour {
			m.addPlaybackEventLocked("blocked", "Playback blocked", attribution, name, "blocked", "The hourly playback limit has been reached")
			m.mu.Unlock()
			return errors.New("hourly limit reached")
		}
	}

	if triggerID != "" && triggerSettings.CooldownSeconds > 0 {
		last := m.lastTriggerPlayback[triggerID]
		if !last.IsZero() && now.Sub(last) < time.Duration(triggerSettings.CooldownSeconds)*time.Second {
			m.addPlaybackEventLocked("blocked", "Trigger cooldown active", attribution, name, "blocked", "This trigger's cooldown is active")
			m.mu.Unlock()
			return errors.New("trigger cooldown is active")
		}
	}

	path := filepath.Join(m.soundDir, name)
	if _, err := os.Stat(path); err != nil {
		m.addPlaybackEventLocked("blocked", "Playback blocked", attribution, name, "blocked", "The selected WAV sound is unavailable")
		m.mu.Unlock()
		return fmt.Errorf("sound %q is unavailable; upload a WAV sound in the dashboard", name)
	}
	m.playing = true
	m.playingSound = name
	m.scheduledSkipLoggedForCurrentPlayback = false
	m.playbackWG.Add(1)
	// Accepted means all policy checks passed and this request owns the
	// single playback reservation. Started is recorded by the worker at the
	// point it actually enters the audio backend.
	m.addPlaybackEventLocked("play", "Playback accepted", attribution, name, "accepted", "")
	settings := m.settings
	m.mu.Unlock()

	m.runVisualEffect(settings)
	go func() {
		defer m.playbackWG.Done()
		m.mu.Lock()
		m.addPlaybackEventLocked("play", "Playback started", attribution, name, "started", "")
		m.mu.Unlock()
		err := invokePlayer(m.player, path, settings.VolumeProtection)
		m.mu.Lock()
		m.playing = false
		m.playingSound = ""
		if err != nil {
			m.addPlaybackEventLocked("error", "Audio playback failed: "+err.Error(), attribution, name, "failed", err.Error())
		} else {
			// Count only completed playback. A failed or muted/unavailable output
			// must not consume the hourly allowance or start the cooldown.
			completedAt := time.Now()
			m.lastPlayed = completedAt
			m.played = append(m.played, completedAt)
			m.total++
			// Only a successful playback consumes this trigger's user-facing
			// cooldown, matching the global cooldown/hourly-counter semantics.
			if triggerID != "" {
				if m.lastTriggerPlayback == nil {
					m.lastTriggerPlayback = make(map[string]time.Time)
				}
				m.lastTriggerPlayback[triggerID] = completedAt
			}
			m.addPlaybackEventLocked("play", "Playback completed", attribution, name, "completed", "")
		}
		m.mu.Unlock()
		m.notifyPlaybackDone()
	}()
	return nil
}

// PreviewSound plays a selected library entry without changing the schedule,
// total-fart count or rolling hourly quota. It still respects global disable,
// quiet hours, pause state and overlap protection.
func (m *Manager) PreviewSound(name string) error {
	return m.PreviewSoundWithAttribution(name, PlaybackAttribution{Source: "dashboard", Trigger: "Sound preview"})
}

// PreviewSoundWithAttribution records the origin of a preview request without
// counting it as a completed scheduled/manual playback.
func (m *Manager) PreviewSoundWithAttribution(name string, attribution PlaybackAttribution) error {
	attribution = normalizePlaybackAttribution(attribution)
	if attribution.Trigger == "Dashboard play" || attribution.Trigger == "Manual play" {
		attribution.Trigger = "Sound preview"
	}
	if name == "" || filepath.Base(name) != name || strings.Contains(name, "..") ||
		!strings.EqualFold(filepath.Ext(name), ".wav") {
		return errors.New("invalid sound filename")
	}
	path := filepath.Join(m.soundDir, name)
	now := time.Now()
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return errors.New("FartClock is shutting down")
	}
	if _, err := os.Stat(path); err != nil {
		m.addPlaybackEventLocked("blocked", "Sound preview blocked", attribution, name, "blocked", "The selected WAV sound is unavailable")
		m.mu.Unlock()
		return errors.New("sound does not exist")
	}
	if !m.settings.Enabled {
		m.addPlaybackEventLocked("blocked", "Sound preview blocked", attribution, name, "blocked", "FartClock is disabled")
		m.mu.Unlock()
		return errors.New("farting is disabled")
	}
	if !m.pauseUntil.IsZero() && now.Before(m.pauseUntil) {
		m.addPlaybackEventLocked("blocked", "Sound preview blocked", attribution, name, "blocked", "Playback is paused")
		m.mu.Unlock()
		return errors.New("farting is temporarily paused")
	}
	if m.isQuietLocked(now) {
		m.addPlaybackEventLocked("blocked", "Sound preview blocked", attribution, name, "blocked", "Quiet hours are active")
		m.mu.Unlock()
		return errors.New("quiet hours are active")
	}
	if m.playing {
		m.addPlaybackEventLocked("blocked", "Sound preview rejected", attribution, name, "blocked", "Another sound was already playing")
		m.mu.Unlock()
		return ErrPlaybackBusy
	}
	if !m.lastPreview.IsZero() && now.Sub(m.lastPreview) < 2*time.Second {
		m.addPlaybackEventLocked("blocked", "Sound preview blocked", attribution, name, "blocked", "The preview cooldown is active")
		m.mu.Unlock()
		return errors.New("preview cooldown is active")
	}
	m.lastPreview = now
	m.playing = true
	m.playingSound = name
	m.scheduledSkipLoggedForCurrentPlayback = false
	m.playbackWG.Add(1)
	settings := m.settings
	m.addPlaybackEventLocked("preview", "Sound preview accepted", attribution, name, "accepted", "")
	m.mu.Unlock()
	m.runVisualEffect(settings)
	go func() {
		defer m.playbackWG.Done()
		m.mu.Lock()
		m.addPlaybackEventLocked("preview", "Sound preview started", attribution, name, "started", "")
		m.mu.Unlock()
		err := invokePlayer(m.player, path, settings.VolumeProtection)
		m.mu.Lock()
		m.playing = false
		m.playingSound = ""
		if err != nil {
			m.addPlaybackEventLocked("error", "Audio preview failed: "+err.Error(), attribution, name, "failed", err.Error())
		} else {
			m.addPlaybackEventLocked("preview", "Sound preview completed", attribution, name, "completed", "")
		}
		m.mu.Unlock()
		m.notifyPlaybackDone()
	}()
	return nil
}

func inputTriggerEnabled(s config.Settings, kind, key string) bool {
	if !s.Enabled {
		return false
	}
	switch kind {
	case "keyboard":
		return s.KeyboardEnabled && (s.KeyboardKey == "" || strings.EqualFold(s.KeyboardKey, key))
	case "mouse":
		return s.MouseEnabled && (s.MouseButton == "" || strings.EqualFold(s.MouseButton, key))
	case "event":
		trigger, ok := s.EventTriggers[strings.TrimSpace(key)]
		return ok && trigger.Enabled
	default:
		return false
	}
}

func inputForegroundAllowed(s config.Settings, foregroundApp string) bool {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(foregroundApp)))
	if base == "" {
		return false
	}
	allowed := false
	for _, app := range s.AllowedApps {
		if strings.EqualFold(base, strings.TrimSpace(app)) {
			allowed = true
			break
		}
	}
	if !allowed {
		return false
	}
	for _, excluded := range s.ExcludedApps {
		if strings.EqualFold(base, strings.TrimSpace(excluded)) {
			return false
		}
	}
	return true
}

func (m *Manager) InputMatches(kind, key string) bool {
	return inputTriggerEnabled(m.Settings(), kind, key)
}

func (m *Manager) HandleInput(kind, key, foregroundApp string) {
	_ = m.playWithPolicy(PlaybackAttribution{Source: kind}, false, false, false, &inputTrigger{
		kind: kind, key: key, foregroundApp: foregroundApp,
	})
}

// HandleEventTrigger dispatches a configured OS/application event through
// the same locked playback policy used by keyboard and mouse input.
func (m *Manager) HandleEventTrigger(triggerID string) error {
	return m.playWithPolicy(PlaybackAttribution{Source: "system"}, false, false, false, &inputTrigger{
		kind: "event",
		key: strings.TrimSpace(triggerID),
	})
}

// HandleStartupTrigger distinguishes Windows Run launches from ordinary
// manual launches; each has its own independent opt-in setting.
func (m *Manager) HandleStartupTrigger(windowsStartupLaunch bool) error {
	triggerID := config.EventTriggerManualLaunch
	if windowsStartupLaunch { triggerID = config.EventTriggerWindowsStartup }
	return m.HandleEventTrigger(triggerID)
}

// wavDurationMilliseconds reads only the RIFF/WAVE chunk headers. It returns
// zero for unsupported, malformed or incomplete audio so callers can omit
// duration rather than show a misleading value. Audio payloads are skipped
// with seeks; loading a large sound is not necessary to display its duration.
func wavDurationMilliseconds(filename string) int64 {
	file, err := os.Open(filename)
	if err != nil {
		return 0
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || info.Size() < 12 {
		return 0
	}
	var header [12]byte
	if _, err := io.ReadFull(file, header[:]); err != nil ||
		string(header[0:4]) != "RIFF" || string(header[8:12]) != "WAVE" {
		return 0
	}

	var audioFormat uint16
	var blockAlign uint16
	var sampleRate uint32
	var byteRate uint32
	var dataSize uint64
	haveFormat := false
	haveData := false

	for {
		position, err := file.Seek(0, io.SeekCurrent)
		if err != nil {
			return 0
		}
		if position == info.Size() {
			break
		}
		if position > info.Size() || info.Size()-position < 8 {
			return 0
		}
		var chunkHeader [8]byte
		if _, err := io.ReadFull(file, chunkHeader[:]); err != nil {
			return 0
		}
		chunkSize := binary.LittleEndian.Uint32(chunkHeader[4:8])
		remaining, err := file.Seek(0, io.SeekCurrent)
		if err != nil {
			return 0
		}
		paddedSize := int64(chunkSize) + int64(chunkSize%2)
		if paddedSize > info.Size()-remaining {
			return 0
		}

		switch string(chunkHeader[0:4]) {
		case "fmt ":
			if chunkSize < 16 || chunkSize > 64<<10 {
				return 0
			}
			var format [16]byte
			if _, err := io.ReadFull(file, format[:]); err != nil {
				return 0
			}
			audioFormat = binary.LittleEndian.Uint16(format[0:2])
			blockAlign = binary.LittleEndian.Uint16(format[12:14])
			sampleRate = binary.LittleEndian.Uint32(format[4:8])
			byteRate = binary.LittleEndian.Uint32(format[8:12])
			haveFormat = true
			if _, err := file.Seek(int64(chunkSize)-16+int64(chunkSize%2), io.SeekCurrent); err != nil {
				return 0
			}
		case "data":
			dataSize = uint64(chunkSize)
			haveData = true
			if _, err := file.Seek(paddedSize, io.SeekCurrent); err != nil {
				return 0
			}
		default:
			if _, err := file.Seek(paddedSize, io.SeekCurrent); err != nil {
				return 0
			}
		}
	}

	if !haveFormat || !haveData || audioFormat != 1 ||
		blockAlign == 0 || sampleRate == 0 || byteRate == 0 || dataSize == 0 {
		return 0
	}
	if uint64(byteRate) != uint64(sampleRate)*uint64(blockAlign) ||
		dataSize%uint64(blockAlign) != 0 {
		return 0
	}
	return int64(dataSize * 1000 / uint64(byteRate))
}

func (m *Manager) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	m.trimPlayedLocked(now)
	sounds := make([]Sound, 0, 8)
	entries, _ := os.ReadDir(m.soundDir)
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".wav") {
			continue
		}
		info, err := entry.Info()
		if err == nil {
			sounds = append(sounds, Sound{
				Name: entry.Name(), Size: info.Size(),
				DurationMS: wavDurationMilliseconds(filepath.Join(m.soundDir, entry.Name())),
			})
		}
	}
	sort.Slice(sounds, func(i, j int) bool { return strings.ToLower(sounds[i].Name) < strings.ToLower(sounds[j].Name) })
	state := State{Version: m.version, Enabled: m.settings.Enabled, Playing: m.playing, TotalFarts: m.total,
		FartsThisHour: len(m.played), CurrentSound: m.settings.CurrentSound, Sounds: sounds,
		Events: append([]Event(nil), m.events...), Settings: cloneSettings(m.settings)}
	if !m.nextFart.IsZero() {
		state.NextFart = m.nextFart.Format(time.RFC3339)
	}
	if !m.lastPlayed.IsZero() {
		state.LastFart = m.lastPlayed.Format(time.RFC3339)
	}
	if !m.pauseUntil.IsZero() && now.Before(m.pauseUntil) {
		state.PauseUntil = m.pauseUntil.Format(time.RFC3339)
	}
	return state
}

func (m *Manager) SetCurrentSound(name string) error {
	if name == "" || filepath.Base(name) != name || strings.Contains(name, "..") || !strings.EqualFold(filepath.Ext(name), ".wav") {
		return errors.New("invalid sound filename")
	}
	m.settingsWriteMu.Lock()
	defer m.settingsWriteMu.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("FartClock is shutting down")
	}
	if _, err := os.Stat(filepath.Join(m.soundDir, name)); err != nil {
		return errors.New("sound does not exist")
	}
	next := m.settings
	next.CurrentSound = name
	if err := config.Save(m.settingsPath, next); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	m.settings = next
	m.addEventLocked("settings", "Current sound changed to "+name)
	select {
	case m.wake <- struct{}{}:
	default:
	}
	return nil
}

func (m *Manager) DeleteSound(name string) error {
	if name == "" || filepath.Base(name) != name || strings.Contains(name, "..") || !strings.EqualFold(filepath.Ext(name), ".wav") {
		return errors.New("invalid sound filename")
	}
	if strings.EqualFold(name, "default.wav") {
		return errors.New("the built-in fallback sound cannot be deleted")
	}
	// Serialize deletion with selection and playback reservation so a selected
	// or currently-playing preview cannot lose its file mid-operation.
	m.settingsWriteMu.Lock()
	defer m.settingsWriteMu.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("FartClock is shutting down")
	}
	if strings.EqualFold(m.settings.CurrentSound, name) {
		return errors.New("select another sound before deleting this one")
	}
	if strings.EqualFold(m.playingSound, name) {
		return errors.New("wait for this sound to finish before deleting it")
	}
	if err := os.Remove(filepath.Join(m.soundDir, name)); err != nil {
		return err
	}
	m.addEventLocked("sound", "Deleted sound: "+name)
	return nil
}

// RecordEvent adds a bounded activity entry from platform integrations.
func (m *Manager) RecordEvent(kind, msg string) {
	m.mu.Lock()
	if !m.closed {
		m.addEventLocked(kind, msg)
	}
	m.mu.Unlock()
}

// ClearEvents removes only the in-memory Activity history. It deliberately does
// not record its own action, persist the log or change playback counters/settings.
func (m *Manager) ClearEvents() {
	m.mu.Lock()
	if !m.closed {
		m.events = []Event{}
	}
	m.mu.Unlock()
}

func (m *Manager) addEvent(kind, msg string) { m.mu.Lock(); m.addEventLocked(kind, msg); m.mu.Unlock() }
func (m *Manager) addEventLocked(kind, msg string) {
	m.addStructuredEventLocked(Event{At: time.Now(), Kind: kind, Message: msg})
}

func (m *Manager) addStructuredEventLocked(event Event) {
	if event.At.IsZero() {
		event.At = time.Now()
	}
	m.events = append(m.events, event)
	if len(m.events) > 60 {
		m.events = append([]Event(nil), m.events[len(m.events)-60:]...)
	}
}
func (m *Manager) trimPlayedLocked(now time.Time) {
	cutoff := now.Add(-time.Hour)
	i := 0
	for i < len(m.played) && m.played[i].Before(cutoff) {
		i++
	}
	if i > 0 {
		m.played = append([]time.Time(nil), m.played[i:]...)
	}
}
func (m *Manager) isQuietLocked(now time.Time) bool {
	if !m.settings.QuietHoursEnabled {
		return false
	}
	start, e1 := time.Parse("15:04", m.settings.QuietStart)
	end, e2 := time.Parse("15:04", m.settings.QuietEnd)
	if e1 != nil || e2 != nil {
		return false
	}
	cur := now.Hour()*60 + now.Minute()
	a := start.Hour()*60 + start.Minute()
	b := end.Hour()*60 + end.Minute()
	if a == b {
		return false
	}
	if a < b {
		return cur >= a && cur < b
	}
	return cur >= a || cur < b
}

func (m *Manager) quietHoursEndLocked(now time.Time) time.Time {
	end, err := time.Parse("15:04", m.settings.QuietEnd)
	if err != nil {
		return now.Add(time.Minute)
	}
	endToday := time.Date(now.Year(), now.Month(), now.Day(), end.Hour(), end.Minute(), 0, 0, now.Location())
	if endToday.After(now) {
		return endToday
	}
	nextDay := now.AddDate(0, 0, 1)
	return time.Date(nextDay.Year(), nextDay.Month(), nextDay.Day(), end.Hour(), end.Minute(), 0, 0, now.Location())
}

func (m *Manager) scheduler() {
	defer close(m.stopped)
	var timer *time.Timer
	var interval time.Duration
	intervalSet := false

	stopTimer := func() {
		if timer == nil {
			return
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer = nil
	}

	for {
		now := time.Now()
		m.mu.Lock()
		scheduleEnabled := !m.closed && m.settings.HourlyEnabled && m.settings.Enabled
		playing := m.playing
		blockedUntil := time.Time{}
		if scheduleEnabled {
			if m.pauseUntil.After(now) {
				blockedUntil = m.pauseUntil
			} else if m.isQuietLocked(now) {
				blockedUntil = m.quietHoursEndLocked(now)
			}
		}
		if !scheduleEnabled {
			m.nextFart = time.Time{}
		} else {
			if !intervalSet {
				interval = m.nextIntervalLocked()
				intervalSet = true
			}
			switch {
			case !blockedUntil.IsZero():
				m.nextFart = blockedUntil.Add(interval)
			default:
				m.nextFart = now.Add(interval)
			}
		}
		m.mu.Unlock()

		if !scheduleEnabled {
			// A disabled schedule or master switch should not wake a 1 ms
			// timer thousands of times per second. Settings/enabling changes
			// signal wake and restart scheduling.
			stopTimer()
			intervalSet = false
			select {
			case <-m.wake:
				continue
			case <-m.stop:
				return
			}
		}

		if playing {
			// A due tick during playback is skipped. Wait for the audio worker
			// rather than repeatedly waking at the configured interval.
			stopTimer()
			intervalSet = false
			select {
			case <-m.playbackDone:
				continue
			case <-m.wake:
				continue
			case <-m.stop:
				return
			}
		}

		if !blockedUntil.IsZero() {
			// Wait until pause/quiet-hours ends, or until settings change.
			// The configured schedule interval starts after the override ends.
			stopTimer()
			wait := time.Until(blockedUntil)
			if wait < time.Millisecond {
				wait = time.Millisecond
			}
			timer = time.NewTimer(wait)
			select {
			case <-timer.C:
				timer = nil
				continue
			case <-m.wake:
				stopTimer()
				intervalSet = false
				continue
			case <-m.stop:
				stopTimer()
				return
			}
		}

		if timer == nil {
			timer = time.NewTimer(interval)
		} else {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(interval)
		}
		select {
		case <-timer.C:
			timer = nil
			intervalSet = false
			// Eligibility and playback reservation share the same mutex, so
			// a concurrent manual request cannot create overlapping audio.
			_ = m.playScheduled()
		case <-m.wake:
			intervalSet = false
			continue
		case <-m.stop:
			stopTimer()
			return
		}
	}
}

func (m *Manager) notifyPlaybackDone() {
	select {
	case m.playbackDone <- struct{}{}:
	default:
	}
}

func (m *Manager) nextIntervalLocked() time.Duration {
	milliseconds := m.settings.IntervalMilliseconds
	if m.settings.RandomInterval {
		lo, hi := m.settings.IntervalMinMilliseconds, m.settings.IntervalMaxMilliseconds
		// The settings validation boundary should make malformed ranges
		// unreachable, but keep the scheduler safe if an invalid in-memory
		// snapshot is ever supplied by a future caller or migration.
		if lo < 1 || hi < lo || hi > config.MaxIntervalMilliseconds {
			milliseconds = 0
		} else {
			milliseconds = lo
			if hi > lo {
				milliseconds += rand.Int64N(hi - lo + 1)
			}
		}
	}
	// Keep a defensive one-minute fallback for malformed in-memory state.
	if milliseconds < 1 || milliseconds > config.MaxIntervalMilliseconds {
		milliseconds = 60_000
	}
	return time.Duration(milliseconds) * time.Millisecond
}
