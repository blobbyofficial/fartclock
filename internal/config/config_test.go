package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultsValidateAndRoundTrip(t *testing.T) {
	s := Defaults()
	if err := s.Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.HTTPPort != DefaultHTTPPort || !got.Enabled || !got.HourlyEnabled {
		t.Fatalf("unexpected settings: %+v", got)
	}
}

func TestApplyBuildUpdateChannelDefault(t *testing.T) {
	tests := []struct {
		name             string
		initial          string
		explicit         bool
		previewBuild     bool
		want             string
		wantExplicit     bool
		wantChanged      bool
	}{
		{"fresh alpha install follows preview feed", "stable", false, true, "preview", false, true},
		{"fresh stable install follows stable feed", "stable", false, false, "stable", false, false},
		{"legacy implicit stable migrates on alpha", "stable", false, true, "preview", false, true},
		{"legacy preview choice remains selected", "preview", false, true, "preview", true, true},
		{"explicit stable choice is preserved on alpha", "stable", true, true, "stable", true, false},
		{"explicit preview choice is preserved on stable", "preview", true, false, "preview", true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := Defaults()
			settings.UpdateChannel = tt.initial
			settings.UpdateChannelExplicit = tt.explicit
			changed := settings.ApplyBuildUpdateChannelDefault(tt.previewBuild)
			if settings.UpdateChannel != tt.want {
				t.Fatalf("channel=%q, want %q", settings.UpdateChannel, tt.want)
			}
			if settings.UpdateChannelExplicit != tt.wantExplicit {
				t.Fatalf("explicit=%v, want %v", settings.UpdateChannelExplicit, tt.wantExplicit)
			}
			if changed != tt.wantChanged {
				t.Fatalf("changed=%v, want %v", changed, tt.wantChanged)
			}
		})
	}
}

func TestRejectsPathTraversalSound(t *testing.T) {
	s := Defaults()
	s.CurrentSound = "..\\startup.exe"
	if err := s.Validate(); err == nil {
		t.Fatal("expected unsafe sound name to be rejected")
	}
}

func TestSaveReplacesExistingSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s := Defaults()
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	s.CooldownSeconds = 45
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.CooldownSeconds != 45 {
		t.Fatalf("got cooldown %d, want 45", got.CooldownSeconds)
	}
}

func TestLoadRecoversBackupAfterInterruptedReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	backup := path + ".bak"
	settings := Defaults()
	settings.CooldownSeconds = 77
	if err := Save(backup, settings); err != nil {
		t.Fatal(err)
	}
	got, recovered, err := LoadWithRecovery(path)
	if err != nil {
		t.Fatal(err)
	}
	if !recovered {
		t.Fatal("loading the backup did not report settings recovery")
	}
	if got.CooldownSeconds != 77 {
		t.Fatalf("recovered cooldown=%d want 77", got.CooldownSeconds)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("backup was not restored to primary path: %v", err)
	}
}

func TestLoadRecoversBackupWhenPrimaryIsCorrupt(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	settings := Defaults()
	settings.CooldownSeconds = 91
	if err := Save(path+".bak", settings); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, recovered, err := LoadWithRecovery(path)
	if err != nil {
		t.Fatal(err)
	}
	if !recovered {
		t.Fatal("loading the backup did not report settings recovery")
	}
	if got.CooldownSeconds != 91 {
		t.Fatalf("recovered cooldown=%d want 91", got.CooldownSeconds)
	}
	corrupt, err := os.ReadFile(path + ".corrupt")
	if err != nil {
		t.Fatalf("original corrupt settings were not preserved for inspection: %v", err)
	}
	if string(corrupt) != "{broken" {
		t.Fatalf("preserved corrupt settings = %q, want original malformed contents", corrupt)
	}
}


