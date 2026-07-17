package model

import "time"

// RecurringTask 是按固定循环点生成普通待办的独立模板。
type RecurringTask struct {
	ID             int64
	Title          string
	Detail         string
	Priority       int
	Enabled        bool
	StartAt        time.Time      `json:"start_at"`
	EndAt          *time.Time     `json:"end_at,omitempty"`
	AllDay         bool           `json:"all_day,omitempty"`
	ItemColor      string         `json:"item_color,omitempty"`
	ListBgColor    string         `json:"list_bg_color,omitempty"`
	ReminderRules  []ReminderRule `json:"reminder_rules,omitempty"`
	Recurrence     Recurrence     `json:"recurrence"`
	RunTime        string         `json:"run_time"`
	RunWeekday     int            `json:"run_weekday,omitempty"`
	RunMonth       int            `json:"run_month,omitempty"`
	RunDay         int            `json:"run_day,omitempty"`
	RecurEnd       RecurEndMode   `json:"recur_end"`
	RecurUntil     *time.Time     `json:"recur_until,omitempty"`
	MaxOccurrences int            `json:"max_occurrences,omitempty"`
	Occurrences    int            `json:"occurrences"`
	NextRunAt      *time.Time     `json:"next_run_at,omitempty"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (r RecurringTask) Duration() time.Duration {
	if r.EndAt == nil || r.EndAt.Before(r.StartAt) {
		return 0
	}
	return r.EndAt.Sub(r.StartAt)
}
