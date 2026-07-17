package wailsapp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/logx"
	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/platform"
)

type RecurringTaskInput struct {
	ID                  int64
	Title               string
	Detail              string
	Priority            int
	Enabled             bool
	AnchorAt            string
	EffectiveStartAt    string
	EffectiveEndAt      string
	TaskStartOffsetMins *int
	TaskEndOffsetMins   *int
	AllDay              bool
	ItemColor           string
	ListBgColor         string
	Recurrence          string
	RunTime             string
	RunWeekday          int
	RunMonth            int
	RunDay              int
	RecurEnd            string
	RecurUntil          string
	MaxOccurrences      int
	ReminderRules       []ReminderRuleInput
}

func (a *App) ListRecurringTasks() ([]model.RecurringTask, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return a.store.ListRecurringTasks(ctx)
}

func (a *App) GetRecurringTask(id int64) (model.RecurringTask, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return a.store.GetRecurringTask(ctx, id)
}

// PreviewRecurringTask 返回循环任务后续几次的循环点与生成待办范围。
func (a *App) PreviewRecurringTask(id int64, limit int) ([]model.RecurringOccurrencePreview, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	item, err := a.store.GetRecurringTask(ctx, id)
	if err != nil {
		return nil, err
	}
	return model.PreviewRecurringOccurrences(item, limit), nil
}

