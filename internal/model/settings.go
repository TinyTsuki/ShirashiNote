package model

// WindowMode 控制任务浮窗层级语义（normal/topmost/desktop），不影响主窗口。
type WindowMode string

const (
	WindowModeNormal  WindowMode = "normal"
	WindowModeTop     WindowMode = "topmost"
	WindowModeDesktop WindowMode = "desktop"
)

type OverlayBackdropMode string

const (
	OverlayBackdropNormal  OverlayBackdropMode = "normal"
	OverlayBackdropBlur    OverlayBackdropMode = "blur"
	OverlayBackdropAcrylic OverlayBackdropMode = "acrylic"
)

// ThemeSeason 内置季节色（auto 按月份换季）
type ThemeSeason string

const (
	ThemeSeasonAuto   ThemeSeason = "auto"
	ThemeSeasonSpring ThemeSeason = "spring"
	ThemeSeasonSummer ThemeSeason = "summer"
	ThemeSeasonAutumn ThemeSeason = "autumn"
	ThemeSeasonWinter ThemeSeason = "winter"
)

// ThemeVariantPref 浅色 / 深色 / 跟随系统
type ThemeVariantPref string

const (
	ThemeVariantAuto  ThemeVariantPref = "auto"
	ThemeVariantLight ThemeVariantPref = "light"
	ThemeVariantDark  ThemeVariantPref = "dark"
)

// UILang 界面语言
type UILang string

const (
	UILangAuto UILang = "auto"
	UILangZh   UILang = "zh"
	UILangEn   UILang = "en"
)

type CloseAction string

const (
	CloseActionAsk  CloseAction = "ask"
	CloseActionTray CloseAction = "tray"
	CloseActionQuit CloseAction = "quit"
)

// EdgeRevealMode 控制贴边隐藏后通过胶囊呼出窗口的方式。
type EdgeRevealMode string

const (
	EdgeRevealClick EdgeRevealMode = "click"
	EdgeRevealHover EdgeRevealMode = "hover"
)

type Settings struct {
	// ThemePrimaryHex：自定义主色；若使用内置季节主题则可为空，由 themepack 解析
	ThemePrimaryHex string
	ThemeSeason     ThemeSeason      `json:"theme_season,omitempty"`
	ThemeVariant    ThemeVariantPref `json:"theme_variant,omitempty"`
	ThemeUserPreset string           `json:"theme_user_preset,omitempty"` // 引用 user_presets.json 中的 id
	// ThemePackID：非空时优先使用 themes/packs/<id>.json 全套配色
	ThemePackID    string `json:"theme_pack_id,omitempty"`
	UILanguage     UILang `json:"ui_language,omitempty"`
	UIScale        int    `json:"ui_scale,omitempty"`
	UIFontSize     int    `json:"ui_font_size,omitempty"`
	ShowDailyQuote bool   `json:"show_daily_quote"`
	// WindowMode、ClickThrough：仅作用于「任务列表浮窗」，不作用主窗口
	WindowMode   WindowMode
	ClickThrough bool
	// OverlayAlpha：浮窗不透明度 1–100，数值越大越不透明
	OverlayAlpha int `json:"overlay_alpha,omitempty"`
	// OverlayTextAlpha：浮窗文字不透明度 1–100，数值越大越不透明
	OverlayTextAlpha     int                 `json:"overlay_text_alpha,omitempty"`
	OverlayBackdropMode  OverlayBackdropMode `json:"overlay_backdrop_mode,omitempty"`
	OverlayButtonBgAlpha int                 `json:"overlay_button_bg_alpha,omitempty"`
	OverlayBlurStrength  int                 `json:"overlay_blur_strength,omitempty"`
	// OverlayListLimit：0=浮窗列出全部未完成待办；1–500=最多展示条数（仍按优先级与时间排序后截取）
	OverlayListLimit int `json:"overlay_list_limit,omitempty"`
	// OverlayShowDetail：浮窗列表是否显示第二行描述（否时仅标题、更矮、标题略大）
	OverlayShowDetail bool `json:"overlay_show_detail"`
	// OverlayThroughButtonEnabled：是否在浮窗标题栏显示穿透切换按钮；关闭时仅可从托盘切换
	OverlayThroughButtonEnabled bool `json:"overlay_through_button_enabled"`
	// WindowSnapEnabled：便签与任务浮窗是否吸附屏幕、中心线及其他可见窗口。
	WindowSnapEnabled         bool           `json:"window_snap_enabled"`
	DockEdgeAutoHideEnabled   bool           `json:"dock_edge_auto_hide_enabled"`
	StickyEdgeAutoHideEnabled bool           `json:"sticky_edge_auto_hide_enabled"`
	EdgeRevealMode            EdgeRevealMode `json:"edge_reveal_mode,omitempty"`
	// EdgeAutoHideEnabled 仅用于读取旧备份，保存时会迁移到两个独立开关。
	EdgeAutoHideEnabled bool `json:"edge_auto_hide_enabled,omitempty"`
	// QuietHoursEnabled：若关闭则忽略 QuietStart/QuietEnd，不再用“留空”表示关闭
	QuietHoursEnabled bool `json:"quiet_hours_enabled,omitempty"`
	QuietStart        string
	QuietEnd          string
	NotifyDesktop     bool
	NotifyDialog      bool
	LogLevel          LogLevel    `json:"log_level,omitempty"`
	LogRetentionDays  int         `json:"log_retention_days,omitempty"`
	Autostart         bool        `json:"autostart,omitempty"`
	CloseAction       CloseAction `json:"close_action,omitempty"`
	CloseRemember     bool        `json:"close_remember,omitempty"`
	// OverlayOpen：退出前浮窗是否曾显示；OverlayHasGeom / OverlayX/Y/W/H：外框屏幕像素（恢复位置尺寸）
	OverlayOpen    bool `json:"overlay_open,omitempty"`
	OverlayHasGeom bool `json:"overlay_has_geom,omitempty"`
	OverlayX       int  `json:"overlay_x,omitempty"`
	OverlayY       int  `json:"overlay_y,omitempty"`
	OverlayW       int  `json:"overlay_w,omitempty"`
	OverlayH       int  `json:"overlay_h,omitempty"` // 展开态外框高度；折叠时仍存展开高度
	OverlayFolded  bool `json:"overlay_folded,omitempty"`
}

