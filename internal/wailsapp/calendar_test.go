package wailsapp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"vanilla.xin/shirashi/internal/calendarx"
	"vanilla.xin/shirashi/internal/storage"
)

func TestHolidayStateFallsBackToCache(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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
	if state.PublicSource != "cache" || state.Warning == "" || len(state.Events) != 1 {
		t.Fatalf("unexpected cached state: %#v", state)
	}
}
