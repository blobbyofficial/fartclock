//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/blobbyofficial/fartclock/internal/discovery"
	"github.com/blobbyofficial/fartclock/internal/platform/windows"
)

const (
	wmCreate           = 0x0001
	wmDestroy          = 0x0002
	wmClose            = 0x0010
	wmCommand          = 0x0111
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	wsBorder           = 0x00800000
	wsVScroll          = 0x00200000
	wsTabStop          = 0x00010000
	lbAddString        = 0x0180
	lbResetContent     = 0x0184
	lbSetCurSel        = 0x0186
	lbGetCurSel        = 0x0188
	lbNotify           = 0x0001
	lbnDblClk          = 2
	buttonRescan       = 101
	buttonOpen         = 102
	finderList         = 103
	wmFinderComplete   = 0x8001
	wmSetIcon          = 0x0080
	imageIcon          = 1
	lrLoadFromFile     = 0x0010
	lrDefaultSize      = 0x0040
	iconSmall          = 0
	iconBig            = 1
)

type wndClass struct {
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
}
type message struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procRegisterClass    = user32.NewProc("RegisterClassW")
	procCreateWindow     = user32.NewProc("CreateWindowExW")
	procShowWindow       = user32.NewProc("ShowWindow")
	procUpdateWindow     = user32.NewProc("UpdateWindow")
	procGetMessage       = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessage  = user32.NewProc("DispatchMessageW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procSendMessage      = user32.NewProc("SendMessageW")
	procSetWindowText    = user32.NewProc("SetWindowTextW")
	procPostMessage      = user32.NewProc("PostMessageW")
	procPostQuit         = user32.NewProc("PostQuitMessage")
	procGetModule        = syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW")
	procLoadIconImage    = user32.NewProc("LoadImageW")
	procDestroyIcon      = user32.NewProc("DestroyIcon")
	procEnableWindow     = user32.NewProc("EnableWindow")
	procGetStockObject   = syscall.NewLazyDLL("gdi32.dll").NewProc("GetStockObject")
)
var (
	mainWindowMu sync.Mutex
	mainWindow   uintptr
	listWindow   uintptr
	statusWindow uintptr
	rescanButton uintptr
	openButton   uintptr
	appIcon      uintptr
	servers      []discovery.Advertisement
	pendingMu    sync.Mutex
	pendingScan  *scanResult
	scanActive   atomic.Bool
)

type scanResult struct {
	servers []discovery.Advertisement
	err     error
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, _ := syscall.UTF16PtrFromString("FartClockFinderWindow")
	title, _ := syscall.UTF16PtrFromString("FartClock Finder")
	module, _, _ := procGetModule.Call(0)
	if exe, err := os.Executable(); err == nil {
		iconPath, _ := syscall.UTF16PtrFromString(filepath.Join(filepath.Dir(exe), "assets", "icon.ico"))
		appIcon, _, _ = procLoadIconImage.Call(0, uintptr(unsafe.Pointer(iconPath)), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
		runtime.KeepAlive(iconPath)
	}
	cb := syscall.NewCallback(wndProc)
	wc := wndClass{WndProc: cb, Instance: module, Background: 6, ClassName: class, Icon: appIcon}
	if atom, _, err := procRegisterClass.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 && err != syscall.Errno(1410) {
		messageBox("FartClock Finder could not start.", "FartClock Finder")
		if appIcon != 0 {
			procDestroyIcon.Call(appIcon)
		}
		return
	}
	runtime.KeepAlive(class)
	runtime.KeepAlive(&wc)
	hwnd, _, _ := procCreateWindow.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), wsOverlappedWindow, 0x80000000, 0x80000000, 580, 410, 0, 0, module, 0)
	runtime.KeepAlive(class)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		messageBox("The Finder window could not be created.", "FartClock Finder")
		if appIcon != 0 {
			procDestroyIcon.Call(appIcon)
		}
		return
	}
	mainWindowMu.Lock()
	mainWindow = hwnd
	mainWindowMu.Unlock()
	if appIcon != 0 {
		procSendMessage.Call(hwnd, wmSetIcon, iconSmall, appIcon)
		procSendMessage.Call(hwnd, wmSetIcon, iconBig, appIcon)
	}
	procShowWindow.Call(hwnd, 1)
	procUpdateWindow.Call(hwnd)
	var msg message
	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
	if appIcon != 0 {
		procDestroyIcon.Call(appIcon)
	}
}

