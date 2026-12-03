//go:build windows

package main

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func initSettings(inst uintptr) {
	setInst = inst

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

	cAcct = ctl("EDIT", "", 0x00800000|0x00010000|0x0080, cx, y, cw, 28, 0)
	hint("적어 두면 내가 올린 매물은 시세에서 뺍니다", cx, y+32, cw)
	hint("이 창을 닫아도 프로그램은 꺼지지 않고 트레이(시계 옆 아이콘)에서 계속 실행됩니다", lx, int(footY)-28, int(setCW)-36)

	by := int(footY) + 15
	ctl("BUTTON", "프로그램 끄기", 0x00010000|0x000B, lx, by, 130, 36, idQuit)
	ctl("BUTTON", "닫기", 0x00010000|0x000B, int(setCW)-18-100-10-100, by, 100, 36, idHide)
	ctl("BUTTON", "저장", 0x00010000|0x000B, int(setCW)-18-100, by, 100, 36, idSave)
	applyTheme(curTheme)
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
	unregHot()
	setVisible = true
	pShowWindow.Call(setWnd, 5)
	pSetForeground.Call(setWnd)
}

func closeSettings() {
	if !setVisible {
		return
	}
	setVisible = false
	pShowWindow.Call(setWnd, 0)
	if !trayTold {
		trayTold = true
		trayTip("Exile Appraiser가 계속 실행 중입니다", "창을 닫아도 꺼지지 않습니다. 작업 표시줄 오른쪽(시계 옆) 아이콘에서 설정을 다시 열거나 프로그램을 끌 수 있습니다.")
	}
	if curTheme != cfg.Theme {
		applyTheme(cfg.Theme)
	}
	hotOn, hotFail = false, false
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
			cfg.HasPos = false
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
	if cfg.Server != oldServer {
		setServer()
		reloadData()
	}
}

func setProc(h uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case 0x0014:
		fill(wp, 0, 0, setCW+40, setCH+40, sBg)
		frameRc(wp, cardRc, sLine, sCard)
		fill(wp, 0, footY, setCW+40, setCH+40, sFoot)
		fill(wp, 0, footY, setCW+40, footY+1, sLine)
		return 1
	case 0x0138:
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
	case 0x0134, 0x0133:
		pSetTextColor.Call(wp, rgb(th.text))
		pSetBkMode.Call(wp, 1)
		return sField
	case 0x002C:
		(*measureItem)(unsafe.Pointer(lp)).itemHeight = 26
		return 1
	case 0x002B:
		drawCtl((*drawItem)(unsafe.Pointer(lp)))
		return 1
	case 0x0111:
		if wp>>16 == 1 && lp == cTheme && lp != 0 {
			if i, _, _ := pSendMessage.Call(cTheme, 0x0147, 0, 0); int(i) >= 0 && int(i) < len(themes) {
				applyTheme(int(i))
			}
			return 0
		}
		switch wp & 0xffff {
		case idSave, 1:
			saveSettings()
			return 0
		case idHide, 2:
			closeSettings()
			return 0
		case idQuit:
			if msgBox("시세 오버레이를 끌까요?", 0x04|0x20) == 6 {
				pShellNotifyIcon.Call(2, uintptr(unsafe.Pointer(&nid)))
				pPostQuitMessage.Call(0)
			}
			return 0
		}
	case 0x0010:
		closeSettings()
		return 0
	}
	r, _, _ := pDefWindowProc.Call(h, uintptr(msg), wp, lp)
	return r
}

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
