package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type config struct {
	HotMod      uint32 `json:"hotMod"`
	HotVK       uint32 `json:"hotVK"`
	CloseVK     uint32 `json:"closeVK"`
	Ratio       int    `json:"ratio"`
	FollowMouse bool   `json:"followMouse"`
	OnlineOnly  bool   `json:"onlineOnly"`
	Seller      int    `json:"seller"`
	Deep        bool   `json:"deep"`
	Server      int    `json:"server"`
	AutoTier    int    `json:"autoTier"`
	Account     string `json:"account"`
	Theme       int    `json:"theme"`
	Theme2      int    `json:"theme2"`
	HasPos      bool   `json:"hasPos"`
	PosX        int32  `json:"posX"`
	PosY        int32  `json:"posY"`

	League      string     `json:"league,omitempty"`
	UpdateTried string     `json:"updateTried,omitempty"`
	Limits      *limitFile `json:"limits,omitempty"`
}

var cfg = config{HotMod: 2, HotVK: 0x44, CloseVK: 0x20, Ratio: 80, AutoTier: 3}

func cfgPath() string { return filepath.Join(dataDir(), "settings.json") }

var cfgMu sync.Mutex

func migrateFiles() {
	old := func(n string) string { return filepath.Join(exeDir, n) }
	move := func(from, to string) {
		if _, err := os.Stat(from); err != nil {
			return
		}
		if _, err := os.Stat(to); err == nil || os.Rename(from, to) != nil {
			os.Remove(from)
		}
	}
	move(old("overlay-settings.json"), cfgPath())
	move(old("overlay-log.txt"), filepath.Join(dataDir(), "log.txt"))

	for _, n := range []string{"stats-cache.json", "items-cache.json", "static-cache.json", "stats-cache-global.json", "items-cache-global.json", "static-cache-global.json"} {
		os.Remove(old(n))
	}
}

func loadCfg() {
	migrateFiles()
	if b, err := os.ReadFile(cfgPath()); err == nil {
		c := cfg
		if json.Unmarshal(b, &c) == nil && c.HotVK != 0 && c.Ratio >= 50 && c.Ratio <= 100 {
			cfg = c
		}
	}

	changed := false
	lim := filepath.Join(exeDir, "overlay-limits.json")
	if b, err := os.ReadFile(lim); err == nil {
		var f limitFile
		if cfg.Limits == nil && json.Unmarshal(b, &f) == nil {
			cfg.Limits, changed = &f, true
		}
		os.Remove(lim)
	}
	if exe, err := os.Executable(); err == nil {
		if b, err := os.ReadFile(exe + ".update-tried"); err == nil {
			if cfg.UpdateTried == "" {
				cfg.UpdateTried, changed = strings.TrimSpace(string(b)), true
			}
			os.Remove(exe + ".update-tried")
		}
	}
	if changed {
		saveCfg()
	}
	loadLimits()
	setServer()
}

func saveCfg() {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	b, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(cfgPath(), b, 0644)
}

func ratio() float64 { return float64(cfg.Ratio) / 100 }

func keyName(vk uint32) string {
	switch {
	case vk >= 0x30 && vk <= 0x5A:
		return string(rune(vk))
	case vk >= 0x70 && vk <= 0x7B:
		return fmt.Sprintf("F%d", vk-0x6F)
	}
	if n, ok := map[uint32]string{0x20: "스페이스", 0x1B: "Esc", 0x09: "Tab", 0xC0: "`", 0x11: "Ctrl", 0x12: "Alt", 0x10: "Shift"}[vk]; ok {
		return n
	}
	return fmt.Sprintf("키 %d", vk)
}

func hotName() string {
	s := ""
	if cfg.HotMod&2 != 0 {
		s += "Ctrl+"
	}
	if cfg.HotMod&1 != 0 {
		s += "Alt+"
	}
	if cfg.HotMod&4 != 0 {
		s += "Shift+"
	}
	return s + keyName(cfg.HotVK)
}
