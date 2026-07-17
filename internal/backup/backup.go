// Package backup 将数据库导出为版本化 JSON 文件，并提供导入路径以全量替换数据。
// region JSON 备份
package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/storage"
)

const FileSchema = 14

// File JSON 磁盘格式：schema、导出时刻、设置、普通待办与循环模板。
type File struct {
	Schema                  int                            `json:"schema"`
	ExportedAt              time.Time                      `json:"exported_at"`
	Settings                model.Settings                 `json:"settings"`
	Todos                   []model.Todo                   `json:"todos"`
	RecurringTasks          []model.RecurringTask          `json:"recurring_tasks,omitempty"`
	CalendarSubscriptions   map[string]bool                `json:"calendar_subscriptions,omitempty"`
	HolidayReminderSettings []model.HolidayReminderSetting `json:"holiday_reminder_settings,omitempty"`
}

// ExportPath 序列化数据库到 path（覆盖写入；权限 0o600）。
func ExportPath(ctx context.Context, st *storage.Store, path string) error {
	b, err := Marshal(ctx, st)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// Marshal 将当前库内容编码为格式化 JSON（不触及磁盘）。
func Marshal(ctx context.Context, st *storage.Store) ([]byte, error) {
	set, err := st.Settings(ctx)
	if err != nil {
		return nil, err
	}
	todos, err := st.ListTodos(ctx)
	if err != nil {
		return nil, err
	}
	recurringTasks, err := st.ListRecurringTasks(ctx)
	if err != nil {
		return nil, err
	}
	calendarSubscriptions, err := st.CalendarSubscriptions(ctx)
	if err != nil {
		return nil, err
	}
	holidayReminderSettings, err := st.HolidayReminderSettings(ctx)
	if err != nil {
		return nil, err
	}
	f := File{Schema: FileSchema, ExportedAt: time.Now(), Settings: set, Todos: todos, RecurringTasks: recurringTasks, CalendarSubscriptions: calendarSubscriptions, HolidayReminderSettings: holidayReminderSettings}
	return json.MarshalIndent(f, "", "  ")
}

// ExportWriter 与 Marshal 相同，但写入任意 io.Writer（流式导出场景）。
func ExportWriter(ctx context.Context, st *storage.Store, w io.Writer) error {
	b, err := Marshal(ctx, st)
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

// ImportReader 从 JSON Reader 解码、兼容旧 schema、归一字段后原子替换 SQLite 全部业务数据。
func ImportReader(ctx context.Context, st *storage.Store, r io.Reader) (*model.Settings, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	if f.Schema < 1 || f.Schema > FileSchema {
		return nil, fmt.Errorf("backup schema %d unsupported", f.Schema)
	}
	if f.Schema < 4 {
		// schema<4 的导出无 overlay_show_detail，Unmarshal 会为 false，按历史默认恢复为显示描述
		f.Settings.OverlayShowDetail = model.DefaultSettings().OverlayShowDetail
	}
	if f.Schema < 5 {
		// schema<5 的导出无 overlay_through_button_enabled，缺失时回退默认开启。
		f.Settings.OverlayThroughButtonEnabled = model.DefaultSettings().OverlayThroughButtonEnabled
	}
	f.Settings = normalizeImportedSettings(f.Settings)
	for i := range f.Todos {
		if f.Schema < 8 {
			f.Todos[i].SourceRecurringID = 0
			f.Todos[i].SourceRecurringAt = nil
		}
		if f.Todos[i].Recur != "" && !f.Todos[i].Recur.Valid() {
			f.Todos[i].Recur = model.RecurNone
		}
		if f.Todos[i].ReminderKind != "" && !f.Todos[i].ReminderKind.Valid() {
			f.Todos[i].ReminderKind = model.ReminderNone
		}
		for j := range f.Todos[i].ReminderRules {
			if f.Schema < 7 {
				f.Todos[i].ReminderRules[j].Enabled = true
			}
			if f.Todos[i].ReminderRules[j].Kind != "" && !f.Todos[i].ReminderRules[j].Kind.Valid() {
				f.Todos[i].ReminderRules[j].Kind = model.ReminderNone
			}
		}
		model.SyncReminderRules(&f.Todos[i])
		if f.Todos[i].RecurEnd != "" && !f.Todos[i].RecurEnd.Valid() {
			f.Todos[i].RecurEnd = model.RecurEndNever
		}
	}
	for i := range f.RecurringTasks {
		item := &f.RecurringTasks[i]
		model.NormalizeRecurringPoint(item)
		if f.Schema < 14 {
			migrateLegacyRecurringSchedule(item)
		}
		if item.Recurrence == model.RecurNone || !item.Recurrence.Valid() {
			item.Enabled = false
			item.Recurrence = model.RecurDaily
		}
		if !item.RecurEnd.Valid() {
			item.RecurEnd = model.RecurEndNever
		}
		for j := range item.ReminderRules {
			rule := &item.ReminderRules[j]
			if rule.Kind != "" && !rule.Kind.Valid() {
				rule.Kind = model.ReminderNone
			}
			if rule.OffsetMins < 0 {
				rule.OffsetMins = -rule.OffsetMins
			}
			if !rule.Desktop && !rule.Dialog {
				rule.Desktop = true
			}
			rule.ID = 0
			rule.TodoID = 0
			rule.FiredAt = nil
			rule.NextAt = nil
		}
	}
	if f.Schema < 9 {
		f.CalendarSubscriptions = nil
	}
	if f.Schema < 10 {
		f.HolidayReminderSettings = nil
	}
	if err := st.ReplaceAllData(ctx, f.Settings, f.Todos, f.RecurringTasks, f.CalendarSubscriptions, f.HolidayReminderSettings); err != nil {
		return nil, err
	}
	return &f.Settings, nil
}

func migrateLegacyRecurringSchedule(item *model.RecurringTask) {
	first := model.FirstRecurringRun(*item)
	if !first.IsZero() {
		if item.TaskStartOffsetMins == nil && !item.StartAt.IsZero() {
			offset := int(item.StartAt.Sub(first).Round(time.Minute) / time.Minute)
			item.TaskStartOffsetMins = &offset
		}
		if item.TaskEndOffsetMins == nil && item.LegacyEndAt != nil {
			offset := int(item.LegacyEndAt.Sub(first).Round(time.Minute) / time.Minute)
			item.TaskEndOffsetMins = &offset
		}
	}
	if item.RecurUntil != nil {
		value := *item.RecurUntil
		item.EffectiveEndAt = &value
		item.RecurUntil = nil
		item.RecurEnd = model.RecurEndNever
	}
	item.LegacyEndAt = nil
}

// ImportPath 读取磁盘文件字节后转调 ImportReader。
func ImportPath(ctx context.Context, st *storage.Store, path string) (*model.Settings, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ImportReader(ctx, st, bytes.NewReader(b))
}

// normalizeImportedSettings 回填缺省枚举/数值，避免空白字符串破坏 UI 语义。
func normalizeImportedSettings(s model.Settings) model.Settings {
	d := model.DefaultSettings()
	legacyAccessibility := s.UIScale == 0 && s.UIFontSize == 0
	if s.WindowMode == "" {
		s.WindowMode = d.WindowMode
	}
	s.OverlayListLimit = model.NormalizeOverlayListLimit(s.OverlayListLimit)
	if s.LogLevel == "" {
		s.LogLevel = model.LogLevelInfo
	}
	s.LogRetentionDays = model.NormalizeLogRetentionDays(s.LogRetentionDays)
	if s.ThemeSeason == "" {
		s.ThemeSeason = d.ThemeSeason
	}
	if s.ThemeVariant == "" {
		s.ThemeVariant = d.ThemeVariant
	}
	if s.UILanguage == "" {
		s.UILanguage = d.UILanguage
	}
	s.UIScale = model.NormalizeUIScale(s.UIScale)
	s.UIFontSize = model.NormalizeUIFontSize(s.UIFontSize)
	if legacyAccessibility {
		s.ShowDailyQuote = d.ShowDailyQuote
	}
	if s.OverlayAlpha == 0 {
		s.OverlayAlpha = d.OverlayAlpha
	}
	s.OverlayAlpha = model.NormalizeOverlayAlpha(s.OverlayAlpha)
	if s.OverlayTextAlpha == 0 {
		s.OverlayTextAlpha = d.OverlayTextAlpha
	}
	s.OverlayTextAlpha = model.NormalizeOverlayTextAlpha(s.OverlayTextAlpha)
	if s.OverlayBackdropMode == "" {
		s.OverlayBackdropMode = d.OverlayBackdropMode
	}
	s.OverlayBackdropMode = model.NormalizeOverlayBackdropMode(string(s.OverlayBackdropMode))
	if s.OverlayButtonBgAlpha == 0 {
		s.OverlayButtonBgAlpha = d.OverlayButtonBgAlpha
	}
	s.OverlayButtonBgAlpha = model.NormalizeOverlayButtonBgAlpha(s.OverlayButtonBgAlpha)
	if s.OverlayBlurStrength == 0 {
		s.OverlayBlurStrength = d.OverlayBlurStrength
	}
	s.OverlayBlurStrength = model.NormalizeOverlayBlurStrength(s.OverlayBlurStrength)
	return s
}

// endregion JSON 备份
