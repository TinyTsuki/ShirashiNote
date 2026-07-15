package loc

import "testing"

func TestBuiltinAccessibilityTranslations(t *testing.T) {
	Init(t.TempDir(), "zh")
	if got := T("settings.tab.accessibility"); got != "辅助功能" {
		t.Fatalf("Chinese accessibility tab = %q", got)
	}
	SetLanguage("en")
	if got := T("settings.tab.accessibility"); got != "Accessibility" {
		t.Fatalf("English accessibility tab = %q", got)
	}
}
