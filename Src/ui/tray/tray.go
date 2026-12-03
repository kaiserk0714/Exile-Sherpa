//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

func makeIcon(inst uintptr) uintptr {
	const n = 32
	xor := make([]byte, n*n*4)
	and := make([]byte, n*n/8)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := float64(x)-15.5, float64(y)-15.5
			d2 := dx*dx + dy*dy
			i := (y*n + x) * 4
			var r, g, b byte
			switch {
			case d2 > 15*15:
				and[y*4+x/8] |= 0x80 >> uint(x%8)
				continue
			case d2 > 12.5*12.5:
				r, g, b = 150, 105, 30
			case d2 > 7*7:
				r, g, b = 236, 190, 70
			case d2 > 5*5:
				r, g, b = 150, 105, 30
			default:
				r, g, b = 34, 28, 24
			}

			if d2 <= 12.5*12.5 && d2 > 7*7 && dx+dy < -9 {
				r, g, b = 255, 226, 130
			}
			xor[i], xor[i+1], xor[i+2], xor[i+3] = b, g, r, 255
		}
	}
	h, _, _ := pCreateIcon.Call(inst, n, n, 1, 32, uintptr(unsafe.Pointer(&and[0])), uintptr(unsafe.Pointer(&xor[0])))
	return h
}

var trayTold bool

func trayTip(title, text string) {
	n := nid
	n.flags = 0x10
	n.infoFlags = 1
	copy(n.infoTitle[:len(n.infoTitle)-1], syscall.StringToUTF16(tr(title)))
	copy(n.info[:len(n.info)-1], syscall.StringToUTF16(tr(text)))
	pShellNotifyIcon.Call(1, uintptr(unsafe.Pointer(&n)))
}

func trayMenu() {
	m, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if m == 0 {
		openSettings()
		return
	}
	app := user32.NewProc("AppendMenuW")
	app.Call(m, 0, 1, uintptr(unsafe.Pointer(u16(tr("설정")))))
	app.Call(m, 0x0800, 0, 0)
	app.Call(m, 0, 2, uintptr(unsafe.Pointer(u16(tr("프로그램 끄기")))))
	var p [2]int32
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	owner := setWnd
	if owner == 0 {
		owner = hwnd
	}
	pSetForeground.Call(owner)

	r, _, _ := user32.NewProc("TrackPopupMenu").Call(m, 0x0002|0x0100|0x0080, uintptr(p[0]), uintptr(p[1]), 0, owner, 0)
	pPostMessage.Call(owner, 0, 0, 0)
	user32.NewProc("DestroyMenu").Call(m)
	switch r {
	case 1:
		openSettings()
	case 2:
		pShellNotifyIcon.Call(2, uintptr(unsafe.Pointer(&nid)))
		pPostQuitMessage.Call(0)
	}
}
