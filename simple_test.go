package main

import (
	"fmt"
	"testing"
)

func TestSimple(t *testing.T) {
	staticIDs = map[string]string{"연결의 징조": "omen-of-connections", "방패 운반자": "the-shieldbearer"}
	altItems = map[string][2]string{"제물의 작열 광선": {"작열 광선", "alt_x"}}
	baseNames = map[string]bool{"작열 광선": true, "지도": true, "과부하된 격렬함 보조": true}
	gem := "아이템 종류: 스킬 젬\n아이템 희귀도: 젬\n제물의 작열 광선\n--------\n주문, 화염, 지속시간, 집중 유지\n레벨: 20 (최대)\n소모: 마나 5\n퀄리티: +20% (augmented)\n--------\n요구사항:\n레벨: 70\n지능: 155\n--------\n적들에게 화상을 주는 화염 광선을 시전합니다.\n--------\n1초마다 2744의 기본 화염 피해를 줌\n--------\n변성\n"
	it := parseItem(gem)
	if k := simpleKind(it); k != "gem" {
		t.Fatal(k)
	}
	lvl, _ := propInt(it, "레벨")
	q, _ := propInt(it, "퀄리티")
	if lvl != 20 || q != 20 {
		t.Fatal(lvl, q, it.Props)
	}
	it.Simple, it.Base, it.Disc = true, "작열 광선", "alt_x"
	it.MiscF = map[string]any{"gem_level": map[string]any{"min": lvl}}
	fmt.Println(string(buildQuery(it, nil, 0)), it.Mods)
	mp := parseItem("아이템 종류: 지도\n아이템 희귀도: 일반\n지도 (16등급)\n--------\n아이템 레벨: 83\n--------\n몬스터 레벨: 83\n--------\n{ 고정 속성 부여 }\n지역이 태초자의 기억의 영향을 받음 — 변경이 불가능한 값\n")
	if k := simpleKind(mp); k != "map" {
		t.Fatal(k)
	}
	om := parseItem("아이템 종류: 중첩 가능 화폐\n아이템 희귀도: 화폐\n연결의 징조\n--------\n아이템에 연결의 오브를 사용하면 소모되어\n연결부를 최대 개수만큼 생성합니다.\n")
	if k := simpleKind(om); k != "exchange" {
		t.Fatal(k, om.Full)
	}
	cd := parseItem("아이템 종류: 점술 카드\n아이템 희귀도: 점술 카드\n방패 운반자\n--------\n중첩 개수: 3/8\n--------\n종자\n")
	n, _ := propInt(cd, "중첩 개수")
	if simpleKind(cd) != "exchange" || n != 3 {
		t.Fatal(simpleKind(cd), n)
	}
	rare := parseItem("아이템 종류: 투구\n아이템 희귀도: 희귀\n맹공 왕관\n정복자의 투구\n--------\n아이템 레벨: 85\n--------\n{ 접두어 속성 부여 \"늠름한\" (등급: 2) — 생명력 }\n생명력 최대치 +115(115-129)\n")
	if simpleKind(rare) != "" {
		t.Fatal("rare")
	}
}
