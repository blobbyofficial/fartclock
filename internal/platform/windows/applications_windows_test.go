//go:build windows

package windows

import (
	"testing"

	"github.com/blobbyofficial/fartclock/internal/config"
)

func TestFilterApplicationProcessCountsUsesExplicitAllowAndExcludeLists(t *testing.T) {
	all := map[string]int{"notepad.exe":1,"chrome.exe":2,"game.exe":1,"other.exe":4}
	got := filterApplicationProcessCounts(all,
		[]string{"notepad.exe","chrome.exe","game.exe"},
		[]string{"game.exe"})
	if len(got)!=2 || got["notepad.exe"]!=1 || got["chrome.exe"]!=2 {
		t.Fatalf("filtered app counts=%#v",got)
	}
}

func TestApplicationProcessTransitionsEmitOneEventPerName(t *testing.T) {
	previous:=map[string]int{"notepad.exe":1,"chrome.exe":2}
	current:=map[string]int{"notepad.exe":3,"chrome.exe":1,"calc.exe":1}
	got:=applicationProcessTransitions(previous,current,true,true)
	if len(got)!=3 {
		t.Fatalf("transition count=%d, want 3: %#v",len(got),got)
	}
	if got[0].Key!=config.EventTriggerApplicationStart ||
		got[1].Key!=config.EventTriggerApplicationExit ||
		got[2].Key!=config.EventTriggerApplicationStart {
		t.Fatalf("unexpected deterministic transition order: %#v",got)
	}
}

func TestApplicationMonitorConfigKeyNormalizesNameOrder(t *testing.T) {
	first:=config.Defaults()
	second:=config.Defaults()
	first.ApplicationTriggerApps=[]string{"notepad.exe","chrome.exe"}
	second.ApplicationTriggerApps=[]string{"CHROME.exe","Notepad.exe"}
	if applicationMonitorKey(first)!=applicationMonitorKey(second) {
		t.Fatal("app watch-list ordering or casing caused an unnecessary monitor reset")
	}
}


func TestApplicationProcessTransitionsEmitOnlyOnActualCountChanges(t *testing.T) {
	previous := map[string]int{"notepad.exe": 2, "chrome.exe": 1}
	unchanged := map[string]int{"notepad.exe": 2, "chrome.exe": 1}
	if events := applicationProcessTransitions(previous, unchanged, true, true); len(events) != 0 {
		t.Fatalf("unchanged process snapshot generated duplicate application events: %#v", events)
	}

	// One sample can add several copies of an executable, but it still emits
	// a single start transition for that selected application name.
	started := map[string]int{"notepad.exe": 5, "chrome.exe": 1}
	events := applicationProcessTransitions(previous, started, true, true)
	if len(events) != 1 || events[0].Key != config.EventTriggerApplicationStart {
		t.Fatalf("multi-process start transition=%#v, want exactly one application-start event", events)
	}

	// The corresponding exit sample is also one transition, not one event per
	// process that closed.
	exited := map[string]int{"notepad.exe": 0, "chrome.exe": 1}
	events = applicationProcessTransitions(started, exited, true, true)
	if len(events) != 1 || events[0].Key != config.EventTriggerApplicationExit {
		t.Fatalf("multi-process exit transition=%#v, want exactly one application-exit event", events)
	}
}


func TestApplicationProcessTransitionsDoNotRepeatWithoutAStateChange(t *testing.T) {
	previous := map[string]int{"notepad.exe": 2, "chrome.exe": 1}
	current := map[string]int{"notepad.exe": 2, "chrome.exe": 1}
	for sample := 0; sample < 5; sample++ {
		if events := applicationProcessTransitions(previous, current, true, true); len(events) != 0 {
			t.Fatalf("unchanged process snapshot %d emitted duplicate events: %#v", sample+1, events)
		}
	}
}
