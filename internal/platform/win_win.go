//go:build windows

package platform

import (
	"errors"
	"fmt"

	"xin.vanilla/shirashi/internal/model"

	"golang.org/x/sys/windows"
)

func ApplyHints(title string, mode model.WindowMode, clickThrough bool) error {
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return err
	}
	hwnd, err := windows.FindWindow(nil, t)
	if err != nil {
		return err
	}
	if hwnd == 0 {
		return fmt.Errorf("%w: %q", errHWND, title)
	}

	ex := windows.GetWindowLongPtr(hwnd, windows.GWL_EXSTYLE)
	ex &^= uintptr(windows.WS_EX_LAYERED | windows.WS_EX_TRANSPARENT)
	if mode == model.WindowModeDesktop && clickThrough {
		ex |= uintptr(windows.WS_EX_LAYERED | windows.WS_EX_TRANSPARENT)
	}

	ex &^= uintptr(windows.WS_EX_TOOLWINDOW | windows.WS_EX_NOACTIVATE)
	if mode == model.WindowModeDesktop {
		ex |= uintptr(windows.WS_EX_TOOLWINDOW | windows.WS_EX_NOACTIVATE)
	}
	windows.SetWindowLongPtr(hwnd, windows.GWL_EXSTYLE, ex)

	flags := uint32(windows.SWP_NOMOVE | windows.SWP_NOSIZE | windows.SWP_SHOWWINDOW)
	switch mode {
	case model.WindowModeDesktop:
		_ = windows.SetWindowPos(hwnd, windows.HWND_BOTTOM, 0, 0, 0, 0, flags)
	case model.WindowModeTop:
		_ = windows.SetWindowPos(hwnd, windows.HWND_TOPMOST, 0, 0, 0, 0, flags)
	default:
		_ = windows.SetWindowPos(hwnd, windows.HWND_NOTOPMOST, 0, 0, 0, 0, flags)
	}
	return nil
}

var errHWND = errors.New("native window not found")
