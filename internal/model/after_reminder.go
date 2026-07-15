package model

// SyncNextReminderAt 写入/更新前根据当前字段重算 next 提醒时刻
func SyncNextReminderAt(t *Todo) {
	SyncReminderRules(t)
}
