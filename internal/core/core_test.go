package core

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
)

func TestMasterDisableBlocksPlaybackButManagerRemainsAlive(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	sounds := filepath.Join(dir, "sounds")
	_ = os.MkdirAll(sounds, 0o700)
	_ = os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600)
	s := config.Defaults()
	s.Enabled = false
	m, err := New(settingsPath, sounds, "test", s, func(string, bool) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.Play("test"); err == nil {
		t.Fatal("expected disabled playback")
	}
	if m.State().Enabled {
		t.Fatal("expected master switch to remain disabled")
	}
	if err := m.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
}

func TestCooldownPreventsBurst(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	_ = os.MkdirAll(sounds, 0o700)
	_ = os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600)
	s := config.Defaults()
	s.CooldownSeconds = 300
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", s, func(string, bool) error { time.Sleep(5 * time.Millisecond); return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.Play("one"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		state := m.State()
		if !state.Playing && state.TotalFarts == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("first playback did not complete before cooldown assertion")
		}
		time.Sleep(time.Millisecond)
	}
	if err := m.Play("two"); err == nil || err.Error() != "playback cooldown is active" {
		t.Fatalf("second playback error = %v, want playback cooldown rejection", err)
	}
}

func TestInputScopeRequiresAllowedForegroundApplication(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	_ = os.MkdirAll(sounds, 0o700)
	_ = os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600)
	s := config.Defaults()
	s.KeyboardEnabled = true
	s.KeyboardKey = "F8"
	s.TriggerScope = "foreground"
	s.AllowedApps = []string{"chrome.exe"}
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", s, func(string, bool) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if !m.InputMatches("keyboard", "F8") {
		t.Fatal("expected configured key to match")
	}
	m.HandleInput("keyboard", "F8", "notepad.exe")
	if m.State().TotalFarts != 0 {
		t.Fatal("non-allowed foreground app triggered playback")
	}
	m.HandleInput("keyboard", "F8", "chrome.exe")
	deadline := time.Now().Add(time.Second)
	for m.State().TotalFarts != 1 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if m.State().TotalFarts != 1 {
		t.Fatal("allowed foreground app did not trigger successful playback")
	}
}


func TestFailedPlaybackDoesNotConsumeCountersOrCooldown(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
		calls.Add(1)
		return errors.New("simulated audio failure")
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	for attempt := 0; attempt < 2; attempt++ {
		if err := m.Play("failure test"); err != nil {
			t.Fatalf("attempt %d was blocked before the player ran: %v", attempt+1, err)
		}
		deadline := time.Now().Add(time.Second)
		for m.State().Playing && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if m.State().Playing {
			t.Fatal("failed playback did not finish")
		}
	}
	state := m.State()
	if state.TotalFarts != 0 || state.FartsThisHour != 0 {
		t.Fatalf("failed playback consumed counters: total=%d hourly=%d", state.TotalFarts, state.FartsThisHour)
	}
	if calls.Load() != 2 {
		t.Fatalf("player called %d times, wanted 2 attempts", calls.Load())
	}
}

func TestPreviewDoesNotConsumeScheduleQuota(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	played := make(chan string, 1)
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(path string, _ bool) error { played <- path; return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.PreviewSound("default.wav"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-played:
	case <-time.After(time.Second):
		t.Fatal("preview player was not called")
	}
	done := make(chan struct{})
	go func() {
		m.playbackWG.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("preview worker did not finish after the backend panic")
	}
	state := m.State()
	if state.TotalFarts != 0 || state.FartsThisHour != 0 {
		t.Fatalf("preview consumed schedule quota: total=%d hour=%d", state.TotalFarts, state.FartsThisHour)
	}
	if err := m.PreviewSound("../outside.wav"); err == nil {
		t.Fatal("expected unsafe filename to be rejected")
	}
}

func TestPreviewRejectsNonWAVFiles(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"default.wav": []byte("default"),
		"notes.txt":   []byte("not audio"),
	} {
		if err := os.WriteFile(filepath.Join(sounds, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var playerCalls atomic.Int32
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
		playerCalls.Add(1)
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	if err := m.PreviewSound("notes.txt"); err == nil {
		t.Fatal("preview accepted a non-WAV sound-library file")
	}
	if got := playerCalls.Load(); got != 0 {
		t.Fatalf("player called %d times for a non-WAV file, want 0", got)
	}
}

func TestPreviewRespectsDisabledState(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := config.Defaults()
	s.Enabled = false
	called := false
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", s, func(string, bool) error { called = true; return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.PreviewSound("default.wav"); err == nil {
		t.Fatal("preview should respect the disabled state")
	}
	if called {
		t.Fatal("player called while disabled")
	}
}

func TestCloseWaitsForAudioRestorationWorker(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	finish := make(chan struct{})
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
		close(started)
		<-finish
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Play("shutdown test"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("player did not start")
	}
	closed := make(chan struct{})
	go func() { m.Close(); close(closed) }()
	select {
	case <-closed:
		t.Fatal("Close returned before the audio worker completed")
	case <-time.After(25 * time.Millisecond):
	}
	close(finish)
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Close did not finish after audio worker completed")
	}
	if err := m.Play("after close"); err == nil {
		t.Fatal("new playback was accepted after Close")
	}
}

func TestSoundCannotBeDeletedWhileSelectedOrPreviewing(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"default.wav", "custom.wav"} {
		if err := os.WriteFile(filepath.Join(sounds, name), []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	started := make(chan struct{})
	finish := make(chan struct{})
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
		select {
		case <-started:
		default:
			close(started)
		}
		<-finish
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	if err := m.DeleteSound("default.wav"); err == nil {
		t.Fatal("built-in default sound should not be deletable")
	}
	if _, err := os.Stat(filepath.Join(sounds, "default.wav")); err != nil {
		t.Fatalf("built-in default sound should remain on disk: %v", err)
	}

	if err := m.SetCurrentSound("custom.wav"); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteSound("custom.wav"); err == nil {
		t.Fatal("selected sound should not be deletable")
	}
	if err := m.SetCurrentSound("default.wav"); err != nil {
		t.Fatal(err)
	}
	if err := m.PreviewSound("custom.wav"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("preview playback did not start")
	}
	if err := m.DeleteSound("custom.wav"); err == nil {
		t.Fatal("playing preview sound should not be deletable")
	}
	close(finish)
	deadline := time.Now().Add(time.Second)
	for m.State().Playing && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if err := m.DeleteSound("custom.wav"); err != nil {
		t.Fatalf("sound should be deletable after playback ends: %v", err)
	}
}

func TestConcurrentSettingsWritesRemainValid(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(dir, "settings.json")
	m, err := New(settingsPath, sounds, "test", config.Defaults(), func(string, bool) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	var wg sync.WaitGroup
	errs := make(chan error, 80)
	for worker := 0; worker < 8; worker++ {
		worker := worker
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				if (worker+i)%2 == 0 {
					if err := m.SetEnabled((worker+i)%4 == 0); err != nil {
						errs <- err
					}
					continue
				}
				next := m.Settings()
				next.CooldownSeconds = (worker*10 + i) % 301
				if err := m.UpdateSettings(next); err != nil {
					errs <- err
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent settings write failed: %v", err)
	}
	if _, err := config.Load(settingsPath); err != nil {
		t.Fatalf("settings file is corrupt after concurrent updates: %v", err)
	}
}

func TestSchedulerIntervalsSupportMillisecondsAndLongDurations(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.HourlyEnabled = false
	settings.IntervalMilliseconds = 1
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	m.mu.RLock()
	got := m.nextIntervalLocked()
	m.mu.RUnlock()
	if got != time.Millisecond {
		t.Fatalf("one-millisecond interval = %s, want 1ms", got)
	}
	m.mu.Lock()
	m.settings.IntervalMilliseconds = 365 * 24 * 60 * 60 * 1000
	m.mu.Unlock()
	m.mu.RLock()
	got = m.nextIntervalLocked()
	m.mu.RUnlock()
	if got != 365*24*time.Hour {
		t.Fatalf("one-year interval = %s, want 365 days", got)
	}
}

func TestScheduledPlaybackIgnoresManualCooldownAndHourlyCap(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.HourlyEnabled = false
	settings.CooldownSeconds = 3600
	settings.MaxPerHour = 1
	var calls atomic.Int32
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		calls.Add(1)
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	for i := 0; i < 3; i++ {
		if err := m.play("scheduled", false, true); err != nil {
			t.Fatalf("scheduled playback %d was blocked by manual rate limits: %v", i+1, err)
		}
		deadline := time.Now().Add(time.Second)
		for m.State().Playing && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if m.State().Playing {
			t.Fatal("scheduled playback did not finish")
		}
	}
	if got := calls.Load(); got != 3 {
		t.Fatalf("player was called %d times, want 3", got)
	}
}


func TestRapidPlayRequestsDoNotRestartActivePlayback(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	finishPlayer := func() { releaseOnce.Do(func() { close(release) }) }
	var calls atomic.Int32
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		finishPlayer()
		m.Close()
	})

	if err := m.Play("first click"); err != nil {
		t.Fatalf("first playback was rejected: %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first playback did not reach the player")
	}

	const rapidClicks = 32
	var wg sync.WaitGroup
	errs := make(chan error, rapidClicks)
	for i := 0; i < rapidClicks; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- m.Play("rapid dashboard click")
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		if !errors.Is(err, ErrPlaybackBusy) {
			t.Errorf("rapid request error = %v, want ErrPlaybackBusy", err)
		}
	}
	if err := m.PreviewSound("default.wav"); !errors.Is(err, ErrPlaybackBusy) {
		t.Errorf("preview during playback error = %v, want ErrPlaybackBusy", err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("player was called %d times while the first sound was active, want exactly 1", got)
	}
	if !m.State().Playing {
		t.Fatal("active playback was unexpectedly cleared by rejected requests")
	}

	finishPlayer()
	deadline := time.Now().Add(time.Second)
	for m.State().Playing && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if m.State().Playing {
		t.Fatal("playback did not finish after the player was released")
	}
	state := m.State()
	if state.TotalFarts != 1 {
		t.Fatalf("completed playback count = %d, want 1", state.TotalFarts)
	}
}


func TestSchedulerSkipsBusyTicksAndResumesAfterPlayback(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}

	settings := config.Defaults()
	settings.IntervalMilliseconds = time.Hour.Milliseconds()
	settings.MaxPerHour = 0
	settings.CooldownSeconds = 0

	firstRelease := make(chan struct{})
	secondRelease := make(chan struct{})
	var firstReleaseOnce, secondReleaseOnce sync.Once
	releaseFirst := func() { firstReleaseOnce.Do(func() { close(firstRelease) }) }
	releaseSecond := func() { secondReleaseOnce.Do(func() { close(secondRelease) }) }
	releaseBoth := func() {
		releaseFirst()
		releaseSecond()
	}
	started := make(chan int, 4)
	var calls atomic.Int32
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		call := int(calls.Add(1))
		started <- call
		switch call {
		case 1:
			<-firstRelease
		case 2:
			<-secondRelease
		}
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		releaseBoth()
		m.Close()
	})

	if err := m.Play("manual playback"); err != nil {
		t.Fatalf("manual playback was rejected: %v", err)
	}
	select {
	case call := <-started:
		if call != 1 {
			t.Fatalf("manual playback call = %d, want 1", call)
		}
	case <-time.After(time.Second):
		t.Fatal("manual playback did not start")
	}

	// Exercise the exact scheduler entry point repeatedly while audio is
	// active. The scheduler policy rejects the tick once and records one
	// useful activity event, not one event per attempted interval.
	for i := 0; i < 32; i++ {
		if err := m.playScheduled(); err != nil {
			t.Fatalf("scheduled tick %d returned an error: %v", i+1, err)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("player called %d times while the manual sound was active, want 1", got)
	}
	blockedEvents := 0
	for _, event := range m.State().Events {
		if event.Kind == "blocked" {
			blockedEvents++
			if event.Message != "Scheduled playback skipped because a sound is already playing" {
				t.Fatalf("unexpected blocked event while scheduler skipped a tick: %+v", event)
			}
		}
	}
	if blockedEvents != 1 {
		t.Fatalf("scheduler recorded %d blocked events while one sound was active, want exactly 1", blockedEvents)
	}

	// Reconfigure the interval while playback is still active. The scheduler
	// must wait for this audio worker, then arm the new 5 ms interval.
	next := m.Settings()
	next.IntervalMilliseconds = 5
	if err := m.UpdateSettings(next); err != nil {
		t.Fatalf("update interval during playback: %v", err)
	}
	releaseFirst()
	select {
	case call := <-started:
		if call != 2 {
			t.Fatalf("next scheduled playback call = %d, want 2", call)
		}
	case <-time.After(time.Second):
		t.Fatal("scheduler did not resume using the updated interval after playback completed")
	}

	// Stop future timer attempts while the second playback remains in flight.
	next = m.Settings()
	next.HourlyEnabled = false
	if err := m.UpdateSettings(next); err != nil {
		t.Fatalf("disable schedule after second playback started: %v", err)
	}
	releaseSecond()
	m.Close()

	if got := calls.Load(); got != 2 {
		t.Fatalf("player called %d times, want exactly 2 scheduled playbacks", got)
	}
	if got := m.State().TotalFarts; got != 2 {
		t.Fatalf("completed playback count = %d, want 2", got)
	}
}

