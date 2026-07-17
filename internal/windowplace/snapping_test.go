package windowplace

import "testing"

func TestSnapMoveUsesScreenEdgesAndCenterLines(t *testing.T) {
	work := Rect{X: -1920, Y: -80, Width: 1920, Height: 1040}

	left := SnapMove(Rect{X: -1912, Y: 120, Width: 320, Height: 260}, work, nil, 12)
	if left.Rect.X != work.X || left.ScreenEdge != SnapEdgeLeft {
		t.Fatalf("left snap = %+v", left)
	}

	centerX := work.X + (work.Width-320)/2
	centerY := work.Y + (work.Height-260)/2
	center := SnapMove(Rect{X: centerX + 7, Y: centerY - 9, Width: 320, Height: 260}, work, nil, 12)
	if center.Rect.X != centerX || center.Rect.Y != centerY || center.ScreenEdge != SnapEdgeNone {
		t.Fatalf("center snap = %+v", center)
	}
}

func TestSnapMoveUsesHorizontalScreenCenterIndependently(t *testing.T) {
	work := Rect{X: 0, Y: 40, Width: 1920, Height: 1040}
	centerX := work.X + (work.Width-320)/2
	current := Rect{X: centerX + 8, Y: 136, Width: 320, Height: 260}

	got := SnapMove(current, work, nil, 12)
	if got.Rect.X != centerX || got.Rect.Y != current.Y || !got.SnappedX || got.SnappedY {
		t.Fatalf("horizontal center snap = %+v", got)
	}
}

func TestSnapMoveUsesVerticalScreenCenterIndependently(t *testing.T) {
	work := Rect{X: -1920, Y: -80, Width: 1920, Height: 1040}
	centerY := work.Y + (work.Height-260)/2
	current := Rect{X: -1660, Y: centerY - 8, Width: 320, Height: 260}

	got := SnapMove(current, work, nil, 12)
	if got.Rect.X != current.X || got.Rect.Y != centerY || got.SnappedX || !got.SnappedY {
		t.Fatalf("vertical center snap = %+v", got)
	}
}

func TestSnapMoveJoinsVisibleWindowEdges(t *testing.T) {
	work := Rect{X: 0, Y: 0, Width: 1920, Height: 1040}
	target := Rect{X: 700, Y: 180, Width: 420, Height: 360}
	current := Rect{X: 1128, Y: 187, Width: 320, Height: 260}

	got := SnapMove(current, work, []Rect{target}, 12)
	if got.Rect.X != 1120 || got.Rect.Y != 180 || got.ScreenEdge != SnapEdgeNone {
		t.Fatalf("window snap = %+v", got)
	}
	if got.TargetX != 0 || got.TargetY != 0 {
		t.Fatalf("window snap target = (%d, %d), want (0, 0)", got.TargetX, got.TargetY)
	}
}

func TestSnapMoveDistinguishesScreenAndWindowTargets(t *testing.T) {
	work := Rect{X: 0, Y: 0, Width: 1920, Height: 1040}
	target := Rect{X: 700, Y: 180, Width: 420, Height: 360}
	got := SnapMove(Rect{X: 1128, Y: 2, Width: 320, Height: 260}, work, []Rect{target}, 12)
	if got.TargetX != 0 || got.TargetY != -1 {
		t.Fatalf("snap targets = (%d, %d), want (0, -1): %+v", got.TargetX, got.TargetY, got)
	}
}

func TestSnapMoveIgnoresDistantOrNonOverlappingWindows(t *testing.T) {
	work := Rect{X: 0, Y: 0, Width: 1920, Height: 1040}
	current := Rect{X: 500, Y: 700, Width: 320, Height: 200}
	targets := []Rect{{X: 825, Y: 40, Width: 400, Height: 300}}

	got := SnapMove(current, work, targets, 12)
	if got.SnappedX || got.SnappedY || got.Rect != current {
		t.Fatalf("unexpected snap = %+v", got)
	}
}

func TestSnapMoveWithTopInsetPlacesTitleAtWorkAreaAndClampsIt(t *testing.T) {
	work := Rect{X: 0, Y: 0, Width: 1920, Height: 1040}
	near := SnapMoveWithTopInset(Rect{X: 400, Y: 2, Width: 320, Height: 260}, work, nil, 12, 6)
	if near.Rect.Y != -6 || near.ScreenEdge&SnapEdgeTop == 0 {
		t.Fatalf("top inset snap = %+v", near)
	}
	over := SnapMoveWithTopInset(Rect{X: 400, Y: -40, Width: 320, Height: 260}, work, nil, 12, 6)
	if over.Rect.Y != -6 || over.ScreenEdge&SnapEdgeTop == 0 {
		t.Fatalf("top inset clamp = %+v", over)
	}
}

func TestClampTopWithInsetUsesSimulatedTitleBoundary(t *testing.T) {
	work := Rect{X: 0, Y: 40, Width: 1600, Height: 900}
	got := ClampTopWithInset(Rect{X: 120, Y: 12, Width: 360, Height: 280}, work, 10)
	if got.Y != 30 {
		t.Fatalf("clamped top = %d, want 30", got.Y)
	}
	inside := Rect{X: 120, Y: 80, Width: 360, Height: 280}
	if got := ClampTopWithInset(inside, work, 10); got != inside {
		t.Fatalf("inside rect changed: %+v", got)
	}
}

func TestSnapEdgePrimaryPrefersHorizontalRevealTabs(t *testing.T) {
	edge := SnapEdgeLeft | SnapEdgeTop
	if got := edge.Primary(); got != SnapEdgeLeft {
		t.Fatalf("Primary() = %v, want left", got)
	}
}

func TestSurfaceInsetsRoundTrip(t *testing.T) {
	outer := Rect{X: 88, Y: 38, Width: 344, Height: 284}
	insets := Insets{Left: 12, Top: 12, Right: 12, Bottom: 12}
	surface := InsetRect(outer, insets)
	if surface != (Rect{X: 100, Y: 50, Width: 320, Height: 260}) {
		t.Fatalf("surface = %+v", surface)
	}
	positioned := PositionOuterRect(outer, insets, Rect{X: 0, Y: 200, Width: 320, Height: 260})
	if positioned.X != -12 || positioned.Y != 188 || positioned.Width != outer.Width || positioned.Height != outer.Height {
		t.Fatalf("positioned outer = %+v", positioned)
	}
}
