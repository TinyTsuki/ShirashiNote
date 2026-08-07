package wailsapp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"vanilla.xin/shirashi/internal/backup"
	"vanilla.xin/shirashi/internal/calendarx"
	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/logx"
	"vanilla.xin/shirashi/internal/meta"
	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/paths"
	"vanilla.xin/shirashi/internal/platform"
	"vanilla.xin/shirashi/internal/reminder"
	"vanilla.xin/shirashi/internal/storage"
)

// 本文件实现 Wails Service「App」：前端通过绑定调用这些方法完成业务与窗口操作。

// dockTitleStripPx 浮窗标题栏高度（与前端 .dock-title、Win32 命中条一致）。
const dockTitleStripPx = 24

// dockFoldedStripPx 折叠态窗口高度；保持与展开态标题栏同高。
const dockFoldedStripPx = dockTitleStripPx

// dockListVerticalPadPx 列表区上下内边距之和（与 .dock-list padding 一致）。
const dockListVerticalPadPx = 8

// dockRowMinPx 单行待办卡片高度（与 .dock-list .todo-card min-height 一致）。
const dockRowMinPx = 48

var singletonWindowURLs sync.Map

func singletonWindowURL(name string) string {
	value, _ := singletonWindowURLs.Load(name)
	url, _ := value.(string)
	return url
}

func rememberSingletonWindowURL(name, url string) {
	singletonWindowURLs.Store(name, url)
}

// dockMinExpandedHeightPx 展开态最小窗口高度 = 标题 + 列表边距 + 一行卡片。
const dockMinExpandedHeightPx = dockTitleStripPx + dockListVerticalPadPx + dockRowMinPx

// App 聚合 SQLite 存储、后台提醒循环，以及任务浮窗相关的窗口状态与 Win32 命中区域。
type App struct {
	store           *storage.Store
	holidayProvider *calendarx.AilccProvider
	loop            *reminder.Loop
	cancel          context.CancelFunc
	mu              sync.Mutex
	dockMu          sync.Mutex
	traceMu         sync.Mutex
	traceFile       *os.File
	traceDate       string
	traceSeq        atomic.Int64
	confirmSeq      atomic.Int64

	floatingVisible       bool
	floatingClickThrough  bool
	dockHit               platform.OverlayHitState
	dockUninstall         func()
	dockResizeHooked      bool
	dockExpandedHeight    int
	dockFolded            bool
	dockThroughCancel     context.CancelFunc
	dockGeomHooked        bool
	dockPinnedOverride    *bool
	dockGeomDirty         atomic.Bool
	dockGeomFlushCancel   context.CancelFunc
	assistMu              sync.Mutex
	assistWindows         map[string]*windowAssistState
	windowSnapEnabled     bool
	dockEdgeAutoHide      bool
	stickyEdgeAutoHide    bool
	edgeRevealMode        model.EdgeRevealMode
	edgeTooltipMu         sync.Mutex
	edgeTooltipTimer      *time.Timer
	imagePreviewBounds    application.Rect
	imagePreviewHasBounds bool

	confirmMu          sync.Mutex
	confirmSlots       map[int64]*confirmSlot
	stickyMu           sync.Mutex
	stickyOpen         map[int64]struct{}
	stickySaves        map[int64]*time.Timer
	calendarMu         sync.Mutex
	localCalendarCache map[int][]calendarx.Event
	calendarNow        func() time.Time
	holidayNotify      func(title, body string) bool
}

// ConfirmParams 供独立确认子窗口展示的文案与按钮语义。
type ConfirmParams struct {
	Title       string
	Message     string
	OkLabel     string
	CancelLabel string
	OkDanger    bool
}

type confirmSlot struct {
	id      int64
	payload ConfirmParams
	cascade int
	ch      chan bool
}

func invokeWindowAsync(label string, fn func()) {
	application.InvokeAsync(func() {
		defer logx.RecoverPanic(label)
		fn()
	})
}

// revealWindow 始终先走 Wails 的显示路径，再补充原生显示/激活。
// NativeWindow 在 Win10 的 WebView 刚创建或恢复时可能短暂不可用，不能因此跳过 Show。
func revealWindow(show, focus func(), nativeHandle func() uintptr, activate bool) {
	show()
	if hwnd := nativeHandle(); hwnd != 0 {
		platform.ShowWindow(hwnd)
		if activate {
			platform.ActivateWindow(hwnd)
		}
	}
	focus()
}

// TodoInput 是前端传入的待办表单（时间字段为浏览器侧字符串，经解析后写入 model.Todo）。
type TodoInput struct {
	ID                 int64
	ParentID           int64 `json:"parent_id"`
	Title              string
	Detail             string
	Priority           int
	Done               bool
	DueAt              string `json:"due_at"`
	EndAt              string `json:"end_at"`
	AllDay             bool   `json:"all_day"`
	ItemColor          string
	ListBgColor        string
	Recur              string
	RecurEnd           string
	RecurUntil         string
	RecurTimesLeft     int
	ReminderKind       string
	ReminderOffsetMins int
	ReminderDesktop    bool
	ReminderDialog     bool
	ReminderRules      []ReminderRuleInput `json:"reminder_rules"`
}

// ReminderRuleInput 避免 Wails 在绑定阶段直接把空字符串解析为 time.Time。
type ReminderRuleInput struct {
	ID         int64
	TodoID     int64 `json:"todo_id"`
	Kind       model.ReminderKind
	OffsetMins int `json:"offset_mins"`
	Desktop    bool
	Dialog     bool
	Enabled    bool
	FiredAt    string `json:"fired_at"`
	NextAt     string `json:"next_at"`
}

// AppState 是主界面初始化时一次性拉取的聚合状态：待办、循环模板、设置、文案与浮窗标记。
type AppState struct {
	Todos           []model.Todo
	RecurringTasks  []model.RecurringTask
	Settings        model.Settings
	I18N            loc.Bundle
	DockPinned      bool
	FloatingVisible bool
	DockFolded      bool
	Build           meta.BuildInfo
}

type SettingsViewState struct {
	Settings model.Settings
	I18N     loc.Bundle
	Paths    paths.State
}

// NewApp 打开默认路径下的 SQLite，失败则返回错误；此时尚未启动 Wails Service（未跑提醒循环）。
func NewApp() (*App, error) {
	dbpath, err := paths.DBPath()
	if err != nil {
		return nil, err
	}
	st, err := storage.Open(dbpath)
	if err != nil {
		return nil, err
	}
	return &App{
		store:              st,
		holidayProvider:    calendarx.NewAilccProvider(nil, calendarx.DefaultAilccBaseURL),
		stickyOpen:         make(map[int64]struct{}),
		stickySaves:        make(map[int64]*time.Timer),
		assistWindows:      make(map[string]*windowAssistState),
		confirmSlots:       make(map[int64]*confirmSlot),
		localCalendarCache: make(map[int][]calendarx.Event),
	}, nil
}

// ServiceName 满足 Wails Service 命名约定，前端绑定名由此推断。
func (a *App) ServiceName() string {
	return "App"
}

// LogWebError 由前端 onerror / unhandledrejection 上报，输出到 logx 便于对照后端日志排障。
func (a *App) LogWebError(page, message, stack string) {
	if message == "" && stack == "" {
		return
	}
	logx.L.Warn("web error", "page", page, "msg", message, "stack", stack)
	a.traceLogf("web_error", "page=%q msg=%q stack=%q", page, message, stack)
}

func (a *App) ensureTraceFileLocked() {
	date := time.Now().Format("2006-01-02")
	if a.traceFile != nil && a.traceDate == date {
		return
	}
	if a.traceFile != nil {
		_ = a.traceFile.Close()
		a.traceFile = nil
	}
	logDir, err := paths.LogDir()
	if err != nil {
		return
	}
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(logDir, "window-debug-"+date+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	a.traceFile = f
	a.traceDate = date
}

func (a *App) traceLogf(tag, format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	text := fmt.Sprintf("%s [%s] %s\n", time.Now().Format(time.RFC3339Nano), tag, line)
	a.traceMu.Lock()
	defer a.traceMu.Unlock()
	a.ensureTraceFileLocked()
	if a.traceFile != nil {
		_, _ = a.traceFile.WriteString(text)
	}
	logx.L.Debug("window-trace", "tag", tag, "line", line)
}

func (a *App) applyLogging(set model.Settings) {
	if logDir, err := paths.LogDir(); err == nil {
		logx.ApplyWithLogDir(set.LogLevel, logDir, set.LogRetentionDays)
		cleanupWindowDebugLogs(logDir, set.LogRetentionDays)
		return
	}
	logx.Apply(set.LogLevel)
}

func cleanupWindowDebugLogs(logDir string, retentionDays int) {
	entries, err := os.ReadDir(logDir)
	if err != nil {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -model.NormalizeLogRetentionDays(retentionDays))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == "window-debug.log" {
			if info, err := entry.Info(); err == nil && info.ModTime().Before(cutoff) {
				_ = os.Remove(filepath.Join(logDir, name))
			}
			continue
		}
		if !strings.HasPrefix(name, "window-debug-") || !strings.HasSuffix(name, ".log") {
			continue
		}
		dateText := strings.TrimSuffix(strings.TrimPrefix(name, "window-debug-"), ".log")
		t, err := time.ParseInLocation("2006-01-02", dateText, time.Local)
		if err != nil || !t.Before(cutoff) {
			continue
		}
		_ = os.Remove(filepath.Join(logDir, name))
	}
}

