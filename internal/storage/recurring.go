package storage

import (
	"context"
	"database/sql"
	"time"

	"vanilla.xin/shirashi/internal/model"
)

const recurringSelectCols = `id, title, detail, priority, enabled, start_at, effective_start_at, effective_end_at, task_start_offset_mins, task_end_offset_mins, all_day, item_color, list_bg_color, recurrence, run_time, run_weekday, run_month, run_day, recur_end_mode, recur_until, max_occurrences, occurrences, next_run_at, created_at, updated_at`

func scanRecurringReminderRule(sc interface{ Scan(dest ...any) error }) (model.ReminderRule, error) {
	var out model.ReminderRule
	var kind string
	var desktop, dialog, enabled int
	if err := sc.Scan(&out.ID, &kind, &out.OffsetMins, &desktop, &dialog, &enabled); err != nil {
		return out, err
	}
	out.Kind = model.ReminderKind(kind)
	out.Desktop = desktop != 0
	out.Dialog = dialog != 0
	out.Enabled = enabled != 0
	return out, nil
}

func (s *Store) loadRecurringReminderRules(ctx context.Context, recurringTaskID int64) ([]model.ReminderRule, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, kind, offset_mins, desktop, dialog, enabled FROM recurring_task_reminders WHERE recurring_task_id=? ORDER BY id`, recurringTaskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ReminderRule
	for rows.Next() {
		rule, err := scanRecurringReminderRule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rule)
	}
	return out, rows.Err()
}

func (s *Store) attachRecurringReminderRules(ctx context.Context, item *model.RecurringTask) error {
	if item == nil || item.ID == 0 {
		return nil
	}
	rules, err := s.loadRecurringReminderRules(ctx, item.ID)
	if err != nil {
		return err
	}
	item.ReminderRules = rules
	return nil
}

func saveRecurringReminderRulesTx(ctx context.Context, tx *sql.Tx, item model.RecurringTask, now string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM recurring_task_reminders WHERE recurring_task_id=?`, item.ID); err != nil {
		return err
	}
	for _, rule := range item.ReminderRules {
		if rule.Kind == "" || rule.Kind == model.ReminderNone || !rule.Kind.Valid() {
			continue
		}
		if rule.OffsetMins < 0 {
			rule.OffsetMins = -rule.OffsetMins
		}
		if !rule.Desktop && !rule.Dialog {
			rule.Desktop = true
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO recurring_task_reminders(recurring_task_id,kind,offset_mins,desktop,dialog,enabled,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`,
			item.ID, string(rule.Kind), rule.OffsetMins, boolToInt(rule.Desktop), boolToInt(rule.Dialog), boolToInt(rule.Enabled), now, now); err != nil {
			return err
		}
	}
	return nil
}

func scanRecurringTask(sc interface{ Scan(dest ...any) error }) (model.RecurringTask, error) {
	var out model.RecurringTask
	var enabled, allDay int
	var startAt, createdAt, updatedAt string
	var effectiveStartAt, effectiveEndAt, recurUntil, nextRunAt sql.NullString
	var taskStartOffset, taskEndOffset sql.NullInt64
	var recurrence, recurEnd string
	if err := sc.Scan(
		&out.ID, &out.Title, &out.Detail, &out.Priority, &enabled, &startAt, &effectiveStartAt, &effectiveEndAt, &taskStartOffset, &taskEndOffset, &allDay,
		&out.ItemColor, &out.ListBgColor, &recurrence, &out.RunTime, &out.RunWeekday, &out.RunMonth, &out.RunDay, &recurEnd, &recurUntil,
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
	model.NormalizeRecurringPoint(&out)
	parseRFC3339Ptr(effectiveStartAt, &out.EffectiveStartAt)
	parseRFC3339Ptr(effectiveEndAt, &out.EffectiveEndAt)
	if taskStartOffset.Valid {
		value := int(taskStartOffset.Int64)
		out.TaskStartOffsetMins = &value
	}
	if taskEndOffset.Valid {
		value := int(taskEndOffset.Int64)
		out.TaskEndOffsetMins = &value
	}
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := s.attachRecurringReminderRules(ctx, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Store) GetRecurringTask(ctx context.Context, id int64) (model.RecurringTask, error) {
	item, err := scanRecurringTask(s.db.QueryRowContext(ctx, `SELECT `+recurringSelectCols+` FROM recurring_tasks WHERE id=?`, id))
	if err != nil {
		return item, err
	}
	if err := s.attachRecurringReminderRules(ctx, &item); err != nil {
		return item, err
	}
	return item, nil
}

func (s *Store) InsertRecurringTask(ctx context.Context, item model.RecurringTask) (int64, error) {
	model.NormalizeRecurringPoint(&item)
	now := time.Now().UTC().Format(time.RFC3339)
	next := item.NextRunAt
	if next == nil {
		first := model.FirstRecurringRun(item)
		next = &first
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `INSERT INTO recurring_tasks(title, detail, priority, enabled, start_at, end_at, effective_start_at, effective_end_at, task_start_offset_mins, task_end_offset_mins, schedule_model, all_day, item_color, list_bg_color, recurrence, run_time, run_weekday, run_month, run_day, recur_end_mode, recur_until, max_occurrences, occurrences, next_run_at, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		item.Title, item.Detail, item.Priority, boolToInt(item.Enabled), item.StartAt.UTC().Format(time.RFC3339), nil, formatTimePtr(item.EffectiveStartAt), formatTimePtr(item.EffectiveEndAt), formatIntPtr(item.TaskStartOffsetMins), formatIntPtr(item.TaskEndOffsetMins), 1, boolToInt(item.AllDay),
		item.ItemColor, item.ListBgColor, string(item.Recurrence), item.RunTime, item.RunWeekday, item.RunMonth, item.RunDay, string(item.RecurEnd), formatTimePtr(item.RecurUntil), item.MaxOccurrences, item.Occurrences,
		formatTimePtr(next), now, now,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	item.ID = id
	if err := saveRecurringReminderRulesTx(ctx, tx, item, now); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Store) UpdateRecurringTask(ctx context.Context, item model.RecurringTask) error {
	model.NormalizeRecurringPoint(&item)
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE recurring_tasks SET title=?, detail=?, priority=?, enabled=?, start_at=?, end_at=NULL, effective_start_at=?, effective_end_at=?, task_start_offset_mins=?, task_end_offset_mins=?, schedule_model=1, all_day=?, item_color=?, list_bg_color=?, recurrence=?, run_time=?, run_weekday=?, run_month=?, run_day=?, recur_end_mode=?, recur_until=?, max_occurrences=?, occurrences=?, next_run_at=?, updated_at=? WHERE id=?`,
		item.Title, item.Detail, item.Priority, boolToInt(item.Enabled), item.StartAt.UTC().Format(time.RFC3339), formatTimePtr(item.EffectiveStartAt), formatTimePtr(item.EffectiveEndAt), formatIntPtr(item.TaskStartOffsetMins), formatIntPtr(item.TaskEndOffsetMins), boolToInt(item.AllDay),
		item.ItemColor, item.ListBgColor, string(item.Recurrence), item.RunTime, item.RunWeekday, item.RunMonth, item.RunDay, string(item.RecurEnd), formatTimePtr(item.RecurUntil), item.MaxOccurrences, item.Occurrences,
		formatTimePtr(item.NextRunAt), now, item.ID,
	); err != nil {
		return err
	}
	if err := saveRecurringReminderRulesTx(ctx, tx, item, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SetRecurringTaskEnabled(ctx context.Context, id int64, enabled bool, now time.Time) error {
	item, err := s.GetRecurringTask(ctx, id)
	if err != nil {
		return err
	}
	item.Enabled = enabled
	if enabled && item.NextRunAt == nil {
		next := model.NextRecurringRunAfter(item, now)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := s.attachRecurringReminderRules(ctx, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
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
	if item.EffectiveStartAt != nil && scheduled.Before(*item.EffectiveStartAt) {
		next := model.NextRecurringRunOnOrAfter(item, *item.EffectiveStartAt)
		_, err := s.db.ExecContext(ctx, `UPDATE recurring_tasks SET next_run_at=?, updated_at=? WHERE id=?`, next.UTC().Format(time.RFC3339), now.UTC().Format(time.RFC3339), item.ID)
		return false, err
	}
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
		generatedStart, endAt := model.GeneratedRecurringTodoRange(item, now)
		rules := make([]model.ReminderRule, len(item.ReminderRules))
		copy(rules, item.ReminderRules)
		for i := range rules {
			rules[i].ID = 0
			rules[i].TodoID = 0
			rules[i].FiredAt = nil
			rules[i].NextAt = nil
		}
		generatedTodo := model.Todo{
			Title: item.Title, Detail: item.Detail, Priority: item.Priority,
			DueAt: generatedStart, EndAt: endAt, AllDay: item.AllDay,
			ItemColor: item.ItemColor, ListBgColor: item.ListBgColor,
			RecurEnd: model.RecurEndNever, ReminderRules: rules,
			SourceRecurringID: item.ID, SourceRecurringAt: &scheduled,
		}
		model.SyncReminderRules(&generatedTodo)
		stamp := now.UTC().Format(time.RFC3339)
		res, err := tx.ExecContext(ctx, `INSERT INTO todos(parent_id,title,detail,priority,done,due_at,end_at,all_day,item_color,list_bg_color,recurrence,recur_end_mode,recur_times_left,reminder_kind,reminder_offset_mins,reminder_desktop,reminder_dialog,next_reminder_at,source_recurring_id,source_recurring_at,created_at,updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			0, generatedTodo.Title, generatedTodo.Detail, generatedTodo.Priority, 0, formatTimePtr(generatedTodo.DueAt), formatTimePtr(generatedTodo.EndAt), boolToInt(generatedTodo.AllDay), generatedTodo.ItemColor, generatedTodo.ListBgColor,
			"", string(generatedTodo.RecurEnd), 0, string(generatedTodo.ReminderKind), generatedTodo.ReminderOffsetMins, boolToInt(generatedTodo.ReminderDesktop), boolToInt(generatedTodo.ReminderDialog), formatTimePtr(generatedTodo.NextReminderAt),
			generatedTodo.SourceRecurringID, formatTimePtr(generatedTodo.SourceRecurringAt), stamp, stamp,
		)
		if err != nil {
			return false, err
		}
		todoID, err := res.LastInsertId()
		if err != nil {
			return false, err
		}
		generatedTodo.ID = todoID
		if err := saveReminderRulesTx(ctx, tx, &generatedTodo, stamp); err != nil {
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
	next := model.NextRecurringRunAfter(item, now)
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
	if item.EffectiveEndAt != nil && candidate.After(*item.EffectiveEndAt) {
		return true
	}
	if item.RecurEnd != model.RecurEndUntil || item.RecurUntil == nil {
		return false
	}
	until := item.RecurUntil.In(time.Local)
	localCandidate := candidate.In(time.Local)
	endOfDay := time.Date(until.Year(), until.Month(), until.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), time.Local)
	return localCandidate.After(endOfDay)
}

func formatIntPtr(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}
