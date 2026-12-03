//go:build windows

package main

import (
	"fmt"
	"strings"
	"time"
	"syscall"
	"unsafe"
)

var (
	comctl32          = syscall.NewLazyDLL("comctl32.dll")
	pIsDialogMessage  = user32.NewProc("IsDialogMessageW")
	pSendMessage      = user32.NewProc("SendMessageW")
	pUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	pSetForeground    = user32.NewProc("SetForegroundWindow")
	pSetWindowText    = user32.NewProc("SetWindowTextW")
	pCreateIcon       = user32.NewProc("CreateIcon")

	appIcon    uintptr
	setWnd     uintptr
	setVisible bool
	setFont    uintptr
	setInst    uintptr
	cInfo      uintptr
	cHot       uintptr
	cClose     uintptr
	cRatio     uintptr
	cPos       uintptr
	cSeller    uintptr
	cDeep      uintptr
)

var closeKeys = []uint32{0x20, 0x1B, 0x09, 0xC0}
var ratios = []int{60, 70, 80, 90, 100}

const (
	idSave = 101
	idQuit = 102
	idHide = 103
)

func regHot() bool {
	r, _, _ := pRegisterHotKey.Call(hwnd, 1, uintptr(cfg.HotMod)|0x4000, uintptr(cfg.HotVK))
	return r != 0
}

func unregHot() { pUnregisterHotKey.Call(hwnd, 1) }

// 트레이·창 아이콘: 금색 동전 모양을 직접 그림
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
			// 왼쪽 위에 밝은 빛
			if d2 <= 12.5*12.5 && d2 > 7*7 && dx+dy < -9 {
				r, g, b = 255, 226, 130
			}
			xor[i], xor[i+1], xor[i+2], xor[i+3] = b, g, r, 255
		}
	}
	h, _, _ := pCreateIcon.Call(inst, n, n, 1, 32, uintptr(unsafe.Pointer(&and[0])), uintptr(unsafe.Pointer(&xor[0])))
	return h
}

func ctl(class, text string, style uintptr, x, y, w, h int, id uintptr) uintptr {
	hc, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(text))),
		0x40000000|0x10000000|style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), setWnd, id, setInst, 0)
	pSendMessage.Call(hc, 0x0030, setFont, 1) // WM_SETFONT
	if text != "" {
		ctlText[hc] = text
	}
	return hc
}

// 설정 창의 글자를 지금 언어로 다시 적음 (서버를 글로벌로 바꾸면 영어)
func relabelSettings() {
	pSetWindowText.Call(setWnd, uintptr(unsafe.Pointer(u16(tr("Exile Appraiser 설정")))))
	for h, s := range ctlText {
		pSetWindowText.Call(h, uintptr(unsafe.Pointer(u16(tr(s)))))
	}
	for h, items := range comboItems {
		sel, _, _ := pSendMessage.Call(h, 0x0147, 0, 0)
		pSendMessage.Call(h, 0x014B, 0, 0) // CB_RESETCONTENT
		for _, s := range items {
			pSendMessage.Call(h, 0x0143, 0, uintptr(unsafe.Pointer(u16(tr(s)))))
		}
		pSendMessage.Call(h, 0x014E, sel, 0)
	}
}

var (
	ctlText    = map[uintptr]string{}
	comboItems = map[uintptr][]string{}
)

func comboBox(x, y, w int, items []string) uintptr {
	// CBS_DROPDOWNLIST|CBS_OWNERDRAWFIXED|CBS_HASSTRINGS|WS_VSCROLL|WS_TABSTOP: 칸 안은 테마 색으로 직접 그림
	hc := ctl("COMBOBOX", "", 0x0003|0x0010|0x0200|0x00200000|0x00010000, x, y, w, 260, 0)
	for _, s := range items {
		pSendMessage.Call(hc, 0x0143, 0, uintptr(unsafe.Pointer(u16(s))))
	}
	comboItems[hc] = items
	pSendMessage.Call(hc, 0x0153, ^uintptr(0), 24) // CB_SETITEMHEIGHT: 선택 칸
	pSendMessage.Call(hc, 0x0153, 0, 26)           // 목록 줄
	return hc
}

var (
	pDrawText     = user32.NewProc("DrawTextW")
	pAdjustWndRc  = user32.NewProc("AdjustWindowRectEx")
	setFontB      uintptr
	cTheme        uintptr
	cAcct         uintptr
	cServer       uintptr
	cTier         uintptr
	hintCtl       = map[uintptr]bool{}
	setCW, setCH  int32 // 창 안쪽 크기
	cardRc, footY = [4]int32{18, 14, 482, 112}, int32(0)
)

