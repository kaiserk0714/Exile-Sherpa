//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	comctl32          = syscall.NewLazyDLL("comctl32.dll")
	pIsDialogMessage  = user32.NewProc("IsDialogMessageW")
	pSendMessage      = user32.NewProc("SendMessageW")
	pUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	pSetForeground    = user32.NewProc("SetForegroundWindow")
	pSetWindowText    = user32.NewProc("SetWindowTextW")
	pCreateIcon       = user32.NewProc("CreateIcon")

	appIcon    uintptr
	setWnd     uintptr
	setVisible bool
	setFont    uintptr
	setInst    uintptr
	cInfo      uintptr
	cHot       uintptr
	cClose     uintptr
	cRatio     uintptr
	cPos       uintptr
	cSeller    uintptr
	cLeague    uintptr
)

var closeKeys = []uint32{0x20, 0x1B, 0x09, 0xC0}

var ratios = []int{60, 70, 80, 90, 100}

const (
	idSave  = 101
	idQuit  = 102
	idHide  = 103
	idTheme = 104
)

func ctl(class, text string, style uintptr, x, y, w, h int, id uintptr) uintptr {
	hc, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(text))),
		0x40000000|0x10000000|style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), setWnd, id, setInst, 0)
	pSendMessage.Call(hc, 0x0030, setFont, 1)
	if text != "" {
		ctlText[hc] = text
	}
	return hc
}

func relabelSettings() {
	pSetWindowText.Call(setWnd, uintptr(unsafe.Pointer(u16(tr("Exile Appraiser 설정")))))
	for h, s := range ctlText {
		pSetWindowText.Call(h, uintptr(unsafe.Pointer(u16(tr(s)))))
	}
	for h, items := range comboItems {
		sel, _, _ := pSendMessage.Call(h, 0x0147, 0, 0)
		pSendMessage.Call(h, 0x014B, 0, 0)
		for _, s := range items {
			pSendMessage.Call(h, 0x0143, 0, uintptr(unsafe.Pointer(u16(tr(s)))))
		}
		pSendMessage.Call(h, 0x014E, sel, 0)
	}
	themeLabel()
	fillLeagues()
}

func fillLeagues() {
	if cLeague == 0 {
		return
	}
	pSendMessage.Call(cLeague, 0x014B, 0, 0)
	if len(leagues) == 0 {
		pSendMessage.Call(cLeague, 0x0143, 0, uintptr(unsafe.Pointer(u16(tr("자료를 받는 중…")))))
		pSendMessage.Call(cLeague, 0x014E, 0, 0)
		return
	}
	sel := 0
	for i, l := range leagues {
		pSendMessage.Call(cLeague, 0x0143, 0, uintptr(unsafe.Pointer(u16(l))))
		if l == league {
			sel = i
		}
	}
	pSendMessage.Call(cLeague, 0x014E, uintptr(sel), 0)
}

var (
	ctlText    = map[uintptr]string{}
	comboItems = map[uintptr][]string{}
)

func comboBox(x, y, w int, items []string) uintptr {

	hc := ctl("COMBOBOX", "", 0x0003|0x0010|0x0200|0x00200000|0x00010000, x, y, w, 260, 0)
	for _, s := range items {
		pSendMessage.Call(hc, 0x0143, 0, uintptr(unsafe.Pointer(u16(s))))
	}
	comboItems[hc] = items
	pSendMessage.Call(hc, 0x0153, ^uintptr(0), 24)
	pSendMessage.Call(hc, 0x0153, 0, 26)
	return hc
}

var (
	pDrawText     = user32.NewProc("DrawTextW")
	pAdjustWndRc  = user32.NewProc("AdjustWindowRectEx")
	setFontB      uintptr
	cThemeBtn     uintptr
	cAcct         uintptr
	cServer       uintptr
	cTier         uintptr
	hintCtl       = map[uintptr]bool{}
	setCW, setCH  int32
	cardRc, footY = [4]int32{18, 14, 482, 112}, int32(0)
)

const (
	setStyle   = 0x00C00000 | 0x00080000 | 0x00020000
	setExStyle = 0x00000008
)

func hint(text string, x, y, w int) {
	hintCtl[ctl("STATIC", text, 0, x, y, w, 20, 0)] = true
}

func indexOf[T comparable](xs []T, v T, def int) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return def
}
