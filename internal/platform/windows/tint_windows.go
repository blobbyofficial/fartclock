//go:build windows

package windows

import (
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/blobbyofficial/fartclock/internal/config"
)

const (
	wsExLayered      = 0x00080000
	wsExTransparent  = 0x00000020
	wsExNoActivate   = 0x08000000
	wsExTopmost      = 0x00000008
	wsPopupTint      = 0x80000000
	swShowNoActivate = 4
	lwaAlpha         = 0x00000002
	swpNoActivate    = 0x0010
	swpShowWindow    = 0x0040
	gwlExStyle       = -20
	wmEraseBkgnd     = 0x0014
	wmPaint          = 0x000F
	smCXScreen       = 0
	smCYScreen       = 1
	smXVScreen       = 76
	smYVScreen       = 77
	smCXVScreen      = 78
	smCYVScreen      = 79
)

type rect struct{ Left, Top, Right, Bottom int32 }
type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}
type paintStruct struct {
	HDC       uintptr
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}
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

var (
	tintUser32                     = syscall.NewLazyDLL("user32.dll")
	tintGDI                        = syscall.NewLazyDLL("gdi32.dll")
	procRegisterClass              = tintUser32.NewProc("RegisterClassW")
	procTintCreateWindow           = tintUser32.NewProc("CreateWindowExW")
	procTintDefWindowProc          = tintUser32.NewProc("DefWindowProcW")
	procSetLayeredWindowAttributes = tintUser32.NewProc("SetLayeredWindowAttributes")
	procTintShowWindow             = tintUser32.NewProc("ShowWindow")
	procTintUpdateWindow           = tintUser32.NewProc("UpdateWindow")
	procTintSetWindowPos           = tintUser32.NewProc("SetWindowPos")
	procTintDestroyWindow          = tintUser32.NewProc("DestroyWindow")
	procTintGetSystemMetrics       = tintUser32.NewProc("GetSystemMetrics")
	procTintBeginPaint             = tintUser32.NewProc("BeginPaint")
	procTintEndPaint               = tintUser32.NewProc("EndPaint")
	procTintGetClientRect          = tintUser32.NewProc("GetClientRect")
	procTintFillRect               = tintUser32.NewProc("FillRect")
	procCreateSolidBrush           = tintGDI.NewProc("CreateSolidBrush")
	procDeleteObject               = tintGDI.NewProc("DeleteObject")
	procSleep                      = syscall.NewLazyDLL("kernel32.dll").NewProc("Sleep")
	procSetThreadDPIContext        = tintUser32.NewProc("SetThreadDpiAwarenessContext")
	procEnumDisplayMonitors        = tintUser32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfo             = tintUser32.NewProc("GetMonitorInfoW")
)
var (
	tintBrush      uintptr
	tintMutex      sync.Mutex
	tintGeneration atomic.Uint64
	tintSettings   atomic.Value // config.Settings
)

// UpdateTintSettings cancels a visible overlay immediately when the user
// disables the tint. The generation token lets the owning window thread close
// its own window and release its GDI resources safely.
func UpdateTintSettings(s config.Settings) {
	tintSettings.Store(s)
	if !s.TintEnabled || s.TintOpacity <= 0 {
		tintGeneration.Add(1)
	}
}

func tintSettingsForRequest(fallback config.Settings) config.Settings {
	if current := tintSettings.Load(); current != nil {
		return current.(config.Settings)
	}
	return fallback
}

// tintSnapshot keeps the settings snapshot and its cancellation token
// consistent if a disable update races with an incoming playback request.
func tintSnapshot(fallback config.Settings) (config.Settings, uint64) {
	for {
		generation := tintGeneration.Load()
		settings := tintSettingsForRequest(fallback)
		if generation == tintGeneration.Load() {
			return settings, generation
		}
	}
}

func ShowTint(s config.Settings) {
	s, generation := tintSnapshot(s)
	if !s.TintEnabled || s.TintOpacity <= 0 {
		return
	}
	go showTint(s, generation)
}

