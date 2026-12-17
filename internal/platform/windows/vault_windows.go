//go:build windows

package windows

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

type dataBlob struct {
	size uint32
	data *byte
}

var (
	crypt32Vault = syscall.NewLazyDLL("crypt32.dll")
	kernel32Vault = syscall.NewLazyDLL("kernel32.dll")
	procCryptProtectData = crypt32Vault.NewProc("CryptProtectData")
	procCryptUnprotectData = crypt32Vault.NewProc("CryptUnprotectData")
	procVaultLocalFree = kernel32Vault.NewProc("LocalFree")
)

const cryptProtectUIForbidden = 0x1

// ProtectUserData encrypts controller-vault contents with the current Windows
// user's DPAPI identity. The returned bytes are safe to persist for that user.
func ProtectUserData(plaintext []byte) ([]byte, error) {
	if len(plaintext) == 0 {
		return nil, errors.New("cannot protect empty controller data")
	}
	input := dataBlob{size: uint32(len(plaintext)), data: &plaintext[0]}
	var output dataBlob
	ok, _, callErr := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&input)), 0, 0, 0, 0,
		cryptProtectUIForbidden, uintptr(unsafe.Pointer(&output)),
	)
	runtime.KeepAlive(plaintext)
	runtime.KeepAlive(&input)
	if ok == 0 {
		return nil, fmt.Errorf("Windows could not protect controller data: %w", callErr)
	}
	defer procVaultLocalFree.Call(uintptr(unsafe.Pointer(output.data)))
	if output.data == nil || output.size == 0 || output.size > 4<<20 {
		return nil, errors.New("Windows returned invalid protected controller data")
	}
	protected := make([]byte, int(output.size))
	copy(protected, unsafe.Slice(output.data, int(output.size)))
	return protected, nil
}

// UnprotectUserData decrypts a controller vault created by this Windows user.
func UnprotectUserData(protected []byte) ([]byte, error) {
	if len(protected) == 0 || len(protected) > 4<<20 {
		return nil, errors.New("protected controller data has an invalid size")
	}
	input := dataBlob{size: uint32(len(protected)), data: &protected[0]}
	var output dataBlob
	ok, _, callErr := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&input)), 0, 0, 0, 0,
		cryptProtectUIForbidden, uintptr(unsafe.Pointer(&output)),
	)
	runtime.KeepAlive(protected)
	runtime.KeepAlive(&input)
	if ok == 0 {
		return nil, fmt.Errorf("Windows could not unlock controller data for this user: %w", callErr)
	}
	defer procVaultLocalFree.Call(uintptr(unsafe.Pointer(output.data)))
	if output.data == nil || output.size == 0 || output.size > 4<<20 {
		return nil, errors.New("Windows returned invalid decrypted controller data")
	}
	plaintext := make([]byte, int(output.size))
	copy(plaintext, unsafe.Slice(output.data, int(output.size)))
	return plaintext, nil
}

