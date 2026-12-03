package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// 검색 진행 방식: 키(또는 줄 누름) 한 번 = 검색 한 번 + 가장 싼 10건의 가격 받기 한 번.
// 단축키를 누르면 첫 줄만 진행하고, 다음 단계·안 팔린 매물 확인은 사용자가 그 줄을 누를 때만 나감.

const (
	stepBase   = 5000 // 진행 줄의 누름 번호: stepBase + 줄 번호
	optBase    = 6000 // 검색 옵션 체크 줄: optBase + 옵션 번호
	clickAgain = 6900 // "바꾼 옵션으로 다시 검색" 줄
)

type step struct {
	label string
	it    *Item
	fl    []Filter
	k     int
	old   bool // 하루 넘게 안 팔린 매물 확인용 줄
	state int  // 0 대기, 1 요청 중, 2 검색됨, 3 가격 받음
	total int
	ids   []string
	qid   string
	ls    []listing
	msg   string // 대기 상태에서 보여 줄 안내나 오류
	grp   int    // 가격을 받은 뒤의 묶음 번호 (서브 패널)
}

type session struct {
	at      time.Time
	it      *Item
	head    []Line
	steps   []*step
	local   bool
	n       int      // 내 검색 옵션 수 (희귀 장비)
	all     []Filter // 고를 수 있는 검색 옵션 전체
	sel     []bool   // 지금 체크된 옵션
	used    []bool   // 마지막 검색에 쓴 옵션
	min     []string // 옵션별 최소 수치 칸의 글자 ("" = 조건 없음)
	max     []string // 옵션별 최대 수치 칸의 글자
	usedV   string   // 마지막 검색에 쓴 수치들
	edit    int      // 입력 중인 옵션 번호 (-1 = 없음)
	editBox int      // 1 최소, 2 최대
	editBuf string
	groups  []group
	filters []Filter
	opts    []Line
}

var (
	sessions = map[string]*session{}
	curS     *session
)

func (s *session) activate() {
	gmu.Lock()
	groups, gFilters, gItem, gOpts = s.groups, s.filters, s.it, s.opts
	gmu.Unlock()
	curS = s
}

func head2(t, r string) Line {
	return Line{Text: t, Color: cHead, Bold: true, Sep: true, Right: r, RColor: cDim}
}

