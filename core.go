package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	ua      = "poe-price-overlay/0.1 (personal use)"
	version = "0.66"
)

// 거래소 주소: 설정의 서버에 따라 바뀜 (0 카카오 한글판, 1 글로벌 영어판)
var host = "https://poe.kakaogames.com"

func setServer() {
	host = "https://poe.kakaogames.com"
	if cfg.Server == 1 {
		host = "https://www.pathofexile.com"
	}
}

// 받아 둔 자료 파일: 서버마다 따로 둠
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

// 화면에 그릴 한 줄
type Line struct {
	Text   string
	Color  uint32 // 0x00BBGGRR
	Right  string // 오른쪽 정렬 글자
	RColor uint32
	Table  bool // 표 줄: Text는 왼쪽 이름 칸, Cells는 그 옆 칸들
	Cells  []Cell
	NoRule bool   // 줄바꿈으로 이어지는 줄: 아래 가로선을 그리지 않음
	Segs   []Cell // 색이 다른 글자 조각을 이어서 그림 (색상 안내 줄)
	Bold   bool
	Title  bool
	Sep    bool // 위에 구분선
	Click  int  // 0이면 못 누름, 아니면 묶음 번호+1
	Boxes  []string // 오른쪽 끝의 숫자 칸 두 개 (최소, 최대). 비어 있으면 칸 없음
	BoxSel int      // 입력 중인 칸: 1 최소, 2 최대, 0 없음
}

// 표의 한 칸: 글자와 그 뒤에 붙는 작은 꼬리표(등급 등)
type Cell struct {
	Text   string
	Tag    string
	Color  uint32
	TColor uint32
	Click  int // 0이 아니면 이 칸을 누를 수 있음 (묶음 번호)
}

func L(t string, c uint32) Line { return Line{Text: t, Color: c} }

const (
	cTitle = 0x0066CCFF
	cText  = 0x00E6E6E6
	cDim   = 0x00909090
	cGood  = 0x0080E080
	cWarn  = 0x006060FF
	cHead  = 0x00FFD080
	cStar  = 0x0040A5FF
	cPlus  = 0x0090B8D8
	cCraft = 0x00FFB4B4
	cFract = 0x0062C8E0
	cImpl  = 0x00B0B0B0
)

var (
	exeDir   = "."
	league   = ""
	logMu    sync.Mutex
	client   = &http.Client{Timeout: 20 * time.Second}
	statMap  = map[string]map[string]statEntry{} // group -> 정규화 글자 -> 항목
	statLoc  = map[string]map[string]statEntry{} // "(특정)" 붙은 것
	statsErr error
)

type statEntry struct {
	ID      string
	HasHash bool
}

