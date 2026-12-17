//go:build windows

package windows

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	shellExec            = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
	clipUser32           = syscall.NewLazyDLL("user32.dll")
	procOpenClipboard    = clipUser32.NewProc("OpenClipboard")
	procEmptyClipboard   = clipUser32.NewProc("EmptyClipboard")
	procSetClipboardData = clipUser32.NewProc("SetClipboardData")
	procCloseClipboard   = clipUser32.NewProc("CloseClipboard")
	clipKernel32         = syscall.NewLazyDLL("kernel32.dll")
	procGlobalAlloc      = clipKernel32.NewProc("GlobalAlloc")
	procGlobalLock       = clipKernel32.NewProc("GlobalLock")
	procGlobalUnlock     = clipKernel32.NewProc("GlobalUnlock")
	procGlobalFree       = clipKernel32.NewProc("GlobalFree")
)

const (
	cfUnicodeText = 13
	gmEMoveable   = 0x0002
)

func OpenURL(url string) error {
	verb, _ := syscall.UTF16PtrFromString("open")
	target, err := syscall.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	r, _, e := shellExec.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, 1)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(target)
	if r <= 32 {
		if e != syscall.Errno(0) {
			return e
		}
		return errors.New("Windows could not open the dashboard URL")
	}
	return nil
}
func CopyText(value string) error {
	text, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	size := uintptr(len(text) * 2)
	mem, _, e := procGlobalAlloc.Call(gmEMoveable, size)
	if mem == 0 {
		return e
	}
	ptr, _, e := procGlobalLock.Call(mem)
	if ptr == 0 {
		procGlobalFree.Call(mem)
		return e
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(text)), text)
	procGlobalUnlock.Call(mem)
	runtime.KeepAlive(text)
	ok, _, e := procOpenClipboard.Call(0)
	if ok == 0 {
		procGlobalFree.Call(mem)
		return e
	}
	defer procCloseClipboard.Call()
	if r, _, e := procEmptyClipboard.Call(); r == 0 {
		procGlobalFree.Call(mem)
		return e
	}
	if r, _, e := procSetClipboardData.Call(cfUnicodeText, mem); r == 0 {
		procGlobalFree.Call(mem)
		return e
	}
	// Windows owns the HGLOBAL after SetClipboardData succeeds.
	return nil
}

func ShowMessage(message, title string) {
	text, _ := syscall.UTF16PtrFromString(message)
	caption, _ := syscall.UTF16PtrFromString(title)
	clipUser32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), 0x10)
	runtime.KeepAlive(text)
	runtime.KeepAlive(caption)
}
