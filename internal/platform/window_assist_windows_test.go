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