func (a *App) traceWindowOp(op string, fn func()) {
	id := a.traceSeq.Add(1)
	start := time.Now()
	a.traceLogf(op, "id=%d stage=start", id)
	timeout := time.AfterFunc(2*time.Second, func() {
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		a.traceLogf(op, "id=%d stage=timeout elapsed_ms=%d stacks=%q", id, time.Since(start).Milliseconds(), string(buf[:n]))
	})
	defer timeout.Stop()
	defer func() {
		elapsed := time.Since(start).Milliseconds()
		if r := recover(); r != nil {
			a.traceLogf(op, "id=%d stage=panic elapsed_ms=%d panic=%v stack=%q", id, elapsed, r, string(debug.Stack()))
			panic(r)
		}
		a.traceLogf(op, "id=%d stage=end elapsed_ms=%d", id, elapsed)
	}()
	fn()
}

// ServiceStartup 在 Wails 启动服务时调用：加载设置、初始化 i18n、按配置启用日志并开始提醒循环 goroutine。
func (a *App) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	settingsCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	set, err := a.store.Settings(settingsCtx)
	cancel()
	if err != nil {
		logx.L.Error("load settings failed", "err", err)
		set = model.DefaultSettings()
	}
	a.applyLogging(set)
	if exe, err := os.Executable(); err == nil {
		if err := platform.SetAutostart(set.Autostart, exe, autostartArg); err != nil {
			logx.L.Warn("sync autostart failed", "err", err)
		}
	}
	if dataDir, err := paths.DataDir(); err == nil {
		_, _ = paths.LocaleDir()
		loc.Init(dataDir, string(set.UILanguage))
	} else {
		loc.SetLanguage(string(set.UILanguage))
	}
	runCtx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.loop = reminder.NewLoop(wailsNotifier{app: a}, a.store, reminder.PolicyFromSettings(set))
	a.floatingClickThrough = set.ClickThrough
	a.configureWindowAssist(set)
	a.configureDockHit(set)
	a.mu.Lock()
	a.dockFolded = set.OverlayFolded
	a.mu.Unlock()
	a.startDockGeometryFlushLoop()
	go a.loop.Run(runCtx)
	go a.runRecurringTasks(runCtx)
	go a.runHolidayTasks(runCtx)
	go a.runWindowAssistHoverLoop(runCtx)
	return nil
}

// ServiceShutdown 取消提醒循环上下文并关闭数据库连接。
func (a *App) ServiceShutdown() error {
	a.traceLogf("ServiceShutdown", "stage=start")
	a.edgeTooltipMu.Lock()
	if a.edgeTooltipTimer != nil {
		a.edgeTooltipTimer.Stop()
		a.edgeTooltipTimer = nil
	}
	a.edgeTooltipMu.Unlock()
	a.flushTodoStickyWindows()
	a.stopWindowAssistTimers()
	if a.dockGeomFlushCancel != nil {
		a.dockGeomFlushCancel()
	}
	a.mu.Lock()
	floatingVisible := a.floatingVisible
	a.mu.Unlock()
	if floatingVisible {
		a.saveTaskDockGeometry()
	} else {
		a.persistTaskDockOpen(false)
	}
	if a.cancel != nil {
		a.cancel()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
	a.traceMu.Lock()
	if a.traceFile != nil {
		_ = a.traceFile.Close()
		a.traceFile = nil
	}
	a.traceMu.Unlock()
	return nil
}

// State 读取当前数据库中的设置与全部待办，并按设置刷新 locale 快照；DockPinned 反映浮窗有效置顶状态。
func (a *App) State() (AppState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		return AppState{}, err
	}
	todos, err := a.store.ListTodos(ctx)
	if err != nil {
		return AppState{}, err
	}
	recurringTasks, err := a.store.ListRecurringTasks(ctx)
	if err != nil {
		return AppState{}, err
	}
	a.mu.Lock()
	pinned := a.effectiveDockTopLocked(set)
	visible := a.floatingVisible
	folded := a.dockFolded
	a.mu.Unlock()
	return AppState{Todos: todos, RecurringTasks: recurringTasks, Settings: set, I18N: loc.BundleFor(string(set.UILanguage)), DockPinned: pinned, FloatingVisible: visible, DockFolded: folded, Build: meta.CurrentBuild()}, nil
}

// LocaleBundle 返回内存中的当前语言包，避免轻量子窗口为文案读取全部待办。
func (a *App) LocaleBundle() loc.Bundle {
	return loc.BundleFor(loc.Active())
}

// SettingsViewState 仅加载设置页需要的数据，不扫描待办与循环任务表。
func (a *App) SettingsViewState() (SettingsViewState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		return SettingsViewState{}, err
	}
	pathState, pathErr := paths.CurrentState()
	if pathErr != nil {
		return SettingsViewState{}, pathErr
	}
	return SettingsViewState{Settings: set, I18N: loc.BundleFor(string(set.UILanguage)), Paths: pathState}, nil
}

// SaveSettings 校验并归一化设置后写入数据库；同步更新自动启动、日志级别、提醒策略与任务浮窗 Win32 属性。
func (a *App) SaveSettings(in model.Settings) (model.Settings, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	prev, prevErr := a.store.Settings(ctx)
	if in.LogLevel == "" {
		in.LogLevel = model.LogLevelInfo
	}
	in.ThemeSeason = model.NormalizeThemeSeason(string(in.ThemeSeason))
	in.ThemeVariant = model.NormalizeThemeVariant(string(in.ThemeVariant))
	in.UILanguage = model.NormalizeUILang(string(in.UILanguage))
	in.UIScale = model.NormalizeUIScale(in.UIScale)
	in.UIFontSize = model.NormalizeUIFontSize(in.UIFontSize)
	in.WindowMode = model.NormalizeWindowMode(string(in.WindowMode))
	in.OverlayBackdropMode = model.NormalizeOverlayBackdropMode(string(in.OverlayBackdropMode))
	in.CloseAction = model.NormalizeCloseAction(string(in.CloseAction))
	in.LogRetentionDays = model.NormalizeLogRetentionDays(in.LogRetentionDays)
	if in.OverlayAlpha == 0 {
		in.OverlayAlpha = model.DefaultSettings().OverlayAlpha
	}
	if in.OverlayTextAlpha == 0 {
		in.OverlayTextAlpha = model.DefaultSettings().OverlayTextAlpha
	}
	if in.OverlayButtonBgAlpha == 0 {
		in.OverlayButtonBgAlpha = model.DefaultSettings().OverlayButtonBgAlpha
	}
	if in.OverlayBlurStrength == 0 {
		in.OverlayBlurStrength = model.DefaultSettings().OverlayBlurStrength
	}
	in.OverlayAlpha = model.NormalizeOverlayAlpha(in.OverlayAlpha)
	in.OverlayTextAlpha = model.NormalizeOverlayTextAlpha(in.OverlayTextAlpha)
	in.OverlayButtonBgAlpha = model.NormalizeOverlayButtonBgAlpha(in.OverlayButtonBgAlpha)
	in.OverlayBlurStrength = model.NormalizeOverlayBlurStrength(in.OverlayBlurStrength)
	in.OverlayListLimit = model.NormalizeOverlayListLimit(in.OverlayListLimit)
	if err := a.store.SaveSettings(ctx, in); err != nil {
		return model.Settings{}, err
	}
	if exe, err := os.Executable(); err == nil {
		if err := platform.SetAutostart(in.Autostart, exe, autostartArg); err != nil {
			logx.L.Warn("set autostart failed", "err", err)
		}
	}
	if a.loop != nil {
		a.loop.SetPolicy(reminder.PolicyFromSettings(in))
		a.loop.ResetSeen()
	}
	out, err := a.store.Settings(ctx)
	if err != nil {
		return model.Settings{}, err
	}
	a.applyLogging(out)
	a.configureWindowAssist(out)
	if dataDir, err := paths.DataDir(); err == nil {
		_, _ = paths.LocaleDir()
		loc.Init(dataDir, string(out.UILanguage))
	} else {
		loc.SetLanguage(string(out.UILanguage))
	}
	a.mu.Lock()
	a.floatingClickThrough = out.ClickThrough
	if prevErr != nil || prev.WindowMode != out.WindowMode {
		a.dockPinnedOverride = nil
	}
	a.mu.Unlock()
	a.configureDockHit(out)
	if win, ok := application.Get().Window.GetByName("taskdock"); ok {
		a.applyTaskDockWindowOptions(win, out)
		win.ExecJS("window.dispatchEvent(new Event('shirashi-settings-change'))")
	}
	if win, ok := application.Get().Window.GetByName("main"); ok {
		win.ExecJS("window.dispatchEvent(new Event('shirashi-settings-change'))")
	}
	for _, id := range a.openTodoStickyIDs() {
		if win, ok := application.Get().Window.GetByName(stickyWindowName(id)); ok {
			win.ExecJS("window.dispatchEvent(new Event('shirashi-settings-change'))")
		}
	}
	a.notifyTrayMenuUI()
	return out, nil
}

