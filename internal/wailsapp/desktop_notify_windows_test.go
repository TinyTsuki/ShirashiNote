//go:build windows

package wailsapp

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

func TestDeliverDesktopNotificationUsesWailsSender(t *testing.T) {
	var got notifications.NotificationOptions
	sender := func(options notifications.NotificationOptions) error {
		got = options
		return nil
	}

	err := deliverDesktopNotification(sender, "reminder-42", "标题", "内容")

	if err != nil {
		t.Fatalf("deliverDesktopNotification() error = %v", err)
	}
	if got.ID != "reminder-42" || got.Title != "标题" || got.Body != "内容" {
		t.Fatalf("notification = %+v", got)
	}
}

func TestDeliverDesktopNotificationReturnsSenderError(t *testing.T) {
	want := errors.New("sender failed")
	sender := func(notifications.NotificationOptions) error {
		return want
	}

	err := deliverDesktopNotification(sender, "reminder-43", "标题", "内容")

	if !errors.Is(err, want) {
		t.Fatalf("deliverDesktopNotification() error = %v, want %v", err, want)
	}
}
