//go:build windows

package windows

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/blobbyofficial/fartclock/internal/config"
)

type InputEvent struct{ Kind, Key string }

type lastInputInfo struct {
	Size uint32
	Time uint32
}

type keyboardHookData struct {
	VKCode    uint32
	ScanCode  uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type mouseHookData struct {
	Point     struct{ X, Y int32 }
	MouseData uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

var (
	inputUser32                   = syscall.NewLazyDLL("user32.dll")
	procSetWindowsHookEx          = inputUser32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx       = inputUser32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx            = inputUser32.NewProc("CallNextHookEx")
	procRegisterHotKey            = inputUser32.NewProc("RegisterHotKey")
	procUnregisterHotKey          = inputUser32.NewProc("UnregisterHotKey")
	procGetForegroundWindow       = inputUser32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessID  = inputUser32.NewProc("GetWindowThreadProcessId")
	procOpenProcess               = syscall.NewLazyDLL("kernel32.dll").NewProc("OpenProcess")
	procQueryFullProcessImageName = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryFullProcessImageNameW")
	procCloseProcessHandle        = syscall.NewLazyDLL("kernel32.dll").NewProc("CloseHandle")
	procInputPostThreadMessage    = inputUser32.NewProc("PostThreadMessageW")
	procInputPeekMessage          = inputUser32.NewProc("PeekMessageW")
	procGetLastInputInfo = inputUser32.NewProc("GetLastInputInfo")
	procGetTickCount = syscall.NewLazyDLL("kernel32.dll").NewProc("GetTickCount")
)

const (
	whMouseLL                      = 14
	wmLButtonDown                  = 0x0201
	wmRButtonDown                  = 0x0204
	wmMButtonDown                  = 0x0207
	wmHotKey                       = 0x0312
	wmInputSettingsChanged         = 0x8001
	pmNoRemove                     = 0x0000
	modNoRepeat                    = 0x4000
	processQueryLimitedInformation = 0x1000
	keyboardHotkeyID               = 0xFC01
)

var (
	inputEventsMu sync.RWMutex
	inputEvents   chan InputEvent
	inputSettings atomic.Value // config.Settings
	inputThreadID atomic.Uint32
)

// RunInputHooks uses RegisterHotKey for keyboard input (so it never observes
// arbitrary keystrokes) and installs a mouse hook only while mouse triggers are enabled.
func RunInputHooks(ctx context.Context, initial config.Settings) <-chan InputEvent {
	ch := make(chan InputEvent, 32)
	inputEventsMu.Lock()
	inputEvents = ch
	inputEventsMu.Unlock()
	inputSettings.Store(initial)
	go runIdleActivityMonitor(ctx)
	go runApplicationMonitor(ctx)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer closeInputEvents(ch)
		thread, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId").Call()
		var msg message
		// Force creation of this thread's message queue before publishing its ID.
		procInputPeekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, pmNoRemove)
		inputThreadID.Store(uint32(thread))
		var mouseHook uintptr
		var hotkeyRegistered bool
		mouseCallback := syscall.NewCallback(mouseHookProc)
		registeredHotkey := ""
		applySettings := func(s config.Settings) {
			desiredHotkey := ""
			if s.Enabled && s.KeyboardEnabled {
				desiredHotkey = strings.ToUpper(strings.TrimSpace(s.KeyboardKey))
			}
			if desiredHotkey != registeredHotkey {
				if hotkeyRegistered {
					procUnregisterHotKey.Call(0, keyboardHotkeyID)
					hotkeyRegistered = false
					registeredHotkey = ""
				}
				if desiredHotkey != "" {
					if vk := virtualKeyCode(desiredHotkey); vk != 0 {
						if ok, _, callErr := procRegisterHotKey.Call(0, keyboardHotkeyID, modNoRepeat, uintptr(vk)); ok != 0 {
							hotkeyRegistered = true
							registeredHotkey = desiredHotkey
						} else {
							sendInputStatus(fmt.Sprintf("Keyboard trigger could not register %s; another app may already use it (%v).", desiredHotkey, callErr))
						}
					} else {
						sendInputStatus("Keyboard trigger uses an unsupported key. Choose F1–F11 or F13–F24.")
					}
				}
			}
			if s.Enabled && s.MouseEnabled && mouseHook == 0 {
				if hook, _, callErr := procSetWindowsHookEx.Call(whMouseLL, mouseCallback, 0, 0); hook != 0 {
					mouseHook = hook
				} else {
					sendInputStatus(fmt.Sprintf("Mouse trigger could not install its Windows input hook (%v).", callErr))
				}
			}
			if (!s.Enabled || !s.MouseEnabled) && mouseHook != 0 {
				procUnhookWindowsHookEx.Call(mouseHook)
				mouseHook = 0
			}
		}
		// Use the latest atomic snapshot rather than the initial argument: a
		// settings update can arrive before this thread publishes its message ID.
		applySettings(inputSettings.Load().(config.Settings))
		done := make(chan struct{})
		watcherDone := make(chan struct{})
		go func() {
			defer close(watcherDone)
			select {
			case <-ctx.Done():
				procInputPostThreadMessage.Call(thread, wmQuit, 0, 0)
			case <-done:
			}
		}()
		for {
			ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			switch msg.Message {
			case wmHotKey:
				current := inputSettings.Load().(config.Settings)
				if int(msg.WParam) == keyboardHotkeyID && hotkeyRegistered && keyboardInputEnabled(current, registeredHotkey) {
					// Use the key actually registered when Windows generated
					// this message, but also honour a newer disable/key change
					// that arrived while the message was waiting in the queue.
					select {
					case ch <- InputEvent{Kind: "keyboard", Key: registeredHotkey}:
					default:
					}
				}
			case wmInputSettingsChanged:
				applySettings(inputSettings.Load().(config.Settings))
			default:
				procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
				procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
			}
		}
		close(done)
		<-watcherDone
		if hotkeyRegistered {
			procUnregisterHotKey.Call(0, keyboardHotkeyID)
		}
		if mouseHook != 0 {
			procUnhookWindowsHookEx.Call(mouseHook)
		}
		inputThreadID.Store(0)
	}()
	return ch
}

