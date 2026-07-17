//go:build windows

package platform

import (
	"time"

	"golang.org/x/sys/windows"
)

func WaitForProcessExit(pid int, timeout time.Duration) {
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(handle)
	millis := uint32(timeout / time.Millisecond)
	_, _ = windows.WaitForSingleObject(handle, millis)
}
