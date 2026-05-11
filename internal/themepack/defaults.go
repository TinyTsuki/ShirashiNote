// region 默认季节模板文件
package themepack

import (
	"os"
	"path/filepath"
)

const (
	tplSpring = `{
  "primary_day": "#EC407A",
  "primary_night": "#AD1457",
  "accent_day": "#F06292",
  "accent_night": "#F48FB1"
}
`
	tplSummer = `{
  "primary_day": "#2E7D32",
  "primary_night": "#1B5E20",
  "accent_day": "#66BB6A",
  "accent_night": "#81C784"
}
`
	tplAutumn = `{
  "primary_day": "#EF6C00",
  "primary_night": "#E65100",
  "accent_day": "#FB8C00",
  "accent_night": "#FFB74D"
}
`
	tplWinter = `{
  "primary_day": "#1565C0",
  "primary_night": "#0D47A1",
  "accent_day": "#42A5F5",
  "accent_night": "#64B5F6"
}
`
)

// EnsureSeasonTemplates 若季节 json 不存在则写入默认模板，便于用户直接编辑
func EnsureSeasonTemplates(seasonDir string) error {
	if err := os.MkdirAll(seasonDir, 0o755); err != nil {
		return err
	}
	type pair struct{ name, body string }
	for _, p := range []pair{
		{"spring.json", tplSpring},
		{"summer.json", tplSummer},
		{"autumn.json", tplAutumn},
		{"winter.json", tplWinter},
	} {
		path := filepath.Join(seasonDir, p.name)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if err := os.WriteFile(path, []byte(p.body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// endregion 默认季节模板文件
