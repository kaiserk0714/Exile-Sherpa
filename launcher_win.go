//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// 스타트 런처: 켤 때마다 게임을 고름. 지금은 POE1만 쓸 수 있고 POE2 칸은 자리만 잡아 둠

var (
	lchWnd    uintptr
	lchDone   bool
	lchChoice int // 0 닫음, 1 POE1
	lchHover  int
	lchFontS  uintptr
	lchCard1  = [4]int32{18, 50, 402, 106}
	lchCard2  = [4]int32{18, 116, 402, 172}

	pDestroyWindow = user32.NewProc("DestroyWindow")
)

const lchW, lchH = 420, 272

func lchText(dc uintptr, x, y int32, s string, f uintptr, c uint32) {
	pSelectObject.Call(dc, f)
	pSetTextColor.Call(dc, rgb(c))
	u, _ := syscall.UTF16FromString(tr(s))
	pTextOut.Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
}

func lchPaint(h uintptr) {
	var ps paintStruct
	dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	pSetBkMode.Call(dc, 1)
	fill(dc, 0, 0, lchW+40, lchH+40, sBg)
	old, _, _ := pSelectObject.Call(dc, fontB)
	lchText(dc, 18, 16, "실행할 게임을 고르세요", fontB, th.text)
	// 버전은 오른쪽 위에 작게
	pSelectObject.Call(dc, lchFontS)
	ver := tr("버전 " + version)
	lchText(dc, lchW-18-textW(dc, ver), 19, ver, lchFontS, th.dim)
	// POE1: 쓸 수 있는 칸
	in := sCard
	if lchHover == 1 {
		in = sSel
	}
	frameRc(dc, lchCard1, sAccent, in)
	lchText(dc, lchCard1[0]+16, lchCard1[1]+9, "Path of Exile 1", fontB, th.head)
	lchText(dc, lchCard1[0]+16, lchCard1[1]+31, "시세 오버레이 시작", lchFontS, th.text)
	lchText(dc, lchCard1[2]-32, lchCard1[1]+17, "▶", fontB, th.accent)
	// POE2: 아직 꺼 둔 칸
	frameRc(dc, lchCard2, sLine, sBg)
	lchText(dc, lchCard2[0]+16, lchCard2[1]+9, "Path of Exile 2", fontB, th.dim)
	lchText(dc, lchCard2[0]+16, lchCard2[1]+31, "준비 중 · 아직 사용할 수 없습니다", lchFontS, th.dim)
	// GGG와 무관하다는 고지: 창 너비를 넘지 않게 두 줄씩 (공식 문구는 영어 그대로)
	y := lchCard2[3] + 14
	if !english() {
		lchRaw(dc, 18, y, "이 프로그램은 Grinding Gear Games와 무관하며")
		lchRaw(dc, 18, y+17, "승인이나 보증을 받지 않았습니다.")
		y += 40
	}
	lchRaw(dc, 18, y, "This product isn't affiliated with or endorsed by")
	lchRaw(dc, 18, y+17, "Grinding Gear Games in any way.")
	pSelectObject.Call(dc, old)
	pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
}

// 작은 글씨 한 줄 (번역 없이 그대로)
func lchRaw(dc uintptr, x, y int32, s string) {
	pSelectObject.Call(dc, lchFontS)
	pSetTextColor.Call(dc, rgb(th.dim))
	u, _ := syscall.UTF16FromString(s)
	pTextOut.Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
}

func inRc(r [4]int32, x, y int32) bool { return x >= r[0] && x < r[2] && y >= r[1] && y < r[3] }

func lchProc(h uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case 0x000F: // WM_PAINT
		lchPaint(h)
		return 0
	case 0x0014: // WM_ERASEBKGND
		return 1
	case 0x0200: // WM_MOUSEMOVE
		hv := 0
		if inRc(lchCard1, int32(int16(lp)), int32(int16(lp>>16))) {
			hv = 1
		}
		if hv != lchHover {
			lchHover = hv
			pInvalidateRect.Call(h, 0, 0)
		}
		return 0
	case 0x0202: // WM_LBUTTONUP
		if inRc(lchCard1, int32(int16(lp)), int32(int16(lp>>16))) {
			lchChoice = 1
			pDestroyWindow.Call(h)
		}
		return 0
	case 0x0100: // WM_KEYDOWN: Enter·1 = POE1, Esc = 닫기
		switch wp {
		case 0x0D, 0x31, 0x61:
			lchChoice = 1
			pDestroyWindow.Call(h)
		case 0x1B:
			pDestroyWindow.Call(h)
		}
		return 0
	case wmDestroy:
		lchDone = true
		return 0
	}
	r, _, _ := pDefWindowProc.Call(h, uintptr(msg), wp, lp)
	return r
}

// 런처 창을 띄우고 고를 때까지 기다림. POE1을 골랐으면 true
func runLauncher(inst uintptr) bool {
	lchFontS = mkFont(15, 400)
	cls := u16("PoeStartLauncher")
	wc := wndClassEx{wndProc: syscall.NewCallback(lchProc), instance: inst, className: cls, icon: appIcon, iconSm: appIcon}
	wc.size = uint32(unsafe.Sizeof(wc))
	wc.cursor, _, _ = user32.NewProc("LoadCursorW").Call(0, 32512)
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	rc := [4]int32{0, 0, lchW, lchH}
	pAdjustWndRc.Call(uintptr(unsafe.Pointer(&rc)), setStyle, 0, setExStyle)
	W, H := rc[2]-rc[0], rc[3]-rc[1]
	sw, sh := screen()
	lchWnd, _, _ = pCreateWindowEx.Call(setExStyle, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Exile Appraiser"))),
		setStyle, uintptr((sw-W)/2), uintptr((sh-H)/2), uintptr(W), uintptr(H), 0, 0, inst, 0)
	if lchWnd == 0 {
		return true // 창을 못 만들면 그냥 POE1로 시작
	}
	pShowWindow.Call(lchWnd, 5)
	pSetForeground.Call(lchWnd)
	var m msgT
	for !lchDone {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return false
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return lchChoice == 1
}
