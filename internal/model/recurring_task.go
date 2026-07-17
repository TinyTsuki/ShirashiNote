package model

import "time"

// RecurringTask 是按固定循环点生成普通待办的独立模板。
type RecurringTask struct {
	ID       int64
	Title    string
	Detail   string
	Priority int
	Enabled  bool
	// StartAt 仅作为循环日历锚点保留；生成待办的日期由相对偏移决定。
	StartAt             time.Time      `json:"start_at"`
	LegacyEndAt         *time.Time     `json:"end_at,omitempty"`
	EffectiveStartAt    *time.Time     `json:"effective_start_at,omitempty"`
	EffectiveEndAt      *time.Time     `json:"effective_end_at,omitempty"`
	TaskStartOffsetMins *int           `json:"task_start_offset_mins,omitempty"`
	TaskEndOffsetMins   *int           `json:"task_end_offset_mins,omitempty"`
	AllDay              bool           `json:"all_day,omitempty"`
	ItemColor           string         `json:"item_color,omitempty"`
	ListBgColor         string         `json:"list_bg_color,omitempty"`
	ReminderRules       []ReminderRule `json:"reminder_rules,omitempty"`
	Recurrence          Recurrence     `json:"recurrence"`
	RunTime             string         `json:"run_time"`
	RunWeekday          int            `json:"run_weekday,omitempty"`
	RunMonth            int            `json:"run_month,omitempty"`
	RunDay              int            `json:"run_day,omitempty"`
	RecurEnd            RecurEndMode   `json:"recur_end"`
	RecurUntil          *time.Time     `json:"recur_until,omitempty"`
	MaxOccurrences      int            `json:"max_occurrences,omitempty"`
	Occurrences         int            `json:"occurrences"`
	NextRunAt           *time.Time     `json:"next_run_at,omitempty"`
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// GeneratedRecurringTodoRange 以实际创建时间为基准计算普通待办的日期范围。
func GeneratedRecurringTodoRange(item RecurringTask, createdAt time.Time) (*time.Time, *time.Time) {
	var startAt, endAt *time.Time
	if item.TaskStartOffsetMins != nil {
		value := createdAt.Add(time.Duration(*item.TaskStartOffsetMins) * time.Minute)
		startAt = &value
	}
	if item.TaskEndOffsetMins != nil {
		value := createdAt.Add(time.Duration(*item.TaskEndOffsetMins) * time.Minute)
		endAt = &value
	}
	if item.AllDay {
		if startAt != nil {
			local := startAt.In(time.Local)
			value := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, local.Location())
			startAt = &value
		}
		if endAt != nil {
			local := endAt.In(time.Local)
			value := time.Date(local.Year(), local.Month(), local.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), local.Location())
			endAt = &value
		}
	}
	return startAt, endAt
}
