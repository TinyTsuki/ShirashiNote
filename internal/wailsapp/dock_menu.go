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

// DockMenuState 浮窗右键菜单文案与项数（供独立 popup 窗渲染）。
type DockMenuState struct {
	ExpandAll   string `json:"expandAll"`
	CollapseAll string `json:"collapseAll"`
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
		ExpandAll:   loc.T("todo.expand_all_cards"),
		CollapseAll: loc.T("todo.collapse_all_cards"),
		Close:       loc.T("dock.menu.close"),
		Folded:      folded,
		Pinned:      pinned,
		ThroughOn:   through,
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
		b := menuWin.Bounds()
		px, py := dockWin.Position()
		b.X = px + clientX
		b.Y = py + clientY
		if scr := application.ScreenNearestDipPoint(application.Point{X: b.X, Y: b.Y}); scr != nil {
			work := scr.WorkArea
			b = clampMenuBounds(b, work)
		}
		menuWin.SetBounds(b)
		if hwnd := platform.RootWindowHandle(uintptr(menuWin.NativeWindow())); hwnd != 0 {
			platform.ClearWindowRegion(hwnd)
		}
		menuWin.Show()
		if hwnd := windowNativeRootHandle(menuWin); hwnd != 0 {
			_ = platform.ApplyDockBorderlessTransparent(hwnd, nil)
			platform.ClearWindowRegion(hwnd)
		}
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

func (a *App) setDockCardsExpanded(expanded bool) {
	application.InvokeAsync(func() {
		if menu, ok := application.Get().Window.GetByName("dockmenu"); ok {
			menu.Hide()
		}
		if win, ok := application.Get().Window.GetByName("taskdock"); ok {
			if expanded {
				win.ExecJS(`window.shirashiDockSetAllExpanded?.(true)`)
			} else {
				win.ExecJS(`window.shirashiDockSetAllExpanded?.(false)`)
			}
		}
	})
}

// DockMenuExpandAll 仅展开浮窗中的子项与备注。
func (a *App) DockMenuExpandAll() {
	a.setDockCardsExpanded(true)
}

// DockMenuCollapseAll 仅折叠浮窗中的子项与备注。
func (a *App) DockMenuCollapseAll() {
	a.setDockCardsExpanded(false)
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
