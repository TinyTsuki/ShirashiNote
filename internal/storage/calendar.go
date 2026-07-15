package storage

import (
	"context"
	"database/sql"
	"time"
)

var DefaultCalendarSubscriptions = []string{
	"public_holidays",
	"traditional_festivals",
	"solar_terms",
	"solar_festivals",
}

type CalendarCacheEntry struct {
	Year      int
	Payload   []byte
	FetchedAt time.Time
}

// CalendarSubscriptions 返回全部节日订阅开关，缺失项按启用处理。
func (s *Store) CalendarSubscriptions(ctx context.Context) (map[string]bool, error) {
	out := make(map[string]bool, len(DefaultCalendarSubscriptions))
	for _, key := range DefaultCalendarSubscriptions {
		out[key] = true
	}
	rows, err := s.db.QueryContext(ctx, `SELECT subscription_key, enabled FROM calendar_subscriptions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var enabled int
		if err := rows.Scan(&key, &enabled); err != nil {
			return nil, err
		}
		if _, known := out[key]; known {
			out[key] = enabled != 0
		}
	}
	return out, rows.Err()
}

// SetCalendarSubscription 持久化单个已知订阅开关。
func (s *Store) SetCalendarSubscription(ctx context.Context, key string, enabled bool) error {
	known := false
	for _, candidate := range DefaultCalendarSubscriptions {
		if candidate == key {
			known = true
			break
		}
	}
	if !known {
		return sql.ErrNoRows
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO calendar_subscriptions(subscription_key, enabled, updated_at)
		VALUES(?,?,?) ON CONFLICT(subscription_key) DO UPDATE SET enabled=excluded.enabled, updated_at=excluded.updated_at`,
		key, boolToInt(enabled), time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

// CalendarCache 返回指定年份的法定节假日原始响应缓存。
func (s *Store) CalendarCache(ctx context.Context, year int) (CalendarCacheEntry, bool, error) {
	var out CalendarCacheEntry
	var fetchedAt string
	err := s.db.QueryRowContext(ctx, `SELECT year, payload, fetched_at FROM calendar_cache WHERE year=?`, year).
		Scan(&out.Year, &out.Payload, &fetchedAt)
	if err == sql.ErrNoRows {
		return CalendarCacheEntry{}, false, nil
	}
	if err != nil {
		return CalendarCacheEntry{}, false, err
	}
	out.FetchedAt, err = time.Parse(time.RFC3339, fetchedAt)
	return out, err == nil, err
}

// SaveCalendarCache 覆盖保存指定年份的法定节假日响应。
func (s *Store) SaveCalendarCache(ctx context.Context, year int, payload []byte, fetchedAt time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO calendar_cache(year, payload, fetched_at)
		VALUES(?,?,?) ON CONFLICT(year) DO UPDATE SET payload=excluded.payload, fetched_at=excluded.fetched_at`,
		year, payload, fetchedAt.UTC().Format(time.RFC3339),
	)
	return err
}
