package main

import (
	"strings"
	"testing"
)

func TestOptionGroup(t *testing.T) {
	s := &session{it: &Item{}, edit: -1, all: []Filter{
		{ID: "a", Label: "[접두 T1] 장착된 젬에 20레벨 소환수 생명력 보조 보조 효과 적용", Grp: "h1"},
		{ID: "b", Label: "[접두 T1] 소환수의 최대 생명력 25% 증가", Grp: "h1", HasV: true},
		{ID: "c", Label: "[접미 T3] 기절 및 막기 회복 20% 증가", Grp: "h2", HasV: true},
	}}
	s.sel, s.min, s.max = make([]bool, 3), make([]string, 3), make([]string, 3)
	curS = s
	defer func() { curS = nil }()
	if tot, on := s.optCount(); tot != 2 || on != 0 {
		t.Fatalf("묶음 %d, 체크 %d", tot, on)
	}
	flowClick(optBase+1, func([]Line) {})
	if !s.sel[0] || !s.sel[1] || s.sel[2] {
		t.Fatalf("체크 %v", s.sel)
	}
	var txt []string
	for _, l := range s.lines() {
		txt = append(txt, l.Text+" | "+l.Right)
	}
	all := strings.Join(txt, "\n")
	if !strings.Contains(all, "2개 중 1개 선택") {
		t.Errorf("개수 표기가 틀림:\n%s", all)
	}
	if !strings.Contains(all, "└ 소환수의 최대 생명력 25% 증가") || strings.Contains(all, "└ [접두") {
		t.Errorf("둘째 줄 표기가 틀림:\n%s", all)
	}
	flowClick(optBase, func([]Line) {})
	if s.sel[0] || s.sel[1] {
		t.Fatalf("끄기 실패 %v", s.sel)
	}
}
