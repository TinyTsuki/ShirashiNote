package model

import (
	"fmt"
	"time"
)

// NormalizeRecurringPoint 为旧数据回填独立循环点，并限制到有效日历范围。
func NormalizeRecurringPoint(item *RecurringTask) {
	if item == nil {
		return
	}
	start := item.StartAt.In(time.Local)
	if _, err := time.Parse("15:04", item.RunTime); err != nil {
		item.RunTime = start.Format("15:04")
	}
	if item.RunWeekday < 1 || item.RunWeekday > 7 {
		item.RunWeekday = isoWeekday(start.Weekday())
	}
	if item.RunMonth < 1 || item.RunMonth > 12 {
		item.RunMonth = int(start.Month())
	}
	if item.RunDay < 1 || item.RunDay > 31 {
		item.RunDay = start.Day()
	}
}

// FirstRecurringRun 返回与首个任务日期范围处于同一日历周期的循环点。
func FirstRecurringRun(item RecurringTask) time.Time {
	NormalizeRecurringPoint(&item)
	unit, _ := recurrenceUnitStep(item.Recurrence)
	base := item.StartAt.In(time.Local)
	hour, minute := recurringClock(item.RunTime)
	var candidate time.Time
	switch unit {
	case "week":
		days := item.RunWeekday - isoWeekday(base.Weekday())
		date := base.AddDate(0, 0, days)
		candidate = time.Date(date.Year(), date.Month(), date.Day(), hour, minute, 0, 0, date.Location())
	case "month":
		candidate = recurringMonthPoint(base.Year(), int(base.Month()), item.RunDay, hour, minute, base.Location())
	case "year":
		candidate = recurringYearPoint(base.Year(), item.RunMonth, item.RunDay, hour, minute, base.Location())
	default:
		candidate = time.Date(base.Year(), base.Month(), base.Day(), hour, minute, 0, 0, base.Location())
	}
	return candidate
}

// NextRecurringRunAfter 返回严格晚于 after 的下一循环点。
func NextRecurringRunAfter(item RecurringTask, after time.Time) time.Time {
	NormalizeRecurringPoint(&item)
	next := FirstRecurringRun(item)
	unit, step := recurrenceUnitStep(item.Recurrence)
	for !next.After(after) {
		switch unit {
		case "week":
			next = next.AddDate(0, 0, 7*step)
		case "month":
			year, month := addCalendarMonths(next.Year(), int(next.Month()), step)
			hour, minute := recurringClock(item.RunTime)
			next = recurringMonthPoint(year, month, item.RunDay, hour, minute, next.Location())
		case "year":
			hour, minute := recurringClock(item.RunTime)
			next = recurringYearPoint(next.Year()+step, item.RunMonth, item.RunDay, hour, minute, next.Location())
		default:
			next = next.AddDate(0, 0, step)
		}
	}
	return next
}

// NextRecurringRunOnOrAfter 返回不早于 lowerBound 的首个循环点。
func NextRecurringRunOnOrAfter(item RecurringTask, lowerBound time.Time) time.Time {
	first := FirstRecurringRun(item)
	if !first.Before(lowerBound) {
		return first
	}
	return NextRecurringRunAfter(item, lowerBound.Add(-time.Nanosecond))
}

func recurrenceUnitStep(recurrence Recurrence) (string, int) {
	switch recurrence {
	case RecurWeekly:
		return "week", 1
	case RecurMonthly:
		return "month", 1
	case RecurYearly:
		return "year", 1
	case RecurDaily:
		return "day", 1
	default:
		if unit, count, ok := ParseCustomRecurrence(string(recurrence)); ok {
			return unit, count
		}
		return "day", 1
	}
}

func recurringClock(value string) (int, int) {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return 0, 0
	}
	return parsed.Hour(), parsed.Minute()
}

func isoWeekday(value time.Weekday) int {
	if value == time.Sunday {
		return 7
	}
	return int(value)
}

func recurringMonthPoint(year, month, day, hour, minute int, location *time.Location) time.Time {
	year, month = addCalendarMonths(year, 1, month-1)
	lastDay := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, location).Day()
	day = min(max(day, 1), lastDay)
	return time.Date(year, time.Month(month), day, hour, minute, 0, 0, location)
}

func recurringYearPoint(year, month, day, hour, minute int, location *time.Location) time.Time {
	month = min(max(month, 1), 12)
	return recurringMonthPoint(year, month, day, hour, minute, location)
}

func addCalendarMonths(year, month, delta int) (int, int) {
	index := year*12 + month - 1 + delta
	return index / 12, index%12 + 1
}

func ValidateRecurringPoint(item RecurringTask) error {
	if _, err := time.Parse("15:04", item.RunTime); err != nil {
		return fmt.Errorf("invalid recurring time")
	}
	unit, _ := recurrenceUnitStep(item.Recurrence)
	if unit == "week" && (item.RunWeekday < 1 || item.RunWeekday > 7) {
		return fmt.Errorf("invalid recurring weekday")
	}
	if unit == "month" && (item.RunDay < 1 || item.RunDay > 31) {
		return fmt.Errorf("invalid recurring day")
	}
	if unit == "year" && (item.RunMonth < 1 || item.RunMonth > 12 || item.RunDay < 1 || item.RunDay > 31) {
		return fmt.Errorf("invalid recurring month or day")
	}
	return nil
}
