package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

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
	gOpts    []Line
)

const clickOpts = 9000

func mergeMods(ms []Mod) []Mod {
	var out []Mod
	at := map[string]int{}
	for _, m := range ms {
		if m.Pos == "고정" {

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

const pageSize = 2

func firstNum(s string) (float64, bool) {
	m := numRe.FindString(s)
	if m == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimPrefix(m, "+"), 64)
	return v, err == nil
}

func cmpCell(text string, mine, theirs float64, ok bool) Cell {
	switch {
	case !ok || mine == theirs:
		return Cell{Text: text, Color: cText}
	case theirs > mine:
		return Cell{Text: text + " ▲", Color: cGood}
	}
	return Cell{Text: text + " ▼", Color: cWarn}
}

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

	var hc, sc []Cell
	for i, l := range page {
		p := fmtCx(l.Price)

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

	modCell := func(m Mod, mine *Mod) Cell {
		c := Cell{Text: nums(m) + m.Text, Tag: m.Tag, Color: cText}
		if mine != nil {
			switch {
			case mine.NKey != m.NKey:
				c.Color = cPlus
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