// idleStateTransition returns an event only when the aggregate Windows idle
// state crosses the configured threshold. It stores no input history.
func idleStateTransition(wasIdle bool, idleFor, threshold time.Duration) (bool, string) {
	isIdle := threshold > 0 && idleFor >= threshold
	if isIdle && !wasIdle {
		return true, config.EventTriggerIdle
	}
	if !isIdle && wasIdle {
		return false, config.EventTriggerActivityResumed
	}
	return isIdle, ""
}

// runIdleActivityMonitor samples Windows' aggregate last-input timestamp once
// per second, only while at least one idle-related trigger is enabled.
func runIdleActivityMonitor(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	wasIdle := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		settings, ok := inputSettings.Load().(config.Settings)
		if !ok || !settings.Enabled {
			wasIdle = false
			continue
		}
		idleTrigger := settings.EventTriggers[config.EventTriggerIdle]
		resumeTrigger := settings.EventTriggers[config.EventTriggerActivityResumed]
		if !idleTrigger.Enabled && !resumeTrigger.Enabled {
			wasIdle = false
			continue
		}
		info := lastInputInfo{Size: uint32(unsafe.Sizeof(lastInputInfo{}))}
		if ok, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
			continue
		}
		tickCount, _, _ := procGetTickCount.Call()
		// Unsigned subtraction handles GetTickCount's 32-bit wrap.
		idleMilliseconds := uint32(uint32(tickCount) - info.Time)
		threshold := time.Duration(idleTrigger.ThresholdSeconds) * time.Second
		nextIdle, eventID := idleStateTransition(wasIdle, time.Duration(idleMilliseconds)*time.Millisecond, threshold)
		wasIdle = nextIdle
		if eventID == config.EventTriggerIdle && idleTrigger.Enabled {
			emitInputEvent(InputEvent{Kind: "event", Key: eventID})
		} else if eventID == config.EventTriggerActivityResumed && resumeTrigger.Enabled {
			emitInputEvent(InputEvent{Kind: "event", Key: eventID})
		}
	}
}

