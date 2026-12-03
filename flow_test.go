package main

import (
	"strings"
	"testing"
	"time"
)

func TestFlowLines(t *testing.T) {
	it := &Item{Class: "갑옷", Rarity: "희귀", Base: "연합의 의복"}
	mk := func(p float64, days int) listing {
		return listing{Price: p, Instant: true, Indexed: time.Now().Add(-time.Duration(days) * 24 * time.Hour), Stats: map[string]float64{}}
	}
	s := &session{at: time.Now(), it: it, head: []Line{{Text: "소름 끼치는 망토", Title: true}}, n: 4}
	s.steps = []*step{
		{label: "4개 모두 일치", it: it, k: 4, state: 3, total: 146, ls: []listing{mk(7, 0), mk(7, 0), mk(7, 0), mk(40, 0)}, grp: 1},
		{label: "4개 중 3개 이상 일치", it: it, k: 3},
		{label: "하루 넘게 안 팔린 매물 확인", it: it, k: 4, old: true, state: 3, ls: []listing{mk(1, 16), mk(1, 1)}, grp: 2},
	}
	for _, en := range []int{0, 1} {
		cfg.Server = en
		for _, l := range trLines(s.lines()) {
			t.Logf("%-60s | %s (click %d)", l.Text, l.Right, l.Click)
			if en == 1 && (hangul.MatchString(l.Text) || hangul.MatchString(l.Right)) && l.Text != "소름 끼치는 망토" {
				t.Errorf("untranslated: %q | %q", l.Text, l.Right)
			}
		}
	}
	cfg.Server = 0
}

func TestEditBoxes(t *testing.T) {
	it := &Item{Class: "장화", Rarity: "희귀", FTier: map[string]int{}, FKind: map[string]string{}}
	fl := []Filter{{ID: "pseudo.pseudo_total_life", Label: "생명력 합계 127 (검색 101 이상)", Min: 101, HasV: true, Key: "pseudo.pseudo_total_life"}, {ID: "explicit.stat_x", Label: "[접미 T1] 무엇", Key: "stat_x"}}
	s := &session{it: it, all: fl, sel: []bool{true, false}, min: []string{"101", ""}, max: []string{"", ""}, edit: -1, n: 2}
	s.editStart(0, 2)
	for _, k := range []byte("15.5") {
		s.editKey(k)
	}
	s.editKey('B')
	s.editKey('B')
	s.editKey('0')
	s.editStart(0, 1) // 최대 칸은 150으로 확정되고 최소 칸 입력 시작
	s.editKey('9')
	s.editKey('0')
	s.editStart(1, 1) // 수치 없는 옵션은 입력 안 됨
	if s.edit != -1 || s.min[0] != "90" || s.max[0] != "150" {
		t.Fatalf("edit=%d min=%q max=%q", s.edit, s.min[0], s.max[0])
	}
	s.buildSteps()
	q := string(buildQuery(s.steps[0].it, s.steps[0].fl, s.steps[0].k))
	t.Log(q)
	if !strings.Contains(q, `"value":{"max":150,"min":90}`) {
		t.Fatal("min/max not in query")
	}
	for _, l := range s.lines() {
		if len(l.Boxes) == 2 {
			t.Logf("%s  [%s ~ %s]", l.Text, l.Boxes[0], l.Boxes[1])
		}
	}
}
