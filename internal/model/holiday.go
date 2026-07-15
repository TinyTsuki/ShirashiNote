package model

import "time"

const (
	HolidayDeliveryNotify     = "notify"
	HolidayDeliveryCreateTodo = "create_todo"
)

// HolidayEvent 是已归一化并持久化的单次节日日历事件。
type HolidayEvent struct {
	OccurrenceKey   string                `json:"occurrence_key"`
	EventKey        string                `json:"event_key"`
	Year            int                   `json:"year"`
	Date            string                `json:"date"`
	Name            string                `json:"name"`
	Kind            string                `json:"kind"`
	Holiday         bool                  `json:"holiday"`
	Workday         bool                  `json:"workday"`
	Lunar           string                `json:"lunar"`
	ReminderEnabled bool                  `json:"reminder_enabled"`
	ReminderRules   []HolidayReminderRule `json:"reminder_rules,omitempty"`
}

// HolidayReminderRule 描述相对节日日期的一个提醒点及其独立动作。
type HolidayReminderRule struct {
	ID         int64  `json:"id,omitempty"`
	EventKey   string `json:"event_key,omitempty"`
	OffsetDays int    `json:"offset_days"`
	TimeOfDay  string `json:"time_of_day"`
	Notify     bool   `json:"notify"`
	CreateTodo bool   `json:"create_todo"`
	Enabled    bool   `json:"enabled"`
}

type HolidayReminderSetting struct {
	EventKey string                `json:"event_key"`
	Enabled  bool                  `json:"enabled"`
	Rules    []HolidayReminderRule `json:"rules,omitempty"`
}

type HolidayDueAction struct {
	RuleID     int64        `json:"rule_id"`
	Event      HolidayEvent `json:"event"`
	FireAt     time.Time    `json:"fire_at"`
	Notify     bool         `json:"notify"`
	CreateTodo bool         `json:"create_todo"`
}

type CalendarSyncState struct {
	Year             int
	LastAttemptMonth string
	LastSuccessAt    *time.Time
	PublicSource     string
	Warning          string
}