// UpdateInputSettings reconfigures registrations on the input thread without polling.
func UpdateInputSettings(s config.Settings) {
	inputSettings.Store(s)
	if id := inputThreadID.Load(); id != 0 {
		procInputPostThreadMessage.Call(uintptr(id), wmInputSettingsChanged, 0, 0)
	}
}

func mouseHookProc(code int32, wparam, lparam uintptr) uintptr {
	if code >= 0 {
		s := inputSettings.Load().(config.Settings)
		button := mouseButtonForMessage(wparam)
		if button != "" && mouseInputEnabled(s, button) {
			emitInputEvent(InputEvent{Kind: "mouse", Key: button})
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wparam, lparam)
	return r
}

// keyboardInputEnabled and mouseInputEnabled re-check the latest settings at
// event delivery time, closing the small window between a settings update and
// the hook thread processing its unregister/reconfigure message.
func mouseButtonForMessage(message uintptr) string {
	switch message {
	case wmLButtonDown:
		return "left"
	case wmRButtonDown:
		return "right"
	case wmMButtonDown:
		return "middle"
	default:
		return ""
	}
}

func keyboardInputEnabled(s config.Settings, registeredKey string) bool {
	return s.Enabled && s.KeyboardEnabled && strings.EqualFold(s.KeyboardKey, registeredKey)
}

func mouseInputEnabled(s config.Settings, button string) bool {
	return s.Enabled && s.MouseEnabled && strings.EqualFold(s.MouseButton, button)
}

func virtualKeyCode(key string) uint32 {
	key = strings.ToUpper(strings.TrimSpace(key))
	if (len(key) != 2 && len(key) != 3) || !strings.HasPrefix(key, "F") {
		return 0
	}
	n := 0
	for _, c := range key[1:] {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	// Keep this mapping aligned with config validation. F12 is reserved by
	// Windows and all non-function keys are intentionally unsupported.
	if n >= 1 && n <= 24 && n != 12 {
		return uint32(0x70 + n - 1)
	}
	return 0
}

func ForegroundExecutable() string {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return ""
	}
	var pid uint32
	procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return ""
	}
	h, _, _ := procOpenProcess.Call(processQueryLimitedInformation, 0, uintptr(pid))
	if h == 0 {
		return ""
	}
	defer procCloseProcessHandle.Call(h)
	buf := make([]uint16, 32768)
	size := uint32(len(buf))
	ok, _, _ := procQueryFullProcessImageName.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return ""
	}
	path := syscall.UTF16ToString(buf[:size])
	if i := strings.LastIndexAny(path, `/\\`); i >= 0 {
		return path[i+1:]
	}
	return path
}

// emitInputEvent synchronizes non-blocking hook/status sends with channel
// closure. A low-level mouse callback can still be in flight as shutdown
// removes the hook, so reading the global channel without this lock can panic
// by sending to a channel that has just been closed.
func emitInputEvent(event InputEvent) {
	inputEventsMu.RLock()
	defer inputEventsMu.RUnlock()
	if inputEvents == nil {
		return
	}
	select {
	case inputEvents <- event:
	default:
	}
}

func closeInputEvents(ch chan InputEvent) {
	inputEventsMu.Lock()
	if inputEvents == ch {
		inputEvents = nil
	}
	close(ch)
	inputEventsMu.Unlock()
}

func sendInputStatus(message string) {
	emitInputEvent(InputEvent{Kind: "status", Key: message})
}
