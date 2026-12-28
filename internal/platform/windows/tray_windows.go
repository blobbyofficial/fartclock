//go:build windows

package windows

import (
	"log"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	wmDestroy       = 0x0002
	wmWtsSessionChange = 0x02B1
	notifyForThisSession = 0
	wtsSessionLock = 0x7
	wtsSessionUnlock = 0x8
	wmClose         = 0x0010
	wmSettingChange = 0x001A
	wmTimeChange    = 0x001E
	wmEndSession    = 0x0016
	wmPowerBroadcast = 0x0218
	pbtApmResumeSuspend = 0x0007
	pbtApmResumeAutomatic = 0x0012
	pbtApmResumeCritical = 0x0006
	wmCommand       = 0x0111
	wmUser          = 0x0400
	wmTray          = wmUser + 17
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmContextMenu   = 0x007B
	wmQuit          = 0x0012
	wsPopup         = 0x80000000
	csDblClicks     = 0x0008
	wsExToolWindow  = 0x00000080
	imageIcon       = 1
	lrLoadFromFile  = 0x0010
	lrDefaultSize   = 0x0040
	nimAdd          = 0
	nimDelete       = 2
	nifMessage      = 1
	nifIcon         = 2
	nifTip          = 4
	tpmRightButton  = 0x0002
	tpmReturnCmd    = 0x0100
	mfString        = 0x0000
	cmdPlay         = 1001
	cmdToggle       = 1002
	cmdPause15      = 1003
	cmdPause60      = 1004
	cmdResume       = 1005
	cmdOpen         = 1006
	cmdCopy          = 1007
	cmdExit          = 1008
	cmdManageDevices = 1009
	cmdStartup       = 1010
	cmdVillainOpen   = 1101
	cmdVillainScan   = 1102
	cmdVillainExit   = 1103
	cmdVillainStartup = 1104
	mfChecked        = 0x0008
)

type point struct {
	X int32
	Y int32
}
type message struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type notifyIconData struct {
	Size             uint32
	HWnd             uintptr
	ID               uint32
	Flags            uint32
	Callback         uint32
	Icon             uintptr
	Tip              [128]uint16
	State            uint32
	StateMask        uint32
	Info             [256]uint16
	TimeoutOrVersion uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	Guid             [16]byte
	BalloonIcon      uintptr
}

type Tray struct {
	Events   chan string
	threadID uint32
	done     chan struct{}
	villain  bool
}

var (
	wtsapi32                = syscall.NewLazyDLL("wtsapi32.dll")
	procWTSRegisterSessionNotification = wtsapi32.NewProc("WTSRegisterSessionNotification")
	procWTSUnRegisterSessionNotification = wtsapi32.NewProc("WTSUnRegisterSessionNotification")
	user32                  = syscall.NewLazyDLL("user32.dll")
	shell32                 = syscall.NewLazyDLL("shell32.dll")
	procRegisterClassEx     = user32.NewProc("RegisterClassExW")
	procRegisterWindowMsg   = user32.NewProc("RegisterWindowMessageW")
	procCreateWindowEx      = user32.NewProc("CreateWindowExW")
	procDefWindowProc       = user32.NewProc("DefWindowProcW")
	procGetMessage          = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessage     = user32.NewProc("DispatchMessageW")
	procPostThreadMessage   = user32.NewProc("PostThreadMessageW")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procGetModuleHandle     = syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW")
	procGetCurrentThreadID  = syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId")
	procLoadImage           = user32.NewProc("LoadImageW")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenu          = user32.NewProc("AppendMenuW")
	procTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procDestroyIcon         = user32.NewProc("DestroyIcon")
	procShellNotifyIcon     = shell32.NewProc("Shell_NotifyIconW")
)

var activeTrayEvents chan string
var activeTrayVillain bool
var activeSessionLocked bool
var activeSessionStateKnown bool
var activeNotify notifyIconData
var taskbarCreatedMessage uint32
var activeSessionNotificationsRegistered bool

func StartTray(iconPath string) (*Tray, error) {
	return startTray(iconPath, false)
}

func StartVillainTray(iconPath string) (*Tray, error) {
	return startTray(iconPath, true)
}

