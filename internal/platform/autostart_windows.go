//go:build windows

// region 开机自启（注册表 Run）
package platform

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

const autostartValueName = "VanillaXinShirashi"

// SetAutostart 写入/删除 HKCU\...\Run；exePath 建议为带引号的可执行文件绝对路径
func SetAutostart(enabled bool, exePath string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !enabled {
		_ = k.DeleteValue(autostartValueName)
		return nil
	}
	p := strings.TrimSpace(exePath)
	if p == "" {
		return nil
	}
	if !strings.HasPrefix(p, `"`) {
		p = `"` + p + `"`
	}
	return k.SetStringValue(autostartValueName, p)
}

// endregion 开机自启（注册表 Run）
