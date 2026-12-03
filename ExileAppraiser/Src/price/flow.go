package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	stepBase   = 5000
	optBase    = 6000
	clickAgain = 6900
	clickCore  = 6899
)

type step struct {
	label string
	it    *Item
	fl    []Filter
	k     int
	old   bool
	state int
	total int
	ids   []string
	qid   string
	ls    []listing
	msg   string
	grp   int
}

type session struct {
	at      time.Time
	it      *Item
	head    []Line
	steps   []*step
	local   bool
	n       int
	all     []Filter
	sel     []bool
	used    []bool
	min     []string
	max     []string
	usedV   string
	edit    int
	editBox int
	editBuf string
	groups  []group
	filters []Filter
	opts    []Line
	note    string
	warn    string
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

func (s *session) lead(i int) int {
	g := s.all[i].Grp
	if g == "" {
		return i
	}
	for j := 0; j < i; j++ {
		if s.all[j].Grp == g {
			return j
		}
	}
	return i
}

func (s *session) optCount() (total, on int) {
	for i := range s.all {
		if s.lead(i) != i || strings.HasPrefix(s.all[i].ID, "weapon.") {
			continue
		}
		total++
		if s.sel[i] {
			on++
		}
	}
	return
}

func (s *session) setGroup(i int, v bool) {
	l := s.lead(i)
	for j := range s.all {
		if s.lead(j) == l {
			s.sel[j] = v
		}
	}
}

var optTag = regexp.MustCompile(`^\[[^\]]*\] `)

func isTimeless(it *Item) bool {
	return it.Rarity == "고유" && (strings.Contains(it.Base, "무궁한 주얼") || strings.Contains(it.Base, "Timeless Jewel"))
}

func (s *session) isCore(i int) bool {
	f := s.all[i]
	if strings.HasPrefix(f.ID, "weapon.") {
		return s.sel[i]
	}
	kind, t := kindTier(s.it, f)
	switch kind {
	case "fractured":
		return true
	case "implicit", "crafted":
		return false
	}
	return t >= 1 && t <= 2
}

func (s *session) pickCore() bool {
	core := make([]bool, len(s.all))
	n := 0
	for i := range s.all {
		core[i] = s.isCore(s.lead(i))
		if core[i] && !strings.HasPrefix(s.all[i].ID, "weapon.") {
			n++
		}
	}
	if n == 0 {
		return false
	}
	copy(s.sel, core)
	return true
}

func (s *session) canNarrow() bool {
	core, other := false, false
	for i := range s.all {
		if strings.HasPrefix(s.all[i].ID, "weapon.") {
			continue
		}
		if s.isCore(s.lead(i)) {
			core = true
		} else if s.sel[i] {
			other = true
		}
	}
	return core && other
}

func baitCut(ps []float64) ([]float64, bool) {
	cut := false
	for n := 0; n < 2 && len(ps) >= 3 && ps[0] < ps[1]*0.5 && ps[2] <= ps[1]*1.3; n++ {
		ps, cut = ps[1:], true
	}
	return ps, cut
}

func (s *session) pickWeapon(dps int) {

	for i := 0; i < dps && i < len(s.sel); i++ {
		s.sel[i] = false
	}
}

func head2(t, r string) Line {
	return Line{Text: t, Color: cHead, Bold: true, Sep: true, Right: r, RColor: cDim}
}

func (s *session) lines() []Line {
	out := append([]Line{}, s.head...)
	if s.warn != "" {
		out = append(out, L(s.warn, cWarn))
	}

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
	if base != nil && len(s.all) > 0 && s.used != nil && s.changed() {

		out = append(out, L(" ※ 아래 가격은 조건을 바꾸기 전 결과입니다 · 다시 검색해야 바뀝니다", cWarn))
	}
	if base != nil {
		ps := prices(base.ls)
		sortF(ps)
		low := ps[0]

		ref, lone := baitCut(ps)
		sell, crowd := ref[0], crowded(ref)
		if crowd {
			sell = ref[0] * 0.8
		}

		wide := len(ps) >= 3 && ps[len(ps)/2] > ps[0]*5 && !lone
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
		if lone {
			out = append(out, L(fmt.Sprintf(" ※ 최저가 %s는 다른 매물보다 훨씬 싸서 그 위 값을 기준으로 함", fmtC(low)), cHead))
		}
		if wide {
			out = append(out, L(fmt.Sprintf(" ※ 매물 값이 크게 흩어져 있어(%s ~ %s) 예상가는 참고만 하세요", fmtC(ps[0]), fmtC(ps[len(ps)-1])), cWarn))
		}
		if len(base.ls) < 3 {
			out = append(out, L(fmt.Sprintf(" ※ 매물이 %d건뿐이라 예상가는 참고만 하세요", len(base.ls)), cWarn))
		}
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

		if i == 0 && !st.old && len(s.all) > 0 && !s.changed() && s.canNarrow() &&
			((st.state == 2 && st.total == 0) || (st.state == 3 && len(st.ls) == 0)) {
			out = append(out, Line{Text: " 핵심 옵션만으로 다시 찾기 (T1~T2·분열)", Color: cHead, Bold: true, Right: "▶", RColor: cHead, Click: clickCore})
		}
	}
	if len(s.all) > 0 {
		total, on := s.optCount()
		out = append(out, head2("검색 옵션", fmt.Sprintf("%d개 중 %d개 선택 · 눌러서 켜고 끔", total, on)))
		for i, fl := range s.all {
			label := searchNote.ReplaceAllString(fl.Label, "")
			box := " □ "
			if s.sel[i] {
				box = " ■ "
			}
			if s.lead(i) != i {
				box, label = "      └ ", optTag.ReplaceAllString(label, "")
			}
			ln := Line{Text: box + label, Color: cDim, Click: optBase + i}
			if i > 0 && optSection(fl) != optSection(s.all[i-1]) {
				ln.Sep = true
			}
			if s.sel[i] {
				ln.Color = cText
			}
			if optSection(fl) == 0 {
				ln = Line{Text: "   " + label, Color: cText, Sep: ln.Sep}
			} else if fl.HasV {
				ln.Boxes = []string{s.min[i], s.max[i]}
				if s.edit == i {
					ln.Boxes[s.editBox-1] = s.editBuf + "|"
					ln.BoxSel = s.editBox
				}
			}
			out = append(out, ln)
		}
		optEnd := len(out)
		defer func() {
			if optEnd < len(out) {
				out[optEnd].Sep = true
			}
		}()
		if s.note != "" && !s.changed() {
			out = append(out, L(s.note, cHead))
		}
		switch {
		case on == 0:
			out = append(out, L(" 옵션을 하나 이상 체크하면 검색할 수 있습니다", cDim))
		case s.changed():
			out = append(out, Line{Text: " 체크한 옵션으로 검색", Color: cHead, Bold: true, Right: "▶", RColor: cHead, Click: clickAgain})
		}
		for _, sk := range s.it.Skipped {
			if s.it.Rarity == "고유" {
				out = append(out, L(" × 거래소 목록에 없는 줄 (이름으로 찾으므로 검색에는 지장 없음): "+sk, cDim))
			} else {
				out = append(out, L(" × 검색에 못 넣은 줄: "+sk, cDim))
			}
		}
	}
	if !divFresh {
		out = append(out, L(fmt.Sprintf("※ 디바인 환율을 못 받아 1 디바인 = %g 카오스로 계산", divRate), cDim))
	}
	out = append(out, L("검색 범위: "+scopeText()+freshText, cDim))
	if n := limSearch.left(); n > 0 {
		out = append(out, L(fmt.Sprintf("검색 여유: 앞으로 5분 안에 %d번", n), cDim))
	} else if w := int(limSearch.wait().Seconds()) + 1; w > 1 {

		out = append(out, L(fmt.Sprintf("검색 여유: 0번 · 지금 누르면 약 %d초 기다린 뒤 검색합니다", w), cWarn))
	} else {
		out = append(out, L("검색 여유: 0번 · 한도를 다 써서 잠시 뒤에 검색됩니다", cWarn))
	}
	return out
}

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

func (s *session) editStart(i, box int) {
	s.editCommit()
	if i < 0 || i >= len(s.all) || !s.all[i].HasV {
		return
	}
	s.edit, s.editBox, s.editBuf = i, box, ""
}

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
		s.sel[s.edit] = true
	}
	s.edit = -1
}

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

