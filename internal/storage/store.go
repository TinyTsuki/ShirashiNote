// Package storage 提供基于 SQLite（modernc.org/sqlite）的待办与键值设置持久化，并在启动时做轻量迁移。
// region SQLite 持久化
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

	_ "modernc.org/sqlite"
)

const (
	schemaKeyVersion = "schema_version"
	currentSchema    = 14
)

type Store struct {
	db *sql.DB
}

// Open 打开给定路径 SQLite，设置连接池上限并同步执行 migrate；任一失败关闭句柄并报错。
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", sqliteDSN(path))
	if err != nil {
		return nil, err
	}
	// SQLite 在桌面单机场景下采用单连接可显著降低写锁争用与 busy 重试抖动。
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	s := &Store{db: db}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// sqliteDSN 为驱动追加常用 PRAGMA：忙等、WAL、外键；查询串里已有 ? 时用 & 连接。
func sqliteDSN(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)"
}

// Close 关闭数据库连接（进程退出或服务关闭时调用）。
func (s *Store) Close() error {
	return s.db.Close()
}

func scanTodoSticky(sc interface{ Scan(dest ...any) error }) (model.TodoSticky, error) {
	var out model.TodoSticky
	var open int
	err := sc.Scan(&out.TodoID, &open, &out.X, &out.Y, &out.Width, &out.Height)
	out.Open = open != 0
	return out, err
}

// SaveTodoSticky 新建或更新一个待办便签的本地窗口状态。
func (s *Store) SaveTodoSticky(ctx context.Context, sticky model.TodoSticky) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO todo_stickies(todo_id, open, x, y, width, height, updated_at)
		VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(todo_id) DO UPDATE SET open=excluded.open, x=excluded.x, y=excluded.y,
		width=excluded.width, height=excluded.height, updated_at=excluded.updated_at`,
		sticky.TodoID, boolToInt(sticky.Open), sticky.X, sticky.Y, sticky.Width, sticky.Height, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

// TodoSticky 返回指定待办已保存的便签状态；不存在时 ok=false。
func (s *Store) TodoSticky(ctx context.Context, todoID int64) (model.TodoSticky, bool, error) {
	out, err := scanTodoSticky(s.db.QueryRowContext(ctx,
		`SELECT todo_id, open, x, y, width, height FROM todo_stickies WHERE todo_id=?`, todoID,
	))
	if err == sql.ErrNoRows {
		return model.TodoSticky{}, false, nil
	}
	return out, err == nil, err
}

// OpenTodoStickies 列出退出前仍处于打开状态的待办便签。
func (s *Store) OpenTodoStickies(ctx context.Context) ([]model.TodoSticky, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT todo_id, open, x, y, width, height FROM todo_stickies WHERE open=1 ORDER BY todo_id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.TodoSticky
	for rows.Next() {
		sticky, err := scanTodoSticky(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sticky)
	}
	return out, rows.Err()
}

// migrate 创建基线表结构与索引；对旧库按列增量 ALTER，并用设置表记录 schema_version。
func (s *Store) migrate(ctx context.Context) error {
	const ddl = `
