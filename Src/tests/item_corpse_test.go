package main

import (
	"fmt"
	"testing"
)

func TestCorpse(t *testing.T) {
	txt := "아이템 종류: 시신\n아이템 희귀도: 화폐\n완전한 행운의 정령\n--------\n시신 레벨: 85\n몬스터 유형: 구조물\n--------\n아이템 레벨: 85\n--------\n충격 폭발 시전\n전기불꽃 시전\n번개 차원 이동 시전\n진노 시전\n주변 동료들의 번개 피해에 행운 적용\n--------\n이 아이템에 우클릭하여 이 시신을 생성할 수 있습니다.\n"
	it := parseItem(txt)
	if it == nil || it.Class != "시신" || it.Base != "완전한 행운의 정령" || it.Ilvl != 85 || len(it.Mods) != 5 {
		t.Fatalf("bad parse: %+v", it)
	}
	for _, m := range it.Mods {
		if m.Pos != "고정" {
			t.Fatalf("pos %q for %q", m.Pos, m.Text)
		}
	}
	it.MinIlvl = 85
	q := string(buildQuery(it, nil, 0))
	fmt.Println(q, it.Props)
	uq := "아이템 종류: 허리띠\n아이템 희귀도: 고유\n불멸의 육체\n가죽 허리띠\n--------\n아이템 레벨: 83\n--------\n{ 고정 속성 부여 — 생명력 }\n생명력 최대치 +40(25-40)\n--------\n{ 고유 속성 부여 — 생명력 }\n생명력 최대치 +87(75-100)\n--------\n\"그녀는 땅에 아들을 살려달라 빌었다.\n사랑 때문이었을까, 땅은 동의했다.\"\n- 베렉과 야성의 존재들\n"
	u := parseItem(uq)
	if len(u.Mods) != 2 {
		t.Fatalf("unique mods %d: %+v", len(u.Mods), u.Mods)
	}
}
