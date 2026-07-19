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
	windowSnapThresholdDIP        = 12
	nativeReleaseSnapThresholdDIP = 10
	edgePeekWidthDIP              = 24
	edgePeekDetachDIP             = 32
	edgeHideDelay                 = 700 * time.Millisecond
)

type windowAssistState struct {
	hwnd                uintptr
	full                application.Rect
	expected            application.Rect
	work                windowplace.Rect
	edge                windowplace.SnapEdge
	hidden              bool
	adjusting           bool
	hideTimer           *time.Timer
	hideGeneration      uint64
	insets              windowplace.Insets
	nativeSnap          *platform.WindowMoveSnapState
	snapUninstall       func()
	nativeSnapInstalled bool
	forceSurfaceSnap    bool
	peekDragging        bool
	peekDetached        bool
	peekStartFull       application.Rect
	peekStartCursor     application.Point
	peekLastCursor      application.Point
	peekSnapTargets     []windowplace.Rect
	peekFollowers       []edgePeekFollowerSnapshot
}

type edgePeekFollowerSnapshot struct {
	name   string
	hwnd   uintptr
	full   application.Rect
	work   windowplace.Rect
	edge   windowplace.SnapEdge
	hidden bool
	insets windowplace.Insets
}

type edgePeekFollowerMove struct {
	name   string
	hwnd   uintptr
	bounds application.Rect
	reveal bool
}

type EdgeWindowState struct {
	Hidden     bool   `json:"hidden"`
	Edge       string `json:"edge"`
	RevealMode string `json:"reveal_mode"`
}

func (a *App) configureWindowAssist(settings model.Settings) {
	a.assistMu.Lock()
	a.windowSnapEnabled = settings.WindowSnapEnabled
	a.dockEdgeAutoHide = settings.DockEdgeAutoHideEnabled
	a.stickyEdgeAutoHide = settings.StickyEdgeAutoHideEnabled
	a.edgeRevealMode = model.NormalizeEdgeRevealMode(string(settings.EdgeRevealMode))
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
	state.hwnd = windowNativeRootHandle(win)
	if !state.hidden {
		state.full = bounds
	}
	a.assistMu.Unlock()
	a.retryWindowAssistSnap(name, win)
	a.handleWindowAssistMove(name)
}

func (a *App) retryWindowAssistSnap(name string, win application.Window) {
	if !validAssistedWindowName(name) || win == nil {
		return
	}
	hwnd := windowNativeRootHandle(win)
	a.assistMu.Lock()
	state := a.assistWindows[name]
	if state == nil {
		state = &windowAssistState{}
		a.assistWindows[name] = state
	}
	state.hwnd = hwnd
	if state.nativeSnap == nil {
		state.nativeSnap = &platform.WindowMoveSnapState{}
	}
	state.nativeSnap.SetEnabled(a.windowSnapEnabled)
	state.nativeSnap.SetTopConstraint(true)
	state.nativeSnap.SetMoveFinished(func() {
		invokeWindowAsync("FinishWindowMoveSnap", func() { a.handleWindowAssistMove(name) })
	})
	if !state.nativeSnapInstalled {
		uninstall, installed := platform.InstallWindowMoveSnap(hwnd, state.nativeSnap)
		if installed {
			state.snapUninstall = uninstall
			state.nativeSnapInstalled = true
		} else {
			state.snapUninstall = nil
			state.nativeSnapInstalled = false
		}
	}
	a.assistMu.Unlock()
}

