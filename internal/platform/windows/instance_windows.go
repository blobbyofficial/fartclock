//go:build windows

package windows

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	instanceKernel32 = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutex  = instanceKernel32.NewProc("CreateMutexW")
	procCloseMutex   = instanceKernel32.NewProc("CloseHandle")
)

const errorAlreadyExists = syscall.Errno(183)

var ErrAlreadyRunning = errors.New("FartClock is already running")

// AcquireSingleInstance uses the same named mutex declared by the installer.
// The mutex is not a concealment mechanism: it only prevents duplicate tray apps.
func AcquireSingleInstance() (func(), error) {
	name, err := syscall.UTF16PtrFromString("FartClock.SingleInstance")
	if err != nil {
		return nil, err
	}
	handle, _, callErr := procCreateMutex.Call(0, 0, uintptr(unsafePointer(name)))
	runtime.KeepAlive(name)
	if handle == 0 {
		if callErr != syscall.Errno(0) {
			return nil, callErr
		}
		return nil, errors.New("could not create the single-instance mutex")
	}
	if callErr == errorAlreadyExists {
		procCloseMutex.Call(handle)
		return nil, ErrAlreadyRunning
	}
	return func() { procCloseMutex.Call(handle) }, nil
}

// AcquireVillainSingleInstance allows the host and its separate controller
// application to run side-by-side on the same Windows user session.
func AcquireVillainSingleInstance() (func(), error) {
	return acquireNamedInstance("FartClock.Villain.SingleInstance")
}

func acquireNamedInstance(mutexName string) (func(), error) {
	name, err := syscall.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, err
	}
	handle, _, callErr := procCreateMutex.Call(0, 0, uintptr(unsafePointer(name)))
	runtime.KeepAlive(name)
	if handle == 0 {
		if callErr != syscall.Errno(0) {
			return nil, callErr
		}
		return nil, errors.New("could not create the single-instance mutex")
	}
	if callErr == errorAlreadyExists {
		procCloseMutex.Call(handle)
		return nil, ErrAlreadyRunning
	}
	return func() { procCloseMutex.Call(handle) }, nil
}

// unsafePointer is isolated here to keep syscall pointer conversions explicit.
func unsafePointer(p *uint16) uintptr { return uintptr(unsafe.Pointer(p)) }
