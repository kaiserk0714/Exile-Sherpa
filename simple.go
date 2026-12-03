package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 장비가 아닌 아이템(화폐·조각·점술 카드·젬·지도·기타)의 시세 검색

var (
	staticIDs = map[string]string{}  // 게임에 보이는 이름 → 거래소 대량 거래 번호
	ninjaCur  = map[string]float64{} // poe.ninja 화폐 시세 (번호 → 카오스)
	ninjaAt   time.Time              // 시세를 마지막으로 받은 때
	ninjaMu   sync.Mutex
)

// 화폐 말고도 poe.ninja가 시세를 주는 중첩 아이템 종류
var ninjaTypes = []string{"Fragment", "Omen", "Tattoo", "Oil", "Essence", "Fossil", "Resonator", "DeliriumOrb", "Runegraft", "AllflameEmber", "Artifact", "Astrolabe", "DivinationCard", "EnshroudingCrystal"}

func loadNinjaExtra() {
	add := map[string]float64{}
	for _, t := range ninjaTypes {
		b, err := doReq("GET", "https://poe.ninja/poe1/api/economy/exchange/current/overview?league="+url.QueryEscape(league)+"&type="+t, nil, nil)
		if err != nil {
			logf("ninja %s: %v", t, err)
			continue
		}
		var d struct {
			Lines []struct {
				ID string  `json:"id"`
				V  float64 `json:"primaryValue"`
			} `json:"lines"`
		}
		if json.Unmarshal(b, &d) != nil {
			continue
		}
		for _, l := range d.Lines {
			if l.V > 0 {
				add[l.ID] = l.V
			}
		}
	}
	ninjaMu.Lock()
	m := map[string]float64{}
	for k, v := range ninjaCur {
		m[k] = v
	}
	for k, v := range add {
		if _, ok := m[k]; !ok {
			m[k] = v
		}
	}
	ninjaCur = m
	ninjaAt = time.Now()
	ninjaMu.Unlock()
	logf("ninja prices %d", len(m))
}

func ninjaPrice(id string) float64 {
	ninjaMu.Lock()
	defer ninjaMu.Unlock()
	return ninjaCur[id]
}

// 소수 둘째 자리까지 (작은 값은 셋째 자리까지)
func g2(v float64) string {
	switch {
	case v >= 100:
		return comma(int(math.Round(v)))
	case v >= 10:
		return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64)
	case v >= 0.1:
		return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
	}
	return strconv.FormatFloat(math.Round(v*10000)/10000, 'f', -1, 64)
}

// 대량 거래에 쓰는 아이템 목록 (화폐, 조각, 점술 카드, 정수, 성유 등)
func loadStatic() {
	cache := cacheFile("static-cache.json")
	var raw []byte
	if st, err := os.Stat(cache); err == nil && time.Since(st.ModTime()) < 24*time.Hour {
		raw, _ = os.ReadFile(cache)
	}
	if raw == nil {
		b, err := doReq("GET", host+"/api/trade/data/static", nil, nil)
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
				ID   string `json:"id"`
				Text string `json:"text"`
			} `json:"entries"`
		} `json:"result"`
	}
	if raw == nil || json.Unmarshal(raw, &d) != nil {
		return
	}
	m := map[string]string{}
	for _, g := range d.Result {
		for _, e := range g.Entries {
			if e.ID != "" && e.Text != "" {
				if _, dup := m[e.Text]; !dup {
					m[e.Text] = e.ID
				}
			}
		}
	}
	staticIDs = m
	logf("static items %d", len(m))
}

var (
	tierNameRe = regexp.MustCompile(`\((\d+)등급\)|\(Tier (\d+)\)`)
	intRe      = regexp.MustCompile(`-?\d+`)
)

// 한글 이름 → 영어판에서 쓰는 이름
var propEn = map[string]string{"레벨": "Level", "퀄리티": "Quality", "중첩 개수": "Stack Size"}

func propInt(it *Item, name string) (int, bool) {
	for _, p := range it.Props {
		if p[0] == name || (propEn[name] != "" && p[0] == propEn[name]) {
			if m := intRe.FindString(p[1]); m != "" {
				n, _ := strconv.Atoi(m)
				return n, true
			}
		}
	}
	return 0, false
}

// 이름과 기본 조건만으로 검색할 아이템인지, 어떤 종류인지
func simpleKind(it *Item) string {
	switch {
	case it.Class == "시신":
		return "" // 따로 처리
	case staticIDs[it.Full] != "" && it.Rarity != "고유":
		return "exchange"
	case strings.Contains(it.Class, "젬"):
		return "gem"
	case it.Class == "지도" && it.Rarity != "고유":
		return "map"
	case it.Rarity != "희귀" && it.Rarity != "마법" && it.Rarity != "고유":
		return "type"
	}
	return ""
}

type exOffer struct {
	Unit    float64 // 1개당 카오스
	Stock   int
	Account string
	Online  bool
	Pay     string // "160 카오스 → 1개" 같은 원래 등록 표기
}

