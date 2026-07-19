package wailsapp

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestClampEdgeTooltipBoundsStaysOnOwningScreen(t *testing.T) {
	work := application.Rect{X: 1920, Y: 120, Width: 1280, Height: 900}
	got := clampEdgeTooltipBounds(3198, 1018, 280, 46, work)
	if got.X < work.X || got.Y < work.Y || got.X+got.Width > work.X+work.Width || got.Y+got.Height > work.Y+work.Height {
		t.Fatalf("tooltip bounds %+v escape work area %+v", got, work)
	}
	if got.X >= 3198 || got.Y >= 1018 {
		t.Fatalf("tooltip should flip before the right and bottom edges: %+v", got)
	}
}