func startTray(iconPath string, villain bool) (*Tray, error) {
	t := &Tray{Events: make(chan string, 16), done: make(chan struct{}), villain: villain}
	ready := make(chan error, 1)
	go t.run(iconPath, ready)
	if err := <-ready; err != nil {
		return nil, err
	}
	return t, nil
}
func (t *Tray) Stop() {
	if t.threadID != 0 {
		_, _, _ = procPostThreadMessage.Call(uintptr(t.threadID), wmQuit, 0, 0)
	}
	<-t.done
}

func (t *Tray) run(iconPath string, ready chan error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(t.done)
	id, _, _ := procGetCurrentThreadID.Call()
	t.threadID = uint32(id)
	classNameValue := "FartClockTrayWindow"
	windowNameValue := "FartClock"
	if t.villain { classNameValue = "FartClockVillainTrayWindow"; windowNameValue = "FartClock Villain" }
	className, _ := syscall.UTF16PtrFromString(classNameValue)
	module, _, _ := procGetModuleHandle.Call(0)
	cb := syscall.NewCallback(trayWndProc)
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), Style: csDblClicks, WndProc: cb, Instance: module, ClassName: className}
	if atom, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 && err != syscall.Errno(1410) {
		ready <- err
		return
	}
	runtime.KeepAlive(&wc)
	runtime.KeepAlive(className)
	windowName, _ := syscall.UTF16PtrFromString(windowNameValue)
	hwnd, _, err := procCreateWindowEx.Call(wsExToolWindow, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(windowName)), wsPopup, 0, 0, 0, 0, 0, 0, 0, module, 0)
	if hwnd == 0 {
		ready <- err
		return
	}
	runtime.KeepAlive(className)
	runtime.KeepAlive(windowName)
	if !t.villain {
		// The state is learned from the first WTS transition received by this
		// tray window. Thereafter duplicate lock/unlock broadcasts are ignored
		// regardless of how far apart Windows delivers them.
		activeSessionLocked = false
		activeSessionStateKnown = false
		if ok, _, callErr := procWTSRegisterSessionNotification.Call(hwnd, notifyForThisSession); ok != 0 {
			activeSessionNotificationsRegistered = true
		} else {
			log.Printf("Windows session notifications are unavailable; lock/unlock triggers will not fire (%v)", callErr)
		}
	}
	var icon uintptr
	if iconPath != "" {
		p, _ := syscall.UTF16PtrFromString(filepath.Clean(iconPath))
		icon, _, _ = procLoadImage.Call(0, uintptr(unsafe.Pointer(p)), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
		runtime.KeepAlive(p)
	}
	if icon == 0 {
		// The Windows executable embeds the canonical application icon as
		// RT_GROUP_ICON resource 1. Use it when the adjacent ICO is missing.
		icon, _, _ = procLoadImage.Call(module, 1, imageIcon, 0, 0, lrDefaultSize)
	}
	if icon == 0 { // Last-resort fallback only if both application icons are unavailable.
		icon, _, _ = procLoadImage.Call(0, 32512, imageIcon, 0, 0, 0)
	}
	activeTrayEvents = t.Events
	activeTrayVillain = t.villain
	taskbarName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	if registered, _, _ := procRegisterWindowMsg.Call(uintptr(unsafe.Pointer(taskbarName))); registered != 0 {
		taskbarCreatedMessage = uint32(registered)
	}
	runtime.KeepAlive(taskbarName)
	activeNotify = notifyIconData{Size: uint32(unsafe.Sizeof(notifyIconData{})), HWnd: hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, Callback: wmTray, Icon: icon}
	tipText := "FartClock"
	if t.villain { tipText = "FartClock Villain" }
	tip, _ := syscall.UTF16FromString(tipText)
	copy(activeNotify.Tip[:], tip)
	if ok, _, err := procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&activeNotify))); ok == 0 {
		// LoadImageW returned a process-owned icon handle because LR_SHARED
		// was not requested. Release it even when Explorer rejects NIM_ADD.
		activeTrayEvents = nil
		if activeSessionNotificationsRegistered {
			procWTSUnRegisterSessionNotification.Call(hwnd)
			activeSessionNotificationsRegistered = false
		}
		activeNotify = notifyIconData{}
		taskbarCreatedMessage = 0
		if icon != 0 {
			procDestroyIcon.Call(icon)
		}
		ready <- err
		return
	}
	ready <- nil
	var msg message
	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
	if activeSessionNotificationsRegistered {
		if ok, _, callErr := procWTSUnRegisterSessionNotification.Call(hwnd); ok == 0 {
			log.Printf("could not unregister Windows session notifications: %v", callErr)
		}
		activeSessionNotificationsRegistered = false
	}
	procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&activeNotify)))
	if icon != 0 {
		procDestroyIcon.Call(icon)
	}
}

