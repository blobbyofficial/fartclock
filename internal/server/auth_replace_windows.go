//go:build windows

package server

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	trustStoreKernel32 = syscall.NewLazyDLL("kernel32.dll")
	trustStoreMoveFileEx = trustStoreKernel32.NewProc("MoveFileExW")
)

// replaceTrustStoreFile uses the Windows replacement primitive so a new,
// fully flushed file can atomically replace an existing trust store. os.Rename
// does not replace an existing destination on Windows.
func replaceTrustStoreFile(source, destination string) error {
	src, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	dst, err := syscall.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	const moveFileReplaceExisting = 0x1
	const moveFileWriteThrough = 0x8
	result, _, callErr := trustStoreMoveFileEx.Call(
		uintptr(unsafe.Pointer(src)),
		uintptr(unsafe.Pointer(dst)),
		moveFileReplaceExisting|moveFileWriteThrough,
	)
	runtime.KeepAlive(src)
	runtime.KeepAlive(dst)
	if result == 0 {
		if callErr != syscall.Errno(0) {
			return fmt.Errorf("MoveFileExW: %w", callErr)
		}
		return syscall.EINVAL
	}
	return nil
}
