// region 主题包 themes/packs/<id>.json
package themepack

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// PackTheme 用户自定义整套配色（优先于季节/主色 hex）
type PackTheme struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PrimaryHex string `json:"primary_hex"`
	AccentHex  string `json:"accent_hex"`
	BgLightHex string `json:"bg_light_hex"`
	BgDarkHex  string `json:"bg_dark_hex"`
	FgLightHex string `json:"fg_light_hex"`
	FgDarkHex  string `json:"fg_dark_hex"`
}

func PackFilePath(dir, id string) string {
	id = strings.TrimSpace(id)
	return filepath.Join(dir, id+".json")
}

func LoadPackFile(path string) (PackTheme, error) {
	var p PackTheme
	b, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, err
	}
	return p, nil
}

func LoadPackByID(packsDir, id string) (PackTheme, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return PackTheme{}, os.ErrNotExist
	}
	return LoadPackFile(PackFilePath(packsDir, id))
}

func SavePackFile(path string, p PackTheme) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func ScanPacks(dir string) ([]PackTheme, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []PackTheme
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		p, err := LoadPackFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		if strings.TrimSpace(p.ID) == "" {
			p.ID = strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		}
		out = append(out, p)
	}
	return out, nil
}

// endregion 主题包 themes/packs/<id>.json
