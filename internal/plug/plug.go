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
