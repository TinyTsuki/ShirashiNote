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

func TestSnapMoveJoinsVisibleWindowEdges(t *testing.T) {
	work := Rect{X: 0, Y: 0, Width: 1920, Height: 1040}
	target := Rect{X: 700, Y: 180, Width: 420, Height: 360}
	current := Rect{X: 1128, Y: 187, Width: 320, Height: 260}

	got := SnapMove(current, work, []Rect{target}, 12)
	if got.Rect.X != 1120 || got.Rect.Y != 180 || got.ScreenEdge != SnapEdgeNone {
		t.Fatalf("window snap = %+v", got)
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

func TestSnapEdgePrimaryPrefersHorizontalRevealTabs(t *testing.T) {
	edge := SnapEdgeLeft | SnapEdgeTop
	if got := edge.Primary(); got != SnapEdgeLeft {
		t.Fatalf("Primary() = %v, want left", got)
	}
}

func TestSnapMoveStableKeepsLockUntilReleaseThreshold(t *testing.T) {
	work := Rect{X: 0, Y: 0, Width: 1920, Height: 1040}
	first, lock := SnapMoveStable(Rect{X: 7, Y: 200, Width: 320, Height: 260}, work, nil, 10, 22, SnapLock{})
	if first.Rect.X != 0 || !lock.X.Active || lock.X.Edge != SnapEdgeLeft {
		t.Fatalf("first snap = %+v, lock = %+v", first, lock)
	}

	held, lock := SnapMoveStable(Rect{X: 18, Y: 200, Width: 320, Height: 260}, work, nil, 10, 22, lock)
	if held.Rect.X != 0 || !lock.X.Active {
		t.Fatalf("held snap = %+v, lock = %+v", held, lock)
	}

	released, lock := SnapMoveStable(Rect{X: 24, Y: 200, Width: 320, Height: 260}, work, nil, 10, 22, lock)
	if released.SnappedX || lock.X.Active || released.Rect.X != 24 {
		t.Fatalf("released snap = %+v, lock = %+v", released, lock)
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
