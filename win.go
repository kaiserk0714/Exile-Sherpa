//go:build windows

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassEx  = user32.NewProc("RegisterClassExW")
	pCreateWindowEx   = user32.NewProc("CreateWindowExW")
	pDefWindowProc    = user32.NewProc("DefWindowProcW")
	pGetMessage       = user32.NewProc("GetMessageW")
	pTranslateMessage = user32.NewProc("TranslateMessage")
	pDispatchMessage  = user32.NewProc("DispatchMessageW")
	pPostMessage      = user32.NewProc("PostMessageW")
	pPostQuitMessage  = user32.NewProc("PostQuitMessage")
	pRegisterHotKey   = user32.NewProc("RegisterHotKey")
	pSetWindowPos     = user32.NewProc("SetWindowPos")
	pShowWindow       = user32.NewProc("ShowWindow")
	pInvalidateRect   = user32.NewProc("InvalidateRect")
	pBeginPaint       = user32.NewProc("BeginPaint")
	pEndPaint         = user32.NewProc("EndPaint")
	pFillRect         = user32.NewProc("FillRect")
	pGetClientRect    = user32.NewProc("GetClientRect")
	pGetCursorPos     = user32.NewProc("GetCursorPos")
	pGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	pSetTimer         = user32.NewProc("SetTimer")
	pSetLayered       = user32.NewProc("SetLayeredWindowAttributes")
	pSendInput        = user32.NewProc("SendInput")
	pSetCapture       = user32.NewProc("SetCapture")
	pReleaseCapture   = user32.NewProc("ReleaseCapture")
	pGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	pOpenClipboard    = user32.NewProc("OpenClipboard")
	pCloseClipboard   = user32.NewProc("CloseClipboard")
	pEmptyClipboard   = user32.NewProc("EmptyClipboard")
	pGetClipboardData = user32.NewProc("GetClipboardData")
	pMessageBox       = user32.NewProc("MessageBoxW")
	pLoadIcon         = user32.NewProc("LoadIconW")
	pGetDC            = user32.NewProc("GetDC")
	pReleaseDC        = user32.NewProc("ReleaseDC")

	pCreateFont      = gdi32.NewProc("CreateFontW")
	pCreateCompatDC  = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatBmp = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt          = gdi32.NewProc("BitBlt")
	pDeleteObject    = gdi32.NewProc("DeleteObject")
	pDeleteDC        = gdi32.NewProc("DeleteDC")
	pCreateSolidBr   = gdi32.NewProc("CreateSolidBrush")
	pSelectObject    = gdi32.NewProc("SelectObject")
	pSetBkMode       = gdi32.NewProc("SetBkMode")
	pSetTextColor    = gdi32.NewProc("SetTextColor")
	pTextOut         = gdi32.NewProc("TextOutW")
	pGetTextExtent   = gdi32.NewProc("GetTextExtentPoint32W")
	pGlobalLock      = kernel32.NewProc("GlobalLock")
	pGlobalUnlock    = kernel32.NewProc("GlobalUnlock")
	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
)

const (
	wmDestroy  = 0x0002
	wmPaint    = 0x000F
	wmTimer    = 0x0113
	wmHotkey   = 0x0312
	wmLButtonU = 0x0202
	wmRButtonU = 0x0205
	wmAppShow  = 0x8001
	wmAppTray  = 0x8002
)

type wndClassEx struct {
	size, style                        uint32
	wndProc                            uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	iconSm                             uintptr
}

type msgT struct {
	hwnd   uintptr
	msg    uint32
	wp, lp uintptr
	time   uint32
	pt     [2]int32
	priv   uint32
}

type paintStruct struct {
	hdc      uintptr
	erase    int32
	rc       [4]int32
	restore  int32
	incUpd   int32
	reserved [32]byte
}

type keyInput struct {
	typ   uint32
	_     uint32
	vk    uint16
	scan  uint16
	flags uint32
	time  uint32
	_     uint32
	extra uintptr
	_     [8]byte
}

