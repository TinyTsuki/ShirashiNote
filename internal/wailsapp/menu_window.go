package wailsapp

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"vanilla.xin/shirashi/internal/platform"
)

const (
	menuWindowDefaultWidth  = 220
	menuWindowDefaultHeight = 220
	menuWindowMinWidth      = 180
	menuWindowMinHeight     = 80
	menuWindowMaxWidth      = 320
	menuWindowMaxHeight     = 600
)

func normaliseMenuWindowSize(width, height int) (int, int) {
	return clampInt(width, menuWindowMinWidth, menuWindowMaxWidth), clampInt(height, menuWindowMinHeight, menuWindowMaxHeight)
}

func clampMenuBounds(bounds, work application.Rect) application.Rect {
	if bounds.Width > work.Width {
		bounds.Width = work.Width
	}
	if bounds.Height > work.Height {
		bounds.Height = work.Height
	}
	if bounds.X+bounds.Width > work.X+work.Width {
		bounds.X = work.X + work.Width - bounds.Width
	}
	if bounds.Y+bounds.Height > work.Y+work.Height {
		bounds.Y = work.Y + work.Height - bounds.Height
	}
	if bounds.X < work.X {
		bounds.X = work.X
	}
	if bounds.Y < work.Y {
		bounds.Y = work.Y
	}
	return bounds
}

func clampInt(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func resizeMenuWindow(name string, width, height int) {
	width, height = normaliseMenuWindowSize(width, height)
	application.InvokeAsync(func() {
		win, ok := application.Get().Window.GetByName(name)
		if !ok {
			return
		}
		bounds := win.Bounds()
		bounds.Width = width
		bounds.Height = height
		if screen := application.ScreenNearestDipPoint(application.Point{X: bounds.X, Y: bounds.Y}); screen != nil {
			bounds = clampMenuBounds(bounds, screen.WorkArea)
		}
		win.SetBounds(bounds)
		if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
			platform.ClearWindowRegion(hwnd)
		}
	})
}

// TrayMenuResize 应用前端实测尺寸，避免菜单项被固定窗口高度裁切。
func (a *App) TrayMenuResize(width, height int) {
	resizeMenuWindow("traymenu", width, height)
}

// DockMenuResize 应用前端实测尺寸，避免隐藏项切换后菜单窗口高度失配。
func (a *App) DockMenuResize(width, height int) {
	resizeMenuWindow("dockmenu", width, height)
}
