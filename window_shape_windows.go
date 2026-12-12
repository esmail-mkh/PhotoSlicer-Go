//go:build windows

package main

import (
	"os"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// The frameless window has no native frame, so its corners are square unless we
// round them:
//   - Windows 11 (build 22000+) rounds windows itself; we only make the choice
//     explicit.
//   - Windows 10 cannot, so the window is clipped to a rounded rectangle with a
//     window region. A region has no anti-aliasing, so the frontend also draws a
//     one pixel rim along the same curve (.window-frame) to soften the edge.

const (
	wailsWindowClass      = "wailsWindow" // Wails' default window class
	windows11FirstBuild   = 22000
	dwmwaCloak            = 13 // DWMWA_CLOAK
	dwmwaWindowCornerPref = 33 // DWMWA_WINDOW_CORNER_PREFERENCE
	dwmwcpRound           = 2  // DWMWCP_ROUND
	defaultDPI            = 96

	gwlExStyle          = ^uintptr(19) // GWL_EXSTYLE (-20)
	wsExAppWindow       = 0x00040000
	wsExToolWindow      = 0x00000080
	swHide              = 0 // SW_HIDE
	swMaximize          = 3 // SW_MAXIMIZE
	swShowNoActivate    = 4 // SW_SHOWNOACTIVATE
	swRestore           = 9 // SW_RESTORE
	pwRenderFullContent = 2 // PW_RENDERFULLCONTENT
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")
	ntdll  = syscall.NewLazyDLL("ntdll.dll")
	dwmapi = syscall.NewLazyDLL("dwmapi.dll")

	procEnumWindows              = user32.NewProc("EnumWindows")
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	procGetClassNameW            = user32.NewProc("GetClassNameW")
	procIsWindow                 = user32.NewProc("IsWindow")
	procIsZoomed                 = user32.NewProc("IsZoomed")
	procShowWindow               = user32.NewProc("ShowWindow")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procGetWindowLongPtrW        = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW        = user32.NewProc("SetWindowLongPtrW")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procSetWindowRgn             = user32.NewProc("SetWindowRgn")
	procGetDpiForWindow          = user32.NewProc("GetDpiForWindow")
	procGetDC                    = user32.NewProc("GetDC")
	procReleaseDC                = user32.NewProc("ReleaseDC")
	procPrintWindow              = user32.NewProc("PrintWindow")
	procCreateRoundRectRgn       = gdi32.NewProc("CreateRoundRectRgn")
	procCreateCompatibleDC       = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC                 = gdi32.NewProc("DeleteDC")
	procCreateCompatibleBitmap   = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject             = gdi32.NewProc("SelectObject")
	procDeleteObject             = gdi32.NewProc("DeleteObject")
	procGetPixel                 = gdi32.NewProc("GetPixel")
	procRtlGetVersion            = ntdll.NewProc("RtlGetVersion")
	procDwmSetWindowAttribute    = dwmapi.NewProc("DwmSetWindowAttribute")
)

type rect struct{ left, top, right, bottom int32 }

// osVersionInfoEx is OSVERSIONINFOEXW.
type osVersionInfoEx struct {
	size         uint32
	major, minor uint32
	build        uint32
	platform     uint32
	csdVersion   [128]uint16
	spMajor      uint16
	spMinor      uint16
	suiteMask    uint16
	productType  byte
	reserved     byte
}

var (
	shapeMu   sync.Mutex
	appWindow uintptr

	// EnumWindows callbacks cannot be released, so there is exactly one.
	enumPid      uint32
	enumFound    uintptr
	enumCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != enumPid {
			return 1 // keep looking
		}
		name := make([]uint16, 64)
		n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
		if syscall.UTF16ToString(name[:n]) != wailsWindowClass {
			return 1
		}
		enumFound = hwnd
		return 0 // stop
	})
)

