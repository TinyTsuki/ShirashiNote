//go:build windows

package platform

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"

	"vanilla.xin/shirashi/internal/model"
)

var (
	user32OV                         = windows.NewLazySystemDLL("user32.dll")
	gdi32OV                          = windows.NewLazySystemDLL("gdi32.dll")
	procGetWindowLongPtr             = user32OV.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtr             = user32OV.NewProc("SetWindowLongPtrW")
	procSetWindowPos                 = user32OV.NewProc("SetWindowPos")
	procSetLayeredAttr               = user32OV.NewProc("SetLayeredWindowAttributes")
	procInvalidateRect               = user32OV.NewProc("InvalidateRect")
	procGetSystemMetrics             = user32OV.NewProc("GetSystemMetrics")
	procGetSystemMetricsForDpi       = user32OV.NewProc("GetSystemMetricsForDpi")
	procGetDpiForWindow              = user32OV.NewProc("GetDpiForWindow")
	procGetAncestor                  = user32OV.NewProc("GetAncestor")
	procGetWindowRectOV              = user32OV.NewProc("GetWindowRect")
	procGetCursorPosOV               = user32OV.NewProc("GetCursorPos")
	procShowWindow                   = user32OV.NewProc("ShowWindow")
	procSetWindowRgn                 = user32OV.NewProc("SetWindowRgn")
	procIsZoomed                     = user32OV.NewProc("IsZoomed")
	procSetWindowCompositionAttr     = user32OV.NewProc("SetWindowCompositionAttribute")
	procSetCurrentProcessAppUserID   = windows.NewLazySystemDLL("shell32.dll").NewProc("SetCurrentProcessExplicitAppUserModelID")
	procCreateRoundRectRgn           = gdi32OV.NewProc("CreateRoundRectRgn")
	procCreateRectRgn                = gdi32OV.NewProc("CreateRectRgn")
	procDwmSetWindowAttribute        = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	procDwmExtendFrameIntoClientArea = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmExtendFrameIntoClientArea")
)

var gwlStyleIdx = int32(-16)
var gwlExStyle = int32(-20)

const (
	exLayered       = 0x00080000
	exTransparent   = 0x00000020
	exToolWindow    = 0x00000080
	exAppWindow     = 0x00040000
	exNoActivate    = 0x08000000
	swpNoMove       = 0x0002
	swpNoSize       = 0x0001
	swpShowWindow   = 0x0040
	swpFrameChanged = 0x0020
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	lwaAlpha        = 0x00000002
	gaRoot          = 2
	swHide          = 0
	swShow          = 5

	wsCaption     = 0x00C00000
	wsPopup       = 0x80000000
	wsVisible     = 0x10000000
	wsThickFrame  = 0x00040000
	wsMinimizeBox = 0x00020000
	wsMaximizeBox = 0x00010000
	wsSysMenu     = 0x00080000

	smCyCaption = 4

	dwmwaNcRenderingPolicy      = 2
	dwmwaWindowCornerPreference = 33
	dwmwaSystemBackdropType     = 38
	dwmncrpDisabled             = 2
	dwmwcpDonotround            = 1
	dwmsbtNone                  = 1
	dwmsbtTransientWindow       = 3

	dockCornerRadiusPx   = 8
	windowCornerRadiusPx = 12

	dockFoldedCornerMaxPx = 6
)

type dwmMargins struct {
	cxLeftWidth, cxRightWidth, cyTopHeight, cyBottomHeight int32
}

type w32RectOV struct {
	Left, Top, Right, Bottom int32
}

type w32PointOV struct {
	X, Y int32
}

type accentPolicy struct {
	AccentState   uint32
	AccentFlags   uint32
	GradientColor uint32
	AnimationID   uint32
}

type windowCompositionAttribData struct {
	Attrib uintptr
	PvData uintptr
	CbData uintptr
}

// CursorScreenPoint 返回光标屏幕坐标（物理像素），与 Win32 GetCursorPos 一致。
func CursorScreenPoint() (x, y int32, ok bool) {
	var pt w32PointOV
	if r, _, _ := procGetCursorPosOV.Call(uintptr(unsafe.Pointer(&pt))); r == 0 {
		return 0, 0, false
	}
	return pt.X, pt.Y, true
}

func RootWindowHandle(hwnd uintptr) uintptr {
	if hwnd == 0 {
		return 0
	}
	root, _, _ := procGetAncestor.Call(hwnd, uintptr(gaRoot))
	if root != 0 {
		return root
	}
	return hwnd
}

