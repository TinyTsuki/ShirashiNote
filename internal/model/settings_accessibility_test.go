package model

import "testing"

func TestAccessibilitySettingsDefaultsAndNormalization(t *testing.T) {
	defaults := DefaultSettings()
	if defaults.UIScale != 100 || defaults.UIFontSize != 13 || !defaults.ShowDailyQuote {
		t.Fatalf("accessibility defaults = scale %d font %d quote %v", defaults.UIScale, defaults.UIFontSize, defaults.ShowDailyQuote)
	}
	if !defaults.WindowSnapEnabled || defaults.DockEdgeAutoHideEnabled || !defaults.StickyEdgeAutoHideEnabled {
		t.Fatalf("window assist defaults = snap %v dock %v sticky %v", defaults.WindowSnapEnabled, defaults.DockEdgeAutoHideEnabled, defaults.StickyEdgeAutoHideEnabled)
	}
	if defaults.EdgeRevealMode != EdgeRevealClick {
		t.Fatalf("default edge reveal mode = %q, want %q", defaults.EdgeRevealMode, EdgeRevealClick)
	}
	if got := NormalizeEdgeRevealMode("hover"); got != EdgeRevealHover {
		t.Fatalf("NormalizeEdgeRevealMode(hover) = %q, want %q", got, EdgeRevealHover)
	}
	if got := NormalizeEdgeRevealMode("invalid"); got != EdgeRevealClick {
		t.Fatalf("NormalizeEdgeRevealMode(invalid) = %q, want %q", got, EdgeRevealClick)
	}
	legacy := NormalizeEdgeAutoHide(Settings{EdgeAutoHideEnabled: true})
	if !legacy.DockEdgeAutoHideEnabled || !legacy.StickyEdgeAutoHideEnabled || legacy.EdgeAutoHideEnabled {
		t.Fatalf("legacy auto-hide migration = %+v", legacy)
	}
	if defaults.LogLevel != LogLevelInfo {
		t.Fatalf("default log level = %q, want %q", defaults.LogLevel, LogLevelInfo)
	}
	if got := NormalizeLogLevel(""); got != LogLevelInfo {
		t.Fatalf("NormalizeLogLevel(empty) = %q, want %q", got, LogLevelInfo)
	}
	if got := NormalizeUIScale(40); got != 75 {
		t.Fatalf("NormalizeUIScale(40) = %d, want 75", got)
	}
	if got := NormalizeUIScale(180); got != 160 {
		t.Fatalf("NormalizeUIScale(180) = %d, want 160", got)
	}
	if got := NormalizeUIFontSize(4); got != 11 {
		t.Fatalf("NormalizeUIFontSize(4) = %d, want 11", got)
	}
	if got := NormalizeUIFontSize(24); got != 20 {
		t.Fatalf("NormalizeUIFontSize(24) = %d, want 20", got)
	}
}
