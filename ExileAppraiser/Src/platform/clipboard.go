//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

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

func readClipboard() string {
	if r, _, _ := pOpenClipboard.Call(0); r == 0 {
		return ""
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(13)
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