const (
	setStyle   = 0x00C00000 | 0x00080000 | 0x00020000 // WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX
	setExStyle = 0x00000008                           // WS_EX_TOPMOST
)

func hint(text string, x, y, w int) {
	hintCtl[ctl("STATIC", text, 0, x, y, w, 20, 0)] = true
}

func initSettings(inst uintptr) {
	setInst = inst
	// 단축키 입력 칸을 쓰려면 공용 컨트롤 준비가 필요
	icc := [2]uint32{8, 0x40}
	comctl32.NewProc("InitCommonControlsEx").Call(uintptr(unsafe.Pointer(&icc)))
	setFont, setFontB = mkFont(16, 400), mkFont(16, 700)
	cls := u16("PoePriceOverlaySettings")
	wc := wndClassEx{wndProc: syscall.NewCallback(setProc), instance: inst, className: cls, icon: appIcon, iconSm: appIcon}
	wc.size = uint32(unsafe.Sizeof(wc))
	wc.cursor, _, _ = user32.NewProc("LoadCursorW").Call(0, 32512)
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	sw, sh := screen()
	setCW, setCH = 500, 722
	footY = setCH - 66
	rc := [4]int32{0, 0, setCW, setCH}
	pAdjustWndRc.Call(uintptr(unsafe.Pointer(&rc)), setStyle, 0, setExStyle)
	W, H := rc[2]-rc[0], rc[3]-rc[1]
	setWnd, _, _ = pCreateWindowEx.Call(setExStyle, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Exile Appraiser 설정"))),
		setStyle, uintptr((sw-W)/2), uintptr((sh-H)/2), uintptr(W), uintptr(H), 0, 0, inst, 0)
	if setWnd == 0 {
		return
	}
	const lx, cx, cw = 18, 168, 314
	// 맨 위 정보 칸 (바탕은 setProc가 그림)
	cInfo = ctl("STATIC", "", 0, 30, 22, 440, 84, 0)
	y := 128
	ctl("STATIC", "테마", 0, lx, y+4, 140, 22, 0)
	var tn []string
	for _, t := range themes {
		tn = append(tn, t.name)
	}
	cTheme = comboBox(cx, y, cw, tn)
	hint("설정 창과 시세창 색이 함께 바뀝니다", cx, y+34, cw)
	y += 64
	ctl("STATIC", "서버", 0, lx, y+4, 140, 22, 0)
	cServer = comboBox(cx, y, cw, []string{"카카오 (한글 클라이언트)", "글로벌 (영어 클라이언트)"})
	y += 42
	ctl("STATIC", "검색 단축키", 0, lx, y+4, 140, 22, 0)
	cHot = ctl("msctls_hotkey32", "", 0x00800000|0x00010000, cx, y, cw, 28, 0)
	hint("칸을 누른 뒤 원하는 키 조합을 누르세요", cx, y+32, cw)
	y += 62
	ctl("STATIC", "패널 닫기 키", 0, lx, y+4, 140, 22, 0)
	var ck []string
	for _, k := range closeKeys {
		ck = append(ck, keyName(k))
	}
	cClose = comboBox(cx, y, cw, ck)
	y += 42
	ctl("STATIC", "수치 여유", 0, lx, y+4, 140, 22, 0)
	var rs []string
	for _, r := range ratios {
		rs = append(rs, fmt.Sprintf("내 수치의 %d%% 이상", r))
	}
	cRatio = comboBox(cx, y, cw, rs)
	y += 42
	ctl("STATIC", "패널이 뜨는 자리", 0, lx, y+4, 140, 22, 0)
	cPos = comboBox(cx, y, cw, []string{"끌어 둔 자리 기억 (끌기 전에는 마우스 옆)", "항상 마우스 옆"})
	y += 42
	ctl("STATIC", "판매자 범위", 0, lx, y+4, 140, 22, 0)
	cSeller = comboBox(cx, y, cw, []string{"즉시 구입 가능한 매물만 (상점 등록)", "전체 (창고 등록·오프라인 포함)", "접속 중인 판매자만"})
	y += 42
	ctl("STATIC", "검색 깊이", 0, lx, y+4, 140, 22, 0)
	cDeep = comboBox(cx, y, cw, []string{"절약 (비슷한 매물 5건이면 멈춤)", "깊게 (세 단계 모두, 요청 많음)"})
	y += 42
	ctl("STATIC", "자동 검색 티어", 0, lx, y+4, 140, 22, 0)
	cTier = comboBox(cx, y, cw, []string{"T1만 자동 체크", "T1~T2 자동 체크", "T1~T3 자동 체크", "T1~T4 자동 체크", "T1~T5 자동 체크", "전부 자동 체크 (티어 무관)"})
	y += 42
	ctl("STATIC", "내 계정 이름", 0, lx, y+4, 140, 22, 0)
	// WS_BORDER|WS_TABSTOP|ES_AUTOHSCROLL
	cAcct = ctl("EDIT", "", 0x00800000|0x00010000|0x0080, cx, y, cw, 28, 0)
	hint("적어 두면 내가 올린 매물은 시세에서 뺍니다", cx, y+32, cw)
	hint("이 창을 닫아도 프로그램은 꺼지지 않고 트레이(시계 옆 아이콘)에서 계속 실행됩니다", lx, int(footY)-28, int(setCW)-36)
	// 아래 버튼 줄: 끄기는 왼쪽, 닫기·저장은 오른쪽. BS_OWNERDRAW로 테마 색을 입힘
	by := int(footY) + 15
	ctl("BUTTON", "프로그램 끄기", 0x00010000|0x000B, lx, by, 130, 36, idQuit)
	ctl("BUTTON", "닫기", 0x00010000|0x000B, int(setCW)-18-100-10-100, by, 100, 36, idHide)
	ctl("BUTTON", "저장", 0x00010000|0x000B, int(setCW)-18-100, by, 100, 36, idSave)
	applyTheme(curTheme)
}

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