func (a *App) SaveRecurringTask(input RecurringTaskInput) (model.RecurringTask, error) {
	item, err := recurringTaskFromInput(input)
	if err != nil {
		return model.RecurringTask{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if item.ID == 0 {
		id, err := a.store.InsertRecurringTask(ctx, item)
		if err != nil {
			return model.RecurringTask{}, err
		}
		item.ID = id
	} else {
		existing, err := a.store.GetRecurringTask(ctx, item.ID)
		if err != nil {
			return model.RecurringTask{}, err
		}
		if recurringScheduleEqual(existing, item) {
			item.Occurrences = existing.Occurrences
			item.NextRunAt = existing.NextRunAt
		} else {
			item.Occurrences = 0
			next := model.FirstRecurringRun(item)
			item.NextRunAt = &next
		}
		if item.Enabled && item.NextRunAt == nil {
			next := model.NextRecurringRunAfter(item, time.Now())
			item.NextRunAt = &next
		}
		if err := a.store.UpdateRecurringTask(ctx, item); err != nil {
			return model.RecurringTask{}, err
		}
	}
	out, err := a.store.GetRecurringTask(ctx, item.ID)
	if err != nil {
		return model.RecurringTask{}, err
	}
	a.notifyRecurringUI()
	return out, nil
}

func (a *App) SetRecurringTaskEnabled(id int64, enabled bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := a.store.SetRecurringTaskEnabled(ctx, id, enabled, time.Now()); err != nil {
		return err
	}
	a.notifyRecurringUI()
	return nil
}

func (a *App) DeleteRecurringTask(id int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := a.store.DeleteRecurringTask(ctx, id); err != nil {
		return err
	}
	a.notifyRecurringUI()
	a.notifyTodosUI()
	return nil
}

func (a *App) OpenRecurringEditor(id int64) {
	invokeWindowAsync("OpenRecurringEditor", func() {
		url := "/recurring.html"
		if id > 0 {
			url += "?id=" + fmt.Sprint(id)
		}
		openSingletonWindow("recurring-editor", loc.T("recurring.window_title"), url, 560, 620)
	})
}

func (a *App) OpenMainRecurring(id int64) {
	invokeWindowAsync("OpenMainRecurring", func() {
		if win, ok := application.Get().Window.GetByName("main"); ok {
			hwnd := windowNativeRootHandle(win)
			if hwnd == 0 {
				return
			}
			win.SetIgnoreMouseEvents(false)
			win.Show()
			platform.ShowWindow(hwnd)
			platform.ActivateWindow(hwnd)
			win.Focus()
			win.ExecJS(fmt.Sprintf(`window.dispatchEvent(new CustomEvent('shirashi-focus-recurring',{detail:{id:%d}}))`, id))
		}
	})
}

func (a *App) notifyRecurringUI() {
	const js = `window.dispatchEvent(new Event('shirashi-recurring-change'))`
	invokeWindowAsync("notifyRecurringUI", func() {
		app := application.Get()
		if win, ok := app.Window.GetByName("main"); ok {
			win.ExecJS(js)
		}
		if win, ok := app.Window.GetByName("recurring-editor"); ok {
			win.ExecJS(js)
		}
	})
}

func (a *App) runRecurringTasks(ctx context.Context) {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		a.generateRecurringTasks(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (a *App) generateRecurringTasks(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	generated, err := a.store.GenerateDueRecurringTasks(ctx, time.Now())
	if err != nil && !errors.Is(err, context.Canceled) {
		logx.L.Warn("generate recurring tasks failed", "err", err)
		return
	}
	if generated > 0 {
		a.notifyRecurringUI()
		a.notifyTodosUI()
	}
}

func recurringTaskFromInput(input RecurringTaskInput) (model.RecurringTask, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return model.RecurringTask{}, errors.New("title is required")
	}
	anchorAt, err := parseBrowserTime(input.AnchorAt)
	if err != nil {
		return model.RecurringTask{}, err
	}
	if anchorAt == nil {
		now := time.Now()
		anchorAt = &now
	}
	effectiveStartAt, err := parseBrowserTime(input.EffectiveStartAt)
	if err != nil {
		return model.RecurringTask{}, err
	}
	effectiveEndAt, err := parseBrowserTime(input.EffectiveEndAt)
	if err != nil {
		return model.RecurringTask{}, err
	}
	if effectiveStartAt != nil && effectiveEndAt != nil && effectiveEndAt.Before(*effectiveStartAt) {
		return model.RecurringTask{}, errors.New("effective end cannot be before effective start")
	}
	if input.TaskStartOffsetMins != nil && input.TaskEndOffsetMins != nil && *input.TaskEndOffsetMins < *input.TaskStartOffsetMins {
		return model.RecurringTask{}, errors.New("task end offset cannot be before start offset")
	}
	recurrence := model.Recurrence(input.Recurrence)
	if recurrence == model.RecurNone || !recurrence.Valid() {
		return model.RecurringTask{}, errors.New("invalid recurrence")
	}
	endMode := model.RecurEndMode(input.RecurEnd)
	if endMode == "" {
		endMode = model.RecurEndNever
	}
	if !endMode.Valid() {
		return model.RecurringTask{}, errors.New("invalid recurrence end")
	}
	until, err := parseBrowserDate(input.RecurUntil)
	if err != nil {
		return model.RecurringTask{}, err
	}
	if endMode == model.RecurEndUntil && until == nil {
		return model.RecurringTask{}, errors.New("recurrence end date is required")
	}
	if endMode == model.RecurEndCount && input.MaxOccurrences < 1 {
		return model.RecurringTask{}, errors.New("recurrence count must be positive")
	}
	priority := min(max(input.Priority, 0), 3)
	reminderRules, err := reminderRulesFromInput(input.ReminderRules, false)
	if err != nil {
		return model.RecurringTask{}, err
	}
	todo := model.Todo{ReminderRules: reminderRules}
	todo.DueAt, todo.EndAt = model.GeneratedRecurringTodoRange(model.RecurringTask{TaskStartOffsetMins: input.TaskStartOffsetMins, TaskEndOffsetMins: input.TaskEndOffsetMins}, time.Now())
	model.SyncReminderRules(&todo)
	for i := range todo.ReminderRules {
		rule := &todo.ReminderRules[i]
		if rule.Enabled && (rule.Kind == model.ReminderBeforeStart || rule.Kind == model.ReminderAfterStart) && input.TaskStartOffsetMins == nil {
			return model.RecurringTask{}, errors.New("start time is required for this reminder")
		}
		if rule.Enabled && (rule.Kind == model.ReminderBeforeEnd || rule.Kind == model.ReminderAfterEnd) && input.TaskEndOffsetMins == nil {
			return model.RecurringTask{}, errors.New("end time is required for this reminder")
		}
		rule.ID = 0
		rule.TodoID = 0
		rule.FiredAt = nil
		rule.NextAt = nil
	}
	item := model.RecurringTask{
		ID: input.ID, Title: title, Detail: strings.TrimSpace(input.Detail), Priority: priority,
		Enabled: input.Enabled, StartAt: *anchorAt, EffectiveStartAt: effectiveStartAt, EffectiveEndAt: effectiveEndAt,
		TaskStartOffsetMins: cloneIntPtr(input.TaskStartOffsetMins), TaskEndOffsetMins: cloneIntPtr(input.TaskEndOffsetMins), AllDay: input.AllDay,
		ItemColor: strings.TrimSpace(input.ItemColor), ListBgColor: strings.TrimSpace(input.ListBgColor),
		ReminderRules: todo.ReminderRules, Recurrence: recurrence,
		RunTime: strings.TrimSpace(input.RunTime), RunWeekday: input.RunWeekday, RunMonth: input.RunMonth, RunDay: input.RunDay,
		RecurEnd: endMode, RecurUntil: until, MaxOccurrences: input.MaxOccurrences,
	}
	model.NormalizeRecurringPoint(&item)
	if err := model.ValidateRecurringPoint(item); err != nil {
		return model.RecurringTask{}, err
	}
	lowerBound := time.Now()
	if item.EffectiveStartAt != nil && item.EffectiveStartAt.After(lowerBound) {
		lowerBound = *item.EffectiveStartAt
	}
	next := model.NextRecurringRunOnOrAfter(item, lowerBound)
	item.NextRunAt = &next
	return item, nil
}

func recurringScheduleEqual(a, b model.RecurringTask) bool {
	return a.StartAt.Equal(b.StartAt) && timePtrEqual(a.EffectiveStartAt, b.EffectiveStartAt) && timePtrEqual(a.EffectiveEndAt, b.EffectiveEndAt) &&
		intPtrEqual(a.TaskStartOffsetMins, b.TaskStartOffsetMins) && intPtrEqual(a.TaskEndOffsetMins, b.TaskEndOffsetMins) &&
		a.Recurrence == b.Recurrence && a.RunTime == b.RunTime &&
		a.RunWeekday == b.RunWeekday && a.RunMonth == b.RunMonth && a.RunDay == b.RunDay &&
		a.RecurEnd == b.RecurEnd &&
		timePtrEqual(a.RecurUntil, b.RecurUntil) && a.MaxOccurrences == b.MaxOccurrences
}

func cloneIntPtr(value *int) *int {
	if value == nil {
		return nil
	}
	out := *value
	return &out
}

func intPtrEqual(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func timePtrEqual(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}
