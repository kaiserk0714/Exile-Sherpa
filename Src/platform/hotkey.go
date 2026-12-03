//go:build windows

package main

func regHot() bool {
	r, _, _ := pRegisterHotKey.Call(hwnd, 1, uintptr(cfg.HotMod)|0x4000, uintptr(cfg.HotVK))
	return r != 0
}

func unregHot() { pUnregisterHotKey.Call(hwnd, 1) }

func spaceTapped() bool {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(cfg.CloseVK))
	return r&1 != 0
}