func ActivateWindow(hwnd uintptr) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	procSetForegroundD().Call(hwnd)
	procSetActiveD().Call(hwnd)
	procSetFocusD().Call(hwnd)
}

func ShowWindow(hwnd uintptr) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, uintptr(swShow))
	procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, uintptr(swpNoMove|swpNoSize|swpNoZOrder|swpShowWindow))
}

func HideWindow(hwnd uintptr) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, uintptr(swHide))
}

func SetCurrentProcessAppUserModelID(id string) {
	if id == "" || procSetCurrentProcessAppUserID.Find() != nil {
		return
	}
	p, err := windows.UTF16PtrFromString(id)
	if err != nil {
		return
	}
	procSetCurrentProcessAppUserID.Call(uintptr(unsafe.Pointer(p)))
}

func ApplyOverlayWin32(hwnd uintptr, mode model.WindowMode, alpha uint8, backdrop model.OverlayBackdropMode) error {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return errZeroHWND
	}
	_ = alpha
	applyOverlayBackdrop(hwnd, backdrop)

	exr, _, _ := procGetWindowLongPtr.Call(hwnd, uintptr(int64(gwlExStyle)))
	ex := exr
	ex |= uintptr(exToolWindow)
	ex &^= uintptr(exAppWindow)
	if mode == model.WindowModeDesktop {
		ex |= uintptr(exNoActivate)
	} else {
		ex &^= uintptr(exNoActivate)
	}
	procSetWindowLongPtr.Call(hwnd, uintptr(int64(gwlExStyle)), ex)

	flags := uintptr(swpNoMove | swpNoSize | swpShowWindow | swpFrameChanged)
	if mode == model.WindowModeDesktop {
		flags |= uintptr(swpNoActivate)
	}
	var insert uintptr
	switch mode {
	case model.WindowModeDesktop:
		insert = 1
	case model.WindowModeTop:
		insert = ^uintptr(0)
	default:
		insert = ^uintptr(1)
	}
	procSetWindowPos.Call(hwnd, insert, 0, 0, 0, 0, flags)
	return nil
}

func applyOverlayBackdrop(hwnd uintptr, mode model.OverlayBackdropMode) {
	mode = model.NormalizeOverlayBackdropMode(string(mode))
	if procSetWindowCompositionAttr.Find() == nil {
		state := uint32(0)
		gradient := uint32(0)
		switch mode {
		case model.OverlayBackdropBlur:
			state = 3
		case model.OverlayBackdropAcrylic:
			state = 4
			gradient = 0x20FFFFFF
		}
		accent := accentPolicy{AccentState: state, GradientColor: gradient}
		data := windowCompositionAttribData{
			Attrib: 19,
			PvData: uintptr(unsafe.Pointer(&accent)),
			CbData: unsafe.Sizeof(accent),
		}
		procSetWindowCompositionAttr.Call(hwnd, uintptr(unsafe.Pointer(&data)))
	}
	if procDwmSetWindowAttribute.Find() == nil {
		backdrop := int32(dwmsbtNone)
		if mode == model.OverlayBackdropAcrylic {
			backdrop = int32(dwmsbtTransientWindow)
		}
		procDwmSetWindowAttribute.Call(
			hwnd,
			uintptr(dwmwaSystemBackdropType),
			uintptr(unsafe.Pointer(&backdrop)),
			unsafe.Sizeof(backdrop),
		)
	}
}

func ApplyDockBorderless(hwnd uintptr, hit *OverlayHitState) error {
	return applyDockBorderless(hwnd, hit, true)
}

func ApplyDockBorderlessTransparent(hwnd uintptr, hit *OverlayHitState) error {
	return applyDockBorderless(hwnd, hit, false)
}

// ApplySimulatedWindowFrame 将原生窗口改为 popup，由 WebView 模拟标题栏和边缘。
func ApplySimulatedWindowFrame(hwnd uintptr, resizable bool) error {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return errZeroHWND
	}
	style, _, _ := procGetWindowLongPtr.Call(hwnd, uintptr(int64(gwlStyleIdx)))
	style = simulatedPopupStyle(style, resizable)
	procSetWindowLongPtr.Call(hwnd, uintptr(int64(gwlStyleIdx)), style)
	flags := uintptr(swpFrameChanged | swpNoMove | swpNoSize | swpNoZOrder | swpNoActivate)
	procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, flags)
	return nil
}

