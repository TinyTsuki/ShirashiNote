//go:build !windows

package platform

// SetAutostart 非 Windows 无操作
func SetAutostart(_ bool, _ string, _ ...string) error {
	return nil
}
