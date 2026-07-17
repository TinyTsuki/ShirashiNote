package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/storage"
)

func TestBackupRoundTripIncludesRecurringTasks(t *testing.T) {
	ctx := context.Background()
	source, err := storage.Open(filepath.Join(t.TempDir(), "source.db"))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 7, 15, 8, 0, 0, 0, time.Local)
	effectiveEnd := start.AddDate(0, 2, 0)
	startOffset, endOffset := 15, 75
	if _, err := source.InsertRecurringTask(ctx, model.RecurringTask{
		Title: "每日回顾", Enabled: true, StartAt: start,
		EffectiveEndAt: &effectiveEnd, TaskStartOffsetMins: &startOffset, TaskEndOffsetMins: &endOffset,
		Recurrence: model.RecurDaily, RunTime: "06:45", RunWeekday: 3, RunMonth: 7, RunDay: 15, RecurEnd: model.RecurEndNever,
		ReminderRules: []model.ReminderRule{{
			Kind: model.ReminderBeforeStart, OffsetMins: 30,
			Desktop: true, Dialog: true, Enabled: true,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	data, err := Marshal(ctx, source)
	source.Close()
	if err != nil {
		t.Fatal(err)
	}
	var file File
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.RecurringTasks) != 1 {
		t.Fatalf("exported recurring tasks = %d, want 1", len(file.RecurringTasks))
	}
	if file.Schema != 14 {
		t.Fatalf("backup schema = %d, want 14", file.Schema)
	}

	target, err := storage.Open(filepath.Join(t.TempDir(), "target.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	if _, err := ImportReader(ctx, target, bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	items, err := target.ListRecurringTasks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Title != "每日回顾" || len(items[0].ReminderRules) != 1 {
		t.Fatalf("imported recurring tasks = %#v", items)
	}
	if items[0].RunTime != "06:45" || items[0].RunWeekday != 3 || items[0].RunMonth != 7 || items[0].RunDay != 15 {
		t.Fatalf("imported recurring point = %#v", items[0])
	}
	if items[0].EffectiveEndAt == nil || items[0].TaskStartOffsetMins == nil || *items[0].TaskStartOffsetMins != 15 || items[0].TaskEndOffsetMins == nil || *items[0].TaskEndOffsetMins != 75 {
		t.Fatalf("imported recurring schedule = %#v", items[0])
	}
	if rule := items[0].ReminderRules[0]; rule.Kind != model.ReminderBeforeStart || rule.OffsetMins != 30 || !rule.Desktop || !rule.Dialog {
		t.Fatalf("imported recurring reminder = %#v", rule)
	}
}

func TestImportSchema13MigratesRecurringAbsoluteRangeToOffsets(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 7, 18, 10, 0, 0, 0, time.Local)
	end := start.Add(90 * time.Minute)
	until := time.Date(2026, 12, 31, 23, 59, 0, 0, time.Local)
	data, err := json.Marshal(File{Schema: 13, Settings: model.DefaultSettings(), RecurringTasks: []model.RecurringTask{{
		Title: "旧循环", Enabled: true, StartAt: start, LegacyEndAt: &end,
		Recurrence: model.RecurDaily, RunTime: "09:00", RecurEnd: model.RecurEndUntil, RecurUntil: &until,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.Open(filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := ImportReader(ctx, store, bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	items, err := store.ListRecurringTasks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %#v", items)
	}
	item := items[0]
	if item.TaskStartOffsetMins == nil || *item.TaskStartOffsetMins != 60 || item.TaskEndOffsetMins == nil || *item.TaskEndOffsetMins != 150 {
		t.Fatalf("migrated offsets = %#v", item)
	}
	if item.EffectiveEndAt == nil || !item.EffectiveEndAt.Equal(until) || item.RecurUntil != nil || item.LegacyEndAt != nil {
		t.Fatalf("migrated effective range = %#v", item)
	}
}
