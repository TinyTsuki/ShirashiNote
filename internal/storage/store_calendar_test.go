package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"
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
