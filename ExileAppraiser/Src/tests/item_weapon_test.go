package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWeaponDPS(t *testing.T) {
	it := &Item{Props: [][2]string{{"퀄리티", "+23%"}, {"물리 피해", "209-390"}, {"치명타 확률", "8.00%"}, {"초당 공격 횟수", "1.30"}}}
	setDPS(it)
	if it.PDPS != 389.4 || it.EDPS != 0 || it.DPS != 389.4 {
		t.Fatalf("DPS %v %v %v", it.PDPS, it.EDPS, it.DPS)
	}

	it = &Item{Props: [][2]string{{"Physical Damage", "10-20"}, {"Elemental Damage", "10-30, 5-95"}, {"Chaos Damage", "10-10"}, {"Attacks per Second", "2.00"}}}
	setDPS(it)
	if it.PDPS != 30 || it.EDPS != 140 || it.DPS != 190 {
		t.Fatalf("DPS %v %v %v", it.PDPS, it.EDPS, it.DPS)
	}

	it = &Item{Props: [][2]string{{"방어도", "233"}}}
	setDPS(it)
	if it.DPS != 0 || len(dpsFilters(it)) != 0 {
		t.Fatalf("무기가 아닌데 DPS가 나옴")
	}
}

func TestQueryWeaponAndCorrupted(t *testing.T) {
	it := &Item{Class: "전쟁지팡이", Rarity: "희귀", PDPS: 389.4, DPS: 389.4, FMax: map[string]float64{}}
	fl := append(dpsFilters(it), Filter{ID: "explicit.stat_1", HasV: true, Min: 10, Key: "k1"})
	var q map[string]any
	json.Unmarshal(buildQuery(it, fl, len(fl)), &q)
	b, _ := json.Marshal(q)
	js := string(b)
	for _, want := range []string{`"weapon_filters":{"filters":{"pdps":{"min":311}}}`, `"corrupted":{"option":"false"}`, `"type":"count","value":{"min":1}`} {
		if !strings.Contains(js, want) {
			t.Errorf("검색 조건에 %s 가 없음:\n%s", want, js)
		}
	}
	if strings.Contains(js, `"id":"weapon.pdps"`) {
		t.Errorf("DPS가 옵션 조건으로 들어감:\n%s", js)
	}
	it.Corrupted = true
	if !strings.Contains(string(buildQuery(it, fl, len(fl))), `"corrupted":{"option":"true"}`) {
		t.Errorf("타락 아이템인데 타락 조건이 없음")
	}
}

func TestPickWeapon(t *testing.T) {
	it := &Item{PDPS: 389.4, DPS: 389.4}
	d := dpsFilters(it)
	fl := append(d, Filter{ID: "explicit.stat_local_phys", Label: "[접두 T1] 물리 피해 170% 증가", Grp: "h1"},
		Filter{ID: "explicit.stat_crit", Label: "[접미 T2] 치명타 확률 30% 증가", Grp: "h2"})
	s := &session{it: it, all: fl, sel: []bool{true, true, false}, min: make([]string, 3), max: make([]string, 3), edit: -1}
	s.pickWeapon(len(d))
	if len(d) != 1 || s.sel[0] || !s.sel[1] || s.sel[2] {
		t.Fatalf("체크 %v (DPS 옵션 %d개)", s.sel, len(d))
	}
	if total, on := s.optCount(); total != 2 || on != 1 {
		t.Fatalf("옵션 수 %d개 중 %d개", total, on)
	}
	for _, l := range s.lines() {
		if strings.Contains(l.Text, "[무기]") && (l.Click != 0 || len(l.Boxes) > 0 || strings.Contains(l.Text, "□") || strings.Contains(l.Text, "■")) {
			t.Fatalf("무기 DPS 줄이 누를 수 있게 나옴: %+v", l)
		}
	}
}

func TestValueByTemplate(t *testing.T) {
	for _, c := range []struct {
		line, tmpl string
		want       float64
	}{
		{"1초마다 생명력 150.4 재생", "1초마다 생명력 # 재생", 150.4},
		{"활 공격 시 냉기 피해 10~17 추가", "활 공격 시 냉기 피해 #~# 추가", 13.5},
		{"최근 4초 이내 피격 피해를 받은 경우 주문 피해 막기 확률 +2%", "최근 4초 이내 피격 피해를 받은 경우 주문 피해 막기 확률 +#%", 2},
		{"생명력 최대치 +29", "생명력 최대치 +#", 29},
		{"원문을 모르는 줄 10~20", "", 15},
	} {
		if v, ok := valueBy(c.line, c.tmpl); !ok || v != c.want {
			t.Errorf("%s → %v (기대 %v)", c.line, v, c.want)
		}
	}
}

