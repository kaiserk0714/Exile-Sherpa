//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	thmWnd   uintptr
	thmHover = -1
	thmDown  = -1
)

const (
	thmM, thmCW, thmCH, thmGap = 18, 164, 138, 10
	thmW                       = thmM*2 + thmCW*5 + thmGap*4
	thmFootY                   = thmM + thmCH*2 + thmGap + 18
	thmH                       = thmFootY + 66
)

var (
	thmReset = [4]int32{thmM, thmFootY + 15, thmM + 170, thmFootY + 51}
	thmClose = [4]int32{thmW - thmM - 100, thmFootY + 15, thmW - thmM, thmFootY + 51}
)

func thmCard(i int) [4]int32 {
	x := int32(thmM + (i%5)*(thmCW+thmGap))
	y := int32(thmM + (i/5)*(thmCH+thmGap))
	return [4]int32{x, y, x + thmCW, y + thmCH}
}

func fillC(dc uintptr, l, t, r, b int32, c uint32) {
	br := brush(c)
	fill(dc, l, t, r, b, br)
	pDeleteObject.Call(br)
}

func thmAt(x, y int32) int {
	for i := range themes {
		if inRc(thmCard(i), x, y) {
			return i
		}
	}
	if inRc(thmReset, x, y) {
		return 100
	}
	if inRc(thmClose, x, y) {
		return 101
	}
	return -1
}

func thmButton(dc uintptr, r [4]int32, label string, id int) {
	in := sFoot
	if thmDown == id {
		in = sSel
	} else if thmHover == id {
		in = sHover
	}
	frameRc(dc, r, sLine, in)
	s := tr(label)
	pSelectObject.Call(dc, setFontB)
	lchText(dc, r[0]+(r[2]-r[0]-textW(dc, s))/2, r[1]+9, label, setFontB, th.textPrimary)
}

func thmPaint(h uintptr) {
	var ps paintStruct
	dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	pSetBkMode.Call(dc, 1)
	old, _, _ := pSelectObject.Call(dc, setFont)
	fill(dc, 0, 0, thmW+40, thmFootY, sBg)
	for i := range themes {
		t := &themes[i]
		r := thmCard(i)

		in := sCard
		if thmHover == i {
			in = sHover
		}
		if i == curTheme {
			fill(dc, r[0], r[1], r[2], r[3], sAccent)
			fill(dc, r[0]+2, r[1]+2, r[2]-2, r[3]-2, in)
		} else {
			frameRc(dc, r, sLine, in)
		}

		px, py := r[0]+10, r[1]+10
		pw, phh := int32(thmCW-20), int32(62)
		fillC(dc, px-1, py-1, px+pw+1, py+phh+1, t.border)
		fillC(dc, px, py, px+pw, py+phh, t.background)
		fillC(dc, px, py, px+pw, py+10, t.header)
		fillC(dc, px, py+10, px+30, py+phh, t.sidebar)
		fillC(dc, px+5, py+16, px+25, py+19, t.primary)
		fillC(dc, px+5, py+24, px+25, py+27, t.textMuted)
		fillC(dc, px+5, py+32, px+25, py+35, t.textMuted)
		fillC(dc, px+36, py+16, px+pw-6, py+phh-6, t.border)
		fillC(dc, px+37, py+17, px+pw-7, py+phh-7, t.surface)
		fillC(dc, px+43, py+23, px+pw-40, py+27, t.textPrimary)
		fillC(dc, px+43, py+31, px+pw-22, py+34, t.textSecondary)
		fillC(dc, px+pw-40, py+40, px+pw-13, py+49, t.primary)

		for k, c := range []uint32{t.background, t.sidebar, t.surface, t.primary, t.textPrimary} {
			sx := px + int32(k)*26
			fillC(dc, sx, py+70, sx+22, py+82, t.border)
			fillC(dc, sx+1, py+71, sx+21, py+81, c)
		}

		lchText(dc, px, py+88, t.name, lchFontS, th.textPrimary)
		if i == curTheme {
			lchText(dc, px, py+106, "✓ 사용 중", lchFontS, th.heading)
		}
	}

	fill(dc, 0, thmFootY, thmW+40, thmH+40, sFoot)
	fill(dc, 0, thmFootY, thmW+40, thmFootY+1, sLine)
	thmButton(dc, thmReset, "기본 테마로 초기화", 100)
	thmButton(dc, thmClose, "닫기", 101)
	pSelectObject.Call(dc, old)
	pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
}

func pickTheme(i int) {
	if i < 0 || i >= len(themes) {
		i = defaultTheme
	}
	cfg.Theme2 = i + 1
	saveCfg()
	applyTheme(i)
	if thmWnd != 0 {
		pInvalidateRect.Call(thmWnd, 0, 0)
	}
}

func thmProc(h uintptr, msg uint32, wp, lp uintptr) uintptr {
	x, y := int32(int16(lp)), int32(int16(lp>>16))
	switch msg {
	case 0x000F:
		thmPaint(h)
		return 0
	case 0x0014:
		return 1
	case 0x0200:
		if hv := thmAt(x, y); hv != thmHover {
			thmHover = hv
			pInvalidateRect.Call(h, 0, 0)
		}
		return 0
	case 0x0201:
		thmDown = thmAt(x, y)
		pInvalidateRect.Call(h, 0, 0)
		return 0
	case 0x0202:
		at, was := thmAt(x, y), thmDown
		thmDown = -1
		pInvalidateRect.Call(h, 0, 0)
		if at != was || at < 0 {
			return 0
		}
		switch {
		case at == 100:
			pickTheme(defaultTheme)
		case at == 101:
			pShowWindow.Call(h, 0)
		default:
			pickTheme(at)
		}
		return 0
	case 0x0100:
		if wp == 0x1B {
			pShowWindow.Call(h, 0)
		}
		return 0
	case 0x0010:
		pShowWindow.Call(h, 0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(h, uintptr(msg), wp, lp)
	return r
}

func openThemes() {
	if thmWnd == 0 {
		cls := u16("ExileAppraiserThemes")
		wc := wndClassEx{wndProc: syscall.NewCallback(thmProc), instance: setInst, className: cls, icon: appIcon, iconSm: appIcon}
		wc.size = uint32(unsafe.Sizeof(wc))
		wc.cursor, _, _ = user32.NewProc("LoadCursorW").Call(0, 32512)
		pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
		rc := [4]int32{0, 0, thmW, thmH}
		const style = 0x00C00000 | 0x00080000
		pAdjustWndRc.Call(uintptr(unsafe.Pointer(&rc)), style, 0, setExStyle)
		W, H := rc[2]-rc[0], rc[3]-rc[1]
		sw, sh := screen()
		thmWnd, _, _ = pCreateWindowEx.Call(setExStyle, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(tr("색상 테마")))),
			style, uintptr((sw-W)/2), uintptr((sh-H)/2), uintptr(W), uintptr(H), setWnd, 0, setInst, 0)
		if thmWnd == 0 {
			return
		}
		themeCaption(thmWnd)
	}
	pSetWindowText.Call(thmWnd, uintptr(unsafe.Pointer(u16(tr("색상 테마")))))
	thmHover, thmDown = -1, -1
	pShowWindow.Call(thmWnd, 5)
	pSetForeground.Call(thmWnd)
}

func themeLabel() {
	if cThemeBtn != 0 {
		pSetWindowText.Call(cThemeBtn, uintptr(unsafe.Pointer(u16(tr(th.name)+"   ▶"))))
	}
}
