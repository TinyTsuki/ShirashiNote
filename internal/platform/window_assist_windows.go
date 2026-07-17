//go:build windows

package platform

import (
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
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
	procBeginDeferWindowPos   = user32Assist.NewProc("BeginDeferWindowPos")
	procDeferWindowPos        = user32Assist.NewProc("DeferWindowPos")
	procEndDeferWindowPos     = user32Assist.NewProc("EndDeferWindowPos")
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
	wmSizingAssist           = 0x0214
	wmEnterSizeMoveAssist    = 0x0231
	wmExitSizeMoveAssist     = 0x0232
	wmNCHitTestAssist        = 0x0084
	wmNCDestroyAssist        = 0x0082
	htTransparentAssist      = ^uintptr(0)
	windowMoveSubclassID     = 0x534E4150
	windowSurfaceSubclassID  = 0x53555246
	wmszLeft                 = 1
	wmszRight                = 2
	wmszTop                  = 3
	wmszTopLeft              = 4
	wmszTopRight             = 5
	wmszBottom               = 6
	wmszBottomLeft           = 7
	wmszBottomRight          = 8
)

type monitorInfoAssist struct {
	Size    uint32
	Monitor NativeWindowRect
	Work    NativeWindowRect
	Flags   uint32
}

type nativeSnapTarget struct {
	hwnd      uintptr
	rect      windowplace.Rect
	appWindow bool
}

type attachedWindowMove struct {
	hwnd  uintptr
	start NativeWindowRect
}

type WindowMoveSnapState struct {
	enabled       atomic.Bool
	constrainTop  atomic.Bool
	moving        atomic.Bool
	positionMove  atomic.Bool
	callbackMu    sync.RWMutex
	moveFinished  func()
	dragMu        sync.RWMutex
	dragActive    bool
	dragStart     NativeWindowRect
	dragCursorX   int32
	dragCursorY   int32
	dragInsets    windowplace.Insets
	dragTargets   []windowplace.Rect
	dragFollowers []attachedWindowMove
	dragLast      NativeWindowRect
	dragLastValid bool
}

var (
	windowMoveSnapMu     sync.RWMutex
	windowMoveSnapStates = map[uintptr]*WindowMoveSnapState{}
	windowSurfaceMu      sync.RWMutex
	windowSurfaces       = map[uintptr]windowplace.Insets{}
	windowNativeFrames   = map[uintptr]windowplace.Insets{}
	windowSurfaceHooks   = map[uintptr]struct{}{}
)

func SupportsEdgeWindowAssist() bool     { return true }
func SupportsNativeWindowMoveSnap() bool { return true }

func (s *WindowMoveSnapState) SetEnabled(enabled bool) {
	if s == nil {
		return
	}
	s.enabled.Store(enabled)
}

func (s *WindowMoveSnapState) SetTopConstraint(enabled bool) {
	if s == nil {
		return
	}
	s.constrainTop.Store(enabled)
}

func (s *WindowMoveSnapState) IsMoving() bool {
	return s != nil && s.moving.Load()
}

func (s *WindowMoveSnapState) SetMoveFinished(callback func()) {
	if s == nil {
		return
	}
	s.callbackMu.Lock()
	s.moveFinished = callback
	s.callbackMu.Unlock()
}

func (s *WindowMoveSnapState) notifyMoveFinished() {
	s.callbackMu.RLock()
	callback := s.moveFinished
	s.callbackMu.RUnlock()
	if callback != nil {
		callback()
	}
}

