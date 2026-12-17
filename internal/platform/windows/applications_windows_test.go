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
