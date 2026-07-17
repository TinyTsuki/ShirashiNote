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
	if _, err := source.InsertRecurringTask(ctx, model.RecurringTask{
		Title: "每日回顾", Enabled: true, StartAt: start,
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
	if rule := items[0].ReminderRules[0]; rule.Kind != model.ReminderBeforeStart || rule.OffsetMins != 30 || !rule.Desktop || !rule.Dialog {
		t.Fatalf("imported recurring reminder = %#v", rule)
	}
}
