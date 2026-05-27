package wailsapp

import (
	"net/url"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"vanilla.xin/shirashi/internal/logx"
	"vanilla.xin/shirashi/internal/platform"
)

// wailsNotifier 将提醒循环产生的文案交给 Wails 桌面通知服务显示。
type wailsNotifier struct {
	app *App
}

func (n wailsNotifier) Notify(title, body string, todoID int64, desktop, dialog bool) bool {
	delivered := false
	if desktop {
		if err := notifications.New().SendNotification(notifications.NotificationOptions{
			ID:    "shirashi-reminder",
			Title: title,
			Body:  body,
		}); err != nil {
			logx.L.Warn("system reminder notification failed", "err", err)
		} else {
			delivered = true
		}
	}
	if dialog && n.app != nil {
		delivered = n.app.showReminderPopup(title, body, todoID) || delivered
	}
	return delivered
}

func (a *App) showReminderPopup(title, body string, todoID int64) bool {
	if a == nil {
		return false
	}
	return application.InvokeSyncWithResult(func() (ok bool) {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		pageURL := "/reminder.html?title=" + url.QueryEscape(title) + "&body=" + url.QueryEscape(body)
		if todoID > 0 {
			pageURL += "&todo=" + strconv.FormatInt(todoID, 10)
		}
		openReminderWindow(pageURL)
		return true
	})
}

func openReminderWindow(pageURL string) {
	app := application.Get()
	const name = "reminder"
	if win, ok := app.Window.GetByName(name); ok {
		win.SetURL(pageURL)
		win.Show()
		win.Focus()
		if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
			platform.ClearWindowRegion(hwnd)
			platform.SyncFramelessWindowDecorations(hwnd)
		}
		platform.InstallClickActivateSubclass(platform.RootWindowHandle(uintptr(win.NativeWindow())))
		return
	}
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       name,
		Title:                      "Shirashi Reminder",
		URL:                        pageURL,
		Width:                      360,
		Height:                     112,
		MinWidth:                   320,
		MinHeight:                  96,
		MaxWidth:                   460,
		MaxHeight:                  160,
		Frameless:                  true,
		AlwaysOnTop:                true,
		BackgroundType:             application.BackgroundTypeTranslucent,
		BackgroundColour:           application.NewRGBA(0, 0, 0, 0),
		DisableResize:              true,
		MinimiseButtonState:        application.ButtonHidden,
		MaximiseButtonState:        application.ButtonHidden,
		CloseButtonState:           application.ButtonHidden,
		DevToolsEnabled:            false,
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
		},
	})
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		win.Hide()
		e.Cancel()
	})
	if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
		platform.ClearWindowRegion(hwnd)
		platform.SyncFramelessWindowDecorations(hwnd)
	}
	platform.InstallClickActivateSubclass(platform.RootWindowHandle(uintptr(win.NativeWindow())))
	win.Show()
	win.Focus()
}

// SendNotification 保留给旧调用路径；新提醒投递使用 Notify。
func (n wailsNotifier) SendNotification(title, body string) {
	if err := notifications.New().SendNotification(notifications.NotificationOptions{
		ID:    "shirashi-reminder",
		Title: title,
		Body:  body,
	}); err != nil {
		logx.L.Warn("system notification failed", "err", err)
	}
}
