package wailsapp

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/platform"
	"vanilla.xin/shirashi/internal/windowplace"
)

const (
	windowSnapThresholdDIP = 12
	edgePeekWidthDIP       = 24
	edgeHideDelay          = 700 * time.Millisecond
)

type windowAssistState struct {
	full                application.Rect
	expected            application.Rect
	work                windowplace.Rect
	edge                windowplace.SnapEdge
	hidden              bool
	adjusting           bool
	hideTimer           *time.Timer
	insets              windowplace.Insets
	titleSafeTop        int
	nativeSnap          *platform.WindowMoveSnapState
	snapUninstall       func()
	nativeSnapInstalled bool
	forceSurfaceSnap    bool
}

type EdgeWindowState struct {
	Hidden bool   `json:"hidden"`
	Edge   string `json:"edge"`
}

func (a *App) configureWindowAssist(settings model.Settings) {
	a.assistMu.Lock()
	a.windowSnapEnabled = settings.WindowSnapEnabled
	a.dockEdgeAutoHide = settings.DockEdgeAutoHideEnabled
	a.stickyEdgeAutoHide = settings.StickyEdgeAutoHideEnabled
	names := make([]string, 0, len(a.assistWindows))
	for name, state := range a.assistWindows {
		if state.nativeSnap != nil {
			state.nativeSnap.SetEnabled(a.windowSnapEnabled)
		}
		if (!a.windowSnapEnabled || !a.edgeAutoHideEnabledLocked(name)) && state.hidden {
			names = append(names, name)
		}
	}
	a.assistMu.Unlock()
	for _, name := range names {
		name := name
		invokeWindowAsync("RevealDisabledEdgeWindow", func() { a.revealEdgeWindow(name) })
	}
}

func (a *App) edgeAutoHideEnabledLocked(name string) bool {
	if name == "taskdock" {
		return a.dockEdgeAutoHide
	}
	return strings.HasPrefix(name, "sticky-") && a.stickyEdgeAutoHide
}

func (a *App) registerWindowAssist(name string, win application.Window) {
	if !validAssistedWindowName(name) || win == nil {
		return
	}
	bounds := win.Bounds()
	a.assistMu.Lock()
	if a.assistWindows == nil {
		a.assistWindows = make(map[string]*windowAssistState)
	}
	state := a.assistWindows[name]
	if state == nil {
		state = &windowAssistState{nativeSnap: &platform.WindowMoveSnapState{}}
		a.assistWindows[name] = state
	}
	if state.nativeSnap == nil {
		state.nativeSnap = &platform.WindowMoveSnapState{}
	}
	state.nativeSnap.SetEnabled(a.windowSnapEnabled)
	state.nativeSnap.SetTopConstraint(true)
	state.nativeSnap.SetSurfaceInsets(state.insets)
	state.nativeSnap.SetTitleSafeTop(state.titleSafeTop)
	state.nativeSnap.SetMoveFinished(func() {
		invokeWindowAsync("FinishWindowMoveSnap", func() { a.handleWindowAssistMove(name) })
	})
	if state.snapUninstall == nil {
		state.snapUninstall, state.nativeSnapInstalled = platform.InstallWindowMoveSnap(windowNativeRootHandle(win), state.nativeSnap)
	}
	if !state.hidden {
		state.full = bounds
	}
	a.assistMu.Unlock()
	a.handleWindowAssistMove(name)
}

// UpdateWindowTitleSafeTop 接收模拟标题栏相对可见窗口顶部的实际偏移，允许阴影越界但不允许标题区域越界。
func (a *App) UpdateWindowTitleSafeTop(name string, top int) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	top = max(0, min(96, top))
	invokeWindowAsync("UpdateWindowTitleSafeTop", func() {
		win, ok := application.Get().Window.GetByName(name)
		if !ok {
			return
		}
		hwnd := windowNativeRootHandle(win)
		platform.InstallWindowTopConstraint(hwnd)
		platform.UpdateWindowTitleSafeTop(hwnd, top)
		if !validAssistedWindowName(name) {
			return
		}
		a.assistMu.Lock()
		if a.assistWindows == nil {
			a.assistWindows = make(map[string]*windowAssistState)
		}
		state := a.assistWindows[name]
		if state == nil {
			state = &windowAssistState{nativeSnap: &platform.WindowMoveSnapState{}}
			a.assistWindows[name] = state
		}
		state.titleSafeTop = top
		if state.nativeSnap != nil {
			state.nativeSnap.SetTitleSafeTop(top)
		}
		a.assistMu.Unlock()
		a.handleWindowAssistMove(name)
	})
}

