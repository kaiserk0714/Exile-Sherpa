package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestEnglish(t *testing.T) {
	stats := `{"result":[{"id":"pseudo","entries":[]},{"id":"explicit","entries":[
{"id":"explicit.stat_life","text":"+# to maximum Life"},{"id":"explicit.stat_fire","text":"+#% to Fire Resistance"},
{"id":"explicit.stat_eves","text":"#% increased Evasion and Energy Shield (Local)"},{"id":"explicit.stat_sup","text":"#% chance to Suppress Spell Damage"}]},
{"id":"fractured","entries":[{"id":"fractured.stat_eves","text":"#% increased Evasion and Energy Shield (Local)"}]},
{"id":"implicit","entries":[{"id":"implicit.stat_ms","text":"#% increased Movement Speed"}]},{"id":"crafted","entries":[]},{"id":"enchant","entries":[]}]}`
	statMap, statLoc = map[string]map[string]statEntry{}, map[string]map[string]statEntry{}
	if err := parseStats([]byte(stats)); err != nil {
		t.Fatal(err)
	}
	baseNames = map[string]bool{"Two-Toned Boots": true}
	txt := "Item Class: Boots\r\nRarity: Rare\r\nDread Trail\r\nTwo-Toned Boots\r\n--------\r\nQuality: +20% (augmented)\r\nEvasion Rating: 565 (augmented)\r\nEnergy Shield: 113 (augmented)\r\n--------\r\nRequirements:\r\nLevel: 84\r\nDex: 98\r\nInt: 98\r\n--------\r\nSockets: W-W-G-W \r\n--------\r\nItem Level: 85\r\n--------\r\n{ Implicit Modifier — Speed }\r\n8(6-9)% increased Movement Speed\r\n--------\r\n{ Fractured Prefix Modifier \"Illusory\" (Tier: 1) — Defences, Evasion, Energy Shield }\r\n99(92-100)% increased Evasion and Energy Shield\r\n{ Prefix Modifier \"Robust\" (Tier: 4) — Life }\r\n+85(80-89) to maximum Life\r\n{ Suffix Modifier \"of the Volcano\" (Tier: 2) — Elemental, Fire, Resistance }\r\n+42(42-45)% to Fire Resistance\r\n{ Master Crafted Suffix Modifier \"of Craft\" (Rank: 2) }\r\n+12(11-13)% chance to Suppress Spell Damage\r\n--------\r\nFractured Item\r\n--------\r\nNote: ~b/o 35 chaos\r\n"
	it := parseItem(txt)
	if it == nil {
		t.Fatal("nil")
	}
	if it.Class != "장화" || it.Rarity != "희귀" || it.Base != "Two-Toned Boots" || it.Ilvl != 85 {
		t.Fatalf("head: %+v", it)
	}
	if len(it.Skipped) != 0 {
		t.Fatalf("skipped %v", it.Skipped)
	}
	var ids []string
	for _, f := range it.Filters {
		ids = append(ids, f.ID+"|"+f.Label)
	}
	got := strings.Join(ids, "\n")
	for _, want := range []string{"explicit.stat_life|[접두 T4]", "explicit.stat_fire|[접미 T2]", "fractured.stat_eves|[접두 분열]", "explicit.stat_sup|[접미 제작 2단계]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in\n%s", want, got)
		}
	}
	if os.Getenv("V") != "" {
		t.Log("\n" + got)
		for _, m := range it.Mods {
			t.Logf("%s | %s | %s | %s", m.Pos, m.Tag, m.Kind, m.Text)
		}
	}
}

func TestAutoPick(t *testing.T) {
	TestEnglish(t)
	txt := "Item Class: Boots\nRarity: Rare\nDread Trail\nTwo-Toned Boots\n--------\nItem Level: 85\n--------\n{ Implicit Modifier — Speed }\n8(6-9)% increased Movement Speed\n--------\n{ Fractured Prefix Modifier \"Illusory\" (Tier: 1) — Defences }\n99(92-100)% increased Evasion and Energy Shield\n{ Prefix Modifier \"Robust\" (Tier: 4) — Life }\n+85(80-89) to maximum Life\n{ Suffix Modifier \"of the Volcano\" (Tier: 2) — Elemental, Fire, Resistance }\n+42(42-45)% to Fire Resistance\n{ Master Crafted Suffix Modifier \"of Craft\" (Rank: 2) }\n+12(11-13)% chance to Suppress Spell Damage\n"
	it := parseItem(txt)
	cfg.AutoTier = 3
	got := ""
	for _, f := range it.Filters {
		if autoPick(it, f) {
			got += "1"
		} else {
			got += "0"
		}
		t.Logf("%v tier=%d kind=%s %s", autoPick(it, f), it.FTier[f.Key], it.FKind[f.Key], f.Label)
	}
	if got != "01010" {
		t.Fatalf("picks %s", got)
	}
}

func TestNoMergedTotals(t *testing.T) {
	TestEnglish(t)
	txt := "Item Class: Boots\nRarity: Rare\nDread Trail\nTwo-Toned Boots\n--------\nItem Level: 85\n--------\n{ Prefix Modifier \"Robust\" (Tier: 4) — Life }\n+85(80-89) to maximum Life\n{ Suffix Modifier \"of the Volcano\" (Tier: 2) — Elemental, Fire, Resistance }\n+42(42-45)% to Fire Resistance\n"
	it := parseItem(txt)
	if len(it.Filters) != 2 || it.Life != 85 || it.Ele != 42 {
		t.Fatalf("옵션 %d개, 합계 %g / %g", len(it.Filters), it.Life, it.Ele)
	}
	for _, f := range it.Filters {
		if strings.HasPrefix(f.ID, "pseudo.") || !strings.HasPrefix(f.Label, "[접") {
			t.Fatalf("합계로 묶였거나 접두·접미 표시가 없음: %s | %s", f.ID, f.Label)
		}
	}
}

func TestSameStatNotMerged(t *testing.T) {
	TestEnglish(t)
	txt := "Item Class: Boots\nRarity: Rare\nDread Trail\nTwo-Toned Boots\n--------\nItem Level: 85\n--------\n{ Prefix Modifier \"Robust\" (Tier: 4) — Life }\n+85(80-89) to maximum Life\n{ Prefix Modifier \"Other\" (Tier: 2) — Life }\n+20(18-22) to maximum Life\n"
	it := parseItem(txt)
	if len(it.Filters) != 2 || it.Filters[0].Tier != 4 || it.Filters[1].Tier != 2 || strings.Contains(it.Filters[0].Label, " + ") {
		t.Fatalf("줄이 합쳐졌거나 등급이 틀림: %+v", it.Filters)
	}
	cfg.AutoTier = 3
	if autoPick(it, it.Filters[0]) || !autoPick(it, it.Filters[1]) {
		t.Fatal("등급을 줄마다 따로 보지 않음")
	}
	q := string(buildQuery(it, it.Filters, 2))
	want := fmt.Sprintf(`"id":"explicit.stat_life","value":{"min":%g}`, it.Filters[0].Min+it.Filters[1].Min)
	if strings.Count(q, `"explicit.stat_life"`) != 1 || !strings.Contains(q, want) {
		t.Fatalf("조건 %s 없음: %s", want, q)
	}
}