// DefaultSettings 构造内存中的出厂默认偏好（数据库空白时也以此为模板）。
func DefaultSettings() Settings {
	return Settings{
		ThemePrimaryHex:             "",
		ThemeSeason:                 ThemeSeasonAuto,
		ThemeVariant:                ThemeVariantAuto,
		UILanguage:                  UILangAuto,
		UIScale:                     100,
		UIFontSize:                  13,
		ShowDailyQuote:              true,
		WindowMode:                  WindowModeNormal,
		ClickThrough:                false,
		OverlayAlpha:                86,
		OverlayTextAlpha:            100,
		OverlayBackdropMode:         OverlayBackdropNormal,
		OverlayButtonBgAlpha:        72,
		OverlayBlurStrength:         14,
		OverlayListLimit:            0,
		OverlayShowDetail:           true,
		OverlayThroughButtonEnabled: true,
		WindowSnapEnabled:           true,
		DockEdgeAutoHideEnabled:     false,
		StickyEdgeAutoHideEnabled:   true,
		EdgeRevealMode:              EdgeRevealClick,
		NotifyDesktop:               true,
		NotifyDialog:                false,
		LogLevel:                    LogLevelInfo,
		LogRetentionDays:            14,
		Autostart:                   false,
		CloseAction:                 CloseActionAsk,
		CloseRemember:               false,
	}
}

// NormalizeEdgeRevealMode 将持久化或用户输入限制为 click/hover。
func NormalizeEdgeRevealMode(s string) EdgeRevealMode {
	switch EdgeRevealMode(s) {
	case EdgeRevealHover:
		return EdgeRevealHover
	case EdgeRevealClick:
		return EdgeRevealClick
	default:
		return EdgeRevealClick
	}
}

// NormalizeEdgeAutoHide 将旧版单开关迁移为浮窗与便签两个独立开关。
func NormalizeEdgeAutoHide(settings Settings) Settings {
	if settings.EdgeAutoHideEnabled && !settings.DockEdgeAutoHideEnabled && !settings.StickyEdgeAutoHideEnabled {
		settings.DockEdgeAutoHideEnabled = true
		settings.StickyEdgeAutoHideEnabled = true
	}
	settings.EdgeAutoHideEnabled = false
	return settings
}

