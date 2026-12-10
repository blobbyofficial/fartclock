//go:build windows

package windows

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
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


func TestPlayWAVRestoresMutedEndpointAfterSuccessfulPlayback(t *testing.T) {
	var actions []string
	getState := func() (bool, float32, uintptr, func(), bool) {
		actions = append(actions, "inspect")
		return true, 0.23, 42, func() { actions = append(actions, "release") }, true
	}
	setVolume := func(_ uintptr, volume float32) error {
		actions = append(actions, fmt.Sprintf("volume:%0.2f", volume))
		return nil
	}
	setMute := func(_ uintptr, muted bool) error {
		actions = append(actions, fmt.Sprintf("mute:%t", muted))
		return nil
	}
	play := func(_ *uint16, _ uintptr) error {
		actions = append(actions, "play")
		return nil
	}

	err := playWAVWithEndpoint(filepath.Join(t.TempDir(), "test.wav"), true, play, getState, setVolume, setMute)
	if err != nil {
		t.Fatalf("playWAVWithEndpoint returned an error: %v", err)
	}

	want := []string{"inspect", "volume:0.50", "mute:false", "play", "volume:0.23", "mute:true", "release"}
	if !reflect.DeepEqual(actions, want) {
		t.Fatalf("audio operations = %v, want %v", actions, want)
	}
}

func TestPlayWAVReportsPlaybackAndBothRestorationFailures(t *testing.T) {
	playErr := errors.New("simulated playback failure")
	volumeErr := errors.New("simulated volume restoration failure")
	muteErr := errors.New("simulated mute restoration failure")
	volumeCalls := 0
	muteCalls := 0

	err := playWAVWithEndpoint(
		filepath.Join(t.TempDir(), "test.wav"),
		true,
		func(_ *uint16, _ uintptr) error { return playErr },
		func() (bool, float32, uintptr, func(), bool) { return true, 0.31, 7, nil, true },
		func(_ uintptr, _ float32) error {
			volumeCalls++
			if volumeCalls == 2 {
				return volumeErr
			}
			return nil
		},
		func(_ uintptr, muted bool) error {
			muteCalls++
			if muted && muteCalls == 2 {
				return muteErr
			}
			return nil
		},
	)
	for _, expected := range []error{playErr, volumeErr, muteErr} {
		if !errors.Is(err, expected) {
			t.Errorf("returned error %v does not contain %v", err, expected)
		}
	}
	if volumeCalls != 2 || muteCalls != 2 {
		t.Fatalf("restoration calls: volume=%d mute=%d, want both attempted twice", volumeCalls, muteCalls)
	}
}

func TestPlayWAVAttemptsRestorationWhenTemporaryVolumeChangeFails(t *testing.T) {
	setupErr := errors.New("temporary volume change failed")
	restoreErr := errors.New("volume restoration failed")
	volumeCalls := 0
	muteCalls := 0
	playCalls := 0

	err := playWAVWithEndpoint(
		filepath.Join(t.TempDir(), "test.wav"),
		true,
		func(_ *uint16, _ uintptr) error {
			playCalls++
			return nil
		},
		func() (bool, float32, uintptr, func(), bool) { return true, 0.41, 9, nil, true },
		func(_ uintptr, _ float32) error {
			volumeCalls++
			if volumeCalls == 1 {
				return setupErr
			}
			return restoreErr
		},
		func(_ uintptr, muted bool) error {
			muteCalls++
			if !muted {
				t.Error("device should not be unmuted after temporary volume setup failed")
			}
			return nil
		},
	)

	if !errors.Is(err, setupErr) || !errors.Is(err, restoreErr) {
		t.Fatalf("returned error %v does not retain setup and restoration failures", err)
	}
	if playCalls != 0 {
		t.Fatalf("playback called %d times after volume setup failed, want 0", playCalls)
	}
	if volumeCalls != 2 || muteCalls != 1 {
		t.Fatalf("restoration calls: volume=%d mute=%d, want volume restore and mute restore", volumeCalls, muteCalls)
	}
}

