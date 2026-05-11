package model

import "time"

// AfterReminderFired 在一条提醒已触发后更新日程：非重复则清除提醒字段；重复则推进开始/结束时间或结束重复。
func AfterReminderFired(td Todo, now time.Time) Todo {
	out := td
	if td.Recur == RecurNone || !td.Recur.Valid() {
		out.ReminderKind = ReminderNone
		out.ReminderOffsetMins = 0
		out.NextReminderAt = nil
		return out
	}

	if td.DueAt == nil {
		out.NextReminderAt = ComputeNextReminderAt(&out)
		return out
	}

	if td.RecurEnd == RecurEndCount && td.RecurTimesLeft <= 1 {
		out.Recur = RecurNone
		out.RecurEnd = RecurEndNever
		out.RecurTimesLeft = 0
		out.ReminderKind = ReminderNone
		out.ReminderOffsetMins = 0
		out.NextReminderAt = nil
		return out
	}

	next := NextDueAfter(*td.DueAt, td.Recur, now)
	if ShouldStopRecurUntil(&td, next) {
		out.Recur = RecurNone
		out.RecurEnd = RecurEndNever
		out.RecurTimesLeft = 0
		out.ReminderKind = ReminderNone
		out.ReminderOffsetMins = 0
		out.NextReminderAt = nil
		return out
	}

	var dur time.Duration
	if td.EndAt != nil && td.DueAt != nil {
		dur = td.EndAt.Sub(*td.DueAt)
	}
	out.DueAt = &next
	if dur > 0 {
		e := next.Add(dur)
		out.EndAt = &e
	}
	if td.RecurEnd == RecurEndCount && td.RecurTimesLeft > 0 {
		out.RecurTimesLeft = td.RecurTimesLeft - 1
	}
	out.NextReminderAt = ComputeNextReminderAt(&out)
	return out
}

// SyncNextReminderAt 写入/更新前根据当前字段重算 next 提醒时刻
func SyncNextReminderAt(t *Todo) {
	t.NextReminderAt = ComputeNextReminderAt(t)
}
