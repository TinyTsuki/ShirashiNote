//go:build windows

// region 开机自启（注册表 Run）
package platform

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

const autostartValueName = "VanillaXinShirashi"

// SetAutostart 写入/删除 HKCU\...\Run；exePath 建议为带引号的可执行文件绝对路径
func SetAutostart(enabled bool, exePath string, args ...string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !enabled {
		_ = k.DeleteValue(autostartValueName)
		return nil
	}
	command := quoteWindowsArg(strings.TrimSpace(exePath))
	if command == "" {
		return nil
	}
	for _, arg := range args {
		if q := quoteWindowsArg(strings.TrimSpace(arg)); q != "" {
			command += " " + q
		}
	}
	return k.SetStringValue(autostartValueName, command)
}

func quoteWindowsArg(s string) string {
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

// endregion 开机自启（注册表 Run）
