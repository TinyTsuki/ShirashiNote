// Package wailsapp 将 ShirashiNote 挂到 Wails：run.go 负责进程外壳、嵌入资源与托盘；app.go 实现提供给前端的 App 服务绑定。
package wailsapp

import (
	"embed"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"vanilla.xin/shirashi/internal/assets"
	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/logx"
	"vanilla.xin/shirashi/internal/meta"
	"vanilla.xin/shirashi/internal/paths"
	"vanilla.xin/shirashi/internal/platform"
)

//go:embed all:frontend/dist
var frontend embed.FS

const autostartArg = "--shirashi-autostart"
const restartWaitPrefix = "--shirashi-wait-pid="
const windowsAppUserModelID = "Shirashi"

// Run 创建 App 服务、配置单实例与资源服务，打开主窗口并进入事件循环；阻塞直到应用退出。
func Run() error {
	disableExternalFrontendServer()
	waitForRestartParent(os.Args)
	if _, err := paths.Prepare(); err != nil {
		return err
	}
	platform.SetCurrentProcessAppUserModelID(windowsAppUserModelID)
	autostartLaunch := isAutostartLaunch(os.Args)
	service, err := NewApp()
	if err != nil {
		return err
	}
	app := application.New(application.Options{
		Name:        "Shirashi",
		Description: "Shirashi",
		Icon:        assets.AppIconBytes(),
		ErrorHandler: func(err error) {
			logx.L.Error("wails error", "err", err)
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "vanilla.xin.shirashi",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if isAutostartLaunch(data.Args) {
					service.RestoreFloatingIfNeeded()
					return
				}
				service.OpenMain()
			},
			ExitCode: 0,
		},
		Services: []application.Service{
			application.NewService(notifications.New()),
			application.NewService(service),
		},
		Assets: application.AssetOptions{
			Handler: userDataAssetHandler(application.BundledAssetFileServer(frontend)),
		},
	})
	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "main",
		Title:                      meta.CurrentBuild().WindowTitle,
		URL:                        "/",
		Width:                      920,
		Height:                     640,
		MinWidth:                   760,
		MinHeight:                  520,
		Frameless:                  true,
		Hidden:                     autostartLaunch,
		BackgroundType:             application.BackgroundTypeTransparent,
		BackgroundColour:           application.NewRGBA(0, 0, 0, 0),
		DevToolsEnabled:            false,
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			DisableFramelessWindowDecorations: true,
			NonClientRegionSupport:            true,
			BackdropType:                      application.None,
		},
	})
	newEdgeTooltipWindow(app)
	bindSimulatedWindowFrame(mainWindow, true)
	platform.InstallClickActivateSubclass(platform.RootWindowHandle(uintptr(mainWindow.NativeWindow())))
	mainWindow.OnWindowEvent(events.Common.WindowDidResize, func(_ *application.WindowEvent) {
		syncSimulatedWindowDecorations(mainWindow)
		syncMainWindowState(mainWindow)
		service.RefreshWindowHitArea("main")
	})
	mainWindow.OnWindowEvent(events.Common.WindowMaximise, func(_ *application.WindowEvent) {
		syncMainWindowState(mainWindow)
	})
	mainWindow.OnWindowEvent(events.Common.WindowUnMaximise, func(_ *application.WindowEvent) {
		syncMainWindowState(mainWindow)
		syncSimulatedWindowDecorations(mainWindow)
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(_ *application.ApplicationEvent) {
		// 透明无边框首窗在部分 Win10/WebView2 组合下不会可靠地执行隐式 Show。
		// 普通启动明确显示；自动启动仍保持托盘静默。
		if !autostartLaunch {
			revealWindow(func() {
				mainWindow.SetIgnoreMouseEvents(false)
				mainWindow.Show()
			}, mainWindow.Focus, func() uintptr { return windowNativeRootHandle(mainWindow) }, false)
		}
		// WebView2 的首次建窗成本留在启动空闲阶段，避免首次点击设置/新增待办时等待。
		time.AfterFunc(120*time.Millisecond, func() {
			invokeWindowAsync("PrewarmAuxWindows", func() {
				prewarmSingletonWindow(app, "editor", loc.T("editor.window_title"), "/editor.html", 560, 620)
				prewarmSingletonWindow(app, "settings", loc.T("settings.title"), "/settings.html", 520, 520)
			})
		})
		time.AfterFunc(350*time.Millisecond, func() {
			service.RestoreFloatingIfNeeded()
			service.RestoreTodoStickies()
		})
	})
	setupTray(app, service)
	setupDockMenu(app)
	return app.Run()
}

func userDataAssetHandler(fallback http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		const prefix = "/shirashi-data/"
		if !strings.HasPrefix(request.URL.Path, prefix) {
			fallback.ServeHTTP(response, request)
			return
		}
		dataDir, err := paths.DataDir()
		if err != nil {
			http.NotFound(response, request)
			return
		}
		fullPath, ok := resolveUserDataAssetPath(request.URL.Path, dataDir)
		if !ok {
			http.NotFound(response, request)
			return
		}
		info, err := os.Stat(fullPath)
		if err != nil || info.IsDir() {
			http.NotFound(response, request)
			return
		}
		response.Header().Set("Cache-Control", "private, max-age=3600")
		http.ServeFile(response, request, fullPath)
	})
}

