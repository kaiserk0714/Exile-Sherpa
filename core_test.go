package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

const fake = `{"result":[{"id":"explicit","entries":[
{"id":"explicit.stat_3299347043","text":"생명력 최대치 +#"},
{"id":"explicit.stat_3325883026","text":"1초마다 생명력 # 재생"},
{"id":"explicit.stat_2250533757","text":"이동 속도 #% 증가"},
{"id":"explicit.stat_int","text":"지능 +#"},
{"id":"explicit.stat_light","text":"공격 시 번개 피해 #~# 추가"},
{"id":"explicit.stat_ev","text":"회피 +#"},{"id":"explicit.stat_str","text":"힘 +#"},{"id":"explicit.stat_rar","text":"아이템 희귀도 #% 증가"},{"id":"explicit.stat_rar2","text":"아이템 희귀도 +#%"},{"id":"explicit.stat_mana","text":"마나 최대치 +#"},{"id":"explicit.stat_es","text":"에너지 보호막 최대치 +# (특정)"},{"id":"explicit.stat_ares","text":"방어도 및 에너지 보호막 #% 증가 (특정)"},
{"id":"explicit.stat_evl","text":"회피 +# (특정)"}]},
{"id":"implicit","entries":[{"id":"implicit.stat_crit","text":"일반 치명타 확률 #% 증가"}]},
{"id":"crafted","entries":[{"id":"crafted.stat_int","text":"지능 +#"}]}]}`

func TestParse(t *testing.T) {
	if err := parseStats([]byte(fake)); err != nil {
		t.Fatal(err)
	}
	boots := "아이템 종류: 장화\r\n아이템 희귀도: 희귀\r\n태풍 발자취\r\n비룡비늘 장화\r\n--------\r\n방어도: 233\r\n회피: 233\r\n--------\r\n요구사항:\r\n레벨: 84\r\n힘: 98\r\n--------\r\n홈: W-W-W-R \r\n--------\r\n아이템 레벨: 85\r\n--------\r\n생명력 최대치 +126\r\n1초마다 생명력 61.7 재생\r\n냉기 저항 +46%\r\n번개 저항 +45%\r\n이동 속도 30% 증가\r\n"
	ring := "아이템 종류: 반지\r\n아이템 희귀도: 희귀\r\n불안의 손가락\r\n다이아몬드 반지\r\n--------\r\n요구사항:\r\n레벨: 67\r\n--------\r\n아이템 레벨: 85\r\n--------\r\n일반 치명타 확률 30% 증가 (implicit)\r\n--------\r\n지능 +66 (crafted)\r\n공격 시 번개 피해 2~42 추가\r\n회피 +157\r\n모든 원소 저항 +12%\r\n알 수 없는 줄 5\r\n--------\r\n분열된 아이템\r\n"
	log, _ := os.ReadFile("/mnt/user-data/uploads/Path of Exile/overlay-log.txt")
	if strings.Count(string(log), "clipboard:") < 4 {
		t.Skip("no item samples in the log")
	}
	parts := strings.Split(string(log), "clipboard:")
	samples := []string{}
	if len(parts) > 3 && parseItem(parts[1]) != nil && parseItem(parts[3]) != nil {
		samples = append(samples, parts[1], parts[3])
	}
	for _, s := range append(samples, boots, ring, ring[:0] + "아이템 종류: 반지\n아이템 희귀도: 희귀\nA\nB\n--------\n아이템 레벨: 85\n--------\n일반 치명타 확률 30% 증가\n--------\n지능 +66\n회피 +157\n") {
		it := parseItem(s)
		fmt.Printf("%s|%s|%s|%s|%d cat=%s\n", it.Class, it.Rarity, it.Name, it.Base, it.Ilvl, category(it.Class))
		for _, f := range it.Filters {
			fmt.Printf("   %s  min=%v %v  [%s]\n", f.ID, f.Min, f.HasV, f.Label)
		}
		fmt.Println("   skipped:", it.Skipped)
		fmt.Println("  ", string(buildQuery(it, it.Filters, len(it.Filters)-1)))
	}
}

