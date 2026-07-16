//go:build windows

package wailsapp

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"golang.org/x/sys/windows"
)

var desktopNotifySeq atomic.Int64

func desktopNotify(title, body string) error {
	status, err := desktopNotificationStatus()
	if err == nil && systemNotificationBlocked(status) {
		return fmt.Errorf("system notification blocked: %s", status.State)
	}
	id := "shirashi-reminder-" + strconv.FormatInt(desktopNotifySeq.Add(1), 10)
	return deliverDesktopNotification(notifications.New().SendNotification, id, title, body)
}

func desktopNotificationStatus() (SystemNotificationStatus, error) {
	appID := strings.ReplaceAll(windowsAppUserModelID, "'", "''")
	command := "$ErrorActionPreference='Stop'; " +
		"[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType=WindowsRuntime] | Out-Null; " +
		"([Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('" + appID + "')).Setting.ToString()"
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return SystemNotificationStatus{State: notificationStateUnknown}, fmt.Errorf("query Windows notification setting: %w", err)
	}
	return normalizeWindowsNotificationState(string(out))
}

func openDesktopNotificationSettings() error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	target, err := windows.UTF16PtrFromString("ms-settings:notifications")
	if err != nil {
		return err
	}
	if err := windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("open ms-settings:notifications: %w", err)
	}
	return nil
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
