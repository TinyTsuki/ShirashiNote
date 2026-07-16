//go:build windows

package platform

import (
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"vanilla.xin/shirashi/internal/windowplace"
)

type NativeWindowRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

var (
	user32Assist              = windows.NewLazySystemDLL("user32.dll")
	procEnumWindowsAssist     = user32Assist.NewProc("EnumWindows")
	procIsWindowVisibleAssist = user32Assist.NewProc("IsWindowVisible")
	procIsIconicAssist        = user32Assist.NewProc("IsIconic")
	procGetClassNameAssist    = user32Assist.NewProc("GetClassNameW")
	procGetWindowRectAssist   = user32Assist.NewProc("GetWindowRect")
	dwmapiAssist              = windows.NewLazySystemDLL("dwmapi.dll")
	procDwmGetWindowAttribute = dwmapiAssist.NewProc("DwmGetWindowAttribute")
	comctl32Assist            = windows.NewLazySystemDLL("comctl32.dll")
	procSetWindowSubclass     = comctl32Assist.NewProc("SetWindowSubclass")
	procRemoveWindowSubclass  = comctl32Assist.NewProc("RemoveWindowSubclass")
	procDefSubclassProc       = comctl32Assist.NewProc("DefSubclassProc")
	procMonitorFromRectAssist = user32Assist.NewProc("MonitorFromRect")
	procGetMonitorInfoAssist  = user32Assist.NewProc("GetMonitorInfoW")
	ntdllAssist               = windows.NewLazySystemDLL("ntdll.dll")
	procRtlMoveMemoryAssist   = ntdllAssist.NewProc("RtlMoveMemory")
)

const (
	dwmwaExtendedFrameBounds = 9
	dwmwaCloaked             = 14
	monitorDefaultToNearest  = 2
	wmMovingAssist           = 0x0216
	wmNCDestroyAssist        = 0x0082
	windowMoveSubclassID     = 0x534E4150
	windowSurfaceSubclassID  = 0x53555246
)

type monitorInfoAssist struct {
	Size    uint32
	Monitor NativeWindowRect
	Work    NativeWindowRect
	Flags   uint32
}

type WindowMoveSnapState struct {
	enabled  atomic.Bool
	left     atomic.Int32
	top      atomic.Int32
	right    atomic.Int32
	bottom   atomic.Int32
	lockMu   sync.Mutex
	lock     windowplace.SnapLock
	targetAt time.Time
	targets  []windowplace.Rect
}

var (
	windowMoveSnapMu     sync.Mutex
	windowMoveSnapStates = map[uintptr]*WindowMoveSnapState{}
	windowSurfaceMu      sync.RWMutex
	windowSurfaces       = map[uintptr]windowplace.Insets{}
	windowSurfaceHooks   = map[uintptr]struct{}{}
)

func SupportsEdgeWindowAssist() bool     { return true }
func SupportsNativeWindowMoveSnap() bool { return true }

func (s *WindowMoveSnapState) SetEnabled(enabled bool) {
	if s == nil {
		return
	}
	s.enabled.Store(enabled)
	if !enabled {
		s.lockMu.Lock()
		s.lock = windowplace.SnapLock{}
		s.lockMu.Unlock()
	}
}

func (s *WindowMoveSnapState) SetSurfaceInsets(insets windowplace.Insets) {
	if s == nil {
		return
	}
	changed := s.surfaceInsets() != insets
	s.left.Store(int32(insets.Left))
	s.top.Store(int32(insets.Top))
	s.right.Store(int32(insets.Right))
	s.bottom.Store(int32(insets.Bottom))
	if changed {
		s.lockMu.Lock()
		s.lock = windowplace.SnapLock{}
		s.lockMu.Unlock()
	}
}

func (s *WindowMoveSnapState) surfaceInsets() windowplace.Insets {
	return windowplace.Insets{
		Left: int(s.left.Load()), Top: int(s.top.Load()),
		Right: int(s.right.Load()), Bottom: int(s.bottom.Load()),
	}
}

