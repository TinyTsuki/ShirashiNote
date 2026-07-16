//go:build windows

package platform

import (
	"sync/atomic"
	"testing"

	"vanilla.xin/shirashi/internal/windowplace"
)

func TestMergePhysicalFrameInsetsUsesWindowDPI(t *testing.T) {
	css := windowplace.Insets{Left: 2, Top: 3, Right: 4, Bottom: 5}
	frame := windowplace.Insets{Left: 16, Top: 12, Right: 8, Bottom: 4}
	got := mergePhysicalFrameInsets(css, frame, 192)
	want := windowplace.Insets{Left: 10, Top: 9, Right: 8, Bottom: 7}
	if got != want {
		t.Fatalf("merged insets = %+v, want %+v", got, want)
	}
}

func TestCursorAnchoredMovingRectIgnoresPriorSnappedPosition(t *testing.T) {
	start := NativeWindowRect{Left: 100, Top: 80, Right: 420, Bottom: 340}
	got := cursorAnchoredMovingRect(start, 150, 100, 162, 127, 320, 260)
	want := NativeWindowRect{Left: 112, Top: 107, Right: 432, Bottom: 367}
	if got != want {
		t.Fatalf("anchored rect = %+v, want %+v", got, want)
	}
}

func TestCursorAnchoredMovingRectReleasesMagnetWithoutFeedback(t *testing.T) {
	start := NativeWindowRect{Left: 1500, Top: 100, Right: 1820, Bottom: 360}
	work := windowplace.Rect{X: 0, Y: 0, Width: 1920, Height: 1040}
	near := cursorAnchoredMovingRect(start, 1600, 120, 1695, 120, 320, 260)
	nearSnap := windowplace.SnapMove(nativeRectToPlacement(near), work, nil, 8)
	if !nearSnap.SnappedX || nearSnap.Rect.X != 1600 {
		t.Fatalf("near edge snap = %+v", nearSnap)
	}

	away := cursorAnchoredMovingRect(start, 1600, 120, 1680, 120, 320, 260)
	awaySnap := windowplace.SnapMove(nativeRectToPlacement(away), work, nil, 8)
	if awaySnap.SnappedX || awaySnap.Rect.X != 1580 {
		t.Fatalf("released snap = %+v", awaySnap)
	}
}

func TestPreserveNonZeroInsetsKeepsFrameAtScreenEdge(t *testing.T) {
	previous := windowplace.Insets{Left: 8, Top: 7, Right: 8, Bottom: 8}
	current := windowplace.Insets{Left: 8, Top: 0, Right: 8, Bottom: 8}
	if got := preserveNonZeroInsets(current, previous); got != previous {
		t.Fatalf("stable frame = %+v, want %+v", got, previous)
	}
}

func TestInsetNativeRectUsesReportedSurfaceInsetsOnce(t *testing.T) {
	outer := NativeWindowRect{Left: 100, Top: 80, Right: 500, Bottom: 380}
	got, ok := insetNativeRect(outer, windowplace.Insets{Left: 12, Top: 12, Right: 12, Bottom: 12})
	want := NativeWindowRect{Left: 112, Top: 92, Right: 488, Bottom: 368}
	if !ok || got != want {
		t.Fatalf("surface rect = %+v, %v, want %+v, true", got, ok, want)
	}
}

func TestShadowAreaFallsOutsideReportedSurface(t *testing.T) {
	outer := NativeWindowRect{Left: 100, Top: 80, Right: 500, Bottom: 380}
	insets := windowplace.Insets{Left: 12, Top: 12, Right: 12, Bottom: 12}
	if !pointOutsideInsetSurface(outer, insets, 106, 140) {
		t.Fatal("shadow point should pass through")
	}
	if pointOutsideInsetSurface(outer, insets, 112, 92) {
		t.Fatal("visible surface point should remain interactive")
	}
}

func TestCursorAtWorkTopPullsVisibleSurfaceToBoundary(t *testing.T) {
	work := windowplace.Rect{X: 0, Y: 40, Width: 1600, Height: 900}
	surface := windowplace.Rect{X: 120, Y: 47, Width: 360, Height: 280}
	if got := clampSurfaceToCursorTop(surface, work, 40); got.Y != 40 {
		t.Fatalf("surface top = %d, want 40", got.Y)
	}
	if got := clampSurfaceToCursorTop(surface, work, 41); got != surface {
		t.Fatalf("surface moved before cursor reached boundary: %+v", got)
	}
}

func TestSimulatedPopupStyleRemovesCaptionConstraintAndKeepsRequestedResize(t *testing.T) {
	input := uintptr(wsCaption | wsSysMenu | wsMinimizeBox | wsMaximizeBox | wsThickFrame | wsVisible)
	got := simulatedPopupStyle(input, true)
	if got&uintptr(wsPopup) == 0 || got&uintptr(wsThickFrame) == 0 || got&uintptr(wsVisible) == 0 {
		t.Fatalf("required popup styles missing: %#x", got)
	}
	if got&uintptr(wsCaption|wsSysMenu|wsMinimizeBox|wsMaximizeBox) != 0 {
		t.Fatalf("caption styles still present: %#x", got)
	}
	fixed := simulatedPopupStyle(input, false)
	if fixed&uintptr(wsPopup) == 0 || fixed&uintptr(wsThickFrame) != 0 {
		t.Fatalf("fixed popup styles incorrect: %#x", fixed)
	}
}

func TestWindowSubclassIDsDoNotCollide(t *testing.T) {
	ids := []uintptr{windowMoveSubclassID, windowSurfaceSubclassID, dockHitSubclassID, clickActivateSubclassID}
	for i := range ids {
		for j := i + 1; j < len(ids); j++ {
			if ids[i] == ids[j] {
				t.Fatalf("subclass id collision: %#x", ids[i])
			}
		}
	}
}

func TestMovingMessageResultClaimsAdjustedCoordinates(t *testing.T) {
	if got := movingMessageResult(27, true); got != 1 {
		t.Fatalf("adjusted moving result = %d, want 1", got)
	}
	if got := movingMessageResult(27, false); got != 27 {
		t.Fatalf("unadjusted moving result = %d, want next result", got)
	}
}

func TestWindowMoveSnapFinishedCallbackRunsAfterMovingClears(t *testing.T) {
	state := &WindowMoveSnapState{}
	state.moving.Store(true)
	var calls atomic.Int32
	state.SetMoveFinished(func() {
		if state.IsMoving() {
			t.Error("move callback ran before moving state cleared")
		}
		calls.Add(1)
	})

	state.moving.Store(false)
	state.notifyMoveFinished()
	if got := calls.Load(); got != 1 {
		t.Fatalf("callback calls = %d, want 1", got)
	}
}