func TestScheduledPlaybackSilentlySkipsWhenSchedulingIsOverridden(t *testing.T) {
	tests := []struct {
		name       string
		pause      time.Duration
		adjust     func(*config.Settings)
	}{
		{
			name: "schedule disabled",
			adjust: func(settings *config.Settings) { settings.HourlyEnabled = false },
		},
		{
			name: "master disabled",
			adjust: func(settings *config.Settings) { settings.Enabled = false },
		},
		{
			name:  "pause active",
			pause: time.Minute,
		},
		{
			name: "quiet hours active",
			adjust: func(settings *config.Settings) {
				now := time.Now()
				settings.QuietHoursEnabled = true
				settings.QuietStart = now.Add(-time.Minute).Format("15:04")
				settings.QuietEnd = now.Add(time.Minute).Format("15:04")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			sounds := filepath.Join(dir, "sounds")
			if err := os.MkdirAll(sounds, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
				t.Fatal(err)
			}
			settings := config.Defaults()
			settings.IntervalMilliseconds = time.Hour.Milliseconds()
			calls := atomic.Int32{}
			m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
				calls.Add(1)
				return nil
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer m.Close()

			if tt.adjust != nil {
				tt.adjust(&settings)
				if err := m.UpdateSettings(settings); err != nil {
					t.Fatal(err)
				}
			}
			if tt.pause > 0 {
				m.Pause(tt.pause)
			}
			if err := m.playScheduled(); err != nil {
				t.Fatalf("blocked scheduled request returned an error: %v", err)
			}
			if got := calls.Load(); got != 0 {
				t.Fatalf("player called %d times while scheduling was overridden, want 0", got)
			}
			for _, event := range m.State().Events {
				if event.Kind == "blocked" {
					t.Fatalf("scheduled skip should not create a blocked activity event: %+v", event)
				}
			}
		})
	}
}


func TestSchedulerWaitsWhileMasterDisabledAndResumesWithUpdatedInterval(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}

	settings := config.Defaults()
	settings.IntervalMilliseconds = time.Hour.Milliseconds()
	release := make(chan struct{})
	var releaseOnce sync.Once
	releasePlayback := func() { releaseOnce.Do(func() { close(release) }) }
	started := make(chan struct{}, 1)
	var calls atomic.Int32
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		calls.Add(1)
		started <- struct{}{}
		<-release
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		releasePlayback()
		m.Close()
	})

	// Wait until the initial timer is visible before disabling the master
	// switch, so the test verifies an existing timer is actually stopped.
	deadline := time.Now().Add(time.Second)
	for m.State().NextFart == "" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if m.State().NextFart == "" {
		t.Fatal("scheduler did not publish its initial next-playback time")
	}
	if err := m.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(time.Second)
	for m.State().NextFart != "" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if m.State().NextFart != "" {
		t.Fatal("next playback time remained set after the master switch was disabled")
	}

	next := m.Settings()
	next.IntervalMilliseconds = 5
	if err := m.UpdateSettings(next); err != nil {
		t.Fatalf("update interval while disabled: %v", err)
	}
	time.Sleep(30 * time.Millisecond)
	if got := calls.Load(); got != 0 {
		t.Fatalf("player called %d times while master switch was disabled, want 0", got)
	}

	if err := m.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not resume using the updated interval after re-enabling")
	}

	next = m.Settings()
	next.HourlyEnabled = false
	if err := m.UpdateSettings(next); err != nil {
		t.Fatal(err)
	}
	releasePlayback()
	m.Close()
	if got := calls.Load(); got != 1 {
		t.Fatalf("player called %d times after re-enabling, want 1", got)
	}
	if got := m.State().TotalFarts; got != 1 {
		t.Fatalf("completed playback count = %d, want 1", got)
	}
}

func TestQuietHoursEndHandlesOvernightLocalTimes(t *testing.T) {
	location := time.FixedZone("test", 2*60*60)
	tests := []struct {
		name string
		now  time.Time
		end  string
		want time.Time
	}{
		{
			name: "before same-day end",
			now:  time.Date(2026, time.January, 2, 7, 30, 0, 0, location),
			end:  "08:00",
			want: time.Date(2026, time.January, 2, 8, 0, 0, 0, location),
		},
		{
			name: "after midnight before end",
			now:  time.Date(2026, time.January, 2, 2, 30, 0, 0, location),
			end:  "08:00",
			want: time.Date(2026, time.January, 2, 8, 0, 0, 0, location),
		},
		{
			name: "after evening start before midnight",
			now:  time.Date(2026, time.January, 2, 23, 30, 0, 0, location),
			end:  "08:00",
			want: time.Date(2026, time.January, 3, 8, 0, 0, 0, location),
		},
	}

	m := &Manager{settings: config.Defaults()}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m.settings.QuietEnd = tt.end
			if got := m.quietHoursEndLocked(tt.now); !got.Equal(tt.want) {
				t.Fatalf("quiet-hours end = %s, want %s", got, tt.want)
			}
		})
	}
}


func TestSchedulerIntervalConversionAtDocumentedBoundaries(t *testing.T) {
	tests := []struct {
		name string
		ms   int64
	}{
		{name: "one millisecond", ms: 1},
		{name: "one second", ms: 1_000},
		{name: "one minute", ms: 60_000},
		{name: "one day", ms: 24 * 60 * 60 * 1_000},
		{name: "one year", ms: 365 * 24 * 60 * 60 * 1_000},
		{name: "maximum supported duration", ms: config.MaxIntervalMilliseconds},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &Manager{settings: config.Defaults()}
			m.settings.IntervalMilliseconds = tt.ms
			got := m.nextIntervalLocked()
			want := time.Duration(tt.ms) * time.Millisecond
			if got != want {
				t.Fatalf("next interval = %s, want %s for %dms", got, want, tt.ms)
			}
		})
	}
}

func TestRandomSchedulerIntervalStaysWithinInclusiveBounds(t *testing.T) {
	m := &Manager{settings: config.Defaults()}
	m.settings.RandomInterval = true
	m.settings.IntervalMinMilliseconds = 17
	m.settings.IntervalMaxMilliseconds = 29

	const samples = 10_000
	for i := 0; i < samples; i++ {
		got := m.nextIntervalLocked()
		ms := int64(got / time.Millisecond)
		if got%time.Millisecond != 0 {
			t.Fatalf("random interval %s is not a whole millisecond", got)
		}
		if ms < 17 || ms > 29 {
			t.Fatalf("random interval %dms fell outside inclusive range [17,29]", ms)
		}
	}

	// Equal endpoints are a valid deterministic random interval and must not
	// be passed to rand.Int64N with a zero bound.
	m.settings.IntervalMinMilliseconds = 23
	m.settings.IntervalMaxMilliseconds = 23
	for i := 0; i < 10; i++ {
		if got := m.nextIntervalLocked(); got != 23*time.Millisecond {
			t.Fatalf("equal-bound random interval = %s, want 23ms", got)
		}
	}
}

