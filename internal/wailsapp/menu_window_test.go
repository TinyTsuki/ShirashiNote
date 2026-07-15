package wailsapp

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestNormaliseMenuWindowSize(t *testing.T) {
	width, height := normaliseMenuWindowSize(120, 40)
	if width != menuWindowMinWidth || height != menuWindowMinHeight {
		t.Fatalf("small size = (%d, %d), want (%d, %d)", width, height, menuWindowMinWidth, menuWindowMinHeight)
	}
	width, height = normaliseMenuWindowSize(999, 999)
	if width != menuWindowMaxWidth || height != menuWindowMaxHeight {
		t.Fatalf("large size = (%d, %d), want (%d, %d)", width, height, menuWindowMaxWidth, menuWindowMaxHeight)
	}
}

func TestClampMenuBoundsToWorkArea(t *testing.T) {
	work := application.Rect{X: 100, Y: 50, Width: 1600, Height: 860}
	got := clampMenuBounds(application.Rect{X: 1900, Y: 1000, Width: 220, Height: 180}, work)
	want := application.Rect{X: 1480, Y: 730, Width: 220, Height: 180}
	if got != want {
		t.Fatalf("bounds = %#v, want %#v", got, want)
	}
}
