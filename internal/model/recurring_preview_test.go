package model

import (
	"testing"
	"time"
)

func TestPreviewRecurringOccurrencesUsesRelativeTaskRange(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*60*60)
	anchor := time.Date(2026, time.July, 17, 14, 0, 0, 0, loc)
	next := time.Date(2026, time.July, 20, 9, 30, 0, 0, loc)
	startOffset, endOffset := 30, 120
	item := RecurringTask{
		StartAt: anchor, TaskStartOffsetMins: &startOffset, TaskEndOffsetMins: &endOffset, Recurrence: RecurWeekly,
		RunTime: "09:30", RunWeekday: 1, RunMonth: 7, RunDay: 17,
		RecurEnd: RecurEndNever, NextRunAt: &next,
	}
	got := PreviewRecurringOccurrences(item, 3)
	if len(got) != 3 {
		t.Fatalf("preview count = %d, want 3", len(got))
	}
	if got[0].RunAt != next || got[0].StartAt == nil || got[0].StartAt.Sub(next) != 30*time.Minute || got[0].EndAt == nil || got[0].EndAt.Sub(*got[0].StartAt) != 90*time.Minute {
		t.Fatalf("first preview = %+v", got[0])
	}
	if got[1].RunAt.Day() != 27 || got[1].StartAt == nil || got[1].StartAt.Day() != 27 {
		t.Fatalf("second preview = %+v", got[1])
	}
}

func TestGeneratedRecurringTodoRangeUsesActualCreationTimeAndAllDayBounds(t *testing.T) {
	created := time.Date(2026, time.July, 17, 9, 33, 0, 0, time.Local)
	startOffset, endOffset := 24*60, 48*60
	item := RecurringTask{AllDay: true, TaskStartOffsetMins: &startOffset, TaskEndOffsetMins: &endOffset}

	start, end := GeneratedRecurringTodoRange(item, created)
	wantStart := time.Date(2026, time.July, 18, 0, 0, 0, 0, time.Local)
	wantEnd := time.Date(2026, time.July, 19, 23, 59, 59, int(time.Second-time.Nanosecond), time.Local)
	if start == nil || !start.Equal(wantStart) || end == nil || !end.Equal(wantEnd) {
		t.Fatalf("generated range = %v..%v, want %v..%v", start, end, wantStart, wantEnd)
	}
}

func TestRecurringOccurrenceAllowedHonoursOptionalEffectiveRange(t *testing.T) {
	start := time.Date(2026, time.July, 20, 9, 0, 0, 0, time.Local)
	end := time.Date(2026, time.July, 22, 18, 0, 0, 0, time.Local)
	item := RecurringTask{EffectiveStartAt: &start, EffectiveEndAt: &end, RecurEnd: RecurEndNever}
	if recurringOccurrenceAllowed(item, start.Add(-time.Minute), 0) {
		t.Fatal("run before effective start should be rejected")
	}
	if !recurringOccurrenceAllowed(item, start, 0) {
		t.Fatal("run at effective start should be allowed")
	}
	if recurringOccurrenceAllowed(item, end.Add(time.Minute), 0) {
		t.Fatal("run after effective end should be rejected")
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