func TestDpsMod(t *testing.T) {
	yes := []string{"[접두 T4] 물리 피해 133% 증가", "[접두 T3] 화염 피해 79~139 추가", "[접두 T4] 물리 피해 14~27 추가", "[접미 T2] 공격 속도 20% 증가", "[Prefix T1] 170% increased Physical Damage", "Adds 10 to 20 Fire Damage"}
	no := []string{"[접두 T3] 활 공격 시 냉기 피해 10~17 추가", "[접두 T4] 주문 피해 66% 증가", "[접미 T1] 치명타 확률 35% 증가", "[접미 T1] 단검 사용 시 공격 속도 7% 증가", "[접두 T1] 원소 피해 30% 증가", "[Prefix T1] 80% increased Spell Damage"}
	for _, s := range yes {
		if !dpsMod.MatchString(s) {
			t.Errorf("무기 피해 옵션인데 아니라고 함: %s", s)
		}
	}
	for _, s := range no {
		if dpsMod.MatchString(s) {
			t.Errorf("무기 피해 옵션이 아닌데 맞다고 함: %s", s)
		}
	}
}

func TestLoneLowest(t *testing.T) {
	it := &Item{Class: "반지", Rarity: "희귀"}
	mk := func(p float64) listing { return listing{Price: p, Instant: true, Stats: map[string]float64{}} }
	s := &session{it: it, n: 2, edit: -1}
	s.steps = []*step{{label: "선택한 옵션 2개 모두 일치", it: it, k: 2, state: 3, total: 5, ls: []listing{mk(40), mk(90), mk(100), mk(110), mk(120)}, grp: 1}}
	var all []string
	for _, l := range s.lines() {
		all = append(all, l.Text+" | "+l.Right)
	}
	txt := strings.Join(all, "\n")
	if !strings.Contains(txt, "약 90 카오스") || !strings.Contains(txt, "그 위 값을 기준") {
		t.Errorf("동떨어진 최저가 처리가 안 됨:\n%s", txt)
	}
}

func TestBaitCut(t *testing.T) {
	for _, c := range []struct {
		ps   []float64
		want float64
		cut  bool
	}{
		{[]float64{40, 90, 100, 110, 120}, 90, true},
		{[]float64{10, 170, 170}, 170, true},
		{[]float64{2, 25, 170, 510, 9350}, 2, false},
		{[]float64{1, 3, 5, 10, 15, 20, 20, 170}, 1, false},
		{[]float64{1, 2, 4, 5, 5, 5, 5, 5, 6, 10}, 1, false},
		{[]float64{90, 95, 95, 95, 97}, 90, false},
		{[]float64{250, 339}, 250, false},
	} {
		got, cut := baitCut(c.ps)
		if got[0] != c.want || cut != c.cut {
			t.Errorf("%v → 기준 %v (걸러 냄 %v), 기대 %v (%v)", c.ps, got[0], cut, c.want, c.cut)
		}
	}
}

func TestFoulbornUnique(t *testing.T) {
	it := &Item{Rarity: "고유", Name: "삿된 군주의 가죽", Base: "단순한 로브", Class: "갑옷"}
	q := string(buildQuery(it, nil, 0))
	if !strings.Contains(q, `"name":"군주의 가죽"`) || !strings.Contains(q, `"mutated":{"option":"true"}`) {
		t.Fatalf("삿된 고유 조건이 틀림: %s", q)
	}
	it.Name = "군주의 가죽"
	if q = string(buildQuery(it, nil, 0)); !strings.Contains(q, `"mutated":{"option":"false"}`) {
		t.Fatalf("보통 고유인데 삿된 매물을 빼지 않음: %s", q)
	}
}

func TestUniqueFixedValue(t *testing.T) {
	defer func(r int) { cfg.Ratio = r }(cfg.Ratio)
	cfg.Ratio = 70
	parseStats([]byte(`{"result":[{"id":"explicit","entries":[{"id":"explicit.stat_a","text":"장착된 젬 레벨 +#","type":"explicit"},{"id":"explicit.stat_b","text":"생명력 최대치 +#","type":"explicit"}]}]}`))
	it := parseItem("아이템 종류: 갑옷\n아이템 희귀도: 고유\n시험 갑옷\n단순한 로브\n--------\n아이템 레벨: 80\n--------\n{ 고유 속성 부여 — 젬 }\n장착된 젬 레벨 +2\n{ 고유 속성 부여 — 생명력 }\n생명력 최대치 +80(70-100)\n")
	if it == nil || len(it.Filters) != 2 || it.Filters[0].Min != 2 || it.Filters[1].Min != 56 {
		t.Fatalf("최소 수치가 틀림: %+v", it)
	}
}
