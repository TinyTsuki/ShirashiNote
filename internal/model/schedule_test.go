package model

import (
	"testing"
	"time"
)

func TestNormalizeReminderRulesKeepsFiredRuleDisabled(t *testing.T) {
	due := time.Date(2026, 7, 16, 9, 0, 0, 0, time.Local)
	fired := due.Add(-15 * time.Minute)
	todo := Todo{
		ID:    7,
		DueAt: &due,
		ReminderRules: []ReminderRule{{
			ID:         11,
			Kind:       ReminderBeforeStart,
			OffsetMins: 15,
			Desktop:    true,
			Enabled:    false,
			FiredAt:    &fired,
			NextAt:     &fired,
		}},
	}

	rules := NormalizeReminderRules(&todo)

	if len(rules) != 1 {
		t.Fatalf("len(rules) = %d, want 1", len(rules))
	}
	if rules[0].Enabled {
		t.Fatal("fired reminder was re-enabled")
	}
	if rules[0].FiredAt == nil || !rules[0].FiredAt.Equal(fired) {
		t.Fatalf("FiredAt = %v, want %v", rules[0].FiredAt, fired)
	}
	if rules[0].NextAt != nil {
		t.Fatalf("NextAt = %v, want nil", rules[0].NextAt)
	}
}

func TestNormalizeReminderRulesReenableClearsFiredState(t *testing.T) {
	due := time.Date(2026, 7, 16, 9, 0, 0, 0, time.Local)
	fired := due.Add(-time.Hour)
	todo := Todo{
		ID:    7,
		DueAt: &due,
		ReminderRules: []ReminderRule{{
			ID:         11,
			Kind:       ReminderBeforeStart,
			OffsetMins: 15,
			Desktop:    true,
			Enabled:    true,
			FiredAt:    &fired,
		}},
	}

	rules := NormalizeReminderRules(&todo)

	if rules[0].FiredAt != nil {
		t.Fatalf("FiredAt = %v, want nil", rules[0].FiredAt)
	}
	want := due.Add(-15 * time.Minute)
	if rules[0].NextAt == nil || !rules[0].NextAt.Equal(want) {
		t.Fatalf("NextAt = %v, want %v", rules[0].NextAt, want)
	}
}

func TestNormalizeReminderRulesLegacyFallbackIsEnabled(t *testing.T) {
	due := time.Date(2026, 7, 16, 9, 0, 0, 0, time.Local)
	todo := Todo{
		ID:                 7,
		DueAt:              &due,
		ReminderKind:       ReminderAfterStart,
		ReminderOffsetMins: 5,
		ReminderDesktop:    true,
	}

	rules := NormalizeReminderRules(&todo)

	if len(rules) != 1 || !rules[0].Enabled {
		t.Fatalf("rules = %+v, want one enabled legacy rule", rules)
	}
}