func TestLoadRecoversBackupWhenPrimarySettingsExceedSizeLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	backupSettings := Defaults()
	backupSettings.CooldownSeconds = 83
	if err := Save(path+".bak", backupSettings); err != nil {
		t.Fatal(err)
	}
	oversized := make([]byte, maxSettingsBytes+1)
	for i := range oversized {
		oversized[i] = 'x'
	}
	if err := os.WriteFile(path, oversized, 0o600); err != nil {
		t.Fatal(err)
	}
	got, recovered, err := LoadWithRecovery(path)
	if err != nil {
		t.Fatal(err)
	}
	if !recovered {
		t.Fatal("oversized primary settings did not report recovery")
	}
	if got.CooldownSeconds != backupSettings.CooldownSeconds {
		t.Fatalf("recovered cooldown=%d, want %d", got.CooldownSeconds, backupSettings.CooldownSeconds)
	}
	info, err := os.Stat(path + ".corrupt")
	if err != nil {
		t.Fatalf("oversized settings were not preserved: %v", err)
	}
	if info.Size() != int64(len(oversized)) {
		t.Fatalf("preserved oversized file size=%d, want %d", info.Size(), len(oversized))
	}
}

func TestKeyboardTriggerOnlyAllowsSafeFunctionKeys(t *testing.T) {
	for _, key := range []string{"F1", "F8", "F11", "F13", "F24"} {
		if !validKeyboardKey(key) {
			t.Errorf("expected %s to be allowed", key)
		}
	}
	for _, key := range []string{"A", "SPACE", "ENTER", "F12", "F25", "F0"} {
		if validKeyboardKey(key) {
			t.Errorf("expected %s to be rejected", key)
		}
	}
}

func TestLegacyKeyboardSettingMigratesWithoutLosingOtherSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	data := []byte(`{"enabled":true,"keyboardEnabled":true,"keyboardKey":"A","cooldownSeconds":77}`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.KeyboardEnabled || got.KeyboardKey != "F8" {
		t.Fatalf("unsafe legacy hotkey was not safely disabled: enabled=%v key=%q", got.KeyboardEnabled, got.KeyboardKey)
	}
	if got.CooldownSeconds != 77 || !got.Enabled {
		t.Fatalf("migration discarded unrelated settings: %+v", got)
	}
}

func TestUpdateModeValues(t *testing.T) {
	for _, mode := range []string{"manual", "startup", "auto"} {
		s := Defaults()
		s.UpdateMode = mode
		if err := s.Validate(); err != nil {
			t.Errorf("update mode %q should be valid: %v", mode, err)
		}
	}
	s := Defaults()
	s.UpdateMode = "silent"
	if err := s.Validate(); err == nil {
		t.Fatal("unsupported update mode should be rejected")
	}
}

func TestIntervalRangeSupportsMillisecondsAndMaximumTimerDuration(t *testing.T) {
	s := Defaults()
	s.IntervalMilliseconds = 1
	s.IntervalMinMilliseconds = 1
	s.IntervalMaxMilliseconds = 1
	if err := s.Validate(); err != nil {
		t.Fatalf("one-millisecond interval should be valid: %v", err)
	}

	s.IntervalMilliseconds = MaxIntervalMilliseconds
	s.IntervalMinMilliseconds = MaxIntervalMilliseconds
	s.IntervalMaxMilliseconds = MaxIntervalMilliseconds
	if err := s.Validate(); err != nil {
		t.Fatalf("maximum supported timer interval should be valid: %v", err)
	}

	s.IntervalMilliseconds = 0
	if err := s.Validate(); err == nil {
		t.Fatal("zero-millisecond interval should be rejected")
	}
	s.IntervalMilliseconds = MaxIntervalMilliseconds + 1
	if err := s.Validate(); err == nil {
		t.Fatal("interval beyond time.Duration capacity should be rejected")
	}
}

func TestLegacyMinuteIntervalsMigrateToMilliseconds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	data := []byte(`{"intervalMinutes":60,"intervalMinMinutes":2,"intervalMaxMinutes":90}`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.IntervalMilliseconds != 3_600_000 ||
		got.IntervalMinMilliseconds != 120_000 ||
		got.IntervalMaxMilliseconds != 5_400_000 {
		t.Fatalf("legacy durations were not migrated correctly: %+v", got)
	}
	if got.IntervalMinutes != 0 || got.IntervalMinMinutes != 0 || got.IntervalMaxMinutes != 0 {
		t.Fatalf("legacy fields should be cleared after migration: %+v", got)
	}
}


