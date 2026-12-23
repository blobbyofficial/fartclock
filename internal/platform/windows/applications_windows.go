//go:build windows

package windows

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/blobbyofficial/fartclock/internal/config"
)

const (
	toolhelpSnapProcess = 0x00000002
	processExecutableMax = 260
)

var (
	appKernel32 = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snapshot = appKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32First = appKernel32.NewProc("Process32FirstW")
	procProcess32Next = appKernel32.NewProc("Process32NextW")
	procCloseToolhelpSnapshot = appKernel32.NewProc("CloseHandle")
)

type processEntry32W struct {
	Size            uint32
	Usage           uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	Threads         uint32
	ParentProcessID uint32
	PriorityClass   int32
	Flags           uint32
	ExecutableFile  [processExecutableMax]uint16
}

func normalizeExecutableNames(names []string) map[string]struct{} {
	out := make(map[string]struct{}, len(names))
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))
		if name != "" {
			out[name] = struct{}{}
		}
	}
	return out
}

func filterApplicationProcessCounts(all map[string]int, selectedNames, excludedNames []string) map[string]int {
	selected := normalizeExecutableNames(selectedNames)
	excluded := normalizeExecutableNames(excludedNames)
	out := make(map[string]int)
	for name, count := range all {
		name = strings.ToLower(strings.TrimSpace(name))
		if _, ok := selected[name]; !ok {
			continue
		}
		if _, blocked := excluded[name]; blocked {
			continue
		}
		if count > 0 {
			out[name] = count
		}
	}
	return out
}

// applicationProcessTransitions emits at most one start/exit event per
// executable name per sample, even when multiple copies appear or disappear.
func applicationProcessTransitions(previous, current map[string]int, startEnabled, exitEnabled bool) []InputEvent {
	names := make(map[string]struct{}, len(previous)+len(current))
	for name := range previous {
		names[name] = struct{}{}
	}
	for name := range current {
		names[name] = struct{}{}
	}
	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)

	events := make([]InputEvent, 0, len(ordered))
	for _, name := range ordered {
		before, after := previous[name], current[name]
		if after > before && startEnabled {
			events = append(events, InputEvent{Kind: "event", Key: config.EventTriggerApplicationStart})
		} else if after < before && exitEnabled {
			events = append(events, InputEvent{Kind: "event", Key: config.EventTriggerApplicationExit})
		}
	}
	return events
}

func applicationMonitorKey(settings config.Settings) string {
	selected := make([]string, 0, len(settings.ApplicationTriggerApps))
	for _, name := range settings.ApplicationTriggerApps {
		selected = append(selected, strings.ToLower(strings.TrimSpace(name)))
	}
	excluded := make([]string, 0, len(settings.ApplicationTriggerExcludedApps))
	for _, name := range settings.ApplicationTriggerExcludedApps {
		excluded = append(excluded, strings.ToLower(strings.TrimSpace(name)))
	}
	sort.Strings(selected)
	sort.Strings(excluded)
	return fmt.Sprintf("%t|%t|%s|%s",
		settings.EventTriggers[config.EventTriggerApplicationStart].Enabled,
		settings.EventTriggers[config.EventTriggerApplicationExit].Enabled,
		strings.Join(selected, ","),
		strings.Join(excluded, ","))
}

func currentMonitoredApplicationCounts(selectedNames, excludedNames []string) (map[string]int, error) {
	selected := normalizeExecutableNames(selectedNames)
	excluded := normalizeExecutableNames(excludedNames)
	counts := make(map[string]int)
	if len(selected) == 0 {
		return counts, nil
	}

	snapshot, _, callErr := procCreateToolhelp32Snapshot.Call(toolhelpSnapProcess, 0)
	if snapshot == ^uintptr(0) || snapshot == 0 {
		return nil, fmt.Errorf("create Windows process snapshot: %w", callErr)
	}
	defer procCloseToolhelpSnapshot.Call(snapshot)

	entry := processEntry32W{Size: uint32(unsafe.Sizeof(processEntry32W{}))}
	ok, _, firstErr := procProcess32First.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
	if ok == 0 {
		return nil, fmt.Errorf("read first Windows process entry: %w", firstErr)
	}
	for {
		name := strings.ToLower(syscall.UTF16ToString(entry.ExecutableFile[:]))
		if _, wanted := selected[name]; wanted {
			if _, blocked := excluded[name]; !blocked {
				counts[name]++
			}
		}
		ok, _, _ = procProcess32Next.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
		if ok == 0 {
			break
		}
	}
	return counts, nil
}

// runApplicationMonitor samples only while a start/exit trigger and an
// explicit watch list are configured. It stores counts for those names only.
func runApplicationMonitor(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	var previous map[string]int
	lastConfigKey := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		settings, ok := inputSettings.Load().(config.Settings)
		if !ok || !settings.Enabled || len(settings.ApplicationTriggerApps) == 0 ||
			(!settings.EventTriggers[config.EventTriggerApplicationStart].Enabled &&
				!settings.EventTriggers[config.EventTriggerApplicationExit].Enabled) {
			previous = nil
			lastConfigKey = ""
			continue
		}
		configKey := applicationMonitorKey(settings)
		if configKey != lastConfigKey {
			previous = nil
			lastConfigKey = configKey
		}
		current, err := currentMonitoredApplicationCounts(settings.ApplicationTriggerApps, settings.ApplicationTriggerExcludedApps)
		if err != nil {
			continue
		}
		if previous == nil {
			// The first snapshot is a baseline; already-open apps do not
			// produce fake "started" events when monitoring is enabled.
			previous = current
			continue
		}
		for _, event := range applicationProcessTransitions(previous, current,
			settings.EventTriggers[config.EventTriggerApplicationStart].Enabled,
			settings.EventTriggers[config.EventTriggerApplicationExit].Enabled) {
			emitInputEvent(event)
		}
		previous = current
	}
}
