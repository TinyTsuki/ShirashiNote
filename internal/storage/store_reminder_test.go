package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"vanilla.xin/shirashi/internal/model"
)

func TestOpenMigratesReminderStateColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
CREATE TABLE settings (k TEXT PRIMARY KEY, v TEXT NOT NULL);
INSERT INTO settings(k, v) VALUES('schema_version', '5');
CREATE TABLE todos (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title TEXT NOT NULL,
  detail TEXT NOT NULL DEFAULT '',
  priority INTEGER NOT NULL DEFAULT 0,
  done INTEGER NOT NULL DEFAULT 0,
  due_at TEXT,
  item_color TEXT NOT NULL DEFAULT '',
  list_bg_color TEXT NOT NULL DEFAULT '',
  recurrence TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE todo_reminders (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  todo_id INTEGER NOT NULL REFERENCES todos(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  offset_mins INTEGER NOT NULL DEFAULT 0,
  desktop INTEGER NOT NULL DEFAULT 1,
  dialog INTEGER NOT NULL DEFAULT 0,
  next_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE recurring_tasks (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title TEXT NOT NULL,
  detail TEXT NOT NULL DEFAULT '',
  priority INTEGER NOT NULL DEFAULT 1,
  enabled INTEGER NOT NULL DEFAULT 1,
  start_at TEXT NOT NULL,
  end_at TEXT,
  all_day INTEGER NOT NULL DEFAULT 0,
  item_color TEXT NOT NULL DEFAULT '',
  list_bg_color TEXT NOT NULL DEFAULT '',
  recurrence TEXT NOT NULL,
  recur_end_mode TEXT NOT NULL DEFAULT 'never',
  recur_until TEXT,
  max_occurrences INTEGER NOT NULL DEFAULT 0,
  occurrences INTEGER NOT NULL DEFAULT 0,
  next_run_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
INSERT INTO todos(id, title, due_at, created_at, updated_at)
VALUES(1, 'legacy', '2026-07-16T09:00:00Z', '2026-07-15T09:00:00Z', '2026-07-15T09:00:00Z');
INSERT INTO todo_reminders(id, todo_id, kind, offset_mins, desktop, dialog, next_at, created_at, updated_at)
VALUES(3, 1, 'before_start', 15, 1, 0, '2026-07-16T08:45:00Z', '2026-07-15T09:00:00Z', '2026-07-15T09:00:00Z');
`)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	var version string
	if err := store.db.QueryRow(`SELECT v FROM settings WHERE k='schema_version'`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != "14" {
		t.Fatalf("schema_version = %q, want 14", version)
	}
	var enabled int
	var firedAt sql.NullString
	if err := store.db.QueryRow(`SELECT enabled, fired_at FROM todo_reminders WHERE id=3`).Scan(&enabled, &firedAt); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 || firedAt.Valid {
		t.Fatalf("migrated state = enabled:%d fired_at:%v", enabled, firedAt)
	}
	for _, column := range []string{"run_time", "run_weekday", "run_month", "run_day"} {
		var count int
		if err := store.db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('recurring_tasks') WHERE name=?`, column).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("recurring column %q count = %d, want 1", column, count)
		}
	}
}

func TestMarkReminderRuleFiredKeepsAndDisablesRecord(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "reminder.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	due := time.Now().Add(-time.Minute).Truncate(time.Second)
	id, err := store.InsertTodo(ctx, model.Todo{
		Title: "keep reminder",
		DueAt: &due,
		ReminderRules: []model.ReminderRule{{
			Kind:    model.ReminderAfterStart,
			Desktop: true,
			Enabled: true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	dueRules, err := store.DueReminderRules(ctx, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(dueRules) != 1 {
		t.Fatalf("len(dueRules) = %d, want 1", len(dueRules))
	}
	firedAt := time.Now().Truncate(time.Second)
	if err := store.MarkReminderRuleFired(ctx, dueRules[0].Todo, dueRules[0].Rule, firedAt); err != nil {
		t.Fatal(err)
	}

	todo, err := store.GetTodo(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(todo.ReminderRules) != 1 {
		t.Fatalf("len(ReminderRules) = %d, want retained row", len(todo.ReminderRules))
	}
	rule := todo.ReminderRules[0]
	if rule.Enabled || rule.FiredAt == nil || !rule.FiredAt.Equal(firedAt) || rule.NextAt != nil {
		t.Fatalf("rule after fire = %+v", rule)
	}
	dueRules, err = store.DueReminderRules(ctx, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(dueRules) != 0 {
		t.Fatalf("disabled reminder returned as due: %+v", dueRules)
	}
}
