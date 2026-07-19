package wailsapp

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/logx"
	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/platform"
	"vanilla.xin/shirashi/internal/windowplace"
)

const (
	stickyDefaultWidth    = 320
	stickyDefaultHeight   = 260
	stickyMinWidth        = 240
	stickyMinHeight       = 160
	stickyReactivateDelay = 3 * time.Second
)

func stickyWindowName(todoID int64) string {
	return "sticky-" + strconv.FormatInt(todoID, 10)
}

func stickyWindowTitle(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return loc.T("sticky.window_title")
	}
	return title
}

// OpenTodoSticky 打开当前待办的独立便签；已有窗口会恢复上次的位置与大小。
func (a *App) OpenTodoSticky(todoID int64) {
	go a.prepareTodoSticky(todoID, nil, true)
}

// OpenTodoStickyAt 在拖拽释放所在的屏幕附近打开便签。
func (a *App) OpenTodoStickyAt(todoID int64, screenX, screenY int) {
	point := windowplace.Point{X: screenX, Y: screenY}
	go a.prepareTodoSticky(todoID, &point, true)
}

// RestoreTodoStickies 恢复上次退出时仍处于打开状态的独立便签。
func (a *App) RestoreTodoStickies() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	states, err := a.store.OpenTodoStickies(ctx)
	cancel()
	if err != nil {
		return
	}
	for _, state := range states {
		go a.prepareTodoSticky(state.TodoID, nil, false)
	}
}

// CloseTodoSticky 隐藏便签并记住其最后几何信息，不删除待办或便签状态。
func (a *App) CloseTodoSticky(todoID int64) {
	invokeWindowAsync("CloseTodoSticky", func() {
		a.persistTodoStickyWindow(todoID, false)
		a.removeWindowAssist(stickyWindowName(todoID))
		if win, ok := application.Get().Window.GetByName(stickyWindowName(todoID)); ok {
			win.Hide()
		}
		a.setTodoStickyOpen(todoID, false)
	})
}

func (a *App) prepareTodoSticky(todoID int64, drop *windowplace.Point, focus bool) {
	defer logx.RecoverPanic("prepareTodoSticky")
	if todoID <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	todo, err := a.store.GetTodo(ctx, todoID)
	if err != nil {
		cancel()
		return
	}
	state, found, err := a.store.TodoSticky(ctx, todoID)
	cancel()
	if err != nil {
		return
	}
	if !found {
		state = model.TodoSticky{TodoID: todoID, Width: stickyDefaultWidth, Height: stickyDefaultHeight}
	}
	invokeWindowAsync("OpenTodoSticky", func() {
		a.showTodoSticky(todo, state, drop, focus)
	})
}