func TestCombo(t *testing.T) {
	parseStats([]byte(fake))
	fl := []Filter{{ID: "pseudo.pseudo_total_life", Min: 100, HasV: true, Key: "pseudo.pseudo_total_life"}, {ID: "explicit.stat_2250533757", Min: 24, HasV: true, Key: "stat_2250533757"}, {ID: "crafted.stat_int", Min: 50, HasV: true, Key: "stat_int"}}
	mk := func(p float64, js string) listing {
		var raws []json.RawMessage
		json.Unmarshal([]byte(js), &raws)
		l := listing{ID: "x", Price: p, Stats: map[string]float64{}, Account: "acc", Type: "장화", Indexed: time.Now().Add(-3 * time.Hour)}
		addMods(&l, "explicit", raws, true)
		return l
	}
	ls := []listing{
		mk(5, `[{"description":"생명력 최대치 +126","hash":"stat.explicit.stat_3299347043"},"지능 +66"]`),
		mk(3, `[{"description":"생명력 최대치 +110","hash":"stat.explicit.stat_3299347043"},{"description":"지능 +20","hash":"stat.explicit.stat_int"}]`),
		mk(900, `[{"description":"이동 속도 30% 증가","hash":"stat.explicit.stat_2250533757"},{"description":"생명력 최대치 +101","hash":"stat.explicit.stat_3299347043"}]`),
		mk(700, `[{"description":"이동 속도 25% 증가","hash":"stat.explicit.stat_2250533757"}]`),
		mk(2, `[{"description":"이동 속도 10% 증가","hash":"stat.explicit.stat_2250533757"},{"description":"지능 +55","hash":"stat.explicit.stat_int"}]`),
	}
	for _, c := range combos(ls, fl) {
		fmt.Println(maskLabel(c.Mask, 3), len(c.Items), rangeText(prices(c.Items)))
	}
	fl[0].V, fl[1].V, fl[2].V = 126, 30, 66
	fl[0].Label, fl[1].Label, fl[2].Label = "생명력 합계 126", "이동 속도 30% 증가", "지능 +66"
	groups, gFilters = []group{{"①② 조합", 2, ls}}, fl
	gl, _ := groupLines(1, 0)
	for _, l := range gl {
		fmt.Printf("%-50s | %s\n", l.Text, l.Right)
	}
	fmt.Println("drivers", drivers(ls, fl))
}

func TestGrid(t *testing.T) {
	parseStats([]byte(fake))
	log, _ := os.ReadFile("/mnt/user-data/uploads/Path of Exile/overlay-log.txt")
	if strings.Count(string(log), "clipboard:") < 4 {
		t.Skip("no item samples in the log")
	}
	s := string(log)
	i := strings.LastIndex(s, "혐오스러운 보루")
	j := strings.LastIndex(s[:i], "clipboard:")
	k := strings.Index(s[i:], "쉐이퍼 아이템")
	it := parseItem(s[j+10 : i+k+len("쉐이퍼 아이템")])
	fmt.Println("props", it.Props, "infl", it.Influence, it.Life, it.Ele, it.Chaos, "skipped", it.Skipped)
	for _, f := range it.Filters {
		fmt.Println("  F", f.ID, f.Label)
	}
	mk := func(p float64, typ string, groups map[string]string) listing {
		l := listing{ID: "x", Price: p, Stats: map[string]float64{}, Account: "acc#1", Type: typ, Ilvl: 85, Indexed: time.Now().Add(-120 * time.Hour), Props: [][2]string{{"퀄리티", "+20%"}, {"막기 확률", "29%"}, {"방어도", "360"}}, Infl: "쉐이퍼"}
		for _, kind := range []string{"implicit", "explicit", "crafted"} {
			var raws []json.RawMessage
			json.Unmarshal([]byte(groups[kind]), &raws)
			addMods(&l, kind, raws, true)
		}
		return l
	}
	ls := []listing{mk(580, "조율된 열기 거대 방패", map[string]string{
		"implicit": `["적이 주는 피해를 막아낼 시 적 그을림"]`,
		"explicit": `[{"description":"방어도 +52","hash":"stat.explicit.stat_a","mods":[{"tier":"P1"}]},{"description":"생명력 최대치 +154","hash":"stat.explicit.stat_3299347043","mods":[{"tier":"P1"}]},{"description":"소환 가능한 토템 최대치 +1","hash":"stat.explicit.stat_t","mods":[{"tier":"P1"}]},{"description":"1초마다 생명력 127.5 재생","hash":"stat.explicit.stat_3325883026","mods":[{"tier":"S2"}]},{"description":"화염 저항 최대치 +2%","hash":"stat.explicit.stat_m","mods":[{"tier":"S2"}]},{"description":"화염 저항 +44%","hash":"stat.explicit.stat_f","mods":[{"tier":"S2"}]}]`,
		"crafted":  `[{"description":"카오스 저항 +20%","hash":"stat.crafted.stat_c","mods":[{"tier":"S1"}]}]`})}
	gmu.Lock()
	groups, gFilters, gItem = []group{{"테스트 조합", 1, ls}}, it.Filters, it
	gmu.Unlock()
	gl, _ := groupLines(1, 0)
	for _, l := range gl {
		s := fmt.Sprintf("%-14s", l.Text)
		for _, c := range l.Cells {
			s += fmt.Sprintf(" | %s [%s] %06x", c.Text, c.Tag, c.Color)
		}
		fmt.Println(s)
	}
}
