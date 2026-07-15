package wailsapp

import (
	"fmt"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vanilla.xin/shirashi/internal/platform"
)

// OpenMainHoliday 激活主窗口并跳转到生成该待办的节日事件。
func (a *App) OpenMainHoliday(eventKey, date string) {
	invokeWindowAsync("OpenMainHoliday", func() {
		if win, ok := application.Get().Window.GetByName("main"); ok {
			hwnd := windowNativeRootHandle(win)
			if hwnd == 0 {
				return
			}
			win.SetIgnoreMouseEvents(false)
			win.Show()
			platform.ShowWindow(hwnd)
			platform.ActivateWindow(hwnd)
			win.Focus()
			win.ExecJS(fmt.Sprintf(`window.dispatchEvent(new CustomEvent('shirashi-focus-holiday',{detail:{key:%s,date:%s}}))`, strconv.Quote(eventKey), strconv.Quote(date)))
		}
	})
}