func simulatedPopupStyle(style uintptr, resizable bool) uintptr {
	style &^= uintptr(wsCaption | wsThickFrame | wsMinimizeBox | wsMaximizeBox | wsSysMenu)
	style |= uintptr(wsPopup)
	if resizable {
		style |= uintptr(wsThickFrame)
	}
	return style
}

func applyDockBorderless(hwnd uintptr, hit *OverlayHitState, roundedRegion bool) error {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return errZeroHWND
	}
	r, _, _ := procGetWindowLongPtr.Call(hwnd, uintptr(int64(gwlStyleIdx)))
	style := r
	style &^= uintptr(wsCaption | wsThickFrame | wsMinimizeBox | wsMaximizeBox | wsSysMenu)
	style |= uintptr(wsPopup)
	if hit != nil {
		style |= uintptr(wsVisible)
	}
	procSetWindowLongPtr.Call(hwnd, uintptr(int64(gwlStyleIdx)), style)
	if hit != nil {
		hit.StripTopPadPx.Store(0)
	}
	flags := uintptr(swpFrameChanged | swpNoMove | swpNoSize | swpNoZOrder | swpShowWindow)
	procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, flags)
	procInvalidateRect.Call(hwnd, 0, 1)
	procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, flags)
	if roundedRegion {
		ApplyDockRoundedRegion(hwnd)
	} else {
		ClearWindowRegion(hwnd)
	}
	DisableDockShadow(hwnd)
	return nil
}

func DockStripTopPadPx(hwnd uintptr) int32 {
	dpi := uintptr(96)
	if hwnd != 0 {
		d, _, _ := procGetDpiForWindow.Call(hwnd)
		if d != 0 {
			dpi = d
		}
	}
	var cy uintptr
	if procGetSystemMetricsForDpi.Find() == nil {
		cy, _, _ = procGetSystemMetricsForDpi.Call(uintptr(smCyCaption), dpi)
	}
	if cy == 0 {
		cy, _, _ = procGetSystemMetrics.Call(uintptr(smCyCaption))
	}
	v := int32(cy)
	if v < 0 {
		return 0
	}
	return v
}

func RefreshDockWindowFrame(hwnd uintptr) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	flags := uintptr(swpFrameChanged | swpNoMove | swpNoSize | swpNoZOrder | swpShowWindow)
	procInvalidateRect.Call(hwnd, 0, 1)
	procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, flags)
	ApplyDockRoundedRegion(hwnd)
	DisableDockShadow(hwnd)
}

func DisableDockShadow(hwnd uintptr) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	if procDwmExtendFrameIntoClientArea.Find() == nil {
		var margins dwmMargins
		procDwmExtendFrameIntoClientArea.Call(hwnd, uintptr(unsafe.Pointer(&margins)))
	}
	if procDwmSetWindowAttribute.Find() != nil {
		return
	}
	policy := int32(dwmncrpDisabled)
	procDwmSetWindowAttribute.Call(
		hwnd,
		uintptr(dwmwaNcRenderingPolicy),
		uintptr(unsafe.Pointer(&policy)),
		unsafe.Sizeof(policy),
	)
	corner := int32(dwmwcpDonotround)
	procDwmSetWindowAttribute.Call(
		hwnd,
		uintptr(dwmwaWindowCornerPreference),
		uintptr(unsafe.Pointer(&corner)),
		unsafe.Sizeof(corner),
	)
}

// SyncFramelessWindowDecorations leaves anti-aliased corners and shadows to the
// transparent WebView surface. Win32 regions are jagged on Win10 and remove DWM shadows.
func SyncFramelessWindowDecorations(hwnd uintptr) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	ClearWindowRegion(hwnd)
	applyOverlayBackdrop(hwnd, model.OverlayBackdropNormal)
}

// ClearWindowRegion 移除 HWND 裁剪，避免子窗口在圆角 HRGN 外露出黑边。
func ClearWindowRegion(hwnd uintptr) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	procSetWindowRgn.Call(hwnd, 0, 1)
}

func ApplyDockRoundedRegion(hwnd uintptr) {
	applyDockRoundedRegion(hwnd, 0)
}

func ApplyDockRoundedRegionHeight(hwnd uintptr, height int32) {
	applyDockRoundedRegion(hwnd, height)
}

