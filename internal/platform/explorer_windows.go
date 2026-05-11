//go:build windows

// region 在资源管理器中打开目录
package platform

import "os/exec"

func OpenExplorer(dir string) error {
	return exec.Command("explorer", dir).Start()
}

// endregion 在资源管理器中打开目录
