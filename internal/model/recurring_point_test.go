package model

import (
	"testing"
	"time"
)

func TestFirstRecurringRunUsesIndependentDailyTime(t *testing.T) {
	start := time.Date(2026, 7, 17, 14, 0, 0, 0, time.Local)
	item := RecurringTask{StartAt: start, Recurrence: RecurDaily, RunTime: "09:30"}

	got := FirstRecurringRun(item)
	want := time.Date(2026, 7, 17, 9, 30, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("FirstRecurringRun = %v, want %v", got, want)
	}
}

func TestFirstRecurringRunUsesWeeklyPoint(t *testing.T) {
	start := time.Date(2026, 7, 15, 10, 0, 0, 0, time.Local) // Wednesday
	item := RecurringTask{StartAt: start, Recurrence: RecurWeekly, RunTime: "08:15", RunWeekday: 2}

	got := FirstRecurringRun(item)
	want := time.Date(2026, 7, 14, 8, 15, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("FirstRecurringRun = %v, want %v", got, want)
	}
}

func TestNextRecurringRunClampsMonthlyDay(t *testing.T) {
	item := RecurringTask{
		StartAt:    time.Date(2026, 8, 1, 0, 0, 0, 0, time.Local),
		Recurrence: RecurMonthly,
		RunTime:    "09:00",
		RunDay:     31,
	}

	got := NextRecurringRunAfter(item, time.Date(2026, 8, 31, 9, 0, 0, 0, time.Local))
	want := time.Date(2026, 9, 30, 9, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("NextRecurringRunAfter = %v, want %v", got, want)
	}
}

func TestFirstRecurringRunClampsLeapDay(t *testing.T) {
	item := RecurringTask{
		StartAt:    time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local),
		Recurrence: RecurYearly,
		RunTime:    "07:45",
		RunMonth:   2,
		RunDay:     29,
	}

	got := FirstRecurringRun(item)
	want := time.Date(2027, 2, 28, 7, 45, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("FirstRecurringRun = %v, want %v", got, want)
	}
}
