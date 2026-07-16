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
	edgePeekWidthDIP       = 34
	edgeHideDelay          = 700 * time.Millisecond
)

type windowAssistState struct {
	full      application.Rect
	expected  application.Rect
	work      windowplace.Rect
	edge      windowplace.SnapEdge
	hidden    bool
	adjusting bool
	hideTimer *time.Timer
}

type EdgeWindowState struct {
	Hidden bool   `json:"hidden"`
	Edge   string `json:"edge"`
}

func (a *App) configureWindowAssist(settings model.Settings) {
	a.assistMu.Lock()
	a.windowSnapEnabled = settings.WindowSnapEnabled
	a.edgeAutoHideEnabled = settings.EdgeAutoHideEnabled
	shouldReveal := !a.windowSnapEnabled || !a.edgeAutoHideEnabled
	names := make([]string, 0, len(a.assistWindows))
	if shouldReveal {
		for name, state := range a.assistWindows {
			if state.hidden {
				names = append(names, name)
			}
		}
	}
	a.assistMu.Unlock()
	for _, name := range names {
		name := name
		invokeWindowAsync("RevealDisabledEdgeWindow", func() { a.revealEdgeWindow(name) })
	}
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
		state = &windowAssistState{}
		a.assistWindows[name] = state
	}
	if !state.hidden {
		state.full = bounds
	}
	a.assistMu.Unlock()
	a.handleWindowAssistMove(name)
}

func (a *App) removeWindowAssist(name string) {
	a.assistMu.Lock()
	if state := a.assistWindows[name]; state != nil && state.hideTimer != nil {
		state.hideTimer.Stop()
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
	}
	a.assistMu.Unlock()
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
	a.assistMu.Unlock()

	if !snapEnabled {
		a.updateWindowAssistPlacement(name, current, windowplace.Rect{}, windowplace.SnapEdgeNone)
		return
	}
	screen := application.ScreenNearestDipPoint(application.Point{X: current.X + current.Width/2, Y: current.Y + current.Height/2})
	if screen == nil {
		return
	}
	work := rectFromApplication(screen.WorkArea)
	hwnd := windowNativeRootHandle(win)
	targets := nativeWindowRectsToDIP(platform.VisibleTopLevelWindowRects(hwnd), application.Get().Screen.GetAll())
	result := windowplace.SnapMove(rectFromApplication(current), work, targets, windowSnapThresholdDIP)
	hideEdge := hideableSnapEdge(result.ScreenEdge, result.Rect, screen, application.Get().Screen.GetAll())
	next := application.Rect{X: result.Rect.X, Y: result.Rect.Y, Width: result.Rect.Width, Height: result.Rect.Height}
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
	if state == nil || state.hidden || state.edge == windowplace.SnapEdgeNone || !a.windowSnapEnabled || !a.edgeAutoHideEnabled || !platform.SupportsEdgeWindowAssist() || dockClickThrough {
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
	if state == nil || state.hidden || state.edge == windowplace.SnapEdgeNone || !a.windowSnapEnabled || !a.edgeAutoHideEnabled || !platform.SupportsEdgeWindowAssist() || dockClickThrough {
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
	hidden := hiddenEdgeBounds(full, state.work, edge)
	state.hidden = true
	state.adjusting = true
	state.expected = hidden
	state.hideTimer = nil
	a.assistMu.Unlock()

	a.dispatchWindowAssistState(win, true, edge)
	win.SetBounds(hidden)
	platform.ApplyEdgePeekRegion(hwnd, snapEdgeName(edge))
}

func hiddenEdgeBounds(full application.Rect, work windowplace.Rect, edge windowplace.SnapEdge) application.Rect {
	hidden := full
	switch edge {
	case windowplace.SnapEdgeLeft:
		hidden.X = work.X - full.Width + edgePeekWidthDIP
	case windowplace.SnapEdgeRight:
		hidden.X = work.X + work.Width - edgePeekWidthDIP
	case windowplace.SnapEdgeTop:
		hidden.Y = work.Y - full.Height + edgePeekWidthDIP
	case windowplace.SnapEdgeBottom:
		hidden.Y = work.Y + work.Height - edgePeekWidthDIP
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