func wndProc(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmCreate:
		createControl(hwnd, "STATIC", "Find FartClock computers on your local network.", 0, 18, 18, 530, 28)
		listWindow = createControl(hwnd, "LISTBOX", "", finderList, 18, 58, 530, 230)
		rescanButton = createControl(hwnd, "BUTTON", "Scan again", buttonRescan, 18, 305, 145, 34)
		openButton = createControl(hwnd, "BUTTON", "Open dashboard", buttonOpen, 173, 305, 145, 34)
		procEnableWindow.Call(openButton, 0)
		statusWindow = createControl(hwnd, "STATIC", "Searching your local network…", 0, 18, 355, 560, 24)
		refreshServers()
		return 0
	case wmFinderComplete:
		applyScanResult()
		return 0
	case wmCommand:
		id := uint16(wparam)
		notify := uint16(lparam >> 16)
		if id == buttonRescan {
			refreshServers()
			return 0
		}
		if id == buttonOpen || (id == finderList && notify == lbnDblClk) {
			openSelected()
			return 0
		}
	case wmClose:
		user32.NewProc("DestroyWindow").Call(hwnd)
		return 0
	case wmDestroy:
		// Serialize clearing the HWND with the completion post so a scan worker
		// cannot target a stale window handle after Finder closes.
		mainWindowMu.Lock()
		if mainWindow == hwnd {
			mainWindow = 0
		}
		mainWindowMu.Unlock()
		procPostQuit.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, uintptr(msg), wparam, lparam)
	return r
}
func createControl(parent uintptr, class, text string, id, x, y, w, h int) uintptr {
	c, _ := syscall.UTF16PtrFromString(class)
	t, _ := syscall.UTF16PtrFromString(text)
	style := uintptr(wsChild | wsVisible)
	if class == "LISTBOX" {
		style |= wsBorder | wsVScroll | wsTabStop | lbNotify
	}
	if class == "BUTTON" {
		style |= wsTabStop
	}
	hwnd, _, _ := procCreateWindow.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), 0, 0)
	font, _, _ := procGetStockObject.Call(17) // DEFAULT_GUI_FONT
	if hwnd != 0 && font != 0 {
		procSendMessage.Call(hwnd, 0x0030, font, 1)
	}
	runtime.KeepAlive(c)
	runtime.KeepAlive(t)
	return hwnd
}
func setControlText(hwnd uintptr, text string) {
	p, _ := syscall.UTF16PtrFromString(text)
	procSetWindowText.Call(hwnd, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}
func addListItem(hwnd uintptr, text string) {
	p, _ := syscall.UTF16PtrFromString(text)
	procSendMessage.Call(hwnd, lbAddString, 0, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}
func postFinderComplete(post func(uintptr)) {
	mainWindowMu.Lock()
	defer mainWindowMu.Unlock()
	if mainWindow != 0 && post != nil {
		post(mainWindow)
	}
}

func refreshServers() {
	if !scanActive.CompareAndSwap(false, true) {
		return
	}
	procEnableWindow.Call(rescanButton, 0)
	procEnableWindow.Call(openButton, 0)
	servers = nil
	setControlText(statusWindow, "Scanning the local network…")
	procSendMessage.Call(listWindow, lbResetContent, 0, 0)
	go func() {
		found, err := discovery.Discover(1400 * time.Millisecond)
		pendingMu.Lock()
		pendingScan = &scanResult{servers: found, err: err}
		pendingMu.Unlock()
		postFinderComplete(func(target uintptr) {
			procPostMessage.Call(target, wmFinderComplete, 0, 0)
		})
	}()
}

func applyScanResult() {
	defer func() { scanActive.Store(false); procEnableWindow.Call(rescanButton, 1) }()
	pendingMu.Lock()
	result := pendingScan
	pendingScan = nil
	pendingMu.Unlock()
	if result == nil {
		return
	}
	servers = result.servers
	for _, s := range servers {
		line := fmt.Sprintf("%s    %s:%d    v%s", s.Name, s.Host, s.HTTPPort, s.Version)
		addListItem(listWindow, line)
	}
	if result.err != nil {
		setControlText(statusWindow, "Network discovery failed: "+result.err.Error())
		procEnableWindow.Call(openButton, 0)
		return
	}
	if len(servers) == 0 {
		setControlText(statusWindow, "No FartClock found. Check that both devices are on the same private network.")
		procEnableWindow.Call(openButton, 0)
		return
	}
	procSendMessage.Call(listWindow, lbSetCurSel, 0, 0)
	procEnableWindow.Call(openButton, 1)
	setControlText(statusWindow, fmt.Sprintf("Found %d FartClock installation(s). Double-click one to connect.", len(servers)))
}

func openSelected() {
	index, _, _ := procSendMessage.Call(listWindow, lbGetCurSel, 0, 0)
	if int(index) < 0 || int(index) >= len(servers) {
		if len(servers) == 1 {
			index = 0
		} else {
			messageBox("Select a FartClock computer first.", "FartClock Finder")
			return
		}
	}
	s := servers[int(index)]
	url := fmt.Sprintf("http://%s:%d", s.Host, s.HTTPPort)
	if err := windows.OpenURL(url); err != nil {
		messageBox("Could not open the dashboard: "+err.Error(), "FartClock Finder")
	}
}
func messageBox(text, title string) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(title)
	user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x40)
	runtime.KeepAlive(t)
	runtime.KeepAlive(c)
}
