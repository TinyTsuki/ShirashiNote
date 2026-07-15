package wailsapp

import (
	"encoding/json"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/logx"
	"vanilla.xin/shirashi/internal/platform"
)

type TrayMenuLabels struct {
	Open          string `json:"open"`
	Float         string `json:"float"`
	Through       string `json:"through"`
	Quit          string `json:"quit"`
	FloatActive   bool   `json:"floatActive"`
	ThroughActive bool   `json:"throughActive"`
}

// TrayMenuState 由前端在加载或刷新时拉取，与后端 ExecJS 推送的路径并列，避免竞态。
func (a *App) TrayMenuState() TrayMenuLabels {
	return a.trayMenuLabels()
}

func (a *App) trayMenuLabels() TrayMenuLabels {
	a.mu.Lock()
	visible := a.floatingVisible
	through := a.floatingClickThrough
	a.mu.Unlock()
	out := TrayMenuLabels{
		Open:          loc.T("tray.open"),
		Quit:          loc.T("tray.quit"),
		FloatActive:   visible,
		ThroughActive: through,
	}
	if visible {
		out.Float = loc.T("tray.float_disable")
	} else {
		out.Float = loc.T("tray.float_enable")
	}
	if through {
		out.Through = loc.T("tray.through_disable")
	} else {
		out.Through = loc.T("tray.through_enable")
	}
	return out
}

// showTrayMenuPopup 在托盘右键时由独立 goroutine 调用；窗口定位于光标附近（DIP），并限制在工作区内。
func (a *App) showTrayMenuPopup() {
	defer logx.RecoverPanic("showTrayMenuPopup")
	win, ok := application.Get().Window.GetByName("traymenu")
	if !ok {
		return
	}
	b := win.Bounds()
	placed := false
	if cx, cy, okMouse := platform.CursorScreenPoint(); okMouse {
		dip := application.PhysicalToDipPoint(application.Point{X: int(cx), Y: int(cy)})
		if scr := application.ScreenNearestDipPoint(dip); scr != nil {
			work := scr.WorkArea
			x, y := dip.X, dip.Y
			if x+b.Width > work.X+work.Width {
				x = work.X + work.Width - b.Width
			}
			if y+b.Height > work.Y+work.Height {
				y = work.Y + work.Height - b.Height
			}
			if x < work.X {
				x = work.X
			}
			if y < work.Y {
				y = work.Y
			}
			b.X, b.Y = x, y
			win.SetBounds(b)
			placed = true
		}
	}
	if !placed {
		if scr := application.GetScreenByIndex(0); scr != nil {
			work := scr.WorkArea
			b := win.Bounds()
			b.X = work.X + work.Width - b.Width - 8
			b.Y = work.Y + work.Height - b.Height - 8
			win.SetBounds(b)
		}
	}
	if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
		platform.ClearWindowRegion(hwnd)
	}
	win.Show()
	win.Focus()
	payload, err := json.Marshal(a.trayMenuLabels())
	if err != nil {
		return
	}
	win.ExecJS(`window.shirashiTrayMenuApply && window.shirashiTrayMenuApply(` + string(payload) + `)`)
}

// notifyTrayMenuUI 在浮窗/穿透等状态变更时刷新已打开的托盘菜单窗；从任意 goroutine 调用均可。
func (a *App) notifyTrayMenuUI() {
	application.InvokeAsync(func() {
		defer logx.RecoverPanic("notifyTrayMenuUI")
		win, ok := application.Get().Window.GetByName("traymenu")
		if !ok || !win.IsVisible() {
			return
		}
		b, err := json.Marshal(a.trayMenuLabels())
		if err != nil {
			return
		}
		win.ExecJS(`window.shirashiTrayMenuApply && window.shirashiTrayMenuApply(` + string(b) + `)`)
	})
}

func (a *App) trayMenuHideAsync() {
	application.InvokeAsync(func() {
		if win, ok := application.Get().Window.GetByName("traymenu"); ok {
			win.Hide()
		}
	})
}

func (a *App) TrayMenuHide() {
	a.trayMenuHideAsync()
}

// TrayMenuOpenMain 从托盘菜单打开主窗口并关闭菜单。
func (a *App) TrayMenuOpenMain() {
	a.trayMenuHideAsync()
	a.OpenMain()
}

// TrayMenuToggleFloat 切换任务浮窗显示并关闭托盘菜单。
func (a *App) TrayMenuToggleFloat() {
	go func() {
		defer logx.RecoverPanic("TrayMenuToggleFloat")
		a.ToggleFloatingMode()
		a.trayMenuHideAsync()
	}()
}

// TrayMenuToggleThrough 切换点击穿透并关闭托盘菜单。
func (a *App) TrayMenuToggleThrough() {
	go func() {
		defer logx.RecoverPanic("TrayMenuToggleThrough")
		a.ToggleFloatingClickThrough()
		a.trayMenuHideAsync()
	}()
}

// TrayMenuQuit 退出应用。
func (a *App) TrayMenuQuit() {
	a.trayMenuHideAsync()
	a.QuitApp()
}
