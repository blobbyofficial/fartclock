//go:build windows

package windows

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	startupAdvapi32    = syscall.NewLazyDLL("advapi32.dll")
	procRegCreateKeyEx = startupAdvapi32.NewProc("RegCreateKeyExW")
	procRegOpenKeyEx   = startupAdvapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueEx = startupAdvapi32.NewProc("RegQueryValueExW")
	procRegSetValueEx  = startupAdvapi32.NewProc("RegSetValueExW")
	procRegDeleteValue = startupAdvapi32.NewProc("RegDeleteValueW")
	procRegCloseKey    = startupAdvapi32.NewProc("RegCloseKey")
	startupMu          sync.Mutex
)

const (
	hkeyCurrentUser = 0x80000001
	keySetValue     = 0x0002
	keyQueryValue   = 0x0001
	regSZ           = 1
	errorFileNotFound syscall.Errno = 2
)

const (
	startupRunSubkey = `Software\Microsoft\Windows\CurrentVersion\Run`
	startupValueName = "FartClock"
	villainStartupValueName = "FartClock Villain"
)

// StartupEnabled reports whether this Windows user has FartClock registered
// to launch at sign-in. The ordinary Run entry remains visible in Windows.
func StartupEnabled() (bool, error) {
	startupMu.Lock()
	defer startupMu.Unlock()
	return startupEntryExists(startupValueName)
}

// SetStartupEnabled changes only FartClock's per-user Run value. It does not
// alter other applications' startup entries or require administrator rights.
func SetStartupEnabled(enabled bool) error {
	startupMu.Lock()
	defer startupMu.Unlock()
	return setStartupEnabledLocked(enabled)
}

// VillainStartupEnabled reports Villain's independent per-user startup entry.
// It deliberately does not read the Victim application's Run value.
func VillainStartupEnabled() (bool, error) {
	startupMu.Lock()
	defer startupMu.Unlock()
	return startupEntryExists(villainStartupValueName)
}

// SetVillainStartupEnabled changes only Villain's per-user Run value.
func SetVillainStartupEnabled(enabled bool) error {
	startupMu.Lock()
	defer startupMu.Unlock()
	return setStartupEnabledForLocked(villainStartupValueName, enabled)
}

// ToggleStartupEnabled atomically flips the saved per-user startup preference.
func ToggleStartupEnabled() (bool, error) {
	startupMu.Lock()
	defer startupMu.Unlock()
	enabled, err := startupEntryExists(startupValueName)
	if err != nil {
		return false, err
	}
	next := !enabled
	if err := setStartupEnabledLocked(next); err != nil {
		return enabled, err
	}
	return next, nil
}

func setStartupEnabledLocked(enabled bool) error {
	return setStartupEnabledForLocked(startupValueName, enabled)
}

func setStartupEnabledForLocked(valueName string, enabled bool) error {
	if !enabled {
		return deleteStartupEntry(valueName)
	}
	executable, err := os.Executable()
	if err != nil {
		return errors.New("could not locate the FartClock executable: " + err.Error())
	}
	return setStartupEntry(valueName, startupCommand(executable))
}

func startupCommand(executable string) string {
	return `"` + filepath.Clean(executable) + `" --background`
}

func startupEntryExists(valueName string) (bool, error) {
	subkey, err := syscall.UTF16PtrFromString(startupRunSubkey)
	if err != nil { return false, err }
	name, err := syscall.UTF16PtrFromString(valueName)
	if err != nil { return false, err }
	var key uintptr
	result, _, _ := procRegOpenKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subkey)), 0, keyQueryValue, uintptr(unsafe.Pointer(&key)))
	runtime.KeepAlive(subkey)
	if result == uintptr(errorFileNotFound) { return false, nil }
	if result != 0 { return false, syscall.Errno(result) }
	defer procRegCloseKey.Call(key)
	var dataSize uint32
	result, _, _ = procRegQueryValueEx.Call(key, uintptr(unsafe.Pointer(name)), 0, 0, 0, uintptr(unsafe.Pointer(&dataSize)))
	runtime.KeepAlive(name)
	if result == uintptr(errorFileNotFound) { return false, nil }
	if result != 0 { return false, syscall.Errno(result) }
	return true, nil
}

func setStartupEntry(valueName, command string) error {
	subkey, err := syscall.UTF16PtrFromString(startupRunSubkey)
	if err != nil { return err }
	name, err := syscall.UTF16PtrFromString(valueName)
	if err != nil { return err }
	valueBuffer, err := syscall.UTF16FromString(command)
	if err != nil { return err }
	var key uintptr
	result, _, _ := procRegCreateKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subkey)), 0, 0, 0, keySetValue, 0, uintptr(unsafe.Pointer(&key)), 0)
	runtime.KeepAlive(subkey)
	if result != 0 { return syscall.Errno(result) }
	defer procRegCloseKey.Call(key)
	result, _, _ = procRegSetValueEx.Call(key, uintptr(unsafe.Pointer(name)), 0, regSZ, uintptr(unsafe.Pointer(&valueBuffer[0])), uintptr(uint32(len(valueBuffer)*2)))
	runtime.KeepAlive(name)
	runtime.KeepAlive(valueBuffer)
	if result != 0 { return syscall.Errno(result) }
	return nil
}

func deleteStartupEntry(valueName string) error {
	subkey, err := syscall.UTF16PtrFromString(startupRunSubkey)
	if err != nil { return err }
	name, err := syscall.UTF16PtrFromString(valueName)
	if err != nil { return err }
	var key uintptr
	result, _, _ := procRegOpenKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subkey)), 0, keySetValue, uintptr(unsafe.Pointer(&key)))
	runtime.KeepAlive(subkey)
	if result == uintptr(errorFileNotFound) { return nil }
	if result != 0 { return syscall.Errno(result) }
	defer procRegCloseKey.Call(key)
	result, _, _ = procRegDeleteValue.Call(key, uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	if result == uintptr(errorFileNotFound) { return nil }
	if result != 0 { return syscall.Errno(result) }
	return nil
}

// UserStartupPath is retained for callers that need the current executable path.
func UserStartupPath() (string, error) { return os.Executable() }
