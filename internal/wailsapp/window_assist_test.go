package wailsapp

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vanilla.xin/shirashi/internal/platform"
	"vanilla.xin/shirashi/internal/windowplace"
)

func TestNativeWindowRectsToDIPMapsNegativeScaledScreen(t *testing.T) {
	screens := []*application.Screen{{
		ScaleFactor:    1.5,
		Bounds:         application.Rect{X: -1280, Y: 0, Width: 1280, Height: 720},
		PhysicalBounds: application.Rect{X: -1920, Y: 0, Width: 1920, Height: 1080},
	}}
	got := nativeWindowRectsToDIP([]platform.NativeWindowRect{{Left: -1800, Top: 150, Right: -1200, Bottom: 600}}, screens)
	if len(got) != 1 || got[0] != (windowplace.Rect{X: -1200, Y: 100, Width: 400, Height: 300}) {
		t.Fatalf("converted rects = %+v", got)
	}
}

func TestHideableSnapEdgeRejectsTaskbarAndAdjacentMonitor(t *testing.T) {
	primary := &application.Screen{
		Bounds:   application.Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
		WorkArea: application.Rect{X: 0, Y: 0, Width: 1920, Height: 1040},
	}
	right := &application.Screen{
		Bounds:   application.Rect{X: 1920, Y: 400, Width: 1280, Height: 1024},
		WorkArea: application.Rect{X: 1920, Y: 400, Width: 1280, Height: 984},
	}

	if got := hideableSnapEdge(windowplace.SnapEdgeBottom, windowplace.Rect{X: 500, Y: 780, Width: 320, Height: 260}, primary, []*application.Screen{primary}); got != windowplace.SnapEdgeNone {
		t.Fatalf("bottom taskbar edge should not hide, got %v", got)
	}
	if got := hideableSnapEdge(windowplace.SnapEdgeRight, windowplace.Rect{X: 1600, Y: 500, Width: 320, Height: 260}, primary, []*application.Screen{primary, right}); got != windowplace.SnapEdgeNone {
		t.Fatalf("adjacent monitor edge should not hide, got %v", got)
	}
	if got := hideableSnapEdge(windowplace.SnapEdgeLeft, windowplace.Rect{X: 0, Y: 500, Width: 320, Height: 260}, primary, []*application.Screen{primary, right}); got != windowplace.SnapEdgeLeft {
		t.Fatalf("outer left edge = %v", got)
	}
}

func TestHiddenEdgeBoundsKeepsOnlyPeekStripVisible(t *testing.T) {
	work := windowplace.Rect{X: -1920, Y: -80, Width: 1920, Height: 1040}
	full := application.Rect{X: -1932, Y: 108, Width: 344, Height: 284}
	insets := windowplace.Insets{Left: 12, Top: 12, Right: 12, Bottom: 12}
	tests := []struct {
		name  string
		edge  windowplace.SnapEdge
		check func(windowplace.Rect) bool
	}{
		{"left", windowplace.SnapEdgeLeft, func(surface windowplace.Rect) bool { return surface.X+surface.Width == work.X+edgePeekWidthDIP }},
		{"right", windowplace.SnapEdgeRight, func(surface windowplace.Rect) bool { return surface.X == work.X+work.Width-edgePeekWidthDIP }},
		{"top", windowplace.SnapEdgeTop, func(surface windowplace.Rect) bool { return surface.Y+surface.Height == work.Y+edgePeekWidthDIP }},
		{"bottom", windowplace.SnapEdgeBottom, func(surface windowplace.Rect) bool { return surface.Y == work.Y+work.Height-edgePeekWidthDIP }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hiddenEdgeBounds(full, work, tt.edge, insets)
			if got.Width != full.Width || got.Height != full.Height {
				t.Fatalf("hidden bounds = %+v", got)
			}
			surface := windowplace.InsetRect(rectFromApplication(got), insets)
			if !tt.check(surface) {
				t.Fatalf("visible surface strip = %+v", surface)
			}
		})
	}
}

func TestNormalizeWindowSurfaceInsetsClampsInvalidValues(t *testing.T) {
	got := normalizeWindowSurfaceInsets(windowplace.Insets{Left: -5, Top: 120, Right: 12, Bottom: 8}, application.Rect{Width: 300, Height: 180})
	if got != (windowplace.Insets{Left: 0, Top: 59, Right: 12, Bottom: 8}) {
		t.Fatalf("normalized insets = %+v", got)
	}
}
