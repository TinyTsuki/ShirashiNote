package wailsapp

import (
	"errors"
	"testing"
)

func TestSendTestNotificationBuildsLocalizedContent(t *testing.T) {
	var title, body string
	sender := func(gotTitle, gotBody string) error {
		title = gotTitle
		body = gotBody
		return nil
	}

	err := sendTestNotification(sender)

	if err != nil {
		t.Fatalf("sendTestNotification() error = %v", err)
	}
	if title == "" || body == "" {
		t.Fatalf("notification content is empty: title=%q body=%q", title, body)
	}
}

func TestSendTestNotificationReturnsSenderError(t *testing.T) {
	want := errors.New("notification unavailable")

	err := sendTestNotification(func(string, string) error { return want })

	if !errors.Is(err, want) {
		t.Fatalf("sendTestNotification() error = %v, want %v", err, want)
	}
}
