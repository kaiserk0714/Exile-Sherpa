//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassEx  = user32.NewProc("RegisterClassExW")
	pCreateWindowEx   = user32.NewProc("CreateWindowExW")
	pDefWindowProc    = user32.NewProc("DefWindowProcW")
	pGetMessage       = user32.NewProc("GetMessageW")
	pTranslateMessage = user32.NewProc("TranslateMessage")
	pDispatchMessage  = user32.NewProc("DispatchMessageW")
	pPostMessage      = user32.NewProc("PostMessageW")
	pPostQuitMessage  = user32.NewProc("PostQuitMessage")
	pRegisterHotKey   = user32.NewProc("RegisterHotKey")
	pSetWindowPos     = user32.NewProc("SetWindowPos")
	pShowWindow       = user32.NewProc("ShowWindow")
	pInvalidateRect   = user32.NewProc("InvalidateRect")
	pBeginPaint       = user32.NewProc("BeginPaint")
	pEndPaint         = user32.NewProc("EndPaint")
	pFillRect         = user32.NewProc("FillRect")
	pGetClientRect    = user32.NewProc("GetClientRect")
	pGetCursorPos     = user32.NewProc("GetCursorPos")
	pGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	pSetTimer         = user32.NewProc("SetTimer")
	pSetLayered       = user32.NewProc("SetLayeredWindowAttributes")
	pSendInput        = user32.NewProc("SendInput")
	pSetCapture       = user32.NewProc("SetCapture")
	pReleaseCapture   = user32.NewProc("ReleaseCapture")
	pGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	pOpenClipboard    = user32.NewProc("OpenClipboard")
	pCloseClipboard   = user32.NewProc("CloseClipboard")
	pEmptyClipboard   = user32.NewProc("EmptyClipboard")
	pGetClipboardData = user32.NewProc("GetClipboardData")
	pMessageBox       = user32.NewProc("MessageBoxW")
	pLoadIcon         = user32.NewProc("LoadIconW")
	pGetDC            = user32.NewProc("GetDC")
	pReleaseDC        = user32.NewProc("ReleaseDC")

	pCreateFont      = gdi32.NewProc("CreateFontW")
	pCreateCompatDC  = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatBmp = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt          = gdi32.NewProc("BitBlt")
	pDeleteObject    = gdi32.NewProc("DeleteObject")
	pDeleteDC        = gdi32.NewProc("DeleteDC")
	pCreateSolidBr   = gdi32.NewProc("CreateSolidBrush")
	pSelectObject    = gdi32.NewProc("SelectObject")
	pSetBkMode       = gdi32.NewProc("SetBkMode")
	pSetTextColor    = gdi32.NewProc("SetTextColor")
	pTextOut         = gdi32.NewProc("TextOutW")
	pGetTextExtent   = gdi32.NewProc("GetTextExtentPoint32W")
	pGlobalLock      = kernel32.NewProc("GlobalLock")
	pGlobalUnlock    = kernel32.NewProc("GlobalUnlock")
	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
)

const (
	wmDestroy  = 0x0002
	wmPaint    = 0x000F
	wmTimer    = 0x0113
	wmHotkey   = 0x0312
	wmLButtonU = 0x0202
	wmRButtonU = 0x0205
	wmAppShow  = 0x8001
	wmAppTray  = 0x8002
)

type wndClassEx struct {
	size, style                        uint32
	wndProc                            uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	iconSm                             uintptr
}

type msgT struct {
	hwnd   uintptr
	msg    uint32
	wp, lp uintptr
	time   uint32
	pt     [2]int32
	priv   uint32
}

type paintStruct struct {
	hdc      uintptr
	erase    int32
	rc       [4]int32
	restore  int32
	incUpd   int32
	reserved [32]byte
}

type keyInput struct {
	typ   uint32
	_     uint32
	vk    uint16
	scan  uint16
	flags uint32
	time  uint32
	_     uint32
	extra uintptr
	_     [8]byte
}

type notifyIcon struct {
	size        uint32
	hwnd        uintptr
	id          uint32
	flags       uint32
	callbackMsg uint32
	icon        uintptr
	tip         [128]uint16
	state       uint32
	stateMask   uint32
	info        [256]uint16
	ver         uint32
	infoTitle   [64]uint16
	infoFlags   uint32
	guid        [16]byte
	balloonIcon uintptr
}

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func msgBox(text string, flags uintptr) uintptr {
	r, _, _ := pMessageBox.Call(0, uintptr(unsafe.Pointer(u16(tr(text)))), uintptr(unsafe.Pointer(u16(tr("Exile Appraiser")))), flags|0x00040000|0x00010000)
	return r
}

func cursor() [2]int32 {
	var p [2]int32
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

func screen() (int32, int32) {
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	return int32(sw), int32(sh)
}

func keyDown(vk int) bool {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

func pt(lp uintptr) (int32, int32) {
	return int32(int16(lp & 0xffff)), int32(int16((lp >> 16) & 0xffff))
}

func mkFont(size, weight uintptr) uintptr {
	f, _, _ := pCreateFont.Call(^size+1, 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16("맑은 고딕"))))
	return f
}