func TestIntervalValidationCoversDocumentedDurationBoundaries(t *testing.T) {
	tests := []struct {
		name string
		ms   int64
		ok   bool
	}{
		{name: "minimum", ms: 1, ok: true},
		{name: "one second", ms: 1_000, ok: true},
		{name: "one minute", ms: 60_000, ok: true},
		{name: "one day", ms: 24 * 60 * 60 * 1_000, ok: true},
		{name: "one year", ms: 365 * 24 * 60 * 60 * 1_000, ok: true},
		{name: "maximum duration", ms: MaxIntervalMilliseconds, ok: true},
		{name: "zero", ms: 0, ok: false},
		{name: "above maximum", ms: MaxIntervalMilliseconds + 1, ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Defaults()
			s.IntervalMilliseconds = tt.ms
			s.IntervalMinMilliseconds = tt.ms
			s.IntervalMaxMilliseconds = tt.ms
			err := s.Validate()
			if tt.ok && err != nil {
				t.Fatalf("interval %dms should validate: %v", tt.ms, err)
			}
			if !tt.ok && err == nil {
				t.Fatalf("interval %dms should be rejected", tt.ms)
			}
		})
	}
}

func TestRandomIntervalValidationRejectsInvalidBounds(t *testing.T) {
	tests := []struct {
		name string
		min  int64
		max  int64
	}{
		{name: "zero minimum", min: 0, max: 1},
		{name: "reversed", min: 2, max: 1},
		{name: "maximum above duration", min: 1, max: MaxIntervalMilliseconds + 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Defaults()
			s.RandomInterval = true
			s.IntervalMinMilliseconds = tt.min
			s.IntervalMaxMilliseconds = tt.max
			if err := s.Validate(); err == nil {
				t.Fatalf("invalid random interval [%d,%d]ms was accepted", tt.min, tt.max)
			}
		})
	}
}


func TestLoadWithRecoveryDoesNotReportRecoveryOnFirstRun(t *testing.T) {
	got, recovered, err := LoadWithRecovery(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if recovered {
		t.Fatal("first-run defaults should not be reported as backup recovery")
	}
	if err := got.Validate(); err != nil {
		t.Fatalf("first-run defaults are invalid: %v", err)
	}
}


func TestLoadWithRecoveryPreservesCorruptSettingsWhenNoBackupExists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	original := []byte("{broken settings")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, recovered, err := LoadWithRecovery(path); err == nil {
		t.Fatal("malformed settings without a backup should return an error")
	} else if recovered {
		t.Fatal("malformed settings without a backup should not report successful backup recovery")
	}
	preserved, err := os.ReadFile(path + ".corrupt")
	if err != nil {
		t.Fatalf("corrupt settings were not preserved: %v", err)
	}
	if string(preserved) != string(original) {
		t.Fatalf("preserved contents = %q, want %q", preserved, original)
	}

	// The caller can now safely create a fresh primary file without deleting
	// the original diagnostic copy.
	if err := Save(path, Defaults()); err != nil {
		t.Fatalf("save fresh settings after preserving corrupt file: %v", err)
	}
	if _, err := Load(path); err != nil {
		t.Fatalf("fresh settings file is not loadable: %v", err)
	}
	if preserved, err := os.ReadFile(path + ".corrupt"); err != nil || string(preserved) != string(original) {
		t.Fatalf("corrupt diagnostic copy changed after saving defaults: %q, %v", preserved, err)
	}
}

func TestPreserveCorruptSettingsDoesNotOverwriteExistingDiagnosticCopy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte("new corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".corrupt", []byte("older corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}

	preservedPath, err := preserveCorruptSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if preservedPath != path+".corrupt.1" {
		t.Fatalf("preserved path = %q, want %q", preservedPath, path+".corrupt.1")
	}
	newCopy, err := os.ReadFile(preservedPath)
	if err != nil || string(newCopy) != "new corrupt" {
		t.Fatalf("new diagnostic copy = %q, %v", newCopy, err)
	}
	oldCopy, err := os.ReadFile(path + ".corrupt")
	if err != nil || string(oldCopy) != "older corrupt" {
		t.Fatalf("existing diagnostic copy was overwritten: %q, %v", oldCopy, err)
	}
}