func showTint(s config.Settings, generation uint64) {
	if !tintMutex.TryLock() {
		return
	} // Never stack/queue multiple desktop overlays.
	defer tintMutex.Unlock()
	if !tintGenerationCurrent(generation) {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// Make only the temporary overlay thread per-monitor DPI-aware. Changing
	// process-wide DPI awareness after the tray window exists can destabilise
	// other windows in the same process.
	previousDPIContext, _, _ := procSetThreadDPIContext.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2 (-4)
	if previousDPIContext != 0 {
		defer procSetThreadDPIContext.Call(previousDPIContext)
	}
	name, _ := syscall.UTF16PtrFromString("FartClockTintOverlay")
	module, _, _ := procGetModuleHandle.Call(0)
	color := parseColour(s.TintColour)
	brush, _, _ := procCreateSolidBrush.Call(color)
	if brush == 0 {
		return
	}
	tintBrush = brush
	callback := syscall.NewCallback(tintWndProc)
	wc := wndClass{WndProc: callback, Instance: module, Background: brush, ClassName: name}
	if atom, _, err := procRegisterClass.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 && err != syscall.Errno(1410) {
		procDeleteObject.Call(brush)
		return
	}
	x, y, w, h := tintBounds(s.TintMonitor)
	caption, _ := syscall.UTF16PtrFromString("")
	hwnd, _, _ := procTintCreateWindow.Call(wsExLayered|wsExTransparent|wsExNoActivate|wsExTopmost, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(caption)), wsPopupTint, uintptr(int32(x)), uintptr(int32(y)), uintptr(uint32(w)), uintptr(uint32(h)), 0, 0, module, 0)
	if hwnd == 0 {
		procDeleteObject.Call(brush)
		return
	}
	defer func() {
		procTintDestroyWindow.Call(hwnd)
		procDeleteObject.Call(brush)
		tintBrush = 0
	}()
	if !tintGenerationCurrent(generation) {
		return
	}
	// Layered windows can be visible as soon as they are shown. Set the
	// initial alpha first so the fade never flashes at full opacity.
	procSetLayeredWindowAttributes.Call(hwnd, 0, 0, lwaAlpha)
	procTintShowWindow.Call(hwnd, swShowNoActivate)
	procTintSetWindowPos.Call(hwnd, ^uintptr(0), uintptr(int32(x)), uintptr(int32(y)), uintptr(uint32(w)), uintptr(uint32(h)), swpNoActivate|swpShowWindow)
	procTintUpdateWindow.Call(hwnd)
	fade := func(from, to byte, duration int) bool {
		if !tintGenerationCurrent(generation) {
			return false
		}
		steps := tintFadeSteps(duration)
		if steps == 0 {
			procSetLayeredWindowAttributes.Call(hwnd, 0, uintptr(to), lwaAlpha)
			return tintGenerationCurrent(generation)
		}
		for i := 0; i <= steps; i++ {
			if !tintGenerationCurrent(generation) {
				return false
			}
			a := tintFadeAlpha(from, to, i, steps)
			procSetLayeredWindowAttributes.Call(hwnd, 0, uintptr(a), lwaAlpha)
			if i < steps {
				if delay := tintFadeDelay(duration, steps, i); delay > 0 && !waitTintDelay(generation, delay) {
					return false
				}
			}
		}
		return tintGenerationCurrent(generation)
	}
	maxAlpha := byte(s.TintOpacity * 255 / 100)
	if !fade(0, maxAlpha, s.TintFadeInMS) {
		return
	}
	fade(maxAlpha, 0, s.TintFadeOutMS)

}

func tintGenerationCurrent(generation uint64) bool {
	return tintGeneration.Load() == generation
}

// waitTintDelay sleeps in short slices so disabling the overlay does not have
// to wait for a long fade-frame delay to finish.
func waitTintDelay(generation uint64, duration int) bool {
	for remaining := duration; remaining > 0; {
		if !tintGenerationCurrent(generation) {
			return false
		}
		chunk := remaining
		if chunk > 20 {
			chunk = 20
		}
		procSleep.Call(uintptr(chunk))
		remaining -= chunk
	}
	return tintGenerationCurrent(generation)
}

func tintFadeSteps(duration int) int {
	if duration <= 0 {
		return 0
	}
	steps := 12
	if duration < steps {
		steps = duration
	}
	return steps
}

// tintFadeAlpha returns the interpolated opacity for a frame in [0, steps].
func tintFadeAlpha(from, to byte, frame, steps int) byte {
	if steps <= 0 || frame >= steps {
		return to
	}
	if frame <= 0 {
		return from
	}
	return byte(int(from) + (int(to)-int(from))*frame/steps)
}

// tintFadeDelay distributes integer milliseconds over the fade frames so the
// delays sum to the requested duration instead of adding one extra sleep.
func tintFadeDelay(duration, steps, frame int) int {
	if duration <= 0 || steps <= 0 || frame < 0 || frame >= steps {
		return 0
	}
	return ((frame + 1) * duration / steps) - (frame * duration / steps)
}

func tintWndProc(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		var r rect
		procTintGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		procTintFillRect.Call(wparam, uintptr(unsafe.Pointer(&r)), tintBrush)
		return 1
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procTintBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var r rect
		procTintGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		procTintFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), tintBrush)
		procTintEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	r, _, _ := procTintDefWindowProc.Call(hwnd, uintptr(msg), wparam, lparam)
	return r
}
func tintBounds(mode string) (int, int, int, int) {
	if strings.EqualFold(mode, "random") {
		monitors := enumerateMonitors()
		if len(monitors) > 0 {
			r := monitors[rand.IntN(len(monitors))]
			return int(r.Left), int(r.Top), int(r.Right - r.Left), int(r.Bottom - r.Top)
		}
	}
	if strings.EqualFold(mode, "primary") {
		w, _, _ := procTintGetSystemMetrics.Call(smCXScreen)
		h, _, _ := procTintGetSystemMetrics.Call(smCYScreen)
		return 0, 0, int(w), int(h)
	}
	x, _, _ := procTintGetSystemMetrics.Call(smXVScreen)
	y, _, _ := procTintGetSystemMetrics.Call(smYVScreen)
	w, _, _ := procTintGetSystemMetrics.Call(smCXVScreen)
	h, _, _ := procTintGetSystemMetrics.Call(smCYVScreen)
	return int(int32(x)), int(int32(y)), int(w), int(h)
}

func enumerateMonitors() []rect {
	monitors := []rect{}
	callback := syscall.NewCallback(func(hMonitor, hdc, monitorRect, data uintptr) uintptr {
		info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
		ok, _, _ := procGetMonitorInfo.Call(hMonitor, uintptr(unsafe.Pointer(&info)))
		if ok != 0 {
			monitors = append(monitors, info.Monitor)
		}
		return 1
	})
	procEnumDisplayMonitors.Call(0, 0, callback, 0)
	return monitors
}
func parseColour(s string) uintptr {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return 0x00321f18
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0x00321f18
	}
	r := uintptr((n >> 16) & 255)
	g := uintptr((n >> 8) & 255)
	b := uintptr(n & 255)
	return b<<16 | g<<8 | r
}
