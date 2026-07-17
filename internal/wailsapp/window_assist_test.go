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

func TestHideableSnapEdgeRejectsTaskbarButAllowsAdjacentMonitorSeams(t *testing.T) {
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
	if got := hideableSnapEdge(windowplace.SnapEdgeRight, windowplace.Rect{X: 1600, Y: 500, Width: 320, Height: 260}, primary, []*application.Screen{primary, right}); got != windowplace.SnapEdgeRight {
		t.Fatalf("adjacent monitor seam should hide on its owning screen, got %v", got)
	}
	if got := hideableSnapEdge(windowplace.SnapEdgeLeft, windowplace.Rect{X: 0, Y: 500, Width: 320, Height: 260}, primary, []*application.Screen{primary, right}); got != windowplace.SnapEdgeLeft {
		t.Fatalf("outer left edge = %v", got)
	}
}

func TestEdgePeekDragDetachesOnlyTowardScreenInterior(t *testing.T) {
	const threshold = 32
	if !edgePeekDragShouldDetach(windowplace.SnapEdgeLeft, 36, 4, threshold) {
		t.Fatal("left capsule should detach when dragged right into the screen")
	}
	if edgePeekDragShouldDetach(windowplace.SnapEdgeLeft, -60, 4, threshold) {
		t.Fatal("left capsule should stay hidden when dragged outward")
	}
	if !edgePeekDragShouldDetach(windowplace.SnapEdgeTop, 2, 40, threshold) {
		t.Fatal("top capsule should detach when dragged downward")
	}
	if edgePeekDragShouldDetach(windowplace.SnapEdgeRight, 8, 70, threshold) {
		t.Fatal("side capsule should remain hidden during along-edge movement")
	}
}

func TestMoveEdgePeekFullBoundsKeepsCapsuleAlongWorkArea(t *testing.T) {
	full := application.Rect{X: 0, Y: 100, Width: 320, Height: 260}
	work := windowplace.Rect{X: 0, Y: 0, Width: 1920, Height: 1040}
	got := moveEdgePeekFullBounds(full, work, windowplace.SnapEdgeLeft, 0, 900)
	if got.Y != 780 {
		t.Fatalf("bottom-clamped full bounds Y = %d, want 780", got.Y)
	}
	centered := moveEdgePeekFullBounds(full, work, windowplace.SnapEdgeLeft, 0, 290)
	if centered.Y != 390 {
		t.Fatalf("center-snapped full bounds Y = %d, want 390", centered.Y)
	}
}

func TestWindowAssistSnapResultKeepsNativeReleaseEdgeTolerance(t *testing.T) {
	work := windowplace.Rect{X: 0, Y: 0, Width: 1920, Height: 1040}
	tests := []struct {
		name string
		rect windowplace.Rect
		want windowplace.SnapEdge
	}{
		{name: "left", rect: windowplace.Rect{X: 7, Y: 180, Width: 320, Height: 260}, want: windowplace.SnapEdgeLeft},
		{name: "right", rect: windowplace.Rect{X: 1593, Y: 180, Width: 320, Height: 260}, want: windowplace.SnapEdgeRight},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := windowAssistSnapResult(test.rect, work, nil, true, false)
			if got.ScreenEdge != test.want {
				t.Fatalf("screen edge = %v, want %v", got.ScreenEdge, test.want)
			}
		})
	}
}

func TestPhysicalPointToDIPUsesOwningMonitorScale(t *testing.T) {
	screens := []*application.Screen{{
		ScaleFactor:    1.5,
		Bounds:         application.Rect{X: -1280, Y: 0, Width: 1280, Height: 720},
		PhysicalBounds: application.Rect{X: -1920, Y: 0, Width: 1920, Height: 1080},
	}}
	got, ok := physicalPointToDIP(-1440, 300, screens)
	if !ok || got != (application.Point{X: -960, Y: 200}) {
		t.Fatalf("DIP point = %+v, %v", got, ok)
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

func TestActivateWindowAssistStateRevealsAndPreservesOrClearsEdge(t *testing.T) {
	full := application.Rect{X: 12, Y: 80, Width: 320, Height: 260}
	clicked := &windowAssistState{
		hidden:         true,
		edge:           windowplace.SnapEdgeLeft,
		work:           windowplace.Rect{X: 0, Y: 0, Width: 1920, Height: 1040},
		hideGeneration: 4,
	}
	if !activateWindowAssistState(clicked, full, true) {
		t.Fatal("clicking a hidden sticky should report a reveal")
	}
	if clicked.hidden || clicked.edge != windowplace.SnapEdgeLeft || clicked.full != full || clicked.expected != full || !clicked.adjusting || clicked.hideGeneration != 5 {
		t.Fatalf("clicked state = %+v", clicked)
	}

	dropped := &windowAssistState{hidden: true, edge: windowplace.SnapEdgeRight}
	if !activateWindowAssistState(dropped, full, false) {
		t.Fatal("dragging out a hidden sticky should report a reveal")
	}
	if dropped.hidden || dropped.edge != windowplace.SnapEdgeNone || dropped.full != full || dropped.adjusting {
		t.Fatalf("dropped state = %+v", dropped)
	}
}

func TestTransitionEdgePeekFollowerRevealsWithDetachedAnchor(t *testing.T) {
	start := edgePeekFollowerSnapshot{
		full:   application.Rect{X: 320, Y: 100, Width: 320, Height: 260},
		work:   windowplace.Rect{X: 0, Y: 0, Width: 1920, Height: 1040},
		edge:   windowplace.SnapEdgeLeft,
		hidden: true,
		insets: windowplace.Insets{Left: 12, Top: 12, Right: 12, Bottom: 12},
	}
	state := &windowAssistState{hidden: true, edge: start.edge}
	bounds, reveal := transitionEdgePeekFollower(state, start, 50, 30, true)
	want := application.Rect{X: 370, Y: 130, Width: 320, Height: 260}
	if !reveal || state.hidden || state.edge != windowplace.SnapEdgeNone || state.full != want || bounds != want {
		t.Fatalf("detached follower state = %+v, bounds = %+v, reveal = %v", state, bounds, reveal)
	}
}

func TestScreenEdgesNearRectRecognizesLeftAndRightPlacement(t *testing.T) {
	work := windowplace.Rect{X: -1920, Y: 0, Width: 1920, Height: 1040}
	if got := screenEdgesNearRect(windowplace.Rect{X: -1912, Y: 120, Width: 320, Height: 260}, work, 10); got&windowplace.SnapEdgeLeft == 0 {
		t.Fatalf("left edge = %v", got)
	}
	if got := screenEdgesNearRect(windowplace.Rect{X: -328, Y: 120, Width: 320, Height: 260}, work, 10); got&windowplace.SnapEdgeRight == 0 {
		t.Fatalf("right edge = %v", got)
	}
}

func TestNormalizeWindowSurfaceInsetsClampsInvalidValues(t *testing.T) {
	got := normalizeWindowSurfaceInsets(windowplace.Insets{Left: -5, Top: 120, Right: 12, Bottom: 8}, application.Rect{Width: 300, Height: 180})
	if got != (windowplace.Insets{Left: 0, Top: 59, Right: 12, Bottom: 8}) {
		t.Fatalf("normalized insets = %+v", got)
	}
}
