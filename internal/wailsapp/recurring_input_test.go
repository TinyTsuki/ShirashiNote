package wailsapp

import (
	"testing"

	"vanilla.xin/shirashi/internal/model"
)

func TestRecurringTaskFromInputNormalizesReminderTemplate(t *testing.T) {
	startOffset := 0
	item, err := recurringTaskFromInput(RecurringTaskInput{
		Title: "每日回顾", Enabled: true, AnchorAt: "2026-07-16T09:00", TaskStartOffsetMins: &startOffset,
		Recurrence: "daily", RecurEnd: "never",
		ReminderRules: []ReminderRuleInput{{
			ID: 8, TodoID: 9, Kind: model.ReminderBeforeStart, OffsetMins: -15,
			Desktop: true, Enabled: true, FiredAt: "",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(item.ReminderRules) != 1 {
		t.Fatalf("ReminderRules = %#v", item.ReminderRules)
	}
	rule := item.ReminderRules[0]
	if rule.ID != 0 || rule.TodoID != 0 || rule.OffsetMins != 15 || rule.NextAt != nil || rule.FiredAt != nil {
		t.Fatalf("normalized reminder = %#v", rule)
	}
}

func TestRecurringTaskFromInputRequiresEndForEndReminder(t *testing.T) {
	startOffset := 0
	_, err := recurringTaskFromInput(RecurringTaskInput{
		Title: "每日回顾", Enabled: true, AnchorAt: "2026-07-16T09:00", TaskStartOffsetMins: &startOffset,
		Recurrence: "daily", RecurEnd: "never",
		ReminderRules: []ReminderRuleInput{{
			Kind: model.ReminderBeforeEnd, OffsetMins: 15, Desktop: true, Enabled: true,
		}},
	})
	if err == nil {
		t.Fatal("expected end-bound reminder validation error")
	}
}

func TestRecurringTaskFromInputSeparatesEffectiveRangeAndRelativeTaskRange(t *testing.T) {
	startOffset, endOffset := 15, 90
	item, err := recurringTaskFromInput(RecurringTaskInput{
		Title: "定时巡检", Enabled: true, AnchorAt: "2026-07-16T09:00",
		EffectiveStartAt: "2026-07-20T08:00", EffectiveEndAt: "2026-08-20T18:00",
		TaskStartOffsetMins: &startOffset, TaskEndOffsetMins: &endOffset,
		Recurrence: "weekly", RunTime: "09:30", RunWeekday: 1, RecurEnd: "never",
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.EffectiveStartAt == nil || item.EffectiveEndAt == nil || item.TaskStartOffsetMins == nil || item.TaskEndOffsetMins == nil {
		t.Fatalf("normalized recurring schedule = %#v", item)
	}
	if *item.TaskStartOffsetMins != 15 || *item.TaskEndOffsetMins != 90 {
		t.Fatalf("relative offsets = %v..%v", item.TaskStartOffsetMins, item.TaskEndOffsetMins)
	}
}