func TestSaveTempWriteFailureDoesNotReplaceExistingSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	original := Defaults()
	original.CooldownSeconds = 47
	if err := Save(path, original); err != nil {
		t.Fatal(err)
	}

	// A directory at the temporary-file path forces the next write to fail
	// before replaceFile is allowed to touch the existing primary settings.
	if err := os.Mkdir(path+".tmp", 0o700); err != nil {
		t.Fatal(err)
	}
	updated := original
	updated.CooldownSeconds = 99
	if err := Save(path, updated); err == nil {
		t.Fatal("Save unexpectedly succeeded with a directory blocking the temporary file")
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("existing settings became unreadable after failed save: %v", err)
	}
	if got.CooldownSeconds != original.CooldownSeconds {
		t.Fatalf("existing cooldown changed to %d after failed save; want %d", got.CooldownSeconds, original.CooldownSeconds)
	}
}


func TestLoadWithRecoveryPreservesPrimaryAndBackupWhenBothAreCorrupt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	primary := []byte("{primary is broken")
	backup := []byte("{backup is broken")
	if err := os.WriteFile(path, primary, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".bak", backup, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, recovered, err := LoadWithRecovery(path); err == nil {
		t.Fatal("corrupt primary and backup should not be reported as successfully recovered")
	} else if recovered {
		t.Fatal("corrupt backup should not be reported as a successful recovery")
	}
	gotPrimary, err := os.ReadFile(path + ".corrupt")
	if err != nil || string(gotPrimary) != string(primary) {
		t.Fatalf("primary diagnostic copy = %q, %v; want %q", gotPrimary, err, primary)
	}
	gotBackup, err := os.ReadFile(path + ".bak")
	if err != nil || string(gotBackup) != string(backup) {
		t.Fatalf("backup diagnostic copy = %q, %v; want %q", gotBackup, err, backup)
	}
}


func TestEventTriggerDefaultsAreTypedAndDisabled(t *testing.T) {
	settings := Defaults()
	if len(settings.EventTriggers) != 12 {
		t.Fatalf("default trigger catalog has %d entries, want exactly 12", len(settings.EventTriggers))
	}
	if settings.KeyboardEnabled || settings.MouseEnabled {
		t.Fatalf("legacy keyboard/mouse switches must also default disabled: keyboard=%v mouse=%v",
			settings.KeyboardEnabled, settings.MouseEnabled)
	}
	for _, id := range []string{
		EventTriggerKeyboard, EventTriggerMouse, EventTriggerWindowsStartup,
		EventTriggerManualLaunch, EventTriggerUserSignIn, EventTriggerSessionUnlock,
		EventTriggerSessionLock, EventTriggerSessionEnding, EventTriggerIdle,
		EventTriggerActivityResumed, EventTriggerApplicationStart, EventTriggerApplicationExit,
	} {
		trigger, ok := settings.EventTriggers[id]
		if !ok { t.Errorf("default event trigger %q was not registered", id); continue }
		if trigger.Enabled || trigger.Sound != "" || trigger.CooldownSeconds != 0 {
			t.Errorf("event trigger %q should be disabled and inherit sound by default: %#v", id, trigger)
		}
	}
}

func TestLegacyStartupTriggerSettingsMigrateToTypedEventTriggers(t *testing.T) {
	settings := Defaults()
	settings.StartupTriggerEnabled = true
	settings.StartupTriggerOnManualLaunch = true
	settings.MigrateEventTriggers()
	if !settings.EventTriggers[EventTriggerWindowsStartup].Enabled ||
		!settings.EventTriggers[EventTriggerManualLaunch].Enabled {
		t.Fatalf("legacy startup flags were not migrated: %#v", settings.EventTriggers)
	}
	if settings.StartupTriggerEnabled || settings.StartupTriggerOnManualLaunch {
		t.Fatal("legacy fields were not cleared after migration")
	}
}

func TestMigrateEventTriggersInitializesApplicationLists(t *testing.T) {
	settings := Defaults()
	settings.ApplicationTriggerApps = nil
	settings.ApplicationTriggerExcludedApps = nil

	settings.MigrateEventTriggers()

	if settings.ApplicationTriggerApps == nil {
		t.Fatal("application trigger allow-list should be an empty slice after migration")
	}
	if settings.ApplicationTriggerExcludedApps == nil {
		t.Fatal("application trigger exclusion list should be an empty slice after migration")
	}
}