PRAGMA foreign_keys = ON;
CREATE TABLE IF NOT EXISTS settings (
	k TEXT PRIMARY KEY,
	v TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS todos (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	detail TEXT NOT NULL DEFAULT '',
	priority INTEGER NOT NULL DEFAULT 0,
	done INTEGER NOT NULL DEFAULT 0,
	due_at TEXT,
	item_color TEXT NOT NULL DEFAULT '',
	list_bg_color TEXT NOT NULL DEFAULT '',
	recurrence TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_todos_done_priority ON todos(done, priority DESC, due_at);
CREATE TABLE IF NOT EXISTS todo_reminders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	todo_id INTEGER NOT NULL REFERENCES todos(id) ON DELETE CASCADE,
	kind TEXT NOT NULL,
	offset_mins INTEGER NOT NULL DEFAULT 0,
	desktop INTEGER NOT NULL DEFAULT 1,
	dialog INTEGER NOT NULL DEFAULT 0,
	enabled INTEGER NOT NULL DEFAULT 1,
	fired_at TEXT,
	next_at TEXT,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_todo_reminders_todo ON todo_reminders(todo_id);
CREATE INDEX IF NOT EXISTS idx_todo_reminders_next ON todo_reminders(next_at);
CREATE TABLE IF NOT EXISTS todo_stickies (
	todo_id INTEGER PRIMARY KEY REFERENCES todos(id) ON DELETE CASCADE,
	open INTEGER NOT NULL DEFAULT 0,
	x INTEGER NOT NULL DEFAULT 0,
	y INTEGER NOT NULL DEFAULT 0,
	width INTEGER NOT NULL DEFAULT 320,
	height INTEGER NOT NULL DEFAULT 260,
	updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS recurring_tasks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	detail TEXT NOT NULL DEFAULT '',
	priority INTEGER NOT NULL DEFAULT 1,
	enabled INTEGER NOT NULL DEFAULT 1,
	start_at TEXT NOT NULL,
	end_at TEXT,
	effective_start_at TEXT,
	effective_end_at TEXT,
	task_start_offset_mins INTEGER,
	task_end_offset_mins INTEGER,
	schedule_model INTEGER NOT NULL DEFAULT 1,
	all_day INTEGER NOT NULL DEFAULT 0,
	item_color TEXT NOT NULL DEFAULT '',
	list_bg_color TEXT NOT NULL DEFAULT '',
	recurrence TEXT NOT NULL,
	run_time TEXT NOT NULL DEFAULT '',
	run_weekday INTEGER NOT NULL DEFAULT 0,
	run_month INTEGER NOT NULL DEFAULT 0,
	run_day INTEGER NOT NULL DEFAULT 0,
	recur_end_mode TEXT NOT NULL DEFAULT 'never',
	recur_until TEXT,
	max_occurrences INTEGER NOT NULL DEFAULT 0,
	occurrences INTEGER NOT NULL DEFAULT 0,
	next_run_at TEXT,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_recurring_tasks_due ON recurring_tasks(enabled, next_run_at);
CREATE TABLE IF NOT EXISTS recurring_task_reminders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	recurring_task_id INTEGER NOT NULL REFERENCES recurring_tasks(id) ON DELETE CASCADE,
	kind TEXT NOT NULL,
	offset_mins INTEGER NOT NULL DEFAULT 0,
	desktop INTEGER NOT NULL DEFAULT 1,
	dialog INTEGER NOT NULL DEFAULT 0,
	enabled INTEGER NOT NULL DEFAULT 1,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_recurring_task_reminders_task ON recurring_task_reminders(recurring_task_id);
CREATE TABLE IF NOT EXISTS recurring_task_runs (
	recurring_task_id INTEGER NOT NULL REFERENCES recurring_tasks(id) ON DELETE CASCADE,
	scheduled_for TEXT NOT NULL,
	todo_id INTEGER REFERENCES todos(id) ON DELETE SET NULL,
	created_at TEXT NOT NULL,
	PRIMARY KEY(recurring_task_id, scheduled_for)
);
CREATE TABLE IF NOT EXISTS calendar_subscriptions (
	subscription_key TEXT PRIMARY KEY,
	enabled INTEGER NOT NULL DEFAULT 1,
	updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS calendar_cache (
	year INTEGER PRIMARY KEY,
	payload BLOB NOT NULL,
	fetched_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS holiday_events (
	occurrence_key TEXT PRIMARY KEY,
	event_key TEXT NOT NULL,
	year INTEGER NOT NULL,
	date TEXT NOT NULL,
	name TEXT NOT NULL,
	kind TEXT NOT NULL,
	holiday INTEGER NOT NULL DEFAULT 0,
	workday INTEGER NOT NULL DEFAULT 0,
	lunar TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL,
	UNIQUE(event_key, date)
);
CREATE INDEX IF NOT EXISTS idx_holiday_events_year_date ON holiday_events(year, date);
CREATE TABLE IF NOT EXISTS holiday_event_settings (
	event_key TEXT PRIMARY KEY,
	enabled INTEGER NOT NULL DEFAULT 0,
	year_mode TEXT NOT NULL DEFAULT 'all',
	year_start INTEGER NOT NULL DEFAULT 0,
	year_count INTEGER NOT NULL DEFAULT 0,
	years TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS holiday_reminder_rules (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	event_key TEXT NOT NULL REFERENCES holiday_event_settings(event_key) ON DELETE CASCADE,
	offset_days INTEGER NOT NULL DEFAULT 0,
	time_of_day TEXT NOT NULL DEFAULT '10:00',
	notify INTEGER NOT NULL DEFAULT 1,
	create_todo INTEGER NOT NULL DEFAULT 0,
	enabled INTEGER NOT NULL DEFAULT 1,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_holiday_rules_event ON holiday_reminder_rules(event_key);
CREATE TABLE IF NOT EXISTS holiday_deliveries (
	rule_id INTEGER NOT NULL REFERENCES holiday_reminder_rules(id) ON DELETE CASCADE,
	occurrence_key TEXT NOT NULL REFERENCES holiday_events(occurrence_key) ON DELETE CASCADE,
	action TEXT NOT NULL,
	delivered_at TEXT NOT NULL,
	todo_id INTEGER REFERENCES todos(id) ON DELETE SET NULL,
	PRIMARY KEY(rule_id, occurrence_key, action)
);
CREATE TABLE IF NOT EXISTS calendar_sync_state (
	year INTEGER PRIMARY KEY,
	last_attempt_month TEXT NOT NULL DEFAULT '',
	last_success_at TEXT,
	public_source TEXT NOT NULL DEFAULT '',
	warning TEXT NOT NULL DEFAULT ''
);
`
	if _, err := s.db.ExecContext(ctx, ddl); err != nil {
		return err
	}
	if err := s.ensureTodoColumn(ctx, "recurrence", `ALTER TABLE todos ADD COLUMN recurrence TEXT NOT NULL DEFAULT ''`); err != nil {
		return err
	}
	if err := s.ensureTodoColumn(ctx, "list_bg_color", `ALTER TABLE todos ADD COLUMN list_bg_color TEXT NOT NULL DEFAULT ''`); err != nil {
		return err
	}
	if err := s.ensureReminderColumn(ctx, "enabled", `ALTER TABLE todo_reminders ADD COLUMN enabled INTEGER NOT NULL DEFAULT 1`); err != nil {
		return err
	}
	if err := s.ensureReminderColumn(ctx, "fired_at", `ALTER TABLE todo_reminders ADD COLUMN fired_at TEXT`); err != nil {
		return err
	}
	holidaySettingCols := []struct {
		name     string
		alterSQL string
	}{
		{"year_mode", `ALTER TABLE holiday_event_settings ADD COLUMN year_mode TEXT NOT NULL DEFAULT 'all'`},
		{"year_start", `ALTER TABLE holiday_event_settings ADD COLUMN year_start INTEGER NOT NULL DEFAULT 0`},
		{"year_count", `ALTER TABLE holiday_event_settings ADD COLUMN year_count INTEGER NOT NULL DEFAULT 0`},
		{"years", `ALTER TABLE holiday_event_settings ADD COLUMN years TEXT NOT NULL DEFAULT ''`},
	}
	for _, column := range holidaySettingCols {
		if err := s.ensureHolidaySettingColumn(ctx, column.name, column.alterSQL); err != nil {
			return err
		}
	}
	recurringPointCols := []struct {
		name     string
		alterSQL string
	}{
		{"run_time", `ALTER TABLE recurring_tasks ADD COLUMN run_time TEXT NOT NULL DEFAULT ''`},
		{"run_weekday", `ALTER TABLE recurring_tasks ADD COLUMN run_weekday INTEGER NOT NULL DEFAULT 0`},
		{"run_month", `ALTER TABLE recurring_tasks ADD COLUMN run_month INTEGER NOT NULL DEFAULT 0`},
		{"run_day", `ALTER TABLE recurring_tasks ADD COLUMN run_day INTEGER NOT NULL DEFAULT 0`},
	}
	for _, column := range recurringPointCols {
		if err := s.ensureRecurringColumn(ctx, column.name, column.alterSQL); err != nil {
			return err
		}
	}
	recurringScheduleCols := []struct {
		name     string
		alterSQL string
	}{
		{"effective_start_at", `ALTER TABLE recurring_tasks ADD COLUMN effective_start_at TEXT`},
		{"effective_end_at", `ALTER TABLE recurring_tasks ADD COLUMN effective_end_at TEXT`},
		{"task_start_offset_mins", `ALTER TABLE recurring_tasks ADD COLUMN task_start_offset_mins INTEGER`},
		{"task_end_offset_mins", `ALTER TABLE recurring_tasks ADD COLUMN task_end_offset_mins INTEGER`},
		{"schedule_model", `ALTER TABLE recurring_tasks ADD COLUMN schedule_model INTEGER NOT NULL DEFAULT 0`},
	}
	for _, column := range recurringScheduleCols {
		if err := s.ensureRecurringColumn(ctx, column.name, column.alterSQL); err != nil {
			return err
		}
	}
	if err := s.migrateRecurringScheduleModel(ctx); err != nil {
		return err
	}
	extraCols := []struct {
		name     string
		alterSQL string
	}{
		{"end_at", `ALTER TABLE todos ADD COLUMN end_at TEXT`},
		{"all_day", `ALTER TABLE todos ADD COLUMN all_day INTEGER NOT NULL DEFAULT 0`},
		{"recur_end_mode", `ALTER TABLE todos ADD COLUMN recur_end_mode TEXT NOT NULL DEFAULT ''`},
		{"recur_until", `ALTER TABLE todos ADD COLUMN recur_until TEXT`},
		{"recur_times_left", `ALTER TABLE todos ADD COLUMN recur_times_left INTEGER NOT NULL DEFAULT 0`},
		{"reminder_kind", `ALTER TABLE todos ADD COLUMN reminder_kind TEXT`},
		{"reminder_offset_mins", `ALTER TABLE todos ADD COLUMN reminder_offset_mins INTEGER NOT NULL DEFAULT 0`},
		{"reminder_desktop", `ALTER TABLE todos ADD COLUMN reminder_desktop INTEGER NOT NULL DEFAULT 1`},
		{"reminder_dialog", `ALTER TABLE todos ADD COLUMN reminder_dialog INTEGER NOT NULL DEFAULT 0`},
		{"next_reminder_at", `ALTER TABLE todos ADD COLUMN next_reminder_at TEXT`},
		{"source_recurring_id", `ALTER TABLE todos ADD COLUMN source_recurring_id INTEGER`},
		{"source_recurring_at", `ALTER TABLE todos ADD COLUMN source_recurring_at TEXT`},
		{"source_holiday_key", `ALTER TABLE todos ADD COLUMN source_holiday_key TEXT NOT NULL DEFAULT ''`},
		{"source_holiday_date", `ALTER TABLE todos ADD COLUMN source_holiday_date TEXT NOT NULL DEFAULT ''`},
		{"source_holiday_name", `ALTER TABLE todos ADD COLUMN source_holiday_name TEXT NOT NULL DEFAULT ''`},
	}
	for _, c := range extraCols {
		if err := s.ensureTodoColumn(ctx, c.name, c.alterSQL); err != nil {
			return err
		}
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE todos SET reminder_kind = 'after_start', reminder_offset_mins = 0,
		reminder_desktop = 1, reminder_dialog = 0, next_reminder_at = due_at
		WHERE reminder_kind IS NULL AND due_at IS NOT NULL AND TRIM(due_at) != ''`)
	if err := s.ensureTodoColumn(ctx, "parent_id", `ALTER TABLE todos ADD COLUMN parent_id INTEGER NOT NULL DEFAULT 0`); err != nil {
		return err
	}
	_, _ = s.db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_todos_parent ON todos(parent_id)`)
	_, _ = s.db.ExecContext(ctx, `CREATE UNIQUE INDEX IF NOT EXISTS idx_todos_holiday_source
		ON todos(source_holiday_key, source_holiday_date)
		WHERE source_holiday_key != '' AND source_holiday_date != ''`)
	_, _ = s.db.ExecContext(ctx, `INSERT INTO todo_reminders(todo_id, kind, offset_mins, desktop, dialog, next_at, created_at, updated_at)
		SELECT id, reminder_kind, reminder_offset_mins, reminder_desktop, reminder_dialog, next_reminder_at, created_at, updated_at
		FROM todos
		WHERE reminder_kind IS NOT NULL AND TRIM(reminder_kind) != '' AND reminder_kind != 'none'
		  AND NOT EXISTS (SELECT 1 FROM todo_reminders WHERE todo_reminders.todo_id = todos.id)`)
	return s.ensureSchemaMeta(ctx)
}

func (s *Store) migrateRecurringScheduleModel(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id,start_at,end_at,recurrence,run_time,run_weekday,run_month,run_day,recur_end_mode,recur_until FROM recurring_tasks WHERE schedule_model=0`)
	if err != nil {
		return err
	}
	type legacyRecurring struct {
		id                           int64
		startAt, endAt, recurUntil   sql.NullString
		recurrence, runTime          string
		runWeekday, runMonth, runDay int
		recurEnd                     string
	}
	var items []legacyRecurring
	for rows.Next() {
		var item legacyRecurring
		if err := rows.Scan(&item.id, &item.startAt, &item.endAt, &item.recurrence, &item.runTime, &item.runWeekday, &item.runMonth, &item.runDay, &item.recurEnd, &item.recurUntil); err != nil {
			rows.Close()
			return err
		}
		items = append(items, item)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, legacy := range items {
		anchor, err := time.Parse(time.RFC3339, legacy.startAt.String)
		if err != nil {
			continue
		}
		item := model.RecurringTask{StartAt: anchor, Recurrence: model.Recurrence(legacy.recurrence), RunTime: legacy.runTime, RunWeekday: legacy.runWeekday, RunMonth: legacy.runMonth, RunDay: legacy.runDay}
		model.NormalizeRecurringPoint(&item)
		firstRun := model.FirstRecurringRun(item)
		startOffset := int(anchor.Sub(firstRun).Round(time.Minute) / time.Minute)
		var endOffset any
		if legacy.endAt.Valid {
			if value, err := time.Parse(time.RFC3339, legacy.endAt.String); err == nil {
				endOffset = int(value.Sub(firstRun).Round(time.Minute) / time.Minute)
			}
		}
		var effectiveEnd any
		recurEnd := legacy.recurEnd
		if model.RecurEndMode(recurEnd) == model.RecurEndUntil && legacy.recurUntil.Valid {
			if value, err := time.Parse(time.RFC3339, legacy.recurUntil.String); err == nil {
				local := value.In(time.Local)
				endOfDay := time.Date(local.Year(), local.Month(), local.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), local.Location())
				effectiveEnd = endOfDay.UTC().Format(time.RFC3339)
				recurEnd = string(model.RecurEndNever)
			}
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE recurring_tasks SET effective_end_at=?,task_start_offset_mins=?,task_end_offset_mins=?,schedule_model=1,recur_end_mode=?,recur_until=NULL WHERE id=?`, effectiveEnd, startOffset, endOffset, recurEnd, legacy.id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ensureReminderColumn(ctx context.Context, name, alterSQL string) error {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('todo_reminders') WHERE name=?`, name).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := s.db.ExecContext(ctx, alterSQL)
		return err
	}
	return nil
}

func (s *Store) ensureHolidaySettingColumn(ctx context.Context, name, alterSQL string) error {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('holiday_event_settings') WHERE name=?`, name).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := s.db.ExecContext(ctx, alterSQL)
		return err
	}
	return nil
}

func (s *Store) ensureRecurringColumn(ctx context.Context, name, alterSQL string) error {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('recurring_tasks') WHERE name=?`, name).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := s.db.ExecContext(ctx, alterSQL)
		return err
	}
	return nil
}

// ensureTodoColumn 若 todos 表中不存在某列则执行对应 ALTER（幂等）。
func (s *Store) ensureTodoColumn(ctx context.Context, name, alterSQL string) error {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('todos') WHERE name=?`, name).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := s.db.ExecContext(ctx, alterSQL); err != nil {
			return err
		}
	}
	return nil
}

// ensureSchemaMeta 确保 settings.schema_version 存在；首次写入当前 currentSchema。
func (s *Store) ensureSchemaMeta(ctx context.Context) error {
	var v string
	err := s.db.QueryRowContext(ctx, `SELECT v FROM settings WHERE k=?`, schemaKeyVersion).Scan(&v)
	if err == sql.ErrNoRows {
		_, err = s.db.ExecContext(ctx, `INSERT INTO settings(k,v) VALUES(?,?)`, schemaKeyVersion, fmt.Sprint(currentSchema))
		return err
	}
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE settings SET v=? WHERE k=?`, fmt.Sprint(currentSchema), schemaKeyVersion)
	return err
}

// Settings 从 settings KV 表拼出结构化设置；未知键跳过，缺省布尔/列表限制回退默认值。
func (s *Store) Settings(ctx context.Context) (model.Settings, error) {
	out := model.DefaultSettings()
	quietHoursKeySeen := false
	overlayListLimitSeen := false
	dockEdgeAutoHideSeen := false
	stickyEdgeAutoHideSeen := false
	legacyEdgeAutoHideSeen := false
	legacyEdgeAutoHide := false
	rows, err := s.db.QueryContext(ctx, `SELECT k, v FROM settings`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return out, err
		}
		switch k {
		case "theme_primary_hex":
			out.ThemePrimaryHex = v
		case "theme_season":
			out.ThemeSeason = model.NormalizeThemeSeason(v)
		case "theme_variant":
			out.ThemeVariant = model.NormalizeThemeVariant(v)
		case "theme_user_preset":
			out.ThemeUserPreset = v
		case "theme_pack_id":
			out.ThemePackID = v
		case "ui_language":
			out.UILanguage = model.NormalizeUILang(v)
		case "ui_scale":
			if n, err := strconv.Atoi(v); err == nil {
				out.UIScale = model.NormalizeUIScale(n)
			}
		case "ui_font_size":
			if n, err := strconv.Atoi(v); err == nil {
				out.UIFontSize = model.NormalizeUIFontSize(n)
			}
		case "show_daily_quote":
			out.ShowDailyQuote = v == "1" || v == "true"
		case "overlay_alpha":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayAlpha = model.NormalizeOverlayAlpha(n)
			}
		case "overlay_text_alpha":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayTextAlpha = model.NormalizeOverlayTextAlpha(n)
			}
		case "overlay_backdrop_mode":
			out.OverlayBackdropMode = model.NormalizeOverlayBackdropMode(v)
		case "overlay_button_bg_alpha":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayButtonBgAlpha = model.NormalizeOverlayButtonBgAlpha(n)
			}
		case "overlay_blur_strength":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayBlurStrength = model.NormalizeOverlayBlurStrength(n)
			}
		case "autostart":
			out.Autostart = v == "1" || v == "true"
		case "window_mode":
			out.WindowMode = model.NormalizeWindowMode(v)
		case "click_through":
			out.ClickThrough = v == "1" || v == "true"
		case "quiet_hours_enabled":
			quietHoursKeySeen = true
			out.QuietHoursEnabled = v == "1" || v == "true"
		case "quiet_start":
			out.QuietStart = v
		case "quiet_end":
			out.QuietEnd = v
		case "notify_desktop":
			out.NotifyDesktop = v == "1" || v == "true"
		case "notify_dialog":
			out.NotifyDialog = v == "1" || v == "true"
		case "log_level":
			out.LogLevel = model.NormalizeLogLevel(v)
		case "log_retention_days":
			if n, err := strconv.Atoi(v); err == nil {
				out.LogRetentionDays = model.NormalizeLogRetentionDays(n)
			}
		case "close_action":
			out.CloseAction = model.NormalizeCloseAction(v)
		case "close_remember":
			out.CloseRemember = v == "1" || v == "true"
		case "overlay_list_limit":
			overlayListLimitSeen = true
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayListLimit = model.NormalizeOverlayListLimit(n)
			}
		case "overlay_show_detail":
			out.OverlayShowDetail = v == "1" || v == "true"
		case "overlay_through_button_enabled":
			out.OverlayThroughButtonEnabled = v == "1" || v == "true"
		case "window_snap_enabled":
			out.WindowSnapEnabled = v == "1" || v == "true"
		case "edge_auto_hide_enabled":
			legacyEdgeAutoHideSeen = true
			legacyEdgeAutoHide = v == "1" || v == "true"
		case "dock_edge_auto_hide_enabled":
			dockEdgeAutoHideSeen = true
			out.DockEdgeAutoHideEnabled = v == "1" || v == "true"
		case "sticky_edge_auto_hide_enabled":
			stickyEdgeAutoHideSeen = true
			out.StickyEdgeAutoHideEnabled = v == "1" || v == "true"
		case "edge_reveal_mode":
			out.EdgeRevealMode = model.NormalizeEdgeRevealMode(v)
		case "overlay_open":
			out.OverlayOpen = v == "1" || v == "true"
		case "overlay_has_geom":
			out.OverlayHasGeom = v == "1" || v == "true"
		case "overlay_x":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayX = n
			}
		case "overlay_y":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayY = n
			}
		case "overlay_w":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayW = n
			}
		case "overlay_h":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayH = n
			}
		case "overlay_folded":
			out.OverlayFolded = v == "1" || v == "true"
		}
	}
	if !overlayListLimitSeen {
		out.OverlayListLimit = model.DefaultSettings().OverlayListLimit
	}
	if out.OverlayTextAlpha == 0 {
		out.OverlayTextAlpha = model.DefaultSettings().OverlayTextAlpha
	}
	if out.OverlayBackdropMode == "" {
		out.OverlayBackdropMode = model.DefaultSettings().OverlayBackdropMode
	}
	if out.OverlayButtonBgAlpha == 0 {
		out.OverlayButtonBgAlpha = model.DefaultSettings().OverlayButtonBgAlpha
	}
	if out.OverlayBlurStrength == 0 {
		out.OverlayBlurStrength = model.DefaultSettings().OverlayBlurStrength
	}
	out.LogRetentionDays = model.NormalizeLogRetentionDays(out.LogRetentionDays)
	if !quietHoursKeySeen {
		out.QuietHoursEnabled = strings.TrimSpace(out.QuietStart) != "" && strings.TrimSpace(out.QuietEnd) != ""
	}
	if legacyEdgeAutoHideSeen {
		if !dockEdgeAutoHideSeen {
			out.DockEdgeAutoHideEnabled = legacyEdgeAutoHide
		}
		if !stickyEdgeAutoHideSeen {
			out.StickyEdgeAutoHideEnabled = legacyEdgeAutoHide
		}
	}
	return out, rows.Err()
}

