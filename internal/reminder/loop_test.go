package reminder

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/storage"
)

type testNotifier struct {
	calls     int
	delivered bool
}

func (n *testNotifier) Notify(string, string, int64, bool, bool) bool {
	n.calls++
	return n.delivered
}

func TestTickMarksDeliveredReminderFiredAndDisabled(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(filepath.Join(t.TempDir(), "loop.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	due := time.Now().Add(-time.Minute).Truncate(time.Second)
	id, err := store.InsertTodo(ctx, model.Todo{
		Title: "deliver once",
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
	notifier := &testNotifier{delivered: true}
	loop := NewLoop(notifier, store, Policy{NotifyDesktop: true})

	loop.tick(ctx, time.Now())

	if notifier.calls != 1 {
		t.Fatalf("notification calls = %d, want 1", notifier.calls)
	}
	todo, err := store.GetTodo(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(todo.ReminderRules) != 1 {
		t.Fatalf("len(ReminderRules) = %d, want retained reminder", len(todo.ReminderRules))
	}
	if todo.ReminderRules[0].Enabled || todo.ReminderRules[0].FiredAt == nil {
		t.Fatalf("reminder after delivery = %+v", todo.ReminderRules[0])
	}
}

func TestTickLeavesFailedReminderEnabled(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(filepath.Join(t.TempDir(), "loop.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	due := time.Now().Add(-time.Minute).Truncate(time.Second)
	id, err := store.InsertTodo(ctx, model.Todo{
		Title: "retry later",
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
	loop := NewLoop(&testNotifier{delivered: false}, store, Policy{NotifyDesktop: true})

	loop.tick(ctx, time.Now())

	todo, err := store.GetTodo(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(todo.ReminderRules) != 1 || !todo.ReminderRules[0].Enabled || todo.ReminderRules[0].FiredAt != nil {
		t.Fatalf("failed reminder changed state: %+v", todo.ReminderRules)
	}
}