func (a *App) removeWindowAssist(name string) {
	a.assistMu.Lock()
	if state := a.assistWindows[name]; state != nil {
		if state.hideTimer != nil {
			state.hideTimer.Stop()
		}
		if state.snapUninstall != nil {
			state.snapUninstall()
			state.snapUninstall = nil
			state.nativeSnapInstalled = false
		}
	}
	delete(a.assistWindows, name)
	a.assistMu.Unlock()
}

func (a *App) stopWindowAssistTimers() {
	a.assistMu.Lock()
	for _, state := range a.assistWindows {
		if state.hideTimer != nil {
			state.hideTimer.Stop()
			state.hideTimer = nil
		}
		if state.snapUninstall != nil {
			state.snapUninstall()
			state.snapUninstall = nil
			state.nativeSnapInstalled = false
		}
	}
	a.assistMu.Unlock()
}

// UpdateWindowSurfaceInsets 接收前端实际可见模拟窗口相对原生窗口的内边距，用于排除透明阴影区。
func (a *App) UpdateWindowSurfaceInsets(name string, left, top, right, bottom int) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	invokeWindowAsync("UpdateWindowSurfaceInsets", func() {
		win, ok := application.Get().Window.GetByName(name)
		if !ok {
			return
		}
		bounds := win.Bounds()
		insets := normalizeWindowSurfaceInsets(windowplace.Insets{Left: left, Top: top, Right: right, Bottom: bottom}, bounds)
		hwnd := windowNativeRootHandle(win)
		platform.InstallWindowTopConstraint(hwnd)
		platform.UpdateWindowSnapSurface(hwnd, insets)
		var hiddenBounds application.Rect
		var hiddenEdge windowplace.SnapEdge
		adjustHidden := false
		a.assistMu.Lock()
		state := a.assistWindows[name]
		if state == nil && validAssistedWindowName(name) {
			state = &windowAssistState{nativeSnap: &platform.WindowMoveSnapState{}}
			a.assistWindows[name] = state
		}
		if state != nil {
			state.forceSurfaceSnap = state.insets != insets
			state.insets = insets
			if state.nativeSnap != nil {
				state.nativeSnap.SetSurfaceInsets(insets)
			}
			if state.hidden {
				hiddenBounds = hiddenEdgeBounds(state.full, state.work, state.edge, platform.ExpandWindowSurfaceInsets(hwnd, insets))
				hiddenEdge = state.edge
				state.expected = hiddenBounds
				adjustHidden = true
			}
		}
		a.assistMu.Unlock()
		if adjustHidden {
			win.SetBounds(hiddenBounds)
			platform.ApplyEdgePeekRegion(hwnd, snapEdgeName(hiddenEdge), insets)
			return
		}
		if validAssistedWindowName(name) {
			a.handleWindowAssistMove(name)
		}
	})
}

func normalizeWindowSurfaceInsets(insets windowplace.Insets, bounds application.Rect) windowplace.Insets {
	maxHorizontal := max(0, min(96, (bounds.Width-1)/3))
	maxVertical := max(0, min(96, (bounds.Height-1)/3))
	insets.Left = max(0, min(maxHorizontal, insets.Left))
	insets.Right = max(0, min(maxHorizontal, insets.Right))
	insets.Top = max(0, min(maxVertical, insets.Top))
	insets.Bottom = max(0, min(maxVertical, insets.Bottom))
	return insets
}

func validAssistedWindowName(name string) bool {
	if name == "taskdock" {
		return true
	}
	if !strings.HasPrefix(name, "sticky-") {
		return false
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(name, "sticky-"), 10, 64)
	return err == nil && id > 0
}