// 지금 상태를 화면 줄로 만듦
func (s *session) lines() []Line {
	out := append([]Line{}, s.head...)
	// 예상 판매가: 가격을 받은 줄 중 옵션이 가장 많이 맞는 것의 최저가 기준
	var base, old *step
	for _, st := range s.steps {
		if st.state != 3 {
			continue
		}
		if st.old {
			old = st
		} else if base == nil && len(st.ls) > 0 {
			base = st
		}
	}
	if base != nil {
		ps := prices(base.ls)
		sortF(ps)
		ps = trimLow(ps)
		low := ps[0]
		sell, crowd := low, crowded(ps)
		if crowd {
			sell = low * 0.8
		}
		capNote := ""
		if old != nil {
			if us, days, ok := unsold(old.ls); ok && us <= sell {
				sell = us
				capNote = fmt.Sprintf(" ※ 비슷하거나 더 좋은 매물이 %s에 %d일째 안 팔림", fmtC(us), days)
			}
		}
		h := head2("내 아이템 예상 판매가", "")
		h.Right = "약 " + fmtCx(sell)
		if capNote != "" {
			h.Right = fmtCx(sell) + " 이하 · 팔기 어려움"
		}
		h.RColor = priceColor(h.Right)
		out = append(out, h)
		lp := fmtCx(low)
		out = append(out, Line{Text: " 내 옵션 기준 최저가", Color: cText, Right: lp, RColor: priceColor(lp)})
		if len(ps) >= 3 && ps[2] > ps[0] {
			f := fmtCx(ps[2])
			out = append(out, Line{Text: " 세 번째로 싼 매물", Color: cText, Right: f, RColor: priceColor(f)})
		}
		basis := fmt.Sprintf(" 기준: %s · 싼 %d건", base.label, len(base.ls))
		if s.n > 0 && base.k < s.n {
			basis += " · 내 것이 옵션이 더 맞아 더 받을 수 있음"
		}
		out = append(out, L(basis, cDim))
		if crowd && capNote == "" {
			out = append(out, L(crowdNote, cHead))
		}
		if capNote != "" {
			out = append(out, L(capNote, cWarn))
		}
	}
	out = append(out, head2("내 옵션 기준 매물", "줄을 누르면 검색하고 최저가를 받음"))
	for i, st := range s.steps {
		ln := Line{Text: " " + st.label, Color: cText, RColor: cHead, Click: stepBase + i}
		switch st.state {
		case 0:
			ln.Right = "눌러서 검색 ▶"
			if st.msg != "" {
				ln.Right, ln.RColor = st.msg, cWarn
			}
			if st.old {
				ln.Color = cDim
			}
		case 1:
			ln.Right, ln.RColor, ln.Click = "요청 중…", cDim, 0
			if st.msg != "" {
				ln.Right = st.msg
			}
		case 2:
			if st.total == 0 {
				ln.Right, ln.RColor, ln.Click = "매물 없음", cDim, 0
			} else {
				ln.Right = "매물 " + countText(st.total) + " · 눌러서 가격 받기 ▶"
			}
		case 3:
			ln.Click = st.grp
			if st.old {
				if us, days, ok := unsold(st.ls); ok {
					ln.Right, ln.RColor = fmt.Sprintf("%s에 %d일째 안 팔림 ▶", fmtC(us), days), cWarn
				} else {
					ln.Right, ln.RColor = "오래 안 팔린 매물 없음 ▶", cDim
				}
			} else if len(st.ls) == 0 {
				ln.Right, ln.RColor, ln.Click = "매물 없음", cDim, 0
			} else {
				ps := prices(st.ls)
				sortF(ps)
				ln.Right = fmt.Sprintf("최저 %s · 싼 %d건 보기 ▶", fmtC(ps[0]), len(st.ls))
				ln.RColor = priceColor(ln.Right)
			}
		}
		out = append(out, ln)
	}
	if len(s.all) > 0 {
		on := 0
		for _, v := range s.sel {
			if v {
				on++
			}
		}
		out = append(out, head2("검색 옵션", fmt.Sprintf("%d개 중 %d개 선택 · 눌러서 켜고 끔", len(s.all), on)))
		for i, fl := range s.all {
			label := searchNote.ReplaceAllString(fl.Label, "")
			ln := Line{Text: " □ " + label, Color: cDim, Click: optBase + i}
			if s.sel[i] {
				ln.Text, ln.Color = " ■ "+label, cText
			}
			if fl.HasV { // 수치가 있는 옵션: 최소 ~ 최대 칸
				ln.Boxes = []string{s.min[i], s.max[i]}
				if s.edit == i {
					ln.Boxes[s.editBox-1] = s.editBuf + "|"
					ln.BoxSel = s.editBox
				}
			}
			out = append(out, ln)
		}
		switch {
		case on == 0:
			out = append(out, L(" 옵션을 하나 이상 체크하면 검색할 수 있습니다", cDim))
		case s.changed():
			out = append(out, Line{Text: " 체크한 옵션으로 검색", Color: cHead, Bold: true, Right: "▶", RColor: cHead, Click: clickAgain})
		}
		for _, sk := range s.it.Skipped {
			out = append(out, L(" × 검색에 못 넣은 줄: "+sk, cDim))
		}
	}
	if !divFresh {
		out = append(out, L(fmt.Sprintf("※ 디바인 환율을 못 받아 1 디바인 = %g 카오스로 계산", divRate), cDim))
	}
	out = append(out, L("검색 범위: "+scopeText()+freshText, cDim), L(fmt.Sprintf("검색 여유: 앞으로 5분 안에 %d번", limSearch.left()), cDim))
	return out
}

