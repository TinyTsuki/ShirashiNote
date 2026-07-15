package wailsapp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"vanilla.xin/shirashi/internal/calendarx"
	"vanilla.xin/shirashi/internal/storage"
)

func TestHolidayStateFetchesOncePerMonthAndPersistsEvents(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"code":0,"holiday":{"02-17":{"holiday":true,"name":"春节（休）","date":"2026-02-17","cnLunar":"正月初一","extra_info":"春节"}}}`))
	}))
	store, err := storage.Open(filepath.Join(t.TempDir(), "calendar.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	for _, key := range []string{"traditional_festivals", "solar_terms", "solar_festivals"} {
		if err := store.SetCalendarSubscription(ctx, key, false); err != nil {
			t.Fatal(err)
		}
	}
	app := &App{store: store, holidayProvider: calendarx.NewAilccProvider(server.Client(), server.URL)}

	state, err := app.HolidayState(2026)
	if err != nil {
		t.Fatal(err)
	}
	if state.PublicSource != "remote" || len(state.Events) != 1 || state.Events[0].Name != "春节" {
		t.Fatalf("unexpected remote state: %#v", state)
	}
	server.Close()
	state, err = app.HolidayState(2026)
	if err != nil {
		t.Fatal(err)
	}
	if state.PublicSource != "remote" || len(state.Events) != 1 || calls.Load() != 1 {
		t.Fatalf("unexpected persisted state: %#v, calls=%d", state, calls.Load())
	}
}

func TestHolidayStateFallsBackToRawCacheWhenMonthlyFetchFails(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "calendar.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	for _, key := range []string{"traditional_festivals", "solar_terms", "solar_festivals"} {
		if err := store.SetCalendarSubscription(ctx, key, false); err != nil {
			t.Fatal(err)
		}
	}
	payload := []byte(`{"code":0,"holiday":{"02-17":{"holiday":true,"name":"春节（休）","date":"2026-02-17","cnLunar":"正月初一","extra_info":"春节"}}}`)
	if err := store.SaveCalendarCache(ctx, 2026, payload, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "offline", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	app := &App{store: store, holidayProvider: calendarx.NewAilccProvider(server.Client(), server.URL)}
	state, err := app.HolidayState(2026)
	if err != nil {
		t.Fatal(err)
	}
	if state.PublicSource != "cache" || state.Warning != "cache_fallback" || len(state.Events) != 1 {
		t.Fatalf("unexpected cached state: %#v", state)
	}
}

func TestNormalizeHolidayEventsBuildsStableOccurrenceKeys(t *testing.T) {
	events := normalizeHolidayEvents(2027, []calendarx.Event{
		{Date: "2027-02-07", Name: "春节", Kind: calendarx.KindPublicHoliday},
		{Date: "2027-02-06", Name: "春节", Kind: calendarx.KindPublicHoliday},
		{Date: "2027-08-07", Name: "立秋", Kind: calendarx.KindSolarTerm},
	})
	if len(events) != 3 {
		t.Fatalf("events = %#v", events)
	}
	if events[0].EventKey != "public_holiday:春节#1" || events[0].OccurrenceKey != "public_holiday:春节#1@2027-02-06" {
		t.Fatalf("first event key = %#v", events[0])
	}
	if events[2].EventKey != "solar_term:立秋" {
		t.Fatalf("single event key = %#v", events[2])
	}
}

func TestEnablingPublicHolidaySubscriptionRefreshesInSameMonth(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"code":0,"holiday":{}}`))
	}))
	defer server.Close()
	store, err := storage.Open(filepath.Join(t.TempDir(), "calendar.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	if err := store.SetCalendarSubscription(ctx, "public_holidays", false); err != nil {
		t.Fatal(err)
	}
	app := &App{store: store, holidayProvider: calendarx.NewAilccProvider(server.Client(), server.URL)}
	if _, err := app.HolidayState(2026); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 0 {
		t.Fatalf("provider called while disabled: %d", calls.Load())
	}
	if err := app.SetHolidaySubscription("public_holidays", true); err != nil {
		t.Fatal(err)
	}
	if _, err := app.HolidayState(2026); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("provider calls after enabling = %d, want 1", calls.Load())
	}
}

func TestHolidaySeriesReturnsFiveLocalLunarOccurrences(t *testing.T) {
	app := &App{}
	events, err := app.HolidaySeries("traditional_festival:春节", 2026, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 5 {
		t.Fatalf("HolidaySeries() returned %d events, want 5: %#v", len(events), events)
	}
	for index, event := range events {
		if event.Year != 2026+index || event.Name != "春节" || event.Kind != calendarx.KindTraditionalFestival {
			t.Fatalf("event[%d] = %#v", index, event)
		}
	}
}

func TestHolidaySeriesDoesNotInventFuturePublicHolidays(t *testing.T) {
	app := &App{}
	events, err := app.HolidaySeries("public_holiday:春节", 2026, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("public HolidaySeries() = %#v, want none", events)
	}
}
