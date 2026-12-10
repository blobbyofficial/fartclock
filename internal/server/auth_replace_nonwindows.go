//go:build !windows

package server

import "os"

func replaceTrustStoreFile(source, destination string) error {
	return os.Rename(source, destination)
}
