//go:build windows

package windows

import (
	"testing"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
)

func TestTintFadeStepsHandlesZeroAndShortDurations(t *testing.T) {
	tests := []struct {
		duration int
		want     int
	}{
		{duration: -1, want: 0},
		{duration: 0, want: 0},
		{duration: 1, want: 1},
		{duration: 5, want: 5},
		{duration: 12, want: 12},
		{duration: 13, want: 12},
		{duration: 1_000, want: 12},
	}
	for _, tt := range tests {
		if got := tintFadeSteps(tt.duration); got != tt.want {
			t.Errorf("tintFadeSteps(%d) = %d, want %d", tt.duration, got, tt.want)
		}
	}
}

func TestTintFadeDelaysSumToRequestedDuration(t *testing.T) {
	for _, duration := range []int{1, 2, 5, 12, 13, 100, 1_000, 10_000} {
		steps := tintFadeSteps(duration)
		total := 0
		for frame := 0; frame < steps; frame++ {
			delay := tintFadeDelay(duration, steps, frame)
			if delay < 0 {
				t.Fatalf("duration %d produced negative frame delay %d", duration, delay)
			}
			total += delay
		}
		if total != duration {
			t.Errorf("duration %d was split into %dms, want exactly %dms", duration, total, duration)
		}
	}
}

func TestTintFadeAlphaIncludesExactEndpointsAndIsMonotonic(t *testing.T) {
	for _, direction := range []struct {
		name string
		from byte
		to   byte
	}{
		{name: "fade in", from: 0, to: 180},
		{name: "fade out", from: 180, to: 0},
	} {
		t.Run(direction.name, func(t *testing.T) {
			const steps = 12
			if got := tintFadeAlpha(direction.from, direction.to, 0, steps); got != direction.from {
				t.Fatalf("first frame alpha = %d, want %d", got, direction.from)
			}
			previous := direction.from
			for frame := 1; frame <= steps; frame++ {
				got := tintFadeAlpha(direction.from, direction.to, frame, steps)
				if direction.to >= direction.from && got < previous {
					t.Fatalf("fade-in alpha decreased from %d to %d at frame %d", previous, got, frame)
				}
				if direction.to < direction.from && got > previous {
					t.Fatalf("fade-out alpha increased from %d to %d at frame %d", previous, got, frame)
				}
				previous = got
			}
			if previous != direction.to {
				t.Fatalf("final frame alpha = %d, want %d", previous, direction.to)
			}
		})
	}
}

func TestTintFadeDelayRejectsInvalidFrame(t *testing.T) {
	for _, frame := range []int{-1, 12} {
		if got := tintFadeDelay(100, 12, frame); got != 0 {
			t.Errorf("invalid frame %d produced delay %d, want 0", frame, got)
		}
	}
}


func TestDisablingTintInvalidatesTheActiveOverlayGeneration(t *testing.T) {
	generation := tintGeneration.Load()
	if !tintGenerationCurrent(generation) {
		t.Fatal("new generation should initially be current")
	}

	enabled := config.Defaults()
	enabled.TintEnabled = true
	UpdateTintSettings(enabled)
	if !tintGenerationCurrent(generation) {
		t.Fatal("an enabled tint setting should not cancel the current overlay")
	}

	disabled := enabled
	disabled.TintEnabled = false
	UpdateTintSettings(disabled)
	if tintGenerationCurrent(generation) {
		t.Fatal("disabling tint did not invalidate the active overlay generation")
	}

	// Re-enabling permits new overlays but must not revive the old generation.
	UpdateTintSettings(enabled)
	if tintGenerationCurrent(generation) {
		t.Fatal("re-enabling tint revived a previously cancelled overlay")
	}
}

func TestTintDelayStopsPromptlyWhenDisabled(t *testing.T) {
	generation := tintGeneration.Load()
	disabled := config.Defaults()
	disabled.TintEnabled = false

	go func() {
		time.Sleep(15 * time.Millisecond)
		UpdateTintSettings(disabled)
	}()

	started := time.Now()
	if waitTintDelay(generation, 2_000) {
		t.Fatal("tint delay continued after the generation was cancelled")
	}
	if elapsed := time.Since(started); elapsed > 500*time.Millisecond {
		t.Fatalf("tint cancellation took %s to observe; want under 500ms", elapsed)
	}
}


func TestTintOverlayUsesLatestSettingsSnapshot(t *testing.T) {
	latest := config.Defaults()
	latest.TintEnabled = false
	latest.TintOpacity = 0
	latest.TintColour = "#123456"
	UpdateTintSettings(latest)

	stalePlaybackSettings := config.Defaults()
	stalePlaybackSettings.TintEnabled = true
	stalePlaybackSettings.TintOpacity = 20
	stalePlaybackSettings.TintColour = "#abcdef"

	got := tintSettingsForRequest(stalePlaybackSettings)
	if got.TintEnabled || got.TintOpacity != 0 || got.TintColour != latest.TintColour {
		t.Fatalf("tint request used stale playback settings %+v instead of latest settings %+v", got, latest)
	}
}
