//go:build !windows

package platform

// InstallOverlayHitSubclass 非 Windows 无操作
func InstallOverlayHitSubclass(_ uintptr, _ *OverlayHitState, _ func(), _ func(DockOuterRect)) (uninstall func()) {
	return func() {}
}
