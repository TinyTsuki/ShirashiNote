package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"vanilla.xin/shirashi/internal/model"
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

// ReplaceHolidayEvents 更新一年的归一化事件；未变化的 occurrence_key 会保留投递记录。
func (s *Store) ReplaceHolidayEvents(ctx context.Context, year int, events []model.HolidayEvent) error {
	if year < 1900 || year > 2100 {
		return errors.New("calendar year out of range")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `SELECT occurrence_key FROM holiday_events WHERE year=?`, year)
	if err != nil {
		return err
	}
	existing := make(map[string]struct{})
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			_ = rows.Close()
			return err
		}
		existing[key] = struct{}{}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	seen := make(map[string]struct{}, len(events))
	for _, event := range events {
		if event.Year != year || strings.TrimSpace(event.OccurrenceKey) == "" || strings.TrimSpace(event.EventKey) == "" {
			return errors.New("invalid holiday event")
		}
		if _, err := time.Parse("2006-01-02", event.Date); err != nil {
			return fmt.Errorf("invalid holiday date: %w", err)
		}
		seen[event.OccurrenceKey] = struct{}{}
	}
	for key := range existing {
		if _, ok := seen[key]; ok {
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM holiday_events WHERE occurrence_key=?`, key); err != nil {
			return err
		}
	}
	for _, event := range events {
		if _, err := tx.ExecContext(ctx, `INSERT INTO holiday_events(occurrence_key,event_key,year,date,name,kind,holiday,workday,lunar,updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(occurrence_key) DO UPDATE SET event_key=excluded.event_key, year=excluded.year,
			date=excluded.date, name=excluded.name, kind=excluded.kind, holiday=excluded.holiday,
			workday=excluded.workday, lunar=excluded.lunar, updated_at=excluded.updated_at`,
			event.OccurrenceKey, event.EventKey, event.Year, event.Date, event.Name, event.Kind,
			boolToInt(event.Holiday), boolToInt(event.Workday), event.Lunar, now,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListHolidayEvents(ctx context.Context, year int) ([]model.HolidayEvent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT e.occurrence_key,e.event_key,e.year,e.date,e.name,e.kind,e.holiday,e.workday,e.lunar,
		COALESCE(st.enabled,0)
		FROM holiday_events e LEFT JOIN holiday_event_settings st ON st.event_key=e.event_key
		WHERE e.year=? ORDER BY e.date,e.kind,e.name`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []model.HolidayEvent
	for rows.Next() {
		var event model.HolidayEvent
		var holiday, workday, enabled int
		if err := rows.Scan(&event.OccurrenceKey, &event.EventKey, &event.Year, &event.Date, &event.Name,
			&event.Kind, &holiday, &workday, &event.Lunar, &enabled); err != nil {
			return nil, err
		}
		event.Holiday = holiday != 0
		event.Workday = workday != 0
		event.ReminderEnabled = enabled != 0
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	settings, err := s.HolidayReminderSettings(ctx)
	if err != nil {
		return nil, err
	}
	byKey := make(map[string]model.HolidayReminderSetting, len(settings))
	for _, setting := range settings {
		byKey[setting.EventKey] = setting
	}
	for i := range events {
		setting := byKey[events[i].EventKey]
		events[i].ReminderRules = append([]model.HolidayReminderRule(nil), setting.Rules...)
		events[i].ReminderYearMode = model.NormalizeHolidayYearMode(setting.YearMode)
		events[i].ReminderYearStart = setting.YearStart
		events[i].ReminderYearCount = setting.YearCount
		events[i].ReminderYears = append([]int(nil), setting.Years...)
	}
	return events, nil
}

func validHolidayRule(rule model.HolidayReminderRule) bool {
	if rule.OffsetDays < -366 || rule.OffsetDays > 366 || (!rule.Notify && !rule.CreateTodo) {
		return false
	}
	_, err := time.Parse("15:04", rule.TimeOfDay)
	return err == nil
}

func validHolidayYearScope(setting model.HolidayReminderSetting) bool {
	switch model.NormalizeHolidayYearMode(setting.YearMode) {
	case model.HolidayYearModeOnly:
		return setting.YearStart >= 1900 && setting.YearStart <= 2100
	case model.HolidayYearModeFuture:
		return setting.YearStart >= 1900 && setting.YearStart <= 2100 && setting.YearCount >= 1 && setting.YearCount <= 100 && setting.YearStart+setting.YearCount-1 <= 2100
	case model.HolidayYearModeSelected:
		return len(setting.Years) > 0 && len(model.NormalizeHolidayYears(setting.Years)) == len(setting.Years)
	default:
		return true
	}
}

func encodeHolidayYears(years []int) string {
	normalized := model.NormalizeHolidayYears(years)
	parts := make([]string, 0, len(normalized))
	for _, year := range normalized {
		parts = append(parts, fmt.Sprint(year))
	}
	return strings.Join(parts, ",")
}

func decodeHolidayYears(value string) []int {
	parts := strings.Split(value, ",")
	years := make([]int, 0, len(parts))
	for _, part := range parts {
		year, err := strconv.Atoi(strings.TrimSpace(part))
		if err == nil {
			years = append(years, year)
		}
	}
	return model.NormalizeHolidayYears(years)
}

// SaveHolidayReminderSettings 原子替换指定节日身份的启用状态与规则。
func (s *Store) SaveHolidayReminderSettings(ctx context.Context, settings []model.HolidayReminderSetting) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Format(time.RFC3339)
	for _, setting := range settings {
		setting.EventKey = strings.TrimSpace(setting.EventKey)
		if setting.EventKey == "" {
			return errors.New("holiday event key is required")
		}
		setting.YearMode = model.NormalizeHolidayYearMode(setting.YearMode)
		setting.Years = model.NormalizeHolidayYears(setting.Years)
		if !validHolidayYearScope(setting) {
			return errors.New("invalid holiday reminder year scope")
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO holiday_event_settings(event_key,enabled,year_mode,year_start,year_count,years,updated_at) VALUES(?,?,?,?,?,?,?)
			ON CONFLICT(event_key) DO UPDATE SET enabled=excluded.enabled,year_mode=excluded.year_mode,
			year_start=excluded.year_start,year_count=excluded.year_count,years=excluded.years,updated_at=excluded.updated_at`,
			setting.EventKey, boolToInt(setting.Enabled), setting.YearMode, setting.YearStart, setting.YearCount, encodeHolidayYears(setting.Years), now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM holiday_reminder_rules WHERE event_key=?`, setting.EventKey); err != nil {
			return err
		}
		for _, rule := range setting.Rules {
			if !validHolidayRule(rule) {
				return errors.New("invalid holiday reminder rule")
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO holiday_reminder_rules(event_key,offset_days,time_of_day,notify,create_todo,enabled,created_at,updated_at)
				VALUES(?,?,?,?,?,?,?,?)`, setting.EventKey, rule.OffsetDays, rule.TimeOfDay,
				boolToInt(rule.Notify), boolToInt(rule.CreateTodo), boolToInt(rule.Enabled), now, now); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) HolidayReminderSettings(ctx context.Context) ([]model.HolidayReminderSetting, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT st.event_key,st.enabled,st.year_mode,st.year_start,st.year_count,st.years,
		r.id,r.offset_days,r.time_of_day,r.notify,r.create_todo,r.enabled
		FROM holiday_event_settings st LEFT JOIN holiday_reminder_rules r ON r.event_key=st.event_key
		ORDER BY st.event_key,r.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.HolidayReminderSetting
	index := make(map[string]int)
	for rows.Next() {
		var eventKey string
		var yearMode, yearsRaw string
		var settingEnabled, yearStart, yearCount int
		var id, offset sql.NullInt64
		var timeOfDay sql.NullString
		var notify, createTodo, ruleEnabled sql.NullInt64
		if err := rows.Scan(&eventKey, &settingEnabled, &yearMode, &yearStart, &yearCount, &yearsRaw,
			&id, &offset, &timeOfDay, &notify, &createTodo, &ruleEnabled); err != nil {
			return nil, err
		}
		pos, ok := index[eventKey]
		if !ok {
			pos = len(out)
			index[eventKey] = pos
			out = append(out, model.HolidayReminderSetting{
				EventKey: eventKey, Enabled: settingEnabled != 0, YearMode: model.NormalizeHolidayYearMode(yearMode),
				YearStart: yearStart, YearCount: yearCount, Years: decodeHolidayYears(yearsRaw),
			})
		}
		if id.Valid {
			out[pos].Rules = append(out[pos].Rules, model.HolidayReminderRule{
				ID: id.Int64, EventKey: eventKey, OffsetDays: int(offset.Int64), TimeOfDay: timeOfDay.String,
				Notify: notify.Int64 != 0, CreateTodo: createTodo.Int64 != 0, Enabled: ruleEnabled.Int64 != 0,
			})
		}
	}
	return out, rows.Err()
}

func (s *Store) DueHolidayActions(ctx context.Context, now time.Time) ([]model.HolidayDueAction, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.id,r.offset_days,r.time_of_day,r.notify,r.create_todo,r.created_at,
		st.year_mode,st.year_start,st.year_count,st.years,
		e.occurrence_key,e.event_key,e.year,e.date,e.name,e.kind,e.holiday,e.workday,e.lunar,
		EXISTS(SELECT 1 FROM holiday_deliveries d WHERE d.rule_id=r.id AND d.occurrence_key=e.occurrence_key AND d.action='notify'),
		EXISTS(SELECT 1 FROM holiday_deliveries d WHERE d.rule_id=r.id AND d.occurrence_key=e.occurrence_key AND d.action='create_todo')
		FROM holiday_reminder_rules r
		JOIN holiday_event_settings st ON st.event_key=r.event_key
		JOIN holiday_events e ON e.event_key=r.event_key
		WHERE st.enabled=1 AND r.enabled=1
		ORDER BY e.date,r.time_of_day,r.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.HolidayDueAction
	for rows.Next() {
		var action model.HolidayDueAction
		var offset, notify, createTodo, holiday, workday, notified, created int
		var timeOfDay, createdAtRaw, yearMode, yearsRaw string
		var yearStart, yearCount int
		if err := rows.Scan(&action.RuleID, &offset, &timeOfDay, &notify, &createTodo, &createdAtRaw,
			&yearMode, &yearStart, &yearCount, &yearsRaw,
			&action.Event.OccurrenceKey, &action.Event.EventKey, &action.Event.Year, &action.Event.Date,
			&action.Event.Name, &action.Event.Kind, &holiday, &workday, &action.Event.Lunar, &notified, &created); err != nil {
			return nil, err
		}
		yearScope := model.HolidayReminderSetting{YearMode: yearMode, YearStart: yearStart, YearCount: yearCount, Years: decodeHolidayYears(yearsRaw)}
		if !yearScope.AppliesToYear(action.Event.Year) {
			continue
		}
		fireAt, err := time.ParseInLocation("2006-01-02 15:04", action.Event.Date+" "+timeOfDay, now.Location())
		if err != nil {
			continue
		}
		fireAt = fireAt.AddDate(0, 0, offset)
		createdAt, err := time.Parse(time.RFC3339, createdAtRaw)
		createdLocal := createdAt.In(now.Location())
		activationDay := time.Date(createdLocal.Year(), createdLocal.Month(), createdLocal.Day(), 0, 0, 0, 0, now.Location())
		occurrenceDay, dateErr := time.ParseInLocation("2006-01-02", action.Event.Date, now.Location())
		if err != nil || dateErr != nil || occurrenceDay.Before(activationDay) {
			continue
		}
		action.Event.Holiday = holiday != 0
		action.Event.Workday = workday != 0
		action.FireAt = fireAt
		action.Notify = notify != 0 && notified == 0
		action.CreateTodo = createTodo != 0 && created == 0
		if fireAt.After(now) || (!action.Notify && !action.CreateTodo) {
			continue
		}
		out = append(out, action)
	}
	return out, rows.Err()
}

func (s *Store) MarkHolidayDelivery(ctx context.Context, ruleID int64, occurrenceKey, action string, todoID int64, deliveredAt time.Time) error {
	if action != model.HolidayDeliveryNotify && action != model.HolidayDeliveryCreateTodo {
		return errors.New("invalid holiday delivery action")
	}
	var nullableTodo any
	if todoID > 0 {
		nullableTodo = todoID
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO holiday_deliveries(rule_id,occurrence_key,action,delivered_at,todo_id)
		VALUES(?,?,?,?,?)`, ruleID, occurrenceKey, action, deliveredAt.UTC().Format(time.RFC3339), nullableTodo)
	return err
}

// EnsureHolidayTodo 为单次节日生成普通待办；唯一索引保证多条规则只对应一条记录。
func (s *Store) EnsureHolidayTodo(ctx context.Context, event model.HolidayEvent, now time.Time) (int64, bool, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM todos WHERE source_holiday_key=? AND source_holiday_date=?`, event.EventKey, event.Date).Scan(&id)
	if err == nil {
		return id, false, nil
	}
	if err != sql.ErrNoRows {
		return 0, false, err
	}
	due, err := time.ParseInLocation("2006-01-02", event.Date, now.Location())
	if err != nil {
		return 0, false, err
	}
	id, err = s.InsertTodo(ctx, model.Todo{
		Title: event.Name, Priority: 1, DueAt: &due, AllDay: true,
		SourceHolidayKey: event.EventKey, SourceHolidayDate: event.Date, SourceHolidayName: event.Name,
	})
	if err == nil {
		return id, true, nil
	}
	if queryErr := s.db.QueryRowContext(ctx, `SELECT id FROM todos WHERE source_holiday_key=? AND source_holiday_date=?`, event.EventKey, event.Date).Scan(&id); queryErr == nil {
		return id, false, nil
	}
	return 0, false, err
}

func (s *Store) CalendarSyncState(ctx context.Context, year int) (model.CalendarSyncState, bool, error) {
	var out model.CalendarSyncState
	var success sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT year,last_attempt_month,last_success_at,public_source,warning FROM calendar_sync_state WHERE year=?`, year).
		Scan(&out.Year, &out.LastAttemptMonth, &success, &out.PublicSource, &out.Warning)
	if err == sql.ErrNoRows {
		return model.CalendarSyncState{}, false, nil
	}
	if err != nil {
		return model.CalendarSyncState{}, false, err
	}
	if success.Valid {
		parsed, parseErr := time.Parse(time.RFC3339, success.String)
		if parseErr != nil {
			return model.CalendarSyncState{}, false, parseErr
		}
		out.LastSuccessAt = &parsed
	}
	return out, true, nil
}

func (s *Store) SaveCalendarSyncState(ctx context.Context, state model.CalendarSyncState) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO calendar_sync_state(year,last_attempt_month,last_success_at,public_source,warning)
		VALUES(?,?,?,?,?) ON CONFLICT(year) DO UPDATE SET last_attempt_month=excluded.last_attempt_month,
		last_success_at=excluded.last_success_at,public_source=excluded.public_source,warning=excluded.warning`,
		state.Year, state.LastAttemptMonth, formatTimePtr(state.LastSuccessAt), state.PublicSource, state.Warning)
	return err
}