func TestRandomSchedulerIntervalSupportsMaximumDurationRange(t *testing.T) {
	m := &Manager{settings: config.Defaults()}
	m.settings.RandomInterval = true
	m.settings.IntervalMinMilliseconds = config.MaxIntervalMilliseconds - 10
	m.settings.IntervalMaxMilliseconds = config.MaxIntervalMilliseconds

	for i := 0; i < 100; i++ {
		got := m.nextIntervalLocked()
		ms := int64(got / time.Millisecond)
		if ms < config.MaxIntervalMilliseconds-10 || ms > config.MaxIntervalMilliseconds {
			t.Fatalf("random interval %dms fell outside maximum-duration range", ms)
		}
	}
}

func TestSchedulerInvalidInMemoryIntervalUsesDefensiveFallback(t *testing.T) {
	m := &Manager{settings: config.Defaults()}
	for _, invalid := range []int64{0, -1, config.MaxIntervalMilliseconds + 1} {
		m.settings.IntervalMilliseconds = invalid
		if got := m.nextIntervalLocked(); got != time.Minute {
			t.Errorf("invalid interval %dms produced %s, want defensive 1m fallback", invalid, got)
		}
	}
}


// BUG-006: changing the configured interval must cancel the pending timer and
// start a fresh interval from the settings update, rather than firing on the
// old timer's deadline.
func TestSchedulerIntervalChangeResetsPendingTimer(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}

	settings := config.Defaults()
	settings.IntervalMilliseconds = 250
	settings.MaxPerHour = 0
	settings.CooldownSeconds = 0
	started := make(chan struct{}, 2)
	var calls atomic.Int32
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		calls.Add(1)
		started <- struct{}{}
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	deadline := time.Now().Add(time.Second)
	for m.State().NextFart == "" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if m.State().NextFart == "" {
		t.Fatal("scheduler did not publish its initial pending timer")
	}

	// Make the settings change well before the original 250ms deadline.
	time.Sleep(40 * time.Millisecond)
	next := m.Settings()
	next.IntervalMilliseconds = 600
	updatedAt := time.Now()
	if err := m.UpdateSettings(next); err != nil {
		t.Fatalf("update scheduler interval: %v", err)
	}

	select {
	case <-started:
		elapsed := time.Since(updatedAt)
		if elapsed < 500*time.Millisecond {
			t.Fatalf("scheduled playback started after %s; want a fresh 600ms interval after the update", elapsed)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("scheduler did not fire after the updated interval")
	}

	// The player returns immediately; ensure the old timer did not survive as
	// a second pending event during the remainder of the test window.
	select {
	case <-started:
		t.Fatal("scheduler fired twice after a single pending-timer interval change")
	case <-time.After(100 * time.Millisecond):
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("player called %d times, want exactly one call", got)
	}
}


func TestSchedulerInvalidRandomIntervalUsesDefensiveFallback(t *testing.T) {
	invalidRanges := [][2]int64{
		{0, 10},
		{-1, 10},
		{10, 9},
		{1, config.MaxIntervalMilliseconds + 1},
	}
	m := &Manager{settings: config.Defaults()}
	m.settings.RandomInterval = true
	for _, bounds := range invalidRanges {
		m.settings.IntervalMinMilliseconds = bounds[0]
		m.settings.IntervalMaxMilliseconds = bounds[1]
		if got := m.nextIntervalLocked(); got != time.Minute {
			t.Errorf("invalid random interval [%d,%d] produced %s, want defensive 1m fallback", bounds[0], bounds[1], got)
		}
	}
}


// A desktop tint/display panic is an optional-effect failure, not an audio
// failure. Both regular playback and preview must still reach the player and
// release the manager's busy reservation.
func TestVisualEffectPanicDoesNotPreventPlaybackOrPreview(t *testing.T) {
	for _, preview := range []bool{false, true} {
		name := "playback"
		if preview {
			name = "preview"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			sounds := filepath.Join(dir, "sounds")
			if err := os.MkdirAll(sounds, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
				t.Fatal(err)
			}

			playerStarted := make(chan struct{}, 1)
			var calls atomic.Int32
			m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
				calls.Add(1)
				playerStarted <- struct{}{}
				return nil
			}, func(config.Settings) {
				panic("simulated tint failure")
			})
			if err != nil {
				t.Fatal(err)
			}
			defer m.Close()

			if preview {
				err = m.PreviewSound("default.wav")
			} else {
				err = m.Play("visual-effect recovery test")
			}
			if err != nil {
				t.Fatalf("play request returned an error after optional effect panic: %v", err)
			}
			select {
			case <-playerStarted:
			case <-time.After(time.Second):
				t.Fatal("audio player was not started after visual effect panic")
			}

			deadline := time.Now().Add(time.Second)
			for m.State().Playing && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			state := m.State()
			if state.Playing {
				t.Fatal("manager remained busy after audio playback completed")
			}
			if calls.Load() != 1 {
				t.Fatalf("audio player called %d times, want one", calls.Load())
			}
			if preview && state.TotalFarts != 0 {
				t.Fatalf("preview incremented completed playback count to %d", state.TotalFarts)
			}
			if !preview && state.TotalFarts != 1 {
				t.Fatalf("successful playback count = %d, want one", state.TotalFarts)
			}
			foundWarning := false
			for _, event := range state.Events {
				if event.Kind == "warning" && strings.Contains(event.Message, "Visual effect failed; continuing audio playback") {
					foundWarning = true
					break
				}
			}
			if !foundWarning {
				t.Fatal("visual effect panic was not recorded as a warning")
			}
		})
	}
}


// Preview uses the same panic boundary as scheduled and manual playback.
// A faulty native backend must not crash the process or leave the manager busy.
func TestPreviewPlayerPanicReleasesBusyState(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}

	m, err := New(
		filepath.Join(dir, "settings.json"),
		sounds,
		"test",
		config.Defaults(),
		func(string, bool) error { panic("simulated audio backend panic") },
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	if err := m.PreviewSound("default.wav"); err != nil {
		t.Fatalf("PreviewSound() returned an unexpected error: %v", err)
	}

	deadline := time.Now().Add(time.Second)
	for m.State().Playing && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	state := m.State()
	if state.Playing {
		t.Fatal("manager remained busy after preview backend panic")
	}
	foundError := false
	for _, event := range state.Events {
		if event.Kind == "error" && strings.Contains(event.Message, "audio player panicked: simulated audio backend panic") {
			foundError = true
			break
		}
	}
	if !foundError {
		t.Fatal("preview backend panic was not recorded as an audio error")
	}
	if state.TotalFarts != 0 {
		t.Fatalf("failed preview incremented completed playback count to %d", state.TotalFarts)
	}
}


func TestPauseAfterCloseDoesNotMutateManager(t *testing.T) {
	dir := t.TempDir()
	m, err := New(
		filepath.Join(dir, "settings.json"),
		filepath.Join(dir, "sounds"),
		"test",
		config.Defaults(),
		func(string, bool) error { return nil },
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	m.Close()
	before := m.State()

	m.Pause(time.Hour)
	after := m.State()
	if after.PauseUntil != "" {
		t.Fatalf("pause after shutdown set PauseUntil to %q", after.PauseUntil)
	}
	if len(after.Events) != len(before.Events) {
		t.Fatalf("pause after shutdown added an activity event: before=%d after=%d", len(before.Events), len(after.Events))
	}
}


func TestInputMatchesAndHandlingRequireCurrentEnabledSettings(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.KeyboardEnabled = true
	settings.KeyboardKey = "F8"
	settings.MouseEnabled = true
	settings.MouseButton = "left"
	var playerCalls atomic.Int32
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		playerCalls.Add(1)
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	if !m.InputMatches("keyboard", "F8") || !m.InputMatches("mouse", "left") {
		t.Fatal("enabled configured keyboard and mouse triggers should match")
	}
	if m.InputMatches("keyboard", "F9") || m.InputMatches("mouse", "right") {
		t.Fatal("unconfigured key or button unexpectedly matched")
	}

	disabledTriggers := m.Settings()
	disabledTriggers.KeyboardEnabled = false
	disabledTriggers.MouseEnabled = false
	if err := m.UpdateSettings(disabledTriggers); err != nil {
		t.Fatal(err)
	}
	if m.InputMatches("keyboard", "F8") || m.InputMatches("mouse", "left") {
		t.Fatal("disabled individual triggers still matched input")
	}
	m.HandleInput("keyboard", "F8", "")
	m.HandleInput("mouse", "left", "")

	masterDisabled := m.Settings()
	masterDisabled.Enabled = false
	masterDisabled.KeyboardEnabled = true
	masterDisabled.MouseEnabled = true
	if err := m.UpdateSettings(masterDisabled); err != nil {
		t.Fatal(err)
	}
	if m.InputMatches("keyboard", "F8") || m.InputMatches("mouse", "left") {
		t.Fatal("master-disabled settings still matched input")
	}
	m.HandleInput("keyboard", "F8", "")
	m.HandleInput("mouse", "left", "")
	if got := m.State().TotalFarts; got != 0 {
		t.Fatalf("disabled input events completed %d playback(s), want 0", got)
	}
	if got := playerCalls.Load(); got != 0 {
		t.Fatalf("disabled input events called the audio player %d times, want 0", got)
	}
}


func TestInputTriggerDebouncesDuplicateHookEvents(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.KeyboardEnabled = true
	settings.KeyboardKey = "F8"
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	var calls atomic.Int32
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		calls.Add(1)
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	m.HandleInput("keyboard", "F8", "")
	deadline := time.Now().Add(time.Second)
	for calls.Load() != 1 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if calls.Load() != 1 {
		t.Fatalf("first input event called player %d times, want 1", calls.Load())
	}

	// A duplicate hook event inside the debounce window must be discarded.
	m.HandleInput("keyboard", "F8", "")
	time.Sleep(25 * time.Millisecond)
	if got := calls.Load(); got != 1 {
		t.Fatalf("duplicate input inside debounce window called player %d times, want 1", got)
	}

	// Once the debounce window expires, a new input event is eligible again.
	time.Sleep(700 * time.Millisecond)
	m.HandleInput("keyboard", "F8", "")
	deadline = time.Now().Add(time.Second)
	for calls.Load() != 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("input after debounce window called player %d times, want 2", got)
	}
}


