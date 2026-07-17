package loc

import "testing"

func TestBuiltinAccessibilityTranslations(t *testing.T) {
	Init(t.TempDir(), "zh")
	if got := T("settings.tab.accessibility"); got != "显示辅助" {
		t.Fatalf("Chinese accessibility tab = %q", got)
	}
	if got := T("settings.edge_reveal_mode.hover"); got != "悬停胶囊" {
		t.Fatalf("Chinese edge reveal mode = %q", got)
	}
	if got := T("recurring.point.weekday"); got != "星期" {
		t.Fatalf("Chinese recurring point weekday = %q", got)
	}
	SetLanguage("en")
	if got := T("settings.tab.accessibility"); got != "Display aids" {
		t.Fatalf("English accessibility tab = %q", got)
	}
	if got := T("settings.edge_reveal_mode.click"); got != "Click the capsule" {
		t.Fatalf("English edge reveal mode = %q", got)
	}
	if got := T("recurring.task_range"); got != "Task date range" {
		t.Fatalf("English recurring task range = %q", got)
	}
}
