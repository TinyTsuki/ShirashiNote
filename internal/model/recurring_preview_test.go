package model

import (
	"testing"
	"time"
)

func TestPreviewRecurringOccurrencesUsesCyclePointAndTaskRange(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*60*60)
	start := time.Date(2026, time.July, 17, 14, 0, 0, 0, loc)
	end := start.Add(90 * time.Minute)
	next := time.Date(2026, time.July, 20, 9, 30, 0, 0, loc)
	item := RecurringTask{
		StartAt: start, EndAt: &end, Recurrence: RecurWeekly,
		RunTime: "09:30", RunWeekday: 1, RunMonth: 7, RunDay: 17,
		RecurEnd: RecurEndNever, NextRunAt: &next,
	}
	got := PreviewRecurringOccurrences(item, 3)
	if len(got) != 3 {
		t.Fatalf("preview count = %d, want 3", len(got))
	}
	if got[0].RunAt != next || got[0].StartAt.Hour() != 14 || got[0].EndAt == nil || got[0].EndAt.Sub(got[0].StartAt) != 90*time.Minute {
		t.Fatalf("first preview = %+v", got[0])
	}
	if got[1].RunAt.Day() != 27 || got[1].StartAt.Day() != 31 {
		t.Fatalf("second preview = %+v", got[1])
	}
}

func TestPreviewRecurringOccurrencesHonoursRemainingCount(t *testing.T) {
	start := time.Date(2026, time.July, 17, 9, 0, 0, 0, time.Local)
	next := start
	item := RecurringTask{
		StartAt: start, Recurrence: RecurDaily, RunTime: "09:00",
		RunWeekday: 5, RunMonth: 7, RunDay: 17, RecurEnd: RecurEndCount,
		MaxOccurrences: 4, Occurrences: 3, NextRunAt: &next,
	}
	got := PreviewRecurringOccurrences(item, 5)
	if len(got) != 1 {
		t.Fatalf("remaining preview count = %d, want 1", len(got))
	}
}
