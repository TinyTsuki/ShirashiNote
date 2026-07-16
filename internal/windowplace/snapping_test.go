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
