package wailsapp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"vanilla.xin/shirashi/internal/calendarx"
	"vanilla.xin/shirashi/internal/model"
)

// CalendarState 是节日订阅页所需的按年事件与数据源状态。
type CalendarState struct {
	Year          int                  `json:"year"`
	Events        []model.HolidayEvent `json:"events"`
	Subscriptions map[string]bool      `json:"subscriptions"`
	PublicSource  string               `json:"public_source"`
	FetchedAt     string               `json:"fetched_at"`
	Warning       string               `json:"warning"`
}

// HolidayState 返回持久化后的节日事件；每年每月最多尝试一次联网更新。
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
	syncState, err := a.syncHolidayYear(ctx, year, subscriptions["public_holidays"])
	if err != nil {
		return CalendarState{}, err
	}
	state := CalendarState{Year: year, Subscriptions: subscriptions, PublicSource: syncState.PublicSource, Warning: syncState.Warning}
	if !subscriptions["public_holidays"] {
		state.PublicSource = "disabled"
		state.Warning = ""
	}
	if syncState.LastSuccessAt != nil {
		state.FetchedAt = syncState.LastSuccessAt.Format(time.RFC3339)
	}
	events, err := a.store.ListHolidayEvents(ctx, year)
	if err != nil {
		return CalendarState{}, err
	}
	for _, event := range events {
		if calendarEventEnabled(event.Kind, subscriptions) {
			state.Events = append(state.Events, event)
		}
	}
	return state, nil
}

func (a *App) calendarNowTime() time.Time {
	if a.calendarNow != nil {
		return a.calendarNow()
	}
	return time.Now()
}

func (a *App) syncHolidayYear(ctx context.Context, year int, publicEnabled bool) (model.CalendarSyncState, error) {
	now := a.calendarNowTime()
	month := now.Format("2006-01")
	previous, hasPrevious, err := a.store.CalendarSyncState(ctx, year)
	if err != nil {
		return model.CalendarSyncState{}, err
	}
	if hasPrevious && previous.LastAttemptMonth == month && !(publicEnabled && previous.PublicSource == "disabled") {
		return previous, nil
	}
	existing, err := a.store.ListHolidayEvents(ctx, year)
	if err != nil {
		return model.CalendarSyncState{}, err
	}
	local, err := a.localCalendarEvents(year)
	if err != nil {
		return model.CalendarSyncState{}, err
	}
	publicEvents := persistedPublicEvents(existing)
	state := previous
	state.Year = year
	state.LastAttemptMonth = month
	if publicEnabled {
		var payload []byte
		var fetchErr error
		if a.holidayProvider == nil {
			fetchErr = errors.New("holiday provider unavailable")
		} else {
			publicEvents, payload, fetchErr = a.holidayProvider.Year(ctx, year)
		}
		if fetchErr == nil {
			success := now.UTC()
			if err := a.store.SaveCalendarCache(ctx, year, payload, success); err != nil {
				return model.CalendarSyncState{}, err
			}
			state.LastSuccessAt = &success
			state.PublicSource = "remote"
			state.Warning = ""
		} else {
			cache, ok, cacheErr := a.store.CalendarCache(ctx, year)
			if cacheErr != nil {
				return model.CalendarSyncState{}, cacheErr
			}
			if ok {
				cachedEvents, parseErr := calendarx.ParseAilccYear(cache.Payload)
				if parseErr == nil {
					publicEvents = cachedEvents
					fetchedAt := cache.FetchedAt.UTC()
					state.LastSuccessAt = &fetchedAt
					state.PublicSource = "cache"
					state.Warning = "cache_fallback"
				} else {
					state.PublicSource = sourceForExisting(publicEvents)
					state.Warning = "cache_invalid"
				}
			} else {
				state.PublicSource = sourceForExisting(publicEvents)
				state.Warning = "no_cache"
			}
		}
	} else {
		state.PublicSource = "disabled"
		state.Warning = ""
	}
	merged := append(append([]calendarx.Event(nil), local...), publicEvents...)
	if err := a.store.ReplaceHolidayEvents(ctx, year, normalizeHolidayEvents(year, merged)); err != nil {
		return model.CalendarSyncState{}, err
	}
	if err := a.store.SaveCalendarSyncState(ctx, state); err != nil {
		return model.CalendarSyncState{}, err
	}
	return state, nil
}

