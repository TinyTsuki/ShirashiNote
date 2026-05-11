//go:build windows

package platform

import (
	"sync"
	"syscall"
)

type activateSubclassData struct {
	oldProc uintptr
	root    uintptr
}

var (
	activateSubclass   = map[uintptr]*activateSubclassData{}
	activateSubclassMu sync.Mutex
)

func activateWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	activateSubclassMu.Lock()
	data, ok := activateSubclass[hwnd]
	activateSubclassMu.Unlock()
	if !ok || data == nil {
		return 0
	}
	if msg == wmMouseActivate {
		if replayClientClickIfInactive(hwnd, data.root, lparam) {
			return uintptr(maActivateAndEat)
		}
		activateRootWindow(data.root, hwnd)
		return uintptr(maActivate)
	}
	if msg == wmLButtonDown || msg == wmRButtonDown || msg == wmNcLButtonDown || msg == wmNcRButtonDown {
		activateRootWindow(data.root, hwnd)
	}
	r, _, _ := procCallWindowProcWD().Call(data.oldProc, hwnd, msg, wparam, lparam)
	return r
}

var activateCallback = sync.OnceValue(func() uintptr {
	return syscall.NewCallback(activateWndProc)
})

func InstallClickActivateSubclass(rootHwnd uintptr) (uninstall func()) {
	rootHwnd = RootWindowHandle(rootHwnd)
	if rootHwnd == 0 {
		return func() {}
	}
	targets := collectDockSubclassTargets(rootHwnd)
	if len(targets) == 0 {
		return func() {}
	}
	cb := activateCallback()
	var installed []uintptr
	for _, hitHwnd := range targets {
		dockSubclassMu.Lock()
		_, isDock := dockSubclass[hitHwnd]
		dockSubclassMu.Unlock()
		if isDock {
			continue
		}
		old, _, _ := procGetWindowLongPtrD().Call(hitHwnd, uintptr(int64(gwlpWndProcIndex)))
		if old == 0 {
			continue
		}
		activateSubclassMu.Lock()
		if _, exists := activateSubclass[hitHwnd]; exists {
			activateSubclassMu.Unlock()
			continue
		}
		activateSubclass[hitHwnd] = &activateSubclassData{oldProc: old, root: rootHwnd}
		activateSubclassMu.Unlock()
		procSetWindowLongPtrD().Call(hitHwnd, uintptr(int64(gwlpWndProcIndex)), cb)
		installed = append(installed, hitHwnd)
	}
	return func() {
		for _, hitHwnd := range installed {
			activateSubclassMu.Lock()
			data, ok := activateSubclass[hitHwnd]
			if !ok {
				activateSubclassMu.Unlock()
				continue
			}
			delete(activateSubclass, hitHwnd)
			activateSubclassMu.Unlock()
			procSetWindowLongPtrD().Call(hitHwnd, uintptr(int64(gwlpWndProcIndex)), data.oldProc)
		}
	}
}
