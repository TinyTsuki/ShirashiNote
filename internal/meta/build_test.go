package meta

import (
	"strings"
	"testing"
)

func TestVersionFileIsEmbedded(t *testing.T) {
	got := strings.TrimSpace(Version)
	if got == "" {
		t.Fatal("embedded Version is empty")
	}
	if got != strings.TrimSpace(versionFile) {
		t.Fatalf("Version = %q, versionFile = %q", got, versionFile)
	}
}

func TestCurrentBuildFormatsReleaseIdentity(t *testing.T) {
	previousVersion, previousDate := Version, BuildDate
	t.Cleanup(func() { Version, BuildDate = previousVersion, previousDate })
	Version, BuildDate = "1.2.3", "20260720"

	got := CurrentBuild()
	if got.DisplayVersion != "1.2.3-20260720" {
		t.Fatalf("display version = %q", got.DisplayVersion)
	}
	if got.WindowTitle != "白芷笺·ShirashiNote 1.2.3-20260720" {
		t.Fatalf("window title = %q", got.WindowTitle)
	}
}