func shouldTriggerSessionEnding(endSession bool) bool { return endSession }

func dispatchSessionEnding(endSession bool) {
	if shouldTriggerSessionEnding(endSession) {
		sendTray("session_ending")
	}
}

// shouldWakeSchedulerForWindowsMessage identifies broadcasts that can change
// local wall-clock scheduling: system time, regional/time-zone settings and
// automatic/manual resume from a suspended state.
func shouldWakeSchedulerForWindowsMessage(message uint32, wparam uintptr) bool {
	switch message {
	case wmTimeChange, wmSettingChange:
		return true
	case wmPowerBroadcast:
		switch uint32(wparam) {
		case pbtApmResumeSuspend, pbtApmResumeAutomatic, pbtApmResumeCritical:
			return true
		}
	}
	return false
}

func shouldNotifyHostScheduler(villain bool, message uint32, wparam uintptr) bool {
	return !villain && shouldWakeSchedulerForWindowsMessage(message, wparam)
}

func sessionEventForWTSCode(code uintptr) string {
	switch uint32(code) {
	case wtsSessionLock:
		return "session_lock"
	case wtsSessionUnlock:
		return "session_unlock"
	default:
		return ""
	}
}

// sessionEventTransitionForWTSCode turns WTS notifications into state
// transitions rather than treating every broadcast as a new event. WTS lock
// and unlock messages can be repeated around Fast User Switching; only a
// change from the last observed state is emitted. An unknown initial state
// accepts the first valid transition so a tray launched mid-session still
// reports the next lock or unlock.
func sessionEventTransitionForWTSCode(code uintptr, stateKnown, currentlyLocked bool) (event string, nextKnown, nextLocked bool) {
	switch uint32(code) {
	case wtsSessionLock:
		if stateKnown && currentlyLocked {
			return "", stateKnown, currentlyLocked
		}
		return "session_lock", true, true
	case wtsSessionUnlock:
		if stateKnown && !currentlyLocked {
			return "", stateKnown, currentlyLocked
		}
		return "session_unlock", true, false
	default:
		return "", stateKnown, currentlyLocked
	}
}

func handleTaskbarCreated(message, registered uint32, reAdd func() bool) (handled, restored bool) {
	if registered == 0 || message != registered {
		return false, false
	}
	if reAdd == nil {
		return true, false
	}
	return true, reAdd()
}

func trayWndProc(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	// Explorer recreates the notification area after a shell restart. Re-add
	// the existing icon so the app remains reachable without restarting.
	if handled, restored := handleTaskbarCreated(msg, taskbarCreatedMessage, func() bool {
		ok, _, _ := procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&activeNotify)))
		return ok != 0
	}); handled {
		if !restored {
			log.Print("could not restore the FartClock notification-area icon after the Windows shell restarted")
		}
		return 0
	}
	switch msg {
	case wmTray:
		if uint32(lparam) == wmLButtonDblClk {
			if activeTrayVillain {
				sendTray("open")
			} else {
				sendTray("play")
			}
			return 0
		}
		if uint32(lparam) == wmRButtonUp || uint32(lparam) == wmContextMenu {
			showTrayMenu(hwnd)
			return 0
		}
	case wmCommand:
		if action := trayActionForCommand(wparam); action != "" {
			sendTray(action)
		}
		return 0
	case wmSettingChange, wmTimeChange, wmPowerBroadcast:
		if shouldNotifyHostScheduler(activeTrayVillain, msg, wparam) {
			sendTray("schedule_clock_change")
			if msg == wmPowerBroadcast {
				return 1 // acknowledge the resume notification
			}
		}
		if msg != wmPowerBroadcast {
			return 0
		}
	case wmWtsSessionChange:
		if !activeTrayVillain {
			action, known, locked := sessionEventTransitionForWTSCode(wparam, activeSessionStateKnown, activeSessionLocked)
			activeSessionStateKnown, activeSessionLocked = known, locked
			if action != "" {
				sendTray(action)
			}
		}
		return 0
	case wmEndSession:
		if !activeTrayVillain {
			dispatchSessionEnding(wparam != 0)
		}
		// dispatchSessionEnding only makes a non-blocking queue attempt. Audio
		// work is handled outside this window procedure; never veto or delay
		// Windows shutdown for a best-effort sound.
		return 0
	case wmClose:
		// Restart Manager and an orderly installer shutdown send WM_CLOSE.
		// Route it through the normal app exit path so the HTTP server, hooks,
		// tray icon and single-instance mutex are released in order.
		sendTray("exit")
		return 0
	case wmDestroy:
		procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&activeNotify)))
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, uintptr(msg), wparam, lparam)
	return r
}
func trayActionForCommand(command uintptr) string {
	if activeTrayVillain {
		switch uint16(command) {
		case cmdVillainOpen:
			return "open"
		case cmdVillainScan:
			return "scan"
		case cmdVillainExit:
			return "exit"
		case cmdVillainStartup:
			return "toggle_startup"
		default:
			return ""
		}
	}
	switch uint16(command) {
	case cmdPlay:
		return "play"
	case cmdToggle:
		return "toggle"
	case cmdPause15:
		return "pause15"
	case cmdPause60:
		return "pause60"
	case cmdResume:
		return "resume"
	case cmdOpen:
		return "open"
	case cmdCopy:
		return "copy"
	case cmdManageDevices:
		return "manage_devices"
	case cmdStartup:
		return "toggle_startup"
	case cmdExit:
		return "exit"
	default:
		return ""
	}
}

