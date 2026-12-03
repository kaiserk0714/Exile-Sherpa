package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func dataDir() string {
	d := filepath.Join(exeDir, "cache")
	os.MkdirAll(d, 0755)
	return d
}

func cachePath() string {
	if cfg.Server == 1 {
		return filepath.Join(dataDir(), "cache-global.json")
	}
	return filepath.Join(dataDir(), "cache.json")
}

type cacheEntry struct {
	At   int64           `json:"at"`
	Data json.RawMessage `json:"data"`
}

var (
	cacheMu   sync.Mutex
	cacheMem  map[string]cacheEntry
	cacheFrom string
)

func cacheOpen() {
	p := cachePath()
	if cacheMem != nil && cacheFrom == p {
		return
	}
	cacheMem, cacheFrom = map[string]cacheEntry{}, p
	if b, err := os.ReadFile(p); err == nil {
		json.Unmarshal(b, &cacheMem)
	}
}

func cacheLoad(name string) (raw []byte, fresh bool) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	cacheOpen()
	e, ok := cacheMem[name]
	if !ok || len(e.Data) == 0 {
		return nil, false
	}
	return e.Data, time.Since(time.UnixMilli(e.At)) < 24*time.Hour
}

func cacheSave(name string, raw []byte) {
	if !json.Valid(raw) {
		return
	}
	cacheMu.Lock()
	defer cacheMu.Unlock()
	cacheOpen()
	cacheMem[name] = cacheEntry{time.Now().UnixMilli(), raw}
	if b, err := json.Marshal(cacheMem); err == nil {
		os.WriteFile(cacheFrom, b, 0644)
	}
}

func cachedGet(name, url string) ([]byte, error) {
	raw, fresh := cacheLoad(name)
	if fresh {
		return raw, nil
	}
	b, err := doReq("GET", url, nil, nil)
	if err != nil {
		if raw != nil {
			return raw, nil
		}
		return nil, err
	}
	cacheSave(name, b)
	return b, nil
}
