//go:build windows

package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	pEnumWindows     = user32.NewProc("EnumWindows")
	pIsWindow        = user32.NewProc("IsWindow")
	pIsWindowVisible = user32.NewProc("IsWindowVisible")
	pGetWindowPid    = user32.NewProc("GetWindowThreadProcessId")
	pGetClassName    = user32.NewProc("GetClassNameW")
	pGetForeground   = user32.NewProc("GetForegroundWindow")
	pGetWindowRect   = user32.NewProc("GetWindowRect")
	pOpenProcess     = kernel32.NewProc("OpenProcess")
	pCloseHandle     = kernel32.NewProc("CloseHandle")
	pQueryImageName  = kernel32.NewProc("QueryFullProcessImageNameW")

	gameWnd  uintptr
	gamePid  uint32
	gameName string
	enumCb   = syscall.NewCallback(enumProc)
	hotOn    bool
	closeOn  bool   // 닫기 키를 단축키로 잡고 있는지
	closeVK  uint32 // 잡고 있는 닫기 키
	hotFail  bool
	awayMain bool
	awaySub  bool
	tick     int
)

func procName(pid uint32) string {
	h, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if h == 0 {
		return ""
	}
	defer pCloseHandle.Call(h)
	buf := make([]uint16, 520)
	n := uint32(len(buf))
	if r, _, _ := pQueryImageName.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); r == 0 {
		return ""
	}
	full := syscall.UTF16ToString(buf[:n])
	return filepath.Base(strings.ReplaceAll(full, "\\", "/"))
}

func enumProc(h, _ uintptr) uintptr {
	if v, _, _ := pIsWindowVisible.Call(h); v == 0 {
		return 1
	}
	var pid uint32
	pGetWindowPid.Call(h, uintptr(unsafe.Pointer(&pid)))
	cls := make([]uint16, 64)
	pGetClassName.Call(h, uintptr(unsafe.Pointer(&cls[0])), 64)
	name := procName(pid)
	if syscall.UTF16ToString(cls) == "POEWindowClass" || strings.HasPrefix(strings.ToLower(name), "pathofexile") {
		gameWnd, gamePid, gameName = h, pid, name
		return 0 // 찾았으니 그만
	}
	return 1
}

// Path of Exile 프로세스의 창을 찾음
func findGame() bool {
	gameWnd, gamePid, gameName = 0, 0, ""
	pEnumWindows.Call(enumCb, 0)
	if gameWnd != 0 {
		logf("game found: %s pid=%d", gameName, gamePid)
	}
	return gameWnd != 0
}

func gameAlive() bool {
	if gameWnd == 0 {
		return false
	}
	r, _, _ := pIsWindow.Call(gameWnd)
	return r != 0
}

// 패널을 둘 수 있는 범위: 게임 창 (없으면 주 모니터)
func bounds() (l, t, r, b int32) {
	if gameAlive() {
		var rc [4]int32
		if ok, _, _ := pGetWindowRect.Call(gameWnd, uintptr(unsafe.Pointer(&rc))); ok != 0 && rc[2]-rc[0] > 300 && rc[3]-rc[1] > 300 {
			return rc[0], rc[1], rc[2], rc[3]
		}
	}
	sw, sh := screen()
	return 0, 0, sw, sh
}

// 0.03초마다 불림: 게임이 앞에 있을 때만 단축키를 켜고, 다른 창으로 가면 패널을 숨김
func watchGame() {
	tick++
	if tick%33 == 1 && !gameAlive() {
		had := gameWnd != 0
		if findGame() {
			notice(L("게임에 붙었습니다: "+gameInfo(), cGood))
		} else if had {
			logf("game closed")
		}
	}
	if setVisible {
		return
	}
	fg, _, _ := pGetForeground.Call()
	inGame := gameWnd != 0 && fg == gameWnd
	own := fg == mainP.hwnd || fg == subP.hwnd || fg == setWnd
	switch {
	case inGame && !hotOn && !hotFail:
		if regHot() {
			hotOn = true
		} else {
			hotFail = true
			notice(L(hotName()+" 조합키를 등록하지 못했습니다.", cWarn), L("트레이 아이콘 → 설정에서 다른 키로 바꿔 주세요.", cDim))
		}
	case !inGame && !own && hotOn:
		unregHot()
		hotOn = false
		// 패널은 그대로 둠: 닫기 키를 누를 때까지 화면에 남음 (화면 캡처도 가능)
	}
	if editOn && !inGame { // 게임 밖으로 나가면 숫자 입력을 끝내서 숫자 키를 돌려줌
		editGrab(false)
		flowEditKey('X', show)
	}
	// 닫기 키: 패널이 떠 있고 게임이 앞에 있을 때만 단축키로 잡아서, 누른 키가 게임으로 넘어가지 않게 함
	want := inGame && mainP.visible
	if want && !closeOn {
		r, _, _ := pRegisterHotKey.Call(hwnd, 2, 0x4000, uintptr(cfg.CloseVK))
		closeOn = r != 0
		closeVK = cfg.CloseVK
	} else if closeOn && (!want || closeVK != cfg.CloseVK) {
		pUnregisterHotKey.Call(hwnd, 2)
		closeOn = false
	}
}

func gameInfo() string {
	if gameWnd == 0 {
		return "게임을 찾지 못함"
	}
	n := gameName
	if n == "" {
		n = "Path of Exile"
	}
	return n + " (PID " + itoa(int(gamePid)) + ")"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for ; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	return s
}
