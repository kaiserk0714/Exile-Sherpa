package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVisceraExactValue(t *testing.T) {
	b, err := os.ReadFile("/mnt/user-data/uploads/Path of Exile/cache/cache.json")
	if err != nil {
		t.Skip("받아 둔 거래소 자료가 없음")
	}
	oldDir, oldLeague, oldDiv := exeDir, league, divAt
	defer func() { exeDir, league, divAt, cacheMem, curS = oldDir, oldLeague, oldDiv, nil, nil }()
	exeDir = t.TempDir()
	os.MkdirAll(filepath.Join(exeDir, "cache"), 0755)
	os.WriteFile(filepath.Join(exeDir, "cache", "cache.json"), b, 0644)
	cacheMem = nil
	if raw, _ := cacheLoad("stats"); raw == nil || parseStats(raw) != nil {
		t.Skip("옵션 목록을 읽지 못함")
	}
	if raw, _ := cacheLoad("items"); raw == nil {
		t.Skip("아이템 목록이 없음")
	}
	loadItems()
	league, statsErr, divAt = "Covens", nil, time.Now()
	txt := "아이템 종류: 살덩이\n귀족의 몸통\n--------\n몸통\n--------\n아이템 레벨: 79\n--------\n{ 고정 속성 부여 }\n생명력 재생 속도 19(15-20)% 증가\n--------\n마을이나 은신처에 있는 버들가지 제웅으로 가져가서 부착하십시오.\n--------\n메모: ~b/o 450 chaos\n"
	priceCheck(txt, func([]Line) {})
	s := sessions[txt]
	if s == nil || len(s.steps) == 0 {
		t.Fatal("검색 단계가 만들어지지 않음")
	}
	delete(sessions, txt)
	q := string(buildQuery(s.steps[0].it, s.steps[0].fl, s.steps[0].k))
	for _, want := range []string{`"type":"귀족의 몸통"`, `"id":"implicit.stat_44972811","value":{"min":19}`} {
		if !strings.Contains(q, want) {
			t.Errorf("검색 조건에 %s 가 없음:\n%s", want, q)
		}
	}
	if len(s.sel) != 1 || !s.sel[0] || s.min[0] != "19" {
		t.Errorf("체크 %v 최소 %v", s.sel, s.min)
	}
}
