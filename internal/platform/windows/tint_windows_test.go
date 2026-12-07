//go:build windows

package windows

import "testing"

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
