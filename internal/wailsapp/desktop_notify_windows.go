//go:build windows

package wailsapp

import toast "git.sr.ht/~jackmordaunt/go-toast/v2"

func desktopNotify(title, body string) error {
	n := toast.Notification{
		AppID:               windowsAppUserModelID,
		Title:               title,
		Body:                body,
		ActivationType:      toast.Foreground,
		ActivationArguments: "shirashi-reminder",
	}
	return n.Push()
}
