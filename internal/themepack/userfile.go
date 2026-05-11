package themepack

import (
	"encoding/json"
	"os"
)

// LoadUserPresets 从 JSON 文件加载用户主题方案（数组）
func LoadUserPresets(path string) ([]UserPreset, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var list []UserPreset
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// SaveUserPresets 保存用户主题方案
func SaveUserPresets(path string, list []UserPreset) error {
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
