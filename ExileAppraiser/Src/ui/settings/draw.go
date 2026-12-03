//go:build windows

package main

import (
	"unsafe"
)

type drawItem struct {
	ctlType, ctlID, itemID, itemAction, itemState uint32
	_                                             uint32
	hwndItem, hdc                                 uintptr
	rc                                            [4]int32
	itemData                                      uintptr
}

type measureItem struct {
	ctlType, ctlID, itemID, itemWidth, itemHeight uint32
	itemData                                      uintptr
}

func frameRc(dc uintptr, r [4]int32, border, inner uintptr) {
	fill(dc, r[0], r[1], r[2], r[3], border)
	fill(dc, r[0]+1, r[1]+1, r[2]-1, r[3]-1, inner)
}

func drawCtl(d *drawItem) {
	dc := d.hdc
	pSetBkMode.Call(dc, 1)
	if d.ctlType == 4 {
		old, _, _ := pSelectObject.Call(dc, setFontB)
		inner, tc := sFoot, th.textPrimary
		if d.itemState&1 != 0 {
			inner = sSel
		}
		switch d.ctlID {
		case idSave:
			inner, tc = sAccent, th.primaryText
			if d.itemState&1 != 0 {
				inner = sPressed
			}
			frameRc(dc, d.rc, inner, inner)
		case idTheme:
			if d.itemState&1 == 0 {
				inner = sField
			}
			tc = th.heading
			frameRc(dc, d.rc, sLine, inner)
		case idQuit:
			tc = th.error
			frameRc(dc, d.rc, sLine, inner)
		default:
			frameRc(dc, d.rc, sLine, inner)
		}
		pSetTextColor.Call(dc, rgb(tc))
		var buf [64]uint16
		n, _, _ := user32.NewProc("GetWindowTextW").Call(d.hwndItem, uintptr(unsafe.Pointer(&buf[0])), 64)
		rc := d.rc
		pDrawText.Call(dc, uintptr(unsafe.Pointer(&buf[0])), n, uintptr(unsafe.Pointer(&rc)), 0x01|0x04|0x20)
		pSelectObject.Call(dc, old)
		return
	}

	bg := sField
	if d.itemState&1 != 0 {
		bg = sSel
	}
	fill(dc, d.rc[0], d.rc[1], d.rc[2], d.rc[3], bg)
	if d.itemID == 0xFFFFFFFF {
		return
	}
	n, _, _ := pSendMessage.Call(d.hwndItem, 0x0149, uintptr(d.itemID), 0)
	if int32(n) <= 0 || n > 400 {
		return
	}
	buf := make([]uint16, n+1)
	pSendMessage.Call(d.hwndItem, 0x0148, uintptr(d.itemID), uintptr(unsafe.Pointer(&buf[0])))
	old, _, _ := pSelectObject.Call(dc, setFont)
	pSetTextColor.Call(dc, rgb(th.textPrimary))
	rc := [4]int32{d.rc[0] + 6, d.rc[1], d.rc[2], d.rc[3]}
	pDrawText.Call(dc, uintptr(unsafe.Pointer(&buf[0])), n, uintptr(unsafe.Pointer(&rc)), 0x04|0x20|0x0800)
	pSelectObject.Call(dc, old)
}
