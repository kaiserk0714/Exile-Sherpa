package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type limiter struct {
	mu    sync.Mutex
	name  string
	hits  []time.Time
	rules [][2]int
	until time.Time

	srvLimit []int
	srvSecs  []int
	srvUsed  []int
	srvAt    time.Time
}

var (
	limSearch = &limiter{name: "search", rules: [][2]int{{4, 11}, {13, 62}, {26, 305}}}
	limFetch  = &limiter{name: "fetch", rules: [][2]int{{10, 4}, {14, 12}, {45, 300}}}
	limExch   = &limiter{name: "exchange", rules: [][2]int{{4, 16}, {9, 95}, {26, 305}}}
)

func (l *limiter) count(now time.Time, secs int) (int, time.Time) {
	n := 0
	var oldest time.Time
	for _, h := range l.hits {
		if now.Sub(h) < time.Duration(secs)*time.Second {
			if n == 0 {
				oldest = h
			}
			n++
		}
	}
	return n, oldest
}

func (l *limiter) wait() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	var w time.Duration
	if l.until.After(now) {
		w = l.until.Sub(now) + 5*time.Second
	}
	for _, r := range l.rules {
		win := time.Duration(r[1]) * time.Second
		if n, oldest := l.count(now, r[1]); n >= r[0] {
			if d := win - now.Sub(oldest) + 200*time.Millisecond; d > w {
				w = d
			}
		}
	}

	for i := range l.srvLimit {
		margin := 1
		if l.srvLimit[i] >= 15 {
			margin = 3
		}
		win := time.Duration(l.srvSecs[i]) * time.Second
		age := now.Sub(l.srvAt)
		if age >= win {
			continue
		}
		mine, _ := l.count(l.srvAt, l.srvSecs[i])
		after := 0
		for _, h := range l.hits {
			if h.After(l.srvAt) {
				after++
			}
		}
		if l.srvUsed[i]+after >= l.srvLimit[i]-margin && l.srvUsed[i] > mine {
			if d := win - age + time.Second; d > w {
				w = d
			}
		}
	}
	return w
}

func (l *limiter) observe(h http.Header) {
	rule, state := h.Get("X-Rate-Limit-Ip"), h.Get("X-Rate-Limit-Ip-State")
	if rule == "" || state == "" {
		return
	}
	rs, ss := strings.Split(rule, ","), strings.Split(state, ",")
	if len(rs) != len(ss) {
		return
	}
	var lim, secs, used []int
	for i := range rs {
		a, b := strings.Split(rs[i], ":"), strings.Split(ss[i], ":")
		if len(a) < 2 || len(b) < 1 {
			return
		}
		x, _ := strconv.Atoi(a[0])
		y, _ := strconv.Atoi(a[1])
		z, _ := strconv.Atoi(b[0])
		lim, secs, used = append(lim, x), append(secs, y), append(used, z)
	}
	l.mu.Lock()
	l.srvLimit, l.srvSecs, l.srvUsed, l.srvAt = lim, secs, used, time.Now()
	l.mu.Unlock()
}

func (l *limiter) left() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	r := l.rules[len(l.rules)-1]
	now := time.Now()
	used, _ := l.count(now, r[1])

	for i := range l.srvSecs {
		d := l.srvSecs[i] - r[1]
		if d < -30 || d > 30 || now.Sub(l.srvAt) >= time.Duration(l.srvSecs[i])*time.Second {
			continue
		}
		after := 0
		for _, h := range l.hits {
			if h.After(l.srvAt) {
				after++
			}
		}
		if l.srvUsed[i]+after > used {
			used = l.srvUsed[i] + after
		}
	}
	if r[0]-used < 0 {
		return 0
	}
	return r[0] - used
}

func (l *limiter) hit() {
	l.mu.Lock()
	now := time.Now()
	keep := l.hits[:0]
	for _, h := range l.hits {
		if now.Sub(h) < 310*time.Second {
			keep = append(keep, h)
		}
	}
	l.hits = append(keep, now)
	l.mu.Unlock()
	saveLimits()
}

func (l *limiter) block(sec int) {
	l.mu.Lock()
	l.until = time.Now().Add(time.Duration(sec) * time.Second)
	l.mu.Unlock()
	saveLimits()
}

type limitFile struct {
	Hits  map[string][]int64 `json:"hits"`
	Until map[string]int64   `json:"until"`
}

func limitsPath() string { return filepath.Join(exeDir, "overlay-limits.json") }

func saveLimits() {
	f := limitFile{map[string][]int64{}, map[string]int64{}}
	for _, l := range []*limiter{limSearch, limFetch, limExch} {
		l.mu.Lock()
		for _, h := range l.hits {
			f.Hits[l.name] = append(f.Hits[l.name], h.UnixMilli())
		}
		f.Until[l.name] = l.until.UnixMilli()
		l.mu.Unlock()
	}
	b, _ := json.Marshal(f)
	os.WriteFile(limitsPath(), b, 0644)
}

func loadLimits() {
	b, err := os.ReadFile(limitsPath())
	if err != nil {
		return
	}
	var f limitFile
	if json.Unmarshal(b, &f) != nil {
		return
	}
	now := time.Now()
	for _, l := range []*limiter{limSearch, limFetch, limExch} {
		l.mu.Lock()
		l.hits = nil
		for _, ms := range f.Hits[l.name] {
			if t := time.UnixMilli(ms); now.Sub(t) < 310*time.Second && !t.After(now) {
				l.hits = append(l.hits, t)
			}
		}
		if u := time.UnixMilli(f.Until[l.name]); u.After(now) && u.Sub(now) < 2*time.Hour {
			l.until = u
		}
		l.mu.Unlock()
	}
}

type waitErr struct{ d time.Duration }

func (e *waitErr) Error() string { return "rate limit wait" }
