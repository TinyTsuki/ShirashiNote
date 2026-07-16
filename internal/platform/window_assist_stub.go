//go:build !windows

package platform

import "vanilla.xin/shirashi/internal/windowplace"

type NativeWindowRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

func SupportsEdgeWindowAssist() bool     { return false }
func SupportsNativeWindowMoveSnap() bool { return false }

func ExpandWindowSurfaceInsets(_ uintptr, insets windowplace.Insets) windowplace.Insets {
	return insets
}

type WindowMoveSnapState struct{}

func (s *WindowMoveSnapState) SetEnabled(_ bool)                     {}
func (s *WindowMoveSnapState) SetTopConstraint(_ bool)               {}
func (s *WindowMoveSnapState) SetSurfaceInsets(_ windowplace.Insets) {}
func (s *WindowMoveSnapState) SetTitleSafeTop(_ int)                 {}
func (s *WindowMoveSnapState) IsMoving() bool                        { return false }
func (s *WindowMoveSnapState) SetMoveFinished(_ func())              {}

func UpdateWindowSnapSurface(_ uintptr, _ windowplace.Insets) {}

func UpdateWindowTitleSafeTop(_ uintptr, _ int) {}

func InstallWindowTopConstraint(_ uintptr) bool { return false }

func InstallWindowMoveSnap(_ uintptr, _ *WindowMoveSnapState) (func(), bool) { return func() {}, false }

func VisibleTopLevelWindowRects(_ uintptr) []NativeWindowRect { return nil }

func CursorInsideNativeWindow(_ uintptr) bool { return false }

func ApplyEdgePeekRegion(_ uintptr, _ string, _ windowplace.Insets) {}
