//go:build windows

package windows

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestStartupRunEntryCanBeCreatedReadAndDeleted(t *testing.T) {
	valueName := fmt.Sprintf("FartClock-Test-%d", os.Getpid())
	if err := deleteStartupEntry(valueName); err != nil {
		t.Fatalf("clear stale test value: %v", err)
	}
	t.Cleanup(func() {
		if err := deleteStartupEntry(valueName); err != nil {
			t.Errorf("remove test startup value: %v", err)
		}
	})
	exists, err := startupEntryExists(valueName)
	if err != nil || exists { t.Fatalf("initial test value exists=%t, err=%v; want false", exists, err) }
	command := startupCommand(`C:\Program Files\FartClock\FartClock.exe`)
	if !strings.HasPrefix(command, `"C:\Program Files\FartClock\FartClock.exe"`) || !strings.HasSuffix(command, " --background") {
		t.Fatalf("startup command was not safely quoted: %q", command)
	}
	if err := setStartupEntry(valueName, command); err != nil { t.Fatalf("create test value: %v", err) }
	exists, err = startupEntryExists(valueName)
	if err != nil || !exists { t.Fatalf("created test value exists=%t, err=%v; want true", exists, err) }
	if err := deleteStartupEntry(valueName); err != nil { t.Fatalf("delete test value: %v", err) }
	exists, err = startupEntryExists(valueName)
	if err != nil || exists { t.Fatalf("deleted test value exists=%t, err=%v; want false", exists, err) }
}
