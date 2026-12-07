//go:build windows

package windows

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestPlayWAVDoesNotInterruptAnActiveSound(t *testing.T) {
	var gotFlags uintptr
	calls := 0
	fakePlaySound := func(_ *uint16, flags uintptr) error {
		calls++
		gotFlags = flags
		return nil
	}

	path := filepath.Join(t.TempDir(), "test.wav")
	if err := playWAV(path, false, fakePlaySound); err != nil {
		t.Fatalf("PlayWAV returned an error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("native playback wrapper called %d times, want 1", calls)
	}
	if gotFlags&sndNoStop == 0 {
		t.Fatalf("PlaySound flags %#x do not include SND_NOSTOP", gotFlags)
	}
	if gotFlags&(sndFilename|sndNoDefault) != sndFilename|sndNoDefault {
		t.Fatalf("PlaySound flags %#x are missing the expected filename/default flags", gotFlags)
	}
	if gotFlags&0x00000001 != 0 {
		t.Fatalf("PlaySound flags %#x unexpectedly request asynchronous playback", gotFlags)
	}
}


func TestPlayWAVReturnsNativePlaybackFailure(t *testing.T) {
	expected := errors.New("simulated WinMM failure")
	err := playWAV(filepath.Join(t.TempDir(), "test.wav"), false, func(_ *uint16, _ uintptr) error {
		return expected
	})
	if !errors.Is(err, expected) {
		t.Fatalf("playWAV error = %v, want original playback error %v", err, expected)
	}
}

func TestPlayWAVRejectsNilNativePlaybackFunction(t *testing.T) {
	if err := playWAV(filepath.Join(t.TempDir(), "test.wav"), false, nil); err == nil {
		t.Fatal("playWAV should reject a nil native playback function")
	}
}