func (a *App) handleWindowAssistMove(name string) {
	if !validAssistedWindowName(name) {
		return
	}
	win, ok := application.Get().Window.GetByName(name)
	if !ok {
		return
	}
	current := win.Bounds()
	a.assistMu.Lock()
	state := a.assistWindows[name]
	if state == nil {
		state = &windowAssistState{full: current}
		a.assistWindows[name] = state
	}
	if state.hidden {
		a.assistMu.Unlock()
		return
	}
	if state.adjusting && current == state.expected {
		state.adjusting = false
		state.full = current
		a.assistMu.Unlock()
		return
	}
	snapEnabled := a.windowSnapEnabled
	insets := state.insets
	forceSurfaceSnap := state.forceSurfaceSnap
	nativeSnapInstalled := state.nativeSnapInstalled
	nativeMoving := state.nativeSnap != nil && state.nativeSnap.IsMoving()
	titleSafeTop := state.titleSafeTop
	state.forceSurfaceSnap = false
	a.assistMu.Unlock()
	if nativeMoving {
		a.updateWindowAssistPlacement(name, current, windowplace.Rect{}, windowplace.SnapEdgeNone)
		return
	}

	if !snapEnabled {
		a.updateWindowAssistPlacement(name, current, windowplace.Rect{}, windowplace.SnapEdgeNone)
		return
	}
	hwnd := windowNativeRootHandle(win)
	insets = platform.ExpandWindowSurfaceInsets(hwnd, insets)
	currentOuter := rectFromApplication(current)
	currentSurface := windowplace.InsetRect(currentOuter, insets)
	screen := application.ScreenNearestDipPoint(application.Point{X: currentSurface.X + currentSurface.Width/2, Y: currentSurface.Y + currentSurface.Height/2})
	if screen == nil {
		return
	}
	work := rectFromApplication(screen.WorkArea)
	targets := nativeWindowRectsToDIP(platform.VisibleTopLevelWindowRects(hwnd), application.Get().Screen.GetAll())
	threshold := windowSnapThresholdDIP
	if platform.SupportsNativeWindowMoveSnap() && nativeSnapInstalled && !forceSurfaceSnap {
		threshold = 1
	}
	result := windowplace.SnapMoveWithTopInset(currentSurface, work, targets, threshold, titleSafeTop)
	hideEdge := hideableSnapEdge(result.ScreenEdge, result.Rect, screen, application.Get().Screen.GetAll())
	nextRect := windowplace.PositionOuterRect(currentOuter, insets, result.Rect)
	next := application.Rect{X: nextRect.X, Y: nextRect.Y, Width: nextRect.Width, Height: nextRect.Height}
	if platform.SupportsNativeWindowMoveSnap() && nativeSnapInstalled && !forceSurfaceSnap {
		next = current
	}
	a.updateWindowAssistPlacement(name, next, work, hideEdge)
	if next != current {
		a.assistMu.Lock()
		if state := a.assistWindows[name]; state != nil {
			state.adjusting = true
			state.expected = next
		}
		a.assistMu.Unlock()
		win.SetBounds(next)
	}
	if hideEdge != windowplace.SnapEdgeNone {
		a.scheduleEdgeWindowHide(name, edgeHideDelay)
	}
}

func (a *App) updateWindowAssistPlacement(name string, bounds application.Rect, work windowplace.Rect, edge windowplace.SnapEdge) {
	a.assistMu.Lock()
	if state := a.assistWindows[name]; state != nil {
		state.full = bounds
		state.work = work
		state.edge = edge
		if edge == windowplace.SnapEdgeNone && state.hideTimer != nil {
			state.hideTimer.Stop()
			state.hideTimer = nil
		}
	}
	a.assistMu.Unlock()
}

func (a *App) scheduleEdgeWindowHide(name string, delay time.Duration) {
	a.mu.Lock()
	dockClickThrough := name == "taskdock" && a.floatingClickThrough
	a.mu.Unlock()
	a.assistMu.Lock()
	state := a.assistWindows[name]
	if state == nil || state.hidden || state.edge == windowplace.SnapEdgeNone || !a.windowSnapEnabled || !a.edgeAutoHideEnabledLocked(name) || !platform.SupportsEdgeWindowAssist() || dockClickThrough {
		a.assistMu.Unlock()
		return
	}
	if state.nativeSnap != nil && state.nativeSnap.IsMoving() {
		if state.hideTimer != nil {
			state.hideTimer.Stop()
			state.hideTimer = nil
		}
		a.assistMu.Unlock()
		return
	}
	if state.hideTimer != nil {
		state.hideTimer.Stop()
	}
	state.hideTimer = time.AfterFunc(delay, func() {
		invokeWindowAsync("HideEdgeWindow", func() { a.tryHideEdgeWindow(name) })
	})
	a.assistMu.Unlock()
}