// 줄 하나를 한 단계 진행: 거래소 요청은 정확히 한 번. 가격을 받았으면 그 묶음 번호를 돌려줌
func (s *session) advance(i int, show func([]Line)) int {
	if i < 0 || i >= len(s.steps) {
		return 0
	}
	st := s.steps[i]
	prev := st.state
	status := func(m string) {
		st.msg = m
		show(s.lines())
	}
	switch prev {
	case 0:
		st.state, st.msg = 1, ""
		show(s.lines())
		r, err := search(st.it, st.fl, st.k, status)
		st.msg = ""
		if err != nil {
			st.state = 0
			st.msg = errText(err)
			if he, ok := err.(*httpErr); ok && he.Status == 400 && st.it.Rarity == "고유" && st.it.Name != "" && !st.it.NoType {
				// 거래소가 베이스 이름을 못 알아봄: 다음에 누르면 아이템 이름만으로 검색
				st.it.NoType = true
				st.msg = "이름만으로 다시 검색 ▶"
			}
			show(s.lines())
			return 0
		}
		st.state, st.total, st.ids, st.qid = 2, r.Total, r.IDs, r.QID
	case 2:
		if st.total == 0 || len(st.ids) == 0 {
			return 0
		}
		st.state = 1
		show(s.lines())
		ids := st.ids
		if len(ids) > 10 {
			ids = ids[:10]
		}
		ls, err := fetch(ids, st.qid, s.local)
		if err != nil {
			st.state, st.msg = 2, ""
			show(append(s.lines(), L(errText(err), cWarn)))
			return 0
		}
		st.ls, st.state = ls, 3
		title := st.label
		if !st.old {
			title += " · 싼 매물"
		}
		gmu.Lock()
		groups = append(groups, group{title, st.total, ls})
		st.grp = len(groups)
		s.groups = groups
		gmu.Unlock()
	}
	show(s.lines())
	if st.state == 3 && len(st.ls) > 0 {
		return st.grp
	}
	return 0
}

var searchNote = regexp.MustCompile(` \(검색 [^)]*\)$`)

