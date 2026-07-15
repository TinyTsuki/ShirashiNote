package wailsapp

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/storage"
)

func TestProcessHolidayActionsDeliversOnceAndCreatesOneTodo(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(filepath.Join(t.TempDir(), "holiday-scheduler.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	eventDay := time.Now().AddDate(1, 0, 0)
	eventDate := eventDay.Format("2006-01-02")
	event := model.HolidayEvent{
		OccurrenceKey: "solar_term:立秋@" + eventDate,
		EventKey:      "solar_term:立秋",
		Year:          eventDay.Year(),
		Date:          eventDate,
		Name:          "立秋",
		Kind:          "solar_term",
		Lunar:         "六月廿五",
	}
	if err := store.ReplaceHolidayEvents(ctx, event.Year, []model.HolidayEvent{event}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveHolidayReminderSettings(ctx, []model.HolidayReminderSetting{{
		EventKey: event.EventKey,
		Enabled:  true,
		Rules: []model.HolidayReminderRule{
			{TimeOfDay: "10:00", Notify: true, CreateTodo: true, Enabled: true},
			{TimeOfDay: "10:01", CreateTodo: true, Enabled: true},
		},
	}}); err != nil {
		t.Fatal(err)
	}
	notifications := 0
	app := &App{store: store, holidayNotify: func(title, body string) bool {
		notifications++
		if title != "节日提醒：立秋" || body == "" {
			t.Fatalf("notification = %q / %q", title, body)
		}
		return true
	}}
	now := time.Date(eventDay.Year(), eventDay.Month(), eventDay.Day(), 10, 2, 0, 0, time.Local)
	created, err := app.processHolidayActions(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if notifications != 1 || created != 1 {
		t.Fatalf("notifications=%d created=%d", notifications, created)
	}
	created, err = app.processHolidayActions(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if notifications != 1 || created != 0 {
		t.Fatalf("redelivery notifications=%d created=%d", notifications, created)
	}
	todos, err := store.ListTodos(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 || todos[0].SourceHolidayName != "立秋" {
		t.Fatalf("holiday todos = %#v", todos)
	}
}
