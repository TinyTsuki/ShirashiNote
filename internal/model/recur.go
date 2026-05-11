package model

import (
	"strconv"
	"strings"
	"time"
)

type Recurrence string

const (
	RecurNone    Recurrence = ""
	RecurDaily   Recurrence = "daily"
	RecurWeekly  Recurrence = "weekly"
	RecurMonthly Recurrence = "monthly"
	RecurYearly  Recurrence = "yearly"
)

// Valid 判断 Recurrence 取值是否受支持（含 custom: 前缀语法）。
func (r Recurrence) Valid() bool {
	switch r {
	case RecurNone, RecurDaily, RecurWeekly, RecurMonthly, RecurYearly:
		return true
	default:
		if strings.HasPrefix(string(r), "custom:") {
			_, _, ok := ParseCustomRecurrence(string(r))
			return ok
		}
		return false
	}
}

// ParseCustomRecurrence 解析 custom:day|week|month|year:N
func ParseCustomRecurrence(s string) (unit string, n int, ok bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 || parts[0] != "custom" {
		return "", 0, false
	}
	n, err := strconv.Atoi(parts[2])
	if err != nil || n < 1 || n > 99 {
		return "", 0, false
	}
	switch parts[1] {
	case "day", "week", "month", "year":
		return parts[1], n, true
	default:
		return "", 0, false
	}
}

// MakeCustomRecurrence 组装 custom:<unit>:<n> 字符串供数据库存储。
func MakeCustomRecurrence(unit string, n int) Recurrence {
	return Recurrence("custom:" + unit + ":" + strconv.Itoa(n))
}

// RecurLabel 返回面向中文 UI 的简短重复描述（非完整 i18n）。
func RecurLabel(r Recurrence) string {
	switch r {
	case RecurDaily:
		return "每天"
	case RecurWeekly:
		return "每周"
	case RecurMonthly:
		return "每月"
	case RecurYearly:
		return "每年"
	default:
		return "不重复"
	}
}

// addByCustom 在 custom 重复模式下按单位累加 n 个步长。
func addByCustom(due time.Time, unit string, n int) time.Time {
	switch unit {
	case "day":
		return due.AddDate(0, 0, n)
	case "week":
		return due.AddDate(0, 0, 7*n)
	case "month":
		return due.AddDate(0, n, 0)
	case "year":
		return due.AddDate(n, 0, 0)
	default:
		return due
	}
}

// NextDueAfter 从 due 起按重复规则不断向前跳，直到得到严格晚于参考时刻 t 的下一次开始时间。
func NextDueAfter(due time.Time, r Recurrence, t time.Time) time.Time {
	if r == RecurNone || !r.Valid() {
		return due
	}
	next := due
	for !next.After(t) {
		switch r {
		case RecurDaily:
			next = next.AddDate(0, 0, 1)
		case RecurWeekly:
			next = next.AddDate(0, 0, 7)
		case RecurMonthly:
			next = next.AddDate(0, 1, 0)
		case RecurYearly:
			next = next.AddDate(1, 0, 0)
		default:
			if u, n, ok := ParseCustomRecurrence(string(r)); ok {
				next = addByCustom(next, u, n)
			} else {
				return due
			}
		}
	}
	return next
}
