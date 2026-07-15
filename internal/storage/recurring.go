package storage

import (
	"context"
	"database/sql"
	"time"

	"vanilla.xin/shirashi/internal/model"
)

const recurringSelectCols = `id, title, detail, priority, enabled, start_at, end_at, all_day, item_color, list_bg_color, recurrence, recur_end_mode, recur_until, max_occurrences, occurrences, next_run_at, created_at, updated_at`

func scanRecurringTask(sc interface{ Scan(dest ...any) error }) (model.RecurringTask, error) {
	var out model.RecurringTask
	var enabled, allDay int
	var startAt, createdAt, updatedAt string
	var endAt, recurUntil, nextRunAt sql.NullString
	var recurrence, recurEnd string
	if err := sc.Scan(
		&out.ID, &out.Title, &out.Detail, &out.Priority, &enabled, &startAt, &endAt, &allDay,
		&out.ItemColor, &out.ListBgColor, &recurrence, &recurEnd, &recurUntil,
		&out.MaxOccurrences, &out.Occurrences, &nextRunAt, &createdAt, &updatedAt,
	); err != nil {
		return out, err
	}
	out.Enabled = enabled != 0
	out.AllDay = allDay != 0
	out.Recurrence = model.Recurrence(recurrence)
	out.RecurEnd = model.RecurEndMode(recurEnd)
	if out.RecurEnd == "" {
		out.RecurEnd = model.RecurEndNever
	}
	if parsed, err := time.Parse(time.RFC3339, startAt); err == nil {
		out.StartAt = parsed
	}
	parseRFC3339Ptr(endAt, &out.EndAt)
	parseRFC3339Ptr(recurUntil, &out.RecurUntil)
	parseRFC3339Ptr(nextRunAt, &out.NextRunAt)
	if parsed, err := time.Parse(time.RFC3339, createdAt); err == nil {
		out.CreatedAt = parsed
	}
	if parsed, err := time.Parse(time.RFC3339, updatedAt); err == nil {
		out.UpdatedAt = parsed
	}
	return out, nil
}

