package wailsapp

import "github.com/wailsapp/wails/v3/pkg/services/notifications"

// wailsNotifier 将提醒循环产生的文案交给 Wails 桌面通知服务显示。
type wailsNotifier struct {
}

// SendNotification 发送一条系统通知（固定 ID 便于覆盖同一条提醒）。
func (n wailsNotifier) SendNotification(title, body string) {
	_ = notifications.New().SendNotification(notifications.NotificationOptions{
		ID:    "shirashi-reminder",
		Title: title,
		Body:  body,
	})
}
