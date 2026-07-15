package wailsapp

import (
	"testing"

	"vanilla.xin/shirashi/internal/model"
)

func TestTodoFromInputAllowsDisabledReminderWithoutSchedule(t *testing.T) {
	_, err := todoFromInput(TodoInput{
		Title:        "keep disabled reminder",
		ReminderKind: string(model.ReminderBeforeStart),
		ReminderRules: []model.ReminderRule{{
			Kind:    model.ReminderBeforeStart,
			Desktop: true,
			Enabled: false,
		}},
	})

	if err != nil {
		t.Fatalf("todoFromInput() error = %v", err)
	}
}

func TestTodoFromInputStillRequiresScheduleForEnabledReminder(t *testing.T) {
	_, err := todoFromInput(TodoInput{
		Title:        "enabled reminder",
		ReminderKind: string(model.ReminderBeforeStart),
		ReminderRules: []model.ReminderRule{{
			Kind:    model.ReminderBeforeStart,
			Desktop: true,
			Enabled: true,
		}},
	})

	if err == nil {
		t.Fatal("todoFromInput() error = nil, want missing schedule error")
	}
}
