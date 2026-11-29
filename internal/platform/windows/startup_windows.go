//go:build windows

package windows

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	advapi32              = syscall.NewLazyDLL("advapi32.dll")
	procRegCreateKeyEx    = advapi32.NewProc("RegCreateKeyExW")
	procRegSetValueEx     = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey       = advapi32.NewProc("RegCloseKey")
	kernel32              = syscall.NewLazyDLL("kernel32.dll")
	procGetModuleFileName = kernel32.NewProc("GetModuleFileNameW")
)

const (
	hkeyCurrentUser = 0x80000001
	keySetValue     = 0x0002
	keyQueryValue   = 0x0001
	regSZ           = 1
)

// EnsureStartup keeps FartClock available after sign-in. This is deliberately a
// normal, visible per-user Run entry; it does not hide the app from Windows.
func EnsureStartup() error {
	buf := make([]uint16, 32768)
	n, _, err := procGetModuleFileName.Call(0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n >= uintptr(len(buf)) {
		return errors.New("could not find the installed FartClock executable: " + err.Error())
	}
	exe := syscall.UTF16ToString(buf[:n])
	command := `"` + filepath.Clean(exe) + `" --background`
	valueBuffer, err := syscall.UTF16FromString(command)
	if err != nil {
		return err
	}
	value := &valueBuffer[0]
	subkey, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Run`)
	name, _ := syscall.UTF16PtrFromString("FartClock")
	var key uintptr
	r, _, _ := procRegCreateKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subkey)), 0, 0, 0, keySetValue|keyQueryValue, 0, uintptr(unsafe.Pointer(&key)), 0)
	if r != 0 {
		return syscall.Errno(r)
	}
	defer procRegCloseKey.Call(key)
	bytes := uint32(len(valueBuffer) * 2) // UTF-16 code units, not UTF-8 bytes.
	r, _, _ = procRegSetValueEx.Call(key, uintptr(unsafe.Pointer(name)), 0, regSZ, uintptr(unsafe.Pointer(value)), uintptr(bytes))
	runtime.KeepAlive(name)
	runtime.KeepAlive(valueBuffer)
	runtime.KeepAlive(subkey)
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func UserStartupPath() (string, error) { return os.Executable() }
