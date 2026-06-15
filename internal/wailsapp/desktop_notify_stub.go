//go:build !windows

package wailsapp

import "github.com/wailsapp/wails/v3/pkg/services/notifications"

func desktopNotify(title, body string) error {
	return notifications.New().SendNotification(notifications.NotificationOptions{
		ID:    "shirashi-reminder",
		Title: title,
		Body:  body,
	})
}
