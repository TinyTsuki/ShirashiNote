// region 季节配色文件 themes/season/<spring|…>.json
package themepack

import (
	"encoding/json"
	"os"
	"path/filepath"

	"vanilla.xin/shirashi/internal/model"
)

// SeasonFile 用户可编辑的季节覆盖；未填字段沿用内置梯度
type SeasonFile struct {
	PrimaryDay   string `json:"primary_day,omitempty"`
	PrimaryNight string `json:"primary_night,omitempty"`
	AccentDay    string `json:"accent_day,omitempty"`
	AccentNight  string `json:"accent_night,omitempty"`
	BgLight      string `json:"bg_light,omitempty"`
	BgDark       string `json:"bg_dark,omitempty"`
	FgLight      string `json:"fg_light,omitempty"`
	FgDark       string `json:"fg_dark,omitempty"`
}

func LoadSeasonFile(dir string, season model.ThemeSeason) (*SeasonFile, error) {
	if season == model.ThemeSeasonAuto {
		return nil, nil
	}
	path := filepath.Join(dir, string(season)+".json")
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var o SeasonFile
	if err := json.Unmarshal(b, &o); err != nil {
		return nil, err
	}
	return &o, nil
}

// endregion 季节配色文件 themes/season/<spring|…>.json
