package main

import (
	"net/http"
	"sync"
	"time"
)

var (
	exeDir   = "."
	league   = ""
	leagues  []string
	logMu    sync.Mutex
	client   = &http.Client{Timeout: 20 * time.Second}
	statMap  = map[string]map[string]statEntry{}
	statLoc  = map[string]map[string]statEntry{}
	statPl   = map[string]map[string]statEntry{}
	statCh   = map[string]map[string]statEntry{}
	statsErr error
)
