package wailsapp

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/windowplace"
)

type childPlacement uint8

const (
	placementCenter childPlacement = iota
	placementBottomRight
)

type screenOwner interface {
	GetScreen() (*application.Screen, error)
}

type placeableWindow interface {
	Size() (int, int)
	SetPosition(x, y int)
}

func screenFromOwner(owner screenOwner, fallback *application.Screen) *application.Screen {
	if owner != nil {
		if screen, err := owner.GetScreen(); err == nil && screen != nil {
			return screen
		}
	}
	return fallback
}

func placeOnScreen(win placeableWindow, screen *application.Screen, mode childPlacement) {
	if win == nil || screen == nil {
		return
	}
	width, height := win.Size()
	work := windowplace.Rect{
		X:      screen.WorkArea.X,
		Y:      screen.WorkArea.Y,
		Width:  screen.WorkArea.Width,
		Height: screen.WorkArea.Height,
	}
	size := windowplace.Size{Width: width, Height: height}
	point := windowplace.Center(work, size)
	if mode == placementBottomRight {
		point = windowplace.BottomRight(work, size, 24)
	}
	win.SetPosition(point.X, point.Y)
}

func placeOwnedWindow(app *application.App, win application.Window, mode childPlacement) {
	if app == nil || win == nil {
		return
	}
	var owner screenOwner
	if mainWindow, ok := app.Window.GetByName("main"); ok {
		owner = mainWindow
	}
	placeOnScreen(win, screenFromOwner(owner, app.Screen.GetPrimary()), mode)
}

func scaledAuxWindowSize(baseWidth, baseHeight, scale int) (int, int) {
	scale = model.NormalizeUIScale(scale)
	return baseWidth * scale / 100, baseHeight * scale / 100
}

func resizeOwnedWindow(app *application.App, win application.Window, width, height int) {
	if app == nil || win == nil || width <= 0 || height <= 0 {
		return
	}
	var owner screenOwner
	if mainWindow, ok := app.Window.GetByName("main"); ok {
		owner = mainWindow
	}
	screen := screenFromOwner(owner, app.Screen.GetPrimary())
	if screen == nil {
		return
	}
	work := windowplace.Rect{X: screen.WorkArea.X, Y: screen.WorkArea.Y, Width: screen.WorkArea.Width, Height: screen.WorkArea.Height}
	width = min(width, max(320, work.Width-24))
	height = min(height, max(320, work.Height-24))
	current := win.Bounds()
	point := windowplace.Center(work, windowplace.Size{Width: width, Height: height})
	if current.Width > 0 && current.Height > 0 {
		point = windowplace.Clamp(work, windowplace.Size{Width: width, Height: height}, windowplace.Point{
			X: current.X + (current.Width-width)/2,
			Y: current.Y + (current.Height-height)/2,
		})
	}
	win.SetMinSize(min(width, 520), min(height, 420))
	win.SetBounds(application.Rect{X: point.X, Y: point.Y, Width: width, Height: height})
}