func (s *WindowMoveSnapState) beginMove(hwnd uintptr) {
	s.moving.Store(true)
	s.positionMove.Store(false)
	var outer NativeWindowRect
	if ok, _, _ := procGetWindowRectAssist.Call(hwnd, uintptr(unsafe.Pointer(&outer))); ok == 0 {
		return
	}
	cursorX, cursorY, ok := CursorScreenPoint()
	if !ok {
		return
	}
	insets := physicalWindowSurfaceInsets(hwnd)
	followerHandles := attachedWindows.descendants(hwnd)
	followers := make([]attachedWindowMove, 0, len(followerHandles))
	excluded := make(map[uintptr]struct{}, len(followerHandles)+1)
	excluded[hwnd] = struct{}{}
	for _, follower := range followerHandles {
		excluded[follower] = struct{}{}
		var rect NativeWindowRect
		if ok, _, _ := procGetWindowRectAssist.Call(follower, uintptr(unsafe.Pointer(&rect))); ok != 0 && rect.Right > rect.Left && rect.Bottom > rect.Top {
			followers = append(followers, attachedWindowMove{hwnd: follower, start: rect})
		}
	}
	var targets []windowplace.Rect
	if s.enabled.Load() {
		targetWindows := visibleTopLevelWindowTargets(excluded)
		targets = make([]windowplace.Rect, 0, len(targetWindows))
		for _, target := range targetWindows {
			targets = append(targets, target.rect)
		}
	}
	s.dragMu.Lock()
	s.dragActive = true
	s.dragStart = outer
	s.dragCursorX = cursorX
	s.dragCursorY = cursorY
	s.dragInsets = insets
	s.dragTargets = targets
	s.dragFollowers = followers
	s.dragLast = NativeWindowRect{}
	s.dragLastValid = false
	s.dragMu.Unlock()
}

func (s *WindowMoveSnapState) endMove() {
	s.positionMove.Store(false)
	s.dragMu.Lock()
	s.dragActive = false
	s.dragTargets = nil
	s.dragFollowers = nil
	s.dragLast = NativeWindowRect{}
	s.dragLastValid = false
	s.dragMu.Unlock()
}

func (s *WindowMoveSnapState) hasDragFollowers() bool {
	s.dragMu.RLock()
	hasFollowers := len(s.dragFollowers) > 0
	s.dragMu.RUnlock()
	return hasFollowers
}

func cursorAnchoredMovingRect(start NativeWindowRect, startX, startY, cursorX, cursorY int32, width, height int) NativeWindowRect {
	left := start.Left + cursorX - startX
	top := start.Top + cursorY - startY
	return NativeWindowRect{Left: left, Top: top, Right: left + int32(width), Bottom: top + int32(height)}
}

// ExpandWindowSurfaceInsets 在前端尚未上报表面时使用原生可见框作为降级边距。
func ExpandWindowSurfaceInsets(hwnd uintptr, insets windowplace.Insets) windowplace.Insets {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return insets
	}
	if reportedInsets, reported := reportedWindowSurfaceInsets(hwnd); reported {
		return reportedInsets
	}
	frame := stableVisibleFrameInsets(hwnd)
	return mergePhysicalFrameInsets(insets, frame, windowDPI(hwnd))
}

func reportedWindowSurfaceInsets(hwnd uintptr) (windowplace.Insets, bool) {
	hwnd = RootWindowHandle(hwnd)
	windowSurfaceMu.RLock()
	insets, reported := windowSurfaces[hwnd]
	windowSurfaceMu.RUnlock()
	return insets, reported
}

func physicalWindowSurfaceInsets(hwnd uintptr) windowplace.Insets {
	if insets, reported := reportedWindowSurfaceInsets(hwnd); reported {
		return scaleInsetsForWindow(hwnd, insets)
	}
	return stableVisibleFrameInsets(hwnd)
}

func stableVisibleFrameInsets(hwnd uintptr) windowplace.Insets {
	current := visibleFrameInsets(hwnd)
	windowSurfaceMu.Lock()
	current = preserveNonZeroInsets(current, windowNativeFrames[hwnd])
	windowNativeFrames[hwnd] = current
	windowSurfaceMu.Unlock()
	return current
}

func preserveNonZeroInsets(current, previous windowplace.Insets) windowplace.Insets {
	if current.Left == 0 {
		current.Left = previous.Left
	}
	if current.Top == 0 {
		current.Top = previous.Top
	}
	if current.Right == 0 {
		current.Right = previous.Right
	}
	if current.Bottom == 0 {
		current.Bottom = previous.Bottom
	}
	return current
}

func mergePhysicalFrameInsets(insets, frame windowplace.Insets, dpi uintptr) windowplace.Insets {
	if dpi == 0 {
		dpi = 96
	}
	toDIP := func(value int) int { return int(mathRoundDiv(int64(value)*96, int64(dpi))) }
	return windowplace.Insets{
		Left: insets.Left + toDIP(frame.Left), Top: insets.Top + toDIP(frame.Top),
		Right: insets.Right + toDIP(frame.Right), Bottom: insets.Bottom + toDIP(frame.Bottom),
	}
}

