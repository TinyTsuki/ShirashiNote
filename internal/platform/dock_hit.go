package platform

import "sync/atomic"

type OverlayHitState struct {
	StripTopPadPx           atomic.Int32
	StripHeightPx           atomic.Int32
	HeaderLeadPx            atomic.Int32
	HeaderTrailPx           atomic.Int32
	ThroughButtonHotWidthPx atomic.Int32
	ContentThrough          atomic.Bool
	Folded                  atomic.Bool
	AllowEdgeResize         atomic.Bool
	AllowHeightResize       atomic.Bool
	DesktopNoActivate       atomic.Bool
}

type DockOuterRect struct {
	Left, Top, Right, Bottom int32
}
