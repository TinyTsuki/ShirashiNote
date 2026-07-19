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

func TestEdgeTooltipWidthFollowsContentWithinLimits(t *testing.T) {
	if short := edgeTooltipWidth("短"); short != 92 {
		t.Fatalf("short tooltip width = %d", short)
	}
	medium := edgeTooltipWidth("一个长度适中的待办标题")
	if medium <= 92 || medium >= 260 {
		t.Fatalf("medium tooltip width = %d", medium)
	}
	if long := edgeTooltipWidth("这是一个非常非常长并且应该受到最大宽度限制的待办标题用于验证提示窗口不会横跨很大的区域"); long != 260 {
		t.Fatalf("long tooltip width = %d", long)
	}
}