func visibleFrameInsets(hwnd uintptr) windowplace.Insets {
	var outer, visible NativeWindowRect
	if ok, _, _ := procGetWindowRectAssist.Call(hwnd, uintptr(unsafe.Pointer(&outer))); ok == 0 {
		return windowplace.Insets{}
	}
	if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&visible)), unsafe.Sizeof(visible)); hr != 0 {
		return windowplace.Insets{}
	}
	return windowplace.Insets{
		Left: max(0, int(visible.Left-outer.Left)), Top: max(0, int(visible.Top-outer.Top)),
		Right: max(0, int(outer.Right-visible.Right)), Bottom: max(0, int(outer.Bottom-visible.Bottom)),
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
	if msg == wmNCHitTestAssist {
		if insets, reported := reportedWindowSurfaceInsets(hwnd); reported {
			var outer NativeWindowRect
			if ok, _, _ := procGetWindowRectAssist.Call(hwnd, uintptr(unsafe.Pointer(&outer))); ok != 0 {
				x, y, cursorOK := CursorScreenPoint()
				if cursorOK && pointOutsideInsetSurface(outer, scaleInsetsForWindow(hwnd, insets), x, y) {
					return htTransparentAssist
				}
			}
		}
	}
	if msg == wmNCDestroyAssist {
		attachedWindows.remove(hwnd)
		windowSurfaceMu.Lock()
		delete(windowSurfaces, hwnd)
		delete(windowNativeFrames, hwnd)
		delete(windowSurfaceHooks, hwnd)
		windowSurfaceMu.Unlock()
	}
	result, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
	return result
}

func pointOutsideInsetSurface(outer NativeWindowRect, insets windowplace.Insets, x, y int32) bool {
	surface, ok := insetNativeRect(outer, insets)
	if !ok {
		return false
	}
	return x < surface.Left || x >= surface.Right || y < surface.Top || y >= surface.Bottom
}

func insetNativeRect(outer NativeWindowRect, insets windowplace.Insets) (NativeWindowRect, bool) {
	outer.Left += int32(max(0, insets.Left))
	outer.Top += int32(max(0, insets.Top))
	outer.Right -= int32(max(0, insets.Right))
	outer.Bottom -= int32(max(0, insets.Bottom))
	return outer, outer.Right > outer.Left && outer.Bottom > outer.Top
}

var windowSurfaceCleanupCallback = sync.OnceValue(func() uintptr {
	return syscall.NewCallback(windowSurfaceCleanupProc)
})

// VisibleTopLevelWindowRects 返回可作为吸附参照的真实顶层窗口物理坐标。
func VisibleTopLevelWindowRects(exclude uintptr) []NativeWindowRect {
	exclude = RootWindowHandle(exclude)
	targets := visibleTopLevelWindowTargets(map[uintptr]struct{}{exclude: {}})
	rects := make([]NativeWindowRect, 0, len(targets))
	for _, target := range targets {
		rect := target.rect
		rects = append(rects, NativeWindowRect{
			Left: int32(rect.X), Top: int32(rect.Y),
			Right: int32(rect.X + rect.Width), Bottom: int32(rect.Y + rect.Height),
		})
	}
	return rects
}

func visibleTopLevelWindowTargets(excluded map[uintptr]struct{}) []nativeSnapTarget {
	targets := make([]nativeSnapTarget, 0, 24)
	callback := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		hwnd = RootWindowHandle(hwnd)
		if hwnd == 0 {
			return 1
		}
		if _, skip := excluded[hwnd]; skip {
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
		_, appWindow := reportedWindowSurfaceInsets(hwnd)
		targets = append(targets, nativeSnapTarget{hwnd: hwnd, rect: nativeRectToPlacement(rect), appWindow: appWindow})
		return 1
	})
	procEnumWindowsAssist.Call(callback, 0)
	return targets
}

