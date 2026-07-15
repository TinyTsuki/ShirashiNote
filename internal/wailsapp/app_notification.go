package wailsapp

import (
	"vanilla.xin/shirashi/internal/loc"
	"vanilla.xin/shirashi/internal/logx"
)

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