func makeWAVDurationFixture(format uint16, data []byte, dataFirst, includeOddChunk bool) []byte {
	var chunks bytes.Buffer
	writeChunk := func(name string, contents []byte) {
		chunks.WriteString(name)
		_ = binary.Write(&chunks, binary.LittleEndian, uint32(len(contents)))
		_, _ = chunks.Write(contents)
		if len(contents)%2 != 0 {
			_ = chunks.WriteByte(0)
		}
	}
	formatChunk := make([]byte, 16)
	binary.LittleEndian.PutUint16(formatChunk[0:2], format)
	binary.LittleEndian.PutUint16(formatChunk[2:4], 1)
	binary.LittleEndian.PutUint32(formatChunk[4:8], 8000)
	binary.LittleEndian.PutUint32(formatChunk[8:12], 16000)
	binary.LittleEndian.PutUint16(formatChunk[12:14], 2)
	binary.LittleEndian.PutUint16(formatChunk[14:16], 16)

	if includeOddChunk {
		writeChunk("JUNK", []byte{1, 2, 3})
	}
	if dataFirst {
		writeChunk("data", data)
		writeChunk("fmt ", formatChunk)
	} else {
		writeChunk("fmt ", formatChunk)
		writeChunk("data", data)
	}

	var wav bytes.Buffer
	wav.WriteString("RIFF")
	_ = binary.Write(&wav, binary.LittleEndian, uint32(4+chunks.Len()))
	wav.WriteString("WAVE")
	_, _ = wav.Write(chunks.Bytes())
	return wav.Bytes()
}

func TestWAVDurationReadsPCMMetadataAndHandlesChunkOrder(t *testing.T) {
	cases := []struct {
		name string
		dataFirst bool
		oddChunk bool
	}{
		{name: "format before data"},
		{name: "data before format", dataFirst: true},
		{name: "odd-sized metadata chunk", oddChunk: true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "sound.wav")
			fixture := makeWAVDurationFixture(1, make([]byte, 16000), test.dataFirst, test.oddChunk)
			if err := os.WriteFile(filename, fixture, 0o600); err != nil {
				t.Fatal(err)
			}
			if got := wavDurationMilliseconds(filename); got != 1000 {
				t.Fatalf("WAV duration=%d ms, want 1000 ms", got)
			}
		})
	}
}

func TestWAVDurationOmitsUnsupportedOrMalformedAudio(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{name: "compressed format", data: makeWAVDurationFixture(3, make([]byte, 16000), false, false)},
		{name: "truncated data", data: makeWAVDurationFixture(1, make([]byte, 16000), false, false)[:50]},
		{name: "not RIFF", data: []byte("not a wave file")},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "sound.wav")
			if err := os.WriteFile(filename, test.data, 0o600); err != nil {
				t.Fatal(err)
			}
			if got := wavDurationMilliseconds(filename); got != 0 {
				t.Fatalf("unsupported/malformed WAV returned %d ms, want 0", got)
			}
		})
	}
}

func TestStateIncludesWAVDurationWhenAvailable(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	filename := filepath.Join(sounds, "known-duration.wav")
	if err := os.WriteFile(filename, makeWAVDurationFixture(1, make([]byte, 16000), false, false), 0o600); err != nil {
		t.Fatal(err)
	}
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	for _, sound := range manager.State().Sounds {
		if sound.Name == "known-duration.wav" {
			if sound.DurationMS != 1000 {
				t.Fatalf("state duration=%d ms, want 1000 ms", sound.DurationMS)
			}
			return
		}
	}
	t.Fatal("sound with a valid WAV duration was not included in state")
}



func TestPlaybackActivityIncludesSourceSoundOutcomeAndController(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	finish := func() { releaseOnce.Do(func() { close(release) }) }
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
		close(started)
		<-release
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		finish()
		m.Close()
	})

	original := PlaybackAttribution{
		Source: "remote", Trigger: "Remote play", ControllerName: "Kitchen tablet",
	}
	if err := m.PlayWithAttribution(original); err != nil {
		t.Fatalf("remote playback rejected: %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("remote playback did not reach the audio player")
	}

	other := PlaybackAttribution{
		Source: "remote", Trigger: "Remote play", ControllerName: "Office laptop",
	}
	if err := m.PlayWithAttribution(other); !errors.Is(err, ErrPlaybackBusy) {
		t.Fatalf("second remote request returned %v, want ErrPlaybackBusy", err)
	}

	state := m.State()
	var sawAccepted, sawStarted, sawBlocked bool
	acceptedIndex, startedIndex := -1, -1
	for index, event := range state.Events {
		if event.Result == "accepted" && event.Source == "remote" {
			sawAccepted = true
			acceptedIndex = index
			if event.Trigger != "Remote play" || event.Sound != "default.wav" ||
				event.ControllerName != "Kitchen tablet" {
				t.Fatalf("accepted playback attribution is incomplete: %#v", event)
			}
		}
		if event.Result == "started" && event.Source == "remote" {
			sawStarted = true
			startedIndex = index
			if event.Trigger != "Remote play" || event.Sound != "default.wav" ||
				event.ControllerName != "Kitchen tablet" {
				t.Fatalf("started playback attribution is incomplete: %#v", event)
			}
		}
		if event.Result == "blocked" && event.Source == "remote" {
			sawBlocked = true
			if event.ControllerName != "Office laptop" || event.Sound != "default.wav" ||
				event.Reason != "Another sound was already playing" {
				t.Fatalf("blocked playback attribution is incomplete: %#v", event)
			}
		}
	}
	if !sawAccepted || !sawStarted || !sawBlocked {
		t.Fatalf("activity log missing accepted/start/blocked outcome: accepted=%v started=%v blocked=%v events=%#v", sawAccepted, sawStarted, sawBlocked, state.Events)
	}
	if acceptedIndex < 0 || startedIndex <= acceptedIndex {
		t.Fatalf("accepted outcome must be recorded before started: accepted=%d started=%d", acceptedIndex, startedIndex)
	}

	finish()
	deadline := time.Now().Add(time.Second)
	for m.State().Playing && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if m.State().Playing {
		t.Fatal("playback did not finish after the player was released")
	}
	for _, event := range m.State().Events {
		if event.Result == "completed" && event.Source == "remote" {
			if event.Trigger != "Remote play" || event.Sound != "default.wav" ||
				event.ControllerName != "Kitchen tablet" {
				t.Fatalf("completed playback attribution is incomplete: %#v", event)
			}
			return
		}
	}
	t.Fatal("completed remote playback event was not recorded")
}

