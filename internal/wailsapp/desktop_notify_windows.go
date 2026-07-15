//go:build windows

package wailsapp

import (
	"strconv"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

var desktopNotifySeq atomic.Int64

func desktopNotify(title, body string) error {
	id := "shirashi-reminder-" + strconv.FormatInt(desktopNotifySeq.Add(1), 10)
	return deliverDesktopNotification(notifications.New().SendNotification, id, title, body)
}

func deliverDesktopNotification(
	send func(notifications.NotificationOptions) error,
	id, title, body string,
) error {
	return send(notifications.NotificationOptions{
		ID:    id,
		Title: title,
		Body:  body,
	})
}