func visibleSnapWindowRect(hwnd uintptr) (NativeWindowRect, bool) {
	var rect NativeWindowRect
	if insets, registered := reportedWindowSurfaceInsets(hwnd); registered {
		if ok, _, _ := procGetWindowRectAssist.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
			return NativeWindowRect{}, false
		}
		insets = scaleInsetsForWindow(hwnd, insets)
		return insetNativeRect(rect, insets)
	}
	if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&rect)), unsafe.Sizeof(rect)); hr != 0 {
		if ok, _, _ := procGetWindowRectAssist.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
			return NativeWindowRect{}, false
		}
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
	if !ok {
		return false
	}
	if insets, reported := reportedWindowSurfaceInsets(hwnd); reported {
		surface, valid := insetNativeRect(rect, scaleInsetsForWindow(hwnd, insets))
		return valid && x >= surface.Left && x < surface.Right && y >= surface.Top && y < surface.Bottom
	}
	return x >= rect.Left && x < rect.Right && y >= rect.Top && y < rect.Bottom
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

const (
	edgePeekVisualDepthDIP  = 30
	edgePeekVisualOffsetDIP = 9
	edgePeekRegionLengthDIP = 54
)

func edgePeekRegionRect(width, height int32, edge string, physicalInsets windowplace.Insets, dpi uintptr) (NativeWindowRect, bool) {
	depth := int32(mathRoundDiv(int64(edgePeekVisualDepthDIP+edgePeekVisualOffsetDIP)*int64(dpi), 96))
	length := int32(mathRoundDiv(int64(edgePeekRegionLengthDIP)*int64(dpi), 96))
	surfaceLeft := int32(physicalInsets.Left)
	surfaceTop := int32(physicalInsets.Top)
	surfaceRight := width - int32(physicalInsets.Right)
	surfaceBottom := height - int32(physicalInsets.Bottom)
	surfaceWidth := surfaceRight - surfaceLeft
	surfaceHeight := surfaceBottom - surfaceTop
	if surfaceWidth <= 0 || surfaceHeight <= 0 {
		return NativeWindowRect{}, false
	}
	var out NativeWindowRect
	switch edge {
	case "left", "right":
		depth = min(depth, surfaceWidth)
		length = min(length, surfaceHeight)
		out.Top = surfaceTop + (surfaceHeight-length)/2
		out.Bottom = out.Top + length
		if edge == "left" {
			out.Left, out.Right = surfaceRight-depth, surfaceRight+1
		} else {
			out.Left, out.Right = surfaceLeft, surfaceLeft+depth+1
		}
	case "top", "bottom":
		depth = min(depth, surfaceHeight)
		length = min(length, surfaceWidth)
		out.Left = surfaceLeft + (surfaceWidth-length)/2
		out.Right = out.Left + length
		if edge == "top" {
			out.Top, out.Bottom = surfaceBottom-depth, surfaceBottom+1
		} else {
			out.Top, out.Bottom = surfaceTop, surfaceTop+depth+1
		}
	default:
		return NativeWindowRect{}, false
	}
	return out, true
}

func clipEdgePeekRegionToScreen(region, windowRect, screenRect NativeWindowRect) (NativeWindowRect, bool) {
	absolute := NativeWindowRect{
		Left: windowRect.Left + region.Left, Top: windowRect.Top + region.Top,
		Right: windowRect.Left + region.Right, Bottom: windowRect.Top + region.Bottom,
	}
	absolute.Left = max(absolute.Left, screenRect.Left)
	absolute.Top = max(absolute.Top, screenRect.Top)
	absolute.Right = min(absolute.Right, screenRect.Right)
	absolute.Bottom = min(absolute.Bottom, screenRect.Bottom)
	if absolute.Right <= absolute.Left || absolute.Bottom <= absolute.Top {
		return NativeWindowRect{}, false
	}
	return NativeWindowRect{
		Left: absolute.Left - windowRect.Left, Top: absolute.Top - windowRect.Top,
		Right: absolute.Right - windowRect.Left, Bottom: absolute.Bottom - windowRect.Top,
	}, true
}