// OpenLogDirectory 确保日志目录存在，并交给系统文件管理器打开。
func (a *App) OpenLogDirectory() error {
	logDir, err := paths.LogDir()
	if err != nil {
		return err
	}
	return platform.OpenExplorer(logDir)
}

// OpenDataDirectory 确保当前数据目录存在，并交给系统文件管理器打开。
func (a *App) OpenDataDirectory() error {
	dataDir, err := paths.DataDir()
	if err != nil {
		return err
	}
	return platform.OpenExplorer(dataDir)
}

func (a *App) StoragePathState() (paths.State, error) {
	return paths.CurrentState()
}

func (a *App) ChooseDataDirectory() (paths.State, error) {
	current, err := paths.CurrentState()
	if err != nil {
		return paths.State{}, err
	}
	dialog := application.Get().Dialog.OpenFile().
		SetTitle("选择新的数据存储路径").
		SetDirectory(current.DataDir).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true)
	if win, ok := application.Get().Window.GetByName("settings"); ok {
		dialog.AttachToWindow(win)
	}
	target, err := dialog.PromptForSingleSelection()
	if err != nil {
		return paths.State{}, err
	}
	if strings.TrimSpace(target) == "" {
		return current, nil
	}
	next, err := paths.ScheduleDataDir(target)
	if err != nil {
		return paths.State{}, err
	}
	a.notifyStoragePathUI()
	return next, nil
}

func (a *App) ChooseLogDirectory() (paths.State, error) {
	current, err := paths.CurrentState()
	if err != nil {
		return paths.State{}, err
	}
	dialog := application.Get().Dialog.OpenFile().
		SetTitle("选择日志存储路径").
		SetDirectory(current.LogDir).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true)
	if win, ok := application.Get().Window.GetByName("settings"); ok {
		dialog.AttachToWindow(win)
	}
	target, err := dialog.PromptForSingleSelection()
	if err != nil {
		return paths.State{}, err
	}
	if strings.TrimSpace(target) == "" {
		return current, nil
	}
	next, err := paths.SetLogDir(target)
	if err != nil {
		return paths.State{}, err
	}
	a.traceMu.Lock()
	if a.traceFile != nil {
		_ = a.traceFile.Close()
		a.traceFile = nil
	}
	a.traceDate = ""
	a.traceMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	set, settingsErr := a.store.Settings(ctx)
	cancel()
	if settingsErr == nil {
		a.applyLogging(set)
	}
	a.notifyStoragePathUI()
	return next, nil
}

func (a *App) RestartApp() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	command := exec.Command(executable, restartWaitPrefix+strconv.Itoa(os.Getpid()))
	if err := command.Start(); err != nil {
		return err
	}
	go application.Get().Quit()
	return nil
}

func (a *App) notifyStoragePathUI() {
	app := application.Get()
	if app == nil {
		return
	}
	names := []string{"main", "settings", "editor", "recurring-editor", "taskdock"}
	for _, id := range a.openTodoStickyIDs() {
		names = append(names, stickyWindowName(id))
	}
	for _, name := range names {
		if win, ok := app.Window.GetByName(name); ok {
			win.ExecJS("window.dispatchEvent(new Event('shirashi-storage-path-change'))")
		}
	}
}

// ListTodos 返回全部待办，按未完成优先、优先级与到期时间排序（与存储层一致）。
func (a *App) ListTodos() ([]model.Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return a.store.ListTodos(ctx)
}

// GetTodo 按键读取单条待办。
func (a *App) GetTodo(id int64) (model.Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return a.store.GetTodo(ctx, id)
}

// SaveTodo 根据 ID 决定插入或更新：0 表示新建，否则更新已有记录。
func (a *App) SaveTodo(in TodoInput) (model.Todo, error) {
	td, err := todoFromInput(in)
	if err != nil {
		return model.Todo{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := a.validateTodoParent(ctx, td); err != nil {
		return model.Todo{}, err
	}
	var out model.Todo
	if td.ID == 0 {
		id, err := a.store.InsertTodo(ctx, td)
		if err != nil {
			return model.Todo{}, err
		}
		out, err = a.store.GetTodo(ctx, id)
		if err != nil {
			return model.Todo{}, err
		}
	} else {
		existing, err := a.store.GetTodo(ctx, td.ID)
		if err != nil {
			return model.Todo{}, err
		}
		if td.ParentID == 0 && existing.ParentID != 0 {
			td.ParentID = existing.ParentID
		}
		td.SourceRecurringID = existing.SourceRecurringID
		td.SourceRecurringAt = existing.SourceRecurringAt
		td.SourceHolidayKey = existing.SourceHolidayKey
		td.SourceHolidayDate = existing.SourceHolidayDate
		td.SourceHolidayName = existing.SourceHolidayName
		if err := a.store.UpdateTodo(ctx, td); err != nil {
			return model.Todo{}, err
		}
		out, err = a.store.GetTodo(ctx, td.ID)
		if err != nil {
			return model.Todo{}, err
		}
	}
	a.notifyTodosUI()
	a.wakeReminderLoop()
	return out, nil
}

// SetTodoParent 将待办挂到另一顶层待办下（parentID=0 表示升为顶层）。仅允许一层子任务。
func (a *App) SetTodoParent(id, parentID int64) (model.Todo, error) {
	if id <= 0 {
		return model.Todo{}, errors.New("invalid todo id")
	}
	if parentID < 0 {
		parentID = 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	td, err := a.store.GetTodo(ctx, id)
	if err != nil {
		return model.Todo{}, err
	}
	if td.ParentID == parentID {
		return td, nil
	}
	if parentID != 0 {
		if parentID == id {
			return model.Todo{}, errors.New("invalid parent")
		}
		n, err := a.store.CountChildren(ctx, id)
		if err != nil {
			return model.Todo{}, err
		}
		if n > 0 {
			return model.Todo{}, errors.New("cannot nest a todo that has subtasks")
		}
	}
	td.ParentID = parentID
	if err := a.validateTodoParent(ctx, td); err != nil {
		return model.Todo{}, err
	}
	if err := a.store.UpdateTodo(ctx, td); err != nil {
		return model.Todo{}, err
	}
	out, err := a.store.GetTodo(ctx, id)
	if err != nil {
		return model.Todo{}, err
	}
	a.notifyTodosUI()
	a.wakeReminderLoop()
	return out, nil
}

func (a *App) wakeReminderLoop() {
	if a.loop == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		a.loop.TickNow(ctx)
	}()
}

// ConfirmCompleteTodo 弹出确认子窗口；用户确认后在同一后端流程内标记完成并级联子项。
func (a *App) ConfirmCompleteTodo(id int64) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	td, err := a.store.GetTodo(ctx, id)
	if err != nil {
		return false, err
	}
	if td.Done {
		return true, nil
	}
	openSubs := 0
	if td.ParentID == 0 {
		openSubs, err = a.store.CountUndoneChildren(ctx, id)
		if err != nil {
			return false, err
		}
	}
	ok, err := a.ShowConfirm(completeConfirmParams(td.Title, openSubs))
	if err != nil || !ok {
		return false, err
	}
	_, err = a.ToggleDone(id, true)
	return err == nil, err
}

func completeConfirmParams(title string, openSubs int) ConfirmParams {
	name := strings.TrimSpace(title)
	msg := loc.T("todo.complete_message")
	if name != "" {
		msg = strings.ReplaceAll(loc.T("todo.complete_message_named"), "{name}", name)
	}
	if openSubs > 0 {
		msg += " " + strings.ReplaceAll(loc.T("todo.complete_subs_open"), "{n}", strconv.Itoa(openSubs))
	}
	return ConfirmParams{
		Title:       loc.T("todo.complete_title"),
		Message:     msg,
		OkLabel:     loc.T("todo.complete"),
		CancelLabel: loc.T("settings.cancel"),
	}
}

// ToggleDone 标记完成状态并写回数据库。
func (a *App) ToggleDone(id int64, done bool) (model.Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	td, err := a.store.GetTodo(ctx, id)
	if err != nil {
		return model.Todo{}, err
	}
	td.Done = done
	if err := a.store.UpdateTodo(ctx, td); err != nil {
		return model.Todo{}, err
	}
	if done && td.ParentID == 0 {
		if err := a.store.SetChildrenDone(ctx, id, true); err != nil {
			return model.Todo{}, err
		}
	}
	out, err := a.store.GetTodo(ctx, id)
	if err != nil {
		return model.Todo{}, err
	}
	a.notifyTodosUI()
	return out, nil
}

// DeleteTodo 删除指定 ID 的待办。
func (a *App) DeleteTodo(id int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := a.store.DeleteTodo(ctx, id); err != nil {
		return err
	}
	a.forgetTodoSticky(id)
	a.notifyTodosUI()
	return nil
}

// notifyTodosUI 在待办增删改后通知主窗口与浮窗刷新列表。
func (a *App) notifyTodosUI() {
	app := application.Get()
	if app == nil {
		return
	}
	const js = `window.dispatchEvent(new Event('shirashi-todos-change'))`
	application.InvokeAsync(func() {
		defer logx.RecoverPanic("notifyTodosUI")
		app := application.Get()
		if app == nil {
			return
		}
		if win, ok := app.Window.GetByName("main"); ok {
			win.ExecJS(js)
		}
		if win, ok := app.Window.GetByName("taskdock"); ok {
			win.ExecJS(js)
		}
		for _, id := range a.openTodoStickyIDs() {
			if win, ok := app.Window.GetByName(stickyWindowName(id)); ok {
				win.ExecJS(js)
			}
		}
	})
}

// OpenEditor 在独立子窗口打开编辑器页；id>0 编辑已有，parentID>0 且 id=0 时新建子待办。
func (a *App) OpenEditor(id int64, parentID int64) {
	a.traceWindowOp("OpenEditor", func() {
		invokeWindowAsync("OpenEditor", func() {
			a.traceWindowOp("OpenEditorDirect", func() {
				a.traceLogf("OpenEditor", "stage=direct entered id=%d parent=%d", id, parentID)
				url := "/editor.html"
				if id > 0 {
					url += "?id=" + strconv.FormatInt(id, 10)
				} else if parentID > 0 {
					url += "?parent=" + strconv.FormatInt(parentID, 10)
				}
				openSingletonWindow("editor", loc.T("editor.window_title"), url, 560, 620)
				a.traceLogf("OpenEditor", "stage=direct done id=%d", id)
			})
		})
	})
}

// OpenSettings 打开设置子窗口（单例：同名窗口复用）。
func (a *App) OpenSettings() {
	a.traceWindowOp("OpenSettings", func() {
		invokeWindowAsync("OpenSettings", func() {
			a.traceWindowOp("OpenSettingsDirect", func() {
				a.traceLogf("OpenSettings", "stage=direct entered")
				openSingletonWindow("settings", loc.T("settings.title"), "/settings.html", 520, 520)
				a.traceLogf("OpenSettings", "stage=direct done")
			})
		})
	})
}

// HideAuxWindow 隐藏可复用子窗口，避免每次新建表单都重新创建 WebView。
func (a *App) HideAuxWindow(name string) {
	switch name {
	case "editor", "recurring-editor", "settings", "image-preview":
		invokeWindowAsync("HideAuxWindow", func() {
			if win, ok := application.Get().Window.GetByName(name); ok {
				if name == "image-preview" && win.IsFullscreen() {
					win.UnFullscreen()
				}
				win.Hide()
			}
		})
	}
}

// OpenTaskDock 异步打开「任务浮窗」：避免从 WebView 线程直接调用会与消息泵互锁的 API。
func (a *App) OpenTaskDock() {
	a.traceWindowOp("OpenTaskDock", func() {
		invokeWindowAsync("OpenTaskDock", func() {
			a.traceWindowOp("OpenTaskDockInvoke", func() {
				a.traceLogf("OpenTaskDock", "stage=invoke entered")
				a.openTaskDockSync()
				a.traceLogf("OpenTaskDock", "stage=invoke done")
			})
		})
	})
}

// RestoreFloatingIfNeeded 按上次退出时记住的浮窗开启状态恢复任务浮窗。
func (a *App) RestoreFloatingIfNeeded() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil || !set.OverlayOpen {
		return
	}
	a.OpenTaskDock()
}