func (a *App) showTodoSticky(todo model.Todo, state model.TodoSticky, drop *windowplace.Point, focus bool) {
	todoID := todo.ID
	bounds := todoStickyBounds(application.Get(), state, drop)
	name := stickyWindowName(todoID)
	win, exists := application.Get().Window.GetByName(name)
	if exists && drop == nil {
		current := a.assistedWindowBounds(name, win.Bounds())
		if current.Width >= stickyMinWidth && current.Height >= stickyMinHeight {
			bounds = current
		}
	}
	if !exists {
		win = application.Get().Window.NewWithOptions(application.WebviewWindowOptions{
			Name:                       name,
			Title:                      stickyWindowTitle(todo.Title),
			URL:                        "/sticky.html?id=" + strconv.FormatInt(todoID, 10),
			Width:                      bounds.Width,
			Height:                     bounds.Height,
			MinWidth:                   stickyMinWidth,
			MinHeight:                  stickyMinHeight,
			Frameless:                  true,
			AlwaysOnTop:                true,
			Hidden:                     true,
			BackgroundType:             application.BackgroundTypeTransparent,
			BackgroundColour:           application.NewRGBA(0, 0, 0, 0),
			MinimiseButtonState:        application.ButtonHidden,
			MaximiseButtonState:        application.ButtonHidden,
			CloseButtonState:           application.ButtonHidden,
			DevToolsEnabled:            false,
			DefaultContextMenuDisabled: true,
			Windows: application.WindowsWindow{
				DisableFramelessWindowDecorations: true,
				NonClientRegionSupport:            true,
				HiddenOnTaskbar:                   true,
				BackdropType:                      application.None,
			},
		})
		bindSimulatedWindowFrame(win, true)
		platform.InstallClickActivateSubclass(windowNativeRootHandle(win))
		win.OnWindowEvent(events.Common.WindowDidMove, func(_ *application.WindowEvent) {
			a.handleWindowAssistMove(name)
			a.markTodoStickyGeometryDirty(todoID)
		})
		win.OnWindowEvent(events.Common.WindowDidResize, func(_ *application.WindowEvent) {
			syncSimulatedWindowDecorations(win)
			a.handleWindowAssistMove(name)
			a.markTodoStickyGeometryDirty(todoID)
		})
	} else {
		win.SetTitle(stickyWindowTitle(todo.Title))
		win.ExecJS(`window.dispatchEvent(new Event('shirashi-todos-change'))`)
	}
	hwnd := windowNativeRootHandle(win)
	a.assistMu.Lock()
	wasHidden := activateWindowAssistState(a.assistWindows[name], bounds, drop == nil)
	a.assistMu.Unlock()
	if drop != nil {
		platform.DetachAttachedWindow(hwnd)
	}
	platform.ClearWindowRegion(hwnd)
	if wasHidden {
		a.dispatchWindowAssistState(win, false, windowplace.SnapEdgeNone)
	}
	applySimulatedWindowFrame(win, true)
	win.SetBounds(bounds)
	win.Show()
	applySimulatedWindowFrame(win, true)
	platform.ClearWindowRegion(windowNativeRootHandle(win))
	a.registerWindowAssist(name, win)
	if focus && drop == nil {
		a.scheduleEdgeWindowHide(name, stickyReactivateDelay)
	}
	if focus {
		win.Focus()
	}
	a.setTodoStickyOpen(todoID, true)
	a.persistTodoStickyWindow(todoID, true)
}

func todoStickyBounds(app *application.App, state model.TodoSticky, drop *windowplace.Point) application.Rect {
	width := state.Width
	height := state.Height
	if width < stickyMinWidth {
		width = stickyDefaultWidth
	}
	if height < stickyMinHeight {
		height = stickyDefaultHeight
	}
	size := windowplace.Size{Width: width, Height: height}
	works := screenWorkAreas(app)
	fallback := mainScreenWorkArea(app)
	point := windowplace.Center(fallback, size)
	if drop != nil {
		work, ok := screenWorkAreaAtPoint(app, *drop)
		if !ok {
			work = fallback
		}
		point = windowplace.NearPoint(work, size, *drop, windowplace.Point{X: 24, Y: 24})
	} else if state.Width >= stickyMinWidth && state.Height >= stickyMinHeight {
		stored := windowplace.Point{X: state.X, Y: state.Y}
		point = restoreTodoStickyPoint(works, fallback, size, stored)
	}
	return application.Rect{X: point.X, Y: point.Y, Width: width, Height: height}
}

func restoreTodoStickyPoint(works []windowplace.Rect, fallback windowplace.Rect, size windowplace.Size, stored windowplace.Point) windowplace.Point {
	work := fallback
	storedRect := windowplace.Rect{X: stored.X, Y: stored.Y, Width: size.Width, Height: size.Height}
	bestArea := 0
	for _, candidate := range works {
		left := max(storedRect.X, candidate.X)
		top := max(storedRect.Y, candidate.Y)
		right := min(storedRect.X+storedRect.Width, candidate.X+candidate.Width)
		bottom := min(storedRect.Y+storedRect.Height, candidate.Y+candidate.Height)
		area := max(0, right-left) * max(0, bottom-top)
		if area > bestArea {
			bestArea = area
			work = candidate
		}
	}
	if bestArea == 0 {
		return windowplace.Clamp(work, size, stored)
	}
	if bestArea*2 >= storedRect.Width*storedRect.Height {
		return stored
	}
	return windowplace.Clamp(work, size, stored)
}

