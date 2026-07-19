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

func TestEdgePeekRegionCoversEntireVisualCapsule(t *testing.T) {
	insets := windowplace.Insets{Left: 12, Top: 12, Right: 12, Bottom: 12}
	tests := []struct {
		edge string
		want NativeWindowRect
	}{
		{edge: "left", want: NativeWindowRect{Left: 349, Top: 123, Right: 389, Bottom: 177}},
		{edge: "right", want: NativeWindowRect{Left: 12, Top: 123, Right: 52, Bottom: 177}},
		{edge: "top", want: NativeWindowRect{Left: 173, Top: 249, Right: 227, Bottom: 289}},
		{edge: "bottom", want: NativeWindowRect{Left: 173, Top: 12, Right: 227, Bottom: 52}},
	}
	for _, test := range tests {
		t.Run(test.edge, func(t *testing.T) {
			got, ok := edgePeekRegionRect(400, 300, test.edge, insets, 96)
			if !ok || got != test.want {
				t.Fatalf("edge peek region = %+v, %v, want %+v, true", got, ok, test.want)
			}
		})
	}
}

func TestClipEdgePeekRegionToOwningScreenAtAdjacentMonitorSeam(t *testing.T) {
	tests := []struct {
		name   string
		edge   string
		region NativeWindowRect
		window NativeWindowRect
		screen NativeWindowRect
		want   NativeWindowRect
	}{
		{
			name:   "screen B left edge hides spill on screen A",
			edge:   "left",
			region: NativeWindowRect{Left: 349, Top: 123, Right: 389, Bottom: 177},
			window: NativeWindowRect{Left: 1555, Top: 0, Right: 1955, Bottom: 300},
			screen: NativeWindowRect{Left: 1920, Top: 0, Right: 3840, Bottom: 1080},
			want:   NativeWindowRect{Left: 365, Top: 123, Right: 389, Bottom: 177},
		},
		{
			name:   "negative screen A right edge hides spill on screen B",
			edge:   "right",
			region: NativeWindowRect{Left: 12, Top: 123, Right: 52, Bottom: 177},
			window: NativeWindowRect{Left: -36, Top: 0, Right: 364, Bottom: 300},
			screen: NativeWindowRect{Left: -1920, Top: 0, Right: 0, Bottom: 1080},
			want:   NativeWindowRect{Left: 12, Top: 123, Right: 36, Bottom: 177},
		},
		{
			name:   "lower screen top edge hides spill on upper screen",
			edge:   "top",
			region: NativeWindowRect{Left: 173, Top: 249, Right: 227, Bottom: 289},
			window: NativeWindowRect{Left: 0, Top: 816, Right: 400, Bottom: 1116},
			screen: NativeWindowRect{Left: 0, Top: 1080, Right: 1920, Bottom: 2160},
			want:   NativeWindowRect{Left: 173, Top: 264, Right: 227, Bottom: 289},
		},
		{
			name:   "upper screen bottom edge hides spill on lower screen",
			edge:   "bottom",
			region: NativeWindowRect{Left: 173, Top: 12, Right: 227, Bottom: 52},
			window: NativeWindowRect{Left: 0, Top: 1044, Right: 400, Bottom: 1344},
			screen: NativeWindowRect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
			want:   NativeWindowRect{Left: 173, Top: 12, Right: 227, Bottom: 36},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			probe, valid := edgePeekMonitorProbe(test.region, test.window, test.edge)
			if !valid || probe.Left < test.screen.Left || probe.Left >= test.screen.Right || probe.Top < test.screen.Top || probe.Top >= test.screen.Bottom {
				t.Fatalf("monitor probe = %+v, %v, want point inside %+v", probe, valid, test.screen)
			}
			got, ok := clipEdgePeekRegionToScreen(test.region, test.window, test.screen)
			if !ok || got != test.want {
				t.Fatalf("clipped edge peek region = %+v, %v, want %+v, true", got, ok, test.want)
			}
		})
	}
}