func resolveUserDataAssetPath(requestPath, dataDir string) (string, bool) {
	const prefix = "/shirashi-data/"
	relative, err := url.PathUnescape(strings.TrimPrefix(requestPath, prefix))
	if err != nil {
		return "", false
	}
	relative = filepath.Clean(filepath.FromSlash(relative))
	if relative == "." || relative == "" || filepath.IsAbs(relative) || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", false
	}
	if relative != "images" && !strings.HasPrefix(relative, "images"+string(filepath.Separator)) {
		return "", false
	}
	return filepath.Join(dataDir, relative), true
}

func waitForRestartParent(args []string) {
	for _, arg := range args[1:] {
		if !strings.HasPrefix(arg, restartWaitPrefix) {
			continue
		}
		pid, err := strconv.Atoi(strings.TrimPrefix(arg, restartWaitPrefix))
		if err == nil && pid > 0 {
			platform.WaitForProcessExit(pid, 15*time.Second)
		}
		return
	}
}

func syncMainWindowState(win application.Window) {
	if win == nil {
		return
	}
	if win.IsMaximised() {
		win.ExecJS(`window.dispatchEvent(new CustomEvent("shirashi-window-maximized", {detail:{maximized:true}}))`)
		return
	}
	win.ExecJS(`window.dispatchEvent(new CustomEvent("shirashi-window-maximized", {detail:{maximized:false}}))`)
}

func isAutostartLaunch(args []string) bool {
	for _, arg := range args[1:] {
		if arg == autostartArg {
			return true
		}
	}
	return false
}

// disableExternalFrontendServer 在打包运行时清掉外部前端开发服务器地址，避免误连 dev server。
func disableExternalFrontendServer() {
	if os.Getenv("SHIRASHI_ALLOW_FRONTEND_DEVSERVER") == "1" {
		return
	}
	if os.Getenv("FRONTEND_DEVSERVER_URL") != "" {
		logx.L.Warn("ignore external frontend devserver in desktop runtime")
		_ = os.Unsetenv("FRONTEND_DEVSERVER_URL")
	}
}

// setupTray 注册托盘图标：左键打开主窗，右键弹出 Wails WebView 菜单窗（可随状态热更新文案）。
func setupTray(app *application.App, service *App) {
	trayMenuWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "traymenu",
		Title:                      loc.T("app.title"),
		URL:                        "/traymenu.html",
		Width:                      menuWindowDefaultWidth,
		Height:                     menuWindowDefaultHeight,
		MinWidth:                   menuWindowMinWidth,
		MinHeight:                  menuWindowMinHeight,
		MaxWidth:                   menuWindowMaxWidth,
		MaxHeight:                  menuWindowMaxHeight,
		Frameless:                  true,
		AlwaysOnTop:                true,
		BackgroundType:             application.BackgroundTypeTransparent,
		BackgroundColour:           application.NewRGBA(0, 0, 0, 0),
		Hidden:                     true,
		DisableResize:              true,
		HideOnFocusLost:            true,
		DevToolsEnabled:            false,
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
			NonClientRegionSupport:            true,
			BackdropType:                      application.None,
		},
	})
	trayMenuWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		trayMenuWin.Hide()
		e.Cancel()
	})
	if hwnd := platform.RootWindowHandle(uintptr(trayMenuWin.NativeWindow())); hwnd != 0 {
		_ = platform.ApplyDockBorderlessTransparent(hwnd, nil)
		platform.ClearWindowRegion(hwnd)
	}
	platform.InstallClickActivateSubclass(platform.RootWindowHandle(uintptr(trayMenuWin.NativeWindow())))

	tray := app.SystemTray.New()
	tray.SetIcon(assets.AppIconBytes())
	tray.SetTooltip(loc.T("app.title"))

	tray.OnClick(func() {
		service.OpenMain()
	})
	tray.OnRightClick(func() {
		go service.showTrayMenuPopup()
	})
}

// setupDockMenu 注册浮窗右键菜单 popup（屏幕坐标定位，不受浮窗 WebView 高度限制）。
func setupDockMenu(app *application.App) {
	dockMenuWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "dockmenu",
		Title:                      loc.T("app.title"),
		URL:                        "/dockmenu.html",
		Width:                      menuWindowDefaultWidth,
		Height:                     menuWindowDefaultHeight,
		MinWidth:                   menuWindowMinWidth,
		MinHeight:                  menuWindowMinHeight,
		MaxWidth:                   menuWindowMaxWidth,
		MaxHeight:                  menuWindowMaxHeight,
		Frameless:                  true,
		AlwaysOnTop:                true,
		BackgroundType:             application.BackgroundTypeTransparent,
		BackgroundColour:           application.NewRGBA(0, 0, 0, 0),
		Hidden:                     true,
		DisableResize:              true,
		HideOnFocusLost:            true,
		DevToolsEnabled:            false,
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
			NonClientRegionSupport:            true,
			BackdropType:                      application.None,
		},
	})
	dockMenuWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		dockMenuWin.Hide()
		e.Cancel()
	})
	if hwnd := platform.RootWindowHandle(uintptr(dockMenuWin.NativeWindow())); hwnd != 0 {
		_ = platform.ApplyDockBorderlessTransparent(hwnd, nil)
		platform.ClearWindowRegion(hwnd)
	}
	platform.InstallClickActivateSubclass(platform.RootWindowHandle(uintptr(dockMenuWin.NativeWindow())))
}