// 대량 거래 검색: want 1종을 have(chaos/divine)로 사는 등록 목록
func exchange(want, have string, status func(string)) ([]exOffer, int, error) {
	if w := limExch.wait(); w > 15*time.Second {
		return nil, 0, &waitErr{w}
	} else if w > 0 {
		status(fmt.Sprintf("요청 제한 때문에 %d초 기다리는 중…", int(w.Seconds())+1))
		time.Sleep(w)
	}
	body, _ := json.Marshal(map[string]any{
		"query":  map[string]any{"status": map[string]any{"option": "online"}, "have": []string{have}, "want": []string{want}},
		"sort":   map[string]any{"have": "asc"},
		"engine": "new",
	})
	b, err := doReq("POST", host+"/api/trade/exchange/"+league, body, limExch)
	if err != nil {
		return nil, 0, err
	}
	var d struct {
		Total  int `json:"total"`
		Result map[string]struct {
			Listing struct {
				Account struct {
					Name   string          `json:"name"`
					Online json.RawMessage `json:"online"`
				} `json:"account"`
				Offers []struct {
					Exchange struct {
						Currency string  `json:"currency"`
						Amount   float64 `json:"amount"`
					} `json:"exchange"`
					Item struct {
						Amount float64 `json:"amount"`
						Stock  int     `json:"stock"`
					} `json:"item"`
				} `json:"offers"`
			} `json:"listing"`
		} `json:"result"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, 0, err
	}
	var out []exOffer
	for _, r := range d.Result {
		for _, o := range r.Listing.Offers {
			c, ok := toChaos(o.Exchange.Amount, o.Exchange.Currency)
			if !ok || o.Item.Amount <= 0 {
				continue
			}
			if mine(r.Listing.Account.Name) {
				continue
			}
			cur := map[string]string{"chaos": "카오스", "divine": "디바인"}[o.Exchange.Currency]
			out = append(out, exOffer{
				Unit:    c / o.Item.Amount,
				Stock:   o.Item.Stock,
				Account: r.Listing.Account.Name,
				Online:  len(r.Listing.Account.Online) > 0 && r.Listing.Account.Online[0] == '{',
				Pay:     fmt.Sprintf("%s %s → %s개", g1(o.Exchange.Amount), cur, g1(o.Item.Amount)),
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Unit < out[j].Unit })
	return out, d.Total, nil
}

type variant struct {
	label string
	misc  map[string]any
	mapf  map[string]any
	ilvl  int
}

func simpleCheck(it *Item, kind, text, title string, lines []Line, show func([]Line)) {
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
	finish := func() {
		gmu.Lock()
		c := cached{time.Now(), append([]Line{}, lines...), groups, gFilters, it, gOpts}
		gmu.Unlock()
		resultCache[text] = c
		put()
	}

	if kind == "exchange" {
		id := staticIDs[it.Full]
		if time.Since(ninjaAt) > 30*time.Minute {
			status("시세 받는 중…")
			loadDivine()
			loadNinjaExtra()
		}
		unit, src := 0.0, ""
		if v := ninjaPrice(id); v > 0 {
			unit, src = v, "poe.ninja 시세 (게임 내 화폐 거래소 기준)"
		} else {
			// poe.ninja에 없는 아이템: 거래소 대량 거래의 싼 등록가로 대신함
			status("대량 거래 검색 중…")
			var all []exOffer
			// 키 한 번에 요청 한 번: 카오스로 사는 등록만 봄 (카오스 자체는 디바인으로)
			haves := []string{"chaos"}
			if id == "chaos" {
				haves = []string{"divine"}
			}
			for _, have := range haves {
				of, _, err := exchange(id, have, status)
				if err != nil {
					put(L(errText(err), cWarn))
					return
				}
				all = append(all, of...)
			}
			var ps []float64
			for _, o := range all {
				ps = append(ps, o.Unit)
			}
			sortF(ps)
			ps = trimLow(ps)
			if len(ps) > 0 {
				unit, src = ps[0], "거래소 대량 거래 최저 등록가 (창고 등록, 접속 중인 판매자)"
				if len(ps) >= 3 {
					unit = ps[2]
					src = "거래소 대량 거래에서 세 번째로 싼 등록가 (창고 등록, 접속 중인 판매자)"
				}
			}
		}
		lines = append(lines, head("현재 시세", ""))
		if unit <= 0 {
			lines = append(lines, L(" 시세를 찾지 못했습니다.", cDim))
			finish()
			return
		}
		// 1디바인이 안 되는 것은 카오스로만, 1디바인 이상은 디바인과 카오스를 같이 적음
		price := func(v float64) string {
			if divRate > 0 && v >= divRate && id != "divine" {
				return g2(v/divRate) + " 디바인 (" + g2(v) + " 카오스)"
			}
			r := g2(v) + " 카오스"
			if v < 0.1 {
				r += " (1 카오스로 " + g2(1/v) + "개)"
			}
			return r
		}
		pr := price(unit)
		lines = append(lines, Line{Text: " 1개", Color: cText, Right: pr, RColor: priceColor(pr)})
		if n, ok := propInt(it, "중첩 개수"); ok && n > 1 {
			tp := price(unit * float64(n))
			lines = append(lines, Line{Text: fmt.Sprintf(" 들고 있는 %s개", comma(n)), Color: cText, Right: tp, RColor: priceColor(tp)})
		}
		lines = append(lines, L(src, cDim))
		finish()
		return
	}

	// 이름으로 찾는 아이템: 종류별로 조건을 다르게 검
	it.Simple = true
	it.Base = it.Full
	if a, ok := altItems[it.Full]; ok {
		it.Base, it.Disc = a[0], a[1]
	} else if !baseNames[it.Full] {
		if b := resolveBase(it.Full); b != "" {
			it.Base = b
		}
	}
	var vs []variant
	switch kind {
	case "gem":
		lvl, _ := propInt(it, "레벨")
		q, _ := propInt(it, "퀄리티")
		cor := "false"
		ct := "타락 아님"
		if it.Corrupted {
			cor, ct = "true", "타락"
		}
		m := map[string]any{"corrupted": map[string]any{"option": cor}}
		lb := ct
		if lvl > 0 {
			m["gem_level"] = map[string]any{"min": lvl}
			lb = fmt.Sprintf("레벨 %d 이상 · ", lvl) + lb
		}
		if q > 0 {
			m["quality"] = map[string]any{"min": q}
			lb = strings.Replace(lb, " · "+ct, fmt.Sprintf(" · 퀄리티 %d 이상 · %s", q, ct), 1)
		}
		vs = append(vs, variant{label: lb, misc: m})
		vs = append(vs, variant{label: "레벨·퀄리티 무관"})
	case "map":
		it.Base, it.Disc = "지도", "map"
		if cfg.Server == 1 {
			it.Base = "Map"
		}
		tierN, okT := 0, false
		if m := tierNameRe.FindStringSubmatch(it.Full); m != nil {
			tierN, _ = strconv.Atoi(m[1] + m[2])
			okT = true
		} else if n, ok := propInt(it, "Map Tier"); ok {
			tierN, okT = n, true
		}
		if t := tierN; okT {
			vs = append(vs, variant{label: fmt.Sprintf("%d등급 지도", t), mapf: map[string]any{"map_tier": map[string]any{"min": t, "max": t}}})
		} else {
			vs = append(vs, variant{label: "같은 지도"})
		}
	default:
		vs = append(vs, variant{label: "같은 아이템"})
	}

	status("검색 중…")
	lines = append(lines, head("같은 아이템", "줄을 누르면 매물 보기"))
	var base []listing
	note := ""
	for i, v := range vs {
		if i > 0 {
			put(L(v.label+" 검색 중…", cDim))
		}
		it.MiscF, it.MapF, it.MinIlvl = v.misc, v.mapf, v.ilvl
		r, err := search(it, nil, 0, status)
		if err != nil {
			if he, ok := err.(*httpErr); ok && he.Status == 400 {
				lines = append(lines, L(" 거래소가 이 아이템 이름을 알아보지 못했습니다: "+it.Base, cWarn))
				lines = append(lines, L(" overlay-log.txt를 보내 주시면 맞춰 넣겠습니다.", cDim))
				put()
				return
			}
			put(L(errText(err), cWarn))
			return
		}
		if r.Total == 0 {
			lines = append(lines, Line{Text: " " + v.label, Color: cText, Right: "매물 없음", RColor: cDim})
			continue
		}
		ids := r.IDs
		if len(ids) > 10 {
			ids = ids[:10]
		}
		ls, err := fetch(ids, r.QID, false)
		if err != nil {
			put(L(errText(err), cWarn))
			return
		}
		ln := Line{Text: " " + v.label + " · 매물 " + countText(r.Total), Color: cText}
		if len(ls) > 0 {
			ln.Right = rangeText(prices(ls)) + "  ▶"
			ln.RColor = priceColor(ln.Right)
			ln.Click = addGroup(group{title + " · " + v.label, r.Total, ls})
			if base == nil {
				base, note = ls, " "+v.label+" 매물의 등록가 기준"
			}
		}
		lines = append(lines, ln)
	}
	if len(base) > 0 {
		ps := prices(base)
		sortF(ps)
		ps = trimLow(ps)
		lines = append(lines, head("예상 판매가", "등록가 기준 어림값"))
		lines = append(lines, quickLines(ps)...)
		if len(ps) >= 3 && ps[2] > ps[0] {
			f := "약 " + fmtCx(ps[2])
			lines = append(lines, Line{Text: " 적정가 (세 번째로 싼 매물)", Color: cText, Right: f, RColor: priceColor(f)})
		}
		lines = append(lines, L(note, cDim))
	}
	lines = append(lines, L("검색 범위: "+scopeText()+freshText, cDim))
	finish()
}
