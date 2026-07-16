package wailsapp

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"vanilla.xin/shirashi/internal/platform"
)

// applySimulatedWindowFrame 解除原生标题栏约束，并让顶部拖动边界以 WebView 模拟窗口为准。
func applySimulatedWindowFrame(win application.Window, resizable bool) {
	hwnd := windowNativeRootHandle(win)
	if hwnd == 0 {
		return
	}
	_ = platform.ApplySimulatedWindowFrame(hwnd, resizable)
	platform.SyncFramelessWindowDecorations(hwnd)
	platform.InstallWindowTopConstraint(hwnd)
}

func bindSimulatedWindowFrame(win application.Window, resizable bool) {
	if win == nil {
		return
	}
	applySimulatedWindowFrame(win, resizable)
	win.OnWindowEvent(events.Common.WindowShow, func(_ *application.WindowEvent) {
		applySimulatedWindowFrame(win, resizable)
	})
}

func syncSimulatedWindowDecorations(win application.Window) {
	if hwnd := windowNativeRootHandle(win); hwnd != 0 {
		platform.SyncFramelessWindowDecorations(hwnd)
	}
}
