package main

import (
	"strings"
	"testing"
)

func coreSession() *session {
	it := &Item{Rarity: "희귀", FTier: map[string]int{"a": 1, "b": 3, "c": 2, "d": 3, "e": 0, "f": 2, "g": 5}, FKind: map[string]string{"g": "fractured", "h": "crafted"}}
	var fl []Filter
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		fl = append(fl, Filter{ID: "explicit." + k, Key: k, Label: "[x] 옵션 " + k})
	}
	s := &session{it: it, all: fl, edit: -1}
	s.sel, s.min, s.max = make([]bool, len(fl)), make([]string, len(fl)), make([]string, len(fl))
	return s
}

func TestPickCore(t *testing.T) {
	s := coreSession()
	for i := range s.sel {
		s.sel[i] = i != 7
	}
	if !s.canNarrow() || !s.pickCore() {
		t.Fatal("핵심으로 줄이지 못함")
	}
	want := []bool{true, false, true, false, false, true, true, false}
	for i := range want {
		if s.sel[i] != want[i] {
			t.Fatalf("체크 %v, 기대 %v", s.sel, want)
		}
	}
	if s.canNarrow() {
		t.Error("이미 핵심만 남았는데 더 줄일 수 있다고 함")
	}
}

func TestCoreRow(t *testing.T) {
	s := coreSession()
	for i := range s.sel {
		s.sel[i] = i < 4
	}
	s.used = append([]bool{}, s.sel...)
	s.usedV = s.values()
	s.steps = []*step{{label: "선택한 옵션 4개 모두 일치", it: s.it, state: 2, total: 0}}
	has := func() bool {
		for _, l := range s.lines() {
			if l.Click == clickCore {
				return true
			}
		}
		return false
	}
	if !has() {
		t.Fatal("매물이 없는데 다시 찾기 줄이 없음")
	}
	s.steps[0].total, s.steps[0].state = 12, 2
	if has() {
		t.Error("매물이 있는데 다시 찾기 줄이 나옴")
	}
}

func TestTimelessWarning(t *testing.T) {
	if !isTimeless(&Item{Rarity: "고유", Name: "고상한 오만", Base: "무궁한 주얼"}) || isTimeless(&Item{Rarity: "희귀", Base: "진청록색 주얼"}) {
		t.Fatal("무궁한 주얼 판별 오류")
	}
	s := coreSession()
	s.warn = "※ 무궁한 주얼은 시드 값에 따라 가격이 크게 달라 예상가를 믿기 어렵습니다. 거래소에서 직접 확인하세요."
	if ls := s.lines(); len(ls) == 0 || !strings.Contains(ls[0].Text, "무궁한 주얼") {
		t.Error("경고가 맨 위에 없음")
	}
}

func TestOptionSeparators(t *testing.T) {
	s := coreSession()
	s.all = []Filter{{ID: "weapon.pdps", Label: "[무기] 물리 DPS 312.7"}, {ID: "weapon.edps", Label: "[무기] 원소 DPS 104"},
		{ID: "implicit.x", Key: "x", Label: "[고정] 일반 정확도 40% 증가"},
		{ID: "explicit.a", Key: "a", Label: "[접두 T3] 물리 피해 추가"}, {ID: "explicit.c", Key: "c", Label: "[접미 T2] 치명타 확률"}}
	s.sel, s.min, s.max = make([]bool, 5), make([]string, 5), make([]string, 5)
	s.sel[4] = true
	var got []bool
	ls := s.lines()
	last := -1
	for i, l := range ls {
		if (l.Click >= optBase && l.Click < optBase+5) || strings.Contains(l.Text, "[무기]") {
			got = append(got, l.Sep)
			last = i
		}
	}
	want := []bool{false, false, true, true, false}
	if len(got) != 5 {
		t.Fatalf("옵션 줄 %d개", len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("구분선 %v, 기대 %v", got, want)
		}
	}
	if last+1 >= len(ls) || !ls[last+1].Sep {
		t.Error("옵션 목록 아래 구분선 없음")
	}
}
