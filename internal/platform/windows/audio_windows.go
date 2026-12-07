//go:build windows

package windows

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	winmm                = syscall.NewLazyDLL("winmm.dll")
	procPlaySound        = winmm.NewProc("PlaySoundW")
	ole32                = syscall.NewLazyDLL("ole32.dll")
	procCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	procCoUninitialize   = ole32.NewProc("CoUninitialize")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	clsidMMDeviceEnumerator = guid{0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidMMDeviceEnumerator   = guid{0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidAudioEndpointVolume  = guid{0x5CDF2C82, 0x841E, 0x4546, [8]byte{0x97, 0x22, 0x0C, 0xF7, 0x40, 0x78, 0x22, 0x9A}}
)

const (
	clsctxAll    = 23
	eRender      = 0
	eConsole     = 0
	sndSync      = 0
	sndFilename  = 0x00020000
	sndNoDefault = 0x00000002
	sndNoStop    = 0x00000010
)

func playSoundFile(path *uint16, flags uintptr) error {
	ok, _, callErr := procPlaySound.Call(uintptr(unsafe.Pointer(path)), 0, flags)
	if ok != 0 {
		return nil
	}
	if callErr != syscall.Errno(0) {
		return callErr
	}
	return errors.New("Windows could not play this WAV file")
}

// PlayWAV only changes the Windows master endpoint when it was muted. The
// original scalar volume and mute state are restored after synchronous playback.
func PlayWAV(path string, volumeProtection bool) error {
	return playWAV(path, volumeProtection, playSoundFile)
}

// playWAV accepts the native playback function as a dependency so the Windows
// flag and error handling can be tested without mutating package-global state.
func playWAV(path string, volumeProtection bool, playSound func(*uint16, uintptr) error) error {
	return playWAVWithEndpoint(path, volumeProtection, playSound, getEndpointState, setEndpointVolume, setEndpointMute)
}

// playWAVWithEndpoint keeps endpoint operations injectable so restoration and
// failure paths can be tested without changing the machine's real audio state.
func playWAVWithEndpoint(
	path string,
	volumeProtection bool,
	playSound func(*uint16, uintptr) error,
	getState func() (muted bool, volume float32, endpoint uintptr, release func(), ready bool),
	setVolume func(uintptr, float32) error,
	setMute func(uintptr, bool) error,
) error {
	if playSound == nil {
		return errors.New("Windows audio playback is unavailable")
	}
	if volumeProtection && (getState == nil || setVolume == nil || setMute == nil) {
		return errors.New("Windows mute protection is unavailable")
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	play := func() error {
		err := playSound(p, sndFilename|sndNoDefault|sndNoStop|sndSync)
		runtime.KeepAlive(p)
		return err
	}
	if !volumeProtection {
		return play()
	}

	// COM interfaces must be used and released on the same OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	muted, volume, endpoint, release, ready := getState()
	if release != nil {
		defer release()
	}
	if !ready || endpoint == 0 {
		return errors.New("could not inspect the default Windows playback device; audio was not played because mute protection could not be verified")
	}
	if !muted {
		// Do not touch volume or mute state when the device was not muted.
		return play()
	}

	// Always attempt both parts of restoration. A failed volume call must not
	// prevent the mute state being restored, and vice versa.
	restore := func() error {
		return errors.Join(
			setVolume(endpoint, volume),
			setMute(endpoint, muted),
		)
	}

	if err := setVolume(endpoint, 0.5); err != nil {
		return errors.Join(fmt.Errorf("temporarily set playback volume: %w", err), restore())
	}
	if err := setMute(endpoint, false); err != nil {
		return errors.Join(fmt.Errorf("temporarily unmute playback device: %w", err), restore())
	}

	playErr := play()
	restoreErr := restore()
	if restoreErr != nil {
		restoreErr = fmt.Errorf("restore original Windows audio state: %w", restoreErr)
	}
	return errors.Join(playErr, restoreErr)
}

func getEndpointState() (muted bool, volume float32, endpoint uintptr, release func(), ready bool) {
	volume = 1
	hr, _, _ := procCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
	if int32(hr) < 0 {
		return false, 1, 0, func() {}, false
	}
	release = func() {
		if endpoint != 0 {
			releaseCOM(endpoint)
		}
		procCoUninitialize.Call()
	}
	var enumerator uintptr
	hr, _, _ = procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, clsctxAll, uintptr(unsafe.Pointer(&iidMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enumerator)))
	if int32(hr) < 0 || enumerator == 0 {
		release()
		return false, 1, 0, func() {}, false
	}
	var device uintptr
	hrv, _, _ := syscall.SyscallN(comMethod(enumerator, 4), enumerator, eRender, eConsole, uintptr(unsafe.Pointer(&device)))
	releaseCOM(enumerator)
	if int32(hrv) < 0 || device == 0 {
		release()
		return false, 1, 0, func() {}, false
	}
	var ep uintptr
	hr, _, _ = syscall.SyscallN(comMethod(device, 3), device, uintptr(unsafe.Pointer(&iidAudioEndpointVolume)), clsctxAll, 0, uintptr(unsafe.Pointer(&ep)))
	releaseCOM(device)
	if int32(hr) < 0 || ep == 0 {
		release()
		return false, 1, 0, func() {}, false
	}
	var scalar float32
	var mute int32
	hr, _, _ = syscall.SyscallN(comMethod(ep, 9), ep, uintptr(unsafe.Pointer(&scalar)))
	if int32(hr) < 0 {
		releaseCOM(ep)
		release()
		return false, 1, 0, func() {}, false
	}
	hr, _, _ = syscall.SyscallN(comMethod(ep, 15), ep, uintptr(unsafe.Pointer(&mute)))
	if int32(hr) < 0 {
		releaseCOM(ep)
		release()
		return false, 1, 0, func() {}, false
	}
	return mute != 0, scalar, ep, release, true
}

func setEndpointVolume(endpoint uintptr, scalar float32) error {
	hr, _, _ := syscall.SyscallN(comMethod(endpoint, 7), endpoint, uintptr(unsafe.Pointer(&scalar)), 0)
	runtime.KeepAlive(&scalar)
	if int32(hr) < 0 {
		return syscall.Errno(uintptr(hr))
	}
	return nil
}
func setEndpointMute(endpoint uintptr, muted bool) error {
	var v int32
	if muted {
		v = 1
	}
	hr, _, _ := syscall.SyscallN(comMethod(endpoint, 14), endpoint, uintptr(v), 0)
	if int32(hr) < 0 {
		return syscall.Errno(uintptr(hr))
	}
	return nil
}
func comMethod(obj uintptr, index int) uintptr {
	table := *(*uintptr)(unsafe.Pointer(obj))
	methods := unsafe.Slice((*uintptr)(unsafe.Pointer(table)), index+1)
	return methods[index]
}
func releaseCOM(obj uintptr) {
	if obj == 0 {
		return
	}
	_, _, _ = syscall.SyscallN(comMethod(obj, 2), obj)
}