func UpdateWindowSnapSurface(hwnd uintptr, insets windowplace.Insets) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	windowSurfaceMu.Lock()
	windowSurfaces[hwnd] = insets
	windowSurfaceMu.Unlock()
	ensureWindowSurfaceCleanup(hwnd)
}

func ensureWindowSurfaceCleanup(hwnd uintptr) {
	windowSurfaceMu.Lock()
	if _, exists := windowSurfaceHooks[hwnd]; exists {
		windowSurfaceMu.Unlock()
		return
	}
	windowSurfaceHooks[hwnd] = struct{}{}
	windowSurfaceMu.Unlock()
	if ok, _, _ := procSetWindowSubclass.Call(hwnd, windowSurfaceCleanupCallback(), windowSurfaceSubclassID, 0); ok == 0 {
		windowSurfaceMu.Lock()
		delete(windowSurfaceHooks, hwnd)
		windowSurfaceMu.Unlock()
	}
}

func windowSurfaceCleanupProc(hwnd, msg, wparam, lparam, _ uintptr, _ uintptr) uintptr {
	if msg == wmNCDestroyAssist {
		windowSurfaceMu.Lock()
		delete(windowSurfaces, hwnd)
		delete(windowSurfaceHooks, hwnd)
		windowSurfaceMu.Unlock()
	}
	result, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
	return result
}

var windowSurfaceCleanupCallback = sync.OnceValue(func() uintptr {
	return syscall.NewCallback(windowSurfaceCleanupProc)
})

// VisibleTopLevelWindowRects 返回可作为吸附参照的真实顶层窗口物理坐标。
func VisibleTopLevelWindowRects(exclude uintptr) []NativeWindowRect {
	exclude = RootWindowHandle(exclude)
	rects := make([]NativeWindowRect, 0, 24)
	callback := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if hwnd == 0 || hwnd == exclude {
			return 1
		}
		if visible, _, _ := procIsWindowVisibleAssist.Call(hwnd); visible == 0 {
			return 1
		}
		if iconic, _, _ := procIsIconicAssist.Call(hwnd); iconic != 0 {
			return 1
		}
		var cloaked uint32
		if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked)); hr == 0 && cloaked != 0 {
			return 1
		}
		if ignoredAssistWindowClass(windowClassName(hwnd)) {
			return 1
		}
		rect, ok := visibleSnapWindowRect(hwnd)
		if !ok {
			return 1
		}
		if rect.Right-rect.Left < 80 || rect.Bottom-rect.Top < 60 {
			return 1
		}
		rects = append(rects, rect)
		return 1
	})
	procEnumWindowsAssist.Call(callback, 0)
	return rects
}

func visibleSnapWindowRect(hwnd uintptr) (NativeWindowRect, bool) {
	var rect NativeWindowRect
	if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&rect)), unsafe.Sizeof(rect)); hr != 0 {
		if ok, _, _ := procGetWindowRectAssist.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
			return NativeWindowRect{}, false
		}
	}
	windowSurfaceMu.RLock()
	insets, registered := windowSurfaces[RootWindowHandle(hwnd)]
	windowSurfaceMu.RUnlock()
	if registered {
		insets = scaleInsetsForWindow(hwnd, insets)
		rect.Left += int32(insets.Left)
		rect.Top += int32(insets.Top)
		rect.Right -= int32(insets.Right)
		rect.Bottom -= int32(insets.Bottom)
	}
	return rect, rect.Right > rect.Left && rect.Bottom > rect.Top
}

// CursorInsideNativeWindow 使用物理像素判断光标是否位于窗口外框内。
func CursorInsideNativeWindow(hwnd uintptr) bool {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return false
	}
	var rect NativeWindowRect
	if ok, _, _ := procGetWindowRectAssist.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		return false
	}
	x, y, ok := CursorScreenPoint()
	return ok && x >= rect.Left && x < rect.Right && y >= rect.Top && y < rect.Bottom
}

