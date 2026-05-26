// Package storage 提供基于 SQLite（modernc.org/sqlite）的待办与键值设置持久化，并在启动时做轻量迁移。
// region SQLite 持久化
package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"vanilla.xin/shirashi/internal/model"

	_ "modernc.org/sqlite"
)

const (
	schemaKeyVersion = "schema_version"
	currentSchema    = 4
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
	return s.ensureSchemaMeta(ctx)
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
	return err
}

// Settings 从 settings KV 表拼出结构化设置；未知键跳过，缺省布尔/列表限制回退默认值。
func (s *Store) Settings(ctx context.Context) (model.Settings, error) {
	out := model.DefaultSettings()
	quietHoursKeySeen := false
	overlayListLimitSeen := false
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
		case "overlay_alpha":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayAlpha = model.NormalizeOverlayAlpha(n)
			}
		case "overlay_text_alpha":
			if n, err := strconv.Atoi(v); err == nil {
				out.OverlayTextAlpha = model.NormalizeOverlayTextAlpha(n)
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
	out.LogRetentionDays = model.NormalizeLogRetentionDays(out.LogRetentionDays)
	if !quietHoursKeySeen {
		out.QuietHoursEnabled = strings.TrimSpace(out.QuietStart) != "" && strings.TrimSpace(out.QuietEnd) != ""
	}
	return out, rows.Err()
}

// SaveSettings 在单事务中用 upsert 写入全部设置键并最终固定 schema_version。
func (s *Store) SaveSettings(ctx context.Context, st model.Settings) error {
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
		ll = string(model.LogLevelAuto)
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

const todoSelectCols = `id, parent_id, title, detail, priority, done, due_at, end_at, all_day, item_color, list_bg_color, recurrence, recur_end_mode, recur_until, recur_times_left, reminder_kind, reminder_offset_mins, reminder_desktop, reminder_dialog, next_reminder_at, created_at, updated_at`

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
	return list, rows.Err()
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
	var due, endAt, recurUntil, nextRem sql.NullString
	var recur, recurEnd string
	var remKindNs sql.NullString
	var allDay, remDesk, remDlg, remOff, recurLeft int
	var cat, uat string
	if err := sc.Scan(
		&t.ID, &t.ParentID, &t.Title, &t.Detail, &t.Priority, &t.Done,
		&due, &endAt, &allDay, &t.ItemColor, &t.ListBgColor, &recur, &recurEnd, &recurUntil, &recurLeft,
		&remKindNs, &remOff, &remDesk, &remDlg, &nextRem, &cat, &uat,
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
	return t, nil
}

// InsertTodo 插入新待办并返回自增 id；写入前重算 next_reminder_at。
func (s *Store) InsertTodo(ctx context.Context, t model.Todo) (int64, error) {
	model.SyncNextReminderAt(&t)
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO todos(parent_id,title,detail,priority,done,due_at,end_at,all_day,item_color,list_bg_color,recurrence,recur_end_mode,recur_until,recur_times_left,reminder_kind,reminder_offset_mins,reminder_desktop,reminder_dialog,next_reminder_at,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.ParentID, t.Title, t.Detail, t.Priority, boolToInt(t.Done),
		formatTimePtr(t.DueAt), formatTimePtr(t.EndAt), boolToInt(t.AllDay),
		t.ItemColor, t.ListBgColor, string(t.Recur), string(t.RecurEnd),
		formatTimePtr(t.RecurUntil), t.RecurTimesLeft,
		string(t.ReminderKind), t.ReminderOffsetMins, boolToInt(t.ReminderDesktop), boolToInt(t.ReminderDialog),
		formatTimePtr(t.NextReminderAt), now, now,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateTodo 按 id 全量更新一行；写入前重算 next_reminder_at。
func (s *Store) UpdateTodo(ctx context.Context, t model.Todo) error {
	model.SyncNextReminderAt(&t)
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx,
		`UPDATE todos SET parent_id=?, title=?, detail=?, priority=?, done=?, due_at=?, end_at=?, all_day=?, item_color=?, list_bg_color=?, recurrence=?, recur_end_mode=?, recur_until=?, recur_times_left=?, reminder_kind=?, reminder_offset_mins=?, reminder_desktop=?, reminder_dialog=?, next_reminder_at=?, updated_at=?
		 WHERE id=?`,
		t.ParentID, t.Title, t.Detail, t.Priority, boolToInt(t.Done),
		formatTimePtr(t.DueAt), formatTimePtr(t.EndAt), boolToInt(t.AllDay),
		t.ItemColor, t.ListBgColor, string(t.Recur), string(t.RecurEnd),
		formatTimePtr(t.RecurUntil), t.RecurTimesLeft,
		string(t.ReminderKind), t.ReminderOffsetMins, boolToInt(t.ReminderDesktop), boolToInt(t.ReminderDialog),
		formatTimePtr(t.NextReminderAt), now, t.ID,
	)
	return err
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
	return scanTodoRow(row)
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

// ReplaceAllData 用于导入备份：清空 todos/settings 后以事务重写（与 Export 互为逆操作）。
func (s *Store) ReplaceAllData(ctx context.Context, st model.Settings, todos []model.Todo) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM todos`); err != nil {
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
		ll = string(model.LogLevelAuto)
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
		_, err := tx.ExecContext(ctx,
			`INSERT INTO todos(parent_id,title,detail,priority,done,due_at,end_at,all_day,item_color,list_bg_color,recurrence,recur_end_mode,recur_until,recur_times_left,reminder_kind,reminder_offset_mins,reminder_desktop,reminder_dialog,next_reminder_at,created_at,updated_at)
			 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			t.ParentID, t.Title, t.Detail, t.Priority, t.Done,
			formatTimePtr(t.DueAt), formatTimePtr(t.EndAt), boolToInt(t.AllDay),
			t.ItemColor, t.ListBgColor, string(t.Recur), string(t.RecurEnd),
			formatTimePtr(t.RecurUntil), t.RecurTimesLeft,
			string(t.ReminderKind), t.ReminderOffsetMins, boolToInt(t.ReminderDesktop), boolToInt(t.ReminderDialog),
			formatTimePtr(t.NextReminderAt), created, updated,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// endregion SQLite 持久化
