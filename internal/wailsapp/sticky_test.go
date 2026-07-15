package wailsapp

import (
	"testing"

	"vanilla.xin/shirashi/internal/loc"
)

func TestStickyWindowNameIsStablePerTodo(t *testing.T) {
	if got, want := stickyWindowName(42), "sticky-42"; got != want {
		t.Fatalf("stickyWindowName(42) = %q, want %q", got, want)
	}
}

func TestStickyWindowTitleUsesTodoTitle(t *testing.T) {
	if got, want := stickyWindowTitle("  Write release notes  "), "Write release notes"; got != want {
		t.Fatalf("stickyWindowTitle() = %q, want %q", got, want)
	}
	if got, want := stickyWindowTitle("  "), loc.T("sticky.window_title"); got != want {
		t.Fatalf("stickyWindowTitle(empty) = %q, want %q", got, want)
	}
}
