package diagnostics

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const maxStartupFailureBytes = 4 << 10

// WriteStartupFailure keeps one bounded, private diagnostic from a failed
// process start. It intentionally stores no environment or configuration data.
func WriteStartupFailure(path string, failure error) error {
	if failure == nil {
		return errors.New("startup failure is required")
	}
	message := strings.TrimSpace(failure.Error())
	if message == "" {
		message = "FartClock failed to start for an unknown reason."
	}
	if len(message) > maxStartupFailureBytes-1 {
		message = message[:maxStartupFailureBytes-1]
		for !utf8.ValidString(message) {
			message = message[:len(message)-1]
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create startup diagnostic directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(message+"\n"), 0o600); err != nil {
		return fmt.Errorf("write startup diagnostic: %w", err)
	}
	return nil
}

// ReadStartupFailure returns the previous launch failure without ever reading
// an unbounded file. A missing file means there is no prior failure to report.
func ReadStartupFailure(path string) (string, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("open startup diagnostic: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("inspect startup diagnostic: %w", err)
	}
	if info.Size() > maxStartupFailureBytes {
		return "", errors.New("startup diagnostic exceeds the supported size")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxStartupFailureBytes+1))
	if err != nil {
		return "", fmt.Errorf("read startup diagnostic: %w", err)
	}
	if len(data) > maxStartupFailureBytes {
		return "", errors.New("startup diagnostic exceeds the supported size")
	}
	return strings.TrimSpace(string(data)), nil
}

// ClearStartupFailure removes the diagnostic only after the next successful
// launch has recorded it in the in-memory activity history.
func ClearStartupFailure(path string) error {
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("clear startup diagnostic: %w", err)
	}
	return nil
}