func edgePeekMonitorProbe(region, windowRect NativeWindowRect, edge string) (NativeWindowRect, bool) {
	x := windowRect.Left + (region.Left+region.Right)/2
	y := windowRect.Top + (region.Top+region.Bottom)/2
	switch edge {
	case "left":
		x = windowRect.Left + region.Right - 1
	case "right":
		x = windowRect.Left + region.Left
	case "top":
		y = windowRect.Top + region.Bottom - 1
	case "bottom":
		y = windowRect.Top + region.Top
	default:
		return NativeWindowRect{}, false
	}
	return NativeWindowRect{Left: x, Top: y, Right: x + 1, Bottom: y + 1}, true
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
	physicalInsets := scaleInsets(ExpandWindowSurfaceInsets(hwnd, insets), dpi)
	region, ok := edgePeekRegionRect(width, height, edge, physicalInsets, dpi)
	if !ok {
		ClearWindowRegion(hwnd)
		return
	}
	windowRect := NativeWindowRect{Left: rect.Left, Top: rect.Top, Right: rect.Right, Bottom: rect.Bottom}
	if probe, valid := edgePeekMonitorProbe(region, windowRect, edge); valid {
		if monitor, _, _ := procMonitorFromRectAssist.Call(uintptr(unsafe.Pointer(&probe)), monitorDefaultToNearest); monitor != 0 {
			info := monitorInfoAssist{Size: uint32(unsafe.Sizeof(monitorInfoAssist{}))}
			if found, _, _ := procGetMonitorInfoAssist.Call(monitor, uintptr(unsafe.Pointer(&info))); found != 0 {
				screenRect := NativeWindowRect{Left: info.Monitor.Left, Top: info.Monitor.Top, Right: info.Monitor.Right, Bottom: info.Monitor.Bottom}
				if clipped, visible := clipEdgePeekRegionToScreen(region, windowRect, screenRect); visible {
					region = clipped
				} else {
					ClearWindowRegion(hwnd)
					return
				}
			}
		}
	}
	// GDI 圆角区域没有抗锯齿；只裁出紧凑透明矩形，让 WebView 内的 SVG/CSS 绘制平滑胶囊。
	hrgn, _, _ := procCreateRectRgn.Call(uintptr(region.Left), uintptr(region.Top), uintptr(region.Right), uintptr(region.Bottom))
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
	if previous := windowMoveSnapStates[hwnd]; previous != nil && previous != state {
		state.SetTopConstraint(previous.constrainTop.Load())
	}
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
		state.moving.Store(false)
		state.endMove()
		state.SetMoveFinished(nil)
		procRemoveWindowSubclass.Call(hwnd, callback, windowMoveSubclassID)
		windowMoveSnapMu.Lock()
		delete(windowMoveSnapStates, hwnd)
		windowMoveSnapMu.Unlock()
		windowSurfaceMu.Lock()
		delete(windowSurfaces, hwnd)
		delete(windowNativeFrames, hwnd)
		windowSurfaceMu.Unlock()
		attachedWindows.remove(hwnd)
	}, true
}

// InstallWindowTopConstraint 以模拟窗口可见边缘替代 Windows 原生标题栏的顶部约束。
func InstallWindowTopConstraint(hwnd uintptr) bool {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return false
	}
	windowMoveSnapMu.RLock()
	state := windowMoveSnapStates[hwnd]
	windowMoveSnapMu.RUnlock()
	if state != nil {
		state.SetTopConstraint(true)
		return true
	}
	state = &WindowMoveSnapState{}
	state.SetTopConstraint(true)
	_, installed := InstallWindowMoveSnap(hwnd, state)
	return installed
}