// sendTray never waits for the event consumer. A full or unavailable queue
// drops the notification; this is intentional for WM_ENDSESSION, where
// blocking the window procedure could delay Windows shutdown.
func sendTray(v string) {
	if activeTrayEvents == nil {
		return
	}
	select {
	case activeTrayEvents <- v:
	default:
	}
}
func showTrayMenu(hwnd uintptr) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	appendItem := func(id uintptr, label string, checked bool) {
		p, _ := syscall.UTF16PtrFromString(label)
		flags := uintptr(mfString)
		if checked { flags |= mfChecked }
		procAppendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(p)))
		runtime.KeepAlive(p)
	}
	if activeTrayVillain {
		appendItem(cmdVillainOpen, "Open FartClock Villain", false)
		appendItem(cmdVillainScan, "Scan for FartClock hosts", false)
		startupEnabled, startupErr := VillainStartupEnabled()
		if startupErr != nil {
			log.Printf("could not read Villain Windows startup preference: %v", startupErr)
		}
		appendItem(cmdVillainStartup, "Start Villain when I sign in", startupErr == nil && startupEnabled)
		procAppendMenu.Call(menu, 0x0800, 0, 0)
		appendItem(cmdVillainExit, "Exit FartClock Villain", false)
		var cursor point
		procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
		procSetForegroundWindow.Call(hwnd)
		selected, _, _ := procTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(cursor.X), uintptr(cursor.Y), 0, hwnd, 0)
		runtime.KeepAlive(&cursor)
		if selected != 0 {
			trayWndProc(hwnd, wmCommand, selected, 0)
		}
		procDestroyMenu.Call(menu)
		return
	}
	appendItem(cmdPlay, "Play fart now", false)
	appendItem(cmdToggle, "Enable / disable farting", false)
	procAppendMenu.Call(menu, 0x0800, 0, 0)
	appendItem(cmdPause15, "Pause for 15 minutes", false)
	appendItem(cmdPause60, "Pause for 1 hour", false)
	appendItem(cmdResume, "Resume", false)
	procAppendMenu.Call(menu, 0x0800, 0, 0)
	appendItem(cmdOpen, "Open dashboard", false)
	appendItem(cmdCopy, "Copy dashboard address", false)
	appendItem(cmdManageDevices, "Manage devices", false)
	procAppendMenu.Call(menu, 0x0800, 0, 0)
	startupEnabled, startupErr := StartupEnabled()
	if startupErr != nil { log.Printf("could not read Windows startup preference: %v", startupErr) }
	appendItem(cmdStartup, "Start FartClock when I sign in", startupErr == nil && startupEnabled)
	procAppendMenu.Call(menu, 0x0800, 0, 0)
	appendItem(cmdExit, "Exit FartClock", false)
	var p point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	procSetForegroundWindow.Call(hwnd)
	id, _, _ := procTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(p.X), uintptr(p.Y), 0, hwnd, 0)
	runtime.KeepAlive(&p)
	if id != 0 { // Reuse the same command dispatch path.
		trayWndProc(hwnd, wmCommand, id, 0)
	}
	procDestroyMenu.Call(menu)
}