// openTaskDockSync 同步路径：若窗口已存在则显示并恢复几何；否则创建、挂接 resize/move 事件并落盘位置。
func (a *App) openTaskDockSync() {
	a.dockMu.Lock()
	defer a.dockMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		set = model.DefaultSettings()
	}
	if win, ok := application.Get().Window.GetByName("taskdock"); ok {
		a.mu.Lock()
		a.floatingVisible = true
		a.floatingClickThrough = set.ClickThrough
		a.mu.Unlock()
		a.configureDockHit(set)
		a.restoreTaskDockGeometry(win, set)
		a.applyTaskDockWindowOptions(win, set)
		win.Show()
		a.registerWindowAssist("taskdock", win)
		a.RefreshWindowHitArea("taskdock")
		a.notifyTrayMenuUI()
		return
	}
	a.mu.Lock()
	a.floatingVisible = true
	a.floatingClickThrough = set.ClickThrough
	a.mu.Unlock()
	a.configureDockHit(set)
	win := openSingletonWindow("taskdock", loc.T("dock.window_title"), "/dock.html", 360, 520)
	if win != nil {
		a.restoreTaskDockGeometry(win, set)
		a.applyTaskDockWindowOptions(win, set)
		win.SetMinSize(288, dockMinExpandedHeightPx)
		a.mu.Lock()
		hooked := a.dockResizeHooked
		if !hooked {
			a.dockResizeHooked = true
		}
		a.mu.Unlock()
		if !hooked {
			win.OnWindowEvent(events.Common.WindowDidResize, func(_ *application.WindowEvent) {
				a.handleWindowAssistMove("taskdock")
				a.markTaskDockGeometryDirty()
				invokeWindowAsync("TaskDockRegionSync", a.syncTaskDockTransparentRegion)
			})
		}
		a.mu.Lock()
		geomHooked := a.dockGeomHooked
		if !geomHooked {
			a.dockGeomHooked = true
		}
		a.mu.Unlock()
		if !geomHooked {
			win.OnWindowEvent(events.Common.WindowDidMove, func(_ *application.WindowEvent) {
				a.handleWindowAssistMove("taskdock")
				a.markTaskDockGeometryDirty()
			})
		}
		win.Show()
		a.registerWindowAssist("taskdock", win)
		a.RefreshWindowHitArea("taskdock")
		a.notifyTrayMenuUI()
	}
}

// CloseTaskDock 异步关闭浮窗并持久化几何信息。
func (a *App) CloseTaskDock() {
	invokeWindowAsync("CloseTaskDock", func() {
		a.traceLogf("CloseTaskDock", "stage=invoke entered")
		a.closeTaskDockSync()
		a.traceLogf("CloseTaskDock", "stage=invoke done")
	})
}

// closeTaskDockSync 卸载命中子类、关闭窗口并清空浮窗可见状态。
func (a *App) closeTaskDockSync() {
	a.traceWindowOp("closeTaskDockSync", func() {
		a.dockMu.Lock()
		defer a.dockMu.Unlock()
		a.saveTaskDockGeometry()
		win, ok := application.Get().Window.GetByName("taskdock")
		if ok {
			if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
				a.stopDockPassthroughLoop(hwnd)
			}
			a.mu.Lock()
			un := a.dockUninstall
			a.dockUninstall = nil
			a.mu.Unlock()
			if un != nil {
				un()
			}
			win.Close()
		}
		a.removeWindowAssist("taskdock")
		a.mu.Lock()
		a.floatingVisible = false
		a.mu.Unlock()
		a.persistTaskDockOpen(false)
		a.notifyTrayMenuUI()
	})
}

// restoreTaskDockGeometry 若设置里记载了合法外框像素，则在显示前恢复到屏幕上的位置与大小。
func (a *App) restoreTaskDockGeometry(win application.Window, set model.Settings) {
	if !set.OverlayHasGeom || set.OverlayW < 240 {
		return
	}
	expandedH := set.OverlayH
	if expandedH < dockMinExpandedHeightPx {
		expandedH = 360
	}
	win.SetBounds(application.Rect{
		X:      set.OverlayX,
		Y:      set.OverlayY,
		Width:  set.OverlayW,
		Height: expandedH,
	})
	a.mu.Lock()
	a.dockExpandedHeight = expandedH
	a.dockFolded = false
	a.mu.Unlock()
	if set.OverlayFolded {
		a.SetTaskDockFolded(true)
	}
}

// saveTaskDockGeometry 将当前浮窗位置和宽高写回 settings（折叠态时尽量保留记忆中的展开高度）。
func (a *App) saveTaskDockGeometry() {
	win, ok := application.Get().Window.GetByName("taskdock")
	if !ok {
		return
	}
	b := a.assistedWindowBounds("taskdock", win.Bounds())
	if b.Width < 120 || b.Height < 30 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		return
	}
	a.mu.Lock()
	folded := a.dockFolded
	expandedHeight := a.dockExpandedHeight
	a.mu.Unlock()
	set.OverlayOpen = true
	set.OverlayHasGeom = true
	set.OverlayFolded = folded
	set.OverlayX = b.X
	set.OverlayY = b.Y
	set.OverlayW = b.Width
	if folded {
		if expandedHeight >= dockMinExpandedHeightPx {
			set.OverlayH = expandedHeight
		} else if set.OverlayH >= dockMinExpandedHeightPx {
			// 保留库中已有的展开高度
		} else {
			set.OverlayH = 360
		}
	} else {
		set.OverlayH = b.Height
	}
	_ = a.store.SaveSettings(ctx, set)
}

func (a *App) persistTaskDockOpen(open bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		return
	}
	set.OverlayOpen = open
	_ = a.store.SaveSettings(ctx, set)
}

