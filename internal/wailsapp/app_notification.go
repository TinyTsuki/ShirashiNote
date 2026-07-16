package wailsapp

import (
	"fmt"
	"strings"

	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/logx"
)

const (
	notificationStateEnabled                = "enabled"
	notificationStateDisabledForApplication = "disabled_for_application"
	notificationStateDisabledForUser        = "disabled_for_user"
	notificationStateDisabledByGroupPolicy  = "disabled_by_group_policy"
	notificationStateDisabledByManifest     = "disabled_by_manifest"
	notificationStateUnsupported            = "unsupported"
	notificationStateUnknown                = "unknown"
)

// SystemNotificationStatus 描述 Windows 对当前应用 Toast 通知的最终裁决。
type SystemNotificationStatus struct {
	State string `json:"state"`
}

// GetSystemNotificationStatus 供设置页检查系统级或应用级通知拦截。
func (a *App) GetSystemNotificationStatus() SystemNotificationStatus {
	status, err := desktopNotificationStatus()
	if err != nil {
		logx.L.Debug("check system notification status failed", "err", err)
		return SystemNotificationStatus{State: notificationStateUnknown}
	}
	return status
}

// OpenSystemNotificationSettings 打开 Windows 的“通知和操作”设置页。
func (a *App) OpenSystemNotificationSettings() error {
	if err := openDesktopNotificationSettings(); err != nil {
		logx.L.Warn("open system notification settings failed", "err", err)
		return err
	}
	return nil
}

// TestNotification 从设置页触发一条系统通知，用于验证当前系统通知链路。
func (a *App) TestNotification() error {
	err := sendTestNotification(desktopNotify)
	if err != nil {
		logx.L.Warn("test system notification failed", "err", err)
		return err
	}
	logx.L.Info("test system notification sent")
	return nil
}

func sendTestNotification(send func(title, body string) error) error {
	return send(
		loc.T("notification.test_title"),
		loc.T("notification.test_body"),
	)
}

func normalizeWindowsNotificationState(value string) (SystemNotificationStatus, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "enabled":
		return SystemNotificationStatus{State: notificationStateEnabled}, nil
	case "disabledforapplication":
		return SystemNotificationStatus{State: notificationStateDisabledForApplication}, nil
	case "disabledforuser":
		return SystemNotificationStatus{State: notificationStateDisabledForUser}, nil
	case "disabledbygrouppolicy":
		return SystemNotificationStatus{State: notificationStateDisabledByGroupPolicy}, nil
	case "disabledbymanifest":
		return SystemNotificationStatus{State: notificationStateDisabledByManifest}, nil
	default:
		return SystemNotificationStatus{State: notificationStateUnknown}, fmt.Errorf("unknown Windows notification setting %q", strings.TrimSpace(value))
	}
}

func systemNotificationBlocked(status SystemNotificationStatus) bool {
	switch status.State {
	case notificationStateDisabledForApplication,
		notificationStateDisabledForUser,
		notificationStateDisabledByGroupPolicy,
		notificationStateDisabledByManifest:
		return true
	default:
		return false
	}
}
