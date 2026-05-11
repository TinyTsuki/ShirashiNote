// region 季节与深浅色主色（Material 风格一套主色）
package themepack

import (
	"strings"
	"time"

	"image/color"

	"vanilla.xin/shirashi/internal/model"
)

// region 解析

// ResolveSeason 将 auto 映射为当前月份所属季节（北半球）
func ResolveSeason(s model.ThemeSeason, now time.Time) model.ThemeSeason {
	if s != model.ThemeSeasonAuto {
		return s
	}
	switch now.Month() {
	case time.March, time.April, time.May:
		return model.ThemeSeasonSpring
	case time.June, time.July, time.August:
		return model.ThemeSeasonSummer
	case time.September, time.October, time.November:
		return model.ThemeSeasonAutumn
	default:
		return model.ThemeSeasonWinter
	}
}

// ResolveVariant 解析深浅色偏好

// 内置四季：春粉、夏绿、秋橙、冬蓝（仅当 season json 未覆盖时使用）
func builtinSeasonPrimary(season model.ThemeSeason, night bool) color.NRGBA {
	type pair struct{ day, night color.NRGBA }
	p := map[model.ThemeSeason]pair{
		model.ThemeSeasonSpring: {day: color.NRGBA{R: 0xEC, G: 0x40, B: 0x7A, A: 0xFF}, night: color.NRGBA{R: 0xAD, G: 0x14, B: 0x57, A: 0xFF}},
		model.ThemeSeasonSummer: {day: color.NRGBA{R: 0x2E, G: 0x7D, B: 0x32, A: 0xFF}, night: color.NRGBA{R: 0x1B, G: 0x5E, B: 0x20, A: 0xFF}},
		model.ThemeSeasonAutumn: {day: color.NRGBA{R: 0xEF, G: 0x6C, B: 0x00, A: 0xFF}, night: color.NRGBA{R: 0xE6, G: 0x51, B: 0x00, A: 0xFF}},
		model.ThemeSeasonWinter: {day: color.NRGBA{R: 0x15, G: 0x65, B: 0xC0, A: 0xFF}, night: color.NRGBA{R: 0x0D, G: 0x47, B: 0xA1, A: 0xFF}},
	}
	pr, ok := p[season]
	if !ok {
		pr = p[model.ThemeSeasonSpring]
	}
	if night {
		return pr.night
	}
	return pr.day
}

// PrimaryFromSeason 优先 season 配置文件，否则内置粉/绿/橙/蓝
func PrimaryFromSeason(season model.ThemeSeason, night bool, ov *SeasonFile) color.NRGBA {
	if ov != nil {
		if night && strings.TrimSpace(ov.PrimaryNight) != "" {
			return ParseHexNRGBA(ov.PrimaryNight)
		}
		if !night && strings.TrimSpace(ov.PrimaryDay) != "" {
			return ParseHexNRGBA(ov.PrimaryDay)
		}
	}
	return builtinSeasonPrimary(season, night)
}

// AccentFromSeason 优先配置文件，否则由主色推导
func AccentFromSeason(season model.ThemeSeason, night bool, ov *SeasonFile, primary color.NRGBA) color.NRGBA {
	_ = season
	if ov != nil {
		if night && strings.TrimSpace(ov.AccentNight) != "" {
			return ParseHexNRGBA(ov.AccentNight)
		}
		if !night && strings.TrimSpace(ov.AccentDay) != "" {
			return ParseHexNRGBA(ov.AccentDay)
		}
	}
	return DeriveAccent(primary)
}

// DeriveAccent 由主色生成偏冷的强调色
func DeriveAccent(p color.NRGBA) color.NRGBA {
	r, g, b := int(p.R)-12, int(p.G)+8, int(p.B)+18
	return color.NRGBA{R: clampU8(r), G: clampU8(g), B: clampU8(b), A: p.A}
}

func clampU8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// PrimaryNRGBA 兼容旧调用：无文件覆盖时的内置色
func PrimaryNRGBA(season model.ThemeSeason, night bool) color.NRGBA {
	return PrimaryFromSeason(season, night, nil)
}

// endregion 解析

// region UserPreset

// UserPreset 用户保存在 themes/user_presets.json 的方案
type UserPreset struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Primary    string `json:"primary"`
	PrimaryHex string `json:"primary_hex"`
}

// PickUserPrimary 从用户方案列表按 id 取主色十六进制（含 # 或不含均可）
func PickUserPrimary(id string, list []UserPreset) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	for _, u := range list {
		if u.ID == id {
			if strings.TrimSpace(u.PrimaryHex) != "" {
				return strings.TrimSpace(u.PrimaryHex)
			}
			return strings.TrimSpace(u.Primary)
		}
	}
	return ""
}

// endregion UserPreset
