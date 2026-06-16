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
	return notifications.New().SendNotification(notifications.NotificationOptions{
		ID:    id,
		Title: title,
		Body:  body,
	})
}