func windowMoveSnapProc(hwnd, msg, wparam, lparam, _ uintptr, _ uintptr) uintptr {
	if msg != wmMovingAssist && msg != wmSizingAssist && msg != wmEnterSizeMoveAssist && msg != wmExitSizeMoveAssist && msg != wmNCDestroyAssist {
		result, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
		return result
	}
	windowMoveSnapMu.RLock()
	state := windowMoveSnapStates[hwnd]
	windowMoveSnapMu.RUnlock()
	if msg == wmEnterSizeMoveAssist && state != nil {
		result, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
		state.beginMove(hwnd)
		return result
	}
	if msg == wmMovingAssist && lparam != 0 && state != nil {
		if state.positionMove.CompareAndSwap(false, true) {
			// 主动拖动跟随者即解除它的上游关系；它自己的跟随组仍作为整体移动。
			attachedWindows.detach(hwnd)
		}
		// 先保留 Wails 的移动通知，再写入最终坐标并接管消息，避免原生边界覆盖模拟窗口边界。
		result, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
		if state.enabled.Load() || state.constrainTop.Load() || state.hasDragFollowers() {
			if state.snapMovingRect(hwnd, lparam) {
				return movingMessageResult(result, true)
			}
		}
		return movingMessageResult(result, false)
	}
	if msg == wmSizingAssist && lparam != 0 && state != nil {
		result, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
		if state.constrainTop.Load() && state.constrainSizingRect(hwnd, wparam, lparam) {
			return movingMessageResult(result, true)
		}
		return movingMessageResult(result, false)
	}
	if msg == wmExitSizeMoveAssist && state != nil {
		result, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
		state.moving.Store(false)
		if state.positionMove.Load() {
			state.finalizeReleasedWindow(hwnd)
		}
		state.endMove()
		state.notifyMoveFinished()
		return result
	}
	if msg == wmNCDestroyAssist {
		if state != nil {
			state.moving.Store(false)
			state.endMove()
			state.SetMoveFinished(nil)
		}
		windowMoveSnapMu.Lock()
		delete(windowMoveSnapStates, hwnd)
		windowMoveSnapMu.Unlock()
		windowSurfaceMu.Lock()
		delete(windowSurfaces, hwnd)
		delete(windowNativeFrames, hwnd)
		windowSurfaceMu.Unlock()
		attachedWindows.remove(hwnd)
	}
	result, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
	return result
}

var windowMoveSnapCallback = sync.OnceValue(func() uintptr {
	return syscall.NewCallback(windowMoveSnapProc)
})

func movingMessageResult(next uintptr, adjusted bool) uintptr {
	if adjusted {
		return 1
	}
	return next
}

func (s *WindowMoveSnapState) snapMovingRect(hwnd, lparam uintptr) bool {
	var proposed NativeWindowRect
	procRtlMoveMemoryAssist.Call(uintptr(unsafe.Pointer(&proposed)), lparam, unsafe.Sizeof(proposed))
	width := int(proposed.Right - proposed.Left)
	height := int(proposed.Bottom - proposed.Top)
	if width <= 0 || height <= 0 {
		return false
	}
	cursorX, cursorY, ok := CursorScreenPoint()
	if !ok {
		return false
	}
	s.dragMu.Lock()
	defer s.dragMu.Unlock()
	if !s.dragActive {
		return false
	}
	raw := cursorAnchoredMovingRect(s.dragStart, s.dragCursorX, s.dragCursorY, cursorX, cursorY, width, height)
	dpi := windowDPI(hwnd)
	insets := s.dragInsets
	surface := windowplace.InsetRect(nativeRectToPlacement(raw), insets)
	monitor, _, _ := procMonitorFromRectAssist.Call(uintptr(unsafe.Pointer(&raw)), monitorDefaultToNearest)
	if monitor == 0 {
		return false
	}
	info := monitorInfoAssist{Size: uint32(unsafe.Sizeof(monitorInfoAssist{}))}
	if ok, _, _ := procGetMonitorInfoAssist.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return false
	}
	threshold := max(1, int(8*dpi/96))
	work := nativeRectToPlacement(info.Work)
	resultRect := surface
	if s.constrainTop.Load() {
		resultRect = windowplace.ClampTopWithInset(surface, work, 0)
	}
	if s.enabled.Load() {
		resultRect = windowplace.SnapMoveWithTopInset(surface, work, s.dragTargets, threshold, 0).Rect
	}
	if s.enabled.Load() || s.constrainTop.Load() {
		resultRect = clampSurfaceToCursorTop(resultRect, work, cursorY)
	}
	next := windowplace.PositionOuterRect(nativeRectToPlacement(raw), insets, resultRect)
	proposed.Left = int32(next.X)
	proposed.Top = int32(next.Y)
	proposed.Right = int32(next.X + next.Width)
	proposed.Bottom = int32(next.Y + next.Height)
	procRtlMoveMemoryAssist.Call(lparam, uintptr(unsafe.Pointer(&proposed)), unsafe.Sizeof(proposed))
	finalRoot := NativeWindowRect{
		Left: int32(next.X), Top: int32(next.Y),
		Right: int32(next.X + next.Width), Bottom: int32(next.Y + next.Height),
	}
	s.dragLast = finalRoot
	s.dragLastValid = true
	s.moveDragFollowersLocked(finalRoot)
	return true
}