// SetTaskDockFolded 切换浮窗折叠带：折叠时只允许窄条高度，展开时恢复原高度约束。
func (a *App) SetTaskDockFolded(folded bool) {
	win, ok := application.Get().Window.GetByName("taskdock")
	if !ok {
		return
	}
	a.revealEdgeWindow("taskdock")
	bounds := win.Bounds()
	if bounds.Width < 288 {
		bounds.Width = 288
	}
	a.mu.Lock()
	a.dockFolded = folded
	clickThrough := a.floatingClickThrough
	a.dockHit.AllowEdgeResize.Store(!folded && !clickThrough)
	a.dockHit.AllowHeightResize.Store(!folded && !clickThrough)
	a.dockHit.Folded.Store(folded)
	if !folded && a.dockExpandedHeight < dockMinExpandedHeightPx {
		a.dockExpandedHeight = 360
	}
	if folded {
		if bounds.Height >= dockMinExpandedHeightPx {
			a.dockExpandedHeight = bounds.Height
		}
		bounds.Height = dockFoldedStripPx
	} else {
		bounds.Height = a.dockExpandedHeight
	}
	a.mu.Unlock()
	a.applyTaskDockResizeConstraints(win, folded, clickThrough)
	win.SetBounds(bounds)
	a.refreshTaskDockChrome(win)
	if folded {
		a.forceTaskDockFoldedOuterHeight(win)
	}
	a.markTaskDockGeometryDirty()
}

func (a *App) forceTaskDockFoldedOuterHeight(win application.Window) {
	hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow()))
	if hwnd == 0 {
		return
	}
	r, ok := platform.GetDockWindowOuterRect(hwnd)
	if !ok {
		return
	}
	r.Bottom = r.Top + int32(dockFoldedStripPx)
	platform.ApplyDockWindowOuterRect(hwnd, r)
	platform.ClearWindowRegion(hwnd)
}

func (a *App) refreshTaskDockChrome(win application.Window) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		set = model.DefaultSettings()
	}
	a.configureDockHit(set)
	a.applyTaskDockWindowOptions(win, set)
	a.installDockSubclass(win)
}

// ToggleFloatingMode 显示/隐藏任务浮窗；阻塞等待 goroutine 内窗口操作结束并返回折叠后的可见性。
func (a *App) ToggleFloatingMode() bool {
	done := make(chan bool, 1)
	go func() {
		result := false
		defer func() {
			if r := recover(); r != nil {
				logx.L.Error("panic recovered", "label", "ToggleFloatingMode", "recover", r, "stack", string(debug.Stack()))
			}
			done <- result
		}()
		a.mu.Lock()
		visible := a.floatingVisible
		a.mu.Unlock()
		if visible {
			a.closeTaskDockSync()
			result = false
			return
		}
		a.openTaskDockSync()
		result = true
	}()
	select {
	case v := <-done:
		return v
	case <-time.After(4 * time.Second):
		logx.L.Warn("toggle floating mode timeout")
		a.mu.Lock()
		v := a.floatingVisible
		a.mu.Unlock()
		return v
	}
}

// SetFloatingClickThrough 设置点击穿透并重算 Win32 透传与子类；返回值与参数一致便于链式前端绑定。
func (a *App) SetFloatingClickThrough(enabled bool) bool {
	a.traceLogf("SetFloatingClickThrough", "enabled=%v", enabled)
	done := make(chan bool, 1)
	go func() {
		result := enabled
		defer func() {
			if r := recover(); r != nil {
				logx.L.Error("panic recovered", "label", "SetFloatingClickThrough", "recover", r, "stack", string(debug.Stack()))
			}
			done <- result
		}()
		result = a.setFloatingClickThroughSync(enabled)
	}()
	select {
	case v := <-done:
		return v
	case <-time.After(4 * time.Second):
		logx.L.Warn("set floating click through timeout", "enabled", enabled)
		a.mu.Lock()
		v := a.floatingClickThrough
		a.mu.Unlock()
		return v
	}
}

// setFloatingClickThroughSync 在同一条逻辑路径内更新内存态、SQLite、窗口标志与周期性鼠标命中检测。
func (a *App) setFloatingClickThroughSync(enabled bool) bool {
	a.traceWindowOp("setFloatingClickThroughSync", func() {
		a.dockMu.Lock()
		defer a.dockMu.Unlock()
		if enabled {
			a.revealEdgeWindow("taskdock")
		}
		a.mu.Lock()
		a.floatingClickThrough = enabled
		a.mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if set, err := a.store.Settings(ctx); err == nil {
			set.ClickThrough = enabled
			_ = a.store.SaveSettings(ctx, set)
			a.configureDockHit(set)
		} else {
			a.dockHit.ContentThrough.Store(enabled)
		}
		if win, ok := application.Get().Window.GetByName("taskdock"); ok {
			a.mu.Lock()
			folded := a.dockFolded
			a.mu.Unlock()
			a.applyTaskDockResizeConstraints(win, folded, enabled)
			win.SetIgnoreMouseEvents(false)
			if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
				if enabled {
					a.startDockPassthroughLoop(win, hwnd)
				} else {
					a.stopDockPassthroughLoop(hwnd)
				}
			}
			a.installDockSubclass(win)
			if enabled {
				win.ExecJS("window.shirashiDockToast && window.shirashiDockToast(" + strconv.Quote(loc.T("dock.hint.through_on")) + ")")
			} else {
				win.ExecJS("window.shirashiDockToast && window.shirashiDockToast(" + strconv.Quote(loc.T("dock.hint.through_off")) + ")")
			}
		}
		a.notifyTrayMenuUI()
	})
	return enabled
}

func (a *App) startDockGeometryFlushLoop() {
	if a.dockGeomFlushCancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.dockGeomFlushCancel = cancel
	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if !a.dockGeomDirty.Swap(false) {
					continue
				}
				a.saveTaskDockGeometry()
			}
		}
	}()
}

func (a *App) markTaskDockGeometryDirty() {
	a.dockGeomDirty.Store(true)
}

func (a *App) syncTaskDockTransparentRegion() {
	win, ok := application.Get().Window.GetByName("taskdock")
	if !ok {
		return
	}
	hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow()))
	if hwnd == 0 {
		return
	}
	platform.ClearWindowRegion(hwnd)
}

// ToggleFloatingClickThrough 切换当前穿透状态（内存与设置）。
func (a *App) ToggleFloatingClickThrough() bool {
	a.mu.Lock()
	next := !a.floatingClickThrough
	a.mu.Unlock()
	return a.SetFloatingClickThrough(next)
}

// ToggleTaskDockPinned 在会话内切换「置顶」覆盖（不写库），用于托盘/浮窗头部的快速置顶。
func (a *App) ToggleTaskDockPinned() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		set = model.DefaultSettings()
	}
	a.mu.Lock()
	current := a.effectiveDockTopLocked(set)
	next := !current
	a.dockPinnedOverride = &next
	a.mu.Unlock()
	if win, ok := application.Get().Window.GetByName("taskdock"); ok {
		a.applyTaskDockWindowOptions(win, set)
	}
	return next
}

// OpenMain 显示并前置主窗口（从托盘二次启动时也走此路径）。
func (a *App) OpenMain() {
	a.traceWindowOp("OpenMain", func() {
		invokeWindowAsync("OpenMain", func() {
			a.traceWindowOp("OpenMainInvoke", func() {
				a.traceLogf("OpenMain", "stage=invoke entered")
				if win, ok := application.Get().Window.GetByName("main"); ok {
					revealWindow(func() {
						win.SetIgnoreMouseEvents(false)
						win.Show()
					}, win.Focus, func() uintptr { return windowNativeRootHandle(win) }, true)
				}
				a.traceLogf("OpenMain", "stage=invoke done")
			})
		})
	})
}

// OpenMainTodo 前置主窗口，并通知前端滚动高亮指定待办。
func (a *App) OpenMainTodo(id int64) {
	a.traceWindowOp("OpenMainTodo", func() {
		invokeWindowAsync("OpenMainTodo", func() {
			a.traceWindowOp("OpenMainTodoInvoke", func() {
				a.traceLogf("OpenMainTodo", "stage=invoke entered id=%d", id)
				if win, ok := application.Get().Window.GetByName("main"); ok {
					revealWindow(func() {
						win.SetIgnoreMouseEvents(false)
						win.Show()
					}, win.Focus, func() uintptr { return windowNativeRootHandle(win) }, true)
					if id > 0 {
						win.ExecJS(fmt.Sprintf(`window.dispatchEvent(new CustomEvent('shirashi-focus-todo',{detail:{id:%d}}))`, id))
					}
				}
				a.traceLogf("OpenMainTodo", "stage=invoke done id=%d", id)
			})
		})
	})
}

