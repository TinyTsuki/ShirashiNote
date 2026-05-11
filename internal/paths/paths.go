// region 数据目录
package paths

import (
	"os"
	"path/filepath"
)

// DataDir 返回（并确保存在）用户配置目录下的应用数据根路径：VanillaXin/Shirashi。
func DataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "VanillaXin", "Shirashi")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// DBPath 返回 SQLite 数据库文件 shirashi.db 的完整路径。
func DBPath() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "shirashi.db"), nil
}

// PluginDir 返回外部插件目录 plugins/（逐个插件子目录内放 plugin.json）。
func PluginDir() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(d, "plugins")
	if err := os.MkdirAll(p, 0o755); err != nil {
		return "", err
	}
	return p, nil
}

// LocaleDir 外部语言覆盖文件目录（如 zh.json / en.json）
func LocaleDir() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(d, "locale")
	if err := os.MkdirAll(p, 0o755); err != nil {
		return "", err
	}
	return p, nil
}

// UserThemesPath 用户自存主题方案 JSON（legacy 列表）
func UserThemesPath() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(d, "themes")
	if err := os.MkdirAll(p, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(p, "user_presets.json"), nil
}

// ThemesDir 主题根目录：其下 season/、packs/、user_presets.json
func ThemesDir() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(d, "themes")
	if err := os.MkdirAll(p, 0o755); err != nil {
		return "", err
	}
	return p, nil
}

// ThemesSeasonDir themes/season/*.json 春夏秋冬配色覆盖
func ThemesSeasonDir() (string, error) {
	root, err := ThemesDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(root, "season")
	if err := os.MkdirAll(p, 0o755); err != nil {
		return "", err
	}
	return p, nil
}

// ThemesPacksDir themes/packs/*.json 自定义整套主题
func ThemesPacksDir() (string, error) {
	root, err := ThemesDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(root, "packs")
	if err := os.MkdirAll(p, 0o755); err != nil {
		return "", err
	}
	return p, nil
}

// endregion 数据目录
