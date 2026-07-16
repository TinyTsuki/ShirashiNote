//go:build windows

package platform

import (
	"sync"
	"syscall"
)

type activateSubclassData struct {
	root uintptr
}

const clickActivateSubclassID = 0x41435456

var (
	activateSubclass   = map[uintptr]*activateSubclassData{}
	activateSubclassMu sync.Mutex
)

func activateWndProc(hwnd, msg, wparam, lparam, _ uintptr, _ uintptr) uintptr {
	activateSubclassMu.Lock()
	data, ok := activateSubclass[hwnd]
	activateSubclassMu.Unlock()
	if !ok || data == nil {
		r, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
		return r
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
	r, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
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
		activateSubclassMu.Lock()
		if _, exists := activateSubclass[hitHwnd]; exists {
			activateSubclassMu.Unlock()
			continue
		}
		activateSubclass[hitHwnd] = &activateSubclassData{root: rootHwnd}
		activateSubclassMu.Unlock()
		if ok, _, _ := procSetWindowSubclass.Call(hitHwnd, cb, clickActivateSubclassID, 0); ok == 0 {
			activateSubclassMu.Lock()
			delete(activateSubclass, hitHwnd)
			activateSubclassMu.Unlock()
			continue
		}
		installed = append(installed, hitHwnd)
	}
	return func() {
		for _, hitHwnd := range installed {
			procRemoveWindowSubclass.Call(hitHwnd, cb, clickActivateSubclassID)
			activateSubclassMu.Lock()
			delete(activateSubclass, hitHwnd)
			activateSubclassMu.Unlock()
		}
	}
}