// ActivateWindow 按窗口名前置指定 Webview 窗口（编辑器/设置等）。
func (a *App) ActivateWindow(name string) {
	a.traceWindowOp("ActivateWindow", func() {
		invokeWindowAsync("ActivateWindow", func() {
			a.traceWindowOp("ActivateWindowInvoke", func() {
				a.traceLogf("ActivateWindow", "stage=invoke entered name=%q", name)
				if win, ok := application.Get().Window.GetByName(name); ok {
					revealWindow(func() {
						win.SetIgnoreMouseEvents(false)
						win.Show()
					}, win.Focus, func() uintptr { return windowNativeRootHandle(win) }, true)
				}
				a.traceLogf("ActivateWindow", "stage=invoke done name=%q", name)
			})
		})
	})
}

// MinimiseMain 最小化主窗口。
func (a *App) MinimiseMain() {
	if win, ok := application.Get().Window.GetByName("main"); ok {
		win.Minimise()
	}
}

// ToggleMaximiseMain 切换主窗口最大化；返回当前是否最大化。
func (a *App) ToggleMaximiseMain() bool {
	if win, ok := application.Get().Window.GetByName("main"); ok {
		win.SetIgnoreMouseEvents(false)
		if win.IsMaximised() {
			win.UnMaximise()
			return false
		}
		win.Maximise()
		return true
	}
	return false
}

// IsMainMaximised 返回原生主窗口状态，供前端重绘后恢复圆角与阴影。
func (a *App) IsMainMaximised() bool {
	if win, ok := application.Get().Window.GetByName("main"); ok {
		return win.IsMaximised()
	}
	return false
}

// HideMain 隐藏主窗口并调用 Win32 Hide，短暂延迟后再隐藏一次以避免框架闪回。
func (a *App) HideMain() {
	if win, ok := application.Get().Window.GetByName("main"); ok {
		win.SetIgnoreMouseEvents(false)
		hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow()))
		win.Hide()
		platform.HideWindow(hwnd)
		time.AfterFunc(80*time.Millisecond, func() {
			if next, exists := application.Get().Window.GetByName("main"); exists {
				next.Hide()
				platform.HideWindow(platform.RootWindowHandle(uintptr(next.NativeWindow())))
			}
		})
	}
}

// HandleMainClose 根据设置决定点关闭时是询问、托盘隐藏还是退出；未记住偏好时一律返回 ask。
func (a *App) HandleMainClose() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		return "ask", err
	}
	action := model.NormalizeCloseAction(string(set.CloseAction))
	if !set.CloseRemember {
		action = model.CloseActionAsk
	}
	switch action {
	case model.CloseActionTray:
		a.HideMain()
	case model.CloseActionQuit:
		a.QuitApp()
	default:
		action = model.CloseActionAsk
	}
	return string(action), nil
}

// ApplyMainCloseChoice 持久化用户对关闭行为的本次选择并立即执行托盘或退出。
func (a *App) ApplyMainCloseChoice(nextAction string, remember bool) (model.Settings, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	set, err := a.store.Settings(ctx)
	if err != nil {
		return model.Settings{}, err
	}
	action := model.NormalizeCloseAction(nextAction)
	if action == model.CloseActionAsk {
		action = model.CloseActionTray
	}
	set.CloseAction = model.CloseAction(action)
	set.CloseRemember = remember
	if !remember {
		set.CloseAction = model.CloseActionAsk
	}
	if err := a.store.SaveSettings(ctx, set); err != nil {
		return model.Settings{}, err
	}
	out, err := a.store.Settings(ctx)
	if err != nil {
		return model.Settings{}, err
	}
	if action == model.CloseActionTray {
		a.HideMain()
	} else if action == model.CloseActionQuit {
		a.QuitApp()
	}
	return out, nil
}

// QuitApp 异步退出整个应用进程。
func (a *App) QuitApp() {
	go func() {
		defer logx.RecoverPanic("QuitApp")
		application.Get().Quit()
	}()
}

// RefreshWindowHitArea 在用户缩放/拖拽后刷新 Win32 子类与非客户区命中，使穿透/拖拽条 behave 正确。
func (a *App) RefreshWindowHitArea(name string) {
	if win, ok := application.Get().Window.GetByName(name); ok {
		win.SetIgnoreMouseEvents(false)
		if name == "main" {
			win.SetMinSize(760, 520)
		}
		if name == "taskdock" {
			a.mu.Lock()
			folded := a.dockFolded
			clickThrough := a.floatingClickThrough
			a.mu.Unlock()
			a.applyTaskDockResizeConstraints(win, folded, clickThrough)
		}
		if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
			if name == "taskdock" {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				set, err := a.store.Settings(ctx)
				cancel()
				if err != nil {
					set = model.DefaultSettings()
				}
				a.applyTaskDockWindowOptions(win, set)
			} else {
				platform.SyncFramelessWindowDecorations(hwnd)
			}
		}
		if name == "taskdock" {
			a.installDockSubclass(win)
		} else if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
			platform.InstallClickActivateSubclass(hwnd)
		}
	}
}

// configureDockHit 将设置中的穿透与窗口模式写入 platform.OverlayHitState，供子类钩子判定可点区域。
func (a *App) configureDockHit(set model.Settings) {
	a.dockHit.StripTopPadPx.Store(0)
	a.dockHit.HeaderLeadPx.Store(160)
	a.dockHit.HeaderTrailPx.Store(128)
	if set.OverlayThroughButtonEnabled {
		a.dockHit.ThroughButtonHotWidthPx.Store(40)
	} else {
		a.dockHit.ThroughButtonHotWidthPx.Store(0)
	}
	a.dockHit.ContentThrough.Store(set.ClickThrough)
	a.mu.Lock()
	folded := a.dockFolded
	mode := a.effectiveDockModeLocked(set)
	a.mu.Unlock()
	a.dockHit.Folded.Store(folded)
	stripHeight := int32(dockTitleStripPx)
	if folded {
		stripHeight = dockFoldedStripPx
	}
	a.dockHit.StripHeightPx.Store(stripHeight)
	a.dockHit.AllowEdgeResize.Store(!folded && !set.ClickThrough)
	a.dockHit.AllowHeightResize.Store(!folded && !set.ClickThrough)
	a.dockHit.DesktopNoActivate.Store(mode == model.WindowModeDesktop)
}

func (a *App) applyTaskDockResizeConstraints(win application.Window, folded bool, clickThrough bool) {
	win.DisableSizeConstraints()
	if folded {
		win.SetMinSize(288, dockFoldedStripPx)
		win.SetMaxSize(10000, dockFoldedStripPx)
	} else {
		win.SetMinSize(288, dockMinExpandedHeightPx)
		win.SetMaxSize(10000, 10000)
	}
	win.SetResizable(!folded && !clickThrough)
}

// applyTaskDockWindowOptions 把置顶、透明度、边框与穿透循环应用到浮窗 hwnd。
func (a *App) applyTaskDockWindowOptions(win application.Window, set model.Settings) {
	win.SetIgnoreMouseEvents(false)
	a.mu.Lock()
	top := a.effectiveDockTopLocked(set)
	mode := a.effectiveDockModeLocked(set)
	folded := a.dockFolded
	a.mu.Unlock()
	a.applyTaskDockResizeConstraints(win, folded, set.ClickThrough)
	win.SetAlwaysOnTop(top)
	win.SetBackgroundColour(application.NewRGBA(0, 0, 0, 0))
	if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
		_ = platform.ApplyDockBorderlessTransparent(hwnd, &a.dockHit)
		_ = platform.ApplyOverlayWin32(hwnd, mode, uint8(model.NormalizeOverlayAlpha(set.OverlayAlpha)), set.OverlayBackdropMode)
		platform.ClearWindowRegion(hwnd)
		if set.ClickThrough {
			a.startDockPassthroughLoop(win, hwnd)
		} else {
			a.stopDockPassthroughLoop(hwnd)
		}
	}
	a.installDockSubclass(win)
}

// effectiveDockTopLocked 结合设置里的 WindowMode 与会话字段 dockPinnedOverride（若存在）决定是否置顶。
func (a *App) effectiveDockTopLocked(set model.Settings) bool {
	if a.dockPinnedOverride != nil {
		return *a.dockPinnedOverride
	}
	return set.WindowMode == model.WindowModeTop
}

// effectiveDockModeLocked 会话级「取消置顶」时把 topmost 临时降级为 normal，其它模式保持设置原值。
func (a *App) effectiveDockModeLocked(set model.Settings) model.WindowMode {
	if a.dockPinnedOverride == nil {
		return set.WindowMode
	}
	if *a.dockPinnedOverride {
		return model.WindowModeTop
	}
	if set.WindowMode == model.WindowModeTop {
		return model.WindowModeNormal
	}
	return set.WindowMode
}

// startDockPassthroughLoop 启动 ~60FPS 采样：光标在留白区域时让整个 WebView 忽略鼠标事件（视觉穿透）。
func (a *App) startDockPassthroughLoop(win application.Window, hwnd uintptr) {
	hwnd = platform.RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	a.mu.Lock()
	if a.dockThroughCancel != nil {
		a.dockThroughCancel()
		a.dockThroughCancel = nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.dockThroughCancel = cancel
	a.mu.Unlock()
	go func() {
		ticker := time.NewTicker(16 * time.Millisecond)
		defer ticker.Stop()
		defer win.SetIgnoreMouseEvents(false)
		defer platform.SetDockMouseTransparent(hwnd, false)
		last := false
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				through := platform.DockCursorShouldPass(hwnd, &a.dockHit)
				if through != last {
					win.SetIgnoreMouseEvents(through)
					platform.SetDockMouseTransparent(hwnd, through)
					last = through
				}
			}
		}
	}()
}

