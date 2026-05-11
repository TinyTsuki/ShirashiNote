//go:build windows

package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32Geom     = windows.NewLazySystemDLL("user32.dll")
	procGetWinRect = user32Geom.NewProc("GetWindowRect")
	procSetWinPosG = user32Geom.NewProc("SetWindowPos")
)

func GetDockWindowOuterRect(hwnd uintptr) (DockOuterRect, bool) {
	var r DockOuterRect
	if hwnd == 0 {
		return r, false
	}
	ret, _, _ := procGetWinRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r, ret != 0
}

func ApplyDockWindowOuterRect(hwnd uintptr, r DockOuterRect) {
	if hwnd == 0 {
		return
	}
	w := r.Right - r.Left
	h := r.Bottom - r.Top
	if w < 32 || h < 32 {
		return
	}
	procSetWinPosG.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(w), uintptr(h), uintptr(swpNoZOrder|swpShowWindow))
}