func TestInputPlaybackActivityRecordsTriggerWithoutForegroundApp(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.KeyboardEnabled = true
	settings.KeyboardKey = "F8"
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	m.HandleInput("keyboard", "F8", "private-browser.exe")
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		for _, event := range m.State().Events {
			if event.Result == "completed" && event.Source == "keyboard" {
				if event.Trigger != "Keyboard · F8" || event.Sound != "default.wav" {
					t.Fatalf("keyboard activity metadata is incomplete: %#v", event)
				}
				if strings.Contains(event.Message, "private-browser.exe") ||
					strings.Contains(event.Reason, "private-browser.exe") {
					t.Fatalf("foreground application leaked into activity history: %#v", event)
				}
				return
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("keyboard playback activity was not completed")
}

func TestLocalPlaybackAttributionCannotIncludeRemoteControllerName(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := New(filepath.Join(dir, "settings.json"), sounds, "test", config.Defaults(), func(string, bool) error {
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	if err := m.PlayWithAttribution(PlaybackAttribution{
		Source: "dashboard", Trigger: "Dashboard play", ControllerName: "Spoofed controller",
	}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		for _, event := range m.State().Events {
			if event.Result == "started" && event.Source == "dashboard" {
				if event.ControllerName != "" {
					t.Fatalf("local dashboard event accepted a remote controller name: %#v", event)
				}
				return
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("local playback start event was not recorded")
}


func TestStartupTriggerRequiresOptInAndManualLaunchSetting(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	var playerCalls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		playerCalls.Add(1)
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if err := manager.HandleStartupTrigger(true); err != nil {
		t.Fatal(err)
	}
	if playerCalls.Load() != 0 {
		t.Fatal("startup trigger played while disabled by default")
	}
	settings.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{Enabled:true}
	if err := manager.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	if err := manager.HandleStartupTrigger(false); err != nil {
		t.Fatal(err)
	}
	if playerCalls.Load() != 0 {
		t.Fatal("manual launch played without its separate opt-in")
	}
	if err := manager.HandleStartupTrigger(true); err != nil {
		t.Fatal(err)
	}
	waitForStartupPlayback := func(want uint64) {
		t.Helper()
		deadline := time.Now().Add(time.Second)
		for manager.State().TotalFarts < want && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if got := manager.State().TotalFarts; got != want {
			t.Fatalf("completed playback count=%d, want %d", got, want)
		}
	}
	waitForStartupPlayback(1)
	manual := settings.EventTriggers[config.EventTriggerManualLaunch]
	manual.Enabled = true
	settings.EventTriggers[config.EventTriggerManualLaunch] = manual
	if err := manager.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	if err := manager.HandleStartupTrigger(false); err != nil {
		t.Fatal(err)
	}
	waitForStartupPlayback(2)
	var windowsStartupEvent, manualStartupEvent bool
	for _, event := range manager.State().Events {
		if event.Result != "completed" || event.Source != "system" {
			continue
		}
		switch event.Trigger {
		case "Windows startup":
			windowsStartupEvent = true
		case "Manual application launch":
			manualStartupEvent = true
		}
	}
	if !windowsStartupEvent || !manualStartupEvent {
		t.Fatalf("startup events missing distinct attribution: windows=%t manual=%t",
			windowsStartupEvent, manualStartupEvent)
	}
}

func TestStartupTriggerEligibilityUsesCurrentSettings(t *testing.T) {
	settings := config.Defaults()
	if inputTriggerEnabled(settings, "event", config.EventTriggerWindowsStartup) ||
		inputTriggerEnabled(settings, "event", config.EventTriggerManualLaunch) {
		t.Fatal("startup event trigger must be disabled by default")
	}
	settings.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{Enabled:true}
	if !inputTriggerEnabled(settings, "event", config.EventTriggerWindowsStartup) {
		t.Fatal("enabled Windows startup trigger was not eligible")
	}
	if inputTriggerEnabled(settings, "event", config.EventTriggerManualLaunch) {
		t.Fatal("manual launches should remain disabled until explicitly opted in")
	}
	settings.EventTriggers[config.EventTriggerManualLaunch] = config.EventTriggerSettings{Enabled:true}
	if !inputTriggerEnabled(settings, "event", config.EventTriggerManualLaunch) {
		t.Fatal("explicitly enabled manual-launch trigger was not eligible")
	}
	settings.Enabled = false
	if inputTriggerEnabled(settings, "event", config.EventTriggerWindowsStartup) {
		t.Fatal("master disable must override the startup trigger")
	}
}


func TestEventTriggerUsesPerTriggerSoundAndCooldown(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil { t.Fatal(err) }
	for _, name := range []string{"default.wav", "startup.wav"} {
		if err := os.WriteFile(filepath.Join(sounds, name), []byte("test"), 0o600); err != nil { t.Fatal(err) }
	}
	settings := config.Defaults()
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	settings.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{
		Enabled:true, Sound:"startup.wav", CooldownSeconds:120,
	}
	calls := make(chan string, 4)
	manager, err := New(filepath.Join(dir,"settings.json"),sounds,"test",settings,func(path string,_ bool) error {
		calls <- filepath.Base(path)
		return nil
	},nil)
	if err != nil { t.Fatal(err) }
	defer manager.Close()
	if err := manager.HandleEventTrigger(config.EventTriggerWindowsStartup); err != nil { t.Fatal(err) }
	select {
	case name := <-calls:
		if name != "startup.wav" { t.Fatalf("trigger sound=%q, want startup.wav",name) }
	case <-time.After(time.Second):
		t.Fatal("startup trigger did not reach the player")
	}
	deadline:=time.Now().Add(time.Second)
	for manager.State().TotalFarts==0 && time.Now().Before(deadline) { time.Sleep(time.Millisecond) }
	if manager.State().TotalFarts!=1 { t.Fatal("startup trigger did not complete") }
	manager.mu.Lock()
	delete(manager.lastTriggerEvent, config.EventTriggerWindowsStartup)
	manager.mu.Unlock()
	if err:=manager.HandleEventTrigger(config.EventTriggerWindowsStartup); err==nil || err.Error()!="trigger cooldown is active" {
		t.Fatalf("second startup trigger error=%v; want per-trigger cooldown",err)
	}
	if manager.State().TotalFarts!=1 { t.Fatal("per-trigger cooldown did not block the second playback") }
}


// TestEventTriggersUseSharedPlaybackPolicy keeps the typed OS-event route
// aligned with manual and input playback for every global safety gate.
func TestEventTriggersUseSharedPlaybackPolicy(t *testing.T) {
	const triggerID = config.EventTriggerWindowsStartup
	type testCase struct {
		name          string
		configure     func(*config.Settings)
		prepare       func(*Manager)
		wantError     string
		wantBusyError bool
		wantPlayer    int32
	}
	cases := []testCase{
		{
			name: "master disable",
			configure: func(settings *config.Settings) {
				settings.Enabled = false
			},
		},
		{
			name: "temporary pause",
			prepare: func(manager *Manager) {
				manager.Pause(time.Hour)
			},
			wantError: "temporarily paused",
		},
		{
			name: "quiet hours",
			configure: func(settings *config.Settings) {
				now := time.Now()
				settings.QuietHoursEnabled = true
				settings.QuietStart = now.Add(-time.Minute).Format("15:04")
				settings.QuietEnd = now.Add(time.Minute).Format("15:04")
			},
			wantError: "quiet hours are active",
		},
		{
			name: "single-instance playback",
			prepare: func(manager *Manager) {
				manager.mu.Lock()
				manager.playing = true
				manager.mu.Unlock()
			},
			wantBusyError: true,
		},
		{
			name: "global cooldown",
			configure: func(settings *config.Settings) {
				settings.CooldownSeconds = 300
			},
			prepare: func(manager *Manager) {
				manager.mu.Lock()
				manager.lastPlayed = time.Now().Add(-time.Second)
				manager.mu.Unlock()
			},
			wantError: "playback cooldown is active",
		},
		{
			name: "hourly limit",
			configure: func(settings *config.Settings) {
				settings.MaxPerHour = 1
			},
			prepare: func(manager *Manager) {
				manager.mu.Lock()
				manager.played = []time.Time{time.Now()}
				manager.mu.Unlock()
			},
			wantError: "hourly limit reached",
		},
		{
			name: "per-trigger cooldown",
			configure: func(settings *config.Settings) {
				trigger := settings.EventTriggers[triggerID]
				trigger.CooldownSeconds = 60
				settings.EventTriggers[triggerID] = trigger
			},
			prepare: func(manager *Manager) {
				manager.mu.Lock()
				manager.lastTriggerPlayback[triggerID] = time.Now().Add(-time.Second)
				manager.mu.Unlock()
			},
			wantError: "trigger cooldown is active",
		},
		{
			name: "missing trigger sound",
			configure: func(settings *config.Settings) {
				trigger := settings.EventTriggers[triggerID]
				trigger.Sound = "missing.wav"
				settings.EventTriggers[triggerID] = trigger
			},
			wantError: "is unavailable",
		},
		{
			name:       "eligible event",
			wantPlayer: 1,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			sounds := filepath.Join(dir, "sounds")
			if err := os.MkdirAll(sounds, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
				t.Fatal(err)
			}
			settings := config.Defaults()
			settings.CooldownSeconds = 0
			settings.MaxPerHour = 0
			settings.EventTriggers[triggerID] = config.EventTriggerSettings{Enabled: true}
			if test.configure != nil {
				test.configure(&settings)
			}
			var playerCalls atomic.Int32
			manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
				playerCalls.Add(1)
				return nil
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer manager.Close()
			if test.prepare != nil {
				test.prepare(manager)
			}

			err = manager.HandleEventTrigger(triggerID)
			switch {
			case test.wantBusyError:
				if !errors.Is(err, ErrPlaybackBusy) {
					t.Fatalf("event trigger error = %v, want ErrPlaybackBusy", err)
				}
			case test.wantError != "":
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Fatalf("event trigger error = %v, want it to contain %q", err, test.wantError)
				}
			case err != nil:
				t.Fatalf("eligible event trigger was rejected: %v", err)
			}

			deadline := time.Now().Add(time.Second)
			for manager.State().Playing && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			if manager.State().Playing && !test.wantBusyError {
				t.Fatal("event-triggered playback did not leave the active state")
			}
			if got := playerCalls.Load(); got != test.wantPlayer {
				t.Fatalf("audio player called %d times, want %d", got, test.wantPlayer)
			}
		})
	}
}

func TestEventTriggerDebouncesDuplicateOSNotifications(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	settings.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{Enabled: true}

	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	finish := func() { releaseOnce.Do(func() { close(release) }) }
	var calls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		finish()
		manager.Close()
	})

	if err := manager.HandleEventTrigger(config.EventTriggerWindowsStartup); err != nil {
		t.Fatalf("first startup event was rejected: %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first startup event did not reach the player")
	}
	if err := manager.HandleEventTrigger(config.EventTriggerWindowsStartup); err != nil {
		t.Fatalf("duplicate startup notification should be debounced, not reported as playback failure: %v", err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("duplicate OS notification reached player %d times, want 1", got)
	}
	finish()
}

func TestFailedEventPlaybackDoesNotConsumePerTriggerCooldown(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	settings.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{
		Enabled: true, CooldownSeconds: 60,
	}
	var calls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		calls.Add(1)
		return errors.New("simulated device failure")
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	for attempt := 0; attempt < 2; attempt++ {
		if err := manager.HandleEventTrigger(config.EventTriggerWindowsStartup); err != nil {
			t.Fatalf("attempt %d was blocked before audio playback: %v", attempt+1, err)
		}
		deadline := time.Now().Add(time.Second)
		for manager.State().Playing && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if manager.State().Playing {
			t.Fatalf("attempt %d did not leave the active state", attempt+1)
		}
		if attempt == 0 {
			// The fixed debounce is independent of the user's 60-second
			// cooldown. Clear only that test window so the second attempt
			// isolates the cooldown behaviour.
			manager.mu.Lock()
			delete(manager.lastTriggerEvent, config.EventTriggerWindowsStartup)
			manager.mu.Unlock()
		}
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("failed event attempts called player %d times, want 2", got)
	}
	manager.mu.Lock()
	last := manager.lastTriggerPlayback[config.EventTriggerWindowsStartup]
	manager.mu.Unlock()
	if !last.IsZero() {
		t.Fatalf("failed playback consumed the trigger cooldown at %s", last)
	}
}


// TestQueuedEventUsesLatestSettingsAtReservation simulates a Windows event
// already entering the input queue before a settings save. The core must use
// the saved settings at dispatch/reservation time, not the earlier eligibility
// snapshot.
func TestQueuedEventUsesLatestSettingsAtReservation(t *testing.T) {
	const triggerID = config.EventTriggerWindowsStartup
	tests := []struct {
		name             string
		update            func(*config.Settings)
		wantPlayback      bool
		wantSound         string
	}{
		{
			name: "trigger disabled after event was queued",
			update: func(settings *config.Settings) {
				trigger := settings.EventTriggers[triggerID]
				trigger.Enabled = false
				settings.EventTriggers[triggerID] = trigger
			},
			wantPlayback: false,
		},
		{
			name: "sound override changed after event was queued",
			update: func(settings *config.Settings) {
				trigger := settings.EventTriggers[triggerID]
				trigger.Sound = "latest.wav"
				settings.EventTriggers[triggerID] = trigger
			},
			wantPlayback: true,
			wantSound:    "latest.wav",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			sounds := filepath.Join(dir, "sounds")
			if err := os.MkdirAll(sounds, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"default.wav", "latest.wav"} {
				if err := os.WriteFile(filepath.Join(sounds, name), []byte("test"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			settings := config.Defaults()
			settings.CooldownSeconds = 0
			settings.MaxPerHour = 0
			settings.EventTriggers[triggerID] = config.EventTriggerSettings{Enabled: true}
			playerCalls := make(chan string, 1)
			manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(path string, _ bool) error {
				playerCalls <- filepath.Base(path)
				return nil
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer manager.Close()

			// This is the preliminary eligibility snapshot taken when the OS
			// event is queued by the Windows input/session monitor.
			if !manager.InputMatches("event", triggerID) {
				t.Fatal("test precondition failed: trigger should initially be eligible")
			}
			latest := manager.Settings()
			test.update(&latest)
			if err := manager.UpdateSettings(latest); err != nil {
				t.Fatalf("save changed trigger settings: %v", err)
			}

			if err := manager.HandleEventTrigger(triggerID); err != nil {
				t.Fatalf("dispatch queued event against latest settings: %v", err)
			}

			if !test.wantPlayback {
				select {
				case sound := <-playerCalls:
					t.Fatalf("disabled queued event played %q", sound)
				case <-time.After(75 * time.Millisecond):
				}
				if manager.State().TotalFarts != 0 {
					t.Fatalf("disabled queued event changed playback total to %d", manager.State().TotalFarts)
				}
				return
			}

			select {
			case sound := <-playerCalls:
				if sound != test.wantSound {
					t.Fatalf("queued event used sound %q, want latest setting %q", sound, test.wantSound)
				}
			case <-time.After(time.Second):
				t.Fatal("queued event did not reach the player after the latest settings save")
			}
		})
	}
}


// TestManagerSettingsReturnsDeepCopies protects the core state boundary.
// Mutating Settings() or State().Settings must never bypass UpdateSettings.
func TestManagerSettingsReturnsDeepCopies(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.AllowedApps = []string{"editor.exe"}
	settings.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{Enabled: true}
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	fromSettings := manager.Settings()
	fromSettings.AllowedApps[0] = "mutated-settings.exe"
	fromSettings.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{Enabled: false}

	fromState := manager.State()
	fromState.Settings.AllowedApps[0] = "mutated-state.exe"
	fromState.Settings.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{Enabled: false}

	current := manager.Settings()
	if current.AllowedApps[0] != "editor.exe" {
		t.Fatalf("Settings/State slice mutation changed manager state: %#v", current.AllowedApps)
	}
	if !current.EventTriggers[config.EventTriggerWindowsStartup].Enabled {
		t.Fatal("Settings/State map mutation changed manager trigger state")
	}
}

// TestNewAndUpdateSettingsTakeOwnership verifies callers cannot mutate the
// manager's settings through the original config value after construction or
// after a successful settings save.
func TestNewAndUpdateSettingsTakeOwnership(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	initial := config.Defaults()
	initial.AllowedApps = []string{"initial.exe"}
	initial.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{Enabled: true}
	settingsPath := filepath.Join(dir, "settings.json")
	manager, err := New(settingsPath, sounds, "test", initial, func(string, bool) error {
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	initial.AllowedApps[0] = "mutated-initial.exe"
	initial.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{Enabled: false}
	current := manager.Settings()
	if current.AllowedApps[0] != "initial.exe" || !current.EventTriggers[config.EventTriggerWindowsStartup].Enabled {
		t.Fatalf("mutating New input changed manager settings: %#v", current)
	}

	next := manager.Settings()
	next.AllowedApps[0] = "saved.exe"
	trigger := next.EventTriggers[config.EventTriggerWindowsStartup]
	trigger.Enabled = false
	next.EventTriggers[config.EventTriggerWindowsStartup] = trigger
	if err := manager.UpdateSettings(next); err != nil {
		t.Fatalf("save settings: %v", err)
	}

	next.AllowedApps[0] = "mutated-after-save.exe"
	next.EventTriggers[config.EventTriggerWindowsStartup] = config.EventTriggerSettings{Enabled: true}
	current = manager.Settings()
	if current.AllowedApps[0] != "saved.exe" || current.EventTriggers[config.EventTriggerWindowsStartup].Enabled {
		t.Fatalf("mutating UpdateSettings input changed manager state: %#v", current)
	}
	saved, err := config.Load(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.AllowedApps[0] != "saved.exe" || saved.EventTriggers[config.EventTriggerWindowsStartup].Enabled {
		t.Fatalf("persisted settings differ from the saved copy: %#v", saved)
	}
}


// TestSchedulerPauseAndResumeUsesLiveTimer verifies that the scheduler
// suppresses a pending interval while paused and restarts from the latest
// configured interval when the pause is explicitly cleared.
func TestSchedulerPauseAndResumeUsesLiveTimer(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.HourlyEnabled = false
	settings.IntervalMilliseconds = 25
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	started := make(chan time.Time, 2)
	var calls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		calls.Add(1)
		started <- time.Now()
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	manager.Pause(5 * time.Second)
	latest := manager.Settings()
	latest.HourlyEnabled = true
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("enable scheduling while paused: %v", err)
	}
	deadline := time.Now().Add(time.Second)
	for manager.State().NextFart == "" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if manager.State().NextFart == "" {
		t.Fatal("scheduler did not publish its paused next-playback deadline")
	}
	time.Sleep(60 * time.Millisecond)
	if got := calls.Load(); got != 0 {
		t.Fatalf("scheduler played %d times while the pause was active", got)
	}

	latest = manager.Settings()
	latest.IntervalMilliseconds = 20
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("change interval while paused: %v", err)
	}
	manager.Pause(0)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not restart after the pause was cleared")
	}
	latest = manager.Settings()
	latest.HourlyEnabled = false
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("stop schedule after resumed tick: %v", err)
	}
	deadline = time.Now().Add(time.Second)
	for manager.State().Playing && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("player called %d times after resume, want exactly 1", got)
	}
}

// TestSchedulerQuietHoursSuppressAndResumeUsesLiveTimer exercises the real
// scheduler wait/wake path while local quiet hours cover the current time.
// Turning quiet hours off must wake the scheduler and re-arm the configured
// interval instead of waiting for the old quiet-hours deadline.
func TestSchedulerQuietHoursSuppressAndResumeUsesLiveTimer(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	settings := config.Defaults()
	settings.HourlyEnabled = false
	settings.IntervalMilliseconds = 20
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	settings.QuietHoursEnabled = true
	settings.QuietStart = now.Add(-time.Minute).Format("15:04")
	settings.QuietEnd = now.Add(2 * time.Minute).Format("15:04")
	var calls atomic.Int32
	started := make(chan struct{}, 1)
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		calls.Add(1)
		started <- struct{}{}
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	latest := manager.Settings()
	latest.HourlyEnabled = true
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("enable scheduling during quiet hours: %v", err)
	}
	deadline := time.Now().Add(time.Second)
	for manager.State().NextFart == "" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if manager.State().NextFart == "" {
		t.Fatal("scheduler did not publish a next-playback deadline during quiet hours")
	}
	time.Sleep(70 * time.Millisecond)
	if got := calls.Load(); got != 0 {
		t.Fatalf("scheduler played %d times during quiet hours", got)
	}

	latest = manager.Settings()
	latest.QuietHoursEnabled = false
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("disable quiet hours: %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not wake and resume after quiet hours were disabled")
	}
	latest = manager.Settings()
	latest.HourlyEnabled = false
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("stop schedule after quiet-hours test: %v", err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("player called %d times after quiet-hours release, want exactly 1", got)
	}
}

// TestRandomSchedulerRunsAtObservedIntervals checks the actual timer loop,
// not only the random-duration helper. It accepts platform scheduling jitter
// while detecting intervals that fire earlier than the configured minimum.
func TestRandomSchedulerRunsAtObservedIntervals(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.HourlyEnabled = false
	settings.RandomInterval = true
	settings.IntervalMinMilliseconds = 40
	settings.IntervalMaxMilliseconds = 80
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	starts := make(chan time.Time, 6)
	var calls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		calls.Add(1)
		starts <- time.Now()
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	latest := manager.Settings()
	latest.HourlyEnabled = true
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("enable random schedule: %v", err)
	}
	var previous time.Time
	for sample := 0; sample < 5; sample++ {
		select {
		case startedAt := <-starts:
			if !previous.IsZero() {
				elapsed := startedAt.Sub(previous)
				if elapsed < 20*time.Millisecond {
					t.Fatalf("random timer fired after %s, unexpectedly below its 40ms minimum", elapsed)
				}
				if elapsed > 750*time.Millisecond {
					t.Fatalf("random timer took %s to fire, exceeding the scheduling jitter allowance", elapsed)
				}
			}
			previous = startedAt
		case <-time.After(3 * time.Second):
			t.Fatalf("random scheduler produced only %d of 5 expected timer events", sample)
		}
	}
	latest = manager.Settings()
	latest.HourlyEnabled = false
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("stop random schedule: %v", err)
	}
	if got := calls.Load(); got != 5 {
		t.Fatalf("random scheduler invoked player %d times, want 5", got)
	}
}


// TestSchedulerPauseExpiryAutomaticallyResumes verifies the one-shot schedule
// waits for a timed pause to expire and then observes the configured interval.
func TestSchedulerPauseExpiryAutomaticallyResumes(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.HourlyEnabled = false
	settings.IntervalMilliseconds = 20
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	started := make(chan time.Time, 1)
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		started <- time.Now()
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	const pauseDuration = 140 * time.Millisecond
	pausedAt := time.Now()
	manager.Pause(pauseDuration)
	latest := manager.Settings()
	latest.HourlyEnabled = true
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("enable schedule while paused: %v", err)
	}
	select {
	case actualStart := <-started:
		elapsed := actualStart.Sub(pausedAt)
		if elapsed < pauseDuration {
			t.Fatalf("scheduled playback started after %s, before the %s pause expired", elapsed, pauseDuration)
		}
	case <-time.After(time.Second):
		t.Fatal("scheduler did not resume after the timed pause expired")
	}
	latest = manager.Settings()
	latest.HourlyEnabled = false
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("stop schedule after pause expiry: %v", err)
	}
}

