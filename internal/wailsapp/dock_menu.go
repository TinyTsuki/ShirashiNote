package wailsapp

import (
	"context"
	"encoding/json"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/logx"
	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/platform"
)

const (
	dockMenuWidthPx     = 172
	dockMenuShellPadPx  = 8
	dockMenuItemPx      = 36
	dockMenuGapPx       = 2
	dockMenuPadTopPx    = 6
	dockMenuPadBottomPx = 10
)

const dockMenuWindowWidthPx = dockMenuWidthPx + dockMenuShellPadPx*2

// DockMenuState 浮窗右键菜单文案与项数（供独立 popup 窗渲染）。
type DockMenuState struct {
	Fold        string `json:"fold"`
	Pin         string `json:"pin"`
	Through     string `json:"through,omitempty"`
	Close       string `json:"close"`
	ShowThrough bool   `json:"showThrough"`
	Folded      bool   `json:"folded"`
	Pinned      bool   `json:"pinned"`
	ThroughOn   bool   `json:"throughOn"`
}

func (a *App) dockMenuState() DockMenuState {
	ctx, cancel := contextWithSettingsTimeout()
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		set = model.DefaultSettings()
	}
	a.mu.Lock()
	folded := a.dockFolded
	pinned := a.effectiveDockTopLocked(set)
	through := a.floatingClickThrough
	a.mu.Unlock()
	st := DockMenuState{
		Close:     loc.T("dock.menu.close"),
		Folded:    folded,
		Pinned:    pinned,
		ThroughOn: through,
	}
	if folded {
		st.Fold = loc.T("dock.fold_expand_tip")
	} else {
		st.Fold = loc.T("dock.fold_collapse_tip")
	}
	if pinned {
		st.Pin = loc.T("dock.unpin")
	} else {
		st.Pin = loc.T("dock.pin")
	}
	if set.OverlayThroughButtonEnabled {
		st.ShowThrough = true
		if through {
			st.Through = loc.T("tray.through_disable")
		} else {
			st.Through = loc.T("tray.through_enable")
		}
	}
	return st
}

// DockMenuState 供 dockmenu 页面拉取菜单文案。
func (a *App) DockMenuState() DockMenuState {
	return a.dockMenuState()
}

func dockMenuHeight(items int) int {
	if items < 3 {
		items = 3
	}
	return dockMenuShellPadPx*2 + dockMenuPadTopPx + dockMenuPadBottomPx + items*dockMenuItemPx + (items-1)*dockMenuGapPx
}

// ShowDockContextMenu 在屏幕光标附近弹出独立菜单窗，避免浮窗过小时 WebView 裁切菜单。
func (a *App) ShowDockContextMenu(clientX, clientY int) {
	application.InvokeAsync(func() {
		defer logx.RecoverPanic("ShowDockContextMenu")
		dockWin, ok := application.Get().Window.GetByName("taskdock")
		if !ok {
			return
		}
		menuWin, ok := application.Get().Window.GetByName("dockmenu")
		if !ok {
			return
		}
		st := a.dockMenuState()
		items := 3
		if st.ShowThrough {
			items = 4
		}
		menuH := dockMenuHeight(items)
		b := menuWin.Bounds()
		b.Width = dockMenuWindowWidthPx
		b.Height = menuH
		px, py := dockWin.Position()
		b.X = px + clientX
		b.Y = py + clientY
		if scr := application.ScreenNearestDipPoint(application.Point{X: b.X, Y: b.Y}); scr != nil {
			work := scr.WorkArea
			if b.X+b.Width > work.X+work.Width {
				b.X = work.X + work.Width - b.Width
			}
			if b.Y+b.Height > work.Y+work.Height {
				b.Y = work.Y + work.Height - b.Height
			}
			if b.X < work.X {
				b.X = work.X
			}
			if b.Y < work.Y {
				b.Y = work.Y
			}
		}
		menuWin.SetBounds(b)
		if hwnd := platform.RootWindowHandle(uintptr(menuWin.NativeWindow())); hwnd != 0 {
			platform.ClearWindowRegion(hwnd)
		}
		menuWin.Show()
		menuWin.Focus()
		a.pushDockMenuLabels(menuWin, st)
	})
}

func (a *App) pushDockMenuLabels(menuWin application.Window, st DockMenuState) {
	payload, err := json.Marshal(st)
	if err != nil {
		return
	}
	// 首次弹出时 ES module 可能尚未就绪，短轮询直到 apply 可用。
	menuWin.ExecJS(`(function(data){
		var n = 0;
		function tick(){
			if (window.shirashiDockMenuApply) {
				window.shirashiDockMenuApply(data);
				return;
			}
			if (window.shirashiDockMenuPull) {
				window.shirashiDockMenuPull();
				return;
			}
			if (++n < 48) setTimeout(tick, 40);
		}
		tick();
	})(` + string(payload) + `)`)
}

func (a *App) dockMenuHideAsync() {
	application.InvokeAsync(func() {
		if win, ok := application.Get().Window.GetByName("dockmenu"); ok {
			win.Hide()
		}
	})
}

// DockMenuHide 关闭浮窗右键 popup 菜单。
func (a *App) DockMenuHide() {
	a.dockMenuHideAsync()
}

// DockMenuToggleFold 菜单项：折叠/展开浮窗。
func (a *App) DockMenuToggleFold() {
	a.dockMenuHideAsync()
	a.mu.Lock()
	next := !a.dockFolded
	a.mu.Unlock()
	a.SetTaskDockFolded(next)
	a.notifyDockUI()
}

func (a *App) notifyDockUI() {
	if win, ok := application.Get().Window.GetByName("taskdock"); ok {
		win.ExecJS(`window.dispatchEvent(new Event('shirashi-settings-change'))`)
	}
}

// DockMenuTogglePin 菜单项：切换置顶。
func (a *App) DockMenuTogglePin() {
	a.dockMenuHideAsync()
	_ = a.ToggleTaskDockPinned()
	a.notifyDockUI()
}

// DockMenuToggleThrough 菜单项：切换穿透。
func (a *App) DockMenuToggleThrough() {
	a.dockMenuHideAsync()
	_ = a.ToggleFloatingClickThrough()
	a.notifyDockUI()
}

func contextWithSettingsTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 3*time.Second)
}

// DockMenuClose 菜单项：关闭浮窗。
func (a *App) DockMenuClose() {
	a.dockMenuHideAsync()
	a.CloseTaskDock()
}