func numText(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// 숫자 칸 입력 시작. 다른 칸을 입력 중이었으면 그 값은 확정
func (s *session) editStart(i, box int) {
	s.editCommit()
	if i < 0 || i >= len(s.all) || !s.all[i].HasV {
		return
	}
	s.edit, s.editBox, s.editBuf = i, box, ""
}

// 입력 확정. clear가 아니면 아무것도 안 적은 칸은 원래 값을 그대로 둠 (Enter로 확정할 때만 비움)
func (s *session) editCommit(clear ...bool) {
	if s.edit < 0 {
		return
	}
	if s.editBuf == "" && len(clear) == 0 {
		s.edit = -1
		return
	}
	v := strings.TrimSuffix(s.editBuf, ".")
	if s.editBox == 1 {
		s.min[s.edit] = v
	} else {
		s.max[s.edit] = v
	}
	if v != "" {
		s.sel[s.edit] = true // 수치를 적은 옵션은 검색에 넣음
	}
	s.edit = -1
}

// 입력 중 키: 숫자, '.', 'B' 지우기, 'E' 확정, 'X' 취소
func (s *session) editKey(k byte) {
	if s.edit < 0 {
		return
	}
	switch {
	case k >= '0' && k <= '9':
		if len(s.editBuf) < 7 {
			s.editBuf += string(k)
		}
	case k == '.':
		if !strings.Contains(s.editBuf, ".") && len(s.editBuf) < 6 {
			s.editBuf += "."
		}
	case k == 'B':
		if len(s.editBuf) > 0 {
			s.editBuf = s.editBuf[:len(s.editBuf)-1]
		}
	case k == 'E':
		s.editCommit(true)
	case k == 'X':
		s.edit = -1
	}
}

func (s *session) values() string { return strings.Join(s.min, ",") + "|" + strings.Join(s.max, ",") }

// 체크나 수치가 마지막 검색과 달라졌는지
func (s *session) changed() bool {
	if s.used == nil || s.usedV != s.values() {
		return true
	}
	for i := range s.sel {
		if s.sel[i] != s.used[i] {
			return true
		}
	}
	return false
}

// 체크된 옵션으로 검색 줄들을 새로 만듦
func (s *session) buildSteps() {
	s.editCommit()
	var fl []Filter
	fmax := map[string]float64{}
	for i, f := range s.all {
		if !s.sel[i] {
			continue
		}
		if f.HasV { // 칸에 적힌 수치로 검색: 최소가 비어 있으면 최소 조건 없음
			if v, err := strconv.ParseFloat(s.min[i], 64); err == nil {
				f.Min = v
			} else {
				f.HasV = false
			}
			if v, err := strconv.ParseFloat(s.max[i], 64); err == nil {
				fmax[f.Key] = v
			}
		}
		fl = append(fl, f)
	}
	s.it.FMax = fmax
	s.used = append([]bool{}, s.sel...)
	s.usedV = s.values()
	s.filters = fl
	s.steps = nil
	if len(fl) == 0 {
		return
	}
	label := fmt.Sprintf("선택한 옵션 %d개 모두 일치", len(fl))
	s.steps = append(s.steps, &step{label: label, it: cloneItem(s.it), fl: fl, k: len(fl)})
	if cfg.Seller == 0 {
		c := cloneItem(s.it)
		c.AnyAge = true
		s.steps = append(s.steps, &step{label: "하루 넘게 안 팔린 매물 확인", it: c, fl: fl, k: len(fl), old: true})
	}
	gmu.Lock()
	gFilters = fl
	gmu.Unlock()
}

// 단축키를 눌렀을 때 자동으로 체크할 옵션인지: 설정한 등급 이하만, 분열은 항상, 고정·제작은 제외
func autoPick(it *Item, f Filter) bool {
	switch it.FKind[f.Key] {
	case "fractured":
		return true
	case "implicit", "crafted":
		return false
	}
	t := it.FTier[f.Key]
	if t == 0 { // 등급을 모르는 옵션(고유 아이템 등)은 체크
		return true
	}
	return cfg.AutoTier >= 99 || t <= cfg.AutoTier
}

// 옵션 체크 줄이나 다시 검색 줄을 눌렀을 때. 처리했으면 true, 펼칠 묶음 번호를 함께 돌려줌
func flowClick(c int, show func([]Line)) (int, bool) {
	s := curS
	if s == nil {
		return 0, false
	}
	switch {
	case c >= optBase && c < optBase+len(s.all):
		s.editCommit()
		s.sel[c-optBase] = !s.sel[c-optBase] // 체크만 바꿈: 거래소 요청 없음
		show(s.lines())
		return 0, true
	case c == clickAgain:
		s.buildSteps()
		if len(s.steps) == 0 {
			show(s.lines())
			return 0, true
		}
		s.run(0, show)
		return 0, true
	case c >= stepBase && c < stepBase+100:
		return s.run(c-stepBase, show), true
	}
	return 0, false
}

// 화면에서 진행 줄을 눌렀을 때
func stepClick(i int, show func([]Line)) int {
	s := curS
	if s == nil {
		return 0
	}
	return s.run(i, show)
}

// 한 줄을 끝까지: 검색 한 번, 매물이 있으면 이어서 가장 싼 10건의 가격 받기 한 번
func (s *session) run(i int, show func([]Line)) int {
	if i < 0 || i >= len(s.steps) {
		return 0
	}
	g := s.advance(i, show)
	if st := s.steps[i]; g == 0 && st.state == 2 && st.total > 0 {
		g = s.advance(i, show)
	}
	return g
}

func cloneItem(it *Item) *Item {
	c := *it
	return &c
}

// 젬·지도 등 이름으로 찾는 아이템의 검색 조건들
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

// 단축키를 눌렀을 때: 아이템을 읽고 첫 줄의 검색 한 번만 보냄
func priceCheck(text string, show func([]Line)) {
	if s, ok := sessions[text]; ok && time.Since(s.at) < cacheFor && s.at.After(cacheBust) {
		s.activate()
		note := L(fmt.Sprintf("※ %d분 전에 검색한 결과 (같은 아이템은 10분 동안 다시 검색하지 않음)", int(time.Since(s.at).Minutes())), cDim)
		show(append(s.lines(), note))
		return
	}
	for k, s := range sessions {
		if time.Since(s.at) >= cacheFor {
			delete(sessions, k)
		}
	}
	curS = nil
	gmu.Lock()
	groups, gFilters, gItem, gOpts = nil, nil, nil, nil
	gmu.Unlock()
	it := parseItem(text)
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
	head := []Line{{Text: title, Color: cTitle, Title: true}, subLine}
	fail := func(msg string) { show(append(append([]Line{}, head...), L(msg, cWarn))) }
	if statsErr != nil || league == "" {
		fail("거래소 기본 자료를 받지 못했습니다. 프로그램을 다시 켜 주세요.")
		return
	}
	if it.Unidentified {
		fail("미확인 아이템은 옵션을 알 수 없어 검색하지 않습니다.")
		return
	}
	kind := simpleKind(it)
	if kind == "exchange" { // 화폐류: poe.ninja 시세 (없으면 대량 거래 검색 한 번)
		gmu.Lock()
		gItem = it
		gmu.Unlock()
		simpleCheck(it, kind, text, title, head, show)
		return
	}
	cat := category(it.Class)
	s := &session{at: time.Now(), it: it, head: head, edit: -1, local: strings.HasPrefix(cat, "weapon") || strings.HasPrefix(cat, "armour")}
	switch {
	case it.Class == "시신":
		if it.Base == "" {
			fail("시신 이름을 읽지 못했습니다.")
			return
		}
		if it.Ilvl > 0 {
			c := cloneItem(it)
			c.MinIlvl = it.Ilvl
			s.steps = append(s.steps, &step{label: fmt.Sprintf("시신 레벨 %d 이상", it.Ilvl), it: c})
		}
		c := cloneItem(it)
		c.MinIlvl = 0
		s.steps = append(s.steps, &step{label: "레벨 무관", it: c})
	case kind != "":
		s.steps = simpleSteps(it, kind)
	case it.Rarity == "고유" && len(it.Filters) == 0:
		s.steps = append(s.steps, &step{label: "같은 고유 아이템", it: cloneItem(it)})
	case it.Rarity == "희귀" || it.Rarity == "마법" || it.Rarity == "고유":
		fl := it.Filters
		if len(fl) > 20 {
			fl = fl[:20]
		}
		n := len(fl)
		if n == 0 {
			fail("검색할 옵션을 찾지 못했습니다.")
			return
		}
		s.n, s.all = n, fl
		s.sel = make([]bool, n)
		s.min, s.max = make([]string, n), make([]string, n)
		for i, x := range fl {
			s.sel[i] = autoPick(it, x)
			if x.HasV {
				s.min[i] = numText(x.Min)
			}
		}
	default:
		fail("이 버전은 희귀·마법·고유 장비만 검색합니다.")
		return
	}
	if len(s.all) > 0 {
		// 옵션을 고르는 아이템: 자동으로 체크된 옵션으로 바로 검색. 체크된 것이 없으면 목록만 띄움
		sessions[text] = s
		s.activate()
		s.buildSteps()
		if len(s.steps) == 0 {
			s.used = nil
			show(s.lines())
			return
		}
		s.run(0, show)
		return
	}
	// 하루 넘게 안 팔린 매물 확인 줄: 첫 줄과 같은 조건에 등록 시기 제한만 뺌 (상점 등록 매물일 때만 의미 있음)
	if cfg.Seller == 0 && len(s.steps) > 0 {
		f := s.steps[0]
		c := cloneItem(f.it)
		c.AnyAge = true
		s.steps = append(s.steps, &step{label: "하루 넘게 안 팔린 매물 확인", it: c, fl: f.fl, k: f.k, old: true})
	}
	sessions[text] = s
	s.activate()
	s.run(0, show) // 이번 키 입력으로 나가는 요청: 검색 한 번 + 최저가 받기 한 번
}

// 숫자 칸을 눌렀을 때 (i: 옵션 번호, box: 1 최소 / 2 최대). 입력을 시작했으면 true
func flowEditStart(i, box int, show func([]Line)) bool {
	s := curS
	if s == nil {
		return false
	}
	s.editStart(i, box)
	show(s.lines())
	return s.edit >= 0
}

// 입력 중에 키가 눌렸을 때. 입력이 계속되면 true
func flowEditKey(k byte, show func([]Line)) bool {
	s := curS
	if s == nil || s.edit < 0 {
		return false
	}
	s.editKey(k)
	show(s.lines())
	return s.edit >= 0
}

func flowEditing() bool { return curS != nil && curS.edit >= 0 }