func windowClassName(hwnd uintptr) string {
	buffer := make([]uint16, 128)
	length, _, _ := procGetClassNameAssist.Call(hwnd, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	if length == 0 {
		return ""
	}
	return windows.UTF16ToString(buffer[:length])
}

func ignoredAssistWindowClass(className string) bool {
	switch strings.ToLower(strings.TrimSpace(className)) {
	case "progman", "workerw", "shell_traywnd", "shell_secondarytraywnd", "multitaskingviewframe":
		return true
	default:
		return false
	}
}

// ApplyEdgePeekRegion 只保留贴边标签附近的原生命中与绘制区域。
func ApplyEdgePeekRegion(hwnd uintptr, edge string, insets windowplace.Insets) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	var rect w32RectOV
	if ok, _, _ := procGetWindowRectOV.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		return
	}
	width := rect.Right - rect.Left
	height := rect.Bottom - rect.Top
	if width <= 0 || height <= 0 {
		return
	}
	dpi := uintptr(96)
	if value, _, _ := procGetDpiForWindow.Call(hwnd); value != 0 {
		dpi = value
	}
	peek := int32(26 * dpi / 96)
	length := int32(54 * dpi / 96)
	radius := int32(12 * dpi / 96)
	physicalInsets := scaleInsets(insets, dpi)
	surfaceLeft := int32(physicalInsets.Left)
	surfaceTop := int32(physicalInsets.Top)
	surfaceRight := width - int32(physicalInsets.Right)
	surfaceBottom := height - int32(physicalInsets.Bottom)
	surfaceWidth := surfaceRight - surfaceLeft
	surfaceHeight := surfaceBottom - surfaceTop
	if length > surfaceHeight && (edge == "left" || edge == "right") {
		length = surfaceHeight
	}
	if length > surfaceWidth && (edge == "top" || edge == "bottom") {
		length = surfaceWidth
	}
	var left, top, right, bottom int32
	switch edge {
	case "left":
		left, right = surfaceRight-peek, surfaceRight+1
		top, bottom = surfaceTop+(surfaceHeight-length)/2, surfaceTop+(surfaceHeight+length)/2
	case "right":
		left, right = surfaceLeft, surfaceLeft+peek+1
		top, bottom = surfaceTop+(surfaceHeight-length)/2, surfaceTop+(surfaceHeight+length)/2
	case "top":
		top, bottom = surfaceBottom-peek, surfaceBottom+1
		left, right = surfaceLeft+(surfaceWidth-length)/2, surfaceLeft+(surfaceWidth+length)/2
	case "bottom":
		top, bottom = surfaceTop, surfaceTop+peek+1
		left, right = surfaceLeft+(surfaceWidth-length)/2, surfaceLeft+(surfaceWidth+length)/2
	default:
		ClearWindowRegion(hwnd)
		return
	}
	hrgn, _, _ := procCreateRoundRectRgn.Call(uintptr(left), uintptr(top), uintptr(right), uintptr(bottom), uintptr(radius*2), uintptr(radius*2))
	if hrgn != 0 {
		procSetWindowRgn.Call(hwnd, hrgn, 1)
	}
}

func InstallWindowMoveSnap(hwnd uintptr, state *WindowMoveSnapState) (uninstall func(), installed bool) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 || state == nil {
		return func() {}, false
	}
	windowMoveSnapMu.Lock()
	windowMoveSnapStates[hwnd] = state
	windowMoveSnapMu.Unlock()
	callback := windowMoveSnapCallback()
	if ok, _, _ := procSetWindowSubclass.Call(hwnd, callback, windowMoveSubclassID, 0); ok == 0 {
		windowMoveSnapMu.Lock()
		delete(windowMoveSnapStates, hwnd)
		windowMoveSnapMu.Unlock()
		return func() {}, false
	}
	return func() {
		procRemoveWindowSubclass.Call(hwnd, callback, windowMoveSubclassID)
		windowMoveSnapMu.Lock()
		delete(windowMoveSnapStates, hwnd)
		windowMoveSnapMu.Unlock()
		windowSurfaceMu.Lock()
		delete(windowSurfaces, hwnd)
		windowSurfaceMu.Unlock()
	}, true
}

