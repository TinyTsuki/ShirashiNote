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

func TestNormalizeWindowsNotificationState(t *testing.T) {
	tests := map[string]string{
		"Enabled\r\n":            notificationStateEnabled,
		"DisabledForApplication": notificationStateDisabledForApplication,
		"DisabledForUser":        notificationStateDisabledForUser,
		"DisabledByGroupPolicy":  notificationStateDisabledByGroupPolicy,
		"DisabledByManifest":     notificationStateDisabledByManifest,
	}
	for raw, want := range tests {
		got, err := normalizeWindowsNotificationState(raw)
		if err != nil {
			t.Fatalf("normalizeWindowsNotificationState(%q) error = %v", raw, err)
		}
		if got.State != want {
			t.Fatalf("normalizeWindowsNotificationState(%q) = %q, want %q", raw, got.State, want)
		}
	}
}

func TestNormalizeWindowsNotificationStateRejectsUnknownValue(t *testing.T) {
	status, err := normalizeWindowsNotificationState("surprise")
	if err == nil || status.State != notificationStateUnknown {
		t.Fatalf("normalizeWindowsNotificationState() = %+v, %v", status, err)
	}
}

func TestSystemNotificationBlocked(t *testing.T) {
	if systemNotificationBlocked(SystemNotificationStatus{State: notificationStateEnabled}) {
		t.Fatal("enabled notifications must not be blocked")
	}
	if !systemNotificationBlocked(SystemNotificationStatus{State: notificationStateDisabledForUser}) {
		t.Fatal("user-disabled notifications must be blocked")
	}
}