func (s *Store) ListRecurringTasks(ctx context.Context) ([]model.RecurringTask, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+recurringSelectCols+` FROM recurring_tasks ORDER BY enabled DESC, next_run_at ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.RecurringTask
	for rows.Next() {
		item, err := scanRecurringTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) GetRecurringTask(ctx context.Context, id int64) (model.RecurringTask, error) {
	return scanRecurringTask(s.db.QueryRowContext(ctx, `SELECT `+recurringSelectCols+` FROM recurring_tasks WHERE id=?`, id))
}

func (s *Store) InsertRecurringTask(ctx context.Context, item model.RecurringTask) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	next := item.NextRunAt
	if next == nil {
		next = &item.StartAt
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO recurring_tasks(title, detail, priority, enabled, start_at, end_at, all_day, item_color, list_bg_color, recurrence, recur_end_mode, recur_until, max_occurrences, occurrences, next_run_at, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		item.Title, item.Detail, item.Priority, boolToInt(item.Enabled), item.StartAt.UTC().Format(time.RFC3339), formatTimePtr(item.EndAt), boolToInt(item.AllDay),
		item.ItemColor, item.ListBgColor, string(item.Recurrence), string(item.RecurEnd), formatTimePtr(item.RecurUntil), item.MaxOccurrences, item.Occurrences,
		formatTimePtr(next), now, now,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateRecurringTask(ctx context.Context, item model.RecurringTask) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `UPDATE recurring_tasks SET title=?, detail=?, priority=?, enabled=?, start_at=?, end_at=?, all_day=?, item_color=?, list_bg_color=?, recurrence=?, recur_end_mode=?, recur_until=?, max_occurrences=?, occurrences=?, next_run_at=?, updated_at=? WHERE id=?`,
		item.Title, item.Detail, item.Priority, boolToInt(item.Enabled), item.StartAt.UTC().Format(time.RFC3339), formatTimePtr(item.EndAt), boolToInt(item.AllDay),
		item.ItemColor, item.ListBgColor, string(item.Recurrence), string(item.RecurEnd), formatTimePtr(item.RecurUntil), item.MaxOccurrences, item.Occurrences,
		formatTimePtr(item.NextRunAt), now, item.ID,
	)
	return err
}

func (s *Store) SetRecurringTaskEnabled(ctx context.Context, id int64, enabled bool, now time.Time) error {
	item, err := s.GetRecurringTask(ctx, id)
	if err != nil {
		return err
	}
	item.Enabled = enabled
	if enabled && item.NextRunAt == nil {
		next := model.NextDueAfter(item.StartAt, item.Recurrence, now)
		item.NextRunAt = &next
	}
	return s.UpdateRecurringTask(ctx, item)
}

func (s *Store) DeleteRecurringTask(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE todos SET source_recurring_id=NULL, source_recurring_at=NULL WHERE source_recurring_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM recurring_tasks WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GenerateDueRecurringTasks(ctx context.Context, now time.Time) (int, error) {
	items, err := s.dueRecurringTasks(ctx, now)
	if err != nil {
		return 0, err
	}
	generated := 0
	for _, item := range items {
		created, err := s.generateRecurringTask(ctx, item, now)
		if err != nil {
			return generated, err
		}
		if created {
			generated++
		}
	}
	return generated, nil
}

func (s *Store) dueRecurringTasks(ctx context.Context, now time.Time) ([]model.RecurringTask, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+recurringSelectCols+` FROM recurring_tasks WHERE enabled=1 AND next_run_at IS NOT NULL AND next_run_at<=? ORDER BY next_run_at, id`, now.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.RecurringTask
	for rows.Next() {
		item, err := scanRecurringTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) generateRecurringTask(ctx context.Context, item model.RecurringTask, now time.Time) (bool, error) {
	if item.NextRunAt == nil {
		return false, nil
	}
	if item.Recurrence == model.RecurNone || !item.Recurrence.Valid() {
		_, err := s.db.ExecContext(ctx, `UPDATE recurring_tasks SET enabled=0, next_run_at=NULL, updated_at=? WHERE id=?`, now.UTC().Format(time.RFC3339), item.ID)
		return false, err
	}
	scheduled := *item.NextRunAt
	if recurringPastUntil(item, scheduled) || (item.RecurEnd == model.RecurEndCount && item.MaxOccurrences > 0 && item.Occurrences >= item.MaxOccurrences) {
		_, err := s.db.ExecContext(ctx, `UPDATE recurring_tasks SET enabled=0, next_run_at=NULL, updated_at=? WHERE id=?`, now.UTC().Format(time.RFC3339), item.ID)
		return false, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	var exists int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM recurring_task_runs WHERE recurring_task_id=? AND scheduled_for=?`, item.ID, scheduled.UTC().Format(time.RFC3339)).Scan(&exists)
	if err != nil {
		return false, err
	}
	created := false
	if exists == 0 {
		var endAt *time.Time
		if duration := item.Duration(); duration > 0 {
			end := scheduled.Add(duration)
			endAt = &end
		}
		stamp := now.UTC().Format(time.RFC3339)
		res, err := tx.ExecContext(ctx, `INSERT INTO todos(parent_id,title,detail,priority,done,due_at,end_at,all_day,item_color,list_bg_color,recurrence,recur_end_mode,recur_times_left,reminder_kind,reminder_offset_mins,reminder_desktop,reminder_dialog,source_recurring_id,source_recurring_at,created_at,updated_at)
			VALUES(0,?,?,?,?,?,?,?,?,?,'','never',0,'none',0,1,0,?,?,?,?)`,
			item.Title, item.Detail, item.Priority, 0, scheduled.UTC().Format(time.RFC3339), formatTimePtr(endAt), boolToInt(item.AllDay), item.ItemColor, item.ListBgColor,
			item.ID, scheduled.UTC().Format(time.RFC3339), stamp, stamp,
		)
		if err != nil {
			return false, err
		}
		todoID, err := res.LastInsertId()
		if err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO recurring_task_runs(recurring_task_id, scheduled_for, todo_id, created_at) VALUES(?,?,?,?)`, item.ID, scheduled.UTC().Format(time.RFC3339), todoID, stamp); err != nil {
			return false, err
		}
		created = true
	}
	occurrences := item.Occurrences
	if created {
		occurrences++
	}
	next := model.NextDueAfter(scheduled, item.Recurrence, now)
	enabled := true
	if item.RecurEnd == model.RecurEndCount && item.MaxOccurrences > 0 && occurrences >= item.MaxOccurrences {
		enabled = false
	}
	if recurringPastUntil(item, next) {
		enabled = false
	}
	var nextValue any
	if enabled {
		nextValue = next.UTC().Format(time.RFC3339)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE recurring_tasks SET enabled=?, occurrences=?, next_run_at=?, updated_at=? WHERE id=?`, boolToInt(enabled), occurrences, nextValue, now.UTC().Format(time.RFC3339), item.ID); err != nil {
		return false, err
	}
	return created, tx.Commit()
}

func recurringPastUntil(item model.RecurringTask, candidate time.Time) bool {
	if item.RecurEnd != model.RecurEndUntil || item.RecurUntil == nil {
		return false
	}
	until := item.RecurUntil.In(time.Local)
	localCandidate := candidate.In(time.Local)
	endOfDay := time.Date(until.Year(), until.Month(), until.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), time.Local)
	return localCandidate.After(endOfDay)
}
