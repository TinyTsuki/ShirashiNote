package calendarx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSolarLunarRoundTrip(t *testing.T) {
	info, err := SolarToLunar("2026-02-17")
	if err != nil {
		t.Fatal(err)
	}
	if info.LunarYear != 2026 || info.LunarMonth != 1 || info.LunarDay != 1 || info.LunarText != "正月初一" {
		t.Fatalf("unexpected lunar date: %#v", info)
	}
	back, err := LunarToSolar(2026, 1, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if back.SolarDate != "2026-02-17" {
		t.Fatalf("solar date = %q, want 2026-02-17", back.SolarDate)
	}
}

func TestLunarToSolarRejectsInvalidDate(t *testing.T) {
	if _, err := LunarToSolar(2026, 13, 1, false); err == nil {
		t.Fatal("expected invalid lunar month error")
	}
	if _, err := LunarToSolar(2026, 1, 31, false); err == nil {
		t.Fatal("expected invalid lunar day error")
	}
}

func TestSolarToLunarRejectsUnsupportedYear(t *testing.T) {
	if _, err := SolarToLunar("1899-12-31"); err == nil {
		t.Fatal("expected unsupported solar year error")
	}
}

func TestLocalEventsContainsSpringFestivalAndSolarTerm(t *testing.T) {
	events, err := LocalEvents(2026)
	if err != nil {
		t.Fatal(err)
	}
	assertEvent := func(date, kind, name string) {
		t.Helper()
		for _, event := range events {
			if event.Date == date && event.Kind == kind && event.Name == name {
				return
			}
		}
		t.Fatalf("missing %s %s on %s", kind, name, date)
	}
	assertEvent("2026-02-17", KindTraditionalFestival, "春节")
	assertEvent("2026-02-04", KindSolarTerm, "立春")
}

func TestAilccProviderParsesHolidayAndAdjustedWorkday(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/holiday/year/2026" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"holiday":{"01-01":{"holiday":true,"name":"元旦节（休）","date":"2026-01-01","cnLunar":"冬月十三","extra_info":"元旦节"},"01-04":{"holiday":false,"name":"元旦节（班）","date":"2026-01-04","cnLunar":"冬月十六","extra_info":"元旦节"}}}`))
	}))
	defer server.Close()

	provider := NewAilccProvider(server.Client(), server.URL)
	events, _, err := provider.Year(context.Background(), 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("event count = %d, want 2", len(events))
	}
	if !events[0].Holiday || events[0].Name != "元旦节" || events[0].Lunar != "冬月十三" {
		t.Fatalf("unexpected holiday: %#v", events[0])
	}
	if !events[1].Workday || events[1].Kind != KindAdjustedWorkday {
		t.Fatalf("unexpected workday: %#v", events[1])
	}
}

func TestAilccProviderRejectsUpstreamError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	provider := NewAilccProvider(server.Client(), server.URL)
	if _, _, err := provider.Year(context.Background(), 2026); err == nil {
		t.Fatal("expected upstream error")
	}
}

func TestMergeEventsDeduplicates(t *testing.T) {
	events := MergeEvents(
		[]Event{{Date: "2026-02-17", Kind: KindTraditionalFestival, Name: "春节"}},
		[]Event{{Date: "2026-02-17", Kind: KindTraditionalFestival, Name: "春节"}},
	)
	if len(events) != 1 {
		t.Fatalf("event count = %d, want 1", len(events))
	}
}
