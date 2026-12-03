//go:build windows

package main

import (
	"sync"
	"time"
	"unsafe"
)

type panel struct {
	hwnd    uintptr
	src     []Line
	lines   []Line
	x, y    int32
	w, h    int32
	visible bool
	last    [4]int32
	col0    int32
	colW    int32
	hover   int
	hoverC  int
	sel     int
}

var (
	mainP = &panel{hover: -1}
	subP  = &panel{hover: -1}
	hwnd  uintptr

	font, fontB, fontT          uintptr
	bgBrush, lineBrush, hiBrush uintptr
	rowBrush                    uintptr

	mu        sync.Mutex
	busy      bool
	origin    [2]int32
	needPos   bool
	userPos   *[2]int32
	hideAt    time.Time
	nid       notifyIcon
	appIconSm uintptr

	dragOn    bool
	dragMoved bool
	dragFrom  [2]int32
	dragBase  [2]int32
	dragSub   [2]int32
)

const (
	rowH   = 27
	titleH = 32
	sepGap = 13
	padX   = 16
	padY   = 12
)

func show(lines []Line) {
	mu.Lock()
	mainP.src = lines
	mu.Unlock()
	pPostMessage.Call(hwnd, wmAppShow, 0, 0)
}

func apply(p *panel) {
	g := [4]int32{p.x, p.y, p.w, p.h}
	if !p.visible || g != p.last {

		pSetWindowPos.Call(p.hwnd, ^uintptr(0), uintptr(p.x), uintptr(p.y), uintptr(p.w), uintptr(p.h), 0x0010|0x0040)
		p.last = g
	}
	pInvalidateRect.Call(p.hwnd, 0, 0)
	p.visible = true
}

func placeMain() {
	mu.Lock()
	lines := mainP.src
	o, np, up := origin, needPos, userPos
	needPos = false
	mu.Unlock()
	bl, bt, br, bb := bounds()
	var wrapped []Line
	mainP.w, mainP.h, wrapped = measure(mainP, trLines(lines), 400)
	mu.Lock()
	mainP.lines = wrapped
	mu.Unlock()
	if mainP.w > br-bl-20 {
		mainP.w = br - bl - 20
	}
	if up != nil {
		mainP.x, mainP.y = up[0], up[1]
	} else if np || !mainP.visible {
		mainP.x, mainP.y = o[0]+40, o[1]-120
		if mainP.x+mainP.w > br-10 {
			mainP.x = o[0] - 40 - mainP.w
		}
	}
	clamp(mainP, bl, bt, br, bb)
	apply(mainP)
	if subP.visible {
		placeSub()
	}
}

func clamp(p *panel, bl, bt, br, bb int32) {
	if p.x+p.w > br-6 {
		p.x = br - 6 - p.w
	}
	if p.x < bl+6 {
		p.x = bl + 6
	}
	if p.y+p.h > bb-6 {
		p.y = bb - 6 - p.h
	}
	if p.y < bt+6 {
		p.y = bt + 6
	}
}

func notice(lines ...Line) {
	bl, bt, _, _ := bounds()
	mu.Lock()
	if busy {
		mu.Unlock()
		return
	}
	origin = [2]int32{bl - 20, bt + 140}
	needPos = true
	userPos = nil
	hideAt = time.Now().Add(6 * time.Second)
	mu.Unlock()
	show(append([]Line{{Text: "Exile Appraiser v" + version, Color: cTitle, Title: true}}, lines...))
}

func placeSub() {
	mu.Lock()
	lines := subP.src
	mu.Unlock()
	if len(lines) == 0 {
		hideSub()
		return
	}
	bl, bt, br, bb := bounds()
	var wrapped []Line
	subP.w, subP.h, wrapped = measure(subP, trLines(lines), 440)
	mu.Lock()
	subP.lines = wrapped
	mu.Unlock()
	subP.x, subP.y = mainP.x+mainP.w+6, mainP.y
	if subP.x+subP.w > br-6 && mainP.x-6-subP.w >= bl+6 {
		subP.x = mainP.x - 6 - subP.w
	}
	if subP.y+subP.h > bb-6 {
		subP.y = bb - 6 - subP.h
	}
	if subP.y < bt+6 {
		subP.y = bt + 6
	}
	apply(subP)
}

func hideSub() {
	pShowWindow.Call(subP.hwnd, 0)
	subP.visible = false
	mainP.sel = 0
}

func hide() {
	if editOn {
		editGrab(false)
		flowEditKey('X', func([]Line) {})
	}
	awayMain, awaySub = false, false
	hideSub()
	pShowWindow.Call(mainP.hwnd, 0)
	mainP.visible = false
}

func mkWindow(cls *uint16, inst uintptr) uintptr {

	h, _, _ := pCreateWindowEx.Call(0x00000008|0x00000080|0x00080000|0x08000000, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Exile Appraiser"))), 0x80000000, 0, 0, 400, 60, 0, 0, inst, 0)
	if h != 0 {
		pSetLayered.Call(h, 0, 252, 2)
	}
	return h
}