// SaveSettings 在单事务中用 upsert 写入全部设置键并最终固定 schema_version。
func (s *Store) SaveSettings(ctx context.Context, st model.Settings) error {
	st = model.NormalizeEdgeAutoHide(st)
	st.EdgeRevealMode = model.NormalizeEdgeRevealMode(string(st.EdgeRevealMode))
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	upsert := func(k, v string) error {
		_, e := tx.ExecContext(ctx,
			`INSERT INTO settings(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`,
			k, v,
		)
		return e
	}
	if err := upsert("theme_primary_hex", st.ThemePrimaryHex); err != nil {
		return err
	}
	if err := upsert("theme_season", string(st.ThemeSeason)); err != nil {
		return err
	}
	if err := upsert("theme_variant", string(st.ThemeVariant)); err != nil {
		return err
	}
	if err := upsert("theme_user_preset", st.ThemeUserPreset); err != nil {
		return err
	}
	if err := upsert("theme_pack_id", st.ThemePackID); err != nil {
		return err
	}
	if err := upsert("ui_language", string(st.UILanguage)); err != nil {
		return err
	}
	if err := upsert("ui_scale", strconv.Itoa(model.NormalizeUIScale(st.UIScale))); err != nil {
		return err
	}
	if err := upsert("ui_font_size", strconv.Itoa(model.NormalizeUIFontSize(st.UIFontSize))); err != nil {
		return err
	}
	showDailyQuote := "false"
	if st.ShowDailyQuote {
		showDailyQuote = "true"
	}
	if err := upsert("show_daily_quote", showDailyQuote); err != nil {
		return err
	}
	oal := model.NormalizeOverlayAlpha(st.OverlayAlpha)
	if oal == 0 {
		oal = model.DefaultSettings().OverlayAlpha
	}
	if err := upsert("overlay_alpha", strconv.Itoa(oal)); err != nil {
		return err
	}
	otal := st.OverlayTextAlpha
	if otal == 0 {
		otal = model.DefaultSettings().OverlayTextAlpha
	}
	otal = model.NormalizeOverlayTextAlpha(otal)
	if err := upsert("overlay_text_alpha", strconv.Itoa(otal)); err != nil {
		return err
	}
	if err := upsert("overlay_backdrop_mode", string(model.NormalizeOverlayBackdropMode(string(st.OverlayBackdropMode)))); err != nil {
		return err
	}
	obga := st.OverlayButtonBgAlpha
	if obga == 0 {
		obga = model.DefaultSettings().OverlayButtonBgAlpha
	}
	obga = model.NormalizeOverlayButtonBgAlpha(obga)
	if err := upsert("overlay_button_bg_alpha", strconv.Itoa(obga)); err != nil {
		return err
	}
	obs := st.OverlayBlurStrength
	if obs == 0 {
		obs = model.DefaultSettings().OverlayBlurStrength
	}
	if err := upsert("overlay_blur_strength", strconv.Itoa(model.NormalizeOverlayBlurStrength(obs))); err != nil {
		return err
	}
	ast := "false"
	if st.Autostart {
		ast = "true"
	}
	if err := upsert("autostart", ast); err != nil {
		return err
	}
	if err := upsert("window_mode", string(model.NormalizeWindowMode(string(st.WindowMode)))); err != nil {
		return err
	}
	ct := "false"
	if st.ClickThrough {
		ct = "true"
	}
	if err := upsert("click_through", ct); err != nil {
		return err
	}
	qhe := "false"
	if st.QuietHoursEnabled {
		qhe = "true"
	}
	if err := upsert("quiet_hours_enabled", qhe); err != nil {
		return err
	}
	if err := upsert("quiet_start", st.QuietStart); err != nil {
		return err
	}
	if err := upsert("quiet_end", st.QuietEnd); err != nil {
		return err
	}
	nd := "false"
	if st.NotifyDesktop {
		nd = "true"
	}
	if err := upsert("notify_desktop", nd); err != nil {
		return err
	}
	ng := "false"
	if st.NotifyDialog {
		ng = "true"
	}
	if err := upsert("notify_dialog", ng); err != nil {
		return err
	}
	ll := string(st.LogLevel)
	if ll == "" {
		ll = string(model.LogLevelInfo)
	}
	if err := upsert("log_level", ll); err != nil {
		return err
	}
	if err := upsert("log_retention_days", strconv.Itoa(model.NormalizeLogRetentionDays(st.LogRetentionDays))); err != nil {
		return err
	}
	if err := upsert("close_action", string(model.NormalizeCloseAction(string(st.CloseAction)))); err != nil {
		return err
	}
	cr := "false"
	if st.CloseRemember {
		cr = "true"
	}
	if err := upsert("close_remember", cr); err != nil {
		return err
	}
	lim := model.NormalizeOverlayListLimit(st.OverlayListLimit)
	if err := upsert("overlay_list_limit", strconv.Itoa(lim)); err != nil {
		return err
	}
	osd := "false"
	if st.OverlayShowDetail {
		osd = "true"
	}
	if err := upsert("overlay_show_detail", osd); err != nil {
		return err
	}
	otbe := "false"
	if st.OverlayThroughButtonEnabled {
		otbe = "true"
	}
	if err := upsert("overlay_through_button_enabled", otbe); err != nil {
		return err
	}
	wse := "false"
	if st.WindowSnapEnabled {
		wse = "true"
	}
	if err := upsert("window_snap_enabled", wse); err != nil {
		return err
	}
	dockAutoHide := strconv.FormatBool(st.DockEdgeAutoHideEnabled)
	if err := upsert("dock_edge_auto_hide_enabled", dockAutoHide); err != nil {
		return err
	}
	stickyAutoHide := strconv.FormatBool(st.StickyEdgeAutoHideEnabled)
	if err := upsert("sticky_edge_auto_hide_enabled", stickyAutoHide); err != nil {
		return err
	}
	if err := upsert("edge_reveal_mode", string(st.EdgeRevealMode)); err != nil {
		return err
	}
	oo := "false"
	if st.OverlayOpen {
		oo = "true"
	}
	if err := upsert("overlay_open", oo); err != nil {
		return err
	}
	ohg := "false"
	if st.OverlayHasGeom {
		ohg = "true"
	}
	if err := upsert("overlay_has_geom", ohg); err != nil {
		return err
	}
	if err := upsert("overlay_x", strconv.Itoa(st.OverlayX)); err != nil {
		return err
	}
	if err := upsert("overlay_y", strconv.Itoa(st.OverlayY)); err != nil {
		return err
	}
	if err := upsert("overlay_w", strconv.Itoa(st.OverlayW)); err != nil {
		return err
	}
	if err := upsert("overlay_h", strconv.Itoa(st.OverlayH)); err != nil {
		return err
	}
	of := "false"
	if st.OverlayFolded {
		of = "true"
	}
	if err := upsert("overlay_folded", of); err != nil {
		return err
	}
	if err := upsert(schemaKeyVersion, fmt.Sprint(currentSchema)); err != nil {
		return err
	}
	return tx.Commit()
}

