//go:build !windows

package platform

func GetDockWindowOuterRect(_ uintptr) (DockOuterRect, bool) {
	return DockOuterRect{}, false
}

func ApplyDockWindowOuterRect(_ uintptr, _ DockOuterRect) {}