func screenWorkAreaAtPoint(app *application.App, point windowplace.Point) (windowplace.Rect, bool) {
	if app == nil {
		return windowplace.Rect{}, false
	}
	for _, screen := range app.Screen.GetAll() {
		if screen == nil {
			continue
		}
		bounds := screen.Bounds
		if point.X < bounds.X || point.X >= bounds.X+bounds.Width ||
			point.Y < bounds.Y || point.Y >= bounds.Y+bounds.Height {
			continue
		}
		return windowplace.Rect{
			X: screen.WorkArea.X, Y: screen.WorkArea.Y,
			Width: screen.WorkArea.Width, Height: screen.WorkArea.Height,
		}, true
	}
	return windowplace.Rect{}, false
}

func screenWorkAreas(app *application.App) []windowplace.Rect {
	if app == nil {
		return nil
	}
	screens := app.Screen.GetAll()
	works := make([]windowplace.Rect, 0, len(screens))
	for _, screen := range screens {
		if screen == nil {
			continue
		}
		works = append(works, windowplace.Rect{
			X: screen.WorkArea.X, Y: screen.WorkArea.Y,
			Width: screen.WorkArea.Width, Height: screen.WorkArea.Height,
		})
	}
	return works
}

func mainScreenWorkArea(app *application.App) windowplace.Rect {
	fallback := windowplace.Rect{Width: 1920, Height: 1080}
	if app == nil {
		return fallback
	}
	var owner screenOwner
	if mainWindow, ok := app.Window.GetByName("main"); ok {
		owner = mainWindow
	}
	screen := screenFromOwner(owner, app.Screen.GetPrimary())
	if screen == nil {
		return fallback
	}
	return windowplace.Rect{
		X: screen.WorkArea.X, Y: screen.WorkArea.Y,
		Width: screen.WorkArea.Width, Height: screen.WorkArea.Height,
	}
}

func (a *App) markTodoStickyGeometryDirty(todoID int64) {
	a.stickyMu.Lock()
	if timer := a.stickySaves[todoID]; timer != nil {
		timer.Stop()
	}
	a.stickySaves[todoID] = time.AfterFunc(350*time.Millisecond, func() {
		invokeWindowAsync("SaveTodoStickyGeometry", func() {
			a.persistTodoStickyWindow(todoID, true)
		})
	})
	a.stickyMu.Unlock()
}

func (a *App) persistTodoStickyWindow(todoID int64, open bool) {
	win, ok := application.Get().Window.GetByName(stickyWindowName(todoID))
	if !ok {
		return
	}
	bounds := a.assistedWindowBounds(stickyWindowName(todoID), win.Bounds())
	if bounds.Width < stickyMinWidth || bounds.Height < stickyMinHeight {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	_ = a.store.SaveTodoSticky(ctx, model.TodoSticky{
		TodoID: todoID,
		Open:   open,
		X:      bounds.X,
		Y:      bounds.Y,
		Width:  bounds.Width,
		Height: bounds.Height,
	})
	cancel()
}

func (a *App) setTodoStickyOpen(todoID int64, open bool) {
	a.stickyMu.Lock()
	defer a.stickyMu.Unlock()
	if open {
		a.stickyOpen[todoID] = struct{}{}
		return
	}
	delete(a.stickyOpen, todoID)
	if timer := a.stickySaves[todoID]; timer != nil {
		timer.Stop()
		delete(a.stickySaves, todoID)
	}
}

func (a *App) openTodoStickyIDs() []int64 {
	a.stickyMu.Lock()
	defer a.stickyMu.Unlock()
	ids := make([]int64, 0, len(a.stickyOpen))
	for id := range a.stickyOpen {
		ids = append(ids, id)
	}
	return ids
}

func (a *App) forgetTodoSticky(todoID int64) {
	a.setTodoStickyOpen(todoID, false)
	invokeWindowAsync("ForgetTodoSticky", func() {
		a.removeWindowAssist(stickyWindowName(todoID))
		if win, ok := application.Get().Window.GetByName(stickyWindowName(todoID)); ok {
			win.Hide()
		}
	})
}

func (a *App) flushTodoStickyWindows() {
	ids := a.openTodoStickyIDs()
	a.stickyMu.Lock()
	for id, timer := range a.stickySaves {
		if timer != nil {
			timer.Stop()
		}
		delete(a.stickySaves, id)
	}
	a.stickyMu.Unlock()
	for _, id := range ids {
		a.persistTodoStickyWindow(id, true)
	}
}
