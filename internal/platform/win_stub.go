//go:build !windows

package platform

import "vanilla.xin/shirashi/internal/model"

// ApplyOverlayWin32 非 Windows 无操作
func ApplyOverlayWin32(_ uintptr, _ model.WindowMode, _ uint8, _ model.OverlayBackdropMode) error {
	return nil
}

func RootWindowHandle(hwnd uintptr) uintptr {
	return hwnd
}

func ActivateWindow(_ uintptr) {}

func ShowWindow(_ uintptr) {}

func HideWindow(_ uintptr) {}

func SetCurrentProcessAppUserModelID(_ string) {}

// CursorScreenPoint 非 Windows 不可用，返回 ok=false。
func CursorScreenPoint() (x, y int32, ok bool) {
	return 0, 0, false
}

// ApplyDockBorderless 非 Windows 无操作
func ApplyDockBorderless(_ uintptr, _ *OverlayHitState) error {
	return nil
}

// RefreshDockWindowFrame 非 Windows 无操作
func RefreshDockWindowFrame(_ uintptr) {}

func DisableDockShadow(_ uintptr) {}

func ApplyDockBorderlessTransparent(_ uintptr, _ *OverlayHitState) error { return nil }

func ApplySimulatedWindowFrame(_ uintptr, _ bool) error { return nil }

func SyncFramelessWindowDecorations(_ uintptr) {}

// DockStripTopPadPx 非 Windows 恒为 0
func DockStripTopPadPx(_ uintptr) int32 { return 0 }

func ClearWindowRegion(_ uintptr) {}

func ApplyDockRoundedRegion(_ uintptr) {}

func ApplyDockRoundedRegionHeight(_ uintptr, _ int32) {}

func SetDockMouseTransparent(_ uintptr, _ bool) {}

func UpdateDockMouseTransparent(_ uintptr, _ *OverlayHitState) bool { return false }

func DockCursorShouldPass(_ uintptr, _ *OverlayHitState) bool { return false }
