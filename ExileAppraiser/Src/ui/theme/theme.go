//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	curTheme                                                          int
	th                                                                = &themes[defaultTheme]
	colMap                                                            = map[uint32]uintptr{}
	barBrush                                                          uintptr
	sBg, sCard, sField, sLine, sFoot, sAccent, sSel, sPressed, sHover uintptr

	pRedrawWindow = user32.NewProc("RedrawWindow")
	pDwmSetAttr   = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

func rgb(c uint32) uintptr { return uintptr((c&0xff)<<16 | c&0xff00 | (c>>16)&0xff) }

func brush(c uint32) uintptr {
	b, _, _ := pCreateSolidBr.Call(rgb(c))
	return b
}

func tcol(c uint32, band bool) uintptr {
	if band {
		if c == cTitle || c == cText {
			return rgb(th.headerText)
		}
		return rgb(th.headerSub)
	}
	if v, ok := colMap[c]; ok {
		return v
	}
	return uintptr(c)
}

func themeCaption(w uintptr) {
	if w == 0 {
		return
	}
	dark := uint32(1)
	if th.light {
		dark = 0
	}
	pDwmSetAttr.Call(w, 20, uintptr(unsafe.Pointer(&dark)), 4)
	cap, txt, brd := uint32(rgb(th.header)), uint32(rgb(th.headerText)), uint32(rgb(th.frame))
	pDwmSetAttr.Call(w, 35, uintptr(unsafe.Pointer(&cap)), 4)
	pDwmSetAttr.Call(w, 36, uintptr(unsafe.Pointer(&txt)), 4)
	pDwmSetAttr.Call(w, 34, uintptr(unsafe.Pointer(&brd)), 4)
	pRedrawWindow.Call(w, 0, 0, 0x0001|0x0004|0x0080|0x0400)
}

func applyTheme(i int) {
	if i < 0 || i >= len(themes) {
		i = defaultTheme
	}
	curTheme, th = i, &themes[i]
	for _, b := range []uintptr{bgBrush, lineBrush, hiBrush, rowBrush, barBrush, sBg, sCard, sField, sLine, sFoot, sAccent, sSel, sPressed, sHover} {
		if b != 0 {
			pDeleteObject.Call(b)
		}
	}
	bgBrush, lineBrush, hiBrush, rowBrush, barBrush = brush(th.background), brush(th.frame), brush(th.tableSelected), brush(th.border), brush(th.header)
	sBg, sCard, sField, sLine, sFoot, sAccent, sSel = brush(th.background), brush(th.surface), brush(th.inputBackground), brush(th.border), brush(th.sidebar), brush(th.primary), brush(th.surfaceSelected)
	sPressed, sHover = brush(th.primaryPressed), brush(th.surfaceHover)
	colMap = map[uint32]uintptr{
		cTitle: rgb(th.price), cText: rgb(th.textPrimary), cDim: rgb(th.textSecondary), cGood: rgb(th.success), cWarn: rgb(th.error), cHead: rgb(th.heading),
		cStar: rgb(th.star), cPlus: rgb(th.plus), cCraft: rgb(th.craft), cFract: rgb(th.fract), cImpl: rgb(th.impl),
	}
	for _, h := range []uintptr{mainP.hwnd, subP.hwnd, lchWnd} {
		if h != 0 {
			pInvalidateRect.Call(h, 0, 0)
		}
	}
	themeCaption(setWnd)
	themeCaption(thmWnd)
	themeLabel()
}