func TestEventTriggerValidationRejectsUnknownIDsAndUnsafeSound(t *testing.T) {
	for _, mutate := range []func(*Settings){
		func(s *Settings) { s.EventTriggers["surprise"] = EventTriggerSettings{Enabled:true} },
		func(s *Settings) { v:=s.EventTriggers[EventTriggerWindowsStartup]; v.Sound="../outside.wav"; s.EventTriggers[EventTriggerWindowsStartup]=v },
		func(s *Settings) { v:=s.EventTriggers[EventTriggerWindowsStartup]; v.CooldownSeconds=3601; s.EventTriggers[EventTriggerWindowsStartup]=v },
	} {
		settings := Defaults()
		mutate(&settings)
		if err := settings.Validate(); err == nil { t.Fatalf("invalid event trigger settings were accepted: %#v", settings.EventTriggers) }
	}
}


func TestIdleEventTriggerUsesSafeDefaultThreshold(t *testing.T) {
	settings := Defaults()
	idle := settings.EventTriggers[EventTriggerIdle]
	if idle.ThresholdSeconds != 300 || idle.Enabled {
		t.Fatalf("idle trigger default=%#v, want disabled with a 300-second threshold", idle)
	}
	settings.MigrateEventTriggers()
	if settings.EventTriggers[EventTriggerIdle].ThresholdSeconds != 300 {
		t.Fatal("event trigger migration did not restore the default idle threshold")
	}
}

func TestIdleEventTriggerRejectsUnsafeThresholds(t *testing.T) {
	for _, threshold := range []int{0,29,86401} {
		settings:=Defaults()
		idle:=settings.EventTriggers[EventTriggerIdle]
		idle.ThresholdSeconds=threshold
		settings.EventTriggers[EventTriggerIdle]=idle
		if err:=settings.Validate();err==nil {
			t.Errorf("idle threshold %d was accepted",threshold)
		}
	}
}


func TestApplicationTriggerNameValidation(t *testing.T) {
	settings:=Defaults()
	settings.ApplicationTriggerApps=[]string{"notepad.exe"}
	settings.ApplicationTriggerExcludedApps=[]string{"obs64.exe"}
	if err:=settings.Validate();err!=nil { t.Fatalf("valid executable lists rejected: %v",err) }
	for _, name := range []string{"", "C:\\Windows\\notepad.exe", "../app.exe", "notepad.txt", "notepad.exe "} {
		settings:=Defaults()
		settings.ApplicationTriggerApps=[]string{name}
		if err:=settings.Validate();err==nil { t.Errorf("unsafe executable name %q was accepted",name) }
	}
	settings=Defaults()
	settings.ApplicationTriggerApps=make([]string,65)
	for i:=range settings.ApplicationTriggerApps { settings.ApplicationTriggerApps[i]="app.exe" }
	if err:=settings.Validate();err==nil { t.Fatal("more than 64 monitored app names was accepted") }
}


func TestOnboardingCompletionDefaultsFalseAndPersists(t *testing.T) {
	settings := Defaults()
	if settings.OnboardingCompleted {
		t.Fatal("first-run onboarding should be shown by default")
	}
	settings.OnboardingCompleted = true
	encoded, err := json.Marshal(settings)
	if err != nil { t.Fatal(err) }
	var restored Settings
	if err := json.Unmarshal(encoded, &restored); err != nil { t.Fatal(err) }
	if !restored.OnboardingCompleted { t.Fatal("onboarding completion did not persist") }
}


