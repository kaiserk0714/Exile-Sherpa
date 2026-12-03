package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var markupRe = regexp.MustCompile(`\[([^\]|]*\|)?([^\]]*)\]`)

var (
	markRe  = regexp.MustCompile(`\s*\((implicit|crafted|fractured|enchant|scourge|crucible|고정|제작|제작된|분열|분열된|인챈트)\)\s*$`)
	resRe   = regexp.MustCompile(`^(화염|냉기|번개)( 및 (화염|냉기|번개))? 저항(력)? #%$|^#% to (Fire|Cold|Lightning)( and (Fire|Cold|Lightning))? Resistances?$`)
	allRes  = regexp.MustCompile(`^모든 원소 저항(력)? #%$|^#% to all Elemental Resistances$`)
	rangeRe = regexp.MustCompile(`\(-?\d+(?:\.\d+)?-{1,2}\d+(?:\.\d+)?\)`)
	tailRe  = regexp.MustCompile(`\s+—\s.*$`)
	tierRe  = regexp.MustCompile(`\((?:등급|단계): (\d+)\)`)
	chaosRe = regexp.MustCompile(`^카오스 저항(력)? #%$|^#% to Chaos Resistance$`)
)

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

	pk := plural(key)
	for _, g := range groups {
		if e, ok := statPl[g][pk]; ok && e.ID != "" {
			return e, true
		}
	}

	for _, g := range groups {
		if e, ok := statCh[g][pk]; ok && e.ID != "" {
			return e, true
		}
	}
	return statEntry{}, false
}

var chanceRe = regexp.MustCompile(`#%의? 확률로 |#% chance to `)

var pluralWord = map[string]string{"applies": "apply", "their": "its", "are": "is", "has": "have", "does": "do", "were": "was", "these": "this", "those": "that"}

func plural(key string) string {
	ws := strings.Fields(key)
	for i, w := range ws {
		l := strings.ToLower(w)
		if r, ok := pluralWord[l]; ok {
			l = r
		} else if len(l) > 3 && strings.HasSuffix(l, "s") && !strings.HasSuffix(l, "ss") && l[0] < 0x80 {
			l = l[:len(l)-1]
		}
		ws[i] = l
	}
	return strings.Join(ws, " ")
}

var tmplTok = regexp.MustCompile(`#|\d+(?:\.\d+)?`)

func valueBy(line, tmpl string) (float64, bool) {
	ns := numRe.FindAllString(line, -1)
	ts := tmplTok.FindAllString(tmpl, -1)
	if tmpl == "" || len(ns) == 0 || len(ns) != len(ts) {
		return lineValue(line)
	}
	sum, n := 0.0, 0
	for i, t := range ts {
		if t != "#" {
			continue
		}
		x := ns[i]
		if n > 0 {
			x = strings.TrimLeft(x, "+-")
		}
		v, _ := strconv.ParseFloat(x, 64)
		sum += v
		n++
	}
	if n == 0 {
		return 0, false
	}
	return sum / float64(n), true
}

var gemLvlMod = regexp.MustCompile(`장착된 젬에 \d+레벨|Supported by Level \d+`)

func lineValue(s string) (float64, bool) {
	ns := numRe.FindAllString(s, -1)
	if len(ns) == 0 {
		return 0, false
	}
	sum := 0.0
	for i, n := range ns {
		if i > 0 {
			n = strings.TrimLeft(n, "+-")
		}
		v, _ := strconv.ParseFloat(n, 64)
		sum += v
	}
	return sum / float64(len(ns)), true
}