func TestPlayWAVDoesNotChangeAnAlreadyUnmutedEndpoint(t *testing.T) {
	volumeCalls := 0
	muteCalls := 0
	playCalls := 0
	released := false

	err := playWAVWithEndpoint(
		filepath.Join(t.TempDir(), "test.wav"),
		true,
		func(_ *uint16, _ uintptr) error {
			playCalls++
			return nil
		},
		func() (bool, float32, uintptr, func(), bool) {
			return false, 0.42, 11, func() { released = true }, true
		},
		func(_ uintptr, _ float32) error {
			volumeCalls++
			return nil
		},
		func(_ uintptr, _ bool) error {
			muteCalls++
			return nil
		},
	)

	if err != nil {
		t.Fatalf("playWAVWithEndpoint returned an error: %v", err)
	}
	if playCalls != 1 || volumeCalls != 0 || muteCalls != 0 || !released {
		t.Fatalf("calls: play=%d volume=%d mute=%d released=%t; want 1, 0, 0, true", playCalls, volumeCalls, muteCalls, released)
	}
}


func TestPlayWAVAttemptsBothRestoresWhenTemporaryUnmuteFails(t *testing.T) {
	unmuteErr := errors.New("temporary unmute failed")
	volumeRestoreErr := errors.New("volume restore failed")
	muteRestoreErr := errors.New("mute restore failed")
	volumeCalls := 0
	muteCalls := 0
	playCalls := 0

	err := playWAVWithEndpoint(
		filepath.Join(t.TempDir(), "test.wav"),
		true,
		func(_ *uint16, _ uintptr) error {
			playCalls++
			return nil
		},
		func() (bool, float32, uintptr, func(), bool) { return true, 0.37, 12, nil, true },
		func(_ uintptr, _ float32) error {
			volumeCalls++
			if volumeCalls == 2 {
				return volumeRestoreErr
			}
			return nil
		},
		func(_ uintptr, muted bool) error {
			muteCalls++
			if !muted {
				return unmuteErr
			}
			return muteRestoreErr
		},
	)

	for _, expected := range []error{unmuteErr, volumeRestoreErr, muteRestoreErr} {
		if !errors.Is(err, expected) {
			t.Errorf("returned error %v does not contain %v", err, expected)
		}
	}
	if playCalls != 0 {
		t.Fatalf("playback called %d times after unmute failed, want 0", playCalls)
	}
	if volumeCalls != 2 || muteCalls != 2 {
		t.Fatalf("restoration calls: volume=%d mute=%d, want both original values restored", volumeCalls, muteCalls)
	}
}

func TestPlayWAVFailsClosedWhenEndpointStateCannotBeRead(t *testing.T) {
	playCalls := 0
	released := false
	err := playWAVWithEndpoint(
		filepath.Join(t.TempDir(), "test.wav"),
		true,
		func(_ *uint16, _ uintptr) error {
			playCalls++
			return nil
		},
		func() (bool, float32, uintptr, func(), bool) {
			return false, 1, 0, func() { released = true }, false
		},
		func(_ uintptr, _ float32) error { return nil },
		func(_ uintptr, _ bool) error { return nil },
	)
	if err == nil {
		t.Fatal("playback should fail when the default endpoint state cannot be inspected")
	}
	if playCalls != 0 || !released {
		t.Fatalf("play calls=%d, endpoint released=%t; want no playback and release", playCalls, released)
	}
}


func TestPlayWAVFailsClosedWhenEndpointHandleIsZero(t *testing.T) {
	playCalls := 0
	released := false
	err := playWAVWithEndpoint(
		filepath.Join(t.TempDir(), "test.wav"),
		true,
		func(_ *uint16, _ uintptr) error {
			playCalls++
			return nil
		},
		func() (bool, float32, uintptr, func(), bool) {
			return false, 1, 0, func() { released = true }, true
		},
		func(_ uintptr, _ float32) error { return nil },
		func(_ uintptr, _ bool) error { return nil },
	)
	if err == nil {
		t.Fatal("playback should fail when the endpoint handle is zero")
	}
	if playCalls != 0 || !released {
		t.Fatalf("play calls=%d, endpoint released=%t; want no playback and release", playCalls, released)
	}
}
