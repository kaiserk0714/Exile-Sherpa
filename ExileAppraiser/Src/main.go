//go:build windows

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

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
		userPos = &[2]int32{cfg.PosX, cfg.PosY}
	}
	hideAt = time.Time{}
	mu.Unlock()
	pPostMessage.Call(hwnd, wmAppShow, 2, 0)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logf("panic: %v", r)
				show([]Line{L("프로그램 오류가 났습니다. cache 폴더의 log.txt를 보내 주세요.", cWarn)})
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

func wndProc(h uintptr, msg uint32, wp, lp uintptr) uintptr {
	p := mainP
	if h == subP.hwnd && h != 0 {
		p = subP
	}
	switch msg {
	case wmPaint:
		paint(p)
		return 0
	case 0x0014:
		return 1
	case wmAppShow:
		if wp == 2 {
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
		if wp >= editHotBase && int(wp) < editHotBase+len(editKeys) {
			editGrab(flowEditKey(editKeys[wp-editHotBase].k, show))
			return 0
		}
		if wp == 2 && flowEditing() {
			editGrab(flowEditKey('X', show))
			return 0
		}
		if wp == 2 {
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
	case 0x0201:
		pSetCapture.Call(h)
		dragOn, dragMoved = true, false
		dragFrom = cursor()
		dragBase = [2]int32{mainP.x, mainP.y}
		dragSub = [2]int32{subP.x, subP.y}
		return 0
	case 0x0200:
		if dragOn {
			c := cursor()
			dx, dy := c[0]-dragFrom[0], c[1]-dragFrom[1]
			if dx > 4 || dx < -4 || dy > 4 || dy < -4 {
				dragMoved = true
			}
			if dragMoved {
				mainP.x, mainP.y = dragBase[0]+dx, dragBase[1]+dy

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
			hide()
		} else {
			spaceTapped()
		}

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

var dataLoading bool

func reloadData() {
	dataLoading = true
	notice(L("거래소 자료를 받는 중…", cDim))
	go func() {
		defer func() {
			dataLoading = false
			pPostMessage.Call(hwnd, wmAppShow, 4, 0)
		}()
		statsErr = loadStats()
		var lerr error
		if statsErr == nil {
			lerr = loadLeague()
		}
		if lerr == nil && statsErr == nil {
			fresh := loadNinjaCached()
			if !fresh {
				loadDivine()
			}
			loadItems()
			loadStatic()
			if !fresh {
				go func() {
					loadNinjaExtra()
					saveNinja()
				}()
			}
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

func main() {
	runtime.LockOSThread()
	if p, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(p)
	}

	if r, _, _ := shell32.NewProc("IsUserAnAdmin").Call(); r == 0 {
		if exe, err := os.Executable(); err == nil {
			r, _, _ := shell32.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(u16("runas"))), uintptr(unsafe.Pointer(u16(exe))), 0, 0, 1)
			if r <= 32 {
				msgBox("관리자 권한으로 실행하지 못했습니다.\n실행할 때 뜨는 허용 창에서 '예'를 눌러 주세요.", 0x10)
			}
			return
		}
	}
	loadCfg()
	if selfUpdate() {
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
	applyTheme(themeIndex())

	loadImage := user32.NewProc("LoadImageW")
	appIcon, _, _ = loadImage.Call(inst, 1, 1, 0, 0, 0x0040|0x8000)
	smx, _, _ := user32.NewProc("GetSystemMetrics").Call(49)
	smy, _, _ := user32.NewProc("GetSystemMetrics").Call(50)
	appIconSm, _, _ = loadImage.Call(inst, 1, 1, smx, smy, 0x8000)
	if appIcon == 0 {
		appIcon = makeIcon(inst)
	}
	if appIconSm == 0 {
		appIconSm = appIcon
	}
	if !runLauncher(inst) {
		return
	}
	findGame()
	initSettings(inst)
	nid = notifyIcon{hwnd: hwnd, id: 1, flags: 1 | 2 | 4, callbackMsg: wmAppTray}
	nid.size = uint32(unsafe.Sizeof(nid))
	nid.icon = appIconSm
	if nid.icon == 0 {
		nid.icon, _, _ = pLoadIcon.Call(0, 32512)
	}
	copy(nid.tip[:], syscall.StringToUTF16(tr("Exile Appraiser — 왼쪽: 설정, 오른쪽: 메뉴")))
	pShellNotifyIcon.Call(0, uintptr(unsafe.Pointer(&nid)))
	pSetTimer.Call(hwnd, 1, 30, 0)

	reloadData()
	openSettings()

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
