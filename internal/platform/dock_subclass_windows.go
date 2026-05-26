//go:build windows

// region WM_NCHITTEST：内容区穿透、标题行区分按钮与拖动带
package platform

import (
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32dock            = sync.OnceValue(func() *syscall.LazyDLL { return syscall.NewLazyDLL("user32.dll") })
	procGetWindowLongPtrD = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("GetWindowLongPtrW") })
	procSetWindowLongPtrD = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("SetWindowLongPtrW") })
	procCallWindowProcWD  = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("CallWindowProcW") })
	procScreenToClientD   = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("ScreenToClient") })
	procClientToScreenD   = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("ClientToScreen") })
	procGetClientRectD    = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("GetClientRect") })
	procGetWindowD        = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("GetWindow") })
	procGetForegroundD    = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("GetForegroundWindow") })
	procGetCursorPosD     = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("GetCursorPos") })
	procSendInputD        = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("SendInput") })
	procSetForegroundD    = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("SetForegroundWindow") })
	procSetActiveD        = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("SetActiveWindow") })
	procSetFocusD         = sync.OnceValue(func() *syscall.LazyProc { return user32dock().NewProc("SetFocus") })
)

const (
	wmNcHitTest        = 0x0084
	wmLButtonDown      = 0x0201
	wmLButtonUp        = 0x0202
	wmRButtonDown      = 0x0204
	wmRButtonUp        = 0x0205
	wmMButtonUp        = 0x0208
	wmNcLButtonDown    = 0x00A1
	wmNcRButtonDown    = 0x00A4
	wmNcMButtonUp      = 0x00A8
	wmWindowPosChanged = 0x0047
	wmMouseActivate    = 0x0021
	maActivate         = 1
	maActivateAndEat   = 2
	maNoactivate       = 3
	htClient           = 1
	htCaption          = 2
	htLeft             = 10
	htRight            = 11
	htTop              = 12
	htTopLeft          = 13
	htTopRight         = 14
	htBottom           = 15
	htBottomLeft       = 16
	htBottomRight      = 17
	gwChild            = 5
	gwHwndNext         = 2
	dockResizeBorderPx = int32(6)
	inputMouse         = uint32(0)
	mouseLeftDown      = uint32(0x0002)
	mouseLeftUp        = uint32(0x0004)
	mouseRightDown     = uint32(0x0008)
	mouseRightUp       = uint32(0x0010)
)

var gwlpWndProcIndex = int32(-4)

type dockSubclassData struct {
	oldProc       uintptr
	state         *OverlayHitState
	onMiddleUp    func()
	onOuterChange func(DockOuterRect)
	// rootHwnd：Fyne 外层框；命中测试常需挂在 GW_CHILD（实际接待鼠标/GPU 子窗）上
	rootHwnd uintptr
}

var (
	dockSubclass   = map[uintptr]*dockSubclassData{}
	dockSubclassMu sync.Mutex
)

type w32Point struct {
	X, Y int32
}

type w32Rect struct {
	Left, Top, Right, Bottom int32
}

type mouseInput struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type inputEvent struct {
	Type uint32
	_    uint32
	Mi   mouseInput
}

func screenToClient(hwnd uintptr, screenX, screenY int32) (cx, cy int32) {
	pt := w32Point{X: screenX, Y: screenY}
	procScreenToClientD().Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y
}