// findAppWindow returns this process's main window, or 0 if it does not exist
// yet. The caller must hold shapeMu.
func findAppWindow() uintptr {
	if appWindow != 0 {
		if ok, _, _ := procIsWindow.Call(appWindow); ok != 0 {
			return appWindow
		}
		appWindow = 0
	}
	enumPid = uint32(os.Getpid())
	enumFound = 0
	procEnumWindows.Call(enumCallback, 0)
	appWindow = enumFound
	return appWindow
}

func windowsBuild() uint32 {
	var info osVersionInfoEx
	info.size = uint32(unsafe.Sizeof(info))
	if status, _, _ := procRtlGetVersion.Call(uintptr(unsafe.Pointer(&info))); status != 0 {
		return 0
	}
	return info.build
}

func applyWindowShape(radius int) {
	shapeMu.Lock()
	defer shapeMu.Unlock()

	hwnd := findAppWindow()
	if hwnd == 0 {
		return
	}

	if windowsBuild() >= windows11FirstBuild {
		preference := uint32(dwmwcpRound)
		procDwmSetWindowAttribute.Call(hwnd, dwmwaWindowCornerPref, uintptr(unsafe.Pointer(&preference)), unsafe.Sizeof(preference))
		return
	}

	// Maximised windows fill the screen, so they stay square
	if zoomed, _, _ := procIsZoomed.Call(hwnd); zoomed != 0 || radius <= 0 {
		procSetWindowRgn.Call(hwnd, 0, 1)
		return
	}

	var r rect
	if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return
	}
	dpi := uintptr(defaultDPI)
	if v, _, _ := procGetDpiForWindow.Call(hwnd); v != 0 {
		dpi = v
	}
	diameter := uintptr(radius) * 2 * dpi / defaultDPI
	width, height := uintptr(r.right-r.left), uintptr(r.bottom-r.top)

	// CreateRoundRectRgn's right/bottom edges are exclusive, hence the +1
	region, _, _ := procCreateRoundRectRgn.Call(0, 0, width+1, height+1, diameter, diameter)
	if region == 0 {
		return
	}
	// The system owns the region once it is set, so it must not be deleted here
	procSetWindowRgn.Call(hwnd, region, 1)
}

// toggleMaximise maximises the window, or restores it if it already is, with
// the window API directly. Before maximising it drops the rounded region: that
// region was cut for the old size and would keep clipping the window to it.
// It reports false if the window could not be found.
func toggleMaximise() bool {
	shapeMu.Lock()
	defer shapeMu.Unlock()

	hwnd := findAppWindow()
	if hwnd == 0 {
		return false
	}
	if zoomed, _, _ := procIsZoomed.Call(hwnd); zoomed != 0 {
		procShowWindow.Call(hwnd, swRestore)
		return true
	}
	procSetWindowRgn.Call(hwnd, 0, 1)
	procShowWindow.Call(hwnd, swMaximize)
	return true
}

// cloakWindowForPreRender makes the window WS_VISIBLE while cloaked by DWM and
// temporarily marked WS_EX_TOOLWINDOW so it neither flashes on screen nor
// appears prematurely in the taskbar while WebView2 renders its initial frame.
func cloakWindowForPreRender() bool {
	shapeMu.Lock()
	defer shapeMu.Unlock()

	hwnd := findAppWindow()
	if hwnd == 0 {
		return false
	}

	cloak := uint32(1)
	hr, _, _ := procDwmSetWindowAttribute.Call(hwnd, dwmwaCloak, uintptr(unsafe.Pointer(&cloak)), unsafe.Sizeof(cloak))
	if hr != 0 {
		return false
	}
	ex, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
	procSetWindowLongPtrW.Call(hwnd, gwlExStyle, (ex&^uintptr(wsExAppWindow))|wsExToolWindow)
	procShowWindow.Call(hwnd, swShowNoActivate)
	return true
}

