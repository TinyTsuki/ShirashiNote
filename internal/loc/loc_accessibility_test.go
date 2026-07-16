package loc

import "testing"

func TestBuiltinAccessibilityTranslations(t *testing.T) {
	Init(t.TempDir(), "zh")
	if got := T("settings.tab.accessibility"); got != "显示辅助" {
		t.Fatalf("Chinese accessibility tab = %q", got)
	}
	SetLanguage("en")
	if got := T("settings.tab.accessibility"); got != "Display aids" {
		t.Fatalf("English accessibility tab = %q", got)
	}
}
