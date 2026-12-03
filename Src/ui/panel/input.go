//go:build windows

package main

import (
	"strings"
	"unsafe"
)

var editKeys = []struct {
	vk uint32
	k  byte
}{
	{0x30, '0'}, {0x31, '1'}, {0x32, '2'}, {0x33, '3'}, {0x34, '4'}, {0x35, '5'}, {0x36, '6'}, {0x37, '7'}, {0x38, '8'}, {0x39, '9'},
	{0x60, '0'}, {0x61, '1'}, {0x62, '2'}, {0x63, '3'}, {0x64, '4'}, {0x65, '5'}, {0x66, '6'}, {0x67, '7'}, {0x68, '8'}, {0x69, '9'},
	{0xBE, '.'}, {0x6E, '.'}, {0x08, 'B'}, {0x0D, 'E'}, {0x1B, 'X'},
}

const editHotBase = 200

var editOn bool

func editGrab(on bool) {
	if on == editOn {
		return
	}
	editOn = on
	for i, e := range editKeys {
		if on {
			if e.vk == cfg.CloseVK {
				continue
			}
			pRegisterHotKey.Call(hwnd, uintptr(editHotBase+i), 0, uintptr(e.vk))
		} else {
			pUnregisterHotKey.Call(hwnd, uintptr(editHotBase+i))
		}
	}
}

var subClick, subOff, subShown int

func clickSub(row int) {
	mu.Lock()
	lines := subP.lines
	mu.Unlock()
	if row < 0 || row >= len(lines) || lines[row].Click >= 0 {
		return
	}
	if c := lines[row].Click; c <= -3 {

		kind, val := subAction(subClick, subOff, c)
		switch kind {
		case "copy":
			if writeClipboard(val) {
				flashSub(row, "  ✔ 복사됨")
			}
		case "open":
			shell32.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(val))), 0, 0, 1)
		}
		return
	}
	if lines[row].Click == -1 {
		subOff += subShown
	} else {
		subOff = 0
	}
	sl, n := groupLines(subClick, subOff)
	if sl == nil {
		return
	}
	subShown = n
	mu.Lock()
	subP.src = sl
	mu.Unlock()
	subP.hover = -1
	placeSub()
}

func clickRow(row int, x int32) {
	mu.Lock()
	lines := mainP.lines
	mu.Unlock()
	if row < 0 || row >= len(lines) {
		return
	}
	c := lines[row].Click
	if lines[row].Table {
		c = 0
		if k := cellAt(mainP, x); k >= 0 && k < len(lines[row].Cells) {
			c = lines[row].Cells[k].Click
		}
	}
	if c == 0 {
		return
	}
	if len(lines[row].Boxes) == 2 && c >= optBase {
		for k := 0; k < 2; k++ {
			if x0 := boxLeft(mainP.w, k); x >= x0 && x < x0+boxW {
				mu.Lock()
				b := busy
				mu.Unlock()
				if !b {
					editGrab(flowEditStart(c-optBase, k+1, show))
				}
				return
			}
		}
	}
	if c >= stepBase && c <= clickAgain {
		editGrab(false)

		mu.Lock()
		if busy {
			mu.Unlock()
			return
		}
		busy = true
		mu.Unlock()
		if c >= optBase {
			hideSub()
		}
		go func() {
			defer func() {
				if r := recover(); r != nil {
					logf("panic: %v", r)
				}
				mu.Lock()
				busy = false
				mu.Unlock()
			}()
			if g, _ := flowClick(c, show); g > 0 {
				pPostMessage.Call(hwnd, wmAppShow, 3, uintptr(g))
			}
		}()
		return
	}
	if mainP.sel == c && subP.visible {
		hideSub()
		pInvalidateRect.Call(mainP.hwnd, 0, 0)
		return
	}
	openGroup(c)
}

func openGroup(c int) {
	subClick, subOff = c, 0
	sl, n := groupLines(c, 0)
	if sl == nil {
		return
	}
	subShown = n
	mu.Lock()
	subP.src = sl
	mu.Unlock()
	mainP.sel = c
	pInvalidateRect.Call(mainP.hwnd, 0, 0)
	placeSub()
}

func flashSub(row int, mark string) {
	mu.Lock()
	if row >= 0 && row < len(subP.lines) && !strings.HasSuffix(subP.lines[row].Text, mark) {
		ls := append([]Line{}, subP.lines...)
		ls[row].Text += mark
		subP.src = ls
	}
	mu.Unlock()
	placeSub()
}
