//go:build windows

package platform

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type NativeWindowRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

var (
	user32Assist              = windows.NewLazySystemDLL("user32.dll")
	procEnumWindowsAssist     = user32Assist.NewProc("EnumWindows")
	procIsWindowVisibleAssist = user32Assist.NewProc("IsWindowVisible")
	procIsIconicAssist        = user32Assist.NewProc("IsIconic")
	procGetClassNameAssist    = user32Assist.NewProc("GetClassNameW")
	procGetWindowRectAssist   = user32Assist.NewProc("GetWindowRect")
	dwmapiAssist              = windows.NewLazySystemDLL("dwmapi.dll")
	procDwmGetWindowAttribute = dwmapiAssist.NewProc("DwmGetWindowAttribute")
)

const dwmwaCloaked = 14

func SupportsEdgeWindowAssist() bool { return true }

// VisibleTopLevelWindowRects 返回可作为吸附参照的真实顶层窗口物理坐标。
func VisibleTopLevelWindowRects(exclude uintptr) []NativeWindowRect {
	exclude = RootWindowHandle(exclude)
	rects := make([]NativeWindowRect, 0, 24)
	callback := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if hwnd == 0 || hwnd == exclude {
			return 1
		}
		if visible, _, _ := procIsWindowVisibleAssist.Call(hwnd); visible == 0 {
			return 1
		}
		if iconic, _, _ := procIsIconicAssist.Call(hwnd); iconic != 0 {
			return 1
		}
		var cloaked uint32
		if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked)); hr == 0 && cloaked != 0 {
			return 1
		}
		if ignoredAssistWindowClass(windowClassName(hwnd)) {
			return 1
		}
		var rect NativeWindowRect
		if ok, _, _ := procGetWindowRectAssist.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
			return 1
		}
		if rect.Right-rect.Left < 80 || rect.Bottom-rect.Top < 60 {
			return 1
		}
		rects = append(rects, rect)
		return 1
	})
	procEnumWindowsAssist.Call(callback, 0)
	return rects
}

// CursorInsideNativeWindow 使用物理像素判断光标是否位于窗口外框内。
func CursorInsideNativeWindow(hwnd uintptr) bool {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return false
	}
	var rect NativeWindowRect
	if ok, _, _ := procGetWindowRectAssist.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		return false
	}
	x, y, ok := CursorScreenPoint()
	return ok && x >= rect.Left && x < rect.Right && y >= rect.Top && y < rect.Bottom
}

func windowClassName(hwnd uintptr) string {
	buffer := make([]uint16, 128)
	length, _, _ := procGetClassNameAssist.Call(hwnd, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	if length == 0 {
		return ""
	}
	return windows.UTF16ToString(buffer[:length])
}

func ignoredAssistWindowClass(className string) bool {
	switch strings.ToLower(strings.TrimSpace(className)) {
	case "progman", "workerw", "shell_traywnd", "shell_secondarytraywnd", "multitaskingviewframe":
		return true
	default:
		return false
	}
}

// ApplyEdgePeekRegion 只保留贴边标签附近的原生命中与绘制区域。
func ApplyEdgePeekRegion(hwnd uintptr, edge string) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	var rect w32RectOV
	if ok, _, _ := procGetWindowRectOV.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		return
	}
	width := rect.Right - rect.Left
	height := rect.Bottom - rect.Top
	if width <= 0 || height <= 0 {
		return
	}
	dpi := uintptr(96)
	if value, _, _ := procGetDpiForWindow.Call(hwnd); value != 0 {
		dpi = value
	}
	peek := int32(38 * dpi / 96)
	length := int32(72 * dpi / 96)
	radius := int32(14 * dpi / 96)
	if length > height && (edge == "left" || edge == "right") {
		length = height
	}
	if length > width && (edge == "top" || edge == "bottom") {
		length = width
	}
	var left, top, right, bottom int32
	switch edge {
	case "left":
		left, right = width-peek, width+1
		top, bottom = (height-length)/2, (height+length)/2
	case "right":
		left, right = 0, peek+1
		top, bottom = (height-length)/2, (height+length)/2
	case "top":
		top, bottom = height-peek, height+1
		left, right = (width-length)/2, (width+length)/2
	case "bottom":
		top, bottom = 0, peek+1
		left, right = (width-length)/2, (width+length)/2
	default:
		ClearWindowRegion(hwnd)
		return
	}
	hrgn, _, _ := procCreateRoundRectRgn.Call(uintptr(left), uintptr(top), uintptr(right), uintptr(bottom), uintptr(radius*2), uintptr(radius*2))
	if hrgn != 0 {
		procSetWindowRgn.Call(hwnd, hrgn, 1)
	}
}