func (s *session) buildSteps() {
	s.editCommit()
	var fl []Filter
	fmax := map[string]float64{}
	for i, f := range s.all {
		if !s.sel[i] {
			continue
		}
		if f.HasV {
			if v, err := strconv.ParseFloat(s.min[i], 64); err == nil {
				f.Min = v
			} else {
				f.HasV = false
			}
			if v, err := strconv.ParseFloat(s.max[i], 64); err == nil {
				fmax[f.Key] += v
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
	_, on := s.optCount()
	label := fmt.Sprintf("선택한 옵션 %d개 모두 일치", on)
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

func autoPick(it *Item, f Filter) bool {
	kind, t := kindTier(it, f)
	switch kind {
	case "fractured":
		return true
	case "implicit", "crafted":
		return false
	}
	if t == 0 {
		return true
	}
	return cfg.AutoTier >= 99 || t <= cfg.AutoTier
}

func flowClick(c int, show func([]Line)) (int, bool) {
	s := curS
	if s == nil {
		return 0, false
	}
	switch {
	case c >= optBase && c < optBase+len(s.all):
		s.editCommit()
		s.setGroup(c-optBase, !s.sel[s.lead(c-optBase)])
		show(s.lines())
		return 0, true
	case c == clickCore:
		s.editCommit()
		if s.pickCore() {
			s.note = " ※ 핵심 옵션(T1~T2·분열)만으로 검색함"
			s.buildSteps()
			if len(s.steps) > 0 {
				s.run(0, show)
				return 0, true
			}
		}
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

func stepClick(i int, show func([]Line)) int {
	s := curS
	if s == nil {
		return 0
	}
	return s.run(i, show)
}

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
	refreshDivine()
	it := parseItem(text)
	if it == nil {
		show([]Line{L("아이템 글자를 읽지 못했습니다.", cWarn), L("아이템 위에 마우스를 올리고 다시 눌러 주세요.", cDim)})
		return
	}
	title := it.Base
	if it.Name != "" {
		title = it.Name + " — " + it.Base
	}
	sub := it.Class
	if it.Rarity != "" {
		sub += " · " + it.Rarity
	}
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

	viscera := it.Class == "살덩이" && len(it.Filters) > 0
	if viscera {
		kind = ""
	}
	if kind == "exchange" {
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
	case it.Rarity == "희귀" || it.Rarity == "마법" || it.Rarity == "고유" || viscera:
		fl := it.Filters
		dps := 0
		if strings.HasPrefix(cat, "weapon") {
			d := dpsFilters(it)
			dps = len(d)
			fl = append(d, fl...)
		}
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
			if viscera {
				s.sel[i] = true
				if x.HasV {
					s.min[i] = numText(x.V)
				}
			}
		}
		for i := range fl {
			s.sel[i] = s.sel[s.lead(i)]
		}
		s.pickWeapon(dps)

		if _, on := s.optCount(); on >= 6 && !viscera && s.canNarrow() && s.pickCore() {
			_, left := s.optCount()
			s.note = fmt.Sprintf(" ※ 옵션이 꽉 찬 아이템이라 핵심 옵션(T1~T2·분열) %d개만으로 검색함", left)
		}
		if isTimeless(it) {
			s.warn = "※ 무궁한 주얼은 시드 값에 따라 가격이 크게 달라 예상가를 믿기 어렵습니다. 거래소에서 직접 확인하세요."
		}
	default:
		fail("이 버전은 희귀·마법·고유 장비만 검색합니다.")
		return
	}
	if len(s.all) > 0 {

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

	if cfg.Seller == 0 && len(s.steps) > 0 {
		f := s.steps[0]
		c := cloneItem(f.it)
		c.AnyAge = true
		s.steps = append(s.steps, &step{label: "하루 넘게 안 팔린 매물 확인", it: c, fl: f.fl, k: f.k, old: true})
	}
	sessions[text] = s
	s.activate()
	s.run(0, show)
}

func flowEditStart(i, box int, show func([]Line)) bool {
	s := curS
	if s == nil {
		return false
	}
	s.editStart(i, box)
	show(s.lines())
	return s.edit >= 0
}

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

func optSection(f Filter) int {
	switch {
	case strings.HasPrefix(f.ID, "weapon."):
		return 0
	case strings.HasPrefix(f.Label, "[고정]"):
		return 1
	}
	return 2
}

func kindTier(it *Item, f Filter) (string, int) {
	if f.Kind != "" {
		return f.Kind, f.Tier
	}
	return it.FKind[f.Key], it.FTier[f.Key]
}
