//go:build !windows

package platform

func InstallClickActivateSubclass(_ uintptr) (uninstall func()) {
	return func() {}
}