func clampSurfaceToCursorTop(surface, work windowplace.Rect, cursorY int32) windowplace.Rect {
	if cursorY <= int32(work.Y) && surface.Y > work.Y {
		surface.Y = work.Y
	}
	return surface
}

func (s *WindowMoveSnapState) constrainSizingRect(hwnd, edge, lparam uintptr) bool {
	var proposed NativeWindowRect
	procRtlMoveMemoryAssist.Call(uintptr(unsafe.Pointer(&proposed)), lparam, unsafe.Sizeof(proposed))
	if proposed.Right <= proposed.Left || proposed.Bottom <= proposed.Top {
		return false
	}
	s.dragMu.RLock()
	start := s.dragStart
	insets := s.dragInsets
	startCursorY := s.dragCursorY
	active := s.dragActive
	s.dragMu.RUnlock()
	if !active || start.Right <= start.Left || start.Bottom <= start.Top {
		return false
	}
	monitor, _, _ := procMonitorFromRectAssist.Call(uintptr(unsafe.Pointer(&proposed)), monitorDefaultToNearest)
	if monitor == 0 {
		return false
	}
	info := monitorInfoAssist{Size: uint32(unsafe.Sizeof(monitorInfoAssist{}))}
	if ok, _, _ := procGetMonitorInfoAssist.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return false
	}
	_, cursorY, ok := CursorScreenPoint()
	if !ok {
		cursorY = int32(info.Work.Top + 1)
	}
	next, adjusted := constrainSizingTop(proposed, start, insets, nativeRectToPlacement(info.Work), edge, cursorY, startCursorY)
	if !adjusted {
		return false
	}
	procRtlMoveMemoryAssist.Call(lparam, uintptr(unsafe.Pointer(&next)), unsafe.Sizeof(next))
	return true
}

func constrainSizingTop(proposed, start NativeWindowRect, insets windowplace.Insets, work windowplace.Rect, edge uintptr, cursorY, startCursorY int32) (NativeWindowRect, bool) {
	if proposed.Right <= proposed.Left || proposed.Bottom <= proposed.Top || start.Right <= start.Left || start.Bottom <= start.Top {
		return proposed, false
	}
	startSurface := windowplace.InsetRect(nativeRectToPlacement(start), insets)
	desiredTop := proposed.Top
	if edge == wmszTop || edge == wmszTopLeft || edge == wmszTopRight {
		// Windows 会先把透明原生外框限制在工作区内，不能再用 proposed.Top
		// 推导可见顶边；按拖动起点重建连续坐标，避免离开顶边的第一帧跳动。
		// proposed.Top 仍作为向下缩放上限，以保留系统施加的最小窗口高度。
		rawTop := start.Top + cursorY - startCursorY
		minimumTop := int32(work.Y - insets.Top)
		defaultLimit := max(proposed.Top, minimumTop)
		desiredTop = min(max(rawTop, minimumTop), defaultLimit)
	} else if startSurface.Y <= work.Y+1 && proposed.Top > start.Top {
		desiredTop = start.Top
	}
	if desiredTop == proposed.Top || desiredTop >= proposed.Bottom {
		return proposed, false
	}
	next := proposed
	next.Top = desiredTop
	return next, true
}

func (s *WindowMoveSnapState) moveDragFollowersLocked(root NativeWindowRect) {
	deltaX := root.Left - s.dragStart.Left
	deltaY := root.Top - s.dragStart.Top
	if (deltaX == 0 && deltaY == 0) || len(s.dragFollowers) == 0 {
		return
	}
	moveAttachedWindowBatch(translatedAttachedWindows(s.dragFollowers, deltaX, deltaY))
}

func translatedAttachedWindows(windows []attachedWindowMove, deltaX, deltaY int32) []attachedWindowMove {
	positions := make([]attachedWindowMove, 0, len(windows))
	for _, window := range windows {
		moved := window
		moved.start.Left += deltaX
		moved.start.Right += deltaX
		moved.start.Top += deltaY
		moved.start.Bottom += deltaY
		positions = append(positions, moved)
	}
	return positions
}

