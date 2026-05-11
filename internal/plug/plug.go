// Package plug 扫描用户数据 plugins/<name>/plugin.json 并拉起外部可执行骨架（独立于 Wails）。
// region 外部插件（可执行文件）骨架
package plug

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type Manifest struct {
	Name    string   `json:"name"`
	Version string   `json:"version"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// LoadDir 遍历子目录，解析 plugin.json（个别损坏文件静默跳过）。
func LoadDir(dir string) ([]Manifest, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []Manifest
	for _, e := range entries {
		if e.IsDir() {
			p := filepath.Join(dir, e.Name(), "plugin.json")
			m, err := readManifest(p)
			if err != nil {
				continue
			}
			out = append(out, m)
		}
	}
	return out, nil
}

// readManifest 读取并校验必填字段 Name/Command。
func readManifest(path string) (Manifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return Manifest{}, err
	}
	if m.Name == "" || m.Command == "" {
		return Manifest{}, errors.New("invalid manifest")
	}
	return m, nil
}

// StartDetached 非阻塞启动插件进程（工作目录设为可执行文件所在目录）。
func StartDetached(m Manifest, dir string) (*exec.Cmd, error) {
	cmdPath := m.Command
	if !filepath.IsAbs(cmdPath) {
		cmdPath = filepath.Join(dir, m.Name, cmdPath)
	}
	if _, err := os.Stat(cmdPath); err != nil {
		return nil, err
	}
	cmd := exec.Command(cmdPath, m.Args...)
	cmd.Dir = filepath.Dir(cmdPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

// Summarize 为人类可读概要字符串（未发现插件时也返回提示）。
func Summarize(dir string) (string, error) {
	list, err := LoadDir(dir)
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		return "未发现插件（plugins/<名>/plugin.json）", nil
	}
	s := fmt.Sprintf("已扫描 %d 个插件：", len(list))
	for _, m := range list {
		s += fmt.Sprintf("\n· %s %s", m.Name, m.Version)
	}
	return s, nil
}

// endregion 外部插件（可执行文件）骨架
