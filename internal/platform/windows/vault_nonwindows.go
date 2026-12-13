//go:build !windows

package windows

import "errors"

func ProtectUserData([]byte) ([]byte, error) {
	return nil, errors.New("controller credential storage requires Windows DPAPI")
}

func UnprotectUserData([]byte) ([]byte, error) {
	return nil, errors.New("controller credential storage requires Windows DPAPI")
}