const todoSelectCols = `id, parent_id, title, detail, priority, done, due_at, end_at, all_day, item_color, list_bg_color, recurrence, recur_end_mode, recur_until, recur_times_left, reminder_kind, reminder_offset_mins, reminder_desktop, reminder_dialog, next_reminder_at, source_recurring_id, source_recurring_at, source_holiday_key, source_holiday_date, source_holiday_name, created_at, updated_at`

// todoSelectFrom 生成 SELECT 列清单，插入/扫描逻辑必须与之对齐。
func todoSelectFrom() string {
	return `SELECT ` + todoSelectCols + ` FROM todos`
}

// formatTimePtr nil 写入 SQL NULL；非 nil 以 UTC RFC3339 存库以保证比较一致。
func formatTimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(time.RFC3339)
}

// boolToInt SQLite 无原生布尔，用 0/1 整数列表示。
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullablePositiveInt(value int64) any {
	if value <= 0 {
		return nil
	}
	return value
}

// ListTodos 按「未完成优先 → 优先级降序 → 有到期优先 → 到期升序」加载全部行。
func (s *Store) ListTodos(ctx context.Context) ([]model.Todo, error) {
	rows, err := s.db.QueryContext(ctx,
		todoSelectFrom()+` ORDER BY done ASC, priority DESC,
		 CASE WHEN parent_id IS NULL OR parent_id = 0 THEN 0 ELSE 1 END,
		 parent_id ASC,
		 CASE WHEN due_at IS NULL THEN 1 ELSE 0 END, due_at ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Todo
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return s.attachReminderRules(ctx, list)
}

// scanTimes 容错解析 created_at/updated_at（RFC3339 与带纳秒变体）。
func scanTimes(createdRaw, updatedRaw string, t *model.Todo) {
	if s := strings.TrimSpace(createdRaw); s != "" {
		if ts, err := time.Parse(time.RFC3339, s); err == nil {
			t.CreatedAt = ts
		} else if ts, err := time.Parse(time.RFC3339Nano, s); err == nil {
			t.CreatedAt = ts
		}
	}
	if s := strings.TrimSpace(updatedRaw); s != "" {
		if ts, err := time.Parse(time.RFC3339, s); err == nil {
			t.UpdatedAt = ts
		} else if ts, err := time.Parse(time.RFC3339Nano, s); err == nil {
			t.UpdatedAt = ts
		}
	}
}

// parseRFC3339Ptr 将可空字符串列转为 *time.Time（无效或空则保持 nil）。
func parseRFC3339Ptr(ns sql.NullString, dest **time.Time) {
	if ns.Valid && strings.TrimSpace(ns.String) != "" {
		if p, err := time.Parse(time.RFC3339, ns.String); err == nil {
			*dest = &p
		}
	}
}

// scanTodo 将一行 SQL 扫描结果映射到 model.Todo（含提醒与重复字段缺省值）。
func scanTodo(sc interface {
	Scan(dest ...any) error
}) (model.Todo, error) {
	var t model.Todo
	var due, endAt, recurUntil, nextRem, sourceRecurringAt sql.NullString
	var sourceRecurringID sql.NullInt64
	var recur, recurEnd string
	var remKindNs sql.NullString
	var allDay, remDesk, remDlg, remOff, recurLeft int
	var cat, uat string
	if err := sc.Scan(
		&t.ID, &t.ParentID, &t.Title, &t.Detail, &t.Priority, &t.Done,
		&due, &endAt, &allDay, &t.ItemColor, &t.ListBgColor, &recur, &recurEnd, &recurUntil, &recurLeft,
		&remKindNs, &remOff, &remDesk, &remDlg, &nextRem, &sourceRecurringID, &sourceRecurringAt,
		&t.SourceHolidayKey, &t.SourceHolidayDate, &t.SourceHolidayName, &cat, &uat,
	); err != nil {
		return t, err
	}
	t.AllDay = allDay != 0
	t.RecurTimesLeft = recurLeft
	t.ReminderOffsetMins = remOff
	t.ReminderDesktop = remDesk != 0
	t.ReminderDialog = remDlg != 0
	t.Recur = model.Recurrence(recur)
	t.RecurEnd = model.RecurEndMode(recurEnd)
	if t.RecurEnd == "" {
		t.RecurEnd = model.RecurEndNever
	}
	if remKindNs.Valid {
		t.ReminderKind = model.ReminderKind(remKindNs.String)
	} else {
		t.ReminderKind = model.ReminderAfterStart
	}
	scanTimes(cat, uat, &t)
	parseRFC3339Ptr(due, &t.DueAt)
	parseRFC3339Ptr(endAt, &t.EndAt)
	parseRFC3339Ptr(recurUntil, &t.RecurUntil)
	parseRFC3339Ptr(nextRem, &t.NextReminderAt)
	if sourceRecurringID.Valid {
		t.SourceRecurringID = sourceRecurringID.Int64
	}
	parseRFC3339Ptr(sourceRecurringAt, &t.SourceRecurringAt)
	return t, nil
}

func scanReminderRule(sc interface {
	Scan(dest ...any) error
}) (model.ReminderRule, error) {
	var r model.ReminderRule
	var firedAt, next sql.NullString
	var kind string
	var desktop, dialog, enabled int
	if err := sc.Scan(&r.ID, &r.TodoID, &kind, &r.OffsetMins, &desktop, &dialog, &enabled, &firedAt, &next); err != nil {
		return r, err
	}
	r.Kind = model.ReminderKind(kind)
	r.Desktop = desktop != 0
	r.Dialog = dialog != 0
	r.Enabled = enabled != 0
	parseRFC3339Ptr(firedAt, &r.FiredAt)
	parseRFC3339Ptr(next, &r.NextAt)
	return r, nil
}

func (s *Store) loadReminderRules(ctx context.Context, todoID int64) ([]model.ReminderRule, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, todo_id, kind, offset_mins, desktop, dialog, enabled, fired_at, next_at FROM todo_reminders WHERE todo_id=? ORDER BY id ASC`,
		todoID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rules []model.ReminderRule
	for rows.Next() {
		r, err := scanReminderRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	return rules, rows.Err()
}

func (s *Store) attachReminderRules(ctx context.Context, list []model.Todo) ([]model.Todo, error) {
	for i := range list {
		rules, err := s.loadReminderRules(ctx, list[i].ID)
		if err != nil {
			return nil, err
		}
		if len(rules) > 0 {
			list[i].ReminderRules = rules
		} else {
			model.SyncReminderRules(&list[i])
		}
	}
	return list, nil
}

func saveReminderRulesTx(ctx context.Context, tx *sql.Tx, t *model.Todo, now string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM todo_reminders WHERE todo_id=?`, t.ID); err != nil {
		return err
	}
	model.SyncReminderRules(t)
	for _, r := range t.ReminderRules {
		if r.Kind == "" || r.Kind == model.ReminderNone || !r.Kind.Valid() {
			continue
		}
		next := r.NextAt
		if r.TodoID == 0 {
			r.TodoID = t.ID
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO todo_reminders(todo_id, kind, offset_mins, desktop, dialog, enabled, fired_at, next_at, created_at, updated_at)
			 VALUES(?,?,?,?,?,?,?,?,?,?)`,
			t.ID, string(r.Kind), r.OffsetMins, boolToInt(r.Desktop), boolToInt(r.Dialog), boolToInt(r.Enabled), formatTimePtr(r.FiredAt), formatTimePtr(next), now, now,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// InsertTodo 插入新待办并返回自增 id；写入前重算 next_reminder_at。
func (s *Store) InsertTodo(ctx context.Context, t model.Todo) (int64, error) {
	model.SyncNextReminderAt(&t)
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx,
		`INSERT INTO todos(parent_id,title,detail,priority,done,due_at,end_at,all_day,item_color,list_bg_color,recurrence,recur_end_mode,recur_until,recur_times_left,reminder_kind,reminder_offset_mins,reminder_desktop,reminder_dialog,next_reminder_at,source_recurring_id,source_recurring_at,source_holiday_key,source_holiday_date,source_holiday_name,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.ParentID, t.Title, t.Detail, t.Priority, boolToInt(t.Done),
		formatTimePtr(t.DueAt), formatTimePtr(t.EndAt), boolToInt(t.AllDay),
		t.ItemColor, t.ListBgColor, string(t.Recur), string(t.RecurEnd),
		formatTimePtr(t.RecurUntil), t.RecurTimesLeft,
		string(t.ReminderKind), t.ReminderOffsetMins, boolToInt(t.ReminderDesktop), boolToInt(t.ReminderDialog),
		formatTimePtr(t.NextReminderAt), nullablePositiveInt(t.SourceRecurringID), formatTimePtr(t.SourceRecurringAt),
		t.SourceHolidayKey, t.SourceHolidayDate, t.SourceHolidayName, now, now,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	t.ID = id
	if err := saveReminderRulesTx(ctx, tx, &t, now); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// UpdateTodo 按 id 全量更新一行；写入前重算 next_reminder_at。
func (s *Store) UpdateTodo(ctx context.Context, t model.Todo) error {
	model.SyncNextReminderAt(&t)
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx,
		`UPDATE todos SET parent_id=?, title=?, detail=?, priority=?, done=?, due_at=?, end_at=?, all_day=?, item_color=?, list_bg_color=?, recurrence=?, recur_end_mode=?, recur_until=?, recur_times_left=?, reminder_kind=?, reminder_offset_mins=?, reminder_desktop=?, reminder_dialog=?, next_reminder_at=?, source_recurring_id=?, source_recurring_at=?, source_holiday_key=?, source_holiday_date=?, source_holiday_name=?, updated_at=?
		 WHERE id=?`,
		t.ParentID, t.Title, t.Detail, t.Priority, boolToInt(t.Done),
		formatTimePtr(t.DueAt), formatTimePtr(t.EndAt), boolToInt(t.AllDay),
		t.ItemColor, t.ListBgColor, string(t.Recur), string(t.RecurEnd),
		formatTimePtr(t.RecurUntil), t.RecurTimesLeft,
		string(t.ReminderKind), t.ReminderOffsetMins, boolToInt(t.ReminderDesktop), boolToInt(t.ReminderDialog),
		formatTimePtr(t.NextReminderAt), nullablePositiveInt(t.SourceRecurringID), formatTimePtr(t.SourceRecurringAt),
		t.SourceHolidayKey, t.SourceHolidayDate, t.SourceHolidayName, now, t.ID,
	)
	if err != nil {
		return err
	}
	if err := saveReminderRulesTx(ctx, tx, &t, now); err != nil {
		return err
	}
	return tx.Commit()
}

// CountChildren 统计父项下子待办数量（含已完成）。
func (s *Store) CountChildren(ctx context.Context, parentID int64) (int, error) {
	if parentID <= 0 {
		return 0, nil
	}
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM todos WHERE parent_id=?`, parentID).Scan(&n)
	return n, err
}

// CountUndoneChildren 统计父项下未完成子待办数量。
func (s *Store) CountUndoneChildren(ctx context.Context, parentID int64) (int, error) {
	if parentID <= 0 {
		return 0, nil
	}
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM todos WHERE parent_id=? AND done=0`, parentID).Scan(&n)
	return n, err
}

// SetChildrenDone 将 parent_id 指向给定父项的所有子待办同步为同一完成状态。
func (s *Store) SetChildrenDone(ctx context.Context, parentID int64, done bool) error {
	if parentID <= 0 {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	doneInt := boolToInt(done)
	q := `UPDATE todos SET done=?, updated_at=?`
	args := []any{doneInt, now}
	if done {
		q += `, next_reminder_at=NULL`
	}
	q += ` WHERE parent_id=? AND done!=?`
	args = append(args, parentID, doneInt)
	_, err := s.db.ExecContext(ctx, q, args...)
	return err
}

// DeleteTodo 删除待办及其子待办（parent_id 指向该 id 的行一并删除）。
func (s *Store) DeleteTodo(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM todos WHERE id=? OR parent_id=?`, id, id)
	return err
}

// GetTodo 按键读取单行；不存在时返回 sql.ErrNoRows。
func (s *Store) GetTodo(ctx context.Context, id int64) (model.Todo, error) {
	row := s.db.QueryRowContext(ctx, todoSelectFrom()+` WHERE id=?`, id)
	t, err := scanTodoRow(row)
	if err != nil {
		return t, err
	}
	rules, err := s.loadReminderRules(ctx, t.ID)
	if err != nil {
		return t, err
	}
	t.ReminderRules = rules
	if len(rules) == 0 {
		model.SyncReminderRules(&t)
	}
	return t, nil
}

// scanTodoRow 复用 scanTodo 于 QueryRow 单值结果。
func scanTodoRow(row *sql.Row) (model.Todo, error) {
	return scanTodo(row)
}

// DueNotDone 返回未完成且 next_reminder_at 不晚于给定时刻的待办（提醒循环节流查询）。
func (s *Store) DueNotDone(ctx context.Context, before time.Time) ([]model.Todo, error) {
	rows, err := s.db.QueryContext(ctx,
		todoSelectFrom()+` WHERE done=0 AND next_reminder_at IS NOT NULL AND next_reminder_at <= ?`,
		before.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Todo
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// ReplaceAllData 用于导入备份：以事务重写设置、普通待办与可选循环模板。
type DueReminder struct {
	Todo model.Todo
	Rule model.ReminderRule
}

func prefixedTodoSelectCols(prefix string) string {
	cols := strings.Split(todoSelectCols, ",")
	for i, col := range cols {
		cols[i] = prefix + "." + strings.TrimSpace(col)
	}
	return strings.Join(cols, ", ")
}

func scanDueReminder(sc interface {
	Scan(dest ...any) error
}) (DueReminder, error) {
	var out DueReminder
	var due, endAt, recurUntil, nextRem, sourceRecurringAt, ruleFiredAt, ruleNext sql.NullString
	var sourceRecurringID sql.NullInt64
	var recur, recurEnd, ruleKind string
	var remKindNs sql.NullString
	var allDay, remDesk, remDlg, remOff, recurLeft, ruleDesk, ruleDlg, ruleEnabled int
	var cat, uat string
	if err := sc.Scan(
		&out.Todo.ID, &out.Todo.ParentID, &out.Todo.Title, &out.Todo.Detail, &out.Todo.Priority, &out.Todo.Done,
		&due, &endAt, &allDay, &out.Todo.ItemColor, &out.Todo.ListBgColor, &recur, &recurEnd, &recurUntil, &recurLeft,
		&remKindNs, &remOff, &remDesk, &remDlg, &nextRem, &sourceRecurringID, &sourceRecurringAt,
		&out.Todo.SourceHolidayKey, &out.Todo.SourceHolidayDate, &out.Todo.SourceHolidayName, &cat, &uat,
		&out.Rule.ID, &out.Rule.TodoID, &ruleKind, &out.Rule.OffsetMins, &ruleDesk, &ruleDlg, &ruleEnabled, &ruleFiredAt, &ruleNext,
	); err != nil {
		return out, err
	}
	out.Todo.AllDay = allDay != 0
	out.Todo.RecurTimesLeft = recurLeft
	out.Todo.ReminderOffsetMins = remOff
	out.Todo.ReminderDesktop = remDesk != 0
	out.Todo.ReminderDialog = remDlg != 0
	out.Todo.Recur = model.Recurrence(recur)
	out.Todo.RecurEnd = model.RecurEndMode(recurEnd)
	if out.Todo.RecurEnd == "" {
		out.Todo.RecurEnd = model.RecurEndNever
	}
	if remKindNs.Valid {
		out.Todo.ReminderKind = model.ReminderKind(remKindNs.String)
	} else {
		out.Todo.ReminderKind = model.ReminderAfterStart
	}
	scanTimes(cat, uat, &out.Todo)
	parseRFC3339Ptr(due, &out.Todo.DueAt)
	parseRFC3339Ptr(endAt, &out.Todo.EndAt)
	parseRFC3339Ptr(recurUntil, &out.Todo.RecurUntil)
	parseRFC3339Ptr(nextRem, &out.Todo.NextReminderAt)
	if sourceRecurringID.Valid {
		out.Todo.SourceRecurringID = sourceRecurringID.Int64
	}
	parseRFC3339Ptr(sourceRecurringAt, &out.Todo.SourceRecurringAt)
	out.Rule.Kind = model.ReminderKind(ruleKind)
	out.Rule.Desktop = ruleDesk != 0
	out.Rule.Dialog = ruleDlg != 0
	out.Rule.Enabled = ruleEnabled != 0
	parseRFC3339Ptr(ruleFiredAt, &out.Rule.FiredAt)
	parseRFC3339Ptr(ruleNext, &out.Rule.NextAt)
	out.Todo.ReminderRules = []model.ReminderRule{out.Rule}
	return out, nil
}

func (s *Store) DueReminderRules(ctx context.Context, before time.Time) ([]DueReminder, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+prefixedTodoSelectCols("t")+`, r.id, r.todo_id, r.kind, r.offset_mins, r.desktop, r.dialog, r.enabled, r.fired_at, r.next_at
		 FROM todo_reminders r JOIN todos t ON t.id = r.todo_id
		 WHERE t.done=0 AND r.enabled=1 AND r.next_at IS NOT NULL AND r.next_at <= ?
		 ORDER BY r.next_at ASC, r.id ASC`,
		before.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []DueReminder
	for rows.Next() {
		item, err := scanDueReminder(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s *Store) MarkReminderRuleFired(ctx context.Context, td model.Todo, rule model.ReminderRule, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	nowText := now.UTC().Format(time.RFC3339)
	if _, err := tx.ExecContext(ctx, `UPDATE todo_reminders SET enabled=0, fired_at=?, next_at=NULL, updated_at=? WHERE id=?`, nowText, nowText, rule.ID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE todos
		SET next_reminder_at=(SELECT MIN(next_at) FROM todo_reminders WHERE todo_id=? AND enabled=1 AND next_at IS NOT NULL),
		    updated_at=?
		WHERE id=?`, td.ID, nowText, td.ID); err != nil {
		return err
	}
	row := tx.QueryRowContext(ctx, `SELECT id, todo_id, kind, offset_mins, desktop, dialog, enabled, fired_at, next_at FROM todo_reminders WHERE todo_id=? ORDER BY enabled DESC, id ASC LIMIT 1`, td.ID)
	r, err := scanReminderRule(row)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE todos SET reminder_kind=?, reminder_offset_mins=?, reminder_desktop=?, reminder_dialog=? WHERE id=?`,
			string(r.Kind), r.OffsetMins, boolToInt(r.Desktop), boolToInt(r.Dialog), td.ID)
	} else if err == sql.ErrNoRows {
		_, err = tx.ExecContext(ctx, `UPDATE todos SET reminder_kind='none', reminder_offset_mins=0, reminder_desktop=1, reminder_dialog=0 WHERE id=?`, td.ID)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ReplaceAllData(ctx context.Context, st model.Settings, todos []model.Todo, recurringTasks []model.RecurringTask, calendarSubscriptions map[string]bool, holidayReminderSettings []model.HolidayReminderSetting) error {
	st = model.NormalizeEdgeAutoHide(st)
	st.EdgeRevealMode = model.NormalizeEdgeRevealMode(string(st.EdgeRevealMode))
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM recurring_task_runs`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM todo_reminders`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM todos`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM recurring_tasks`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM calendar_subscriptions`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM holiday_deliveries`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM holiday_reminder_rules`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM holiday_event_settings`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM settings`); err != nil {
		return err
	}
	upsert := func(k, v string) error {
		_, e := tx.ExecContext(ctx,
			`INSERT INTO settings(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`,
			k, v,
		)
		return e
	}
	if err := upsert("theme_primary_hex", st.ThemePrimaryHex); err != nil {
		return err
	}
	if err := upsert("theme_season", string(st.ThemeSeason)); err != nil {
		return err
	}
	if err := upsert("theme_variant", string(st.ThemeVariant)); err != nil {
		return err
	}
	if err := upsert("theme_user_preset", st.ThemeUserPreset); err != nil {
		return err
	}
	if err := upsert("theme_pack_id", st.ThemePackID); err != nil {
		return err
	}
	if err := upsert("ui_language", string(st.UILanguage)); err != nil {
		return err
	}
	if err := upsert("ui_scale", strconv.Itoa(model.NormalizeUIScale(st.UIScale))); err != nil {
		return err
	}
	if err := upsert("ui_font_size", strconv.Itoa(model.NormalizeUIFontSize(st.UIFontSize))); err != nil {
		return err
	}
	showDailyQuote := "false"
	if st.ShowDailyQuote {
		showDailyQuote = "true"
	}
	if err := upsert("show_daily_quote", showDailyQuote); err != nil {
		return err
	}
	oal := model.NormalizeOverlayAlpha(st.OverlayAlpha)
	if oal == 0 {
		oal = model.DefaultSettings().OverlayAlpha
	}
	if err := upsert("overlay_alpha", strconv.Itoa(oal)); err != nil {
		return err
	}
	otal := st.OverlayTextAlpha
	if otal == 0 {
		otal = model.DefaultSettings().OverlayTextAlpha
	}
	otal = model.NormalizeOverlayTextAlpha(otal)
	if err := upsert("overlay_text_alpha", strconv.Itoa(otal)); err != nil {
		return err
	}
	if err := upsert("overlay_backdrop_mode", string(model.NormalizeOverlayBackdropMode(string(st.OverlayBackdropMode)))); err != nil {
		return err
	}
	obga := st.OverlayButtonBgAlpha
	if obga == 0 {
		obga = model.DefaultSettings().OverlayButtonBgAlpha
	}
	obga = model.NormalizeOverlayButtonBgAlpha(obga)
	if err := upsert("overlay_button_bg_alpha", strconv.Itoa(obga)); err != nil {
		return err
	}
	obs := st.OverlayBlurStrength
	if obs == 0 {
		obs = model.DefaultSettings().OverlayBlurStrength
	}
	if err := upsert("overlay_blur_strength", strconv.Itoa(model.NormalizeOverlayBlurStrength(obs))); err != nil {
		return err
	}
	ast := "false"
	if st.Autostart {
		ast = "true"
	}
	if err := upsert("autostart", ast); err != nil {
		return err
	}
	if err := upsert("window_mode", string(model.NormalizeWindowMode(string(st.WindowMode)))); err != nil {
		return err
	}
	ct := "false"
	if st.ClickThrough {
		ct = "true"
	}
	if err := upsert("click_through", ct); err != nil {
		return err
	}
	qhe := "false"
	if st.QuietHoursEnabled {
		qhe = "true"
	}
	if err := upsert("quiet_hours_enabled", qhe); err != nil {
		return err
	}
	if err := upsert("quiet_start", st.QuietStart); err != nil {
		return err
	}
	if err := upsert("quiet_end", st.QuietEnd); err != nil {
		return err
	}
	nd := "false"
	if st.NotifyDesktop {
		nd = "true"
	}
	if err := upsert("notify_desktop", nd); err != nil {
		return err
	}
	ng := "false"
	if st.NotifyDialog {
		ng = "true"
	}
	if err := upsert("notify_dialog", ng); err != nil {
		return err
	}
	ll := string(st.LogLevel)
	if ll == "" {
		ll = string(model.LogLevelInfo)
	}
	if err := upsert("log_level", ll); err != nil {
		return err
	}
	if err := upsert("log_retention_days", strconv.Itoa(model.NormalizeLogRetentionDays(st.LogRetentionDays))); err != nil {
		return err
	}
	if err := upsert("close_action", string(model.NormalizeCloseAction(string(st.CloseAction)))); err != nil {
		return err
	}
	cr := "false"
	if st.CloseRemember {
		cr = "true"
	}
	if err := upsert("close_remember", cr); err != nil {
		return err
	}
	ol := model.NormalizeOverlayListLimit(st.OverlayListLimit)
	if err := upsert("overlay_list_limit", strconv.Itoa(ol)); err != nil {
		return err
	}
	osd := "false"
	if st.OverlayShowDetail {
		osd = "true"
	}
	if err := upsert("overlay_show_detail", osd); err != nil {
		return err
	}
	otbe := "false"
	if st.OverlayThroughButtonEnabled {
		otbe = "true"
	}
	if err := upsert("overlay_through_button_enabled", otbe); err != nil {
		return err
	}
	wse := "false"
	if st.WindowSnapEnabled {
		wse = "true"
	}
	if err := upsert("window_snap_enabled", wse); err != nil {
		return err
	}
	dockAutoHide := strconv.FormatBool(st.DockEdgeAutoHideEnabled)
	if err := upsert("dock_edge_auto_hide_enabled", dockAutoHide); err != nil {
		return err
	}
	stickyAutoHide := strconv.FormatBool(st.StickyEdgeAutoHideEnabled)
	if err := upsert("sticky_edge_auto_hide_enabled", stickyAutoHide); err != nil {
		return err
	}
	if err := upsert("edge_reveal_mode", string(st.EdgeRevealMode)); err != nil {
		return err
	}
	oo := "false"
	if st.OverlayOpen {
		oo = "true"
	}
	if err := upsert("overlay_open", oo); err != nil {
		return err
	}
	ohg := "false"
	if st.OverlayHasGeom {
		ohg = "true"
	}
	if err := upsert("overlay_has_geom", ohg); err != nil {
		return err
	}
	if err := upsert("overlay_x", strconv.Itoa(st.OverlayX)); err != nil {
		return err
	}
	if err := upsert("overlay_y", strconv.Itoa(st.OverlayY)); err != nil {
		return err
	}
	if err := upsert("overlay_w", strconv.Itoa(st.OverlayW)); err != nil {
		return err
	}
	if err := upsert("overlay_h", strconv.Itoa(st.OverlayH)); err != nil {
		return err
	}
	of := "false"
	if st.OverlayFolded {
		of = "true"
	}
	if err := upsert("overlay_folded", of); err != nil {
		return err
	}
	if err := upsert(schemaKeyVersion, fmt.Sprint(currentSchema)); err != nil {
		return err
	}
	nowFn := time.Now().UTC().Format(time.RFC3339)
	for _, key := range DefaultCalendarSubscriptions {
		enabled := true
		if value, ok := calendarSubscriptions[key]; ok {
			enabled = value
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO calendar_subscriptions(subscription_key, enabled, updated_at) VALUES(?,?,?)`, key, boolToInt(enabled), nowFn); err != nil {
			return err
		}
	}
	for _, setting := range holidayReminderSettings {
		if strings.TrimSpace(setting.EventKey) == "" {
			return errors.New("holiday event key is required")
		}
		setting.YearMode = model.NormalizeHolidayYearMode(setting.YearMode)
		setting.Years = model.NormalizeHolidayYears(setting.Years)
		if !validHolidayYearScope(setting) {
			return errors.New("invalid holiday reminder year scope")
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO holiday_event_settings(event_key,enabled,year_mode,year_start,year_count,years,updated_at) VALUES(?,?,?,?,?,?,?)`,
			setting.EventKey, boolToInt(setting.Enabled), setting.YearMode, setting.YearStart, setting.YearCount, encodeHolidayYears(setting.Years), nowFn); err != nil {
			return err
		}
		for _, rule := range setting.Rules {
			if !validHolidayRule(rule) {
				return errors.New("invalid holiday reminder rule")
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO holiday_reminder_rules(event_key,offset_days,time_of_day,notify,create_todo,enabled,created_at,updated_at)
				VALUES(?,?,?,?,?,?,?,?)`, setting.EventKey, rule.OffsetDays, rule.TimeOfDay, boolToInt(rule.Notify), boolToInt(rule.CreateTodo), boolToInt(rule.Enabled), nowFn, nowFn); err != nil {
				return err
			}
		}
	}
	for _, item := range recurringTasks {
		model.NormalizeRecurringPoint(&item)
		created := item.CreatedAt.UTC().Format(time.RFC3339)
		if item.CreatedAt.IsZero() {
			created = nowFn
		}
		updated := item.UpdatedAt.UTC().Format(time.RFC3339)
		if item.UpdatedAt.IsZero() {
			updated = nowFn
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO recurring_tasks(id,title,detail,priority,enabled,start_at,end_at,effective_start_at,effective_end_at,task_start_offset_mins,task_end_offset_mins,schedule_model,all_day,item_color,list_bg_color,recurrence,run_time,run_weekday,run_month,run_day,recur_end_mode,recur_until,max_occurrences,occurrences,next_run_at,created_at,updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			item.ID, item.Title, item.Detail, item.Priority, boolToInt(item.Enabled), item.StartAt.UTC().Format(time.RFC3339), nil, formatTimePtr(item.EffectiveStartAt), formatTimePtr(item.EffectiveEndAt), formatIntPtr(item.TaskStartOffsetMins), formatIntPtr(item.TaskEndOffsetMins), 1, boolToInt(item.AllDay),
			item.ItemColor, item.ListBgColor, string(item.Recurrence), item.RunTime, item.RunWeekday, item.RunMonth, item.RunDay, string(item.RecurEnd), formatTimePtr(item.RecurUntil), item.MaxOccurrences, item.Occurrences,
			formatTimePtr(item.NextRunAt), created, updated,
		); err != nil {
			return err
		}
		if err := saveRecurringReminderRulesTx(ctx, tx, item, updated); err != nil {
			return err
		}
	}
	for i := range todos {
		t := todos[i]
		model.SyncNextReminderAt(&t)
		created := t.CreatedAt.UTC().Format(time.RFC3339)
		if t.CreatedAt.IsZero() {
			created = nowFn
		}
		updated := t.UpdatedAt.UTC().Format(time.RFC3339)
		if t.UpdatedAt.IsZero() {
			updated = nowFn
		}
		res, err := tx.ExecContext(ctx,
			`INSERT INTO todos(parent_id,title,detail,priority,done,due_at,end_at,all_day,item_color,list_bg_color,recurrence,recur_end_mode,recur_until,recur_times_left,reminder_kind,reminder_offset_mins,reminder_desktop,reminder_dialog,next_reminder_at,source_recurring_id,source_recurring_at,source_holiday_key,source_holiday_date,source_holiday_name,created_at,updated_at)
			 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			t.ParentID, t.Title, t.Detail, t.Priority, t.Done,
			formatTimePtr(t.DueAt), formatTimePtr(t.EndAt), boolToInt(t.AllDay),
			t.ItemColor, t.ListBgColor, string(t.Recur), string(t.RecurEnd),
			formatTimePtr(t.RecurUntil), t.RecurTimesLeft,
			string(t.ReminderKind), t.ReminderOffsetMins, boolToInt(t.ReminderDesktop), boolToInt(t.ReminderDialog),
			formatTimePtr(t.NextReminderAt), nullablePositiveInt(t.SourceRecurringID), formatTimePtr(t.SourceRecurringAt),
			t.SourceHolidayKey, t.SourceHolidayDate, t.SourceHolidayName, created, updated,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		t.ID = id
		if err := saveReminderRulesTx(ctx, tx, &t, updated); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// endregion SQLite 持久化