func (a *App) removeWindowAssist(name string) {
	a.assistMu.Lock()
	if state := a.assistWindows[name]; state != nil {
		cancelEdgeHideTimerLocked(state)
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
		cancelEdgeHideTimerLocked(state)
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
			state.hwnd = hwnd
			state.forceSurfaceSnap = state.insets != insets
			state.insets = insets
			if state.hidden {
				hiddenBounds = hiddenEdgeBounds(state.full, state.work, state.edge, platform.ExpandWindowSurfaceInsets(hwnd, insets))
				hiddenEdge = state.edge
				state.expected = hiddenBounds
				adjustHidden = true
			}
		}
		a.assistMu.Unlock()
		a.retryWindowAssistSnap(name, win)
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

func activateWindowAssistState(state *windowAssistState, bounds application.Rect, preserveEdge bool) bool {
	if state == nil {
		return false
	}
	wasHidden := state.hidden
	cancelEdgeHideTimerLocked(state)
	state.hidden = false
	state.full = bounds
	state.expected = bounds
	state.adjusting = preserveEdge
	state.peekDragging = false
	state.peekDetached = false
	state.peekStartFull = application.Rect{}
	state.peekStartCursor = application.Point{}
	state.peekLastCursor = application.Point{}
	state.peekSnapTargets = nil
	state.peekFollowers = nil
	if !preserveEdge {
		state.edge = windowplace.SnapEdgeNone
		state.work = windowplace.Rect{}
	}
	return wasHidden
}

func cancelEdgeHideTimerLocked(state *windowAssistState) {
	if state == nil {
		return
	}
	if state.hideTimer != nil {
		state.hideTimer.Stop()
		state.hideTimer = nil
	}
	state.hideGeneration++
}

func transitionEdgePeekFollower(state *windowAssistState, start edgePeekFollowerSnapshot, dx, dy int, detached bool) (application.Rect, bool) {
	if state == nil {
		return application.Rect{}, false
	}
	nextFull := start.full
	nextFull.X += dx
	nextFull.Y += dy
	reveal := detached && state.hidden
	state.full = nextFull
	state.work = start.work
	state.adjusting = true
	if detached {
		state.hidden = false
		state.edge = windowplace.SnapEdgeNone
		state.expected = nextFull
		return nextFull, reveal
	}
	state.hidden = start.hidden
	state.edge = start.edge
	if start.hidden {
		hidden := hiddenEdgeBounds(nextFull, start.work, start.edge, start.insets)
		state.expected = hidden
		return hidden, false
	}
	state.expected = nextFull
	return nextFull, false
}

func screenEdgesNearRect(rect, work windowplace.Rect, tolerance int) windowplace.SnapEdge {
	tolerance = max(0, tolerance)
	var edges windowplace.SnapEdge
	if absInt(rect.X-work.X) <= tolerance {
		edges |= windowplace.SnapEdgeLeft
	}
	if absInt(rect.X+rect.Width-(work.X+work.Width)) <= tolerance {
		edges |= windowplace.SnapEdgeRight
	}
	if absInt(rect.Y-work.Y) <= tolerance {
		edges |= windowplace.SnapEdgeTop
	}
	if absInt(rect.Y+rect.Height-(work.Y+work.Height)) <= tolerance {
		edges |= windowplace.SnapEdgeBottom
	}
	return edges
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
	result := windowAssistSnapResult(currentSurface, work, targets, nativeSnapInstalled, forceSurfaceSnap)
	settledEdges := result.ScreenEdge | screenEdgesNearRect(result.Rect, work, nativeReleaseSnapThresholdDIP)
	hideEdge := hideableSnapEdge(settledEdges, result.Rect, screen, application.Get().Screen.GetAll())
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

func windowAssistSnapResult(current, work windowplace.Rect, targets []windowplace.Rect, nativeSnapInstalled, forceSurfaceSnap bool) windowplace.SnapResult {
	threshold := windowSnapThresholdDIP
	if nativeSnapInstalled && !forceSurfaceSnap {
		threshold = nativeReleaseSnapThresholdDIP
	}
	return windowplace.SnapMoveWithTopInset(current, work, targets, threshold, 0)
}

func (a *App) updateWindowAssistPlacement(name string, bounds application.Rect, work windowplace.Rect, edge windowplace.SnapEdge) {
	a.assistMu.Lock()
	if state := a.assistWindows[name]; state != nil {
		state.full = bounds
		state.work = work
		state.edge = edge
		if edge == windowplace.SnapEdgeNone && state.hideTimer != nil {
			cancelEdgeHideTimerLocked(state)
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
		cancelEdgeHideTimerLocked(state)
		a.assistMu.Unlock()
		return
	}
	cancelEdgeHideTimerLocked(state)
	generation := state.hideGeneration
	state.hideTimer = time.AfterFunc(delay, func() {
		invokeWindowAsync("HideEdgeWindow", func() { a.tryHideEdgeWindow(name, generation) })
	})
	a.assistMu.Unlock()
}

func (a *App) tryHideEdgeWindow(name string, generation uint64) {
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
	if state == nil || state.hideGeneration != generation || state.hidden || state.edge == windowplace.SnapEdgeNone || !a.windowSnapEnabled || !a.edgeAutoHideEnabledLocked(name) || !platform.SupportsEdgeWindowAssist() || dockClickThrough {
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
	platform.ClearAttachedWindowRelations(hwnd)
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

// RevealEdgeWindow 供边缘标签点击后主动呼出窗口。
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
	cancelEdgeHideTimerLocked(state)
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
	revealMode := model.NormalizeEdgeRevealMode(string(a.edgeRevealMode))
	state := a.assistWindows[name]
	if state == nil {
		return EdgeWindowState{RevealMode: string(revealMode)}
	}
	return EdgeWindowState{Hidden: state.hidden, Edge: snapEdgeName(state.edge), RevealMode: string(revealMode)}
}

func (a *App) dispatchWindowAssistState(win application.Window, hidden bool, edge windowplace.SnapEdge) {
	a.assistMu.Lock()
	revealMode := model.NormalizeEdgeRevealMode(string(a.edgeRevealMode))
	a.assistMu.Unlock()
	win.ExecJS(fmt.Sprintf("window.dispatchEvent(new CustomEvent('shirashi-edge-peek',{detail:{hidden:%t,edge:%s,reveal_mode:%s}}))", hidden, strconv.Quote(snapEdgeName(edge)), strconv.Quote(string(revealMode))))
}

func (a *App) runWindowAssistHoverLoop(ctx context.Context) {
	// 收起后的原生窗口仍是一条窄矩形，不能用整条矩形的 hover 作为呼出条件。
	// 胶囊自身的探头反馈由 CSS :hover 完成，只有点击胶囊才由前端调用 RevealEdgeWindow。
	<-ctx.Done()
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

func hideableSnapEdge(edges windowplace.SnapEdge, _ windowplace.Rect, screen *application.Screen, _ []*application.Screen) windowplace.SnapEdge {
	if screen == nil {
		return windowplace.SnapEdgeNone
	}
	for _, edge := range []windowplace.SnapEdge{windowplace.SnapEdgeLeft, windowplace.SnapEdgeRight, windowplace.SnapEdgeTop, windowplace.SnapEdgeBottom} {
		if edges&edge == 0 || !workEdgeMatchesScreen(screen, edge) {
			continue
		}
		return edge
	}
	return windowplace.SnapEdgeNone
}

func (a *App) edgePeekFollowerSnapshotsLocked(handles []uintptr) []edgePeekFollowerSnapshot {
	if len(handles) == 0 {
		return nil
	}
	wanted := make(map[uintptr]struct{}, len(handles))
	for _, hwnd := range handles {
		wanted[hwnd] = struct{}{}
	}
	followers := make([]edgePeekFollowerSnapshot, 0, len(handles))
	for name, state := range a.assistWindows {
		if state == nil || state.hwnd == 0 || state.full.Width <= 0 || state.full.Height <= 0 {
			continue
		}
		if _, ok := wanted[state.hwnd]; !ok {
			continue
		}
		followers = append(followers, edgePeekFollowerSnapshot{
			name: name, hwnd: state.hwnd, full: state.full, work: state.work,
			edge: state.edge, hidden: state.hidden,
			insets: platform.ExpandWindowSurfaceInsets(state.hwnd, state.insets),
		})
	}
	return followers
}

func (a *App) transitionEdgePeekFollowersLocked(followers []edgePeekFollowerSnapshot, dx, dy int, detached bool) []edgePeekFollowerMove {
	moves := make([]edgePeekFollowerMove, 0, len(followers))
	for _, follower := range followers {
		state := a.assistWindows[follower.name]
		if state == nil || state.hwnd != follower.hwnd {
			continue
		}
		bounds, reveal := transitionEdgePeekFollower(state, follower, dx, dy, detached)
		moves = append(moves, edgePeekFollowerMove{name: follower.name, hwnd: follower.hwnd, bounds: bounds, reveal: reveal})
	}
	return moves
}

func (a *App) applyEdgePeekFollowerMoves(moves []edgePeekFollowerMove) {
	for _, move := range moves {
		win, ok := application.Get().Window.GetByName(move.name)
		if !ok {
			continue
		}
		if move.reveal {
			platform.ClearWindowRegion(move.hwnd)
			a.dispatchWindowAssistState(win, false, windowplace.SnapEdgeNone)
		}
		win.SetBounds(move.bounds)
	}
}

// BeginEdgePeekDrag 在点击呼出模式下开始拖动收起后的胶囊。
func (a *App) BeginEdgePeekDrag(name string, screenX, screenY int) bool {
	if !validAssistedWindowName(name) {
		return false
	}
	win, ok := application.Get().Window.GetByName(name)
	if !ok {
		return false
	}
	hwnd := windowNativeRootHandle(win)
	targets := nativeWindowRectsToDIP(platform.VisibleTopLevelWindowRects(hwnd), application.Get().Screen.GetAll())
	followerHandles := platform.AttachedWindowDescendants(hwnd)
	cursor := application.Point{X: screenX, Y: screenY}
	a.assistMu.Lock()
	defer a.assistMu.Unlock()
	state := a.assistWindows[name]
	if state == nil || !state.hidden || state.edge == windowplace.SnapEdgeNone || model.NormalizeEdgeRevealMode(string(a.edgeRevealMode)) != model.EdgeRevealClick {
		return false
	}
	cancelEdgeHideTimerLocked(state)
	state.peekDragging = true
	state.peekDetached = false
	state.peekStartFull = state.full
	state.peekStartCursor = cursor
	state.peekLastCursor = cursor
	state.peekSnapTargets = targets
	state.peekFollowers = a.edgePeekFollowerSnapshotsLocked(followerHandles)
	return true
}

// MoveEdgePeekDrag 沿屏幕边缘移动胶囊；向屏幕内拖动超过阈值后恢复完整窗口并继续跟随。
func (a *App) MoveEdgePeekDrag(name string, screenX, screenY int) {
	win, ok := application.Get().Window.GetByName(name)
	if !ok {
		return
	}
	cursor := application.Point{X: screenX, Y: screenY}
	hwnd := windowNativeRootHandle(win)
	a.assistMu.Lock()
	state := a.assistWindows[name]
	if state == nil || !state.peekDragging {
		a.assistMu.Unlock()
		return
	}
	if cursor == state.peekLastCursor {
		a.assistMu.Unlock()
		return
	}
	state.peekLastCursor = cursor
	dx := cursor.X - state.peekStartCursor.X
	dy := cursor.Y - state.peekStartCursor.Y
	edge := state.edge
	detachedNow := false
	if !state.peekDetached && edgePeekDragShouldDetach(edge, dx, dy, edgePeekDetachDIP) {
		state.peekDetached = true
		state.hidden = false
		detachedNow = true
	}
	startFull := state.peekStartFull
	work := state.work
	targets := state.peekSnapTargets
	insets := platform.ExpandWindowSurfaceInsets(hwnd, state.insets)
	detached := state.peekDetached
	if detached {
		candidate := application.Rect{X: startFull.X + dx, Y: startFull.Y + dy, Width: startFull.Width, Height: startFull.Height}
		outer := rectFromApplication(candidate)
		surface := windowplace.InsetRect(outer, insets)
		screen := application.ScreenNearestDipPoint(application.Point{X: surface.X + surface.Width/2, Y: surface.Y + surface.Height/2})
		if screen != nil {
			work = rectFromApplication(screen.WorkArea)
			snapped := windowplace.SnapMoveWithTopInset(surface, work, targets, windowSnapThresholdDIP, 0)
			outer = windowplace.PositionOuterRect(outer, insets, snapped.Rect)
		}
		next := application.Rect{X: outer.X, Y: outer.Y, Width: outer.Width, Height: outer.Height}
		state.full = next
		state.expected = next
		state.adjusting = true
		state.work = work
		state.edge = windowplace.SnapEdgeNone
		followerMoves := a.transitionEdgePeekFollowersLocked(state.peekFollowers, next.X-startFull.X, next.Y-startFull.Y, true)
		a.assistMu.Unlock()
		if detachedNow {
			platform.ClearWindowRegion(hwnd)
			a.dispatchWindowAssistState(win, false, edge)
		}
		win.SetBounds(next)
		a.applyEdgePeekFollowerMoves(followerMoves)
		return
	}

	startOuter := rectFromApplication(startFull)
	startSurface := windowplace.InsetRect(startOuter, insets)
	movedSurface := moveEdgePeekFullBounds(application.Rect{X: startSurface.X, Y: startSurface.Y, Width: startSurface.Width, Height: startSurface.Height}, work, edge, dx, dy)
	snapped := windowplace.SnapMoveWithTopInset(rectFromApplication(movedSurface), work, targets, windowSnapThresholdDIP, 0)
	if edge == windowplace.SnapEdgeLeft || edge == windowplace.SnapEdgeRight {
		movedSurface.Y = snapped.Rect.Y
	} else {
		movedSurface.X = snapped.Rect.X
	}
	nextOuter := windowplace.PositionOuterRect(startOuter, insets, rectFromApplication(movedSurface))
	full := application.Rect{X: nextOuter.X, Y: nextOuter.Y, Width: nextOuter.Width, Height: nextOuter.Height}
	hidden := hiddenEdgeBounds(full, work, edge, insets)
	state.full = full
	state.expected = hidden
	state.adjusting = true
	followerMoves := a.transitionEdgePeekFollowersLocked(state.peekFollowers, full.X-startFull.X, full.Y-startFull.Y, false)
	a.assistMu.Unlock()
	win.SetBounds(hidden)
	a.applyEdgePeekFollowerMoves(followerMoves)
}

// EndEdgePeekDrag 结束胶囊拖动，并让恢复后的窗口重新参与普通吸附。
func (a *App) EndEdgePeekDrag(name string) {
	if !validAssistedWindowName(name) {
		return
	}
	detached := false
	followerNames := []string(nil)
	a.assistMu.Lock()
	if state := a.assistWindows[name]; state != nil && state.peekDragging {
		detached = state.peekDetached
		if detached {
			followerNames = make([]string, 0, len(state.peekFollowers))
			for _, follower := range state.peekFollowers {
				followerNames = append(followerNames, follower.name)
			}
		}
		state.peekDragging = false
		state.peekDetached = false
		state.peekStartFull = application.Rect{}
		state.peekStartCursor = application.Point{}
		state.peekLastCursor = application.Point{}
		state.peekSnapTargets = nil
		state.peekFollowers = nil
	}
	a.assistMu.Unlock()
	if detached {
		a.handleWindowAssistMove(name)
		for _, followerName := range followerNames {
			a.handleWindowAssistMove(followerName)
		}
	}
}

func edgePeekDragShouldDetach(edge windowplace.SnapEdge, dx, dy, threshold int) bool {
	switch edge {
	case windowplace.SnapEdgeLeft:
		return dx >= threshold
	case windowplace.SnapEdgeRight:
		return -dx >= threshold
	case windowplace.SnapEdgeTop:
		return dy >= threshold
	case windowplace.SnapEdgeBottom:
		return -dy >= threshold
	default:
		return false
	}
}

func moveEdgePeekFullBounds(full application.Rect, work windowplace.Rect, edge windowplace.SnapEdge, dx, dy int) application.Rect {
	next := full
	if edge == windowplace.SnapEdgeLeft || edge == windowplace.SnapEdgeRight {
		next.Y = min(max(full.Y+dy, work.Y), work.Y+work.Height-full.Height)
		center := work.Y + (work.Height-full.Height)/2
		if absInt(next.Y-center) <= windowSnapThresholdDIP {
			next.Y = center
		}
	} else {
		next.X = min(max(full.X+dx, work.X), work.X+work.Width-full.Width)
		center := work.X + (work.Width-full.Width)/2
		if absInt(next.X-center) <= windowSnapThresholdDIP {
			next.X = center
		}
	}
	return next
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func physicalPointToDIP(x, y int, screens []*application.Screen) (application.Point, bool) {
	for _, screen := range screens {
		if screen == nil || screen.ScaleFactor <= 0 || !pointInApplicationRect(x, y, screen.PhysicalBounds) {
			continue
		}
		scale := float64(screen.ScaleFactor)
		return application.Point{
			X: screen.Bounds.X + int(math.Round(float64(x-screen.PhysicalBounds.X)/scale)),
			Y: screen.Bounds.Y + int(math.Round(float64(y-screen.PhysicalBounds.Y)/scale)),
		}, true
	}
	return application.Point{}, false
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