func parseItem(text string) *Item {
	text = strings.ReplaceAll(text, "\r", "")
	text = strings.NewReplacer("\u200b", "", "\u200c", "", "\u200d", "", "\ufeff", "").Replace(text)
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
	advanced := strings.Contains(text, "\n{ ")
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
		ranged          bool
	}
	var mods []mod
	anyImplicitMark := false
	grpN := 0
	for si := 1; si < len(secs); si++ {
		hKind, hTag := "", ""
		hPos, hTier, hGrp := "", "", ""
		isReq := len(secs[si]) > 0 && strings.HasPrefix(secs[si][0], "요구사항")
		for _, ln := range secs[si] {
			if strings.HasPrefix(ln, "{") {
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
						if m := tierRe.FindStringSubmatch(ln); m != nil {
							hTag += " " + m[1] + "단계"
						}
					} else if hKind == "fractured" {
						hTag += " 분열"
					} else if m := tierRe.FindStringSubmatch(ln); m != nil {
						hTag += " T" + m[1]
					} else if hTag != "" {

						hTag += " 티어없음"
					}
				}
				f := strings.Fields(hTag)
				if len(f) > 0 {
					hPos = f[0]
				}
				if len(f) > 1 {
					hTier = f[1]
				}
				if hTag == "" && (strings.Contains(ln, "삿된") || strings.Contains(ln, "Foulborn")) {
					hTag = "삿된"
				}
				continue
			}
			ranged := rangeRe.MatchString(ln)
			ln = strings.TrimSpace(tailRe.ReplaceAllString(rangeRe.ReplaceAllString(ln, ""), ""))
			if ln == "" || strings.HasPrefix(ln, "(") {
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

				kv := strings.SplitN(ln, ":", 2)
				val := strings.TrimSpace(markRe.ReplaceAllString(strings.ReplaceAll(kv[1], "(augmented)", ""), ""))
				if !isReq && val != "" && kv[0] != "홈" && kv[0] != "소켓" {
					it.Props = append(it.Props, [2]string{kv[0], val})
				}
				continue
			}
			if strings.HasSuffix(ln, " 아이템") || strings.HasPrefix(ln, "타락") || ln == "분열" || ln == "동일화" {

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

				continue
			}
			if !advanced && (strings.HasSuffix(ln, ".") || strings.HasSuffix(ln, "\"")) {
				continue
			}
			mods = append(mods, mod{ln, kind, strings.TrimSpace(hTag), si, marked, hPos, hTier, hGrp, ranged})
		}
	}

	for i := 0; i+1 < len(mods); i++ {
		a, b := mods[i], mods[i+1]
		if a.grp == "" || a.grp != b.grp {
			continue
		}
		if _, ok := lookup(a.kind, norm(a.line), true); ok {
			continue
		}
		if _, ok := lookup(a.kind, norm(a.line+" "+b.line), true); ok {
			mods[i].line = a.line + " " + b.line
			mods = append(mods[:i+1], mods[i+2:]...)
		}
	}
	if it.Class == "시신" {

		for i := range mods {
			mods[i].kind, mods[i].marked = "implicit", true
		}
		anyImplicitMark = true
	} else if !advanced && len(statMap) > 0 {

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

	setDPS(it)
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
	var tLife, tEle, tChaos float64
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

		for id, mult := range pseudoOf(key) {
			switch id {
			case pkLife:
				tLife += v * mult
			case pkEle:
				tEle += v * mult
			case pkChaos:
				tChaos += v * mult
			}
		}
		e, ok := lookup(m.kind, key, local)
		neg := false
		if !ok {
			for _, p := range [][2]string{{"감소", "증가"}, {"증가", "감소"}, {"reduced", "increased"}, {"increased", "reduced"}} {
				if strings.Contains(key, p[0]) {
					if e, ok = lookup(m.kind, strings.Replace(key, p[0], p[1], 1), local); ok {
						neg = true
						break
					}
				}
			}
		}
		if !ok {
			it.Skipped = append(it.Skipped, m.line)
			it.Mods = append(it.Mods, mm)
			continue
		}
		if tv, ok := valueBy(m.line, e.Tmpl); ok && !neg {
			v, hasV = tv, true
			mm.V, mm.HasV = tv, true
		}
		mm.Keys = []string{keyOf(e.ID)}
		noteTier(keyOf(e.ID), m.kind, m.tier)
		it.Mods = append(it.Mods, mm)
		f := Filter{ID: e.ID, Label: m.line, Key: keyOf(e.ID), Short: key, Grp: m.grp, Kind: m.kind}
		if strings.HasPrefix(m.tier, "T") {
			f.Tier, _ = strconv.Atoi(m.tier[1:])
		}
		if m.tag != "" {
			f.Label = "[" + m.tag + "] " + m.line
		}
		if e.HasHash && hasV && v > 0 && !neg {
			f.Min, f.HasV, f.V = math.Floor(v*ratio()), true, v
			if gemLvlMod.MatchString(m.line) {
				f.Min = v
			}

			if v < 10 && v == math.Floor(v) {
				f.Min = v
			}

			if it.Rarity == "고유" && !m.ranged && strings.Contains(text, "{ ") {
				f.Min = v
			}
		}

		it.Filters = append(it.Filters, f)
	}
	it.Life, it.Ele, it.Chaos = tLife, tEle, tChaos
	return it
}