func logf(f string, a ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	fp, err := os.OpenFile(filepath.Join(exeDir, "overlay-log.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer fp.Close()
	if st, _ := fp.Stat(); st != nil && st.Size() > 2<<20 {
		fp.Truncate(0)
	}
	fmt.Fprintf(fp, time.Now().Format("01-02 15:04:05 ")+f+"\r\n", a...)
}

// ---------- 설정 ----------

type config struct {
	HotMod      uint32 `json:"hotMod"`      // 1 Alt, 2 Ctrl, 4 Shift
	HotVK       uint32 `json:"hotVK"`       // 검색 키
	CloseVK     uint32 `json:"closeVK"`     // 닫기 키
	Ratio       int    `json:"ratio"`       // 수치 여유 (%)
	FollowMouse bool   `json:"followMouse"` // true면 항상 마우스 옆
	OnlineOnly  bool   `json:"onlineOnly"`  // (예전 설정, 이제 쓰지 않음)
	Seller      int    `json:"seller"`      // 0 즉시 구입 가능한 매물만, 1 전체, 2 접속 중인 판매자만
	Deep        bool   `json:"deep"`        // true면 세 단계를 항상 다 검색 (요청을 더 씀)
	Server      int    `json:"server"`      // 0 카카오 한글판, 1 글로벌 영어판
	AutoTier    int    `json:"autoTier"`    // 단축키를 누르면 이 등급 이하 옵션만 자동으로 체크 (99 = 전부)
	Account     string `json:"account"`     // 내 계정 이름: 이 계정의 매물은 결과에서 뺌
	Theme       int    `json:"theme"`       // 0 어두운, 1 밝은, 2 화사한, 3 게임 UI 풍, 4 시원한
	HasPos      bool   `json:"hasPos"`      // 끌어 둔 자리가 있는지
	PosX        int32  `json:"posX"`
	PosY        int32  `json:"posY"`
}

var cfg = config{HotMod: 2, HotVK: 0x44, CloseVK: 0x20, Ratio: 80, AutoTier: 3}

func cfgPath() string { return filepath.Join(exeDir, "overlay-settings.json") }

func loadCfg() {
	loadLimits()
	b, err := os.ReadFile(cfgPath())
	if err != nil {
		return
	}
	c := cfg
	if json.Unmarshal(b, &c) == nil && c.HotVK != 0 && c.Ratio >= 50 && c.Ratio <= 100 {
		cfg = c
	}
	setServer()
}

func saveCfg() {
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

// ---------- 요청 제한 ----------

type limiter struct {
	mu    sync.Mutex
	name  string
	hits  []time.Time
	rules [][2]int // {횟수, 초}: 서버 제한보다 여유를 두고 씀
	until time.Time
	// 거래소가 응답에 적어 보내는 실제 사용량 (같은 IP의 브라우저 사용분까지 포함된 값)
	srvLimit []int
	srvSecs  []int
	srvUsed  []int
	srvAt    time.Time
}

// 서버 제한: 검색 5/10초, 15/60초, 30/300초(넘기면 30분 차단). 여유를 두고 4, 13, 26번까지만 씀
var (
	limSearch = &limiter{name: "search", rules: [][2]int{{4, 11}, {13, 62}, {26, 305}}}
	limFetch  = &limiter{name: "fetch", rules: [][2]int{{10, 4}, {14, 12}, {45, 300}}}
	limExch   = &limiter{name: "exchange", rules: [][2]int{{4, 16}, {9, 95}, {26, 305}}} // 대량 거래 검색: 5/15초, 10/90초, 30/300초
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

// 다음 요청까지 기다려야 하는 시간
func (l *limiter) wait() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	var w time.Duration
	if l.until.After(now) {
		w = l.until.Sub(now) + 5*time.Second // 차단이 풀리는 순간에 바로 보내지 않음
	}
	for _, r := range l.rules {
		win := time.Duration(r[1]) * time.Second
		if n, oldest := l.count(now, r[1]); n >= r[0] {
			if d := win - now.Sub(oldest) + 200*time.Millisecond; d > w {
				w = d
			}
		}
	}
	// 거래소가 알려 준 사용량이 한도에 가까우면(브라우저 등 다른 사용분 포함) 그 창이 지날 때까지 쉼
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
		mine, _ := l.count(l.srvAt, l.srvSecs[i]) // 그 응답 시점 기준으로 내가 보낸 수
		after := 0                                // 그 응답 뒤에 내가 더 보낸 수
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

// 응답 머리글의 사용량을 읽어 둠: "5:10:60,15:60:300,…" / "2:10:0,7:60:0,…"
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

// 5분 창에서 앞으로 더 보낼 수 있는 횟수 (거래소가 알려 준 사용량까지 반영)
func (l *limiter) left() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	r := l.rules[len(l.rules)-1]
	now := time.Now()
	used, _ := l.count(now, r[1])
	if n := len(l.srvUsed); n > 0 && now.Sub(l.srvAt) < time.Duration(l.srvSecs[n-1])*time.Second {
		after := 0
		for _, h := range l.hits {
			if h.After(l.srvAt) {
				after++
			}
		}
		if l.srvUsed[n-1]+after > used {
			used = l.srvUsed[n-1] + after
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

// 프로그램을 껐다 켜도 세던 횟수와 차단 시각을 잊지 않도록 파일에 적어 둠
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

// 오래 기다려야 할 때는 붙잡고 있지 않고 얼마나 남았는지 알려 줌
type waitErr struct{ d time.Duration }

func (e *waitErr) Error() string { return "rate limit wait" }

var secRe = regexp.MustCompile(`(\d+)\s*(?:초|\\ucd08|seconds)`)

// ---------- 통신 ----------

type httpErr struct {
	Status int
	Body   string
}

func (e *httpErr) Error() string { return fmt.Sprintf("HTTP %d", e.Status) }

func doReq(method, u string, body []byte, lim *limiter) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, u, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if lim != nil {
		lim.hit()
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if lim != nil {
		lim.observe(res.Header)
	}
	if res.StatusCode == 429 && lim != nil {
		sec, _ := strconv.Atoi(res.Header.Get("Retry-After"))
		if m := secRe.FindStringSubmatch(string(b)); sec <= 0 && m != nil {
			sec, _ = strconv.Atoi(m[1]) // "1800초 후에 다시 시도하십시오"
		}
		if sec <= 0 {
			sec = 60
		}
		lim.block(sec)
	}
	if res.StatusCode != 200 {
		s := string(b)
		if len(s) > 300 {
			s = s[:300]
		}
		logf("%s %s -> %d %s", method, u, res.StatusCode, s)
		return nil, &httpErr{res.StatusCode, s}
	}
	return b, nil
}

// ---------- 옵션 사전 ----------

var numRe = regexp.MustCompile(`[+\-]?\d+(?:\.\d+)?`)

func norm(s string) string {
	s = numRe.ReplaceAllString(strings.TrimSpace(s), "#")
	s = strings.ReplaceAll(s, "+#", "#")
	s = strings.ReplaceAll(s, "-#", "#")
	return s
}

func loadStats() error {
	cache := cacheFile("stats-cache.json")
	var raw []byte
	if st, err := os.Stat(cache); err == nil && time.Since(st.ModTime()) < 24*time.Hour {
		raw, _ = os.ReadFile(cache)
	}
	if raw == nil {
		b, err := doReq("GET", host+"/api/trade/data/stats", nil, nil)
		if err != nil {
			if old, e2 := os.ReadFile(cache); e2 == nil {
				raw = old
			} else {
				return err
			}
		} else {
			raw = b
			os.WriteFile(cache, b, 0644)
		}
	}
	return parseStats(raw)
}

func parseStats(raw []byte) error {
	var d struct {
		Result []struct {
			ID      string `json:"id"`
			Entries []struct {
				ID   string `json:"id"`
				Text string `json:"text"`
			} `json:"entries"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return err
	}
	for _, g := range d.Result {
		m, ml := map[string]statEntry{}, map[string]statEntry{}
		for _, e := range g.Entries {
			if strings.Contains(e.Text, "\n") {
				continue
			}
			t := e.Text
			dst := m
			if strings.HasSuffix(t, "(특정)") { // 카카오는 띄어쓰기 없이 "증가(특정)"으로 적음
				t = strings.TrimSpace(strings.TrimSuffix(t, "(특정)"))
				dst = ml
			} else if strings.HasSuffix(t, "(Local)") {
				t = strings.TrimSpace(strings.TrimSuffix(t, "(Local)"))
				dst = ml
			}
			k := norm(t)
			if _, ok := dst[k]; !ok {
				dst[k] = statEntry{e.ID, strings.Contains(e.Text, "#")}
			}
		}
		statMap[g.ID], statLoc[g.ID] = m, ml
	}
	if len(statMap["explicit"]) == 0 {
		return fmt.Errorf("옵션 목록이 비어 있음")
	}
	return nil
}

// 거래소가 아는 베이스 이름 목록 (마법 아이템 이름이나 "결합된 …"에서 진짜 베이스를 찾는 데 씀)
var baseNames = map[string]bool{}

// 보이는 이름 → (거래소 종류 이름, 구분값). 변형 젬 등
var altItems = map[string][2]string{}

func loadItems() {
	cache := cacheFile("items-cache.json")
	var raw []byte
	if st, err := os.Stat(cache); err == nil && time.Since(st.ModTime()) < 24*time.Hour {
		raw, _ = os.ReadFile(cache)
	}
	if raw == nil {
		b, err := doReq("GET", host+"/api/trade/data/items", nil, nil)
		if err != nil {
			raw, _ = os.ReadFile(cache)
		} else {
			raw = b
			os.WriteFile(cache, b, 0644)
		}
	}
	var d struct {
		Result []struct {
			Entries []struct {
				Type string `json:"type"`
				Text string `json:"text"`
				Name string `json:"name"`
				Disc string `json:"disc"`
			} `json:"entries"`
		} `json:"result"`
	}
	if raw == nil || json.Unmarshal(raw, &d) != nil {
		return
	}
	m := map[string]bool{}
	alt := map[string][2]string{}
	for _, g := range d.Result {
		for _, e := range g.Entries {
			if e.Type != "" {
				m[e.Type] = true
			}
			// 변형 젬처럼 보이는 이름과 거래소 종류 이름이 다른 것: 보이는 이름 → (종류, 구분값)
			if e.Text != "" && e.Disc != "" && e.Name == "" {
				alt[e.Text] = [2]string{e.Type, e.Disc}
			}
		}
	}
	baseNames = m
	altItems = alt
	logf("base names %d", len(m))
}

// 이름 줄에서 거래소가 아는 베이스 이름을 찾음 (가장 긴 것). 못 찾으면 ""
func resolveBase(s string) string {
	if baseNames[s] {
		return s
	}
	best := ""
	for b := range baseNames {
		if len(b) > len(best) && strings.Contains(s, b) {
			best = b
		}
	}
	return best
}

func loadLeague() error {
	b, err := doReq("GET", host+"/api/trade/data/leagues", nil, nil)
	if err != nil {
		return err
	}
	var d struct {
		Result []struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(b, &d); err != nil || len(d.Result) == 0 {
		return fmt.Errorf("리그 목록을 읽지 못함")
	}
	league = d.Result[0].ID
	return nil
}

// ---------- 아이템 글자 읽기 ----------

type Filter struct {
	ID    string
	Label string
	Min   float64
	HasV  bool
	Key   string // 매물과 맞춰 볼 때 쓰는 이름 (묶음 구분 없는 옵션 번호)
	V     float64
	Short string // 비교표에 쓰는 짧은 이름
}

func keyOf(id string) string {
	if strings.HasPrefix(id, "pseudo.") {
		return id
	}
	return id[strings.LastIndex(id, ".")+1:]
}

// 아이템에 붙은 옵션 한 줄 (내 아이템과 매물 공통)
type Mod struct {
	Text string  // 아이템에 적힌 그대로
	NKey string  // 숫자를 #로 바꾼 글자 (같은 옵션인지 맞춰 볼 때 씀)
	Pos  string  // 고정 / 접두 / 접미 / "" (모름)
	Tag  string  // T1, 제작, 분열 …
	Kind string  // implicit, explicit, crafted, fractured
	V    float64 // 수치 (범위면 평균)
	HasV bool
	Keys []string // 이 줄이 들어가는 검색 옵션 이름들
	Grp  string   // 같은 옵션(접두·접미 하나)에 속한 줄끼리 같은 값
}

type Item struct {
	Class, Rarity, Name, Base string
	Ilvl                      int
	Unidentified              bool
	NoType                    bool           // 베이스 이름 없이 이름만으로 검색
	MinIlvl                   int            // 0보다 크면 이 아이템 레벨 이상만 검색 (시신)
	Full                      string         // 게임에 보이는 이름 그대로 (베이스 이름으로 바꾸기 전)
	Disc                      string         // 거래소 종류 구분값 (변형 젬 alt_x, 지도 map 등)
	Simple                    bool           // 옵션 없이 이름과 기본 조건만으로 검색
	MiscF, MapF               map[string]any // 이름 검색에 붙일 기타 조건 / 지도 조건
	FMax                      map[string]float64 // 검색 옵션(Key)별 최대 수치 (사용자가 적었을 때만)
	FTier                     map[string]int    // 검색 옵션(Key)별 등급: 합계는 들어간 옵션 중 가장 좋은 등급, 모르면 0
	FKind                     map[string]string // 검색 옵션(Key)별 종류 (explicit, implicit, crafted, fractured)
	AnyAge                    bool           // true면 등록한 지 하루 넘은 매물도 검색 (안 팔린 매물 확인용)
	Corrupted                 bool
	Synth, BaseKnown          bool
	Filters                   []Filter
	Skipped                   []string
	Crafted                   []string
	Mods                      []Mod
	Props                     [][2]string // 기본 수치 (이름, 값)
	Influence                 string
	Life, Ele, Chaos          float64
}

const (
	pkLife  = "pseudo.pseudo_total_life"
	pkEle   = "pseudo.pseudo_total_elemental_resistance"
	pkChaos = "pseudo.pseudo_total_chaos_resistance"
)

var markupRe = regexp.MustCompile(`\[([^\]|]*\|)?([^\]]*)\]`)

var hybChaos = regexp.MustCompile(`^(화염|냉기|번개) 및 카오스 저항(력)? #%$|^#% to (Fire|Cold|Lightning) and Chaos Resistances$`)

// 합계로 묶는 옵션이면 어느 합계에 몇 배로 들어가는지 돌려줌
func pseudoOf(key string) map[string]float64 {
	switch {
	case key == "생명력 최대치 #" || key == "# to maximum Life":
		return map[string]float64{pkLife: 1}
	case allRes.MatchString(key):
		return map[string]float64{pkEle: 3}
	case hybChaos.MatchString(key):
		return map[string]float64{pkEle: 1, pkChaos: 1}
	case resRe.MatchString(key):
		if strings.Contains(key, " 및 ") || strings.Contains(key, " and ") {
			return map[string]float64{pkEle: 2}
		}
		return map[string]float64{pkEle: 1}
	case chaosRe.MatchString(key):
		return map[string]float64{pkChaos: 1}
	}
	return nil
}

var influenceKo = map[string]string{"shaper": "쉐이퍼", "elder": "엘더", "crusader": "십자군", "redeemer": "대속자", "hunter": "사냥꾼", "warlord": "전쟁군주"}

var (
	markRe  = regexp.MustCompile(`\s*\((implicit|crafted|fractured|enchant|scourge|crucible|고정|제작|제작된|분열|분열된|인챈트)\)\s*$`)
	resRe   = regexp.MustCompile(`^(화염|냉기|번개)( 및 (화염|냉기|번개))? 저항(력)? #%$|^#% to (Fire|Cold|Lightning)( and (Fire|Cold|Lightning))? Resistances?$`)
	allRes  = regexp.MustCompile(`^모든 원소 저항(력)? #%$|^#% to all Elemental Resistances$`)
	rangeRe = regexp.MustCompile(`\(-?\d+(?:\.\d+)?-{1,2}\d+(?:\.\d+)?\)`)
	tailRe  = regexp.MustCompile(`\s+—\s.*$`)
	tierRe  = regexp.MustCompile(`\((?:등급|단계): (\d+)\)`)
	chaosRe = regexp.MustCompile(`^카오스 저항(력)? #%$|^#% to Chaos Resistance$`)
)

var catTable = [][2]string{
	{"장화", "armour.boots"}, {"장갑", "armour.gloves"}, {"투구", "armour.helmet"}, {"갑옷", "armour.chest"},
	{"방패", "armour.shield"}, {"화살통", "armour.quiver"}, {"반지", "accessory.ring"}, {"목걸이", "accessory.amulet"},
	{"허리띠", "accessory.belt"}, {"플라스크", "flask"}, {"심연 주얼", "jewel.abyss"}, {"스킬 군 주얼", "jewel.cluster"}, {"주얼", "jewel"},
	{"활", "weapon.bow"}, {"클로", "weapon.claw"}, {"룬 단검", "weapon.runedagger"}, {"단검", "weapon.dagger"},
	{"셉터", "weapon.sceptre"}, {"전쟁지팡이", "weapon.warstaff"}, {"지팡이", "weapon.staff"}, {"마법봉", "weapon.wand"},
	{"한손 도끼", "weapon.oneaxe"}, {"양손 도끼", "weapon.twoaxe"}, {"한손 철퇴", "weapon.onemace"}, {"양손 철퇴", "weapon.twomace"},
	{"양손 검", "weapon.twosword"}, {"양손검", "weapon.twosword"}, {"검", "weapon.onesword"},
}

func category(class string) string {
	for _, c := range catTable {
		if strings.Contains(class, c[0]) {
			return c[1]
		}
	}
	return ""
}

func kindOf(mark string) string {
	switch mark {
	case "implicit", "고정":
		return "implicit"
	case "crafted", "제작", "제작된":
		return "crafted"
	case "fractured", "분열", "분열된":
		return "fractured"
	case "enchant", "인챈트":
		return "enchant"
	case "scourge":
		return "scourge"
	case "crucible":
		return "crucible"
	}
	return "explicit"
}

func lookup(kind, key string, local bool) (statEntry, bool) {
	groups := []string{kind}
	if kind != "explicit" && kind != "enchant" {
		groups = append(groups, "explicit")
	}
	for _, g := range groups {
		if local {
			if e, ok := statLoc[g][key]; ok {
				return e, true
			}
		}
		if e, ok := statMap[g][key]; ok {
			return e, true
		}
		if e, ok := statLoc[g][key]; ok {
			return e, true
		}
	}
	return statEntry{}, false
}

func lineValue(s string) (float64, bool) {
	ns := numRe.FindAllString(s, -1)
	if len(ns) == 0 {
		return 0, false
	}
	sum := 0.0
	for i, n := range ns {
		if i > 0 { // "2~42"의 뒤쪽 숫자에 붙은 부호는 무시
			n = strings.TrimLeft(n, "+-")
		}
		v, _ := strconv.ParseFloat(n, 64)
		sum += v
	}
	return sum / float64(len(ns)), true
}

func parseItem(text string) *Item {
	text = strings.ReplaceAll(text, "\r", "")
	text = strings.NewReplacer("\u200b", "", "\u200c", "", "\u200d", "", "\ufeff", "").Replace(text) // 게임 글자에 섞인 보이지 않는 문자
	if isEnglish(text) {
		text = enToKo(text)
	}
	if !strings.Contains(text, "아이템 희귀도:") && !strings.Contains(text, "아이템 종류:") {
		return nil
	}
	var secs [][]string
	cur := []string{}
	for _, ln := range strings.Split(text, "\n") {
		ln = strings.TrimSpace(ln)
		if strings.HasPrefix(ln, "--------") {
			secs = append(secs, cur)
			cur = []string{}
			continue
		}
		if ln != "" {
			cur = append(cur, ln)
		}
	}
	secs = append(secs, cur)
	it := &Item{}
	advanced := strings.Contains(text, "\n{ ") // 고급 설명 형식: 옵션마다 머리줄이 있음
	var names []string
	for _, ln := range secs[0] {
		switch {
		case strings.HasPrefix(ln, "아이템 종류:"):
			it.Class = strings.TrimSpace(strings.TrimPrefix(ln, "아이템 종류:"))
		case strings.HasPrefix(ln, "아이템 희귀도:"):
			it.Rarity = strings.TrimSpace(strings.TrimPrefix(ln, "아이템 희귀도:"))
		default:
			names = append(names, ln)
		}
	}
	if len(names) >= 2 {
		it.Name, it.Base = names[0], names[1]
	} else if len(names) == 1 {
		it.Base = names[0]
	}
	it.Full = it.Base
	it.Synth = strings.Contains(it.Base, "결합된 ") || strings.Contains(it.Base, "Synthesised ")
	if b := resolveBase(it.Base); b != "" {
		it.Base, it.BaseKnown = b, true
	}
	cat := category(it.Class)
	local := strings.HasPrefix(cat, "weapon") || strings.HasPrefix(cat, "armour")

	type mod struct {
		line, kind, tag string
		sec             int
		marked          bool
		pos, tier, grp  string
	}
	var mods []mod
	anyImplicitMark := false
	grpN := 0
	for si := 1; si < len(secs); si++ {
		hKind, hTag := "", ""
		hPos, hTier, hGrp := "", "", ""
		isReq := len(secs[si]) > 0 && strings.HasPrefix(secs[si][0], "요구사항")
		for _, ln := range secs[si] {
			if strings.HasPrefix(ln, "{") { // 고급 설명 머리줄: { 접두어 속성 부여 "이름" (등급: 1) — … }
				anyImplicitMark = true
				hKind, hTag = "explicit", ""
				hPos, hTier = "", ""
				grpN++
				hGrp = fmt.Sprintf("h%d", grpN)
				switch {
				case strings.Contains(ln, "고정"):
					hKind, hTag = "implicit", "고정"
				case strings.Contains(ln, "제작"):
					hKind = "crafted"
				case strings.Contains(ln, "분열"):
					hKind = "fractured"
				case strings.Contains(ln, "인챈트"):
					hKind = "enchant"
				}
				if hKind != "implicit" {
					if strings.Contains(ln, "접두어") {
						hTag = "접두"
					} else if strings.Contains(ln, "접미어") {
						hTag = "접미"
					}
					if hKind == "crafted" {
						hTag += " 제작"
					} else if hKind == "fractured" {
						hTag += " 분열"
					} else if m := tierRe.FindStringSubmatch(ln); m != nil {
						hTag += " T" + m[1]
					}
				}
				f := strings.Fields(hTag)
				if len(f) > 0 {
					hPos = f[0]
				}
				if len(f) > 1 {
					hTier = f[1]
				}
				continue
			}
			ln = strings.TrimSpace(tailRe.ReplaceAllString(rangeRe.ReplaceAllString(ln, ""), ""))
			if ln == "" || strings.HasPrefix(ln, "(") { // 괄호 줄은 게임의 도움말
				continue
			}
			if strings.HasPrefix(ln, "아이템 레벨:") {
				it.Ilvl, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(ln, "아이템 레벨:")))
				continue
			}
			if ln == "미확인" {
				it.Unidentified = true
				continue
			}
			if strings.Contains(ln, ":") && !numRe.MatchString(strings.SplitN(ln, ":", 2)[0]) {
				// "방어도: 233" 같은 기본 수치
				kv := strings.SplitN(ln, ":", 2)
				val := strings.TrimSpace(markRe.ReplaceAllString(strings.ReplaceAll(kv[1], "(augmented)", ""), ""))
				if !isReq && val != "" && kv[0] != "홈" && kv[0] != "소켓" {
					it.Props = append(it.Props, [2]string{kv[0], val})
				}
				continue
			}
			if strings.HasSuffix(ln, " 아이템") || strings.HasPrefix(ln, "타락") || ln == "분열" || ln == "동일화" {
				// "쉐이퍼 아이템" 같은 표시 줄
				if strings.HasPrefix(ln, "타락") {
					it.Corrupted = true
				}
				nm := strings.TrimSuffix(ln, " 아이템")
				for _, ko := range influenceKo {
					if nm == ko {
						if it.Influence != "" {
							it.Influence += "·"
						}
						it.Influence += ko
					}
				}
				continue
			}
			kind, marked := "explicit", false
			if m := markRe.FindStringSubmatch(ln); m != nil {
				kind, marked = kindOf(m[1]), true
				ln = markRe.ReplaceAllString(ln, "")
				if kind == "implicit" {
					anyImplicitMark = true
				}
			}
			if hKind != "" {
				kind, marked = hKind, true
			} else if advanced {
				// 머리줄 없는 줄은 옵션이 아님 (배경 설명, 사용법 안내 등)
				continue
			}
			if !advanced && (strings.HasSuffix(ln, ".") || strings.HasSuffix(ln, "\"")) {
				continue // 문장으로 끝나는 줄은 안내문이나 배경 설명
			}
			mods = append(mods, mod{ln, kind, strings.TrimSpace(hTag), si, marked, hPos, hTier, hGrp})
		}
	}
	if it.Class == "시신" {
		// 시신의 능력 줄은 전부 고정 옵션으로 취급 (거래소 매물도 고정 옵션으로 옴)
		for i := range mods {
			mods[i].kind, mods[i].marked = "implicit", true
		}
		anyImplicitMark = true
	} else if !advanced && len(statMap) > 0 {
		// 머리줄이 없는 아이템(젬, 조각, 화폐 등): 거래소 옵션 목록에 있는 줄만 옵션으로 봄
		kept := mods[:0]
		for _, m := range mods {
			ok := m.marked
			for _, g := range []string{"explicit", "implicit", "enchant", "crafted", "fractured"} {
				if ok {
					break
				}
				_, ok = lookup(g, norm(m.line), local)
			}
			if ok {
				kept = append(kept, m)
			}
		}
		mods = kept
	}
	// 표시가 없는 글자(거래소 형식)면 옵션 묶음이 둘 이상일 때 첫 묶음을 고정 옵션으로 봄
	if !anyImplicitMark {
		first, multi := -1, false
		for _, m := range mods {
			if _, ok := lookup("explicit", norm(m.line), local); !ok {
				if _, ok2 := lookup("implicit", norm(m.line), local); !ok2 {
					continue
				}
			}
			if first == -1 {
				first = m.sec
			} else if m.sec != first {
				multi = true
			}
		}
		if multi {
			for i := range mods {
				if mods[i].sec == first && !mods[i].marked {
					mods[i].kind = "implicit"
				}
			}
		}
	}

	it.FTier, it.FKind = map[string]int{}, map[string]string{}
	noteTier := func(key, kind, tier string) {
		t := 0
		if strings.HasPrefix(tier, "T") {
			t, _ = strconv.Atoi(tier[1:])
		}
		if old, ok := it.FTier[key]; !ok || (t > 0 && (old == 0 || t < old)) {
			it.FTier[key] = t
		}
		if old := it.FKind[key]; old == "" || kind == "fractured" || (old != "fractured" && kind == "explicit") {
			it.FKind[key] = kind
		}
	}
	var life, ele, chaos float64    // 검색에 쓰는 합계 (제작 옵션 제외)
	var tLife, tEle, tChaos float64 // 표에 보여 주는 전체 합계 (제작 옵션 포함)
	for _, m := range mods {
		if m.kind == "enchant" || m.kind == "scourge" || m.kind == "crucible" {
			continue
		}
		key := norm(m.line)
		v, hasV := lineValue(m.line)
		mm := Mod{Text: m.line, NKey: key, Pos: m.pos, Tag: m.tier, Kind: m.kind, V: v, HasV: hasV, Grp: m.grp}
		if m.kind == "implicit" {
			mm.Pos = "고정"
		}
		if hybChaos.MatchString(key) {
			// "화염 및 카오스 저항" 같은 줄: 표의 합계에는 넣되, 검색은 그 옵션 자체로 함
			tEle += v
			tChaos += v
		} else if ps := pseudoOf(key); ps != nil {
			// 제작 옵션은 다른 아이템에도 새로 붙일 수 있으므로 검색 조건에는 넣지 않음
			crafted := false // 제작 옵션도 아이템의 옵션으로 똑같이 취급
			for id, mult := range ps {
				switch id {
				case pkLife:
					tLife += v * mult
					if !crafted {
						life += v * mult
					}
				case pkEle:
					tEle += v * mult
					if !crafted {
						ele += v * mult
					}
				case pkChaos:
					tChaos += v * mult
					if !crafted {
						chaos += v * mult
					}
				}
			}
			for _, id := range []string{pkLife, pkEle, pkChaos} {
				if _, ok := ps[id]; ok && !crafted {
					mm.Keys = append(mm.Keys, id)
					noteTier(id, m.kind, m.tier)
				}
			}
			if crafted {
				it.Crafted = append(it.Crafted, m.line)
			}
			it.Mods = append(it.Mods, mm)
			continue
		}
		e, ok := lookup(m.kind, key, local)
		if !ok {
			it.Skipped = append(it.Skipped, m.line)
			it.Mods = append(it.Mods, mm)
			continue
		}
		mm.Keys = []string{keyOf(e.ID)}
		noteTier(keyOf(e.ID), m.kind, m.tier)
		it.Mods = append(it.Mods, mm)
		f := Filter{ID: e.ID, Label: m.line, Key: keyOf(e.ID), Short: key}
		if m.tag != "" {
			f.Label = "[" + m.tag + "] " + m.line
		}
		if e.HasHash && hasV && v > 0 {
			f.Min, f.HasV, f.V = math.Floor(v*ratio()), true, v
		}
		dup := false
		for i, x := range it.Filters {
			if x.ID == f.ID {
				dup = true
				if x.HasV && f.HasV {
					it.Filters[i].Min += f.Min
					it.Filters[i].V += f.V
					it.Filters[i].Label += " + " + m.line
				}
			}
		}
		if !dup {
			it.Filters = append(it.Filters, f)
		}
	}
	var ps []Filter
	if life > 0 {
		m := math.Floor(life * ratio())
		ps = append(ps, Filter{"pseudo.pseudo_total_life", fmt.Sprintf("생명력 합계 %g (검색 %g 이상)", life, m), m, true, "pseudo.pseudo_total_life", life, "생명력 합계"})
	}
	if ele > 0 {
		m := math.Floor(ele * ratio())
		ps = append(ps, Filter{"pseudo.pseudo_total_elemental_resistance", fmt.Sprintf("원소 저항 합계 %g%% (검색 %g%% 이상)", ele, m), m, true, "pseudo.pseudo_total_elemental_resistance", ele, "원소 저항 합계 %"})
	}
	if chaos > 0 {
		m := math.Floor(chaos * ratio())
		ps = append(ps, Filter{"pseudo.pseudo_total_chaos_resistance", fmt.Sprintf("카오스 저항 합계 %g%% (검색 %g%% 이상)", chaos, m), m, true, "pseudo.pseudo_total_chaos_resistance", chaos, "카오스 저항 합계 %"})
	}
	it.Filters = append(ps, it.Filters...)
	it.Life, it.Ele, it.Chaos = tLife, tEle, tChaos
	return it
}

// ---------- 검색 ----------

var divRate = 145.0 // 1 디바인 = ? 카오스 (시작할 때 poe.ninja에서 새로 받음)
var divFresh = false

func loadDivine() {
	b, err := doReq("GET", "https://poe.ninja/poe1/api/economy/exchange/current/overview?league="+url.QueryEscape(league)+"&type=Currency", nil, nil)
	if err != nil {
		logf("ninja: %v", err)
		return
	}
	var d struct {
		Lines []struct {
			ID string  `json:"id"`
			V  float64 `json:"primaryValue"`
		} `json:"lines"`
	}
	if json.Unmarshal(b, &d) != nil {
		return
	}
	nc := map[string]float64{}
	for _, l := range d.Lines {
		if l.ID == "divine" && l.V > 20 && l.V < 2000 {
			divRate, divFresh = l.V, true
		}
		if l.V > 0 {
			nc[l.ID] = l.V
		}
	}
	ninjaMu.Lock()
	for k, v := range ninjaCur {
		if _, ok := nc[k]; !ok {
			nc[k] = v // 화폐 말고 다른 종류의 시세는 그대로 둠
		}
	}
	ninjaCur = nc
	ninjaMu.Unlock()
	logf("divine rate %v fresh=%v", divRate, divFresh)
}

func toChaos(amount float64, cur string) (float64, bool) {
	switch cur {
	case "chaos":
		return amount, true
	case "divine":
		return amount * divRate, true
	}
	// 다른 화폐로 매긴 가격은 poe.ninja 시세로 카오스 값으로 바꿈
	if v := ninjaPrice(cur); v > 0 {
		return amount * v, true
	}
	return 0, false
}

// 디바인에 소수점이 붙는 값은 실제로 낼 때 나머지를 카오스로 내야 하므로 그 값을 같이 적음
// 예: 1.6 디바인 (275 카오스 = 1 디바인 + 103 카오스)
func fmtCx(c float64) string {
	s := fmtC(c)
	if !strings.HasSuffix(s, " 디바인") || divRate <= 0 {
		return s
	}
	whole := math.Floor(c/divRate + 1e-9)
	rest := math.Round(c - whole*divRate)
	if rest < 1 || rest >= divRate-0.5 || !strings.Contains(s, ".") {
		return s
	}
	if whole < 1 {
		return fmt.Sprintf("%s (%s 카오스)", s, comma(int(math.Round(c))))
	}
	return fmt.Sprintf("%s (%s 카오스 = %s 디바인 + %s 카오스)", s, comma(int(math.Round(c))), comma(int(whole)), comma(int(rest)))
}

func fmtC(c float64) string {
	if c >= divRate*0.95 {
		return strconv.FormatFloat(math.Round(c/divRate*10)/10, 'f', -1, 64) + " 디바인"
	}
	if c < 1 {
		return strconv.FormatFloat(math.Round(c*10)/10, 'f', -1, 64) + " 카오스"
	}
	return strconv.FormatFloat(math.Round(c), 'f', -1, 64) + " 카오스"
}

func num(i int) string {
	if i < 20 {
		return string(rune(0x2460 + i))
	}
	return fmt.Sprintf("(%d)", i+1)
}

// 지금 설정된 판매 방식 범위를 화면에 보여 줄 글자
func scopeText() string {
	switch cfg.Seller {
	case 1:
		return "전체 (창고 등록·상점 등록 모두)"
	case 2:
		return "접속 중인 판매자만"
	}
	return "상점 등록 매물만 (바로 구입 가능, 창고 등록 제외)"
}

const freshText = " · 등록 1일 이내"

func buildQuery(it *Item, fl []Filter, k int, desc ...bool) []byte {
	st := "securable" // 상점(무인) 등록이라 바로 살 수 있는 매물만
	switch cfg.Seller {
	case 1:
		st = "any" // 창고 등록·오프라인 포함 전체
	case 2:
		st = "online"
	}
	q := map[string]any{"status": map[string]any{"option": st}}
	tf := map[string]any{}
	misc := map[string]any{}
	if it.Class == "시신" || it.Simple {
		// 이름(종류)으로만 찾고, 필요하면 레벨·퀄리티 같은 기본 조건을 검
		if it.Disc != "" {
			q["type"] = map[string]any{"option": it.Base, "discriminator": it.Disc}
		} else if it.Base != "" {
			q["type"] = it.Base
		}
		if it.Rarity == "고유" && it.Name != "" {
			q["name"] = it.Name
		}
		fs := map[string]any{}
		mf := map[string]any{}
		for k, v := range it.MiscF {
			mf[k] = v
		}
		if it.MinIlvl > 0 {
			mf["ilvl"] = map[string]any{"min": it.MinIlvl}
		}
		if len(mf) > 0 {
			fs["misc_filters"] = map[string]any{"filters": mf}
		}
		if len(it.MapF) > 0 {
			fs["map_filters"] = map[string]any{"filters": it.MapF}
		}
		if !it.AnyAge {
			fs["trade_filters"] = map[string]any{"filters": map[string]any{"indexed": map[string]any{"option": "1day"}}}
		}
		if len(fs) > 0 {
			q["filters"] = fs
		}
		dir := "asc"
		if len(desc) > 0 && desc[0] {
			dir = "desc"
		}
		b, _ := json.Marshal(map[string]any{"query": q, "sort": map[string]any{"price": dir}})
		return b
	}
	if it.Rarity == "고유" {
		if it.Name != "" {
			q["name"] = it.Name
		}
		// 거래소가 아는 베이스 이름일 때만 베이스 조건을 검
		if it.BaseKnown && !it.NoType {
			q["type"] = it.Base
			if it.Synth {
				misc["synthesised_item"] = map[string]any{"option": "true"}
			}
		}
		tf["rarity"] = map[string]any{"option": "unique"}
	} else {
		if c := category(it.Class); c != "" {
			tf["category"] = map[string]any{"option": c}
		} else if it.BaseKnown {
			q["type"] = it.Base
		}
		tf["rarity"] = map[string]any{"option": "nonunique"}
	}
	if len(fl) > 0 {
		var sf []any
		for _, f := range fl {
			m := map[string]any{"id": f.ID}
			val := map[string]any{}
			if f.HasV {
				val["min"] = f.Min
			}
			if mx, ok := it.FMax[f.Key]; ok {
				val["max"] = mx
			}
			if len(val) > 0 {
				m["value"] = val
			}
			sf = append(sf, m)
		}
		q["stats"] = []any{map[string]any{"type": "count", "value": map[string]any{"min": k}, "filters": sf}}
	}
	fs := map[string]any{"type_filters": map[string]any{"filters": tf}}
	if len(misc) > 0 {
		fs["misc_filters"] = map[string]any{"filters": misc}
	}
	if !it.AnyAge { // 등록한 지 하루가 넘은 매물은 뺌
		fs["trade_filters"] = map[string]any{"filters": map[string]any{"indexed": map[string]any{"option": "1day"}}}
	}
	q["filters"] = fs
	dir := "asc"
	if len(desc) > 0 && desc[0] {
		dir = "desc"
	}
	b, _ := json.Marshal(map[string]any{"query": q, "sort": map[string]any{"price": dir}})
	return b
}

type searchRes struct {
	QID   string
	Total int
	IDs   []string
}

func search(it *Item, fl []Filter, k int, status func(string), desc ...bool) (*searchRes, error) {
	if w := limSearch.wait(); w > 15*time.Second {
		return nil, &waitErr{w}
	} else if w > 0 {
		status(fmt.Sprintf("요청 제한 때문에 %d초 기다리는 중…", int(w.Seconds())+1))
		time.Sleep(w)
	}
	b, err := doReq("POST", host+"/api/trade/search/"+url.PathEscape(league), buildQuery(it, fl, k, desc...), limSearch)
	if err != nil {
		return nil, err
	}
	var s struct {
		ID     string   `json:"id"`
		Total  int      `json:"total"`
		Result []string `json:"result"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &searchRes{s.ID, s.Total, s.Result}, nil
}

// 매물 하나: 카오스로 바꾼 가격과, 그 매물이 가진 옵션 값

type listing struct {
	ID        string
	Price     float64
	Stats     map[string]float64
	Account   string
	Name      string
	Type      string
	Ilvl      int
	Indexed   time.Time
	Mods      []Mod
	Props     [][2]string
	Infl      string
	Online    bool
	Fee       int // 즉시 구입(상점 등록) 매물의 골드 수수료. 0이면 직접 거래
	Instant   bool
	Whisper   string // 귓말 문구 (거래소가 줄 때만)
	QID       string // 이 매물이 나온 검색 번호
	Corrupted bool
}

type rawMod struct {
	Description string `json:"description"`
	Hash        string `json:"hash"`
	Domain      string `json:"domain"`
	Mods        []struct {
		Tier string `json:"tier"`
		Name string `json:"name"`
	} `json:"mods"`
}

func addMods(l *listing, kind string, raws []json.RawMessage, local bool) {
	var list []rawMod
	for _, r := range raws {
		var m rawMod
		if json.Unmarshal(r, &m) != nil || m.Description == "" {
			var str string
			if json.Unmarshal(r, &str) != nil {
				continue
			}
			m = rawMod{Description: str}
		}
		m.Description = strings.ReplaceAll(m.Description, "\r", "")
		if m.Hash == "" && len(m.Mods) == 0 && strings.Contains(m.Description, "\n") {
			// 옵션 종류 표시가 없는 여러 줄 묶음(시신의 능력 목록 등)은 줄마다 따로 봄
			for _, ln := range strings.Split(m.Description, "\n") {
				if ln = strings.TrimSpace(ln); ln != "" {
					list = append(list, rawMod{Description: ln})
				}
			}
			continue
		}
		list = append(list, m)
	}
	for _, m := range list {
		kind := kind
		// 카카오 거래소는 제작 옵션을 일반 옵션 목록에 섞어서 줌: 옵션 종류 표시로 가려냄
		if strings.Contains(m.Hash, ".crafted.") || m.Domain == "crafted" {
			kind = "crafted"
		} else if strings.Contains(m.Hash, ".fractured.") || m.Domain == "fractured" {
			kind = "fractured"
		}
		mm := Mod{Kind: kind, Tag: map[string]string{"crafted": "제작", "fractured": "분열"}[kind]}
		if kind == "implicit" {
			mm.Pos = "고정"
		} else if len(m.Mods) > 0 && len(m.Mods[0].Tier) > 0 {
			t := m.Mods[0].Tier
			mm.Pos = map[byte]string{'P': "접두", 'S': "접미"}[t[0]]
			if mm.Pos != "" && mm.Tag == "" && len(t) > 1 && t[1:] != "0" {
				mm.Tag = "T" + t[1:]
			}
			if m.Mods[0].Name != "" {
				mm.Grp = m.Mods[0].Name + "|" + t
			}
		}
		// 거래소 글자의 [내부이름|보이는글자] 표기를 보이는 글자만 남김
		desc := markupRe.ReplaceAllString(m.Description, "$2")
		mm.Text = strings.ReplaceAll(desc, "\n", " / ")
		mm.NKey = norm(desc)
		mm.V, mm.HasV = lineValue(desc)
		if ps := pseudoOf(mm.NKey); ps != nil {
			hyb := hybChaos.MatchString(mm.NKey)
			for _, id := range []string{pkLife, pkEle, pkChaos} {
				if mult, ok := ps[id]; ok {
					l.Stats[id] += mm.V * mult
					if !hyb {
						mm.Keys = append(mm.Keys, id)
					}
				}
			}
			if !hyb {
				l.Mods = append(l.Mods, mm)
				continue
			}
		}
		id := m.Hash
		if id == "" {
			if e, ok := lookup(kind, mm.NKey, local); ok {
				id = e.ID
			}
		}
		if id != "" {
			v := mm.V
			if v <= 0 {
				v = 0.0001 // 수치가 없어도 "있음"으로 표시
			}
			l.Stats[keyOf(id)] += v
			mm.Keys = []string{keyOf(id)}
		}
		l.Mods = append(l.Mods, mm)
	}
}

func fetch(ids []string, qid string, local bool) ([]listing, error) {
	if w := limFetch.wait(); w > 0 {
		time.Sleep(w)
	}
	fb, err := doReq("GET", host+"/api/trade/fetch/"+strings.Join(ids, ",")+"?query="+qid, nil, limFetch)
	if err != nil {
		return nil, err
	}
	var f struct {
		Result []struct {
			ID      string `json:"id"`
			Listing struct {
				Indexed string `json:"indexed"`
				Fee     *int   `json:"fee"`
				Whisper string `json:"whisper"`
				Account struct {
					Name   string          `json:"name"`
					Online json.RawMessage `json:"online"`
				} `json:"account"`
				Price *struct {
					Amount   float64 `json:"amount"`
					Currency string  `json:"currency"`
				} `json:"price"`
			} `json:"listing"`
			Item struct {
				Name     string `json:"name"`
				TypeLine string `json:"typeLine"`
				Ilvl     int    `json:"ilvl"`
				Props    []struct {
					Name   string  `json:"name"`
					Values [][]any `json:"values"`
				} `json:"properties"`
				Explicit  []json.RawMessage `json:"explicitMods"`
				Implicit  []json.RawMessage `json:"implicitMods"`
				Crafted   []json.RawMessage `json:"craftedMods"`
				Fractured []json.RawMessage `json:"fracturedMods"`
				Infl      map[string]bool   `json:"influences"`
				Corrupted bool              `json:"corrupted"`
			} `json:"item"`
		} `json:"result"`
	}
	if err := json.Unmarshal(fb, &f); err != nil {
		return nil, err
	}
	var out []listing
	for _, x := range f.Result {
		if x.Listing.Price == nil {
			continue
		}
		c, ok := toChaos(x.Listing.Price.Amount, x.Listing.Price.Currency)
		if !ok || mine(x.Listing.Account.Name) {
			continue
		}
		l := listing{ID: x.ID, Price: c, Stats: map[string]float64{}, Account: x.Listing.Account.Name, Name: x.Item.Name, Type: x.Item.TypeLine, Ilvl: x.Item.Ilvl}
		l.Indexed, _ = time.Parse(time.RFC3339, x.Listing.Indexed)
		// 접속 중이면 online이 묶음({…})으로 옴. 오프라인은 false, 즉시 구입 매물은 null
		l.Online = strings.HasPrefix(strings.TrimSpace(string(x.Listing.Account.Online)), "{")
		if x.Listing.Fee != nil {
			l.Fee, l.Instant = *x.Listing.Fee, true
		}
		l.Whisper, l.QID = x.Listing.Whisper, qid
		l.Corrupted = x.Item.Corrupted
		for _, pp := range x.Item.Props {
			if len(pp.Values) > 0 && len(pp.Values[0]) > 0 {
				l.Props = append(l.Props, [2]string{markupRe.ReplaceAllString(pp.Name, "$2"), fmt.Sprint(pp.Values[0][0])})
			}
		}
		for _, en := range []string{"shaper", "elder", "crusader", "redeemer", "hunter", "warlord"} {
			if x.Item.Infl[en] {
				if l.Infl != "" {
					l.Infl += "·"
				}
				l.Infl += influenceKo[en]
			}
		}
		addMods(&l, "implicit", x.Item.Implicit, local)
		addMods(&l, "fractured", x.Item.Fractured, local)
		addMods(&l, "explicit", x.Item.Explicit, local)
		addMods(&l, "crafted", x.Item.Crafted, local)
		out = append(out, l)
	}
	return out, nil
}

func errText(err error) string {
	if we, ok := err.(*waitErr); ok {
		sec := int(we.d.Seconds()) + 1
		if sec >= 60 {
			return fmt.Sprintf("요청 제한: %d분 %d초 뒤에 다시 검색할 수 있습니다. (브라우저의 거래소 검색도 같은 한도를 씁니다)", sec/60, sec%60)
		}
		return fmt.Sprintf("요청 제한: %d초 뒤에 다시 눌러 주세요.", sec)
	}
	if he, ok := err.(*httpErr); ok {
		switch he.Status {
		case 429:
			return "거래소가 요청 제한으로 막았습니다. 화면 아래의 남은 시간을 확인해 주세요."
		case 403:
			return "거래소가 접속을 막았습니다 (403). overlay-log.txt를 보내 주세요."
		case 400:
			return "거래소가 검색 조건을 거부했습니다 (400). overlay-log.txt를 보내 주세요."
		}
		return fmt.Sprintf("거래소 오류 (%d)", he.Status)
	}
	return "통신 오류: " + err.Error()
}

// 매물이 내 옵션 중 무엇을 갖췄는지 (비트 묶음)
func maskOf(l listing, fl []Filter) uint32 {
	var m uint32
	for i, f := range fl {
		v, ok := l.Stats[f.Key]
		if ok && (!f.HasV || v >= f.Min) {
			m |= 1 << uint(i)
		}
	}
	return m
}

func maskLabel(m uint32, n int) string {
	s := ""
	for i := 0; i < n; i++ {
		if m&(1<<uint(i)) != 0 {
			s += num(i)
		}
	}
	return s
}

func bits(m uint32) int {
	c := 0
	for ; m != 0; m &= m - 1 {
		c++
	}
	return c
}

func median(v []float64) float64 {
	s := append([]float64{}, v...)
	sortF(s)
	return s[len(s)/2]
}

func sortF(s []float64) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func prices(ls []listing) []float64 {
	var p []float64
	for _, l := range ls {
		p = append(p, l.Price)
	}
	return p
}

func rangeText(p []float64) string {
	s := append([]float64{}, p...)
	sortF(s)
	if fmtC(s[0]) == fmtC(s[len(s)-1]) {
		return fmtC(s[0])
	}
	return fmtC(s[0]) + " ~ " + fmtC(s[len(s)-1])
}

func priceColor(s string) uint32 {
	if strings.Contains(s, "디바인") {
		return cTitle
	}
	return cText
}

type combo struct {
	Mask  uint32
	Items []listing
}

// 매물들을 "갖춘 옵션 조합"별로 묶음. 많이 갖춘 조합, 비싼 조합 순
func combos(ls []listing, fl []Filter) []combo {
	idx := map[uint32]int{}
	var cs []combo
	for _, l := range ls {
		m := maskOf(l, fl)
		if m == 0 {
			continue
		}
		i, ok := idx[m]
		if !ok {
			i = len(cs)
			idx[m] = i
			cs = append(cs, combo{Mask: m})
		}
		cs[i].Items = append(cs[i].Items, l)
	}
	less := func(a, b combo) bool {
		if bits(a.Mask) != bits(b.Mask) {
			return bits(a.Mask) > bits(b.Mask)
		}
		return median(prices(a.Items)) > median(prices(b.Items))
	}
	for i := 1; i < len(cs); i++ {
		for j := i; j > 0 && less(cs[j], cs[j-1]); j-- {
			cs[j], cs[j-1] = cs[j-1], cs[j]
		}
	}
	return cs
}

// 그 옵션이 있는 매물과 없는 매물의 중간 가격을 비교해 값을 올리는 옵션을 고름
func drivers(ls []listing, fl []Filter) []int {
	type d struct {
		i     int
		ratio float64
	}
	var ds []d
	for i := range fl {
		var with, without []float64
		for _, l := range ls {
			if maskOf(l, fl)&(1<<uint(i)) != 0 {
				with = append(with, l.Price)
			} else {
				without = append(without, l.Price)
			}
		}
		if len(with) < 2 || len(without) < 2 {
			continue
		}
		mw, mo := median(with), median(without)
		if mo > 0 && mw/mo >= 3 {
			ds = append(ds, d{i, mw / mo})
		}
	}
	for i := 1; i < len(ds); i++ {
		for j := i; j > 0 && ds[j].ratio > ds[j-1].ratio; j-- {
			ds[j], ds[j-1] = ds[j-1], ds[j]
		}
	}
	var out []int
	for _, x := range ds {
		if len(out) < 3 {
			out = append(out, x.i)
		}
	}
	return out
}

// 싼 순서로 정렬된 가격에서, 한가운데 값의 30%에도 못 미치는 것(낚시성 헐값 매물)을 뺌
func trimLow(ps []float64) []float64 {
	if len(ps) < 4 {
		return ps
	}
	med := ps[len(ps)/2]
	i := 0
	for i < len(ps)-1 && ps[i] < med*0.3 {
		i++
	}
	return ps[i:]
}

func countText(n int) string {
	if n == 0 {
		return "없음"
	}
	if n >= 10000 {
		return "1만 건 이상"
	}
	return fmt.Sprintf("%d건", n)
}

// ---------- 서브 패널 (매물 자세히) ----------

type group struct {
	Title string
	Total int
	Items []listing
}

var (
	gmu      sync.Mutex
	groups   []group
	gFilters []Filter
	gItem    *Item
	gOpts    []Line // 내 검색 옵션 목록 (서브 패널용)
)

const clickOpts = 9000 // "내 검색 옵션 보기" 줄의 누름 번호

func ago(t time.Time) string {
	if t.IsZero() {
		return "등록 시각 모름"
	}
	d := time.Since(t)
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%d분 전 등록", int(d.Minutes())+1)
	case d < 24*time.Hour:
		return fmt.Sprintf("%d시간 전 등록", int(d.Hours()))
	}
	return fmt.Sprintf("%d일 전 등록", int(d.Hours()/24))
}

func g1(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }

// 같은 옵션에 속한 줄들을 한 칸으로 합침 (두 줄짜리 접두·접미)
func mergeMods(ms []Mod) []Mod {
	var out []Mod
	at := map[string]int{}
	for _, m := range ms {
		if m.Pos == "고정" {
			// 고정 옵션은 거래소가 줄마다 따로 주므로 묶지 않고 줄 단위로 비교
			out = append(out, m)
			continue
		}
		i, ok := at[m.Grp]
		if m.Grp == "" || !ok {
			if m.Grp != "" {
				at[m.Grp] = len(out)
			}
			out = append(out, m)
			continue
		}
		o := &out[i]
		o.Text += " / " + m.Text
		ks := append(strings.Split(o.NKey, " / "), m.NKey)
		for a := 1; a < len(ks); a++ {
			for b := a; b > 0 && ks[b] < ks[b-1]; b-- {
				ks[b], ks[b-1] = ks[b-1], ks[b]
			}
		}
		o.NKey = strings.Join(ks, " / ")
		o.V += m.V
		o.HasV = o.HasV || m.HasV
		o.Keys = append(append([]string{}, o.Keys...), m.Keys...)
	}
	return out
}

const pageSize = 2 // 서브 패널 한 화면에 나란히 놓는 매물 수

func firstNum(s string) (float64, bool) {
	m := numRe.FindString(s)
	if m == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimPrefix(m, "+"), 64)
	return v, err == nil
}

// 내 값과 견준 칸: 같으면 흰색, 높으면 초록 ▲, 낮으면 빨강 ▼
func cmpCell(text string, mine, theirs float64, ok bool) Cell {
	switch {
	case !ok || mine == theirs:
		return Cell{Text: text, Color: cText}
	case theirs > mine:
		return Cell{Text: text + " ▲", Color: cGood}
	}
	return Cell{Text: text + " ▼", Color: cWarn}
}

// 묶음의 매물을 싼 순서로 줄 세워 off번째부터 한 화면 분량을 돌려줌 (gmu를 잡고 부를 것)
func pageOf(click, off int) (g group, items, page []listing, start, end int, ok bool) {
	if click < 1 || click > len(groups) {
		return
	}
	g = groups[click-1]
	items = append([]listing{}, g.Items...)
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].Price < items[j-1].Price; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
	if off >= len(items) {
		off = 0
	}
	end = off + pageSize
	if end > len(items) {
		end = len(items)
	}
	return g, items, items[off:end], off, end, true
}

func comma(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// 서브 패널의 구매 관련 줄을 눌렀을 때 할 일: ("copy", 귓말) 또는 ("open", 거래소 주소)
func subAction(click, off, code int) (string, string) {
	gmu.Lock()
	defer gmu.Unlock()
	_, _, page, _, _, ok := pageOf(click, off)
	if !ok || len(page) == 0 {
		return "", ""
	}
	if code == -3 {
		return "open", host + "/trade/search/" + url.PathEscape(league) + "/" + page[0].QID
	}
	if i := -10 - code; i >= 0 && i < len(page) && page[i].Whisper != "" {
		return "copy", page[i].Whisper
	}
	return "", ""
}

// 묶음 번호(1부터)의 매물을 off번째부터 나란히 놓은 비교표.
// 구성: 기본 수치 / 고정 / 접두 / 접미 / 전체 합계
func groupLines(click, off int) ([]Line, int) {
	gmu.Lock()
	defer gmu.Unlock()
	if click == clickOpts {
		return gOpts, 0
	}
	if click < 1 || click > len(groups) || gItem == nil {
		return nil, 0
	}
	it := gItem
	g, items, page, off, end, ok := pageOf(click, off)
	if !ok {
		return nil, 0
	}
	fidx := map[string]int{}
	for j, f := range gFilters {
		fidx[f.Key] = j
	}
	nums := func(m Mod) string {
		s := ""
		for _, k := range m.Keys {
			if j, ok := fidx[k]; ok {
				s += num(j)
			}
		}
		if s != "" {
			s += " "
		}
		return s
	}
	row := func(label string, mine Cell, cells []Cell) Line {
		return Line{Text: label, Color: cDim, Table: true, Cells: append([]Cell{mine}, cells...)}
	}
	sec := func(t string) Line { return Line{Text: t, Color: cHead, Bold: true, Sep: true} }
	none := Cell{Text: "—", Color: cDim}

	ls := []Line{{Text: g.Title, Color: cTitle, Title: true, Right: fmt.Sprintf("받은 매물 %d건 중 %d~%d번째", len(items), off+1, end), RColor: cDim}}
	// 머리줄
	var hc, sc []Cell
	for i, l := range page {
		p := fmtCx(l.Price)
		// 등록한 지 1일 이상 지난 매물은 안 팔리고 남은 것이라 가격이 정상이 아닐 수 있음
		stale := !l.Indexed.IsZero() && time.Since(l.Indexed) >= 24*time.Hour
		if stale {
			hc = append(hc, Cell{Text: fmt.Sprintf("⚠ 매물 %d ·", off+i+1), Tag: p + " (주의)", Color: cWarn, TColor: priceColor(p)})
			sc = append(sc, Cell{Text: l.Account, Color: cText, Tag: "⚠ " + ago(l.Indexed) + " · 가격 주의", TColor: cWarn})
			continue
		}
		hc = append(hc, Cell{Text: fmt.Sprintf("매물 %d ·", off+i+1), Tag: p, Color: cHead, TColor: priceColor(p)})
		sc = append(sc, Cell{Text: l.Account, Color: cText, Tag: ago(l.Indexed), TColor: cDim})
	}
	ls = append(ls, Line{Table: true, Bold: true, Cells: append([]Cell{{Text: "내 아이템", Color: cHead}}, hc...)})
	ls = append(ls, row("판매자 · 등록", none, sc))

	// 구매 방법: 상점 등록(즉시 구입)인지, 창고 등록(귓말)인지
	var bc []Cell
	for _, l := range page {
		switch {
		case l.Instant:
			bc = append(bc, Cell{Text: "즉시 구입 · 상점 등록", Color: cGood, Tag: comma(l.Fee) + " 골드", TColor: cTitle})
		case l.Online:
			bc = append(bc, Cell{Text: "귓말 거래 · 창고 등록", Color: cText, Tag: "접속 중", TColor: cGood})
		default:
			bc = append(bc, Cell{Text: "귓말 거래 · 창고 등록", Color: cText, Tag: "오프라인", TColor: cWarn})
		}
	}
	ls = append(ls, row("구매 방법", none, bc))

	// 1) 기본 수치
	ls = append(ls, sec("기본 수치"))
	var cs []Cell
	for _, l := range page {
		c := Cell{Text: l.Type, Color: cText}
		if l.Type != it.Base {
			c.Color = cPlus
		}
		cs = append(cs, c)
	}
	ls = append(ls, row("베이스", Cell{Text: it.Base, Color: cText}, cs))
	cs = nil
	for _, l := range page {
		cs = append(cs, Cell{Text: strconv.Itoa(l.Ilvl), Color: cText})
	}
	ls = append(ls, row("아이템 레벨", Cell{Text: strconv.Itoa(it.Ilvl), Color: cText}, cs))
	var pnames []string
	seen := map[string]bool{}
	addP := func(ps [][2]string) {
		for _, p := range ps {
			if !seen[p[0]] {
				seen[p[0]] = true
				pnames = append(pnames, p[0])
			}
		}
	}
	addP(it.Props)
	for _, l := range page {
		addP(l.Props)
	}
	getP := func(ps [][2]string, n string) (string, bool) {
		for _, p := range ps {
			if p[0] == n {
				return p[1], true
			}
		}
		return "", false
	}
	for _, n := range pnames {
		mv, mok := getP(it.Props, n)
		mc := none
		if mok {
			mc = Cell{Text: mv, Color: cText}
		}
		cs = nil
		for _, l := range page {
			v, ok := getP(l.Props, n)
			if !ok {
				cs = append(cs, none)
				continue
			}
			a, aok := firstNum(mv)
			b, bok := firstNum(v)
			cs = append(cs, cmpCell(v, a, b, mok && aok && bok))
		}
		ls = append(ls, row(n, mc, cs))
	}
	anyInfl := it.Influence != ""
	for _, l := range page {
		anyInfl = anyInfl || l.Infl != ""
	}
	if anyInfl {
		inf := func(s string) string {
			if s == "" {
				return "없음"
			}
			return s
		}
		cs = nil
		for _, l := range page {
			c := Cell{Text: inf(l.Infl), Color: cText}
			if l.Infl != it.Influence {
				c.Color = cPlus
			}
			cs = append(cs, c)
		}
		ls = append(ls, row("영향력", Cell{Text: inf(it.Influence), Color: cText}, cs))
	}

	// 타락 여부
	corr := func(c bool) Cell {
		if c {
			return Cell{Text: "타락", Color: cWarn}
		}
		return Cell{Text: "타락 아님", Color: cText}
	}
	cs = nil
	for _, l := range page {
		c := corr(l.Corrupted)
		if l.Corrupted != it.Corrupted {
			c.Tag, c.TColor = "내 것과 다름", cPlus
		}
		cs = append(cs, c)
	}
	ls = append(ls, row("타락", corr(it.Corrupted), cs))

	// 2~4) 고정 / 접두 / 접미 (자리를 모르는 옵션은 "기타")
	modCell := func(m Mod, mine *Mod) Cell {
		c := Cell{Text: nums(m) + m.Text, Tag: m.Tag, Color: cText}
		if mine != nil {
			switch {
			case mine.NKey != m.NKey:
				c.Color = cPlus // 내 것과 다른 옵션
			case m.HasV && mine.HasV && m.V > mine.V:
				c.Color = cGood
			case m.HasV && mine.HasV && m.V < mine.V:
				c.Color = cWarn
			}
		}
		if m.Kind == "crafted" {
			c.Color = cCraft
		}
		return c
	}
	for _, pos := range []string{"고정", "접두", "접미", ""} {
		var mine []Mod
		for _, m := range it.Mods {
			if m.Pos == pos {
				mine = append(mine, m)
			}
		}
		mine = mergeMods(mine)
		// 매물마다: 내 옵션과 같은 옵션은 같은 줄에, 나머지는 빈 줄에 차례로
		grid := make([][]*Mod, len(page))
		rows := len(mine)
		for li, l := range page {
			var lraw []Mod
			for _, x := range l.Mods {
				if x.Pos == pos {
					lraw = append(lraw, x)
				}
			}
			lmv := mergeMods(lraw)
			var lm []*Mod
			for k := range lmv {
				lm = append(lm, &lmv[k])
			}
			slot := make([]*Mod, len(mine))
			used := make([]bool, len(lm))
			for r, m := range mine {
				for k, x := range lm {
					if !used[k] && x.NKey == m.NKey {
						slot[r], used[k] = x, true
						break
					}
				}
			}
			for k, x := range lm {
				if used[k] {
					continue
				}
				placed := false
				for r := range slot {
					if slot[r] == nil {
						slot[r], placed = x, true
						break
					}
				}
				if !placed {
					slot = append(slot, x)
				}
			}
			grid[li] = slot
			if len(slot) > rows {
				rows = len(slot)
			}
		}
		if rows == 0 {
			continue
		}
		name := pos
		if name == "" {
			name = "기타"
			if gItem != nil && gItem.Rarity == "고유" {
				name = "고유 옵션"
			}
		}
		ls = append(ls, sec(name))
		for r := 0; r < rows; r++ {
			mc := none
			var mp *Mod
			if r < len(mine) {
				mp = &mine[r]
				mc = modCell(mine[r], nil)
			}
			cs = nil
			for li := range page {
				if r < len(grid[li]) && grid[li][r] != nil {
					ref := mp
					if ref == nil {
						ref = &Mod{NKey: "\x00"}
					}
					cs = append(cs, modCell(*grid[li][r], ref))
				} else if mp != nil {
					cs = append(cs, Cell{Text: "없음", Color: cWarn})
				} else {
					cs = append(cs, none)
				}
			}
			label := name
			if rows > 1 {
				label = fmt.Sprintf("%s %d", name, r+1)
			}
			ls = append(ls, row(label, mc, cs))
		}
	}

	// 5) 전체 합계
	type tot struct {
		name, key, unit string
		mine            float64
	}
	var trs []Line
	for _, t := range []tot{{"생명력", pkLife, "", it.Life}, {"원소 저항", pkEle, "%", it.Ele}, {"카오스 저항", pkChaos, "%", it.Chaos}} {
		any := t.mine > 0
		for _, l := range page {
			any = any || l.Stats[t.key] > 0
		}
		if !any {
			continue
		}
		mc := none
		if t.mine > 0 {
			mc = Cell{Text: g1(t.mine) + t.unit, Color: cText}
		}
		cs = nil
		for _, l := range page {
			v := l.Stats[t.key]
			switch {
			case v <= 0 && t.mine > 0:
				cs = append(cs, Cell{Text: "없음", Color: cWarn})
			case v <= 0:
				cs = append(cs, none)
			default:
				cs = append(cs, cmpCell(g1(v)+t.unit, t.mine, v, true))
			}
		}
		trs = append(trs, row(t.name, mc, cs))
	}
	if len(trs) > 0 {
		ls = append(ls, sec("전체 합계"))
		ls = append(ls, trs...)
	}
	ls = append(ls, Line{Sep: true, Segs: []Cell{
		{Text: "①② 내 검색 옵션", Color: cDim},
		{Text: "흰색 = 내 것과 같음", Color: cText},
		{Text: "초록 = 더 좋음 ▲", Color: cGood},
		{Text: "빨강 = 낮거나 없음 ▼", Color: cWarn},
		{Text: "갈색 = 다른 옵션", Color: cPlus},
		{Text: "파랑 = 제작", Color: cCraft},
	}})
	// 구매는 거래소에서: 귓말 문구 복사는 넣지 않음
	first := true
	ls = append(ls, Line{Text: " 거래소에서 이 검색 열기 (즉시 구입·은신처 이동은 거래소에서)", Color: cHead, Sep: first, Right: "▶", RColor: cHead, Click: -3})
	if rest := len(items) - end; rest > 0 {
		pr := rangeText(prices(items[end:]))
		ls = append(ls, Line{Text: fmt.Sprintf(" 다음 매물 보기 (남은 %d건 · %s)", rest, pr), Color: cHead, Right: "▶", RColor: cHead, Click: -1})
	}
	if off > 0 {
		ls = append(ls, Line{Text: " 처음 매물로", Color: cHead, Right: "◀", RColor: cHead, Click: -2})
	}
	return ls, len(page)
}

// 같은 아이템을 다시 찍으면 검색하지 않고 아까 결과를 그대로 보여 줌
type cached struct {
	at      time.Time
	lines   []Line
	groups  []group
	filters []Filter
	item    *Item
	opts    []Line
}


// 바로 살 수 있는 상점 매물인데 하루 넘게 남아 있는 것 중 가장 싼 값: 그 값에도 안 팔린다는 뜻
func unsold(ls []listing) (float64, int, bool) {
	best, days, ok := 0.0, 0, false
	for _, l := range ls {
		if !l.Instant || l.Indexed.IsZero() {
			continue
		}
		d := int(time.Since(l.Indexed).Hours() / 24)
		if d >= 1 && (!ok || l.Price < best) {
			best, days, ok = l.Price, d, true
		}
	}
	return best, days, ok
}

const crowdNote = " ※ 같은 가격 매물이 많아 20% 낮춤"

// 가장 싼 가격에 같은 값 매물이 3건 이상 몰려 있는지 (오름차순 가격)
func crowded(ps []float64) bool {
	n := 0
	for _, p := range ps {
		if p <= ps[0]*1.01 {
			n++
		}
	}
	return n >= 3
}

// 빨리 팔 가격 줄: 같은 가격이 몰려 있으면 20% 낮춰 적고 이유를 한 줄 붙임
func quickLines(ps []float64) []Line {
	v, label := ps[0], " 빨리 팔려면 (최저 등록가)"
	cr := crowded(ps)
	if cr {
		v, label = ps[0]*0.8, " 빨리 팔려면 (최저가에서 20% 낮춤)"
	}
	q := "약 " + fmtCx(v)
	out := []Line{{Text: label, Color: cText, Right: q, RColor: priceColor(q)}}
	if cr {
		out = append(out, L(crowdNote, cHead))
	}
	return out
}

var resultCache = map[string]cached{}
var cacheBust time.Time // 이 시각 이전에 받아 둔 결과는 다시 검색 (설정을 바꿨을 때)

// 내 계정의 매물인지. 설정에 "#숫자" 없이 적었으면 이름 부분만 비교
func mine(account string) bool {
	me := strings.TrimSpace(cfg.Account)
	if me == "" || account == "" {
		return false
	}
	if strings.EqualFold(me, account) {
		return true
	}
	if !strings.Contains(me, "#") {
		if i := strings.Index(account, "#"); i > 0 {
			return strings.EqualFold(me, account[:i])
		}
	}
	return false
}

const cacheFor = 10 * time.Minute

// 아이템 글자를 받아 단계별로 검색하고, 줄이 바뀔 때마다 show를 부름
// 예전 방식(키 한 번에 여러 요청). 지금은 flow.go의 priceCheck를 씀
func priceCheckOld(text string, show func([]Line)) {
	if c, ok := resultCache[text]; ok && time.Since(c.at) < cacheFor && c.at.After(cacheBust) {
		gmu.Lock()
		groups, gFilters, gItem, gOpts = c.groups, c.filters, c.item, c.opts
		gmu.Unlock()
		note := L(fmt.Sprintf("※ %d분 전에 검색한 결과 (같은 아이템은 10분 동안 다시 검색하지 않음)", int(time.Since(c.at).Minutes())), cDim)
		show(append(append([]Line{}, c.lines...), note))
		return
	}
	for k, c := range resultCache {
		if time.Since(c.at) >= cacheFor {
			delete(resultCache, k)
		}
	}
	gmu.Lock()
	groups, gFilters, gItem, gOpts = nil, nil, nil, nil
	gmu.Unlock()
	it := parseItem(text)
	gmu.Lock()
	gItem = it
	gmu.Unlock()
	if it == nil {
		show([]Line{L("아이템 글자를 읽지 못했습니다.", cWarn), L("아이템 위에 마우스를 올리고 다시 눌러 주세요.", cDim)})
		return
	}
	title := it.Base
	if it.Name != "" {
		title = it.Name + " — " + it.Base
	}
	sub := it.Class + " · " + it.Rarity
	if it.Ilvl > 0 {
		sub += fmt.Sprintf(" · 아이템 레벨 %d", it.Ilvl)
	}
	subLine := Line{Text: sub, Color: cDim}
	if it.Corrupted {
		subLine.Right, subLine.RColor = "타락", cWarn
	}
	lines := []Line{{Text: title, Color: cTitle, Title: true}, subLine}
	put := func(extra ...Line) { show(append(append([]Line{}, lines...), extra...)) }
	status := func(s string) { put(Line{Text: s, Color: cDim, Sep: true}) }
	head := func(t, r string) Line {
		return Line{Text: t, Color: cHead, Bold: true, Sep: true, Right: r, RColor: cDim}
	}
	addGroup := func(g group) int {
		gmu.Lock()
		defer gmu.Unlock()
		groups = append(groups, g)
		return len(groups)
	}
	cat := category(it.Class)
	local := strings.HasPrefix(cat, "weapon") || strings.HasPrefix(cat, "armour")

	if statsErr != nil || league == "" {
		put(L("거래소 기본 자료를 받지 못했습니다. 프로그램을 다시 켜 주세요.", cWarn))
		return
	}
	if it.Unidentified {
		put(L("미확인 아이템은 옵션을 알 수 없어 검색하지 않습니다.", cWarn))
		return
	}
	if it.Rarity == "고유" && len(it.Filters) == 0 {
		status("검색 중…")
		r, err := search(it, nil, 0, status)
		if he, ok := err.(*httpErr); ok && he.Status == 400 && it.Name != "" {
			// 거래소가 베이스 이름을 못 알아보면 아이템 이름만으로 다시 검색
			it.NoType = true
			r, err = search(it, nil, 0, status)
		}
		if err != nil {
			put(L(errText(err), cWarn))
			return
		}
		lines = append(lines, head("같은 고유 아이템", ""))
		if r.Total == 0 {
			lines = append(lines, L(" 매물 없음", cDim))
			put()
			return
		}
		ids := r.IDs
		if len(ids) > 10 {
			ids = ids[:10]
		}
		ls, err := fetch(ids, r.QID, local)
		if err != nil {
			put(L(errText(err), cWarn))
			return
		}
		ln := Line{Text: " 매물 " + countText(r.Total), Color: cText}
		if len(ls) > 0 {
			ln.Right = rangeText(prices(ls)) + "  ▶"
			ln.RColor = priceColor(ln.Right)
			ln.Text += fmt.Sprintf(" · 싼 %d건", len(ls))
			ln.Click = addGroup(group{title, r.Total, ls})
		}
		lines = append(lines, ln)
		if len(ls) > 0 {
			ps := prices(ls)
			sortF(ps)
			ps = trimLow(ps)
			lines = append(lines, head("내 아이템 예상 판매가", "등록가 기준 어림값"))
			lines = append(lines, quickLines(ps)...)
			if len(ps) >= 3 && ps[2] > ps[0] {
				f := "약 " + fmtCx(ps[2])
				lines = append(lines, Line{Text: " 적정가 (세 번째로 싼 매물)", Color: cText, Right: f, RColor: priceColor(f)})
			}
			lines = append(lines, L(" 고유 아이템은 옵션 수치 차이를 아직 반영하지 않습니다.", cDim))
		}
		put()
		return
	}
	if kind := simpleKind(it); kind != "" {
		simpleCheck(it, kind, text, title, lines, show)
		return
	}
	if it.Class == "시신" {
		if it.Base == "" {
			put(L("시신 이름을 읽지 못했습니다.", cWarn))
			return
		}
		type res struct {
			total int
			ls    []listing
		}
		run := func(minLvl int) (*res, error) {
			it.MinIlvl = minLvl
			r, err := search(it, nil, 0, status)
			if err != nil {
				return nil, err
			}
			out := &res{total: r.Total}
			ids := r.IDs
			if len(ids) > 10 {
				ids = ids[:10]
			}
			if len(ids) > 0 {
				ls, err := fetch(ids, r.QID, false)
				if err != nil {
					return nil, err
				}
				out.ls = ls
			}
			return out, nil
		}
		row := func(label string, r *res) {
			if r.total == 0 {
				lines = append(lines, Line{Text: " " + label, Color: cText, Right: "매물 없음", RColor: cDim})
				return
			}
			ln := Line{Text: " " + label + " · 매물 " + countText(r.total), Color: cText}
			if len(r.ls) > 0 {
				ln.Right = rangeText(prices(r.ls)) + "  ▶"
				ln.RColor = priceColor(ln.Right)
				ln.Click = addGroup(group{title + " · " + label, r.total, r.ls})
			}
			lines = append(lines, ln)
		}
		status("검색 중…")
		lines = append(lines, head("같은 시신", "줄을 누르면 매물 보기"))
		var same *res
		var err error
		if it.Ilvl > 0 {
			same, err = run(it.Ilvl)
			if err != nil {
				put(L(errText(err), cWarn))
				return
			}
			row(fmt.Sprintf("시신 레벨 %d 이상", it.Ilvl), same)
			put(L("레벨 무관 매물 검색 중…", cDim))
		}
		all, err := run(0)
		if err != nil {
			put(L(errText(err), cWarn))
			return
		}
		row("레벨 무관", all)
		base := same
		note := fmt.Sprintf(" 시신 레벨 %d 이상 매물의 등록가 기준", it.Ilvl)
		if base == nil || len(base.ls) == 0 {
			base, note = all, " 같은 레벨 매물이 없어 레벨 무관 등록가 기준"
		}
		if base != nil && len(base.ls) > 0 {
			ps := prices(base.ls)
			sortF(ps)
			ps = trimLow(ps)
			lines = append(lines, head("내 시신 예상 판매가", "등록가 기준 어림값"))
			lines = append(lines, quickLines(ps)...)
			if len(ps) >= 3 && ps[2] > ps[0] {
				f := "약 " + fmtCx(ps[2])
				lines = append(lines, Line{Text: " 적정가 (세 번째로 싼 매물)", Color: cText, Right: f, RColor: priceColor(f)})
			}
			lines = append(lines, L(note, cDim))
		}
		lines = append(lines, L("검색 범위: "+scopeText()+freshText, cDim))
		resultCache[text] = cached{time.Now(), append([]Line{}, lines...), groups, gFilters, it, gOpts}
		put()
		return
	}
	if it.Rarity != "희귀" && it.Rarity != "마법" && it.Rarity != "고유" {
		put(L("이 버전은 희귀·마법·고유 장비만 검색합니다.", cWarn))
		return
	}
	fl := it.Filters
	if len(fl) > 20 {
		fl = fl[:20]
	}
	n := len(fl)
	if n == 0 {
		put(L("검색할 옵션을 찾지 못했습니다.", cWarn))
		return
	}
	// 내 검색 옵션 목록은 메인 패널에서 접어 두고, 누르면 서브 패널에 보여 줌
	opts := []Line{{Text: "내 검색 옵션", Color: cTitle, Title: true, Right: fmt.Sprintf("수치는 %d%% 이상으로 검색", cfg.Ratio), RColor: cDim}}
	for i, f := range fl {
		opts = append(opts, L(" "+num(i)+" "+f.Label, cText))
	}
	for _, s := range it.Skipped {
		opts = append(opts, L(" × 검색에 못 넣은 줄: "+s, cDim))
	}
	gmu.Lock()
	gFilters, gOpts = fl, opts
	gmu.Unlock()

	// 가격대 표: 세로 = 맞는 옵션 수, 가로 = 매물 수 / 하가 / 중가 / 고가 / 최고가
	lines = append(lines, head("가격대", "칸을 누르면 매물 보기"))
	hc := func(t string) Cell { return Cell{Text: t, Color: cDim} }
	lines = append(lines, Line{Text: "맞는 옵션", Color: cDim, Table: true, Cells: []Cell{hc("매물"), hc("하가"), hc("중가"), hc("고가"), hc("최고가")}})
	cache := map[string]listing{}
	any := false
	getListings := func(ids []string, qid string) ([]listing, error) {
		var miss []string
		for _, id := range ids {
			if _, ok := cache[id]; !ok {
				miss = append(miss, id)
			}
		}
		for len(miss) > 0 {
			c := miss
			if len(c) > 10 {
				c = c[:10]
			}
			miss = miss[len(c):]
			ls, err := fetch(c, qid, local)
			if err != nil {
				return nil, err
			}
			for _, l := range ls {
				cache[l.ID] = l
			}
		}
		var out []listing
		for _, id := range ids {
			if l, ok := cache[id]; ok {
				out = append(out, l)
				any = true
			}
		}
		return out, nil
	}
	// 한 칸: 대표 가격 하나를 적고, 누르면 그 가격대 매물들을 서브 패널에 보여 줌
	tierCell := func(title string, ls []listing, cheapest bool) Cell {
		if len(ls) == 0 {
			return Cell{Text: "—", Color: cDim}
		}
		ps := prices(ls)
		sortF(ps)
		rep := ps[len(ps)-1]
		if cheapest {
			rep = ps[0]
		}
		pr := fmtC(rep)
		return Cell{Text: pr, Color: priceColor(pr), Click: addGroup(group{title, len(ls), ls})}
	}
	type stageInfo struct {
		label  string
		k      int
		total  int
		prices []float64  // 8건 이하면 전체 가격
		q      [3]float64 // 싼 쪽에서 10%, 25%, 50% 지점 가격
		qok    [3]bool
		us     float64 // 하루 넘게 안 팔린 상점 매물 중 가장 싼 값
		usDays int
		usOK   bool
	}
	var infos []stageInfo
	stages, found := 0, 0
	for k := n; k >= 1 && stages < 3; k-- {
		// 절약 방식: 비슷한 매물이 5건 이상 모이면 더 느슨한 단계는 검색하지 않음
		if !cfg.Deep && found >= 5 {
			short := fmt.Sprintf("%d개 이상", k)
			lines = append(lines, Line{Text: short, Color: cDim, Table: true, Cells: []Cell{{Text: "검색 안 함", Color: cDim}}})
			stages++
			continue
		}
		label := fmt.Sprintf("%d개 중 %d개 이상 일치", n, k)
		short := fmt.Sprintf("%d개 이상", k)
		if k == n {
			label, short = fmt.Sprintf("%d개 모두 일치", n), fmt.Sprintf("%d개 모두", n)
		}
		status(label + " 검색 중…")
		r, err := search(it, fl, k, status)
		if err != nil {
			put(L(errText(err), cWarn))
			return
		}
		stages++
		found += r.Total
		dash := Cell{Text: "—", Color: cDim}
		rowL := Line{Text: short, Color: cText, Table: true, Cells: []Cell{{Text: countText(r.Total), Color: cGood}, dash, dash, dash, dash}}
		if r.Total == 0 || len(r.IDs) == 0 {
			rowL.Color = cDim
			rowL.Cells[0].Color = cDim
			lines = append(lines, rowL)
			continue
		}
		A := r.IDs // 싼 순서, 최대 100건
		if r.Total <= 8 || len(A) <= 8 {
			status("매물 가격 받는 중…")
			ls, err := getListings(A, r.QID)
			if err != nil {
				put(L(errText(err), cWarn))
				return
			}
			si := stageInfo{label: label, k: k, total: len(ls), prices: prices(ls)}
			si.us, si.usDays, si.usOK = unsold(ls)
			infos = append(infos, si)
			rowL.Cells[1] = tierCell(label, ls, true)
			if len(ls) > 1 {
				rowL.Cells[4] = tierCell(label, ls, false)
			}
			lines = append(lines, rowL)
			continue
		}
		// 비싼 순서 목록 D: 100건 이하면 A를 뒤집고, 넘으면 비싼 쪽을 따로 검색
		var D []string
		dq := r.QID
		if r.Total > len(A) {
			status(label + " 비싼 쪽 검색 중…")
			if rd, err := search(it, fl, k, status, true); err == nil {
				D, dq = rd.IDs, rd.QID
			}
		} else {
			for x := len(A) - 1; x >= 0; x-- {
				D = append(D, A[x])
			}
		}
		// 위쪽은 촘촘하게, 아래로 갈수록 성기게 뽑아 가격 사다리를 만듦
		var ladder []string
		picked := map[string]bool{A[0]: true}
		if len(A) > 1 {
			picked[A[1]] = true
		}
		for _, x := range []int{0, 1, 2, 3, 5, 8, 13, 21, 40, 99} {
			if x < len(D) && !picked[D[x]] {
				picked[D[x]] = true
				ladder = append(ladder, D[x])
			}
		}
		status("매물 가격 받는 중…")
		lad, err := getListings(ladder, dq)
		if err != nil {
			put(L(errText(err), cWarn))
			return
		}
		// 싼 쪽 2건과 예상 판매가용 10% · 25% · 50% 지점 매물을 한 번에 받음
		lowIDs := A
		if len(lowIDs) > 2 {
			lowIDs = lowIDs[:2]
		}
		batch := append([]string{}, lowIDs...)
		var qid [3]string
		for qi, frac := range []float64{0.10, 0.25, 0.50} {
			if idx := int(float64(r.Total) * frac); idx < len(A) {
				qid[qi] = A[idx]
				batch = append(batch, A[idx])
			}
		}
		if _, err := getListings(batch, r.QID); err != nil {
			put(L(errText(err), cWarn))
			return
		}
		low, _ := getListings(lowIDs, r.QID)
		for a := 1; a < len(lad); a++ {
			for b := a; b > 0 && lad[b].Price > lad[b-1].Price; b-- {
				lad[b], lad[b-1] = lad[b-1], lad[b]
			}
		}
		// 가격 차이로 나눔: 최고가 2건 → 그 60% 이하에서 2건(고가) → 그 40% 이하에서 2건(중가) → 가장 싼 2건(하가)
		take := func(from int, limit float64) ([]listing, int) {
			var out []listing
			x := from
			for ; x < len(lad) && len(out) < 2; x++ {
				if lad[x].Price <= limit {
					out = append(out, lad[x])
				}
			}
			return out, x
		}
		top, at := take(0, math.MaxFloat64)
		var high, mid []listing
		if len(top) > 0 {
			high, at = take(at, top[len(top)-1].Price*0.6)
		}
		if len(high) > 0 {
			mid, _ = take(at, high[len(high)-1].Price*0.4)
		}
		info := stageInfo{label: label, k: k, total: r.Total}
		info.us, info.usDays, info.usOK = unsold(low)
		for qi := range qid {
			if l, ok := cache[qid[qi]]; ok && qid[qi] != "" {
				info.q[qi], info.qok[qi] = l.Price, true
			}
		}
		infos = append(infos, info)
		rowL.Cells[1] = tierCell(label+" · 하가", low, true)
		rowL.Cells[2] = tierCell(label+" · 중가", mid, false)
		rowL.Cells[3] = tierCell(label+" · 고가", high, false)
		rowL.Cells[4] = tierCell(label+" · 최고가", top, false)
		lines = append(lines, rowL)
	}
	lines = append(lines, Line{Text: fmt.Sprintf(" 내 검색 옵션 %d개 보기", n), Color: cDim, Sep: true, Right: "▶", RColor: cDim, Click: clickOpts})
	if !any {
		lines = append(lines, L("비슷한 매물이 없습니다.", cWarn))
		put()
		return
	}

	// 예상 판매가: 내 아이템과 가장 비슷한 단계의 등록가로 어림함 (제목 바로 아래에 넣음)
	var est []Line
	if len(infos) > 0 {
		b := infos[0]
		var quick, fair, slow float64
		note, crowd := "", false
		if len(b.prices) > 0 {
			ps := append([]float64{}, b.prices...)
			sortF(ps)
			if cut := trimLow(ps); len(cut) < len(ps) {
				note = fmt.Sprintf(" ※ 지나치게 싼 매물 %d건(최저 %s)은 낚시성으로 보고 뺌", len(ps)-len(cut), fmtC(ps[0]))
				ps = cut
			}
			quick, fair, slow = ps[0]*0.8, ps[0], ps[len(ps)/2]
			if crowded(ps) {
				quick, fair, crowd = 0, ps[0]*0.8, true
			}
		} else {
			if b.qok[0] {
				quick = b.q[0]
			}
			if b.qok[1] {
				fair = b.q[1]
			}
			if b.qok[2] {
				slow = b.q[2]
			}
			// 싼 쪽 10% 지점과 25% 지점이 같은 값이면 그 가격에 매물이 몰려 있는 것
			if b.qok[0] && b.qok[1] && b.q[1] <= b.q[0]*1.01 {
				quick, fair, crowd = 0, b.q[1]*0.8, true
			}
		}
		// 오래된 매물은 시세에서 빼지만, "그 값에도 안 팔렸다"는 증거로는 씀: 가장 싼 2건만 따로 확인
		b.usOK = false
		if cfg.Seller == 0 {
			old := *it
			old.AnyAge = true
			status("안 팔린 매물 확인 중…")
			if r2, err := search(&old, fl, b.k, status); err == nil && len(r2.IDs) > 0 {
				ids := r2.IDs
				if len(ids) > 2 {
					ids = ids[:2]
				}
				if ls, err := fetch(ids, r2.QID, local); err == nil {
					b.us, b.usDays, b.usOK = unsold(ls)
				}
			}
		}
		// 내 옵션을 다 갖춘 매물이 더 싼 값에 하루 넘게 안 팔리고 있으면 그 값을 넘겨 받기 어려움
		capNote, soldNote := "", ""
		if b.usOK && (fair == 0 || b.us < fair) {
			if b.k == n {
				capNote = fmt.Sprintf(" ※ 비슷하거나 더 좋은 매물이 %s에 %d일째 안 팔림", fmtC(b.us), b.usDays)
				quick, fair, slow, crowd = 0, b.us, 0, false
			} else {
				// 옵션이 하나 덜 맞는 매물이라 내 것보다 못할 수 있음: 값은 그대로 두고 알리기만 함
				soldNote = fmt.Sprintf(" ※ 옵션 %d개 맞는 매물이 %s에 %d일째 안 팔림 · 예상가보다 낮게 봐야 함", b.k, fmtC(b.us), b.usDays)
			}
		}
		h := head("내 아이템 예상 판매가", "어림하기 어려움")
		if fair > 0 {
			h.Right = "약 " + fmtCx(fair)
			if capNote != "" {
				h.Right = fmtCx(fair) + " 이하 · 팔기 어려움"
			}
			h.RColor = priceColor(h.Right)
		}
		est = append(est, h)
		ln := Line{Color: cText, RColor: cText}
		if quick > 0 {
			ln.Text = " 빨리 팔려면 약 " + fmtCx(quick)
		}
		if slow > fair {
			ln.Right = "느긋하게 약 " + fmtC(slow)
		}
		if ln.Text != "" || ln.Right != "" {
			est = append(est, ln)
		}
		if crowd {
			est = append(est, L(crowdNote, cHead))
		}
		if capNote != "" {
			est = append(est, L(capNote, cWarn))
		}
		if soldNote != "" {
			est = append(est, L(soldNote, cWarn))
		}
		basis := fmt.Sprintf(" 기준: %s %d건의 등록가", b.label, b.total)
		if b.k < n {
			basis += " · 내 것이 옵션이 더 맞아 더 받을 수 있음"
		}
		est = append(est, L(basis, cDim))
		if note != "" {
			est = append(est, L(note, cWarn))
		}
	}
	lines = append(lines[:2:2], append(append([]Line{}, est...), lines[2:]...)...)
	if !divFresh {
		lines = append(lines, L(fmt.Sprintf("※ 디바인 환율을 못 받아 1 디바인 = %g 카오스로 계산", divRate), cDim))
	}
	gmu.Lock()
	resultCache[text] = cached{time.Now(), append([]Line{}, lines...), groups, gFilters, gItem, gOpts}
	gmu.Unlock()
	put(L("검색 범위: "+scopeText()+freshText, cDim), L(fmt.Sprintf("검색 여유: 앞으로 5분 안에 %d번", limSearch.left()), cDim))
}
