//go:build !windows

package wailsapp

import (
	"errors"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

func desktopNotify(title, body string) error {
	return notifications.New().SendNotification(notifications.NotificationOptions{
		ID:    "shirashi-reminder",
		Title: title,
		Body:  body,
	})
}

func desktopNotificationStatus() (SystemNotificationStatus, error) {
	return SystemNotificationStatus{State: notificationStateUnsupported}, nil
}

func openDesktopNotificationSettings() error {
	return errors.New("Windows notification settings are unavailable on this platform")
}
