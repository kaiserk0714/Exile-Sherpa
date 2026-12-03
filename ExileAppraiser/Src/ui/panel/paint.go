//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

const (
	boxW   = 64
	boxGap = 22
)

func boxLeft(w int32, k int) int32 {
	x := w - padX - boxW
	if k == 0 {
		x -= boxW + boxGap
	}
	return x
}

func fill(dc uintptr, l, t, r, b int32, br uintptr) {
	rc := [4]int32{l, t, r, b}
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&rc)), br)
}

func paint(p *panel) {
	var ps paintStruct
	wdc, _, _ := pBeginPaint.Call(p.hwnd, uintptr(unsafe.Pointer(&ps)))
	var rc [4]int32
	pGetClientRect.Call(p.hwnd, uintptr(unsafe.Pointer(&rc)))
	w, h := rc[2], rc[3]

	dc, _, _ := pCreateCompatDC.Call(wdc)
	bmp, _, _ := pCreateCompatBmp.Call(wdc, uintptr(w), uintptr(h))
	oldBmp, _, _ := pSelectObject.Call(dc, bmp)
	fill(dc, 0, 0, w, h, lineBrush)
	fill(dc, 1, 1, w-1, h-1, bgBrush)
	pSetBkMode.Call(dc, 1)
	mu.Lock()
	lines := p.lines
	mu.Unlock()
	ys, _ := layout(lines)

	bandEnd := 0
	for i, l := range lines {
		if l.Sep {
			if i >= 1 && i <= 4 {
				bandEnd = i
				fill(dc, 1, 1, w-1, ys[i]-sepGap/2, barBrush)
			}
			break
		}
	}
	oldFont, _, _ := pSelectObject.Call(dc, font)
	for i, l := range lines {
		y := ys[i]
		band := i < bandEnd
		if l.Sep {
			fill(dc, padX, y-sepGap/2-1, w-padX, y-sepGap/2, lineBrush)
		}
		if l.Click != 0 && (i == p.hover || (l.Click > 0 && l.Click == p.sel)) {
			fill(dc, 6, y-2, w-6, y+rowH-3, hiBrush)
		}
		pSelectObject.Call(dc, fontOf(l))
		if l.Table {
			if !l.NoRule {
				fill(dc, padX, y+rowH-4, w-padX, y+rowH-3, rowBrush)
			}
			for k, c := range l.Cells {
				x0 := padX + p.col0 + int32(k)*p.colW
				if c.Click != 0 && ((i == p.hover && k == p.hoverC) || c.Click == p.sel) {
					fill(dc, x0+1, y-3, x0+p.colW, y+rowH-4, hiBrush)
				}
				fill(dc, x0, y-3, x0+1, y+rowH-3, lineBrush)
				if c.Text == "" && c.Tag == "" {
					continue
				}
				if c.Text != "" {
					pSetTextColor.Call(dc, tcol(c.Color, band))
					u, _ := syscall.UTF16FromString(c.Text)
					pTextOut.Call(dc, uintptr(x0+12), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
				}
				if c.Tag != "" {
					tc := c.TColor
					if tc == 0 {
						tc = cDim
					}
					pSetTextColor.Call(dc, tcol(tc, band))
					t, _ := syscall.UTF16FromString(c.Tag)
					tx := x0 + 12
					if c.Text != "" {
						tx += textW(dc, c.Text) + 8
					}
					pTextOut.Call(dc, uintptr(tx), uintptr(y), uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)-1))
				}
			}
		}
		sx := int32(padX)
		for _, sg := range l.Segs {
			pSetTextColor.Call(dc, tcol(sg.Color, band))
			u, _ := syscall.UTF16FromString(sg.Text)
			pTextOut.Call(dc, uintptr(sx), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
			sx += textW(dc, sg.Text) + segGap
		}
		if l.Text != "" {
			pSetTextColor.Call(dc, tcol(l.Color, band))
			u, _ := syscall.UTF16FromString(l.Text)
			pTextOut.Call(dc, padX, uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
		}
		if l.Right != "" {
			pSetTextColor.Call(dc, tcol(l.RColor, band))
			u, _ := syscall.UTF16FromString(l.Right)
			x := w - padX - textW(dc, l.Right)
			pTextOut.Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
		}
		if len(l.Boxes) == 2 {

			for k, txt := range l.Boxes {
				x0 := boxLeft(w, k)
				border := rowBrush
				if l.BoxSel == k+1 {
					border = sAccent
				}
				fill(dc, x0, y-3, x0+boxW, y+rowH-5, border)
				fill(dc, x0+1, y-2, x0+boxW-1, y+rowH-6, hiBrush)
				if txt != "" {
					pSetTextColor.Call(dc, tcol(cText, false))
					u, _ := syscall.UTF16FromString(txt)
					pTextOut.Call(dc, uintptr(x0+boxW-8-textW(dc, txt)), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
				}
			}
			pSetTextColor.Call(dc, tcol(cDim, false))
			t, _ := syscall.UTF16FromString("~")
			pTextOut.Call(dc, uintptr(boxLeft(w, 1)-boxGap/2-4), uintptr(y), uintptr(unsafe.Pointer(&t[0])), 1)
		}
	}
	pBitBlt.Call(wdc, 0, 0, uintptr(w), uintptr(h), dc, 0, 0, 0x00CC0020)
	pSelectObject.Call(dc, oldFont)
	pSelectObject.Call(dc, oldBmp)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(dc)
	pEndPaint.Call(p.hwnd, uintptr(unsafe.Pointer(&ps)))
}
