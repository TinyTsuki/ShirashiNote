package model

import (
	"sort"
	"time"
)

const (
	HolidayDeliveryNotify     = "notify"
	HolidayDeliveryCreateTodo = "create_todo"
	HolidayYearModeAll        = "all"
	HolidayYearModeOnly       = "only"
	HolidayYearModeFuture     = "future"
	HolidayYearModeSelected   = "selected"
)

// HolidayEvent 是已归一化并持久化的单次节日日历事件。
type HolidayEvent struct {
	OccurrenceKey     string                `json:"occurrence_key"`
	EventKey          string                `json:"event_key"`
	Year              int                   `json:"year"`
	Date              string                `json:"date"`
	Name              string                `json:"name"`
	Kind              string                `json:"kind"`
	Holiday           bool                  `json:"holiday"`
	Workday           bool                  `json:"workday"`
	Lunar             string                `json:"lunar"`
	ReminderEnabled   bool                  `json:"reminder_enabled"`
	ReminderRules     []HolidayReminderRule `json:"reminder_rules,omitempty"`
	ReminderYearMode  string                `json:"reminder_year_mode,omitempty"`
	ReminderYearStart int                   `json:"reminder_year_start,omitempty"`
	ReminderYearCount int                   `json:"reminder_year_count,omitempty"`
	ReminderYears     []int                 `json:"reminder_years,omitempty"`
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
	EventKey  string                `json:"event_key"`
	Enabled   bool                  `json:"enabled"`
	YearMode  string                `json:"year_mode,omitempty"`
	YearStart int                   `json:"year_start,omitempty"`
	YearCount int                   `json:"year_count,omitempty"`
	Years     []int                 `json:"years,omitempty"`
	Rules     []HolidayReminderRule `json:"rules,omitempty"`
}

func NormalizeHolidayYearMode(value string) string {
	switch value {
	case HolidayYearModeOnly, HolidayYearModeFuture, HolidayYearModeSelected:
		return value
	default:
		return HolidayYearModeAll
	}
}

func NormalizeHolidayYears(years []int) []int {
	seen := make(map[int]struct{}, len(years))
	for _, year := range years {
		if year >= 1900 && year <= 2100 {
			seen[year] = struct{}{}
		}
	}
	out := make([]int, 0, len(seen))
	for year := range seen {
		out = append(out, year)
	}
	sort.Ints(out)
	return out
}

func (s HolidayReminderSetting) AppliesToYear(year int) bool {
	switch NormalizeHolidayYearMode(s.YearMode) {
	case HolidayYearModeOnly:
		return year == s.YearStart
	case HolidayYearModeFuture:
		return s.YearCount > 0 && year >= s.YearStart && year < s.YearStart+s.YearCount
	case HolidayYearModeSelected:
		for _, candidate := range s.Years {
			if candidate == year {
				return true
			}
		}
		return false
	default:
		return true
	}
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