func NormalizeUIScale(n int) int {
	if n == 0 {
		return DefaultSettings().UIScale
	}
	if n < 75 {
		return 75
	}
	if n > 160 {
		return 160
	}
	return n
}

func NormalizeUIFontSize(n int) int {
	if n == 0 {
		return DefaultSettings().UIFontSize
	}
	if n < 11 {
		return 11
	}
	if n > 20 {
		return 20
	}
	return n
}

func NormalizeLogRetentionDays(n int) int {
	if n <= 0 {
		return DefaultSettings().LogRetentionDays
	}
	if n > 3650 {
		return 3650
	}
	return n
}

// NormalizeOverlayAlpha clamps the dock opacity to [1,100], converting legacy 0-255 values.
func NormalizeOverlayAlpha(n int) int {
	return normalizeOverlayPercent(n)
}

// NormalizeOverlayTextAlpha clamps the dock text opacity to [1,100], converting legacy 0-255 values.
func NormalizeOverlayTextAlpha(n int) int {
	return normalizeOverlayPercent(n)
}

func NormalizeOverlayButtonBgAlpha(n int) int {
	return normalizeOverlayPercent(n)
}

func NormalizeOverlayBlurStrength(n int) int {
	if n < 4 {
		return 4
	}
	if n > 32 {
		return 32
	}
	return n
}

func normalizeOverlayPercent(n int) int {
	if n > 100 {
		n = (n*100 + 127) / 255
	}
	if n < 1 {
		return 1
	}
	if n > 100 {
		return 100
	}
	return n
}

func NormalizeOverlayBackdropMode(s string) OverlayBackdropMode {
	switch OverlayBackdropMode(s) {
	case OverlayBackdropNormal, OverlayBackdropBlur, OverlayBackdropAcrylic:
		return OverlayBackdropMode(s)
	default:
		return OverlayBackdropNormal
	}
}

// NormalizeWindowMode 过滤未知值为 normal。
func NormalizeWindowMode(s string) WindowMode {
	switch WindowMode(s) {
	case WindowModeNormal, WindowModeTop, WindowModeDesktop:
		return WindowMode(s)
	default:
		return WindowModeNormal
	}
}

// NormalizeOverlayListLimit：0 表示不限制；1–500 为有效上限。
func NormalizeOverlayListLimit(n int) int {
	if n <= 0 {
		return 0
	}
	if n > 500 {
		return 500
	}
	return n
}

// NormalizeThemeSeason 过滤未知季节主题为 auto。
func NormalizeThemeSeason(s string) ThemeSeason {
	switch ThemeSeason(s) {
	case ThemeSeasonSpring, ThemeSeasonSummer, ThemeSeasonAutumn, ThemeSeasonWinter, ThemeSeasonAuto:
		return ThemeSeason(s)
	default:
		return ThemeSeasonAuto
	}
}

// NormalizeThemeVariant 过滤浅色/深色/auto 三元组之外的值。
func NormalizeThemeVariant(s string) ThemeVariantPref {
	switch ThemeVariantPref(s) {
	case ThemeVariantLight, ThemeVariantDark, ThemeVariantAuto:
		return ThemeVariantPref(s)
	default:
		return ThemeVariantAuto
	}
}

// NormalizeUILang 将用户输入规范为 UI 语言标签；含非法符号时退回 auto。
func NormalizeUILang(s string) UILang {
	if s == "" {
		return UILangAuto
	}
	out := ""
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			out += string(r)
		case r >= 'A' && r <= 'Z':
			out += string(r + 32)
		case r >= '0' && r <= '9', r == '-', r == '_':
			out += string(r)
		default:
			return UILangAuto
		}
	}
	if out == "" {
		return UILangAuto
	}
	return UILang(out)
}

// NormalizeCloseAction 将关窗行为限制在 ask/tray/quit 三态。
func NormalizeCloseAction(s string) CloseAction {
	switch CloseAction(s) {
	case CloseActionTray, CloseActionQuit, CloseActionAsk:
		return CloseAction(s)
	default:
		return CloseActionAsk
	}
}