func moveAttachedWindowBatch(windows []attachedWindowMove) {
	if len(windows) == 0 {
		return
	}
	deferred, _, _ := procBeginDeferWindowPos.Call(uintptr(len(windows)))
	if deferred != 0 {
		valid := true
		for _, window := range windows {
			deferred, _, _ = procDeferWindowPos.Call(
				deferred, window.hwnd, 0,
				uintptr(window.start.Left), uintptr(window.start.Top), 0, 0,
				uintptr(swpNoSize|swpNoZOrder|swpNoActivate),
			)
			if deferred == 0 {
				valid = false
				break
			}
		}
		if valid {
			if ok, _, _ := procEndDeferWindowPos.Call(deferred); ok != 0 {
				return
			}
		}
	}
	for _, window := range windows {
		procSetWindowPos.Call(
			window.hwnd, 0, uintptr(window.start.Left), uintptr(window.start.Top), 0, 0,
			uintptr(swpNoSize|swpNoZOrder|swpNoActivate),
		)
	}
}

func (s *WindowMoveSnapState) finalizeReleasedWindow(hwnd uintptr) {
	s.dragMu.RLock()
	moving := s.dragLast
	dragLastValid := s.dragActive && s.dragLastValid
	dragInsets := s.dragInsets
	dragStart := s.dragStart
	dragFollowers := append([]attachedWindowMove(nil), s.dragFollowers...)
	s.dragMu.RUnlock()
	if !dragLastValid || moving.Right <= moving.Left || moving.Bottom <= moving.Top {
		return
	}
	insets := dragInsets
	outer := nativeRectToPlacement(moving)
	surface := windowplace.InsetRect(outer, insets)
	result := windowplace.SnapResult{Rect: surface, TargetX: -1, TargetY: -1}
	finalRoot := moving
	var targetWindows []nativeSnapTarget
	if s.enabled.Load() {
		monitor, _, _ := procMonitorFromRectAssist.Call(uintptr(unsafe.Pointer(&moving)), monitorDefaultToNearest)
		if monitor != 0 {
			info := monitorInfoAssist{Size: uint32(unsafe.Sizeof(monitorInfoAssist{}))}
			if ok, _, _ := procGetMonitorInfoAssist.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
				excluded := make(map[uintptr]struct{}, len(dragFollowers)+1)
				excluded[hwnd] = struct{}{}
				for _, follower := range dragFollowers {
					excluded[follower.hwnd] = struct{}{}
				}
				targetWindows = visibleTopLevelWindowTargets(excluded)
				targets := make([]windowplace.Rect, 0, len(targetWindows))
				for _, target := range targetWindows {
					targets = append(targets, target.rect)
				}
				threshold := max(1, int(10*windowDPI(hwnd)/96))
				result = windowplace.SnapMoveWithTopInset(surface, nativeRectToPlacement(info.Work), targets, threshold, 0)
				next := windowplace.PositionOuterRect(outer, insets, result.Rect)
				finalRoot = NativeWindowRect{
					Left: int32(next.X), Top: int32(next.Y),
					Right: int32(next.X + next.Width), Bottom: int32(next.Y + next.Height),
				}
			}
		}
	}
	// 始终重放最后一帧已确认位置，避免松手阶段的原生外框改写覆盖模拟表面边界。
	moveAttachedWindowBatch(releasedWindowPositions(hwnd, finalRoot, dragStart, dragFollowers))
	if anchor := attachmentTargetForSnap(result.Rect, result, targetWindows); anchor != 0 {
		attachedWindows.attach(hwnd, anchor)
	}
}

func releasedWindowPositions(hwnd uintptr, finalRoot, dragStart NativeWindowRect, followers []attachedWindowMove) []attachedWindowMove {
	positions := make([]attachedWindowMove, 0, len(followers)+1)
	positions = append(positions, attachedWindowMove{hwnd: hwnd, start: finalRoot})
	deltaX := finalRoot.Left - dragStart.Left
	deltaY := finalRoot.Top - dragStart.Top
	return append(positions, translatedAttachedWindows(followers, deltaX, deltaY)...)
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
