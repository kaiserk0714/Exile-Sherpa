package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDataFolderAndMigration(t *testing.T) {
	oldDir, oldCfg := exeDir, cfg
	defer func() { exeDir, cfg = oldDir, oldCfg; cacheMem = nil }()
	exeDir = t.TempDir()
	cacheMem = nil
	w := func(n, body string) { os.WriteFile(filepath.Join(exeDir, n), []byte(body), 0644) }
	w("overlay-settings.json", `{"hotMod":2,"hotVK":70,"closeVK":32,"ratio":90,"autoTier":2,"theme2":6}`)
	w("overlay-log.txt", "old log\n")
	w("overlay-limits.json", `{"hits":{"search":[]},"until":{}}`)
	w("stats-cache.json", "{}")
	w("items-cache.json", "{}")
	w("static-cache.json", "{}")
	loadCfg()
	if cfg.HotVK != 70 || cfg.Ratio != 90 || cfg.Theme2 != 6 {
		t.Fatalf("예전 설정을 못 읽음: %+v", cfg)
	}
	left, _ := os.ReadDir(exeDir)
	if len(left) != 1 || left[0].Name() != "cache" || !left[0].IsDir() {
		var names []string
		for _, e := range left {
			names = append(names, e.Name())
		}
		t.Fatalf("exe 옆에 cache 폴더만 남아야 함: %v", names)
	}
	for _, n := range []string{"settings.json", "log.txt"} {
		if _, err := os.Stat(filepath.Join(exeDir, "cache", n)); err != nil {
			t.Errorf("cache/%s 없음", n)
		}
	}

	cacheSave("stats", []byte(`{"a":1}`))
	cacheSave("items", []byte(`{"b":2}`))
	cacheMem = nil
	if raw, fresh := cacheLoad("items"); string(raw) != `{"b":2}` || !fresh {
		t.Errorf("cache 읽기 실패: %s %v", raw, fresh)
	}
	in, _ := os.ReadDir(filepath.Join(exeDir, "cache"))
	if len(in) != 3 {
		t.Errorf("cache 폴더 안 파일 수 %d (settings.json, log.txt, cache.json 이어야 함)", len(in))
	}
}
