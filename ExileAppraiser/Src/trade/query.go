package main

import (
	"encoding/json"
	"strings"
)

func scopeText() string {
	switch cfg.Seller {
	case 1:
		return "전체 (창고 등록·상점 등록 모두)"
	case 2:
		return "접속 중인 판매자만"
	}
	return "상점 등록 매물만 (바로 구입 가능, 창고 등록 제외)"
}

const freshText = " · 등록 1일 이내"

func buildQuery(it *Item, fl []Filter, k int, desc ...bool) []byte {
	st := "securable"
	switch cfg.Seller {
	case 1:
		st = "any"
	case 2:
		st = "online"
	}
	q := map[string]any{"status": map[string]any{"option": st}}
	tf := map[string]any{}
	misc := map[string]any{}
	if it.Class == "시신" || it.Simple {

		if it.Disc != "" {
			q["type"] = map[string]any{"option": it.Base, "discriminator": it.Disc}
		} else if it.Base != "" {
			q["type"] = it.Base
		}
		if it.Rarity == "고유" && it.Name != "" {
			q["name"] = tradeName(it.Name)
		}
		fs := map[string]any{}
		mf := map[string]any{}
		for k, v := range it.MiscF {
			mf[k] = v
		}
		if it.MinIlvl > 0 {
			mf["ilvl"] = map[string]any{"min": it.MinIlvl}
		}
		if len(mf) > 0 {
			fs["misc_filters"] = map[string]any{"filters": mf}
		}
		if len(it.MapF) > 0 {
			fs["map_filters"] = map[string]any{"filters": it.MapF}
		}
		if !it.AnyAge {
			fs["trade_filters"] = map[string]any{"filters": map[string]any{"indexed": map[string]any{"option": "1day"}}}
		}
		if len(fs) > 0 {
			q["filters"] = fs
		}
		dir := "asc"
		if len(desc) > 0 && desc[0] {
			dir = "desc"
		}
		b, _ := json.Marshal(map[string]any{"query": q, "sort": map[string]any{"price": dir}})
		return b
	}
	if it.Rarity == "고유" {
		if it.Name != "" {
			q["name"] = tradeName(it.Name)
		}

		if it.BaseKnown && !it.NoType {
			q["type"] = it.Base
			if it.Synth {
				misc["synthesised_item"] = map[string]any{"option": "true"}
			}
		}
		tf["rarity"] = map[string]any{"option": "unique"}

		mut := "false"
		if isMutated(it.Name) {
			mut = "true"
		}
		misc["mutated"] = map[string]any{"option": mut}
	} else {
		if c := category(it.Class); c != "" {
			tf["category"] = map[string]any{"option": c}
		} else if it.BaseKnown {
			q["type"] = it.Base
		}
		tf["rarity"] = map[string]any{"option": "nonunique"}
	}

	corr := "false"
	if it.Corrupted {
		corr = "true"
	}
	misc["corrupted"] = map[string]any{"option": corr}
	wf := map[string]any{}
	if len(fl) > 0 {
		var sf []any
		seen := map[string]int{}
		for _, f := range fl {
			val := map[string]any{}
			if f.HasV {
				val["min"] = f.Min
			}
			if mx, ok := it.FMax[f.Key]; ok {
				val["max"] = mx
			}
			if strings.HasPrefix(f.ID, "weapon.") {
				if len(val) > 0 {
					wf[strings.TrimPrefix(f.ID, "weapon.")] = val
				}
				continue
			}

			if j, ok := seen[f.ID]; ok {
				old := sf[j].(map[string]any)
				ov, _ := old["value"].(map[string]any)
				if ov == nil {
					ov = map[string]any{}
				}
				if f.HasV {
					prev, _ := ov["min"].(float64)
					ov["min"] = prev + f.Min
				}
				if len(ov) > 0 {
					old["value"] = ov
				}
				continue
			}
			m := map[string]any{"id": f.ID}
			if len(val) > 0 {
				m["value"] = val
			}
			seen[f.ID] = len(sf)
			sf = append(sf, m)
		}
		if k > len(sf) {
			k = len(sf)
		}
		if len(sf) > 0 {
			q["stats"] = []any{map[string]any{"type": "count", "value": map[string]any{"min": k}, "filters": sf}}
		}
	}
	fs := map[string]any{"type_filters": map[string]any{"filters": tf}}
	if len(wf) > 0 {
		fs["weapon_filters"] = map[string]any{"filters": wf}
	}
	if len(misc) > 0 {
		fs["misc_filters"] = map[string]any{"filters": misc}
	}
	if !it.AnyAge {
		fs["trade_filters"] = map[string]any{"filters": map[string]any{"indexed": map[string]any{"option": "1day"}}}
	}
	q["filters"] = fs
	dir := "asc"
	if len(desc) > 0 && desc[0] {
		dir = "desc"
	}
	b, _ := json.Marshal(map[string]any{"query": q, "sort": map[string]any{"price": dir}})
	return b
}

func isMutated(name string) bool {
	return strings.HasPrefix(name, "삿된 ") || strings.HasPrefix(name, "Foulborn ")
}

func tradeName(name string) string {
	return strings.TrimPrefix(strings.TrimPrefix(name, "삿된 "), "Foulborn ")
}