func (a *App) tryHideEdgeWindow(name string) {
	win, ok := application.Get().Window.GetByName(name)
	if !ok {
		return
	}
	hwnd := windowNativeRootHandle(win)
	a.mu.Lock()
	dockClickThrough := name == "taskdock" && a.floatingClickThrough
	a.mu.Unlock()
	a.assistMu.Lock()
	state := a.assistWindows[name]
	if state == nil || state.hidden || state.edge == windowplace.SnapEdgeNone || !a.windowSnapEnabled || !a.edgeAutoHideEnabledLocked(name) || !platform.SupportsEdgeWindowAssist() || dockClickThrough {
		a.assistMu.Unlock()
		return
	}
	if state.nativeSnap != nil && state.nativeSnap.IsMoving() {
		state.hideTimer = nil
		a.assistMu.Unlock()
		return
	}
	if platform.CursorInsideNativeWindow(hwnd) {
		a.assistMu.Unlock()
		a.scheduleEdgeWindowHide(name, 350*time.Millisecond)
		return
	}
	full := state.full
	edge := state.edge
	insets := state.insets
	hidden := hiddenEdgeBounds(full, state.work, edge, platform.ExpandWindowSurfaceInsets(hwnd, insets))
	state.hidden = true
	state.adjusting = true
	state.expected = hidden
	state.hideTimer = nil
	a.assistMu.Unlock()

	a.dispatchWindowAssistState(win, true, edge)
	win.SetBounds(hidden)
	platform.ApplyEdgePeekRegion(hwnd, snapEdgeName(edge), insets)
}

func hiddenEdgeBounds(full application.Rect, work windowplace.Rect, edge windowplace.SnapEdge, insets windowplace.Insets) application.Rect {
	hidden := full
	switch edge {
	case windowplace.SnapEdgeLeft:
		hidden.X = work.X + edgePeekWidthDIP - full.Width + insets.Right
	case windowplace.SnapEdgeRight:
		hidden.X = work.X + work.Width - edgePeekWidthDIP - insets.Left
	case windowplace.SnapEdgeTop:
		hidden.Y = work.Y + edgePeekWidthDIP - full.Height + insets.Bottom
	case windowplace.SnapEdgeBottom:
		hidden.Y = work.Y + work.Height - edgePeekWidthDIP - insets.Top
	}
	return hidden
}

// RevealEdgeWindow 供边缘标签主动呼出窗口；后台也会通过光标轮询自动触发。
func (a *App) RevealEdgeWindow(name string) {
	if !validAssistedWindowName(name) {
		return
	}
	invokeWindowAsync("RevealEdgeWindow", func() { a.revealEdgeWindow(name) })
}

func (a *App) revealEdgeWindow(name string) {
	win, ok := application.Get().Window.GetByName(name)
	if !ok {
		return
	}
	a.assistMu.Lock()
	state := a.assistWindows[name]
	if state == nil || !state.hidden {
		a.assistMu.Unlock()
		return
	}
	if state.hideTimer != nil {
		state.hideTimer.Stop()
		state.hideTimer = nil
	}
	full := state.full
	edge := state.edge
	state.hidden = false
	state.adjusting = true
	state.expected = full
	a.assistMu.Unlock()
	hwnd := windowNativeRootHandle(win)
	platform.ClearWindowRegion(hwnd)
	a.dispatchWindowAssistState(win, false, edge)
	win.SetBounds(full)
	win.Show()
	a.scheduleEdgeWindowHide(name, 350*time.Millisecond)
}

// ScheduleEdgeWindowHide 在标签离开后重新开始自动隐藏倒计时。
func (a *App) ScheduleEdgeWindowHide(name string) {
	if validAssistedWindowName(name) {
		a.scheduleEdgeWindowHide(name, edgeHideDelay)
	}
}

func (a *App) WindowAssistState(name string) EdgeWindowState {
	a.assistMu.Lock()
	defer a.assistMu.Unlock()
	state := a.assistWindows[name]
	if state == nil {
		return EdgeWindowState{}
	}
	return EdgeWindowState{Hidden: state.hidden, Edge: snapEdgeName(state.edge)}
}

func (a *App) dispatchWindowAssistState(win application.Window, hidden bool, edge windowplace.SnapEdge) {
	win.ExecJS(fmt.Sprintf("window.dispatchEvent(new CustomEvent('shirashi-edge-peek',{detail:{hidden:%t,edge:%s}}))", hidden, strconv.Quote(snapEdgeName(edge))))
}

func (a *App) runWindowAssistHoverLoop(ctx context.Context) {
	ticker := time.NewTicker(120 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.assistMu.Lock()
			names := make([]string, 0, len(a.assistWindows))
			for name, state := range a.assistWindows {
				if state.hidden {
					names = append(names, name)
				}
			}
			a.assistMu.Unlock()
			if len(names) == 0 {
				continue
			}
			invokeWindowAsync("EdgeWindowHover", func() {
				for _, name := range names {
					if win, ok := application.Get().Window.GetByName(name); ok && platform.CursorInsideNativeWindow(windowNativeRootHandle(win)) {
						a.revealEdgeWindow(name)
					}
				}
			})
		}
	}
}

