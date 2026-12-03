package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type searchRes struct {
	QID   string
	Total int
	IDs   []string
}

func search(it *Item, fl []Filter, k int, status func(string), desc ...bool) (*searchRes, error) {
	if w := limSearch.wait(); w > 15*time.Second {
		return nil, &waitErr{w}
	} else if w > 0 {
		status(fmt.Sprintf("요청 제한 때문에 %d초 기다리는 중…", int(w.Seconds())+1))
		time.Sleep(w)
	}
	b, err := doReq("POST", host+"/api/trade/search/"+url.PathEscape(league), buildQuery(it, fl, k, desc...), limSearch)
	if err != nil {
		return nil, err
	}
	var s struct {
		ID     string   `json:"id"`
		Total  int      `json:"total"`
		Result []string `json:"result"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &searchRes{s.ID, s.Total, s.Result}, nil
}

type listing struct {
	ID        string
	Price     float64
	Stats     map[string]float64
	Account   string
	Name      string
	Type      string
	Ilvl      int
	Indexed   time.Time
	Mods      []Mod
	Props     [][2]string
	Infl      string
	Online    bool
	Fee       int
	Instant   bool
	Whisper   string
	QID       string
	Corrupted bool
}

type rawMod struct {
	Description string `json:"description"`
	Hash        string `json:"hash"`
	Domain      string `json:"domain"`
	Mods        []struct {
		Tier string `json:"tier"`
		Name string `json:"name"`
	} `json:"mods"`
}

func addMods(l *listing, kind string, raws []json.RawMessage, local bool) {
	var list []rawMod
	for _, r := range raws {
		var m rawMod
		if json.Unmarshal(r, &m) != nil || m.Description == "" {
			var str string
			if json.Unmarshal(r, &str) != nil {
				continue
			}
			m = rawMod{Description: str}
		}
		m.Description = strings.ReplaceAll(m.Description, "\r", "")
		if m.Hash == "" && len(m.Mods) == 0 && strings.Contains(m.Description, "\n") {

			for _, ln := range strings.Split(m.Description, "\n") {
				if ln = strings.TrimSpace(ln); ln != "" {
					list = append(list, rawMod{Description: ln})
				}
			}
			continue
		}
		list = append(list, m)
	}
	for _, m := range list {
		kind := kind

		if strings.Contains(m.Hash, ".crafted.") || m.Domain == "crafted" {
			kind = "crafted"
		} else if strings.Contains(m.Hash, ".fractured.") || m.Domain == "fractured" {
			kind = "fractured"
		}
		mm := Mod{Kind: kind, Tag: map[string]string{"crafted": "제작", "fractured": "분열"}[kind]}
		if kind == "implicit" {
			mm.Pos = "고정"
		} else if len(m.Mods) > 0 && len(m.Mods[0].Tier) > 0 {
			t := m.Mods[0].Tier
			mm.Pos = map[byte]string{'P': "접두", 'S': "접미"}[t[0]]
			if mm.Pos != "" && mm.Tag == "" && len(t) > 1 && t[1:] != "0" {
				mm.Tag = "T" + t[1:]
			}
			if m.Mods[0].Name != "" {
				mm.Grp = m.Mods[0].Name + "|" + t
			}
		}

		desc := markupRe.ReplaceAllString(m.Description, "$2")
		mm.Text = strings.ReplaceAll(desc, "\n", " / ")
		mm.NKey = norm(desc)
		mm.V, mm.HasV = lineValue(desc)
		if ps := pseudoOf(mm.NKey); ps != nil {
			hyb := hybChaos.MatchString(mm.NKey)
			for _, id := range []string{pkLife, pkEle, pkChaos} {
				if mult, ok := ps[id]; ok {
					l.Stats[id] += mm.V * mult
					if !hyb {
						mm.Keys = append(mm.Keys, id)
					}
				}
			}
			if !hyb {
				l.Mods = append(l.Mods, mm)
				continue
			}
		}
		id := m.Hash
		if e, ok := lookup(kind, mm.NKey, local); ok {
			if id == "" {
				id = e.ID
			}
			if tv, ok := valueBy(desc, e.Tmpl); ok {
				mm.V, mm.HasV = tv, true
			}
		}
		if id != "" {
			v := mm.V
			if v <= 0 {
				v = 0.0001
			}
			l.Stats[keyOf(id)] += v
			mm.Keys = []string{keyOf(id)}
		}
		l.Mods = append(l.Mods, mm)
	}
}

func fetch(ids []string, qid string, local bool) ([]listing, error) {
	if w := limFetch.wait(); w > 15*time.Second {
		return nil, &waitErr{w}
	} else if w > 0 {
		time.Sleep(w)
	}
	fb, err := doReq("GET", host+"/api/trade/fetch/"+strings.Join(ids, ",")+"?query="+qid, nil, limFetch)
	if err != nil {
		return nil, err
	}
	var f struct {
		Result []struct {
			ID      string `json:"id"`
			Listing struct {
				Indexed string `json:"indexed"`
				Fee     *int   `json:"fee"`
				Whisper string `json:"whisper"`
				Account struct {
					Name   string          `json:"name"`
					Online json.RawMessage `json:"online"`
				} `json:"account"`
				Price *struct {
					Amount   float64 `json:"amount"`
					Currency string  `json:"currency"`
				} `json:"price"`
			} `json:"listing"`
			Item struct {
				Name     string `json:"name"`
				TypeLine string `json:"typeLine"`
				Ilvl     int    `json:"ilvl"`
				Props    []struct {
					Name   string  `json:"name"`
					Values [][]any `json:"values"`
				} `json:"properties"`
				Explicit  []json.RawMessage `json:"explicitMods"`
				Implicit  []json.RawMessage `json:"implicitMods"`
				Crafted   []json.RawMessage `json:"craftedMods"`
				Fractured []json.RawMessage `json:"fracturedMods"`
				Infl      map[string]bool   `json:"influences"`
				Corrupted bool              `json:"corrupted"`
				Extended  struct {
					DPS  float64 `json:"dps"`
					PDPS float64 `json:"pdps"`
					EDPS float64 `json:"edps"`
				} `json:"extended"`
			} `json:"item"`
		} `json:"result"`
	}
	if err := json.Unmarshal(fb, &f); err != nil {
		return nil, err
	}
	var out []listing
	for _, x := range f.Result {
		if x.Listing.Price == nil {
			continue
		}
		c, ok := toChaos(x.Listing.Price.Amount, x.Listing.Price.Currency)
		if !ok || mine(x.Listing.Account.Name) {
			continue
		}
		l := listing{ID: x.ID, Price: c, Stats: map[string]float64{}, Account: x.Listing.Account.Name, Name: x.Item.Name, Type: x.Item.TypeLine, Ilvl: x.Item.Ilvl}
		l.Indexed, _ = time.Parse(time.RFC3339, x.Listing.Indexed)

		l.Online = strings.HasPrefix(strings.TrimSpace(string(x.Listing.Account.Online)), "{")
		if x.Listing.Fee != nil {
			l.Fee, l.Instant = *x.Listing.Fee, true
		}
		l.Whisper, l.QID = x.Listing.Whisper, qid
		l.Corrupted = x.Item.Corrupted
		if e := x.Item.Extended; e.DPS > 0 {
			l.Stats["weapon.dps"], l.Stats["weapon.pdps"], l.Stats["weapon.edps"] = e.DPS, e.PDPS, e.EDPS
		}
		for _, pp := range x.Item.Props {
			if len(pp.Values) > 0 && len(pp.Values[0]) > 0 {
				l.Props = append(l.Props, [2]string{markupRe.ReplaceAllString(pp.Name, "$2"), fmt.Sprint(pp.Values[0][0])})
			}
		}
		for _, en := range []string{"shaper", "elder", "crusader", "redeemer", "hunter", "warlord"} {
			if x.Item.Infl[en] {
				if l.Infl != "" {
					l.Infl += "·"
				}
				l.Infl += influenceKo[en]
			}
		}
		addMods(&l, "implicit", x.Item.Implicit, local)
		addMods(&l, "fractured", x.Item.Fractured, local)
		addMods(&l, "explicit", x.Item.Explicit, local)
		addMods(&l, "crafted", x.Item.Crafted, local)
		out = append(out, l)
	}
	return out, nil
}

func errText(err error) string {
	if we, ok := err.(*waitErr); ok {
		sec := int(we.d.Seconds()) + 1
		if sec >= 60 {
			return fmt.Sprintf("요청 제한: %d분 %d초 뒤에 다시 검색할 수 있습니다. (브라우저의 거래소 검색도 같은 한도를 씁니다)", sec/60, sec%60)
		}
		return fmt.Sprintf("요청 제한: %d초 뒤에 다시 눌러 주세요.", sec)
	}
	if he, ok := err.(*httpErr); ok {
		switch he.Status {
		case 429:
			return "거래소가 요청 제한으로 막았습니다. 화면 아래의 남은 시간을 확인해 주세요."
		case 403:
			return "거래소가 접속을 막았습니다 (403). cache 폴더의 log.txt를 보내 주세요."
		case 400:
			return "거래소가 검색 조건을 거부했습니다 (400). cache 폴더의 log.txt를 보내 주세요."
		}
		return fmt.Sprintf("거래소 오류 (%d)", he.Status)
	}
	return "통신 오류: " + err.Error()
}

func mine(account string) bool {
	me := strings.TrimSpace(cfg.Account)
	if me == "" || account == "" {
		return false
	}
	if strings.EqualFold(me, account) {
		return true
	}
	if !strings.Contains(me, "#") {
		if i := strings.Index(account, "#"); i > 0 {
			return strings.EqualFold(me, account[:i])
		}
	}
	return false
}