type notifyIcon struct {
	size        uint32
	hwnd        uintptr
	id          uint32
	flags       uint32
	callbackMsg uint32
	icon        uintptr
	tip         [128]uint16
	state       uint32
	stateMask   uint32
	info        [256]uint16
	ver         uint32
	infoTitle   [64]uint16
	infoFlags   uint32
	guid        [16]byte
	balloonIcon uintptr
}

type panel struct {
	hwnd    uintptr
	src     []Line // 보여 달라고 받은 줄 (원본)
	lines   []Line // 화면에 맞게 줄을 내린 줄 (그리기·클릭에 씀)
	x, y    int32
	w, h    int32
	visible bool
	last    [4]int32
	col0    int32 // 표의 이름 칸 너비
	colW    int32 // 표의 나머지 칸 너비
	hover   int   // 마우스가 올라간 줄 (-1 없음)
	hoverC  int   // 마우스가 올라간 칸 (-1 없음)
	sel     int   // 선택된 묶음 번호 (메인 패널)
}

var (
	mainP = &panel{hover: -1}
	subP  = &panel{hover: -1}
	hwnd  uintptr // 메인 패널 창

	font, fontB, fontT          uintptr
	bgBrush, lineBrush, hiBrush uintptr
	rowBrush                    uintptr

	mu      sync.Mutex
	busy    bool
	origin  [2]int32
	needPos bool      // 다음에 보일 때 위치를 새로 잡을지
	userPos *[2]int32 // 사용자가 끌어다 놓은 위치
	hideAt  time.Time
	nid     notifyIcon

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

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func msgBox(text string, flags uintptr) uintptr {
	r, _, _ := pMessageBox.Call(0, uintptr(unsafe.Pointer(u16(tr(text)))), uintptr(unsafe.Pointer(u16(tr("Exile Appraiser")))), flags|0x00040000|0x00010000)
	return r
}

func cursor() [2]int32 {
	var p [2]int32
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

// 메인 패널 내용을 바꿈 (어느 고루틴에서 불러도 됨)
func show(lines []Line) {
	mu.Lock()
	mainP.src = lines
	mu.Unlock()
	pPostMessage.Call(hwnd, wmAppShow, 0, 0)
}

func fontOf(l Line) uintptr {
	if l.Title {
		return fontT
	}
	if l.Bold {
		return fontB
	}
	return font
}

func textW(dc uintptr, s string) int32 {
	u, _ := syscall.UTF16FromString(s)
	var sz [2]int32
	pGetTextExtent.Call(dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	return sz[0]
}

// 각 줄의 세로 위치와 전체 높이
func layout(lines []Line) ([]int32, int32) {
	ys := make([]int32, len(lines))
	y := int32(padY)
	for i, l := range lines {
		if l.Sep {
			y += sepGap
		}
		ys[i] = y
		if l.Title {
			y += titleH
		} else {
			y += rowH
		}
	}
	return ys, y + padY
}

const segGap = 22 // 색상 안내 조각 사이 간격

const maxColW = 330 // 표 한 칸의 최대 너비: 넘으면 줄을 내림

// 띄어쓰기 기준으로 줄을 나눔 (한 낱말이 칸보다 길면 글자 단위)
func wrapWords(dc uintptr, s string, maxW int32) []string {
	var out []string
	cur := ""
	flush := func() {
		if cur != "" {
			out = append(out, cur)
			cur = ""
		}
	}
	for _, word := range strings.Split(s, " ") {
		try := word
		if cur != "" {
			try = cur + " " + word
		}
		if textW(dc, try) <= maxW {
			cur = try
			continue
		}
		flush()
		if textW(dc, word) <= maxW {
			cur = word
			continue
		}
		for _, r := range word {
			if cur != "" && textW(dc, cur+string(r)) > maxW {
				flush()
			}
			cur += string(r)
		}
	}
	flush()
	return out
}

// 글자를 너비에 맞춰 여러 줄로 나눔.
// 뜻이 이어지는 덩어리를 먼저 지킴: " / "(옵션의 줄 구분)와 " · "(항목 구분)에서 먼저 끊고,
// 덩어리 하나가 칸보다 길 때만 그 안에서 띄어쓰기로 끊음.
func wrapText(dc uintptr, s string, maxW int32) []string {
	if textW(dc, s) <= maxW {
		return []string{s}
	}
	// 구분 기호를 앞 덩어리 끝에 붙여 둠
	var chunks []string
	rest := s
	for {
		a, b := strings.Index(rest, " / "), strings.Index(rest, " · ")
		cut, n := -1, 0
		if a >= 0 && (b < 0 || a < b) {
			cut, n = a, len(" /")
		} else if b >= 0 {
			cut, n = b, len(" ·")
		}
		if cut < 0 {
			chunks = append(chunks, rest)
			break
		}
		chunks = append(chunks, rest[:cut+n])
		rest = rest[cut+n+1:]
	}
	var out []string
	cur := ""
	for _, ch := range chunks {
		try := ch
		if cur != "" {
			try = cur + " " + ch
		}
		if textW(dc, try) <= maxW {
			cur = try
			continue
		}
		if cur != "" {
			out = append(out, cur)
			cur = ""
		}
		if textW(dc, ch) <= maxW {
			cur = ch
			continue
		}
		parts := wrapWords(dc, ch, maxW)
		out = append(out, parts[:len(parts)-1]...)
		cur = parts[len(parts)-1]
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// 줄들의 크기를 재고, 표에서 너무 긴 칸은 줄을 내린 새 줄 목록을 돌려줌
func measure(p *panel, lines []Line, minW int32) (int32, int32, []Line) {
	dc, _, _ := pGetDC.Call(p.hwnd)
	w := minW
	var col0, colW, ncol int32
	for _, l := range lines {
		pSelectObject.Call(dc, fontOf(l))
		tw := textW(dc, l.Text)
		if l.Table {
			if tw+20 > col0 {
				col0 = tw + 20
			}
			if int32(len(l.Cells)) > ncol {
				ncol = int32(len(l.Cells))
			}
			for _, c := range l.Cells {
				cw := textW(dc, c.Text) + 30
				if c.Tag != "" {
					cw += 8 + textW(dc, c.Tag)
				}
				if cw > colW {
					colW = cw
				}
			}
			continue
		}
		if l.Right != "" {
			tw += 28 + textW(dc, l.Right)
		}
		if len(l.Boxes) == 2 {
			tw += 28 + boxW*2 + boxGap
		}
		for _, sg := range l.Segs {
			tw += textW(dc, sg.Text) + segGap
		}
		if len(l.Segs) == 0 && tw+padX*2 > w { // 색상 안내 줄은 폭을 넓히지 않고 넘치면 줄을 내림
			w = tw + padX*2
		}
	}
	if colW < 96 {
		colW = 96
	}
	if colW > maxColW {
		colW = maxColW
	}
	var out []Line
	for _, l := range lines {
		if !l.Table {
			out = append(out, l)
			continue
		}
		pSelectObject.Call(dc, fontOf(l))
		parts := make([][]string, len(l.Cells))
		tagRow := make([]int, len(l.Cells))
		rows := 1
		for k, c := range l.Cells {
			avail := colW - 30
			parts[k] = wrapText(dc, c.Text, avail)
			tagRow[k] = len(parts[k]) - 1
			// 꼬리표가 마지막 줄 옆에 안 들어가면 꼬리표만 다음 줄로 내림 (글자를 좁게 쪼개지 않음)
			if c.Tag != "" && textW(dc, parts[k][tagRow[k]])+8+textW(dc, c.Tag) > avail {
				parts[k] = append(parts[k], "")
				tagRow[k]++
			}
			if len(parts[k]) > rows {
				rows = len(parts[k])
			}
		}
		for r := 0; r < rows; r++ {
			nl := l
			nl.Cells = make([]Cell, len(l.Cells))
			nl.NoRule = r < rows-1
			if r > 0 {
				nl.Text, nl.Sep = "", false
			}
			for k, c := range l.Cells {
				cc := Cell{Color: c.Color, TColor: c.TColor, Click: c.Click}
				if r < len(parts[k]) {
					cc.Text = parts[k][r]
					if r == tagRow[k] {
						cc.Tag = c.Tag
					}
				}
				nl.Cells[k] = cc
			}
			out = append(out, nl)
		}
	}
	p.col0, p.colW = col0, colW
	if tw := padX*2 + col0 + ncol*colW; ncol > 0 && tw > w {
		w = tw
	}
	// 색상 안내 줄: 패널 폭을 넘으면 다음 줄로 내림
	var out2 []Line
	for _, l := range out {
		if len(l.Segs) == 0 {
			out2 = append(out2, l)
			continue
		}
		pSelectObject.Call(dc, fontOf(l))
		cur := l
		cur.Segs = nil
		x := int32(0)
		for _, sg := range l.Segs {
			sw := textW(dc, sg.Text) + segGap
			if x > 0 && x+sw > w-padX*2 {
				out2 = append(out2, cur)
				cur = Line{}
				x = 0
			}
			cur.Segs = append(cur.Segs, sg)
			x += sw
		}
		out2 = append(out2, cur)
	}
	out = out2
	pReleaseDC.Call(p.hwnd, dc)
	_, h := layout(out)
	return w, h, out
}

func screen() (int32, int32) {
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	return int32(sw), int32(sh)
}

func apply(p *panel) {
	g := [4]int32{p.x, p.y, p.w, p.h}
	if !p.visible || g != p.last {
		// HWND_TOPMOST, SWP_NOACTIVATE|SWP_SHOWWINDOW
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

// 잠깐 떴다 사라지는 안내 (게임 창 왼쪽 위)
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

// 서브 패널은 항상 메인 패널 옆에 붙음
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

func rowAt(p *panel, y int32) int {
	mu.Lock()
	lines := p.lines
	mu.Unlock()
	ys, _ := layout(lines)
	for i := range lines {
		if y >= ys[i]-2 && y < ys[i]+rowH-2 {
			return i
		}
	}
	return -1
}

// 가로 위치가 표의 몇 번째 칸인지 (-1: 칸 아님)
func cellAt(p *panel, x int32) int {
	if p.colW <= 0 || x < padX+p.col0 {
		return -1
	}
	return int((x - padX - p.col0) / p.colW)
}

const (
	boxW   = 64 // 숫자 칸 너비
	boxGap = 22 // 두 칸 사이 ("~" 자리)
)

// 패널 너비 w에서 k번째(0 최소, 1 최대) 숫자 칸의 왼쪽 좌표
func boxLeft(w int32, k int) int32 {
	x := w - padX - boxW
	if k == 0 {
		x -= boxW + boxGap
	}
	return x
}

// 숫자 칸 입력용 키들을 단축키로 잡아 둠: 입력하는 동안 이 키들은 게임으로 넘어가지 않음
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
				continue // 닫기 키와 같으면 닫기 키 쪽에서 입력 취소로 처리
			}
			pRegisterHotKey.Call(hwnd, uintptr(editHotBase+i), 0, uintptr(e.vk))
		} else {
			pUnregisterHotKey.Call(hwnd, uintptr(editHotBase+i))
		}
	}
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
	// 보이지 않는 곳에 다 그린 뒤 한 번에 옮겨서 깜빡임을 없앰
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
	// 맨 위 제목 띠: 첫 구분선 위쪽 (아이템 이름 줄)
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
			// 최소 ~ 최대 숫자 칸
			for k, txt := range l.Boxes {
				x0 := boxLeft(w, k)
				border := rowBrush
				if l.BoxSel == k+1 {
					border = sAccent // 입력 중인 칸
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

var subClick, subOff, subShown int

// 서브 패널의 "다음 매물" / "처음 매물로" 줄
func clickSub(row int) {
	mu.Lock()
	lines := subP.lines
	mu.Unlock()
	if row < 0 || row >= len(lines) || lines[row].Click >= 0 {
		return
	}
	if c := lines[row].Click; c <= -3 {
		// 구매 관련 줄: 귓말 복사 또는 거래소 열기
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

// 줄을 눌렀을 때: 그 묶음의 매물을 서브 패널에 보여 줌
func clickRow(row int, x int32) {
	mu.Lock()
	lines := mainP.lines
	mu.Unlock()
	if row < 0 || row >= len(lines) {
		return
	}
	c := lines[row].Click
	if lines[row].Table { // 표에서는 누른 칸의 번호를 씀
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
		// 검색 진행·옵션 체크 줄: 체크는 요청 없이 바뀌고, 검색은 누를 때만 나감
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
				pPostMessage.Call(hwnd, wmAppShow, 3, uintptr(g)) // 받은 매물을 바로 옆에 펼침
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

// 묶음 번호의 매물을 서브 패널에 펼침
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

func keyDown(vk int) bool {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

// 지난 확인 이후 스페이스가 눌린 적이 있는지
func spaceTapped() bool {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(cfg.CloseVK))
	return r&1 != 0
}

func sendCopy() {
	const vkCtrl, vkC, up = 0x11, 0x43, 0x0002
	var in []keyInput
	held := keyDown(vkCtrl)
	if !held {
		in = append(in, keyInput{typ: 1, vk: vkCtrl})
	}
	in = append(in, keyInput{typ: 1, vk: vkC}, keyInput{typ: 1, vk: vkC, flags: up})
	if !held {
		in = append(in, keyInput{typ: 1, vk: vkCtrl, flags: up})
	}
	pSendInput.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
}

func clearClipboard() {
	if r, _, _ := pOpenClipboard.Call(0); r != 0 {
		pEmptyClipboard.Call()
		pCloseClipboard.Call()
	}
}

func writeClipboard(s string) bool {
	u, err := syscall.UTF16FromString(s)
	if err != nil {
		return false
	}
	if r, _, _ := pOpenClipboard.Call(0); r == 0 {
		return false
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	h, _, _ := kernel32.NewProc("GlobalAlloc").Call(0x0002, uintptr(len(u)*2))
	if h == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return false
	}
	for i, c := range u {
		*(*uint16)(unsafe.Pointer(p + uintptr(i)*2)) = c
	}
	pGlobalUnlock.Call(h)
	r, _, _ := user32.NewProc("SetClipboardData").Call(13, h)
	return r != 0
}

// 서브 패널의 한 줄 끝에 잠깐 표시를 붙임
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

func readClipboard() string {
	if r, _, _ := pOpenClipboard.Call(0); r == 0 {
		return ""
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(13) // CF_UNICODETEXT
	if h == 0 {
		return ""
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer pGlobalUnlock.Call(h)
	var buf []uint16
	for i := uintptr(0); i < 1<<16; i++ {
		c := *(*uint16)(unsafe.Pointer(p + i*2))
		if c == 0 {
			break
		}
		buf = append(buf, c)
	}
	return syscall.UTF16ToString(buf)
}

func onHotkey() {
	if editOn {
		editGrab(false)
		flowEditKey('X', func([]Line) {})
	}
	mu.Lock()
	if busy {
		mu.Unlock()
		return
	}
	busy = true
	origin = cursor()
	needPos = true
	userPos = nil
	if !cfg.FollowMouse && cfg.HasPos {
		userPos = &[2]int32{cfg.PosX, cfg.PosY} // 끌어 둔 자리에서 다시 뜸
	}
	hideAt = time.Time{}
	mu.Unlock()
	pPostMessage.Call(hwnd, wmAppShow, 2, 0)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logf("panic: %v", r)
				show([]Line{L("프로그램 오류가 났습니다. overlay-log.txt를 보내 주세요.", cWarn)})
			}
			mu.Lock()
			busy = false
			mu.Unlock()
		}()
		clearClipboard()
		time.Sleep(30 * time.Millisecond)
		sendCopy()
		text := ""
		for i := 0; i < 12 && text == ""; i++ {
			time.Sleep(50 * time.Millisecond)
			text = readClipboard()
		}
		logf("clipboard:\r\n%s", text)
		if text == "" {
			show([]Line{L("아이템 글자를 복사하지 못했습니다.", cWarn), L("게임 창에서 아이템 위에 마우스를 올리고 눌러 주세요.", cDim)})
			return
		}
		priceCheck(text, show)
	}()
}

func pt(lp uintptr) (int32, int32) {
	return int32(int16(lp & 0xffff)), int32(int16((lp >> 16) & 0xffff))
}

func wndProc(h uintptr, msg uint32, wp, lp uintptr) uintptr {
	p := mainP
	if h == subP.hwnd && h != 0 {
		p = subP
	}
	switch msg {
	case wmPaint:
		paint(p)
		return 0
	case 0x0014: // 배경 지우기는 건너뜀 (깜빡임 방지)
		return 1
	case wmAppShow:
		if wp == 2 { // 새 검색 시작: 서브 패널 닫기
			hideSub()
			return 0
		}
		placeMain()
		if wp == 3 {
			openGroup(int(lp))
		}
		if wp == 4 && setVisible {
			refreshSetInfo()
		}
		return 0
	case wmHotkey:
		if wp >= editHotBase && int(wp) < editHotBase+len(editKeys) { // 숫자 칸 입력
			editGrab(flowEditKey(editKeys[wp-editHotBase].k, show))
			return 0
		}
		if wp == 2 && flowEditing() { // 입력 중에 닫기 키: 패널은 두고 입력만 취소
			editGrab(flowEditKey('X', show))
			return 0
		}
		if wp == 2 { // 닫기 키 (게임으로는 넘어가지 않음)
			mu.Lock()
			b := busy
			mu.Unlock()
			if mainP.visible && !b {
				hide()
			}
			return 0
		}
		onHotkey()
		return 0
	case 0x0201: // 왼쪽 버튼 누름: 끌기 준비
		pSetCapture.Call(h)
		dragOn, dragMoved = true, false
		dragFrom = cursor()
		dragBase = [2]int32{mainP.x, mainP.y}
		dragSub = [2]int32{subP.x, subP.y}
		return 0
	case 0x0200: // 마우스 이동
		if dragOn {
			c := cursor()
			dx, dy := c[0]-dragFrom[0], c[1]-dragFrom[1]
			if dx > 4 || dx < -4 || dy > 4 || dy < -4 {
				dragMoved = true
			}
			if dragMoved {
				mainP.x, mainP.y = dragBase[0]+dx, dragBase[1]+dy
				// SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE
				pSetWindowPos.Call(mainP.hwnd, 0, uintptr(mainP.x), uintptr(mainP.y), 0, 0, 0x0001|0x0004|0x0010)
				mainP.last = [4]int32{mainP.x, mainP.y, mainP.w, mainP.h}
				if subP.visible {
					subP.x, subP.y = dragSub[0]+dx, dragSub[1]+dy
					pSetWindowPos.Call(subP.hwnd, 0, uintptr(subP.x), uintptr(subP.y), 0, 0, 0x0001|0x0004|0x0010)
					subP.last = [4]int32{subP.x, subP.y, subP.w, subP.h}
				}
			}
			return 0
		}
		x, y := pt(lp)
		if r, k := rowAt(p, y), cellAt(p, x); r != p.hover || k != p.hoverC {
			p.hover, p.hoverC = r, k
			pInvalidateRect.Call(h, 0, 0)
		}
		return 0
	case wmLButtonU:
		if dragOn {
			dragOn = false
			pReleaseCapture.Call()
			if dragMoved {
				mu.Lock()
				userPos = &[2]int32{mainP.x, mainP.y}
				mu.Unlock()
				if !cfg.FollowMouse {
					cfg.HasPos, cfg.PosX, cfg.PosY = true, mainP.x, mainP.y
					saveCfg()
				}
			} else {
				x, y := pt(lp)
				if p == mainP {
					clickRow(rowAt(p, y), x)
				} else {
					clickSub(rowAt(p, y))
				}
			}
		}
		return 0
	case wmTimer:
		watchGame()
		mu.Lock()
		b, ha := busy, hideAt
		mu.Unlock()
		v := mainP.visible
		if v && !ha.IsZero() && time.Now().After(ha) {
			hide()
		} else if v && !b && (keyDown(int(cfg.CloseVK)) || spaceTapped()) {
			hide() // 스페이스 키로 닫기
		} else {
			spaceTapped()
		}
		// 마우스가 패널 밖으로 나가면 줄 강조 해제
		c := cursor()
		for _, q := range []*panel{mainP, subP} {
			if q.visible && q.hover >= 0 && (c[0] < q.x || c[0] >= q.x+q.w || c[1] < q.y || c[1] >= q.y+q.h) {
				q.hover = -1
				pInvalidateRect.Call(q.hwnd, 0, 0)
			}
		}
		return 0
	case wmAppTray:
		if lp == wmLButtonU {
			openSettings()
		} else if lp == wmRButtonU {
			trayMenu()
		}
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(h, uintptr(msg), wp, lp)
	return r
}

// 트레이 아이콘 오른쪽 누름: 설정 / 프로그램 끄기 메뉴
func trayMenu() {
	m, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if m == 0 {
		openSettings()
		return
	}
	app := user32.NewProc("AppendMenuW")
	app.Call(m, 0, 1, uintptr(unsafe.Pointer(u16(tr("설정")))))
	app.Call(m, 0x0800, 0, 0) // 구분선
	app.Call(m, 0, 2, uintptr(unsafe.Pointer(u16(tr("프로그램 끄기")))))
	var p [2]int32
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	owner := setWnd
	if owner == 0 {
		owner = hwnd
	}
	pSetForeground.Call(owner) // 메뉴 밖을 누르면 닫히게 하려면 필요
	// TPM_RIGHTBUTTON|TPM_RETURNCMD|TPM_NONOTIFY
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

// 거래소 자료(옵션·리그·아이템 목록·환율)를 받음. 시작할 때와 설정에서 서버를 바꿨을 때 부름
var dataLoading bool

func reloadData() {
	dataLoading = true
	notice(L("거래소 자료를 받는 중…", cDim))
	go func() {
		defer func() {
			dataLoading = false
			pPostMessage.Call(hwnd, wmAppShow, 4, 0) // 설정 창이 열려 있으면 상태 글자를 새로 고침
		}()
		statsErr = loadStats()
		var lerr error
		if statsErr == nil {
			lerr = loadLeague()
		}
		if lerr == nil && statsErr == nil {
			loadDivine()
			loadItems()
			loadStatic()
			go loadNinjaExtra()
		}
		if statsErr != nil || lerr != nil {
			e := statsErr
			if e == nil {
				e = lerr
			}
			logf("startup: %v", e)
			notice(L("거래소 자료를 받지 못했습니다: "+errText(e), cWarn))
			return
		}
		g := L("게임: "+gameInfo(), cGood)
		if gameWnd == 0 {
			g = L("게임을 찾는 중… 게임을 켜면 자동으로 붙습니다", cWarn)
		}
		notice(L("준비됨 · 리그: "+league, cGood), g,
			L("게임 창에서 아이템 위에 "+hotName()+" · 닫기: "+keyName(cfg.CloseVK), cDim),
			L("설정·끄기: 작업 표시줄 오른쪽 아이콘", cDim))
	}()
}

func mkFont(size, weight uintptr) uintptr {
	f, _, _ := pCreateFont.Call(^size+1, 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16("맑은 고딕"))))
	return f
}

func mkWindow(cls *uint16, inst uintptr) uintptr {
	// WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_LAYERED|WS_EX_NOACTIVATE, WS_POPUP
	h, _, _ := pCreateWindowEx.Call(0x00000008|0x00000080|0x00080000|0x08000000, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Exile Appraiser"))), 0x80000000, 0, 0, 400, 60, 0, 0, inst, 0)
	if h != 0 {
		pSetLayered.Call(h, 0, 252, 2)
	}
	return h
}

func main() {
	runtime.LockOSThread()
	if p, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(p)
	}
	// 관리자 권한이 아니면 관리자 권한으로 다시 실행
	if r, _, _ := shell32.NewProc("IsUserAnAdmin").Call(); r == 0 {
		if exe, err := os.Executable(); err == nil {
			r, _, _ := shell32.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(u16("runas"))), uintptr(unsafe.Pointer(u16(exe))), 0, 0, 1)
			if r <= 32 {
				msgBox("관리자 권한으로 실행하지 못했습니다.\n실행할 때 뜨는 허용 창에서 '예'를 눌러 주세요.", 0x10)
			}
			return
		}
	}
	loadCfg() // 업데이트 확인 창의 언어를 정하려고 먼저 읽음
	if selfUpdate() { // 새 버전을 받아 다시 켰으면 여기서 끝
		return
	}
	inst, _, _ := pGetModuleHandle.Call(0)
	cls := u16("PoePriceOverlay")
	wc := wndClassEx{wndProc: syscall.NewCallback(wndProc), instance: inst, className: cls}
	wc.size = uint32(unsafe.Sizeof(wc))
	wc.cursor, _, _ = user32.NewProc("LoadCursorW").Call(0, 32512)
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	hwnd = mkWindow(cls, inst)
	subP.hwnd = mkWindow(cls, inst)
	mainP.hwnd = hwnd
	if hwnd == 0 || subP.hwnd == 0 {
		msgBox("창을 만들지 못했습니다.", 0x10)
		return
	}
	font, fontB, fontT = mkFont(18, 400), mkFont(18, 700), mkFont(21, 700)
	loadCfg()
	applyTheme(cfg.Theme)
	appIcon = makeIcon(inst)
	if !runLauncher(inst) { // 스타트 런처에서 게임을 고르지 않고 닫으면 끝냄
		return
	}
	findGame()
	initSettings(inst)
	nid = notifyIcon{hwnd: hwnd, id: 1, flags: 1 | 2 | 4, callbackMsg: wmAppTray}
	nid.size = uint32(unsafe.Sizeof(nid))
	nid.icon = appIcon
	if nid.icon == 0 {
		nid.icon, _, _ = pLoadIcon.Call(0, 32512)
	}
	copy(nid.tip[:], syscall.StringToUTF16(tr("Exile Appraiser — 왼쪽: 설정, 오른쪽: 메뉴")))
	pShellNotifyIcon.Call(0, uintptr(unsafe.Pointer(&nid)))
	pSetTimer.Call(hwnd, 1, 30, 0)

	reloadData()
	openSettings() // 시작하면 설정 창부터 보여 줌: 단축키와 옵션을 확인하고 닫으면 트레이에 남음

	var m msgT
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if setVisible {
			if r, _, _ := pIsDialogMessage.Call(setWnd, uintptr(unsafe.Pointer(&m))); r != 0 {
				continue
			}
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}
