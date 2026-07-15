package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"vanilla.xin/shirashi/internal/model"
)

func TestCalendarSubscriptionsAndCachePersist(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "calendar.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	subscriptions, err := store.CalendarSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range DefaultCalendarSubscriptions {
		if !subscriptions[key] {
			t.Fatalf("default subscription %q is disabled", key)
		}
	}
	if err := store.SetCalendarSubscription(ctx, "solar_terms", false); err != nil {
		t.Fatal(err)
	}
	subscriptions, err = store.CalendarSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if subscriptions["solar_terms"] {
		t.Fatal("solar_terms should be disabled")
	}

	fetchedAt := time.Date(2026, 7, 15, 1, 2, 3, 0, time.UTC)
	if err := store.SaveCalendarCache(ctx, 2026, []byte(`{"code":0,"holiday":{}}`), fetchedAt); err != nil {
		t.Fatal(err)
	}
	cache, ok, err := store.CalendarCache(ctx, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || string(cache.Payload) != `{"code":0,"holiday":{}}` || !cache.FetchedAt.Equal(fetchedAt) {
		t.Fatalf("unexpected cache: %#v, ok=%v", cache, ok)
	}
}

func TestHolidayEventsAndReminderSettingsPersist(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "holiday-rules.db")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	events := []model.HolidayEvent{{
		OccurrenceKey: "traditional_festival:春节@2027-02-06",
		EventKey:      "traditional_festival:春节",
		Year:          2027,
		Date:          "2027-02-06",
		Name:          "春节",
		Kind:          "traditional_festival",
		Lunar:         "正月初一",
	}}
	if err := store.ReplaceHolidayEvents(ctx, 2027, events); err != nil {
		t.Fatal(err)
	}
	settings := []model.HolidayReminderSetting{{
		EventKey: "traditional_festival:春节",
		Enabled:  true,
		Rules: []model.HolidayReminderRule{
			{OffsetDays: -1, TimeOfDay: "10:00", Notify: true, Enabled: true},
			{OffsetDays: 0, TimeOfDay: "10:00", CreateTodo: true, Enabled: true},
		},
	}}
	if err := store.SaveHolidayReminderSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	got, err := store.ListHolidayEvents(ctx, 2027)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].ReminderEnabled || len(got[0].ReminderRules) != 2 {
		t.Fatalf("persisted holiday events = %#v", got)
	}
	if got[0].ReminderRules[0].TimeOfDay != "10:00" || !got[0].ReminderRules[1].CreateTodo {
		t.Fatalf("persisted holiday rules = %#v", got[0].ReminderRules)
	}
}

func TestHolidayActionsAreIndependentAndTodoCreationIsIdempotent(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "holiday-actions.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	event := model.HolidayEvent{
		OccurrenceKey: "solar_festival:测试节@2026-07-16",
		EventKey:      "solar_festival:测试节",
		Year:          2026,
		Date:          "2026-07-16",
		Name:          "测试节",
		Kind:          "solar_festival",
	}
	if err := store.ReplaceHolidayEvents(ctx, 2026, []model.HolidayEvent{event}); err != nil {
		t.Fatal(err)
	}
	past := event
	past.OccurrenceKey = "solar_festival:测试节@2025-07-16"
	past.Year = 2025
	past.Date = "2025-07-16"
	if err := store.ReplaceHolidayEvents(ctx, 2025, []model.HolidayEvent{past}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveHolidayReminderSettings(ctx, []model.HolidayReminderSetting{{
		EventKey: event.EventKey,
		Enabled:  true,
		Rules: []model.HolidayReminderRule{
			{OffsetDays: 0, TimeOfDay: "09:00", Notify: true, CreateTodo: true, Enabled: true},
			{OffsetDays: 0, TimeOfDay: "10:00", CreateTodo: true, Enabled: true},
		},
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, `UPDATE holiday_reminder_rules SET created_at='2026-01-01T00:00:00Z'`); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 7, 16, 10, 1, 0, 0, time.Local)
	actions, err := store.DueHolidayActions(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) != 2 || !actions[0].Notify || !actions[0].CreateTodo || actions[1].Notify {
		t.Fatalf("due holiday actions = %#v", actions)
	}
	for _, action := range actions {
		if action.Notify {
			if err := store.MarkHolidayDelivery(ctx, action.RuleID, action.Event.OccurrenceKey, model.HolidayDeliveryNotify, 0, now); err != nil {
				t.Fatal(err)
			}
		}
		if action.CreateTodo {
			id, _, err := store.EnsureHolidayTodo(ctx, action.Event, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.MarkHolidayDelivery(ctx, action.RuleID, action.Event.OccurrenceKey, model.HolidayDeliveryCreateTodo, id, now); err != nil {
				t.Fatal(err)
			}
		}
	}
	todos, err := store.ListTodos(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 || todos[0].SourceHolidayKey != event.EventKey || todos[0].SourceHolidayDate != event.Date {
		t.Fatalf("holiday-created todos = %#v", todos)
	}
	actions, err = store.DueHolidayActions(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) != 0 {
		t.Fatalf("delivered holiday actions returned again: %#v", actions)
	}
}