// stopDockPassthroughLoop 结束上述循环并还原 hwnd 鼠标透明标志。
func (a *App) stopDockPassthroughLoop(hwnd uintptr) {
	a.mu.Lock()
	if a.dockThroughCancel != nil {
		a.dockThroughCancel()
		a.dockThroughCancel = nil
	}
	a.mu.Unlock()
	platform.SetDockMouseTransparent(hwnd, false)
}

// installDockSubclass 为浮窗注册 Win32 子类用于命中测试与快捷键切换穿透。
func (a *App) installDockSubclass(win application.Window) {
	hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow()))
	if hwnd == 0 {
		return
	}
	a.mu.Lock()
	if a.dockUninstall != nil {
		a.dockUninstall()
	}
	a.dockUninstall = platform.InstallOverlayHitSubclass(hwnd, &a.dockHit, nil, nil)
	a.mu.Unlock()
}

// openSingletonWindow 按窗口名创建或复用子窗口（taskdock 特殊：不重置 URL，仅刷新 Win32 chrome）。
func openSingletonWindow(name, title, url string, width, height int) application.Window {
	app := application.Get()
	win, ok := app.Window.GetByName(name)
	if !ok {
		win = createSingletonWindow(app, name, title, url, width, height)
	} else {
		if name != "taskdock" {
			if singletonWindowURL(name) != url {
				win.SetURL(url)
				rememberSingletonWindowURL(name, url)
			} else if name == "settings" {
				win.ExecJS(`window.dispatchEvent(new Event('shirashi-reload-settings'))`)
			} else if name == "editor" || name == "recurring-editor" {
				win.ExecJS(`window.dispatchEvent(new Event('shirashi-reload-editor'))`)
			}
		}
	}
	hwnd := windowNativeRootHandle(win)
	if name == "taskdock" {
		if hwnd != 0 {
			_ = platform.ApplyDockBorderlessTransparent(hwnd, nil)
			platform.ClearWindowRegion(hwnd)
		}
		return win
	}
	placeOwnedWindow(app, win, placementCenter)
	revealWindow(func() { win.Show() }, win.Focus, func() uintptr { return windowNativeRootHandle(win) }, true)
	applySimulatedWindowFrame(win, true)
	if hwnd = windowNativeRootHandle(win); hwnd != 0 {
		platform.InstallClickActivateSubclass(hwnd)
	}
	return win
}

// prewarmSingletonWindow 只创建隐藏 WebView，不改变窗口可见性。
// Win10 上 WebView2 首次创建成本明显高于复用，预热可让编辑器和设置首次点击直接显示。
func prewarmSingletonWindow(app *application.App, name, title, url string, width, height int) {
	if app == nil {
		return
	}
	if _, ok := app.Window.GetByName(name); ok {
		return
	}
	createSingletonWindow(app, name, title, url, width, height)
}

func createSingletonWindow(app *application.App, name, title, url string, width, height int) application.Window {
	minWidth := width
	minHeight := 420
	if name == "taskdock" {
		minWidth = 288
		minHeight = dockMinExpandedHeightPx
	}
	backgroundType := application.BackgroundTypeTransparent
	backgroundColour := application.NewRGBA(0, 0, 0, 0)
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       name,
		Title:                      title,
		URL:                        url,
		Width:                      width,
		Height:                     height,
		MinWidth:                   minWidth,
		MinHeight:                  minHeight,
		Frameless:                  true,
		AlwaysOnTop:                name == "taskdock",
		BackgroundType:             backgroundType,
		BackgroundColour:           backgroundColour,
		Hidden:                     true,
		MinimiseButtonState:        application.ButtonHidden,
		MaximiseButtonState:        application.ButtonHidden,
		CloseButtonState:           application.ButtonHidden,
		DevToolsEnabled:            false,
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			DisableFramelessWindowDecorations: true,
			NonClientRegionSupport:            true,
			HiddenOnTaskbar:                   name == "taskdock",
			BackdropType:                      application.None,
		},
	})
	rememberSingletonWindowURL(name, url)
	if name != "taskdock" {
		bindSimulatedWindowFrame(win, true)
		platform.InstallClickActivateSubclass(platform.RootWindowHandle(uintptr(win.NativeWindow())))
		win.OnWindowEvent(events.Common.WindowDidResize, func(_ *application.WindowEvent) {
			syncSimulatedWindowDecorations(win)
		})
	} else if hwnd := platform.RootWindowHandle(uintptr(win.NativeWindow())); hwnd != 0 {
		_ = platform.ApplyDockBorderlessTransparent(hwnd, nil)
		platform.ClearWindowRegion(hwnd)
	}
	return win
}

func windowNativeRootHandle(win application.Window) uintptr {
	if win == nil {
		return 0
	}
	return platform.RootWindowHandle(uintptr(win.NativeWindow()))
}

const confirmCascadeCount = 6

// ShowConfirm 为每个请求创建独立确认窗口，多个请求可分别完成或关闭。
func (a *App) ShowConfirm(p ConfirmParams) (bool, error) {
	p.Title = strings.TrimSpace(p.Title)
	p.Message = strings.TrimSpace(p.Message)
	if p.OkLabel == "" {
		p.OkLabel = loc.T("dialog.confirm")
	}
	if p.CancelLabel == "" {
		p.CancelLabel = loc.T("settings.cancel")
	}
	id := a.confirmSeq.Add(1)
	slot := &confirmSlot{id: id, payload: p, ch: make(chan bool, 1)}
	a.registerConfirm(slot)
	invokeWindowAsync("openConfirmWindow", func() {
		if a.confirmIsActive(slot.id) {
			a.openConfirmWindow(slot)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	select {
	case ok := <-slot.ch:
		return ok, nil
	case <-ctx.Done():
		if !a.expireConfirm(id) {
			return <-slot.ch, nil
		}
		a.closeConfirmWindow(id)
		return false, nil
	}
}

func (a *App) registerConfirm(slot *confirmSlot) {
	a.confirmMu.Lock()
	defer a.confirmMu.Unlock()
	if a.confirmSlots == nil {
		a.confirmSlots = make(map[int64]*confirmSlot)
	}
	used := make(map[int]bool, len(a.confirmSlots))
	for _, active := range a.confirmSlots {
		used[active.cascade] = true
	}
	for cascade := 0; cascade < confirmCascadeCount; cascade++ {
		if !used[cascade] {
			slot.cascade = cascade
			break
		}
	}
	a.confirmSlots[slot.id] = slot
}

func (a *App) resolveConfirm(id int64, ok bool) (*confirmSlot, error) {
	a.confirmMu.Lock()
	slot, okFound := a.confirmSlots[id]
	if !okFound {
		a.confirmMu.Unlock()
		return nil, errors.New("confirm not found")
	}
	delete(a.confirmSlots, id)
	a.confirmMu.Unlock()
	slot.ch <- ok
	return slot, nil
}

func (a *App) expireConfirm(id int64) bool {
	a.confirmMu.Lock()
	defer a.confirmMu.Unlock()
	if _, ok := a.confirmSlots[id]; !ok {
		return false
	}
	delete(a.confirmSlots, id)
	return true
}

// GetConfirmPayload 供确认子窗口按 id 拉取待展示内容。
func (a *App) GetConfirmPayload(id int64) (ConfirmParams, error) {
	a.confirmMu.Lock()
	defer a.confirmMu.Unlock()
	slot, ok := a.confirmSlots[id]
	if !ok {
		return ConfirmParams{}, errors.New("confirm not found")
	}
	return slot.payload, nil
}

// FinishConfirm 由确认子窗口回传用户选择并关闭子窗口。
func (a *App) FinishConfirm(id int64, ok bool) error {
	_, err := a.resolveConfirm(id, ok)
	if err != nil {
		return err
	}
	a.closeConfirmWindow(id)
	return nil
}

// ConfirmReady 只在对应请求内容完成渲染后显示窗口，避免空白窗口闪烁。
func (a *App) ConfirmReady(id int64) error {
	if !a.confirmIsActive(id) {
		return errors.New("confirm not found")
	}
	invokeWindowAsync("ConfirmReady", func() {
		if !a.confirmIsActive(id) {
			return
		}
		app := application.Get()
		if win, ok := app.Window.GetByName(confirmWindowName(id)); ok {
			a.placeConfirmWindow(app, win, id)
			win.Show()
			win.Focus()
			if hwnd := windowNativeRootHandle(win); hwnd != 0 {
				applySimulatedWindowFrame(win, false)
				platform.InstallClickActivateSubclass(hwnd)
			}
		}
	})
	return nil
}

func (a *App) confirmIsActive(id int64) bool {
	a.confirmMu.Lock()
	defer a.confirmMu.Unlock()
	_, ok := a.confirmSlots[id]
	return ok
}

func confirmWindowName(id int64) string {
	return "confirm-" + strconv.FormatInt(id, 10)
}

func (a *App) confirmCascade(id int64) int {
	a.confirmMu.Lock()
	defer a.confirmMu.Unlock()
	if slot, ok := a.confirmSlots[id]; ok {
		return slot.cascade
	}
	return 0
}

func (a *App) placeConfirmWindow(app *application.App, win application.Window, id int64) {
	placeOwnedWindow(app, win, placementCenter)
	offset := a.confirmCascade(id) * 18
	if offset == 0 {
		return
	}
	x, y := win.Position()
	win.SetPosition(x+offset, y+offset)
}

func (a *App) closeConfirmWindow(id int64) {
	invokeWindowAsync("closeConfirmWindow", func() {
		if win, ok := application.Get().Window.GetByName(confirmWindowName(id)); ok {
			win.Close()
		}
	})
}

func (a *App) openConfirmWindow(slot *confirmSlot) {
	app := application.Get()
	title := loc.T("dialog.confirm")
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       confirmWindowName(slot.id),
		Title:                      title,
		URL:                        "/confirm.html?id=" + strconv.FormatInt(slot.id, 10),
		Width:                      440,
		Height:                     220,
		MinWidth:                   360,
		MinHeight:                  180,
		MaxWidth:                   520,
		MaxHeight:                  360,
		Frameless:                  true,
		AlwaysOnTop:                true,
		Hidden:                     true,
		BackgroundType:             application.BackgroundTypeTransparent,
		BackgroundColour:           application.NewRGBA(0, 0, 0, 0),
		MinimiseButtonState:        application.ButtonHidden,
		MaximiseButtonState:        application.ButtonHidden,
		CloseButtonState:           application.ButtonHidden,
		DevToolsEnabled:            false,
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
			NonClientRegionSupport:            true,
			BackdropType:                      application.None,
		},
	})
	win.RegisterHook(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		_, _ = a.resolveConfirm(slot.id, false)
	})
	bindSimulatedWindowFrame(win, false)
	platform.InstallClickActivateSubclass(platform.RootWindowHandle(uintptr(win.NativeWindow())))
	a.placeConfirmWindow(app, win, slot.id)
}