// TestSchedulerRapidIntervalChangesUseLatestDeadline exercises repeated
// settings edits while a live timer is pending. Only the latest configured
// interval should determine the next scheduled playback deadline.
func TestSchedulerRapidIntervalChangesUseLatestDeadline(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.IntervalMilliseconds = 800
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	started := make(chan time.Time, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releasePlayer := func() { releaseOnce.Do(func() { close(release) }) }
	var calls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		calls.Add(1)
		started <- time.Now()
		<-release
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		releasePlayer()
		manager.Close()
	})

	deadline := time.Now().Add(time.Second)
	for manager.State().NextFart == "" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if manager.State().NextFart == "" {
		t.Fatal("scheduler did not publish its initial fixed-interval deadline")
	}
	time.Sleep(35 * time.Millisecond)
	for _, interval := range []int64{600, 350} {
		next := manager.Settings()
		next.IntervalMilliseconds = interval
		if err := manager.UpdateSettings(next); err != nil {
			t.Fatalf("rapid interval update to %dms: %v", interval, err)
		}
		time.Sleep(25 * time.Millisecond)
	}
	next := manager.Settings()
	next.IntervalMilliseconds = 120
	updatedAt := time.Now()
	if err := manager.UpdateSettings(next); err != nil {
		t.Fatalf("final interval update: %v", err)
	}

	select {
	case actualStart := <-started:
		elapsed := actualStart.Sub(updatedAt)
		if elapsed < 90*time.Millisecond {
			t.Fatalf("scheduler fired after %s, earlier than the latest 120ms interval", elapsed)
		}
		if elapsed > 500*time.Millisecond {
			t.Fatalf("scheduler fired after %s, suggesting an obsolete earlier deadline survived the rapid updates", elapsed)
		}
	case <-time.After(time.Second):
		t.Fatal("scheduler did not fire using the latest 120ms interval")
	}

	next = manager.Settings()
	next.HourlyEnabled = false
	if err := manager.UpdateSettings(next); err != nil {
		t.Fatalf("stop schedule after rapid-update test: %v", err)
	}
	releasePlayer()
	if got := calls.Load(); got != 1 {
		t.Fatalf("rapid settings changes caused %d player calls, want exactly one", got)
	}
}


