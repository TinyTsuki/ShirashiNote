package wailsapp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/logx"
	"vanilla.xin/shirashi/internal/model"
)

func (a *App) runHolidayTasks(ctx context.Context) {
	deliveryTicker := time.NewTicker(20 * time.Second)
	syncTicker := time.NewTicker(6 * time.Hour)
	defer deliveryTicker.Stop()
	defer syncTicker.Stop()
	a.syncPreparedHolidayYears(ctx)
	a.deliverHolidayActions(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-deliveryTicker.C:
			a.deliverHolidayActions(ctx)
		case <-syncTicker.C:
			a.syncPreparedHolidayYears(ctx)
		}
	}
}

func (a *App) syncPreparedHolidayYears(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	subscriptions, err := a.store.CalendarSubscriptions(ctx)
	if err != nil {
		logx.L.Warn("load holiday subscriptions failed", "err", err)
		return
	}
	now := a.calendarNowTime()
	for _, year := range []int{now.Year(), now.Year() + 1} {
		if _, err := a.syncHolidayYear(ctx, year, subscriptions["public_holidays"]); err != nil && !errors.Is(err, context.Canceled) {
			logx.L.Warn("sync holiday year failed", "year", year, "err", err)
		}
	}
}

func (a *App) deliverHolidayActions(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	created, err := a.processHolidayActions(ctx, time.Now())
	if err != nil && !errors.Is(err, context.Canceled) {
		logx.L.Warn("deliver holiday actions failed", "err", err)
		return
	}
	if created > 0 {
		a.notifyTodosUI()
	}
}

func (a *App) processHolidayActions(ctx context.Context, now time.Time) (int, error) {
	actions, err := a.store.DueHolidayActions(ctx, now)
	if err != nil {
		return 0, err
	}
	createdCount := 0
	for _, action := range actions {
		if action.Notify {
			title := strings.ReplaceAll(loc.T("holiday.reminder_title"), "{name}", action.Event.Name)
			body := strings.ReplaceAll(loc.T("holiday.reminder_body"), "{date}", action.Event.Date)
			body = strings.ReplaceAll(body, "{lunar}", action.Event.Lunar)
			delivered := false
			if a.holidayNotify != nil {
				delivered = a.holidayNotify(title, body)
			} else {
				delivered = (wailsNotifier{app: a}).Notify(title, body, 0, true, false)
			}
			if delivered {
				if err := a.store.MarkHolidayDelivery(ctx, action.RuleID, action.Event.OccurrenceKey, model.HolidayDeliveryNotify, 0, now); err != nil {
					return createdCount, err
				}
			}
		}
		if action.CreateTodo {
			todoID, created, err := a.store.EnsureHolidayTodo(ctx, action.Event, now)
			if err != nil {
				return createdCount, fmt.Errorf("create holiday todo: %w", err)
			}
			if err := a.store.MarkHolidayDelivery(ctx, action.RuleID, action.Event.OccurrenceKey, model.HolidayDeliveryCreateTodo, todoID, now); err != nil {
				return createdCount, err
			}
			if created {
				createdCount++
			}
		}
	}
	return createdCount, nil
}
