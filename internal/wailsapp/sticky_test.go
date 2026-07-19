package wailsapp

import (
	"testing"

	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/windowplace"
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

func TestRestoreTodoStickyPointUsesLargestOverlapForAdjacentScreen(t *testing.T) {
	works := []windowplace.Rect{
		{X: 0, Y: 0, Width: 1920, Height: 1040},
		{X: 1920, Y: 0, Width: 1920, Height: 1040},
	}
	size := windowplace.Size{Width: 344, Height: 284}
	stored := windowplace.Point{X: 1908, Y: 120}

	got := restoreTodoStickyPoint(works, works[0], size, stored)
	if got != stored {
		t.Fatalf("restored point = %+v, want screen B snapped bounds %+v", got, stored)
	}
}

func TestRestoreTodoStickyPointKeepsSimulatedShadowOutsideOwningScreen(t *testing.T) {
	work := windowplace.Rect{X: 1920, Y: 0, Width: 1920, Height: 1040}
	size := windowplace.Size{Width: 344, Height: 284}
	stored := windowplace.Point{X: 1908, Y: 120}

	got := restoreTodoStickyPoint([]windowplace.Rect{work}, work, size, stored)
	if got != stored {
		t.Fatalf("restored point = %+v, want preserved snapped outer bounds %+v", got, stored)
	}
}

func TestRestoreTodoStickyPointClampsMostlyOffscreenWindow(t *testing.T) {
	work := windowplace.Rect{X: 1920, Y: 0, Width: 1920, Height: 1040}
	size := windowplace.Size{Width: 320, Height: 260}
	stored := windowplace.Point{X: 3800, Y: 120}

	got := restoreTodoStickyPoint([]windowplace.Rect{work}, work, size, stored)
	want := windowplace.Point{X: 3520, Y: 120}
	if got != want {
		t.Fatalf("restored point = %+v, want clamped bounds %+v", got, want)
	}
}
