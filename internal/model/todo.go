// Package model 承载 ShirashiNote 的核心数据结构：待办条目与领域常量（与 SQLite JSON 字段对齐）。
// region 领域模型
package model

import "time"

type Todo struct {
	ID        int64
	ParentID  int64 `json:"parent_id,omitempty"`
	Title     string
	Detail    string
	Priority  int
	Done      bool
	DueAt     *time.Time // 开始
	EndAt     *time.Time `json:"end_at,omitempty"`
	AllDay    bool       `json:"all_day,omitempty"`
	ItemColor string
	// ListBgColor：列表行/浮窗行背景，#RRGGBB 或空表示默认
	ListBgColor        string         `json:"list_bg_color,omitempty"`
	Recur              Recurrence     `json:"recurrence"`
	RecurEnd           RecurEndMode   `json:"recur_end,omitempty"`
	RecurUntil         *time.Time     `json:"recur_until,omitempty"`
	RecurTimesLeft     int            `json:"recur_times_left,omitempty"`
	ReminderKind       ReminderKind   `json:"reminder_kind,omitempty"`
	ReminderOffsetMins int            `json:"reminder_offset_mins,omitempty"`
	ReminderDesktop    bool           `json:"reminder_desktop,omitempty"`
	ReminderDialog     bool           `json:"reminder_dialog,omitempty"`
	ReminderRules      []ReminderRule `json:"reminder_rules,omitempty"`
	NextReminderAt     *time.Time     `json:"next_reminder_at,omitempty"`
	SourceRecurringID  int64          `json:"source_recurring_id,omitempty"`
	SourceRecurringAt  *time.Time     `json:"source_recurring_at,omitempty"`
	SourceHolidayKey   string         `json:"source_holiday_key,omitempty"`
	SourceHolidayDate  string         `json:"source_holiday_date,omitempty"`
	SourceHolidayName  string         `json:"source_holiday_name,omitempty"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type ReminderRule struct {
	ID         int64        `json:"id,omitempty"`
	TodoID     int64        `json:"todo_id,omitempty"`
	Kind       ReminderKind `json:"kind,omitempty"`
	OffsetMins int          `json:"offset_mins,omitempty"`
	Desktop    bool         `json:"desktop,omitempty"`
	Dialog     bool         `json:"dialog,omitempty"`
	Enabled    bool         `json:"enabled"`
	FiredAt    *time.Time   `json:"fired_at,omitempty"`
	NextAt     *time.Time   `json:"next_at,omitempty"`
}

// endregion 领域模型
