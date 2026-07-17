package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"vanilla.xin/shirashi/internal/model"
)

func TestGenerateDueRecurringCreatesTaggedTodoOnce(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "recurring.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	now := time.Date(2026, 7, 15, 9, 30, 0, 0, time.Local)
	end := now.Add(45 * time.Minute)
	template := model.RecurringTask{
		Title: "晨会", Detail: "同步 **进度**", Priority: 2, Enabled: true,
		StartAt: now.Add(-time.Minute), EndAt: &end, Recurrence: model.RecurDaily,
		RecurEnd: model.RecurEndNever, ItemColor: "#EC407A",
		ReminderRules: []model.ReminderRule{{
			Kind: model.ReminderAfterStart, OffsetMins: 10,
			Desktop: true, Dialog: true, Enabled: true,
		}},
	}
	id, err := store.InsertRecurringTask(ctx, template)
	if err != nil {
		t.Fatal(err)
	}
	generated, err := store.GenerateDueRecurringTasks(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if generated != 1 {
		t.Fatalf("generated = %d, want 1", generated)
	}
	todos, err := store.ListTodos(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 || todos[0].SourceRecurringID != id {
		t.Fatalf("generated todos = %#v, want source recurring id %d", todos, id)
	}
	if todos[0].DueAt == nil || !todos[0].DueAt.Equal(template.StartAt) {
		t.Fatalf("generated due = %v, want %v", todos[0].DueAt, template.StartAt)
	}
	if todos[0].EndAt == nil || todos[0].EndAt.Sub(*todos[0].DueAt) != 46*time.Minute {
		t.Fatalf("generated duration = %v, want 46m", todos[0].EndAt.Sub(*todos[0].DueAt))
	}
	if len(todos[0].ReminderRules) != 1 || todos[0].ReminderRules[0].Kind != model.ReminderAfterStart || todos[0].ReminderRules[0].NextAt == nil {
		t.Fatalf("generated reminders = %#v, want copied active rule", todos[0].ReminderRules)
	}
	wantReminderAt := template.StartAt.Add(10 * time.Minute)
	if !todos[0].ReminderRules[0].NextAt.Equal(wantReminderAt) {
		t.Fatalf("generated reminder at = %v, want %v", todos[0].ReminderRules[0].NextAt, wantReminderAt)
	}

	generated, err = store.GenerateDueRecurringTasks(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if generated != 0 {
		t.Fatalf("second generated = %d, want 0", generated)
	}
	saved, err := store.GetRecurringTask(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if saved.NextRunAt == nil || !saved.NextRunAt.After(now) || saved.Occurrences != 1 {
		t.Fatalf("saved recurring state = %#v", saved)
	}
	if len(saved.ReminderRules) != 1 || saved.ReminderRules[0].FiredAt != nil || saved.ReminderRules[0].NextAt != nil {
		t.Fatalf("saved recurring reminder template = %#v", saved.ReminderRules)
	}
}

func TestRecurringPointPersistsSeparatelyFromDateRange(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "recurring-point.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	start := time.Date(2026, 7, 17, 14, 0, 0, 0, time.Local)
	id, err := store.InsertRecurringTask(ctx, model.RecurringTask{
		Title: "周报", Enabled: true, StartAt: start, Recurrence: model.RecurWeekly,
		RunTime: "08:30", RunWeekday: 1, RunMonth: 7, RunDay: 17, RecurEnd: model.RecurEndNever,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := store.GetRecurringTask(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.RunTime != "08:30" || got.RunWeekday != 1 || got.RunMonth != 7 || got.RunDay != 17 {
		t.Fatalf("recurring point = %#v", got)
	}
	if !got.StartAt.Equal(start) {
		t.Fatalf("StartAt = %v, want independent range start %v", got.StartAt, start)
	}
	firstRun := model.FirstRecurringRun(got)
	if generated, err := store.GenerateDueRecurringTasks(ctx, firstRun); err != nil || generated != 1 {
		t.Fatalf("GenerateDueRecurringTasks = %d, %v; want 1, nil", generated, err)
	}
	todos, err := store.ListTodos(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 || todos[0].DueAt == nil || !todos[0].DueAt.Equal(start) {
		t.Fatalf("generated task range start = %#v, want %v", todos, start)
	}
}

func TestGenerateDueRecurringDisablesCountLimitedTemplate(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "recurring-count.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	now := time.Date(2026, 7, 15, 10, 0, 0, 0, time.Local)
	id, err := store.InsertRecurringTask(ctx, model.RecurringTask{
		Title: "一次循环", Enabled: true, StartAt: now,
		Recurrence: model.RecurWeekly, RecurEnd: model.RecurEndCount, MaxOccurrences: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if generated, err := store.GenerateDueRecurringTasks(ctx, now); err != nil || generated != 1 {
		t.Fatalf("GenerateDueRecurringTasks = %d, %v", generated, err)
	}
	saved, err := store.GetRecurringTask(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Enabled || saved.Occurrences != 1 || saved.NextRunAt != nil {
		t.Fatalf("count-limited template state = %#v", saved)
	}
}

func TestGenerateDueRecurringTreatsUntilAsLocalCalendarDate(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "recurring-until.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	start := time.Date(2026, 7, 15, 8, 0, 0, 0, time.Local)
	until := time.Date(2026, 7, 15, 0, 0, 0, 0, time.Local)
	id, err := store.InsertRecurringTask(ctx, model.RecurringTask{
		Title: "截止当天仍生成", Enabled: true, StartAt: start,
		Recurrence: model.RecurDaily, RecurEnd: model.RecurEndUntil, RecurUntil: &until,
	})
	if err != nil {
		t.Fatal(err)
	}
	generated, err := store.GenerateDueRecurringTasks(ctx, start)
	if err != nil || generated != 1 {
		t.Fatalf("GenerateDueRecurringTasks = %d, %v; want 1, nil", generated, err)
	}
	item, err := store.GetRecurringTask(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if item.Enabled || item.NextRunAt != nil {
		t.Fatalf("until-limited template = %#v, want disabled after final local day", item)
	}
}