func sourceForExisting(events []calendarx.Event) string {
	if len(events) > 0 {
		return "database"
	}
	return "unavailable"
}

func persistedPublicEvents(events []model.HolidayEvent) []calendarx.Event {
	var out []calendarx.Event
	for _, event := range events {
		if event.Kind != calendarx.KindPublicHoliday && event.Kind != calendarx.KindAdjustedWorkday {
			continue
		}
		out = append(out, calendarx.Event{
			Date: event.Date, Name: event.Name, Kind: event.Kind, Holiday: event.Holiday, Workday: event.Workday, Lunar: event.Lunar,
		})
	}
	return out
}

func normalizeHolidayEvents(year int, events []calendarx.Event) []model.HolidayEvent {
	merged := calendarx.MergeEvents(events)
	counts := make(map[string]int)
	for _, event := range merged {
		counts[event.Kind+":"+strings.TrimSpace(event.Name)]++
	}
	ordinals := make(map[string]int)
	out := make([]model.HolidayEvent, 0, len(merged))
	for _, event := range merged {
		base := event.Kind + ":" + strings.TrimSpace(event.Name)
		ordinals[base]++
		eventKey := base
		if counts[base] > 1 {
			eventKey = fmt.Sprintf("%s#%d", base, ordinals[base])
		}
		out = append(out, model.HolidayEvent{
			OccurrenceKey: eventKey + "@" + event.Date,
			EventKey:      eventKey,
			Year:          year,
			Date:          event.Date,
			Name:          event.Name,
			Kind:          event.Kind,
			Holiday:       event.Holiday,
			Workday:       event.Workday,
			Lunar:         event.Lunar,
		})
	}
	return out
}

func (a *App) localCalendarEvents(year int) ([]calendarx.Event, error) {
	a.calendarMu.Lock()
	if a.localCalendarCache == nil {
		a.localCalendarCache = make(map[int][]calendarx.Event)
	}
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
	case calendarx.KindPublicHoliday, calendarx.KindAdjustedWorkday:
		return subscriptions["public_holidays"]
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

// SaveHolidayReminderSettings 支持单条与批量节日配置；每个事件身份独立保存。
func (a *App) SaveHolidayReminderSettings(settings []model.HolidayReminderSetting) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := a.store.SaveHolidayReminderSettings(ctx, settings); err != nil {
		return fmt.Errorf("save holiday reminder settings: %w", err)
	}
	return nil
}

func (a *App) SolarToLunar(date string) (calendarx.DateInfo, error) {
	return calendarx.SolarToLunar(date)
}

func (a *App) LunarToSolar(year, month, day int, leap bool) (calendarx.DateInfo, error) {
	return calendarx.LunarToSolar(year, month, day, leap)
}

// HolidaySeries 返回可由本地历法可靠计算的未来日期；法定放假安排不会被推测。
func (a *App) HolidaySeries(eventKey string, startYear, count int) ([]model.HolidayEvent, error) {
	kind, name, ok := strings.Cut(strings.TrimSpace(eventKey), ":")
	if !ok || strings.TrimSpace(name) == "" {
		return nil, errors.New("invalid holiday event key")
	}
	switch kind {
	case calendarx.KindTraditionalFestival, calendarx.KindSolarFestival, calendarx.KindSolarTerm:
	default:
		return []model.HolidayEvent{}, nil
	}
	if marker := strings.LastIndex(name, "#"); marker > 0 {
		name = name[:marker]
	}
	if startYear < 1900 || startYear > 2100 {
		return nil, errors.New("calendar year out of range")
	}
	if count < 1 {
		count = 1
	}
	if count > 10 {
		count = 10
	}
	if startYear+count-1 > 2100 {
		count = 2101 - startYear
	}
	baseKey := kind + ":" + strings.TrimSpace(name)
	out := make([]model.HolidayEvent, 0, count)
	for year := startYear; year < startYear+count; year++ {
		events, err := a.localCalendarEvents(year)
		if err != nil {
			return nil, err
		}
		for _, event := range events {
			if event.Kind != kind || strings.TrimSpace(event.Name) != strings.TrimSpace(name) {
				continue
			}
			out = append(out, model.HolidayEvent{
				OccurrenceKey: baseKey + "@" + event.Date,
				EventKey:      baseKey,
				Year:          year,
				Date:          event.Date,
				Name:          event.Name,
				Kind:          event.Kind,
				Lunar:         event.Lunar,
			})
			break
		}
	}
	return out, nil
}
