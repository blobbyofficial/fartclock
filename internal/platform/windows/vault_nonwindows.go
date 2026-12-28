//go:build !windows

package windows

import "errors"

func ProtectUserData([]byte) ([]byte, error) {
	return nil, errors.New("controller credential storage requires Windows DPAPI")
}

func UnprotectUserData([]byte) ([]byte, error) {
	return nil, errors.New("controller credential storage requires Windows DPAPI")
}

// Villain startup registration is available only on Windows.
func VillainStartupEnabled() (bool, error) {
	return false, errors.New("Villain startup registration requires Windows")
}

func SetVillainStartupEnabled(bool) error {
	return errors.New("Villain startup registration requires Windows")
}
