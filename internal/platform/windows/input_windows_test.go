//go:build windows

package windows

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
)

func TestVirtualKeyCodeOnlyAcceptsConfiguredFunctionKeys(t *testing.T) {
	valid := map[string]uint32{
		"F1":  0x70,
		"F8":  0x77,
		"F11": 0x7A,
		"F13": 0x7C,
		"F24": 0x87,
	}
	for key, want := range valid {
		if got := virtualKeyCode(key); got != want {
			t.Errorf("virtualKeyCode(%q) = %#x, want %#x", key, got, want)
		}
	}
	for _, key := range []string{"", "A", "SPACE", "ENTER", "F0", "F12", "F25", "F8x"} {
		if got := virtualKeyCode(key); got != 0 {
			t.Errorf("virtualKeyCode(%q) = %#x, want unsupported key 0", key, got)
		}
	}
}


func TestKeyboardInputDeliveryHonoursLatestSettings(t *testing.T) {
	settings := config.Defaults()
	settings.Enabled = true
	settings.KeyboardEnabled = true
	settings.KeyboardKey = "F8"

	tests := []struct {
		name string
		edit func(*config.Settings)
		key  string
		want bool
	}{
		{name: "enabled matching key", key: "F8", want: true},
		{name: "case-insensitive matching key", key: "f8", want: true},
		{name: "master switch disabled", key: "F8", edit: func(s *config.Settings) { s.Enabled = false }, want: false},
		{name: "keyboard trigger disabled", key: "F8", edit: func(s *config.Settings) { s.KeyboardEnabled = false }, want: false},
		{name: "key changed while message queued", key: "F8", edit: func(s *config.Settings) { s.KeyboardKey = "F9" }, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current := settings
			if tt.edit != nil {
				tt.edit(&current)
			}
			if got := keyboardInputEnabled(current, tt.key); got != tt.want {
				t.Fatalf("keyboardInputEnabled() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestMouseInputDeliveryHonoursLatestSettings(t *testing.T) {
	settings := config.Defaults()
	settings.Enabled = true
	settings.MouseEnabled = true
	settings.MouseButton = "left"

	tests := []struct {
		name   string
		edit   func(*config.Settings)
		button string
		want   bool
	}{
		{name: "enabled matching button", button: "left", want: true},
		{name: "case-insensitive matching button", button: "LEFT", want: true},
		{name: "master switch disabled", button: "left", edit: func(s *config.Settings) { s.Enabled = false }, want: false},
		{name: "mouse trigger disabled", button: "left", edit: func(s *config.Settings) { s.MouseEnabled = false }, want: false},
		{name: "button changed while hook event queued", button: "left", edit: func(s *config.Settings) { s.MouseButton = "right" }, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current := settings
			if tt.edit != nil {
				tt.edit(&current)
			}
			if got := mouseInputEnabled(current, tt.button); got != tt.want {
				t.Fatalf("mouseInputEnabled() = %t, want %t", got, tt.want)
			}
		})
	}
}


func TestRunInputHooksClosesEventStreamOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	events := RunInputHooks(ctx, config.Defaults())
	cancel()

	select {
	case _, ok := <-events:
		if ok {
			t.Fatal("disabled default settings unexpectedly emitted an input event during shutdown")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("input hook event stream did not close after context cancellation")
	}
}

func TestInputEventChannelCanCloseWhileHookSendersAreActive(t *testing.T) {
	ch := make(chan InputEvent, 8)
	inputEventsMu.Lock()
	inputEvents = ch
	inputEventsMu.Unlock()

	const senders = 8
	const sendsPerWorker = 500
	start := make(chan struct{})
	var workers sync.WaitGroup
	workers.Add(senders)
	for worker := 0; worker < senders; worker++ {
		go func() {
			defer workers.Done()
			<-start
			for i := 0; i < sendsPerWorker; i++ {
				emitInputEvent(InputEvent{Kind: "mouse", Key: "left"})
			}
		}()
	}

	close(start)
	closeInputEvents(ch)
	workers.Wait()

	// Sends arriving after shutdown must be harmless drops, not sends to a
	// closed channel from a callback that was already in flight.
	emitInputEvent(InputEvent{Kind: "status", Key: "shutdown"})
	inputEventsMu.RLock()
	current := inputEvents
	inputEventsMu.RUnlock()
	if current != nil {
		t.Fatal("global input event channel was not cleared during shutdown")
	}
}


func TestMouseButtonMappingAcceptsPressEventsOnly(t *testing.T) {
	tests := []struct {
		message uintptr
		want    string
	}{
		{message: wmLButtonDown, want: "left"},
		{message: wmRButtonDown, want: "right"},
		{message: wmMButtonDown, want: "middle"},
		{message: 0x0202, want: ""}, // WM_LBUTTONUP
		{message: 0x0205, want: ""}, // WM_RBUTTONUP
		{message: 0x0208, want: ""}, // WM_MBUTTONUP
		{message: 0, want: ""},
	}
	for _, tt := range tests {
		if got := mouseButtonForMessage(tt.message); got != tt.want {
			t.Errorf("mouseButtonForMessage(%#x) = %q, want %q", tt.message, got, tt.want)
		}
	}
}


func TestIdleStateTransitionEmitsOnlyOnStateChanges(t *testing.T) {
	threshold := 5 * time.Minute
	tests := []struct {
		name string
		wasIdle bool
		idleFor time.Duration
		wantIdle bool
		wantEvent string
	}{
		{name:"active below threshold",wasIdle:false,idleFor:threshold-time.Second,wantIdle:false},
		{name:"first idle transition",wasIdle:false,idleFor:threshold,wantIdle:true,wantEvent:config.EventTriggerIdle},
		{name:"remains idle without duplicate",wasIdle:true,idleFor:threshold+time.Minute,wantIdle:true},
		{name:"first activity resume",wasIdle:true,idleFor:0,wantIdle:false,wantEvent:config.EventTriggerActivityResumed},
		{name:"stays active without duplicate",wasIdle:false,idleFor:time.Second,wantIdle:false},
	}
	for _, test := range tests {
		t.Run(test.name,func(t *testing.T){
			gotIdle,gotEvent:=idleStateTransition(test.wasIdle,test.idleFor,threshold)
			if gotIdle!=test.wantIdle || gotEvent!=test.wantEvent {
				t.Fatalf("idleStateTransition(%t,%s)=(%t,%q), want (%t,%q)",test.wasIdle,test.idleFor,gotIdle,gotEvent,test.wantIdle,test.wantEvent)
			}
		})
	}
}

func TestIdleStateTransitionDoesNotTriggerWithoutThreshold(t *testing.T) {
	if idle,event:=idleStateTransition(false,time.Hour,0);idle || event!="" {
		t.Fatalf("zero threshold produced idle state (%t,%q)",idle,event)
	}
}
