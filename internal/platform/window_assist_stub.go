//go:build !windows

package platform

type NativeWindowRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

func SupportsEdgeWindowAssist() bool { return false }

func VisibleTopLevelWindowRects(_ uintptr) []NativeWindowRect { return nil }

func CursorInsideNativeWindow(_ uintptr) bool { return false }

func ApplyEdgePeekRegion(_ uintptr, _ string) {}