func (a *App) assistedWindowBounds(name string, actual application.Rect) application.Rect {
	a.assistMu.Lock()
	defer a.assistMu.Unlock()
	if state := a.assistWindows[name]; state != nil && state.hidden && state.full.Width > 0 && state.full.Height > 0 {
		return state.full
	}
	return actual
}

func rectFromApplication(rect application.Rect) windowplace.Rect {
	return windowplace.Rect{X: rect.X, Y: rect.Y, Width: rect.Width, Height: rect.Height}
}

func nativeWindowRectsToDIP(rects []platform.NativeWindowRect, screens []*application.Screen) []windowplace.Rect {
	out := make([]windowplace.Rect, 0, len(rects))
	for _, rect := range rects {
		centerX := int(rect.Left+rect.Right) / 2
		centerY := int(rect.Top+rect.Bottom) / 2
		for _, screen := range screens {
			if screen == nil || !pointInApplicationRect(centerX, centerY, screen.PhysicalBounds) || screen.ScaleFactor <= 0 {
				continue
			}
			scale := float64(screen.ScaleFactor)
			out = append(out, windowplace.Rect{
				X:      screen.Bounds.X + int(math.Round(float64(int(rect.Left)-screen.PhysicalBounds.X)/scale)),
				Y:      screen.Bounds.Y + int(math.Round(float64(int(rect.Top)-screen.PhysicalBounds.Y)/scale)),
				Width:  int(math.Round(float64(rect.Right-rect.Left) / scale)),
				Height: int(math.Round(float64(rect.Bottom-rect.Top) / scale)),
			})
			break
		}
	}
	return out
}

func hideableSnapEdge(edges windowplace.SnapEdge, bounds windowplace.Rect, screen *application.Screen, screens []*application.Screen) windowplace.SnapEdge {
	if screen == nil {
		return windowplace.SnapEdgeNone
	}
	for _, edge := range []windowplace.SnapEdge{windowplace.SnapEdgeLeft, windowplace.SnapEdgeRight, windowplace.SnapEdgeTop, windowplace.SnapEdgeBottom} {
		if edges&edge == 0 || !workEdgeMatchesScreen(screen, edge) || screenHasNeighbourAtWindow(screen, screens, bounds, edge) {
			continue
		}
		return edge
	}
	return windowplace.SnapEdgeNone
}

func workEdgeMatchesScreen(screen *application.Screen, edge windowplace.SnapEdge) bool {
	switch edge {
	case windowplace.SnapEdgeLeft:
		return screen.WorkArea.X == screen.Bounds.X
	case windowplace.SnapEdgeRight:
		return screen.WorkArea.X+screen.WorkArea.Width == screen.Bounds.X+screen.Bounds.Width
	case windowplace.SnapEdgeTop:
		return screen.WorkArea.Y == screen.Bounds.Y
	case windowplace.SnapEdgeBottom:
		return screen.WorkArea.Y+screen.WorkArea.Height == screen.Bounds.Y+screen.Bounds.Height
	default:
		return false
	}
}

func screenHasNeighbourAtWindow(screen *application.Screen, screens []*application.Screen, bounds windowplace.Rect, edge windowplace.SnapEdge) bool {
	x := bounds.X + bounds.Width/2
	y := bounds.Y + bounds.Height/2
	switch edge {
	case windowplace.SnapEdgeLeft:
		x = screen.Bounds.X - 1
	case windowplace.SnapEdgeRight:
		x = screen.Bounds.X + screen.Bounds.Width
	case windowplace.SnapEdgeTop:
		y = screen.Bounds.Y - 1
	case windowplace.SnapEdgeBottom:
		y = screen.Bounds.Y + screen.Bounds.Height
	}
	for _, other := range screens {
		if other != nil && other != screen && pointInApplicationRect(x, y, other.Bounds) {
			return true
		}
	}
	return false
}

func pointInApplicationRect(x, y int, rect application.Rect) bool {
	return x >= rect.X && x < rect.X+rect.Width && y >= rect.Y && y < rect.Y+rect.Height
}

func snapEdgeName(edge windowplace.SnapEdge) string {
	switch edge {
	case windowplace.SnapEdgeLeft:
		return "left"
	case windowplace.SnapEdgeRight:
		return "right"
	case windowplace.SnapEdgeTop:
		return "top"
	case windowplace.SnapEdgeBottom:
		return "bottom"
	default:
		return ""
	}
}
