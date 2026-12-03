package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func simpleSteps(it *Item, kind string) []*step {
	it.Simple = true
	it.Base = it.Full
	if a, ok := altItems[it.Full]; ok {
		it.Base, it.Disc = a[0], a[1]
	} else if !baseNames[it.Full] {
		if b := resolveBase(it.Full); b != "" {
			it.Base = b
		}
	}
	var out []*step
	add := func(label string, misc, mapf map[string]any) {
		c := cloneItem(it)
		c.MiscF, c.MapF = misc, mapf
		out = append(out, &step{label: label, it: c})
	}
	switch kind {
	case "gem":
		lvl, _ := propInt(it, "레벨")
		q, _ := propInt(it, "퀄리티")
		cor, ct := "false", "타락 아님"
		if it.Corrupted {
			cor, ct = "true", "타락"
		}
		m := map[string]any{"corrupted": map[string]any{"option": cor}}
		lb := ct
		if q > 0 {
			m["quality"] = map[string]any{"min": q}
			lb = fmt.Sprintf("퀄리티 %d 이상 · ", q) + lb
		}
		if lvl > 0 {
			m["gem_level"] = map[string]any{"min": lvl}
			lb = fmt.Sprintf("레벨 %d 이상 · ", lvl) + lb
		}
		add(lb, m, nil)
		add("레벨·퀄리티 무관", nil, nil)
	case "map":
		it.Base, it.Disc = "지도", "map"
		if cfg.Server == 1 {
			it.Base = "Map"
		}
		tier, ok := 0, false
		if m := tierNameRe.FindStringSubmatch(it.Full); m != nil {
			tier, _ = strconv.Atoi(m[1] + m[2])
			ok = true
		} else if n, ok2 := propInt(it, "Map Tier"); ok2 {
			tier, ok = n, true
		}
		if ok {
			add(fmt.Sprintf("%d등급 지도", tier), nil, map[string]any{"map_tier": map[string]any{"min": tier, "max": tier}})
		} else {
			add("같은 지도", nil, nil)
		}
	default:
		add("같은 아이템", nil, nil)
	}
	return out
}

var (
	tierNameRe = regexp.MustCompile(`\((\d+)등급\)|\(Tier (\d+)\)`)
	intRe      = regexp.MustCompile(`-?\d+`)
)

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

func simpleKind(it *Item) string {
	switch {
	case it.Class == "시신":
		return ""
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
			saveNinja()
		}
		unit, src := 0.0, ""
		if v := ninjaPrice(id); v > 0 {
			unit, src = v, "poe.ninja 시세 (게임 내 화폐 거래소 기준)"
		} else {

			status("대량 거래 검색 중…")
			var all []exOffer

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
				lines = append(lines, L(" cache 폴더의 log.txt를 보내 주시면 맞춰 넣겠습니다.", cDim))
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