// ExportBackup 弹出保存框并将当前 SQLite 内容导出为 JSON。
func (a *App) ExportBackup() (string, error) {
	path, err := application.Get().Dialog.SaveFile().
		SetFilename("shirashi-backup.json").
		AddFilter("JSON backup (*.json)", "*.json").
		PromptForSingleSelection()
	if err != nil || strings.TrimSpace(path) == "" {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	if err := backup.ExportPath(ctx, a.store, path); err != nil {
		return "", err
	}
	return path, nil
}

// ImportBackup 从 JSON 全量替换数据库内容并返回最新聚合状态。
func (a *App) ImportBackup() (AppState, error) {
	path, err := application.Get().Dialog.OpenFile().
		SetTitle(loc.T("backup.import_title")).
		AddFilter("JSON backup (*.json)", "*.json").
		PromptForSingleSelection()
	if err != nil || strings.TrimSpace(path) == "" {
		return AppState{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	set, err := backup.ImportPath(ctx, a.store, path)
	if err != nil {
		return AppState{}, err
	}
	if a.loop != nil {
		a.loop.SetPolicy(reminder.PolicyFromSettings(*set))
		a.loop.ResetSeen()
	}
	a.applyLogging(*set)
	state, err := a.State()
	if err != nil {
		return AppState{}, err
	}
	a.notifyTodosUI()
	return state, nil
}

// validateTodoParent 校验 parent_id：须存在、仅允许挂在顶层待办下，且不可形成环。
func (a *App) validateTodoParent(ctx context.Context, td model.Todo) error {
	if td.ParentID == 0 {
		return nil
	}
	if td.ID != 0 && td.ParentID == td.ID {
		return errors.New("invalid parent")
	}
	parent, err := a.store.GetTodo(ctx, td.ParentID)
	if err != nil {
		return errors.New("parent todo not found")
	}
	if parent.ParentID != 0 {
		return errors.New("subtasks can only attach to a top-level todo")
	}
	if td.ID != 0 {
		cur := parent
		for cur.ParentID != 0 {
			if cur.ParentID == td.ID {
				return errors.New("invalid parent")
			}
			cur, err = a.store.GetTodo(ctx, cur.ParentID)
			if err != nil {
				break
			}
		}
	}
	return nil
}

// todoFromInput 把前端表单转为领域模型并完成校验与时间解析。
func todoFromInput(in TodoInput) (model.Todo, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return model.Todo{}, errors.New("title is required")
	}
	parentID := in.ParentID
	if parentID < 0 {
		parentID = 0
	}
	reminderRules, err := reminderRulesFromInput(in.ReminderRules, true)
	if err != nil {
		return model.Todo{}, err
	}
	td := model.Todo{
		ID:                 in.ID,
		ParentID:           parentID,
		Title:              title,
		Detail:             strings.TrimSpace(in.Detail),
		Priority:           in.Priority,
		Done:               in.Done,
		AllDay:             in.AllDay,
		ItemColor:          strings.TrimSpace(in.ItemColor),
		ListBgColor:        strings.TrimSpace(in.ListBgColor),
		Recur:              model.Recurrence(in.Recur),
		RecurEnd:           model.RecurEndMode(in.RecurEnd),
		RecurTimesLeft:     in.RecurTimesLeft,
		ReminderKind:       model.ReminderKind(in.ReminderKind),
		ReminderOffsetMins: in.ReminderOffsetMins,
		ReminderDesktop:    in.ReminderDesktop,
		ReminderDialog:     in.ReminderDialog,
		ReminderRules:      reminderRules,
	}
	if td.Priority < 0 {
		td.Priority = 0
	}
	if td.Priority > 3 {
		td.Priority = 3
	}
	if td.Recur != "" && !td.Recur.Valid() {
		return model.Todo{}, errors.New("invalid recurrence")
	}
	if td.RecurEnd == "" {
		td.RecurEnd = model.RecurEndNever
	}
	if !td.RecurEnd.Valid() {
		return model.Todo{}, errors.New("invalid recurrence end")
	}
	if td.ReminderKind == "" {
		td.ReminderKind = model.ReminderNone
	}
	if !td.ReminderKind.Valid() {
		return model.Todo{}, errors.New("invalid reminder kind")
	}
	if t, err := parseBrowserDate(in.DueAt); err != nil {
		return model.Todo{}, err
	} else {
		td.DueAt = t
	}
	if t, err := parseBrowserDate(in.EndAt); err != nil {
		return model.Todo{}, err
	} else {
		td.EndAt = t
	}
	if t, err := parseBrowserDate(in.RecurUntil); err != nil {
		return model.Todo{}, err
	} else {
		td.RecurUntil = t
	}
	normalizeAllDayBounds(&td)
	model.SyncReminderRules(&td)
	for _, rule := range td.ReminderRules {
		if !rule.Enabled || rule.Kind == model.ReminderNone {
			continue
		}
		if (rule.Kind == model.ReminderBeforeStart || rule.Kind == model.ReminderAfterStart) && td.DueAt == nil {
			return model.Todo{}, errors.New("start time is required for this reminder")
		}
		if (rule.Kind == model.ReminderBeforeEnd || rule.Kind == model.ReminderAfterEnd) && td.EndAt == nil {
			return model.Todo{}, errors.New("end time is required for this reminder")
		}
	}
	return td, nil
}

func reminderRulesFromInput(inputs []ReminderRuleInput, preserveFired bool) ([]model.ReminderRule, error) {
	rules := make([]model.ReminderRule, 0, len(inputs))
	for _, input := range inputs {
		rule := model.ReminderRule{
			ID: input.ID, TodoID: input.TodoID, Kind: input.Kind, OffsetMins: input.OffsetMins,
			Desktop: input.Desktop, Dialog: input.Dialog, Enabled: input.Enabled,
		}
		if preserveFired && !rule.Enabled && strings.TrimSpace(input.FiredAt) != "" {
			firedAt, err := parseBrowserTime(input.FiredAt)
			if err != nil {
				return nil, err
			}
			rule.FiredAt = firedAt
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func normalizeAllDayBounds(td *model.Todo) {
	if td == nil || !td.AllDay {
		return
	}
	if td.DueAt != nil {
		t := *td.DueAt
		start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
		td.DueAt = &start
	}
	if td.EndAt != nil {
		t := *td.EndAt
		end := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, int(999*time.Millisecond), t.Location())
		td.EndAt = &end
	} else if td.DueAt != nil {
		t := *td.DueAt
		end := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, int(999*time.Millisecond), t.Location())
		td.EndAt = &end
	}
}

// parseBrowserTime 解析日期时间控件常见字符串（本地时区）；空串表示“无时刻”。
func parseBrowserTime(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	layouts := []string{
		"2006-01-02T15:04:05.999",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		time.RFC3339Nano,
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return &t, nil
		}
	}
	return nil, errors.New("invalid time")
}

// parseBrowserDate 先按纯日期再以 parseBrowserTime 解析；用于重复截止日期等字段。
func parseBrowserDate(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return &t, nil
	}
	return parseBrowserTime(s)
}
