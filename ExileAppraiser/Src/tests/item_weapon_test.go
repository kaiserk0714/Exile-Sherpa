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
	old := statLoc
	defer func() { statLoc = old }()
	statLoc = map[string]map[string]statEntry{"explicit": {"물리 피해 #% 증가": {ID: "explicit.stat_local_phys"}}}
	it := &Item{PDPS: 389.4, DPS: 389.4}
	d := dpsFilters(it)
	fl := append(d, Filter{ID: "explicit.stat_local_phys", Label: "[접두 T1] 물리 피해 170% 증가", Grp: "h1"},
		Filter{ID: "explicit.stat_crit", Label: "[접미 T2] 치명타 확률 30% 증가", Grp: "h2"},
		Filter{ID: "explicit.stat_spell", Label: "[접두 T1] 주문 피해 80% 증가", Grp: "h3"})
	s := &session{it: it, all: fl, sel: []bool{true, true, true, true}}
	s.pickWeapon(len(d))
	if len(d) != 1 || !s.sel[0] || s.sel[1] || !s.sel[2] || !s.sel[3] {
		t.Fatalf("체크 %v (DPS 옵션 %d개)", s.sel, len(d))
	}

	s = &session{it: it, all: fl, sel: []bool{true, false, true, true}}
	s.pickWeapon(len(d))
	if s.sel[0] || s.sel[1] || !s.sel[2] {
		t.Fatalf("체크 %v", s.sel)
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
	if !strings.Contains(txt, "약 90 카오스") || !strings.Contains(txt, "두 번째 값을 기준") {
		t.Errorf("동떨어진 최저가 처리가 안 됨:\n%s", txt)
	}
}