// TestNotifyScheduleClockChangeResetsCurrentInterval verifies a wall-clock,
// timezone or resume notification cancels the outstanding interval and
// starts a fresh wait from the current time rather than firing on the old
// deadline that was calculated before the system transition.
func TestNotifyScheduleClockChangeResetsCurrentInterval(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.IntervalMilliseconds = 900
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	started := make(chan time.Time, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releasePlayer := func() { releaseOnce.Do(func() { close(release) }) }
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		started <- time.Now()
		<-release
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		releasePlayer()
		manager.Close()
	})

	deadline := time.Now().Add(time.Second)
	for manager.State().NextFart == "" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if manager.State().NextFart == "" {
		t.Fatal("scheduler did not publish its initial interval deadline")
	}
	// Move partway through the current interval so that the old deadline
	// would otherwise fire substantially earlier than a fresh 900ms interval.
	time.Sleep(250 * time.Millisecond)
	notifiedAt := time.Now()
	manager.NotifyScheduleClockChange()

	select {
	case actualStart := <-started:
		elapsed := actualStart.Sub(notifiedAt)
		if elapsed < 750*time.Millisecond {
			t.Fatalf("scheduler fired after %s following a clock/resume notification; old deadline may have survived", elapsed)
		}
		if elapsed > 1500*time.Millisecond {
			t.Fatalf("scheduler did not resume within the fresh interval allowance: %s", elapsed)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("scheduler did not fire after recalculating the interval")
	}

	next := manager.Settings()
	next.HourlyEnabled = false
	if err := manager.UpdateSettings(next); err != nil {
		t.Fatalf("disable schedule after clock-change test: %v", err)
	}
	releasePlayer()
}


// TestConcurrentEventNotificationsReserveOnlyOnePlayback verifies a burst of
// identical Windows notifications cannot race past per-trigger debounce and
// reserve multiple playback workers.
func TestConcurrentEventNotificationsReserveOnlyOnePlayback(t *testing.T) {
	const triggerID = config.EventTriggerWindowsStartup
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	settings.EventTriggers[triggerID] = config.EventTriggerSettings{Enabled: true}
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releasePlayer := func() { releaseOnce.Do(func() { close(release) }) }
	var playerCalls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		playerCalls.Add(1)
		entered <- struct{}{}
		<-release
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		releasePlayer()
		manager.Close()
	})

	const concurrentEvents = 32
	start := make(chan struct{})
	var workers sync.WaitGroup
	errs := make(chan error, concurrentEvents)
	for i := 0; i < concurrentEvents; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			errs <- manager.HandleEventTrigger(triggerID)
		}()
	}
	close(start)
	workers.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("duplicate notification should be debounced without a playback error: %v", err)
		}
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("concurrent event burst did not start the single reserved sound")
	}
	if got := playerCalls.Load(); got != 1 {
		t.Fatalf("32 concurrent duplicate events reached the audio player %d times, want 1", got)
	}
}

// TestDifferentEventTriggersRaceForSinglePlaybackSlot verifies independent
// triggers are not cross-debounced, while the core still permits only one
// event-triggered sound to reserve the shared player at a time.
func TestDifferentEventTriggersRaceForSinglePlaybackSlot(t *testing.T) {
	const firstTrigger = config.EventTriggerWindowsStartup
	const secondTrigger = config.EventTriggerSessionLock
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	settings.EventTriggers[firstTrigger] = config.EventTriggerSettings{Enabled: true}
	settings.EventTriggers[secondTrigger] = config.EventTriggerSettings{Enabled: true}
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releasePlayer := func() { releaseOnce.Do(func() { close(release) }) }
	var playerCalls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		playerCalls.Add(1)
		entered <- struct{}{}
		<-release
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		releasePlayer()
		manager.Close()
	})

	start := make(chan struct{})
	results := make(chan error, 2)
	var workers sync.WaitGroup
	for _, id := range []string{firstTrigger, secondTrigger} {
		workers.Add(1)
		go func(triggerID string) {
			defer workers.Done()
			<-start
			results <- manager.HandleEventTrigger(triggerID)
		}(id)
	}
	close(start)
	workers.Wait()
	close(results)

	accepted, busy := 0, 0
	for err := range results {
		switch {
		case err == nil:
			accepted++
		case errors.Is(err, ErrPlaybackBusy):
			busy++
		default:
			t.Errorf("distinct concurrent trigger returned unexpected error: %v", err)
		}
	}
	if accepted != 1 || busy != 1 {
		t.Fatalf("distinct concurrent triggers: accepted=%d busy=%d, want one of each", accepted, busy)
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("the winning event did not reach the player")
	}
	if got := playerCalls.Load(); got != 1 {
		t.Fatalf("distinct trigger race started %d sounds, want 1", got)
	}
}

// TestTriggerSoundChangeDuringPlaybackAppliesToNextEvent proves an active
// player retains its reserved sound snapshot while later trigger settings
// edits take effect on the next accepted event.
func TestTriggerSoundChangeDuringPlaybackAppliesToNextEvent(t *testing.T) {
	const triggerID = config.EventTriggerWindowsStartup
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"default.wav", "latest.wav"} {
		if err := os.WriteFile(filepath.Join(sounds, name), []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	settings := config.Defaults()
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	settings.EventTriggers[triggerID] = config.EventTriggerSettings{Enabled: true, Sound: "default.wav"}
	played := make(chan string, 2)
	releaseFirst := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseFirst) }) }
	var playerCalls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(path string, _ bool) error {
		call := playerCalls.Add(1)
		played <- filepath.Base(path)
		if call == 1 {
			<-releaseFirst
		}
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		release()
		manager.Close()
	})

	if err := manager.HandleEventTrigger(triggerID); err != nil {
		t.Fatalf("initial event was rejected: %v", err)
	}
	select {
	case sound := <-played:
		if sound != "default.wav" {
			t.Fatalf("initial playback used %q, want default.wav", sound)
		}
	case <-time.After(time.Second):
		t.Fatal("initial event did not enter the player")
	}

	latest := manager.Settings()
	trigger := latest.EventTriggers[triggerID]
	trigger.Sound = "latest.wav"
	latest.EventTriggers[triggerID] = trigger
	if err := manager.UpdateSettings(latest); err != nil {
		t.Fatalf("change trigger override while audio is playing: %v", err)
	}
	if !manager.State().Playing {
		t.Fatal("changing settings while audio plays unexpectedly stopped the active sound")
	}
	release()
	deadline := time.Now().Add(time.Second)
	for manager.State().Playing && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if manager.State().Playing {
		t.Fatal("initial playback did not finish after releasing the test player")
	}

	// Isolate the next-reservation setting check from the independent 700 ms
	// duplicate-event debounce window.
	manager.mu.Lock()
	delete(manager.lastTriggerEvent, triggerID)
	manager.mu.Unlock()
	if err := manager.HandleEventTrigger(triggerID); err != nil {
		t.Fatalf("event using changed trigger sound was rejected: %v", err)
	}
	select {
	case sound := <-played:
		if sound != "latest.wav" {
			t.Fatalf("next playback used %q after saved override change, want latest.wav", sound)
		}
	case <-time.After(time.Second):
		t.Fatal("next event did not reach the player")
	}
	if got := playerCalls.Load(); got != 2 {
		t.Fatalf("player was called %d times, want two sequential sounds", got)
	}
}


