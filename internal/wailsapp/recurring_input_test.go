package wailsapp

import (
	"testing"

	"vanilla.xin/shirashi/internal/model"
)

func TestRecurringTaskFromInputNormalizesReminderTemplate(t *testing.T) {
	item, err := recurringTaskFromInput(RecurringTaskInput{
		Title: "每日回顾", Enabled: true, StartAt: "2026-07-16T09:00",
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
	_, err := recurringTaskFromInput(RecurringTaskInput{
		Title: "每日回顾", Enabled: true, StartAt: "2026-07-16T09:00",
		Recurrence: "daily", RecurEnd: "never",
		ReminderRules: []ReminderRuleInput{{
			Kind: model.ReminderBeforeEnd, OffsetMins: 15, Desktop: true, Enabled: true,
		}},
	})
	if err == nil {
		t.Fatal("expected end-bound reminder validation error")
	}
}
