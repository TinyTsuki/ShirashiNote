package wailsapp

import (
	"context"
	"errors"
	"fmt"
	"time"

	"vanilla.xin/shirashi/internal/calendarx"
)

// CalendarState 是节日订阅页所需的按年事件与数据源状态。
type CalendarState struct {
	Year          int               `json:"year"`
	Events        []calendarx.Event `json:"events"`
	Subscriptions map[string]bool   `json:"subscriptions"`
	PublicSource  string            `json:"public_source"`
	FetchedAt     string            `json:"fetched_at"`
	Warning       string            `json:"warning"`
}

// HolidayState 合并法定节假日和离线计算事件；远端失败时自动读取最近缓存。
func (a *App) HolidayState(year int) (CalendarState, error) {
	if year == 0 {
		year = time.Now().Year()
	}
	if year < 1900 || year > 2100 {
		return CalendarState{}, errors.New("calendar year out of range")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	subscriptions, err := a.store.CalendarSubscriptions(ctx)
	if err != nil {
		return CalendarState{}, err
	}
	state := CalendarState{Year: year, Subscriptions: subscriptions, PublicSource: "disabled"}
	var groups [][]calendarx.Event
	if subscriptions["traditional_festivals"] || subscriptions["solar_terms"] || subscriptions["solar_festivals"] {
		local, err := a.localCalendarEvents(year)
		if err != nil {
			return CalendarState{}, err
		}
		filtered := make([]calendarx.Event, 0, len(local))
		for _, event := range local {
			if calendarEventEnabled(event.Kind, subscriptions) {
				filtered = append(filtered, event)
			}
		}
		groups = append(groups, filtered)
	}
	if subscriptions["public_holidays"] {
		publicEvents, payload, fetchErr := a.holidayProvider.Year(ctx, year)
		if fetchErr == nil {
			now := time.Now().UTC()
			if err := a.store.SaveCalendarCache(ctx, year, payload, now); err != nil {
				return CalendarState{}, err
			}
			state.PublicSource = "remote"
			state.FetchedAt = now.Format(time.RFC3339)
			groups = append(groups, publicEvents)
		} else {
			cache, ok, cacheErr := a.store.CalendarCache(ctx, year)
			if cacheErr != nil {
				return CalendarState{}, cacheErr
			}
			if ok {
				cachedEvents, parseErr := calendarx.ParseAilccYear(cache.Payload)
				if parseErr == nil {
					state.PublicSource = "cache"
					state.FetchedAt = cache.FetchedAt.Format(time.RFC3339)
					state.Warning = "cache_fallback"
					groups = append(groups, cachedEvents)
				} else {
					state.PublicSource = "unavailable"
					state.Warning = "cache_invalid"
				}
			} else {
				state.PublicSource = "unavailable"
				state.Warning = "no_cache"
			}
		}
	}
	state.Events = calendarx.MergeEvents(groups...)
	return state, nil
}

func (a *App) localCalendarEvents(year int) ([]calendarx.Event, error) {
	a.calendarMu.Lock()
	if cached, ok := a.localCalendarCache[year]; ok {
		out := append([]calendarx.Event(nil), cached...)
		a.calendarMu.Unlock()
		return out, nil
	}
	a.calendarMu.Unlock()
	events, err := calendarx.LocalEvents(year)
	if err != nil {
		return nil, err
	}
	a.calendarMu.Lock()
	a.localCalendarCache[year] = append([]calendarx.Event(nil), events...)
	a.calendarMu.Unlock()
	return events, nil
}

func calendarEventEnabled(kind string, subscriptions map[string]bool) bool {
	switch kind {
	case calendarx.KindTraditionalFestival:
		return subscriptions["traditional_festivals"]
	case calendarx.KindSolarTerm:
		return subscriptions["solar_terms"]
	case calendarx.KindSolarFestival:
		return subscriptions["solar_festivals"]
	default:
		return false
	}
}

// SetHolidaySubscription 更新订阅开关。
func (a *App) SetHolidaySubscription(key string, enabled bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := a.store.SetCalendarSubscription(ctx, key, enabled); err != nil {
		return fmt.Errorf("set calendar subscription: %w", err)
	}
	return nil
}

func (a *App) SolarToLunar(date string) (calendarx.DateInfo, error) {
	return calendarx.SolarToLunar(date)
}

func (a *App) LunarToSolar(year, month, day int, leap bool) (calendarx.DateInfo, error) {
	return calendarx.LunarToSolar(year, month, day, leap)
}