// restoreTaskbarStyleWhileCloaked swaps the window back from WS_EX_TOOLWINDOW
// to WS_EX_APPWINDOW while still cloaked. Windows requires a hidden->shown
// transition to register the taskbar button cleanly, so we hide and swap styles
// here; the caller then calls WindowShow, waits briefly for repaint, and uncloaks.
func restoreTaskbarStyleWhileCloaked() {
	shapeMu.Lock()
	defer shapeMu.Unlock()

	hwnd := findAppWindow()
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, swHide)
	ex, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
	procSetWindowLongPtrW.Call(hwnd, gwlExStyle, (ex&^uintptr(wsExToolWindow))|wsExAppWindow)
}

// uncloakWindow clears DWMWA_CLOAK so the pre-rendered window appears on screen
// and ensures it is brought to the foreground.
func uncloakWindow() {
	shapeMu.Lock()
	defer shapeMu.Unlock()

	hwnd := findAppWindow()
	if hwnd == 0 {
		return
	}
	cloak := uint32(0)
	procDwmSetWindowAttribute.Call(hwnd, dwmwaCloak, uintptr(unsafe.Pointer(&cloak)), unsafe.Sizeof(cloak))
	procSetForegroundWindow.Call(hwnd)
}

// isWindowPainted snapshots the window's DWM/DirectComposition surface via
// PrintWindow(PW_RENDERFULLCONTENT) and reports whether WebView2 has presented
// actual UI pixels rather than only a flat dark background.
func isWindowPainted(hwnd uintptr) bool {
	var r rect
	if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return false
	}
	w, h := r.right-r.left, r.bottom-r.top
	if w <= 0 || h <= 0 {
		return false
	}

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return false
	}
	defer procReleaseDC.Call(0, screenDC)

	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return false
	}
	defer procDeleteDC.Call(memDC)

	bmp, _, _ := procCreateCompatibleBitmap.Call(screenDC, uintptr(w), uintptr(h))
	if bmp == 0 {
		return false
	}
	defer procDeleteObject.Call(bmp)

	old, _, _ := procSelectObject.Call(memDC, bmp)
	defer procSelectObject.Call(memDC, old)

	if ok, _, _ := procPrintWindow.Call(hwnd, memDC, pwRenderFullContent); ok == 0 {
		return false
	}

	distinct := make(map[uint32]struct{}, 16)
	var minLuma, maxLuma uint32 = 255, 0
	brightCount := 0
	for _, fy := range []float64{0.03, 0.08, 0.16, 0.30, 0.50, 0.70, 0.85, 0.92} {
		py := int32(float64(h) * fy)
		for _, fx := range []float64{0.18, 0.35, 0.50, 0.65, 0.82} {
			px := int32(float64(w) * fx)
			c, _, _ := procGetPixel.Call(memDC, uintptr(px), uintptr(py))
			cu := uint32(c)
			distinct[cu] = struct{}{}
			red := cu & 0xff
			green := (cu >> 8) & 0xff
			blue := (cu >> 16) & 0xff
			luma := (red*299 + green*587 + blue*114) / 1000
			if luma < minLuma {
				minLuma = luma
			}
			if luma > maxLuma {
				maxLuma = luma
			}
			if red > 32 || green > 32 || blue > 38 {
				brightCount++
			}
		}
	}

	return len(distinct) >= 5 && brightCount >= 2 && (maxLuma-minLuma) >= 18
}

// waitForWindowPaint polls until WebView2's GPU compositor has committed a
// painted frame to DWM, or until maxWait elapses. While polling, the window
// stays cloaked so the user never sees a blank black frame during WebView2 GPU
// cold-start.
func waitForWindowPaint(maxWait time.Duration) {
	shapeMu.Lock()
	hwnd := findAppWindow()
	shapeMu.Unlock()
	if hwnd == 0 {
		return
	}

	deadline := time.Now().Add(maxWait)
	for {
		if isWindowPainted(hwnd) {
			return
		}
		if time.Now().After(deadline) {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
}