func ApplyWindowRoundedRegion(hwnd uintptr) {
	applyRoundedRegion(hwnd, 0, windowCornerRadiusPx)
}

func applyDockRoundedRegion(hwnd uintptr, clipHeight int32) {
	applyRoundedRegion(hwnd, clipHeight, dockCornerRadiusPx)
}

func applyRoundedRegion(hwnd uintptr, clipHeight int32, cornerRadiusPx int32) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	var r w32RectOV
	procGetWindowRectOV.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w := r.Right - r.Left
	h := r.Bottom - r.Top
	if w <= 0 || h <= 0 {
		return
	}
	if clipHeight > 0 && clipHeight < h {
		h = clipHeight
	}
	dpi := uintptr(96)
	if d, _, _ := procGetDpiForWindow.Call(hwnd); d != 0 {
		dpi = d
	}
	var radius int32
	if clipHeight > 0 {
		radius = int32((dockFoldedCornerMaxPx * int32(dpi)) / 96)
	} else {
		radius = int32((cornerRadiusPx * int32(dpi)) / 96)
	}
	if cap := h / 2; radius > cap {
		radius = cap
	}
	if radius < 3 {
		radius = 3
	}
	ellipse := uintptr(radius * 2)
	hrgn, _, _ := procCreateRoundRectRgn.Call(0, 0, uintptr(w), uintptr(h), ellipse, ellipse)
	if hrgn != 0 {
		procSetWindowRgn.Call(hwnd, hrgn, 1)
	}
}

func SetDockMouseTransparent(hwnd uintptr, enabled bool) {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 {
		return
	}
	exr, _, _ := procGetWindowLongPtr.Call(hwnd, uintptr(int64(gwlExStyle)))
	ex := exr
	if enabled {
		ex |= uintptr(exTransparent)
	} else {
		ex &^= uintptr(exTransparent)
	}
	procSetWindowLongPtr.Call(hwnd, uintptr(int64(gwlExStyle)), ex)
}

func UpdateDockMouseTransparent(hwnd uintptr, st *OverlayHitState) bool {
	hwnd = RootWindowHandle(hwnd)
	if hwnd == 0 || st == nil || !st.ContentThrough.Load() {
		SetDockMouseTransparent(hwnd, false)
		return false
	}
	through := DockCursorShouldPass(hwnd, st)
	SetDockMouseTransparent(hwnd, through)
	return through
}

func DockCursorShouldPass(hwnd uintptr, st *OverlayHitState) bool {
	contentThrough := st.ContentThrough.Load()
	var wr w32RectOV
	if r, _, _ := procGetWindowRectOV.Call(hwnd, uintptr(unsafe.Pointer(&wr))); r == 0 {
		return false
	}
	var pt w32PointOV
	if r, _, _ := procGetCursorPosOV.Call(uintptr(unsafe.Pointer(&pt))); r == 0 {
		return false
	}
	if pt.X < wr.Left || pt.X >= wr.Right || pt.Y < wr.Top || pt.Y >= wr.Bottom {
		return contentThrough
	}
	x := pt.X - wr.Left
	y := pt.Y - wr.Top
	w := wr.Right - wr.Left
	h := wr.Bottom - wr.Top
	topPad := st.StripTopPadPx.Load()
	if topPad < 0 {
		topPad = 0
	}
	headerBottom := topPad + st.StripHeightPx.Load()
	if headerBottom <= topPad {
		headerBottom = topPad + 40
	}
	if st.Folded.Load() && y >= headerBottom {
		return true
	}
	if st.AllowEdgeResize.Load() && isDockResizeBand(x, y, w, h, headerBottom, st.AllowHeightResize.Load()) {
		return false
	}
	if !contentThrough {
		return false
	}
	if y < headerBottom {
		hot := st.ThroughButtonHotWidthPx.Load()
		if hot > 0 && x >= w-hot {
			return false
		}
		return true
	}
	return true
}

func isDockResizeBand(x, y, w, h, headerBottom int32, allowHeight bool) bool {
	if w <= 0 || h <= 0 {
		return false
	}
	b := dockResizeBorderPx
	if b < 2 {
		b = 2
	}
	if allowHeight && (y < b || y >= h-b) {
		return true
	}
	if !allowHeight && (x < b || x >= w-b) {
		return true
	}
	if y >= headerBottom && (x < b || x >= w-b) {
		return true
	}
	return false
}

var errZeroHWND = errors.New("native window handle invalid")
