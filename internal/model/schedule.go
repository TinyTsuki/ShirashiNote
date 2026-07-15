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
	rule := ReminderRule{
		Kind:       t.ReminderKind,
		OffsetMins: t.ReminderOffsetMins,
		Desktop:    t.ReminderDesktop,
		Dialog:     t.ReminderDialog,
		Enabled:    true,
	}
	return ComputeReminderRuleNextAt(t, rule)
}

func NormalizeReminderRules(t *Todo) []ReminderRule {
	if t == nil {
		return nil
	}
	rules := make([]ReminderRule, 0, len(t.ReminderRules)+1)
	for _, r := range t.ReminderRules {
		if r.Kind == "" || r.Kind == ReminderNone || !r.Kind.Valid() {
			continue
		}
		if r.OffsetMins < 0 {
			r.OffsetMins = -r.OffsetMins
		}
		if !r.Desktop && !r.Dialog {
			r.Desktop = true
		}
		r.TodoID = t.ID
		if r.Enabled {
			r.FiredAt = nil
		}
		r.NextAt = ComputeReminderRuleNextAt(t, r)
		rules = append(rules, r)
	}
	if len(rules) == 0 && t.ReminderKind != "" && t.ReminderKind != ReminderNone && t.ReminderKind.Valid() {
		r := ReminderRule{
			Kind:       t.ReminderKind,
			OffsetMins: t.ReminderOffsetMins,
			Desktop:    t.ReminderDesktop,
			Dialog:     t.ReminderDialog,
			TodoID:     t.ID,
			Enabled:    true,
		}
		if r.OffsetMins < 0 {
			r.OffsetMins = -r.OffsetMins
		}
		if !r.Desktop && !r.Dialog {
			r.Desktop = true
		}
		r.NextAt = ComputeReminderRuleNextAt(t, r)
		rules = append(rules, r)
	}
	return rules
}

func ComputeReminderRuleNextAt(t *Todo, r ReminderRule) *time.Time {
	if t == nil || !r.Enabled || r.Kind == ReminderNone || r.Kind == "" || !r.Kind.Valid() {
		return nil
	}
	m := r.OffsetMins
	if m < 0 {
		m = -m
	}
	mag := time.Duration(m) * time.Minute
	switch r.Kind {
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

func ComputeNextReminderRuleAfter(t *Todo, r ReminderRule, now time.Time) *time.Time {
	if t == nil || t.Recur == RecurNone || !t.Recur.Valid() {
		return nil
	}
	if t.RecurEnd == RecurEndCount && t.RecurTimesLeft <= 0 {
		return nil
	}
	if r.Kind == "" || r.Kind == ReminderNone || !r.Kind.Valid() {
		return nil
	}
	m := r.OffsetMins
	if m < 0 {
		m = -m
	}
	mag := time.Duration(m) * time.Minute
	candidate := func(start time.Time) *time.Time {
		var anchor time.Time
		switch r.Kind {
		case ReminderBeforeStart, ReminderAfterStart:
			anchor = start
		case ReminderBeforeEnd, ReminderAfterEnd:
			if t.EndAt == nil {
				return nil
			}
			if t.DueAt != nil {
				anchor = start.Add(t.EndAt.Sub(*t.DueAt))
			} else {
				anchor = start
			}
		default:
			return nil
		}
		if r.Kind == ReminderBeforeStart || r.Kind == ReminderBeforeEnd {
			x := anchor.Add(-mag)
			return &x
		}
		x := anchor.Add(mag)
		return &x
	}
	base := t.DueAt
	if base == nil && (r.Kind == ReminderBeforeEnd || r.Kind == ReminderAfterEnd) {
		base = t.EndAt
	}
	if base == nil {
		return nil
	}
	ref := now
	if r.Kind == ReminderBeforeStart || r.Kind == ReminderBeforeEnd {
		ref = ref.Add(mag)
	} else {
		ref = ref.Add(-mag)
	}
	for i := 0; i < 10000; i++ {
		start := NextDueAfter(*base, t.Recur, ref)
		if ShouldStopRecurUntil(t, start) {
			return nil
		}
		next := candidate(start)
		if next != nil && next.After(now) {
			return next
		}
		ref = start.Add(time.Second)
	}
	return nil
}

func SyncReminderRules(t *Todo) {
	rules := NormalizeReminderRules(t)
	t.ReminderRules = rules
	if len(rules) == 0 {
		t.ReminderKind = ReminderNone
		t.ReminderOffsetMins = 0
		t.NextReminderAt = nil
		return
	}
	first := rules[0]
	t.ReminderKind = first.Kind
	t.ReminderOffsetMins = first.OffsetMins
	t.ReminderDesktop = first.Desktop
	t.ReminderDialog = first.Dialog
	var earliest *time.Time
	for _, r := range rules {
		if r.NextAt == nil {
			continue
		}
		if earliest == nil || r.NextAt.Before(*earliest) {
			x := *r.NextAt
			earliest = &x
		}
	}
	t.NextReminderAt = earliest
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
