//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// 테마: 설정 창과 시세창이 같은 색을 씀. 색은 0xRRGGBB
type theme struct {
	name                                 string
	light                                bool
	bg, text, dim, card, field           uint32
	line, frame, bar, barText, barSub    uint32
	foot, accent, on, ok, warn           uint32
	head, price, sel                     uint32
	star, plus, craft, fract, impl       uint32
}

var themes = []theme{
	{"어두운", false, 0x181c22, 0xe6e6e6, 0x9aa2ad, 0x1f252d, 0x232a34, 0x3a434f, 0x505a66, 0x12151a, 0xffcc66, 0x9aa2ad,
		0x12151a, 0xffcc66, 0x181c22, 0x80e080, 0xff8a80, 0x80d0ff, 0xffcc66, 0x2a323d, 0xffa540, 0xd8b890, 0xb4b4ff, 0xe0c862, 0xb0b0b0},
	{"밝은", true, 0xf4f5f7, 0x1b2027, 0x5b6470, 0xffffff, 0xffffff, 0xc9ced6, 0xaab1bb, 0xffffff, 0x1b2027, 0x5b6470,
		0xffffff, 0x1d4ed8, 0xffffff, 0x0f7a3d, 0xb42318, 0x1d4ed8, 0x8a5200, 0xe3e9f5, 0xb45309, 0x7a5c2e, 0x4338ca, 0x8a6d00, 0x5b6470},
	{"화사한", true, 0xfff8f3, 0x2a1d2e, 0x6b5a6e, 0xffffff, 0xffffff, 0xe3cfd6, 0xc2185b, 0xc2185b, 0xffffff, 0xffe0ea,
		0xfff0f4, 0xc2185b, 0xffffff, 0x00796b, 0xb3261e, 0xc2185b, 0x9a4a00, 0xffe3ec, 0xb45309, 0x7a5c2e, 0x4338ca, 0x8a6d00, 0x6b5a6e},
	{"게임 UI 풍", false, 0x15110c, 0xe2d5b8, 0xa39880, 0x1d1811, 0x0e0b08, 0x5c4c33, 0x8a7347, 0x0e0b08, 0xd4b46a, 0xa39880,
		0x0e0b08, 0xc8a45a, 0x15110c, 0x8fd18a, 0xe58a7a, 0xc8a45a, 0xffd98a, 0x2a2217, 0xffa540, 0xd8b890, 0xb4b4ff, 0xe0c862, 0xb0a890},
	{"시원한", false, 0x0f1b2d, 0xe8f0fa, 0x9db0c8, 0x16263d, 0x0b1524, 0x2f4666, 0x3d5a82, 0x0b1524, 0x7fd0ff, 0x9db0c8,
		0x0b1524, 0x38bdf8, 0x06202e, 0x6ee7a8, 0xff9a8f, 0x7fd0ff, 0xffd166, 0x1c3150, 0xffa540, 0xd8b890, 0xb4b4ff, 0xe0c862, 0xb0b8c4},
}

var (
	curTheme int
	th       = &themes[0]
	colMap   = map[uint32]uintptr{}
	barBrush uintptr
	sBg, sCard, sField, sLine, sFoot, sAccent, sSel uintptr

	pRedrawWindow = user32.NewProc("RedrawWindow")
	pDwmSetAttr   = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

// 0xRRGGBB → 윈도우 색 값(0x00BBGGRR)
func rgb(c uint32) uintptr { return uintptr((c&0xff)<<16 | c&0xff00 | (c>>16)&0xff) }

func brush(c uint32) uintptr {
	b, _, _ := pCreateSolidBr.Call(rgb(c))
	return b
}

// 줄에 적힌 색 이름표(cTitle 등)를 지금 테마의 색으로 바꿈. band: 맨 위 제목 띠 안의 줄
func tcol(c uint32, band bool) uintptr {
	if band {
		if c == cTitle || c == cText {
			return rgb(th.barText)
		}
		return rgb(th.barSub)
	}
	if v, ok := colMap[c]; ok {
		return v
	}
	return uintptr(c)
}

func applyTheme(i int) {
	if i < 0 || i >= len(themes) {
		i = 0
	}
	curTheme, th = i, &themes[i]
	for _, b := range []uintptr{bgBrush, lineBrush, hiBrush, rowBrush, barBrush, sBg, sCard, sField, sLine, sFoot, sAccent, sSel} {
		if b != 0 {
			pDeleteObject.Call(b)
		}
	}
	bgBrush, lineBrush, hiBrush, rowBrush, barBrush = brush(th.bg), brush(th.frame), brush(th.sel), brush(th.line), brush(th.bar)
	sBg, sCard, sField, sLine, sFoot, sAccent, sSel = brush(th.bg), brush(th.card), brush(th.field), brush(th.line), brush(th.foot), brush(th.accent), brush(th.sel)
	colMap = map[uint32]uintptr{
		cTitle: rgb(th.price), cText: rgb(th.text), cDim: rgb(th.dim), cGood: rgb(th.ok), cWarn: rgb(th.warn), cHead: rgb(th.head),
		cStar: rgb(th.star), cPlus: rgb(th.plus), cCraft: rgb(th.craft), cFract: rgb(th.fract), cImpl: rgb(th.impl),
	}
	for _, h := range []uintptr{mainP.hwnd, subP.hwnd} {
		if h != 0 {
			pInvalidateRect.Call(h, 0, 0)
		}
	}
	if setWnd != 0 {
		// 제목 표시줄 색 (윈도우 11에서만 적용, 그 아래 버전은 그대로 둠)
		dark := uint32(1)
		if th.light {
			dark = 0
		}
		pDwmSetAttr.Call(setWnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
		cap, txt, brd := uint32(rgb(th.bar)), uint32(rgb(th.barText)), uint32(rgb(th.frame))
		pDwmSetAttr.Call(setWnd, 35, uintptr(unsafe.Pointer(&cap)), 4)
		pDwmSetAttr.Call(setWnd, 36, uintptr(unsafe.Pointer(&txt)), 4)
		pDwmSetAttr.Call(setWnd, 34, uintptr(unsafe.Pointer(&brd)), 4)
		pRedrawWindow.Call(setWnd, 0, 0, 0x0001|0x0004|0x0080|0x0400) // INVALIDATE|ERASE|ALLCHILDREN|FRAME
	}
}