// TestEverySupportedTriggerDefaultsOffAndHonoursMasterDisable audits the
// complete supported-trigger catalog at the core eligibility boundary.
func TestEverySupportedTriggerDefaultsOffAndHonoursMasterDisable(t *testing.T) {
	settings := config.Defaults()
	tests := []struct {
		id   string
		kind string
		key  string
		enable func(*config.Settings)
	}{
		{id: config.EventTriggerKeyboard, kind: "keyboard", key: "F8",
			enable: func(s *config.Settings) { s.KeyboardEnabled = true }},
		{id: config.EventTriggerMouse, kind: "mouse", key: "left",
			enable: func(s *config.Settings) { s.MouseEnabled = true }},
		{id: config.EventTriggerWindowsStartup, kind: "event", key: config.EventTriggerWindowsStartup},
		{id: config.EventTriggerManualLaunch, kind: "event", key: config.EventTriggerManualLaunch},
		{id: config.EventTriggerUserSignIn, kind: "event", key: config.EventTriggerUserSignIn},
		{id: config.EventTriggerSessionUnlock, kind: "event", key: config.EventTriggerSessionUnlock},
		{id: config.EventTriggerSessionLock, kind: "event", key: config.EventTriggerSessionLock},
		{id: config.EventTriggerSessionEnding, kind: "event", key: config.EventTriggerSessionEnding},
		{id: config.EventTriggerIdle, kind: "event", key: config.EventTriggerIdle},
		{id: config.EventTriggerActivityResumed, kind: "event", key: config.EventTriggerActivityResumed},
		{id: config.EventTriggerApplicationStart, kind: "event", key: config.EventTriggerApplicationStart},
		{id: config.EventTriggerApplicationExit, kind: "event", key: config.EventTriggerApplicationExit},
	}
	if len(settings.EventTriggers) != len(tests) {
		t.Fatalf("default trigger map has %d entries, expected %d", len(settings.EventTriggers), len(tests))
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			if inputTriggerEnabled(settings, test.kind, test.key) {
				t.Fatal("trigger should be disabled in default settings")
			}
			if !settings.EventTriggers[test.id].Enabled && (test.id == config.EventTriggerKeyboard && settings.KeyboardEnabled ||
				test.id == config.EventTriggerMouse && settings.MouseEnabled) {
				t.Fatal("typed keyboard/mouse state is inconsistent with its dedicated setting")
			}
			enabled := config.Defaults()
			if test.enable != nil {
				test.enable(&enabled)
			}
			if test.kind == "event" {
				trigger := enabled.EventTriggers[test.id]
				trigger.Enabled = true
				enabled.EventTriggers[test.id] = trigger
			}
			enabled.MigrateEventTriggers()
			if !inputTriggerEnabled(enabled, test.kind, test.key) {
				t.Fatal("explicitly opted-in trigger was not eligible")
			}
			enabled.Enabled = false
			if inputTriggerEnabled(enabled, test.kind, test.key) {
				t.Fatal("master disable did not override trigger opt-in")
			}
		})
	}
}

func TestEveryTypedTriggerHasDistinctActivityLabel(t *testing.T) {
	tests := []struct {
		id   string
		want string
	}{
		{config.EventTriggerKeyboard, "Keyboard"},
		{config.EventTriggerMouse, "Mouse"},
		{config.EventTriggerWindowsStartup, "Windows startup"},
		{config.EventTriggerManualLaunch, "Manual application launch"},
		{config.EventTriggerUserSignIn, "Windows user sign-in"},
		{config.EventTriggerSessionUnlock, "Windows session unlock"},
		{config.EventTriggerSessionLock, "Windows session lock"},
		{config.EventTriggerSessionEnding, "Windows session ending"},
		{config.EventTriggerIdle, "Computer idle"},
		{config.EventTriggerActivityResumed, "Activity resumed"},
		{config.EventTriggerApplicationStart, "Selected application started"},
		{config.EventTriggerApplicationExit, "Selected application exited"},
	}
	seen := make(map[string]string, len(tests))
	for _, test := range tests {
		got := eventTriggerActivityLabel(test.id)
		if got != test.want {
			t.Errorf("eventTriggerActivityLabel(%q)=%q, want %q", test.id, got, test.want)
		}
		if previous, exists := seen[got]; exists {
			t.Errorf("trigger IDs %q and %q share the same Activity label %q", previous, test.id, got)
		}
		seen[got] = test.id
	}
	if got := eventTriggerActivityLabel("unknown-trigger"); got != "System event" {
		t.Fatalf("unknown trigger label=%q, want generic safe fallback", got)
	}
}

func TestEverySupportedTriggerDispatchesWithExpectedActivityAttribution(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	settings.KeyboardEnabled = true
	settings.MouseEnabled = true
	for id, trigger := range settings.EventTriggers {
		trigger.Enabled = id != config.EventTriggerKeyboard && id != config.EventTriggerMouse
		settings.EventTriggers[id] = trigger
	}
	type triggerCase struct {
		id     string
		source string
		label  string
		run    func(*Manager) error
	}
	tests := []triggerCase{
		{id: config.EventTriggerKeyboard, source: "keyboard", label: "Keyboard · F8",
			run: func(m *Manager) error { m.HandleInput("keyboard", "F8", ""); return nil }},
		{id: config.EventTriggerMouse, source: "mouse", label: "Mouse · left",
			run: func(m *Manager) error { m.HandleInput("mouse", "left", ""); return nil }},
		{id: config.EventTriggerWindowsStartup, source: "system", label: "Windows startup",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerWindowsStartup) }},
		{id: config.EventTriggerManualLaunch, source: "system", label: "Manual application launch",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerManualLaunch) }},
		{id: config.EventTriggerUserSignIn, source: "system", label: "Windows user sign-in",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerUserSignIn) }},
		{id: config.EventTriggerSessionUnlock, source: "system", label: "Windows session unlock",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerSessionUnlock) }},
		{id: config.EventTriggerSessionLock, source: "system", label: "Windows session lock",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerSessionLock) }},
		{id: config.EventTriggerSessionEnding, source: "system", label: "Windows session ending",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerSessionEnding) }},
		{id: config.EventTriggerIdle, source: "system", label: "Computer idle",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerIdle) }},
		{id: config.EventTriggerActivityResumed, source: "system", label: "Activity resumed",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerActivityResumed) }},
		{id: config.EventTriggerApplicationStart, source: "system", label: "Selected application started",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerApplicationStart) }},
		{id: config.EventTriggerApplicationExit, source: "system", label: "Selected application exited",
			run: func(m *Manager) error { return m.HandleEventTrigger(config.EventTriggerApplicationExit) }},
	}

	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	for index, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			manager.mu.Lock()
			delete(manager.lastTriggerEvent, test.id)
			manager.mu.Unlock()
			before := manager.State().TotalFarts
			if err := test.run(manager); err != nil {
				t.Fatalf("dispatch: %v", err)
			}
			deadline := time.Now().Add(time.Second)
			for manager.State().TotalFarts == before && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			state := manager.State()
			if state.TotalFarts != before+1 {
				t.Fatalf("trigger completed %d playbacks (total=%d), want exactly one", state.TotalFarts-before, state.TotalFarts)
			}
			found := false
			for _, event := range state.Events {
				if event.Result == "completed" && event.Source == test.source && event.Trigger == test.label {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("completed playback Activity lacks expected attribution source=%q trigger=%q: %#v",
					test.source, test.label, state.Events)
			}
		})
		if index < len(tests)-1 {
			// The next subtest is an independent trigger; give the worker a
			// short gap so its reservation and completion are fully settled.
			time.Sleep(5 * time.Millisecond)
		}
	}
}


// TestFastUserSwitchLockUnlockTransitionsAreDistinctAndDebounced models the
// old-session lock and new-session unlock notifications produced by Fast User
// Switching. Each transition is delivered once, while duplicate WTS messages
// for the same transition cannot create a second sound.
func TestFastUserSwitchLockUnlockTransitionsAreDistinctAndDebounced(t *testing.T) {
	dir := t.TempDir()
	sounds := filepath.Join(dir, "sounds")
	if err := os.MkdirAll(sounds, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sounds, "default.wav"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := config.Defaults()
	settings.CooldownSeconds = 0
	settings.MaxPerHour = 0
	for _, id := range []string{config.EventTriggerSessionLock, config.EventTriggerSessionUnlock} {
		trigger := settings.EventTriggers[id]
		trigger.Enabled = true
		settings.EventTriggers[id] = trigger
	}
	var playerCalls atomic.Int32
	manager, err := New(filepath.Join(dir, "settings.json"), sounds, "test", settings, func(string, bool) error {
		playerCalls.Add(1)
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	waitForTotal := func(want uint64) {
		t.Helper()
		deadline := time.Now().Add(time.Second)
		for manager.State().TotalFarts < want && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if got := manager.State().TotalFarts; got != want {
			t.Fatalf("completed playback count=%d, want %d", got, want)
		}
	}

	// Old Windows session receives its lock transition.
	if err := manager.HandleEventTrigger(config.EventTriggerSessionLock); err != nil {
		t.Fatalf("session-lock event: %v", err)
	}
	waitForTotal(1)
	// A duplicate lock notification is ignored, but a distinct unlock
	// transition from the newly active session must not be cross-debounced.
	if err := manager.HandleEventTrigger(config.EventTriggerSessionLock); err != nil {
		t.Fatalf("duplicate session-lock event: %v", err)
	}
	if err := manager.HandleEventTrigger(config.EventTriggerSessionUnlock); err != nil {
		t.Fatalf("session-unlock event was cross-debounced: %v", err)
	}
	waitForTotal(2)

	if err := manager.HandleEventTrigger(config.EventTriggerSessionUnlock); err != nil {
		t.Fatalf("duplicate session-unlock event: %v", err)
	}
	time.Sleep(35 * time.Millisecond)
	if got := manager.State().TotalFarts; got != 2 {
		t.Fatalf("duplicate Fast User Switching notifications produced %d playbacks, want exactly 2", got)
	}
	if got := playerCalls.Load(); got != 2 {
		t.Fatalf("audio backend called %d times, want exactly 2", got)
	}
}
