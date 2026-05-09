// region 数据目录
package paths

import (
	"os"
	"path/filepath"
)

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

func DBPath() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "shirashi.db"), nil
}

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

// endregion 数据目录