// 버튼과 선택 칸을 테마 색으로 그림
func drawCtl(d *drawItem) {
	dc := d.hdc
	pSetBkMode.Call(dc, 1)
	if d.ctlType == 4 { // 버튼
		old, _, _ := pSelectObject.Call(dc, setFontB)
		inner, tc := sFoot, th.text
		if d.itemState&1 != 0 {
			inner = sSel
		}
		switch d.ctlID {
		case idSave:
			inner, tc = sAccent, th.on
			frameRc(dc, d.rc, sAccent, inner)
		case idQuit:
			tc = th.warn
			frameRc(dc, d.rc, sLine, inner)
		default:
			frameRc(dc, d.rc, sLine, inner)
		}
		pSetTextColor.Call(dc, rgb(tc))
		var buf [64]uint16
		n, _, _ := user32.NewProc("GetWindowTextW").Call(d.hwndItem, uintptr(unsafe.Pointer(&buf[0])), 64)
		rc := d.rc
		pDrawText.Call(dc, uintptr(unsafe.Pointer(&buf[0])), n, uintptr(unsafe.Pointer(&rc)), 0x01|0x04|0x20) // 가운데 정렬 한 줄
		pSelectObject.Call(dc, old)
		return
	}
	// 선택 칸과 펼친 목록의 한 줄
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
	tc := th.text
	if d.hwndItem == cTheme {
		tc = th.head
	}
	pSetTextColor.Call(dc, rgb(tc))
	rc := [4]int32{d.rc[0] + 6, d.rc[1], d.rc[2], d.rc[3]}
	pDrawText.Call(dc, uintptr(unsafe.Pointer(&buf[0])), n, uintptr(unsafe.Pointer(&rc)), 0x04|0x20|0x0800) // 세로 가운데, 한 줄, & 그대로
	pSelectObject.Call(dc, old)
}

func indexOf[T comparable](xs []T, v T, def int) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return def
}

