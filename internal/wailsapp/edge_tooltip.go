package wailsapp

import (
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	edgeTooltipWidth  = 280
	edgeTooltipHeight = 46
)

func newEdgeTooltipWindow(app *application.App) application.Window {
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "edge-tooltip",
		Title:                      "",
		URL:                        "/edge-tooltip.html",
		Width:                      edgeTooltipWidth,
		Height:                     edgeTooltipHeight,
		Frameless:                  true,
		AlwaysOnTop:                true,
		Hidden:                     true,
		DisableResize:              true,
		BackgroundType:             application.BackgroundTypeTransparent,
		BackgroundColour:           application.NewRGBA(0, 0, 0, 0),
		DevToolsEnabled:            false,
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
			NonClientRegionSupport:            true,
			BackdropType:                      application.None,
		},
	})
	return win
}

// ShowEdgeTooltip 将胶囊标题限制在鼠标所在屏幕的可用区域内。
func (a *App) ShowEdgeTooltip(title string, screenX, screenY int) {
	title = strings.TrimSpace(title)
	if title == "" {
		a.HideEdgeTooltip()
		return
	}
	invokeWindowAsync("ShowEdgeTooltip", func() {
		win, ok := application.Get().Window.GetByName("edge-tooltip")
		if !ok {
			return
		}
		bounds := application.Rect{X: screenX + 14, Y: screenY + 18, Width: edgeTooltipWidth, Height: edgeTooltipHeight}
		if screen := application.ScreenNearestDipPoint(application.Point{X: screenX, Y: screenY}); screen != nil {
			bounds = clampEdgeTooltipBounds(screenX, screenY, edgeTooltipWidth, edgeTooltipHeight, screen.WorkArea)
		}
		win.SetBounds(bounds)
		win.ExecJS("window.shirashiEdgeTooltipApply?.(" + strconv.Quote(title) + ")")
		win.SetIgnoreMouseEvents(true)
		win.Show()
	})
	a.edgeTooltipMu.Lock()
	if a.edgeTooltipTimer != nil {
		a.edgeTooltipTimer.Stop()
	}
	a.edgeTooltipTimer = time.AfterFunc(3200*time.Millisecond, a.HideEdgeTooltip)
	a.edgeTooltipMu.Unlock()
}

func (a *App) HideEdgeTooltip() {
	a.edgeTooltipMu.Lock()
	if a.edgeTooltipTimer != nil {
		a.edgeTooltipTimer.Stop()
		a.edgeTooltipTimer = nil
	}
	a.edgeTooltipMu.Unlock()
	invokeWindowAsync("HideEdgeTooltip", func() {
		if win, ok := application.Get().Window.GetByName("edge-tooltip"); ok {
			win.Hide()
		}
	})
}

func clampEdgeTooltipBounds(pointerX, pointerY, width, height int, work application.Rect) application.Rect {
	x := pointerX + 14
	y := pointerY + 18
	if x+width > work.X+work.Width {
		x = pointerX - width - 14
	}
	if y+height > work.Y+work.Height {
		y = pointerY - height - 14
	}
	if x < work.X {
		x = work.X
	}
	if y < work.Y {
		y = work.Y
	}
	if x+width > work.X+work.Width {
		x = work.X + work.Width - width
	}
	if y+height > work.Y+work.Height {
		y = work.Y + work.Height - height
	}
	return application.Rect{X: x, Y: y, Width: width, Height: height}
}
