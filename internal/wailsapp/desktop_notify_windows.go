//go:build windows

package wailsapp

import (
	"os"
	"sync"

	toast "git.sr.ht/~jackmordaunt/go-toast/v2"
)

var (
	desktopNotifyRegisterOnce sync.Once
	desktopNotifyRegisterErr  error
)

func desktopNotify(title, body string) error {
	if err := ensureDesktopNotifyRegistered(); err != nil {
		return err
	}
	n := toast.Notification{
		AppID:               windowsAppUserModelID,
		Title:               title,
		Body:                body,
		ActivationType:      toast.Foreground,
		ActivationArguments: "shirashi-reminder",
	}
	return n.Push()
}

func ensureDesktopNotifyRegistered() error {
	desktopNotifyRegisterOnce.Do(func() {
		exe, err := os.Executable()
		if err != nil {
			desktopNotifyRegisterErr = err
			return
		}
		desktopNotifyRegisterErr = toast.SetAppData(toast.AppData{
			AppID:         windowsAppUserModelID,
			ActivationExe: exe,
		})
	})
	return desktopNotifyRegisterErr
}