func openSettings() {
	if setWnd == 0 {
		return
	}
	hide()
	relabelSettings()
	st := "연결됨"
	if dataLoading {
		st = "자료를 받는 중…"
	} else if statsErr != nil || league == "" {
		st = "자료를 받지 못함 (프로그램을 다시 켜 주세요)"
	}
	rate := fmt.Sprintf("1 디바인 = %g 카오스", divRate)
	if !divFresh {
		rate += " (받지 못해 임시값)"
	}
	info := fmt.Sprintf("버전 %s · %s\r\n게임: %s\r\n거래소 상태: %s · 리그: %s\r\n환율: %s", version, serverName(), gameInfo(), st, league, rate)
	pSendMessage.Call(cServer, 0x014E, uintptr(cfg.Server), 0)
	ti := cfg.AutoTier - 1
	if ti < 0 || ti > 4 {
		ti = 5
		if cfg.AutoTier <= 0 {
			ti = 2
		}
	}
	pSendMessage.Call(cTier, 0x014E, uintptr(ti), 0)
	pSendMessage.Call(cTheme, 0x014E, uintptr(cfg.Theme), 0)
	pSetWindowText.Call(cAcct, uintptr(unsafe.Pointer(u16(cfg.Account))))
	pSetWindowText.Call(cInfo, uintptr(unsafe.Pointer(u16(tr(info)))))
	// 단축키 칸: 아래 바이트 = 키, 위 바이트 = Shift 1, Ctrl 2, Alt 4
	var hm uintptr
	if cfg.HotMod&4 != 0 {
		hm |= 1
	}
	if cfg.HotMod&2 != 0 {
		hm |= 2
	}
	if cfg.HotMod&1 != 0 {
		hm |= 4
	}
	pSendMessage.Call(cHot, 0x0401, uintptr(cfg.HotVK)|hm<<8, 0)
	pSendMessage.Call(cClose, 0x014E, uintptr(indexOf(closeKeys, cfg.CloseVK, 0)), 0)
	pSendMessage.Call(cRatio, 0x014E, uintptr(indexOf(ratios, cfg.Ratio, 2)), 0)
	pi := 0
	if cfg.FollowMouse {
		pi = 1
	}
	pSendMessage.Call(cPos, 0x014E, uintptr(pi), 0)
	si := cfg.Seller
	if si < 0 || si > 2 {
		si = 0
	}
	pSendMessage.Call(cSeller, 0x014E, uintptr(si), 0)
	di := 0
	if cfg.Deep {
		di = 1
	}
	pSendMessage.Call(cDeep, 0x014E, uintptr(di), 0)
	hotOn = false
	unregHot() // 설정 창이 떠 있는 동안에는 단축키를 풀어 둠 (새 조합을 입력받기 위해)
	setVisible = true
	pShowWindow.Call(setWnd, 5)
	pSetForeground.Call(setWnd)
}

var trayTold bool

// 트레이 아이콘에서 말풍선 알림을 띄움
func trayTip(title, text string) {
	n := nid
	n.flags = 0x10 // NIF_INFO
	n.infoFlags = 1
	copy(n.infoTitle[:len(n.infoTitle)-1], syscall.StringToUTF16(tr(title)))
	copy(n.info[:len(n.info)-1], syscall.StringToUTF16(tr(text)))
	pShellNotifyIcon.Call(1, uintptr(unsafe.Pointer(&n)))
}

func closeSettings() {
	if !setVisible {
		return
	}
	setVisible = false
	pShowWindow.Call(setWnd, 0)
	if !trayTold { // 처음 닫을 때 한 번: 트레이에 남아 있다고 알림
		trayTold = true
		trayTip("Exile Appraiser가 계속 실행 중입니다", "창을 닫아도 꺼지지 않습니다. 작업 표시줄 오른쪽(시계 옆) 아이콘에서 설정을 다시 열거나 프로그램을 끌 수 있습니다.")
	}
	if curTheme != cfg.Theme { // 저장하지 않고 닫으면 미리 보던 테마를 되돌림
		applyTheme(cfg.Theme)
	}
	hotOn, hotFail = false, false // 게임 창이 앞에 오면 다시 켜짐
}

func saveSettings() {
	r, _, _ := pSendMessage.Call(cHot, 0x0402, 0, 0)
	vk, hm := uint32(r&0xff), uint32(r>>8)&0xff
	if vk == 0 {
		msgBox("검색 단축키가 비어 있습니다. 칸을 누르고 키 조합을 눌러 주세요.", 0x30)
		return
	}
	var mod uint32
	if hm&1 != 0 {
		mod |= 4
	}
	if hm&2 != 0 {
		mod |= 2
	}
	if hm&4 != 0 {
		mod |= 1
	}
	cfg.HotVK, cfg.HotMod = vk, mod
	if i, _, _ := pSendMessage.Call(cClose, 0x0147, 0, 0); int(i) >= 0 && int(i) < len(closeKeys) {
		cfg.CloseVK = closeKeys[i]
	}
	if i, _, _ := pSendMessage.Call(cRatio, 0x0147, 0, 0); int(i) >= 0 && int(i) < len(ratios) {
		cfg.Ratio = ratios[i]
	}
	if i, _, _ := pSendMessage.Call(cPos, 0x0147, 0, 0); i == 0 || i == 1 {
		cfg.FollowMouse = i == 1
		if cfg.FollowMouse {
			cfg.HasPos = false // 기억해 둔 자리 지움
		}
	}
	if i, _, _ := pSendMessage.Call(cSeller, 0x0147, 0, 0); i <= 2 {
		cfg.Seller = int(i)
	}
	if i, _, _ := pSendMessage.Call(cDeep, 0x0147, 0, 0); i == 0 || i == 1 {
		cfg.Deep = i == 1
	}
	if i, _, _ := pSendMessage.Call(cTheme, 0x0147, 0, 0); int(i) >= 0 && int(i) < len(themes) {
		cfg.Theme = int(i)
	}
	var ab [128]uint16
	user32.NewProc("GetWindowTextW").Call(cAcct, uintptr(unsafe.Pointer(&ab[0])), 128)
	cfg.Account = strings.TrimSpace(syscall.UTF16ToString(ab[:]))
	if i, _, _ := pSendMessage.Call(cTier, 0x0147, 0, 0); int(i) >= 0 && int(i) <= 5 {
		cfg.AutoTier = int(i) + 1
		if i == 5 {
			cfg.AutoTier = 99
		}
	}
	cacheBust = time.Now()
	oldServer := cfg.Server
	if i, _, _ := pSendMessage.Call(cServer, 0x0147, 0, 0); i == 0 || i == 1 {
		cfg.Server = int(i)
	}
	saveCfg()
	closeSettings()
	if cfg.Server != oldServer { // 서버가 바뀌면 그 서버의 옵션·리그·아이템 목록을 새로 받음
		setServer()
		reloadData()
	}
}

