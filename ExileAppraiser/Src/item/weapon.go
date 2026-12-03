package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var dmgRange = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*-\s*(\d+(?:\.\d+)?)`)

func avgDamage(v string) float64 {
	sum := 0.0
	for _, m := range dmgRange.FindAllStringSubmatch(v, -1) {
		a, _ := strconv.ParseFloat(m[1], 64)
		b, _ := strconv.ParseFloat(m[2], 64)
		sum += (a + b) / 2
	}
	return sum
}

func setDPS(it *Item) {
	var phys, ele, chaos, aps float64
	for _, p := range it.Props {
		switch strings.TrimSpace(p[0]) {
		case "물리 피해", "Physical Damage":
			phys = avgDamage(p[1])
		case "원소 피해", "Elemental Damage":
			ele = avgDamage(p[1])
		case "카오스 피해", "Chaos Damage":
			chaos = avgDamage(p[1])
		case "초당 공격 횟수", "Attacks per Second":
			if m := numRe.FindString(p[1]); m != "" {
				aps, _ = strconv.ParseFloat(m, 64)
			}
		}
	}
	if aps <= 0 {
		return
	}
	r1 := func(v float64) float64 { return math.Round(v*10) / 10 }
	it.PDPS, it.EDPS, it.DPS = r1(phys*aps), r1(ele*aps), r1((phys+ele+chaos)*aps)
}

func dpsFilters(it *Item) []Filter {
	var out []Filter
	add := func(id, name string, v float64) {
		if v <= 0 {
			return
		}
		m := math.Floor(v * ratio())
		out = append(out, Filter{ID: "weapon." + id, Label: fmt.Sprintf("[무기] %s %g", name, v), Min: m, HasV: true, Key: "weapon." + id, V: v, Short: name})
	}
	add("pdps", "물리 DPS", it.PDPS)
	add("edps", "원소 DPS", it.EDPS)
	if it.PDPS > 0 && it.DPS > it.PDPS || it.EDPS > 0 && it.DPS > it.EDPS {
		add("dps", "전체 DPS", it.DPS)
	}
	return out
}

var dpsMod = regexp.MustCompile(`^(\[[^\]]*\] )?(물리 피해 [\d.]+% 증가|(물리|화염|냉기|번개|카오스) 피해 [\d.]+~[\d.]+ 추가|공격 속도 [\d.]+% 증가|[\d.]+% increased Physical Damage|Adds [\d.]+ to [\d.]+ (Physical|Fire|Cold|Lightning|Chaos) Damage|[\d.]+% increased Attack Speed)$`)