func TestEdgePeekRegionScalesAtMixedDPI(t *testing.T) {
	insets := windowplace.Insets{Left: 18, Top: 18, Right: 18, Bottom: 18}
	got, ok := edgePeekRegionRect(600, 450, "left", insets, 144)
	want := NativeWindowRect{Left: 523, Top: 184, Right: 583, Bottom: 265}
	if !ok || got != want {
		t.Fatalf("150%% edge peek region = %+v, %v, want %+v, true", got, ok, want)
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

func TestConstrainSizingTopKeepsTopSurfaceWhenResizingBottom(t *testing.T) {
	work := windowplace.Rect{X: 0, Y: 40, Width: 1600, Height: 900}
	insets := windowplace.Insets{Left: 8, Top: 12, Right: 8, Bottom: 8}
	start := NativeWindowRect{Left: 92, Top: 28, Right: 508, Bottom: 348}
	proposed := NativeWindowRect{Left: 92, Top: 40, Right: 508, Bottom: 468}

	got, adjusted := constrainSizingTop(proposed, start, insets, work, wmszBottom, 460, 340)
	want := NativeWindowRect{Left: 92, Top: 28, Right: 508, Bottom: 468}
	if !adjusted || got != want {
		t.Fatalf("bottom sizing rect = %+v, %v, want %+v, true", got, adjusted, want)
	}
}

func TestConstrainSizingTopLetsTopEdgeReachVisibleBoundary(t *testing.T) {
	work := windowplace.Rect{X: 0, Y: 40, Width: 1600, Height: 900}
	insets := windowplace.Insets{Left: 8, Top: 12, Right: 8, Bottom: 8}
	start := NativeWindowRect{Left: 92, Top: 100, Right: 508, Bottom: 420}
	proposed := NativeWindowRect{Left: 92, Top: 40, Right: 508, Bottom: 420}

	got, adjusted := constrainSizingTop(proposed, start, insets, work, wmszTop, 40, 112)
	want := NativeWindowRect{Left: 92, Top: 28, Right: 508, Bottom: 420}
	if !adjusted || got != want {
		t.Fatalf("top sizing rect = %+v, %v, want %+v, true", got, adjusted, want)
	}
}

func TestConstrainSizingTopTracksVisibleTopAfterLeavingBoundary(t *testing.T) {
	work := windowplace.Rect{X: 0, Y: 40, Width: 1600, Height: 900}
	insets := windowplace.Insets{Left: 8, Top: 12, Right: 8, Bottom: 8}
	start := NativeWindowRect{Left: 92, Top: 28, Right: 508, Bottom: 420}
	proposed := NativeWindowRect{Left: 92, Top: 40, Right: 508, Bottom: 420}

	got, adjusted := constrainSizingTop(proposed, start, insets, work, wmszTop, 41, 40)
	want := NativeWindowRect{Left: 92, Top: 29, Right: 508, Bottom: 420}
	if !adjusted || got != want {
		t.Fatalf("continued top sizing rect = %+v, %v, want %+v, true", got, adjusted, want)
	}
}

func TestConstrainSizingTopPreservesWindowsMinimumHeight(t *testing.T) {
	work := windowplace.Rect{X: 0, Y: 40, Width: 1600, Height: 900}
	insets := windowplace.Insets{Left: 8, Top: 12, Right: 8, Bottom: 8}
	start := NativeWindowRect{Left: 92, Top: 28, Right: 508, Bottom: 420}
	proposed := NativeWindowRect{Left: 92, Top: 300, Right: 508, Bottom: 420}

	got, adjusted := constrainSizingTop(proposed, start, insets, work, wmszTop, 600, 40)
	if adjusted || got != proposed {
		t.Fatalf("minimum-height sizing rect changed: %+v, %v", got, adjusted)
	}
}

func TestConstrainSizingTopLeavesOrdinaryResizeUntouched(t *testing.T) {
	work := windowplace.Rect{X: 0, Y: 40, Width: 1600, Height: 900}
	insets := windowplace.Insets{Left: 8, Top: 12, Right: 8, Bottom: 8}
	start := NativeWindowRect{Left: 92, Top: 100, Right: 508, Bottom: 420}
	proposed := NativeWindowRect{Left: 92, Top: 100, Right: 600, Bottom: 520}

	got, adjusted := constrainSizingTop(proposed, start, insets, work, wmszBottomRight, 500, 100)
	if adjusted || got != proposed {
		t.Fatalf("ordinary sizing rect changed: %+v, %v", got, adjusted)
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

func TestWindowAttachmentRegistryKeepsDirectionAndRejectsCycles(t *testing.T) {
	registry := newWindowAttachmentRegistry()
	if !registry.attach(2, 1) || !registry.attach(3, 2) || !registry.attach(4, 1) {
		t.Fatal("expected directed attachment chain")
	}
	if registry.attach(1, 3) {
		t.Fatal("cycle attachment should be rejected")
	}
	got := registry.descendants(1)
	want := []uintptr{2, 4, 3}
	if len(got) != len(want) {
		t.Fatalf("descendants = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("descendants = %v, want %v", got, want)
		}
	}
	registry.detach(2)
	if got := registry.descendants(1); len(got) != 1 || got[0] != 4 {
		t.Fatalf("anchor descendants after follower detach = %v, want [4]", got)
	}
	if got := registry.descendants(2); len(got) != 1 || got[0] != 3 {
		t.Fatalf("follower subtree after detach = %v, want [3]", got)
	}
}

func TestWindowAttachmentRegistryCleansDestroyedLinkOnly(t *testing.T) {
	registry := newWindowAttachmentRegistry()
	registry.attach(2, 1)
	registry.attach(3, 2)
	registry.attach(4, 3)
	registry.remove(2)
	if got := registry.descendants(1); len(got) != 0 {
		t.Fatalf("destroyed follower remained under anchor: %v", got)
	}
	if got := registry.descendants(3); len(got) != 1 || got[0] != 4 {
		t.Fatalf("surviving subtree = %v, want [4]", got)
	}
	if got := registry.descendants(2); len(got) != 0 {
		t.Fatalf("removed window still has attachment relations: %v", got)
	}
}

func TestAttachmentTargetRequiresSelectedAdjacentAppSurface(t *testing.T) {
	targets := []nativeSnapTarget{
		{hwnd: 11, rect: windowplace.Rect{X: 400, Y: 100, Width: 300, Height: 260}, appWindow: true},
		{hwnd: 12, rect: windowplace.Rect{X: 800, Y: 100, Width: 300, Height: 260}, appWindow: false},
	}
	follower := windowplace.Rect{X: 700, Y: 140, Width: 180, Height: 160}
	result := windowplace.SnapResult{Rect: follower, TargetX: 0, TargetY: -1}
	if got := attachmentTargetForSnap(follower, result, targets); got != 11 {
		t.Fatalf("attachment target = %d, want 11", got)
	}
	result.TargetX = 1
	externalFollower := windowplace.Rect{X: 1100, Y: 140, Width: 180, Height: 160}
	if got := attachmentTargetForSnap(externalFollower, result, targets); got != 0 {
		t.Fatalf("external target created attachment: %d", got)
	}
	result.TargetX = 0
	aligned := windowplace.Rect{X: 400, Y: 140, Width: 180, Height: 160}
	if got := attachmentTargetForSnap(aligned, result, targets); got != 0 {
		t.Fatalf("aligned non-adjacent surface created attachment: %d", got)
	}
}

func TestTranslatedAttachedWindowsPreservesGroupGeometry(t *testing.T) {
	windows := []attachedWindowMove{
		{hwnd: 2, start: NativeWindowRect{Left: 420, Top: 80, Right: 620, Bottom: 280}},
		{hwnd: 3, start: NativeWindowRect{Left: 620, Top: 120, Right: 800, Bottom: 300}},
	}
	got := translatedAttachedWindows(windows, -35, 27)
	if got[0].start != (NativeWindowRect{Left: 385, Top: 107, Right: 585, Bottom: 307}) {
		t.Fatalf("first translated rect = %+v", got[0].start)
	}
	if got[1].start != (NativeWindowRect{Left: 585, Top: 147, Right: 765, Bottom: 327}) {
		t.Fatalf("second translated rect = %+v", got[1].start)
	}
	if windows[0].start.Left != 420 || windows[1].start.Left != 620 {
		t.Fatal("translation mutated drag-start snapshot")
	}
}

func TestReleasedWindowPositionsAlwaysReplaysAdjustedRoot(t *testing.T) {
	dragStart := NativeWindowRect{Left: 100, Top: 60, Right: 500, Bottom: 360}
	finalRoot := NativeWindowRect{Left: 180, Top: -12, Right: 580, Bottom: 288}
	followers := []attachedWindowMove{
		{hwnd: 2, start: NativeWindowRect{Left: 500, Top: 80, Right: 700, Bottom: 280}},
	}
	got := releasedWindowPositions(1, finalRoot, dragStart, followers)
	if len(got) != 2 || got[0].hwnd != 1 || got[0].start != finalRoot {
		t.Fatalf("released root replay = %+v, want hwnd 1 at %+v", got, finalRoot)
	}
	wantFollower := NativeWindowRect{Left: 580, Top: 8, Right: 780, Bottom: 208}
	if got[1].hwnd != 2 || got[1].start != wantFollower {
		t.Fatalf("released follower = %+v, want %+v", got[1], wantFollower)
	}
}

func TestEndMoveClearsLastAdjustedRoot(t *testing.T) {
	state := &WindowMoveSnapState{
		dragActive:    true,
		dragLast:      NativeWindowRect{Left: 120, Top: -12, Right: 520, Bottom: 288},
		dragLastValid: true,
	}
	state.endMove()
	if state.dragActive || state.dragLastValid || state.dragLast != (NativeWindowRect{}) {
		t.Fatalf("drag release state was not cleared: %+v", state)
	}
}