// clientToRoot 将某窗客户坐标映射到 root 客户区，供标题带与 Fyne 布局一致地判断是否穿透
func clientToRoot(fromHwnd, rootHwnd uintptr, cx, cy int32) (rx, ry int32) {
	if fromHwnd == 0 || rootHwnd == 0 || fromHwnd == rootHwnd {
		return cx, cy
	}
	pt := w32Point{X: cx, Y: cy}
	procClientToScreenD().Call(fromHwnd, uintptr(unsafe.Pointer(&pt)))
	procScreenToClientD().Call(rootHwnd, uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y
}

func clientWidth(hwnd uintptr) int32 {
	var r w32Rect
	procGetClientRectD().Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r.Right - r.Left
}

func clientHeight(hwnd uintptr) int32 {
	var r w32Rect
	procGetClientRectD().Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r.Bottom - r.Top
}

// dockNcHitResizeBottomTop 底部与顶部窄带（含四角）用于调节高度与顶角
func dockNcHitResizeBottomTop(cx, cy, cw, ch int32) (uintptr, bool) {
	if cw < 1 || ch < 1 {
		return 0, false
	}
	b := dockResizeBorderPx
	if b < 2 {
		b = 2
	}
	if cy >= ch-b {
		if cx < b {
			return htBottomLeft, true
		}
		if cx >= cw-b {
			return htBottomRight, true
		}
		return htBottom, true
	}
	if cy < b {
		if cx < b {
			return htTopLeft, true
		}
		if cx >= cw-b {
			return htTopRight, true
		}
		return htTop, true
	}
	return 0, false
}

// dockNcHitResizeLeftRight 左右边—仅在标题带以下区域，避免压住折叠/关闭命中区（b 需 ≤ lead/trail 与按钮留出空隙）
func dockNcHitResizeLeftRight(cx, cy, cw, ch, hdrBottom int32) (uintptr, bool) {
	if cw < 1 || ch < 1 {
		return 0, false
	}
	b := dockResizeBorderPx
	if b < 2 {
		b = 2
	}
	if cy < hdrBottom || cy >= ch-b {
		return 0, false
	}
	if cx < b {
		return htLeft, true
	}
	if cx >= cw-b {
		return htRight, true
	}
	return 0, false
}

func dockNcHitResizeLeftRightFull(cx, cw, ch int32) (uintptr, bool) {
	if cw < 1 || ch < 1 {
		return 0, false
	}
	b := dockResizeBorderPx
	if b < 2 {
		b = 2
	}
	if cx < b {
		return htLeft, true
	}
	if cx >= cw-b {
		return htRight, true
	}
	return 0, false
}

func dockHeaderClientRange(st *OverlayHitState) (topPad, hdrBottom int32) {
	topPad = st.StripTopPadPx.Load()
	if topPad < 0 {
		topPad = 0
	}
	strip := st.StripHeightPx.Load()
	if strip <= 0 {
		strip = 40
	}
	hdrBottom = topPad + strip
	return topPad, hdrBottom
}

func dockTryMiddleToggle(data *dockSubclassData, clientY int32) bool {
	if data == nil || data.onMiddleUp == nil {
		return false
	}
	topPad, hdrBottom := dockHeaderClientRange(data.state)
	if clientY >= topPad && clientY < hdrBottom {
		data.onMiddleUp()
		return true
	}
	return false
}

func activateRootWindow(root, focus uintptr) {
	procSetForegroundD().Call(root)
	procSetActiveD().Call(root)
	procSetFocusD().Call(focus)
}

func replayClientClickIfInactive(_ uintptr, root, lparam uintptr) bool {
	fg, _, _ := procGetForegroundD().Call()
	if fg == root {
		return false
	}
	hit := int32(int16(lparam & 0xffff))
	mouseMsg := uintptr((lparam >> 16) & 0xffff)
	if hit != htClient || (mouseMsg != wmLButtonDown && mouseMsg != wmRButtonDown) {
		return false
	}
	var pt w32Point
	if ok, _, _ := procGetCursorPosD().Call(uintptr(unsafe.Pointer(&pt))); ok == 0 {
		return false
	}
	activateRootWindow(root, root)
	replayMouseClick(mouseMsg)
	return true
}

func replayMouseClick(mouseMsg uintptr) {
	down := mouseLeftDown
	up := mouseLeftUp
	if mouseMsg == wmRButtonDown {
		down = mouseRightDown
		up = mouseRightUp
	}
	time.AfterFunc(18*time.Millisecond, func() {
		inputs := [2]inputEvent{
			{Type: inputMouse, Mi: mouseInput{DwFlags: down}},
			{Type: inputMouse, Mi: mouseInput{DwFlags: up}},
		}
		procSendInputD().Call(2, uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(inputs[0]))
	})
}

func dockWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	dockSubclassMu.Lock()
	data, ok := dockSubclass[hwnd]
	dockSubclassMu.Unlock()
	if !ok || data == nil {
		return 0
	}
	callNext := func() uintptr {
		r, _, _ := procCallWindowProcWD().Call(data.oldProc, hwnd, msg, wparam, lparam)
		return r
	}

	if msg == wmMButtonUp {
		cx := int32(int16(lparam & 0xffff))
		cy := int32(int16((lparam >> 16) & 0xffff))
		if cy < 0 {
			return callNext()
		}
		_, ry := clientToRoot(hwnd, data.rootHwnd, cx, cy)
		if dockTryMiddleToggle(data, ry) {
			return 0
		}
		return callNext()
	}
	if msg == wmNcMButtonUp {
		sx := int32(int16(lparam & 0xffff))
		sy := int32(int16((lparam >> 16) & 0xffff))
		cx, cy := screenToClient(data.rootHwnd, sx, sy)
		_ = cx
		if dockTryMiddleToggle(data, cy) {
			return 0
		}
		return callNext()
	}
	if msg == wmMouseActivate && data.state.DesktopNoActivate.Load() {
		return uintptr(maNoactivate)
	}
	if msg == wmMouseActivate {
		if replayClientClickIfInactive(hwnd, data.rootHwnd, lparam) {
			return uintptr(maActivateAndEat)
		}
		activateRootWindow(data.rootHwnd, hwnd)
		return uintptr(maActivate)
	}
	if msg == wmLButtonDown || msg == wmRButtonDown || msg == wmNcLButtonDown || msg == wmNcRButtonDown {
		activateRootWindow(data.rootHwnd, hwnd)
		return callNext()
	}
	if msg == wmWindowPosChanged && data.onOuterChange != nil && data.rootHwnd != 0 && hwnd == data.rootHwnd {
		if r, ok := GetDockWindowOuterRect(data.rootHwnd); ok {
			data.onOuterChange(r)
		}
		return callNext()
	}
	if msg == wmNcHitTest {
		sx := int32(int16(lparam & 0xffff))
		sy := int32(int16((lparam >> 16) & 0xffff))
		cx, cy := screenToClient(data.rootHwnd, sx, sy)
		cw := clientWidth(data.rootHwnd)
		ch := clientHeight(data.rootHwnd)
		topPad, hdrBottom := dockHeaderClientRange(data.state)
		if data.state.ContentThrough.Load() {
			hot := data.state.ThroughButtonHotWidthPx.Load()
			if hot > 0 && hot < 24 {
				hot = 24
			}
			if hot > 0 && cy >= topPad && cy < hdrBottom && cx >= cw-hot && cx < cw {
				return htClient
			}
			return ^uintptr(0)
		}
		if cy < 0 {
			return callNext()
		}
		if data.state.Folded.Load() && cy >= hdrBottom {
			return ^uintptr(0)
		}

		allowEdge := data.state.AllowEdgeResize.Load()
		allowHeight := data.state.AllowHeightResize.Load()
		if allowEdge && !allowHeight {
			if ht, ok := dockNcHitResizeLeftRightFull(cx, cw, ch); ok {
				return ht
			}
		}
		if allowEdge && allowHeight {
			if ht, ok := dockNcHitResizeBottomTop(cx, cy, cw, ch); ok {
				return ht
			}
		}
		if cy < topPad {
			if data.state.ContentThrough.Load() {
				return ^uintptr(0)
			}
			return htClient
		}
		if cy < hdrBottom {
			lead := data.state.HeaderLeadPx.Load()
			trail := data.state.HeaderTrailPx.Load()
			if lead < 24 {
				lead = 40
			}
			if trail < 24 {
				trail = 40
			}
			if cx < lead {
				return htClient
			}
			if cx >= cw-trail {
				return htClient
			}
			return htCaption
		}
		if allowEdge {
			if ht, ok := dockNcHitResizeLeftRight(cx, cy, cw, ch, hdrBottom); ok {
				return ht
			}
		}
		if data.state.ContentThrough.Load() {
			return ^uintptr(0)
		}
		return htClient
	}
	return callNext()
}