func setProc(h uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case 0x0014: // WM_ERASEBKGND: 바탕, 정보 칸, 아래 버튼 줄
		fill(wp, 0, 0, setCW+40, setCH+40, sBg)
		frameRc(wp, cardRc, sLine, sCard)
		fill(wp, 0, footY, setCW+40, setCH+40, sFoot)
		fill(wp, 0, footY, setCW+40, footY+1, sLine)
		return 1
	case 0x0138: // WM_CTLCOLORSTATIC: 글자 색과 바탕
		pSetBkMode.Call(wp, 1)
		switch {
		case lp == cInfo:
			pSetTextColor.Call(wp, rgb(th.text))
			return sCard
		case hintCtl[lp]:
			pSetTextColor.Call(wp, rgb(th.dim))
		default:
			pSetTextColor.Call(wp, rgb(th.text))
		}
		return sBg
	case 0x0134, 0x0133: // 펼친 목록, 입력 칸 바탕
		pSetTextColor.Call(wp, rgb(th.text))
		pSetBkMode.Call(wp, 1)
		return sField
	case 0x002C: // WM_MEASUREITEM
		(*measureItem)(unsafe.Pointer(lp)).itemHeight = 26
		return 1
	case 0x002B: // WM_DRAWITEM
		drawCtl((*drawItem)(unsafe.Pointer(lp)))
		return 1
	case 0x0111: // WM_COMMAND
		if wp>>16 == 1 && lp == cTheme && lp != 0 { // 테마를 고르면 바로 미리 보기
			if i, _, _ := pSendMessage.Call(cTheme, 0x0147, 0, 0); int(i) >= 0 && int(i) < len(themes) {
				applyTheme(int(i))
			}
			return 0
		}
		switch wp & 0xffff {
		case idSave, 1:
			saveSettings()
			return 0
		case idHide, 2: // 2 = Esc
			closeSettings()
			return 0
		case idQuit:
			if msgBox("시세 오버레이를 끌까요?", 0x04|0x20) == 6 {
				pShellNotifyIcon.Call(2, uintptr(unsafe.Pointer(&nid)))
				pPostQuitMessage.Call(0)
			}
			return 0
		}
	case 0x0010: // WM_CLOSE: 창만 숨김
		closeSettings()
		return 0
	}
	r, _, _ := pDefWindowProc.Call(h, uintptr(msg), wp, lp)
	return r
}

// 설정 창 맨 위 정보 칸의 글자를 지금 상태로 다시 적음
func refreshSetInfo() {
	st := "연결됨"
	if dataLoading {
		st = "자료를 받는 중…"
	} else if statsErr != nil || league == "" {
		st = "자료를 받지 못함 (프로그램을 다시 켜 주세요)"
	}
	rate := fmt.Sprintf("1 디바인 = %g 카오스", divRate)
	if !divFresh {
		rate += " (받지 못해 임시값)"
	}
	info := fmt.Sprintf("버전 %s · %s\r\n게임: %s\r\n거래소 상태: %s · 리그: %s\r\n환율: %s", version, serverName(), gameInfo(), st, league, rate)
	pSetWindowText.Call(cInfo, uintptr(unsafe.Pointer(u16(tr(info)))))
}
