package main

import (
	"time"
)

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

type combo struct {
	Mask  uint32
	Items []listing
}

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

func crowded(ps []float64) bool {
	n := 0
	for _, p := range ps {
		if p <= ps[0]*1.01 {
			n++
		}
	}
	return n >= 3
}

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
