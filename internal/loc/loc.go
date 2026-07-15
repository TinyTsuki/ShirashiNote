// Package loc 管理界面文案映射：内置 zh/en，可被 DataDir/locale/*.json 覆盖；并与系统语言粗略联动。
// region 界面文案（内置 zh/en + 外部 locale/*.json 覆盖）
package loc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/jeandeaual/go-locale"
)

var (
	mu      sync.RWMutex
	bundles map[string]map[string]string
	active  string
)

func init() {
	bundles = map[string]map[string]string{
		"zh": cloneMapWith(stringsZH, stringsZHAccessibility),
		"en": cloneMapWith(stringsEN, stringsENAccessibility),
	}
	active = "zh"
}

// cloneMap 深拷贝一份 string 映射，避免多个语言 bundle 共享同一底层 map 被意外改写。
func cloneMap(m map[string]string) map[string]string {
	o := make(map[string]string, len(m))
	for k, v := range m {
		o[k] = v
	}
	return o
}

func cloneMapWith(base, extra map[string]string) map[string]string {
	out := cloneMap(base)
	for key, value := range extra {
		out[key] = value
	}
	return out
}

// Init 合并 DataDir/locale/zh.json、en.json（若存在），并设置语言偏好 auto|zh|en
func Init(dataDir string, pref string) {
	mu.Lock()
	defer mu.Unlock()
	bundles = map[string]map[string]string{
		"zh": cloneMapWith(stringsZH, stringsZHAccessibility),
		"en": cloneMapWith(stringsEN, stringsENAccessibility),
	}
	mergeLocaleDir(filepath.Join(dataDir, "locale"))
	active = resolvePref(pref)
}

// mergeLocaleDir 将目录内每个 *.json 合并进 bundles；可按语言文件名扩展 zh/en 之外的兜底语言。
func mergeLocaleDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.ToLower(filepath.Ext(entry.Name())) != ".json" {
			continue
		}
		code := normalizeCode(strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())))
		if code == "" || code == "auto" {
			continue
		}
		into, ok := bundles[code]
		if !ok {
			into = map[string]string{}
			if base := baseLanguage(code); base != code {
				if src, exists := bundles[base]; exists {
					into = cloneMap(src)
				}
			}
			bundles[code] = into
		}
		mergeJSON(filepath.Join(dir, entry.Name()), into)
	}
}

// mergeJSON 将文件中的 kv 写入目标 map（跳过空串键值）。
func mergeJSON(path string, into map[string]string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		return
	}
	for k, v := range m {
		if k != "" && v != "" {
			into[k] = v
		}
	}
}

// resolvePref 将 auto|zh|en|xx-YY 解析为 bundles 中的实际语言代码；不可用则探测 OS 偏好再回退 en。
func resolvePref(pref string) string {
	p := normalizeCode(pref)
	if p != "" && p != "auto" {
		if _, ok := bundles[p]; ok {
			return p
		}
		if b := baseLanguage(p); b != "" {
			if _, ok := bundles[b]; ok {
				return b
			}
		}
	}
	langs, err := locale.GetLocales()
	if err != nil || len(langs) == 0 {
		return "zh"
	}
	for _, l := range langs {
		code := normalizeCode(l)
		if _, ok := bundles[code]; ok {
			return code
		}
		if b := baseLanguage(code); b != "" {
			if _, ok := bundles[b]; ok {
				return b
			}
		}
	}
	return "en"
}

// SetLanguage 运行时切换（与 Settings.UILanguage 同步调用）
func SetLanguage(pref string) {
	mu.Lock()
	defer mu.Unlock()
	active = resolvePref(pref)
}

// T 取当前语言文案，缺失则回退英文再回退 key
func T(key string) string {
	mu.RLock()
	defer mu.RUnlock()
	m := bundles[active]
	if v, ok := m[key]; ok && v != "" {
		return v
	}
	if v, ok := bundles["en"][key]; ok && v != "" {
		return v
	}
	return key
}

// Language 下拉框展示用条目。
type Language struct {
	Code string
	Name string
}

type Bundle struct {
	Active    string
	Messages  map[string]string
	Languages []Language
}

// BundleFor 构建发往前端的一份聚合文案： English 兜底 + zh 增补 + pref 选定语言最后一次覆盖。
func BundleFor(pref string) Bundle {
	mu.RLock()
	defer mu.RUnlock()
	code := resolvePref(pref)
	msg := cloneMap(bundles["en"])
	if zh, ok := bundles["zh"]; ok {
		for k, v := range zh {
			if _, exists := msg[k]; !exists {
				msg[k] = v
			}
		}
	}
	if cur, ok := bundles[code]; ok {
		for k, v := range cur {
			if v != "" {
				msg[k] = v
			}
		}
	}
	return Bundle{Active: code, Messages: msg, Languages: languagesLocked()}
}

// Languages 返回排序后的语言列表（内部自管理读锁）。
func Languages() []Language {
	mu.RLock()
	defer mu.RUnlock()
	return languagesLocked()
}

// languagesLocked 假设调用方已持有 bundles 读锁；生成排序后的语言元数据。
func languagesLocked() []Language {
	out := []Language{{Code: "auto", Name: T("settings.lang_auto")}}
	keys := make([]string, 0, len(bundles))
	for code := range bundles {
		keys = append(keys, code)
	}
	sort.Strings(keys)
	for _, code := range keys {
		name := bundles[code]["language.name"]
		if name == "" {
			name = bundles[code]["__name"]
		}
		if name == "" {
			switch code {
			case "zh":
				name = T("settings.lang_zh")
			case "en":
				name = T("settings.lang_en")
			default:
				name = code
			}
		}
		out = append(out, Language{Code: code, Name: name})
	}
	return out
}

// normalizeCode 清理语言标签为 go-locale 常见小写连字符形式。
func normalizeCode(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", "-")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// baseLanguage 将 zh-CN 之类截断为 zh，用于回退匹配。
func baseLanguage(s string) string {
	if i := strings.IndexByte(s, '-'); i > 0 {
		return s[:i]
	}
	return s
}

// Active 当前语言代码 zh 或 en
func Active() string {
	mu.RLock()
	defer mu.RUnlock()
	return active
}

// endregion 界面文案（内置 zh/en + 外部 locale/*.json 覆盖）