// TestMigratePartialEventTriggerMapPreservesOptInsAndDefaultsMissingOff
// protects upgrades from settings files written before newer triggers existed.
func TestMigratePartialEventTriggerMapPreservesOptInsAndDefaultsMissingOff(t *testing.T) {
	settings := Defaults()
	settings.EventTriggers = map[string]EventTriggerSettings{
		EventTriggerUserSignIn: {
			Enabled: true, Sound: "sign-in.wav", CooldownSeconds: 90,
		},
	}
	settings.MigrateEventTriggers()

	if len(settings.EventTriggers) != 12 {
		t.Fatalf("migration produced %d event trigger entries, want all 12 known IDs", len(settings.EventTriggers))
	}
	for _, id := range []string{
		EventTriggerKeyboard, EventTriggerMouse, EventTriggerWindowsStartup,
		EventTriggerManualLaunch, EventTriggerUserSignIn, EventTriggerSessionUnlock,
		EventTriggerSessionLock, EventTriggerSessionEnding, EventTriggerIdle,
		EventTriggerActivityResumed, EventTriggerApplicationStart, EventTriggerApplicationExit,
	} {
		trigger, ok := settings.EventTriggers[id]
		if !ok {
			t.Errorf("migration omitted supported trigger %q", id)
			continue
		}
		wantEnabled := id == EventTriggerUserSignIn
		if trigger.Enabled != wantEnabled {
			t.Errorf("trigger %q enabled=%v, want %v after partial migration", id, trigger.Enabled, wantEnabled)
		}
	}
	preserved := settings.EventTriggers[EventTriggerUserSignIn]
	if preserved.Sound != "sign-in.wav" || preserved.CooldownSeconds != 90 {
		t.Fatalf("migration overwrote an existing user's trigger overrides: %#v", preserved)
	}
	if idle := settings.EventTriggers[EventTriggerIdle]; idle.ThresholdSeconds != 300 {
		t.Fatalf("migration idle threshold=%d, want safe default 300", idle.ThresholdSeconds)
	}
	if err := settings.Validate(); err != nil {
		t.Fatalf("migrated partial trigger map is invalid: %v", err)
	}
}

