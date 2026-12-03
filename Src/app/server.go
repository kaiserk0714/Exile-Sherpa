package main

import (
	"path/filepath"
	"strings"
)

var host = "https://poe.kakaogames.com"

func setServer() {
	host = "https://poe.kakaogames.com"
	if cfg.Server == 1 {
		host = "https://www.pathofexile.com"
	}
}

func cacheFile(name string) string {
	if cfg.Server == 1 {
		name = strings.Replace(name, ".json", "-global.json", 1)
	}
	return filepath.Join(exeDir, name)
}

func serverName() string {
	if cfg.Server == 1 {
		return "글로벌 영어판 거래소 (pathofexile.com)"
	}
	return "카카오 한글판 거래소 (poe.kakaogames.com)"
}
