package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/storage"
)

func TestImportSchema6EnablesLegacyReminderRules(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(filepath.Join(t.TempDir(), "import.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	due := time.Date(2026, 7, 16, 9, 0, 0, 0, time.UTC)
	data, err := json.Marshal(File{
		Schema:   6,
		Settings: model.DefaultSettings(),
		Todos: []model.Todo{{
			Title: "legacy reminder",
			DueAt: &due,
			ReminderRules: []model.ReminderRule{{
				Kind:    model.ReminderBeforeStart,
				Desktop: true,
			}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ImportReader(ctx, store, bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	todos, err := store.ListTodos(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 || len(todos[0].ReminderRules) != 1 || !todos[0].ReminderRules[0].Enabled {
		t.Fatalf("imported reminders = %+v", todos)
	}
}

func TestFileSchemaIncludesReminderState(t *testing.T) {
	if FileSchema != 11 {
		t.Fatalf("FileSchema = %d, want 11", FileSchema)
	}
}

func TestCalendarSubscriptionsRoundTrip(t *testing.T) {
	ctx := context.Background()
	source, err := storage.Open(filepath.Join(t.TempDir(), "source.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	if err := source.SetCalendarSubscription(ctx, "solar_terms", false); err != nil {
		t.Fatal(err)
	}
	payload, err := Marshal(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	target, err := storage.Open(filepath.Join(t.TempDir(), "target.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	if _, err := ImportReader(ctx, target, bytes.NewReader(payload)); err != nil {
		t.Fatal(err)
	}
	subscriptions, err := target.CalendarSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if subscriptions["solar_terms"] {
		t.Fatal("solar_terms should remain disabled after backup round trip")
	}
}

func TestHolidayReminderSettingsRoundTrip(t *testing.T) {
	ctx := context.Background()
	source, err := storage.Open(filepath.Join(t.TempDir(), "source.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := source.SaveHolidayReminderSettings(ctx, []model.HolidayReminderSetting{{
		EventKey: "solar_term:立秋",
		Enabled:  true,
		YearMode: model.HolidayYearModeSelected,
		Years:    []int{2027, 2029},
		Rules: []model.HolidayReminderRule{{
			OffsetDays: -1,
			TimeOfDay:  "10:00",
			Notify:     true,
			CreateTodo: true,
			Enabled:    true,
		}},
	}}); err != nil {
		t.Fatal(err)
	}
	payload, err := Marshal(ctx, source)
	source.Close()
	if err != nil {
		t.Fatal(err)
	}
	target, err := storage.Open(filepath.Join(t.TempDir(), "target.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	if _, err := ImportReader(ctx, target, bytes.NewReader(payload)); err != nil {
		t.Fatal(err)
	}
	settings, err := target.HolidayReminderSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(settings) != 1 || len(settings[0].Rules) != 1 || !settings[0].Rules[0].Notify || !settings[0].Rules[0].CreateTodo || settings[0].YearMode != model.HolidayYearModeSelected || !reflect.DeepEqual(settings[0].Years, []int{2027, 2029}) {
		t.Fatalf("holiday settings after round trip = %#v", settings)
	}
}