func windowMoveSnapProc(hwnd, msg, wparam, lparam, _ uintptr, _ uintptr) uintptr {
	windowMoveSnapMu.Lock()
	state := windowMoveSnapStates[hwnd]
	windowMoveSnapMu.Unlock()
	if msg == wmMovingAssist && lparam != 0 && state != nil && state.enabled.Load() {
		var moving NativeWindowRect
		procRtlMoveMemoryAssist.Call(uintptr(unsafe.Pointer(&moving)), lparam, unsafe.Sizeof(moving))
		state.snapMovingRect(hwnd, &moving)
		procRtlMoveMemoryAssist.Call(lparam, uintptr(unsafe.Pointer(&moving)), unsafe.Sizeof(moving))
	}
	if msg == wmNCDestroyAssist {
		windowMoveSnapMu.Lock()
		delete(windowMoveSnapStates, hwnd)
		windowMoveSnapMu.Unlock()
		windowSurfaceMu.Lock()
		delete(windowSurfaces, hwnd)
		windowSurfaceMu.Unlock()
	}
	result, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
	return result
}

var windowMoveSnapCallback = sync.OnceValue(func() uintptr {
	return syscall.NewCallback(windowMoveSnapProc)
})

func (s *WindowMoveSnapState) snapMovingRect(hwnd uintptr, moving *NativeWindowRect) {
	if moving == nil || moving.Right <= moving.Left || moving.Bottom <= moving.Top {
		return
	}
	dpi := windowDPI(hwnd)
	insets := scaleInsets(s.surfaceInsets(), dpi)
	outer := nativeRectToPlacement(*moving)
	surface := windowplace.InsetRect(outer, insets)
	monitor, _, _ := procMonitorFromRectAssist.Call(uintptr(unsafe.Pointer(moving)), monitorDefaultToNearest)
	if monitor == 0 {
		return
	}
	info := monitorInfoAssist{Size: uint32(unsafe.Sizeof(monitorInfoAssist{}))}
	if ok, _, _ := procGetMonitorInfoAssist.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return
	}
	work := nativeRectToPlacement(info.Work)
	acquire := max(1, int(10*dpi/96))
	release := max(acquire, int(22*dpi/96))
	now := time.Now()
	s.lockMu.Lock()
	refreshTargets := now.Sub(s.targetAt) >= 90*time.Millisecond
	s.lockMu.Unlock()
	if refreshTargets {
		targetRects := VisibleTopLevelWindowRects(hwnd)
		targets := make([]windowplace.Rect, 0, len(targetRects))
		for _, target := range targetRects {
			targets = append(targets, nativeRectToPlacement(target))
		}
		s.lockMu.Lock()
		s.targets = targets
		s.targetAt = now
		s.lockMu.Unlock()
	}
	s.lockMu.Lock()
	result, nextLock := windowplace.SnapMoveStable(surface, work, s.targets, acquire, release, s.lock)
	s.lock = nextLock
	s.lockMu.Unlock()
	next := windowplace.PositionOuterRect(outer, insets, result.Rect)
	moving.Left = int32(next.X)
	moving.Top = int32(next.Y)
	moving.Right = int32(next.X + next.Width)
	moving.Bottom = int32(next.Y + next.Height)
}

func nativeRectToPlacement(rect NativeWindowRect) windowplace.Rect {
	return windowplace.Rect{X: int(rect.Left), Y: int(rect.Top), Width: int(rect.Right - rect.Left), Height: int(rect.Bottom - rect.Top)}
}

func windowDPI(hwnd uintptr) uintptr {
	if value, _, _ := procGetDpiForWindow.Call(hwnd); value != 0 {
		return value
	}
	return 96
}

func scaleInsetsForWindow(hwnd uintptr, insets windowplace.Insets) windowplace.Insets {
	return scaleInsets(insets, windowDPI(hwnd))
}

func scaleInsets(insets windowplace.Insets, dpi uintptr) windowplace.Insets {
	scale := func(value int) int { return int(mathRoundDiv(int64(value)*int64(dpi), 96)) }
	return windowplace.Insets{Left: scale(insets.Left), Top: scale(insets.Top), Right: scale(insets.Right), Bottom: scale(insets.Bottom)}
}

func mathRoundDiv(value, divisor int64) int64 {
	if value >= 0 {
		return (value + divisor/2) / divisor
	}
	return (value - divisor/2) / divisor
}