var dockCallback = sync.OnceValue(func() uintptr {
	return syscall.NewCallback(dockWndProc)
})

// collectDockSubclassTargets 枚举 root 下全部 HWND（含 root）。GLFW/Fyne 常在深层子窗接待鼠标，仅子类化一层会收不到 WM_NCHITTEST。
func collectDockSubclassTargets(root uintptr) []uintptr {
	if root == 0 {
		return nil
	}
	var out []uintptr
	var walk func(uintptr)
	walk = func(h uintptr) {
		out = append(out, h)
		ch, _, _ := procGetWindowD().Call(h, uintptr(gwChild))
		for ch != 0 {
			walk(ch)
			ch, _, _ = procGetWindowD().Call(ch, uintptr(gwHwndNext))
		}
	}
	walk(root)
	return out
}

// InstallOverlayHitSubclass 为浮窗整棵 HWND 树挂接子类；命中与标题带换算统一在 rootHwnd 客户区
func InstallOverlayHitSubclass(rootHwnd uintptr, st *OverlayHitState, onMiddleUp func(), onOuterChange func(DockOuterRect)) (uninstall func()) {
	rootHwnd = RootWindowHandle(rootHwnd)
	if rootHwnd == 0 || st == nil {
		return func() {}
	}
	targets := collectDockSubclassTargets(rootHwnd)
	if len(targets) == 0 {
		return func() {}
	}
	cb := dockCallback()
	var installed []uintptr
	for _, hitHwnd := range targets {
		old, _, _ := procGetWindowLongPtrD().Call(hitHwnd, uintptr(int64(gwlpWndProcIndex)))
		if old == 0 {
			continue
		}
		dockSubclassMu.Lock()
		if _, exists := dockSubclass[hitHwnd]; exists {
			dockSubclassMu.Unlock()
			continue
		}
		dockSubclass[hitHwnd] = &dockSubclassData{
			oldProc:       old,
			state:         st,
			onMiddleUp:    onMiddleUp,
			onOuterChange: onOuterChange,
			rootHwnd:      rootHwnd,
		}
		dockSubclassMu.Unlock()
		procSetWindowLongPtrD().Call(hitHwnd, uintptr(int64(gwlpWndProcIndex)), cb)
		installed = append(installed, hitHwnd)
	}
	if len(installed) == 0 {
		return func() {}
	}
	return func() {
		for _, hitHwnd := range installed {
			dockSubclassMu.Lock()
			dat, ok := dockSubclass[hitHwnd]
			if !ok {
				dockSubclassMu.Unlock()
				continue
			}
			restore := dat.oldProc
			delete(dockSubclass, hitHwnd)
			dockSubclassMu.Unlock()
			procSetWindowLongPtrD().Call(hitHwnd, uintptr(int64(gwlpWndProcIndex)), restore)
		}
	}
}

// endregion WM_NCHITTEST：内容区穿透、标题行区分按钮与拖动带
