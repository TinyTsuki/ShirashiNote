package loc

import "testing"

func TestBuiltinStorageTranslations(t *testing.T) {
	Init(t.TempDir(), "zh")
	if got := T("settings.tab.storage"); got != "数据存储" {
		t.Fatalf("Chinese storage tab = %q", got)
	}
	if got := T("settings.open_data_directory"); got != "打开路径" {
		t.Fatalf("Chinese open data directory = %q", got)
	}

	SetLanguage("en")
	if got := T("settings.tab.storage"); got != "Data storage" {
		t.Fatalf("English storage tab = %q", got)
	}
	if got := T("settings.open_data_directory_failed"); got != "Unable to open the data folder" {
		t.Fatalf("English open data directory error = %q", got)
	}
}
