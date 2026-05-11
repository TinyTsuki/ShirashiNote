// region 日程：结束重复 / 提醒时刻
package model

import "time"

// RecurEndMode 结束重复方式（Recur 为 None 时忽略）
type RecurEndMode string

const (
	RecurEndNever RecurEndMode = "never"
	RecurEndUntil RecurEndMode = "until"
	RecurEndCount RecurEndMode = "count"
)

func (m RecurEndMode) Valid() bool {
	switch m {
	case RecurEndNever, RecurEndUntil, RecurEndCount, "":
		return true
	default:
		return false
	}
}

// ReminderKind 提醒相对时刻（RemindNone 表示不提醒）
type ReminderKind string

const (
	ReminderNone        ReminderKind = "none"
	ReminderBeforeStart ReminderKind = "before_start"
	ReminderAfterStart  ReminderKind = "after_start"
	ReminderBeforeEnd   ReminderKind = "before_end"
	ReminderAfterEnd    ReminderKind = "after_end"
)

func (k ReminderKind) Valid() bool {
	switch k {
	case ReminderNone, ReminderBeforeStart, ReminderAfterStart, ReminderBeforeEnd, ReminderAfterEnd:
		return true
	default:
		return false
	}
}

// ComputeNextReminderAt 根据开始/结束时刻与偏移计算下一次应付诸提醒的时间；不提醒返回 nil。偏移分钟数为非负，方向由 Kind 决定。
func ComputeNextReminderAt(t *Todo) *time.Time {
	if t.ReminderKind == ReminderNone || t.ReminderKind == "" || !t.ReminderKind.Valid() {
		return nil
	}
	m := t.ReminderOffsetMins
	if m < 0 {
		m = -m
	}
	mag := time.Duration(m) * time.Minute
	switch t.ReminderKind {
	case ReminderBeforeStart:
		if t.DueAt == nil {
			return nil
		}
		x := t.DueAt.Add(-mag)
		return &x
	case ReminderAfterStart:
		if t.DueAt == nil {
			return nil
		}
		x := t.DueAt.Add(mag)
		return &x
	case ReminderBeforeEnd:
		if t.EndAt == nil {
			return nil
		}
		x := t.EndAt.Add(-mag)
		return &x
	case ReminderAfterEnd:
		if t.EndAt == nil {
			return nil
		}
		x := t.EndAt.Add(mag)
		return &x
	default:
		return nil
	}
}

// ShouldStopRecurUntil 下一开始时间已超过「结束重复」截止日期（until 当天末）时应停止使用重复
func ShouldStopRecurUntil(t *Todo, nextStart time.Time) bool {
	if t.RecurEnd != RecurEndUntil || t.RecurUntil == nil {
		return false
	}
	untilDay := time.Date(t.RecurUntil.Year(), t.RecurUntil.Month(), t.RecurUntil.Day(), 23, 59, 59, 0, t.RecurUntil.Location())
	return nextStart.After(untilDay)
}

// endregion 日程：结束重复 / 提醒时刻