// TestLoadPartialEventTriggerMapMigratesNewDefaultsSafely exercises the
// serialized settings-file path, not just the in-memory migration helper.
func TestLoadPartialEventTriggerMapMigratesNewDefaultsSafely(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	data := []byte(`{"eventTriggers":{"userSignIn":{"enabled":true,"sound":"sign-in.wav","cooldownSeconds":45}}}`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	settings, err := Load(path)
	if err != nil {
		t.Fatalf("load partial older settings file: %v", err)
	}
	if len(settings.EventTriggers) != 12 {
		t.Fatalf("loaded trigger catalog has %d entries, want 12", len(settings.EventTriggers))
	}
	if !settings.EventTriggers[EventTriggerUserSignIn].Enabled {
		t.Fatal("loading a partial settings file discarded its explicit user-sign-in opt-in")
	}
	for id, trigger := range settings.EventTriggers {
		if id != EventTriggerUserSignIn && trigger.Enabled {
			t.Errorf("new trigger %q was accidentally enabled while migrating an older file", id)
		}
	}
	if settings.EventTriggers[EventTriggerIdle].ThresholdSeconds != 300 {
		t.Fatal("loaded partial settings file did not receive the safe idle threshold")
	}
}

// TestMigrateEventTriggersMirrorsLegacyKeyboardMouseEnablement ensures the
// typed trigger summary agrees with the dedicated legacy UI switches that
// remain authoritative for keyboard/mouse configuration compatibility.
func TestMigrateEventTriggersMirrorsLegacyKeyboardMouseEnablement(t *testing.T) {
	settings := Defaults()
	settings.KeyboardEnabled = true
	settings.MouseEnabled = true
	settings.MigrateEventTriggers()
	if !settings.EventTriggers[EventTriggerKeyboard].Enabled ||
		!settings.EventTriggers[EventTriggerMouse].Enabled {
		t.Fatalf("typed keyboard/mouse state did not mirror legacy opt-ins: %#v", settings.EventTriggers)
	}

	settings.KeyboardEnabled = false
	settings.MouseEnabled = false
	settings.MigrateEventTriggers()
	if settings.EventTriggers[EventTriggerKeyboard].Enabled ||
		settings.EventTriggers[EventTriggerMouse].Enabled {
		t.Fatalf("disabling legacy keyboard/mouse switches left typed state enabled: %#v", settings.EventTriggers)
	}
}


// TestEveryTypedTriggerAcceptsValidIndependentOverrides validates the
// complete twelve-trigger catalog with a safe per-trigger sound and maximum
// documented cooldown, including the idle-only threshold field.
func TestEveryTypedTriggerAcceptsValidIndependentOverrides(t *testing.T) {
	settings := Defaults()
	settings.KeyboardEnabled = true
	settings.MouseEnabled = true
	for id, trigger := range settings.EventTriggers {
		trigger.Enabled = true
		trigger.Sound = "custom.wav"
		trigger.CooldownSeconds = 3600
		trigger.ThresholdSeconds = 0
		if id == EventTriggerIdle {
			trigger.ThresholdSeconds = 86400
		}
		settings.EventTriggers[id] = trigger
	}
	settings.MigrateEventTriggers()
	if err := settings.Validate(); err != nil {
		t.Fatalf("valid overrides for the complete typed trigger catalog were rejected: %v", err)
	}
	if len(settings.EventTriggers) != 12 {
		t.Fatalf("validated trigger catalog has %d entries, want 12", len(settings.EventTriggers))
	}
}

// TestEveryTypedTriggerRejectsUnsafeOverrideValues verifies the same
// validation rules are enforced for keyboard, mouse and each OS/application
// event, not only for the startup trigger.
func TestEveryTypedTriggerRejectsUnsafeOverrideValues(t *testing.T) {
	ids := []string{
		EventTriggerKeyboard, EventTriggerMouse, EventTriggerWindowsStartup,
		EventTriggerManualLaunch, EventTriggerUserSignIn, EventTriggerSessionUnlock,
		EventTriggerSessionLock, EventTriggerSessionEnding, EventTriggerIdle,
		EventTriggerActivityResumed, EventTriggerApplicationStart, EventTriggerApplicationExit,
	}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			tests := []struct {
				name string
				edit func(*EventTriggerSettings)
			}{
				{name: "negative cooldown", edit: func(trigger *EventTriggerSettings) { trigger.CooldownSeconds = -1 }},
				{name: "excessive cooldown", edit: func(trigger *EventTriggerSettings) { trigger.CooldownSeconds = 3601 }},
				{name: "path traversal sound", edit: func(trigger *EventTriggerSettings) { trigger.Sound = "../outside.wav" }},
				{name: "drive path sound", edit: func(trigger *EventTriggerSettings) { trigger.Sound = "C:\\outside.wav" }},
			}
			if id == EventTriggerIdle {
				tests = append(tests,
					struct {
						name string
						edit func(*EventTriggerSettings)
					}{name: "idle threshold too small", edit: func(trigger *EventTriggerSettings) { trigger.ThresholdSeconds = 29 }},
					struct {
						name string
						edit func(*EventTriggerSettings)
					}{name: "idle threshold too large", edit: func(trigger *EventTriggerSettings) { trigger.ThresholdSeconds = 86401 }},
				)
			} else {
				tests = append(tests,
					struct {
						name string
						edit func(*EventTriggerSettings)
					}{name: "threshold not supported", edit: func(trigger *EventTriggerSettings) { trigger.ThresholdSeconds = 300 }},
				)
			}
			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					settings := Defaults()
					trigger := settings.EventTriggers[id]
					test.edit(&trigger)
					settings.EventTriggers[id] = trigger
					if err := settings.Validate(); err == nil {
						t.Fatalf("unsafe %q override was accepted for trigger %q", test.name, id)
					}
				})
			}
		})
	}
}

func TestLegacyStartupMigrationPreservesExistingTriggerOverrides(t *testing.T) {
	settings := Defaults()
	settings.EventTriggers[EventTriggerWindowsStartup] = EventTriggerSettings{
		Sound: "boot.wav", CooldownSeconds: 45,
	}
	settings.EventTriggers[EventTriggerManualLaunch] = EventTriggerSettings{
		Sound: "manual.wav", CooldownSeconds: 90,
	}
	settings.StartupTriggerEnabled = true
	settings.StartupTriggerOnManualLaunch = true
	settings.MigrateEventTriggers()

	boot := settings.EventTriggers[EventTriggerWindowsStartup]
	manual := settings.EventTriggers[EventTriggerManualLaunch]
	if !boot.Enabled || boot.Sound != "boot.wav" || boot.CooldownSeconds != 45 {
		t.Fatalf("Windows startup legacy migration lost its existing override: %#v", boot)
	}
	if !manual.Enabled || manual.Sound != "manual.wav" || manual.CooldownSeconds != 90 {
		t.Fatalf("manual-launch legacy migration lost its existing override: %#v", manual)
	}
	if settings.StartupTriggerEnabled || settings.StartupTriggerOnManualLaunch {
		t.Fatal("legacy startup fields were not cleared after migration")
	}
}
