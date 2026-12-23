package diagnostics

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStartupFailureWriteReadAndClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "startup-error.txt")
	if message, err := ReadStartupFailure(path); err != nil || message != "" {
		t.Fatalf("missing diagnostic returned (%q, %v), want empty and nil", message, err)
	}
	if err := WriteStartupFailure(path, errors.New("audio initialisation failed")); err != nil {
		t.Fatal(err)
	}
	message, err := ReadStartupFailure(path)
	if err != nil {
		t.Fatal(err)
	}
	if message != "audio initialisation failed" {
		t.Fatalf("startup diagnostic=%q", message)
	}
	if err := ClearStartupFailure(path); err != nil {
		t.Fatal(err)
	}
	if message, err := ReadStartupFailure(path); err != nil || message != "" {
		t.Fatalf("cleared diagnostic returned (%q, %v), want empty and nil", message, err)
	}
}

func TestStartupFailureIsBoundedAndTruncatedSafely(t *testing.T) {
	path := filepath.Join(t.TempDir(), "startup-error.txt")
	input := strings.Repeat("a", maxStartupFailureBytes*2) + "終"
	if err := WriteStartupFailure(path, errors.New(input)); err != nil {
		t.Fatal(err)
	}
	message, err := ReadStartupFailure(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(message) >= maxStartupFailureBytes {
		t.Fatalf("startup diagnostic has %d bytes, limit is %d", len(message), maxStartupFailureBytes)
	}
	if !strings.HasPrefix(message, strings.Repeat("a", 64)) {
		t.Fatal("truncation changed the beginning of the failure message")
	}
}

func TestStartupFailureRejectsOversizedExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "startup-error.txt")
	if err := os.WriteFile(path, make([]byte, maxStartupFailureBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadStartupFailure(path); err == nil {
		t.Fatal("oversized startup diagnostic was accepted")
	}
}

func TestStartupFailureRequiresAnError(t *testing.T) {
	if err := WriteStartupFailure(filepath.Join(t.TempDir(), "startup-error.txt"), nil); err == nil {
		t.Fatal("nil startup failure was accepted")
	}
}
