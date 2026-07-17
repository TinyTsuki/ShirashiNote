package model

import "time"

// RecurringOccurrencePreview 描述循环点以及该次生成待办的实际日期范围。
type RecurringOccurrencePreview struct {
	RunAt   time.Time  `json:"run_at"`
	StartAt *time.Time `json:"start_at,omitempty"`
	EndAt   *time.Time `json:"end_at,omitempty"`
}

// PreviewRecurringOccurrences 从模板当前的下一循环点开始预览，不改变持久化状态。
func PreviewRecurringOccurrences(item RecurringTask, limit int) []RecurringOccurrencePreview {
	if limit < 1 || item.NextRunAt == nil {
		return nil
	}
	limit = min(limit, 12)
	runAt := *item.NextRunAt
	out := make([]RecurringOccurrencePreview, 0, limit)
	for len(out) < limit && recurringOccurrenceAllowed(item, runAt, item.Occurrences+len(out)) {
		startAt, endAt := GeneratedRecurringTodoRange(item, runAt)
		out = append(out, RecurringOccurrencePreview{RunAt: runAt, StartAt: startAt, EndAt: endAt})
		runAt = NextRecurringRunAfter(item, runAt)
	}
	return out
}

func recurringOccurrenceAllowed(item RecurringTask, runAt time.Time, completed int) bool {
	if item.EffectiveStartAt != nil && runAt.Before(*item.EffectiveStartAt) {
		return false
	}
	if item.EffectiveEndAt != nil && runAt.After(*item.EffectiveEndAt) {
		return false
	}
	if item.RecurEnd == RecurEndCount && item.MaxOccurrences > 0 && completed >= item.MaxOccurrences {
		return false
	}
	if item.RecurEnd != RecurEndUntil || item.RecurUntil == nil {
		return true
	}
	until := item.RecurUntil.In(time.Local)
	localRun := runAt.In(time.Local)
	endOfDay := time.Date(until.Year(), until.Month(), until.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), time.Local)
	return !localRun.After(endOfDay)
}
