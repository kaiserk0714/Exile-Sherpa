package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

type statEntry struct {
	ID      string
	HasHash bool
	Tmpl    string
}

var numRe = regexp.MustCompile(`[+\-]?\d+(?:\.\d+)?`)

func norm(s string) string {
	s = numRe.ReplaceAllString(strings.TrimSpace(s), "#")
	s = strings.ReplaceAll(s, "+#", "#")
	s = strings.ReplaceAll(s, "-#", "#")
	return s
}

func loadStats() error {
	raw, err := cachedGet("stats", host+"/api/trade/data/stats")
	if err != nil {
		return err
	}
	return parseStats(raw)
}

func parseStats(raw []byte) error {
	var d struct {
		Result []struct {
			ID      string `json:"id"`
			Entries []struct {
				ID   string `json:"id"`
				Text string `json:"text"`
			} `json:"entries"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return err
	}
	for _, g := range d.Result {
		m, ml := map[string]statEntry{}, map[string]statEntry{}
		for _, e := range g.Entries {
			t := strings.Join(strings.Fields(strings.ReplaceAll(e.Text, "\n", " ")), " ")
			if len(t) > 300 {
				continue
			}
			dst := m
			if strings.HasSuffix(t, "(특정)") {
				t = strings.TrimSpace(strings.TrimSuffix(t, "(특정)"))
				dst = ml
			} else if strings.HasSuffix(t, "(Local)") {
				t = strings.TrimSpace(strings.TrimSuffix(t, "(Local)"))
				dst = ml
			}
			k := norm(t)
			if _, ok := dst[k]; !ok {
				dst[k] = statEntry{e.ID, strings.Contains(e.Text, "#"), t}
			}
		}
		statMap[g.ID], statLoc[g.ID] = m, ml
		pl := map[string]statEntry{}
		for _, src := range []map[string]statEntry{m, ml} {
			for k, e := range src {
				pk := plural(k)
				if old, ok := pl[pk]; ok && old.ID != e.ID {
					e = statEntry{}
				}
				pl[pk] = e
			}
		}
		statPl[g.ID] = pl
		ch := map[string]statEntry{}
		for _, src := range []map[string]statEntry{m, ml} {
			for k, e := range src {
				if !chanceRe.MatchString(k) {
					continue
				}
				ck := plural(chanceRe.ReplaceAllString(k, ""))
				if old, ok := ch[ck]; ok && old.ID != e.ID {
					e = statEntry{}
				}
				ch[ck] = e
			}
		}
		statCh[g.ID] = ch
	}
	if len(statMap["explicit"]) == 0 {
		return fmt.Errorf("옵션 목록이 비어 있음")
	}
	return nil
}

var baseNames = map[string]bool{}

var altItems = map[string][2]string{}

func loadItems() {
	raw, _ := cachedGet("items", host+"/api/trade/data/items")
	var d struct {
		Result []struct {
			Entries []struct {
				Type string `json:"type"`
				Text string `json:"text"`
				Name string `json:"name"`
				Disc string `json:"disc"`
			} `json:"entries"`
		} `json:"result"`
	}
	if raw == nil || json.Unmarshal(raw, &d) != nil {
		return
	}
	m := map[string]bool{}
	alt := map[string][2]string{}
	for _, g := range d.Result {
		for _, e := range g.Entries {
			if e.Type != "" {
				m[e.Type] = true
			}

			if e.Text != "" && e.Disc != "" && e.Name == "" {
				alt[e.Text] = [2]string{e.Type, e.Disc}
			}
		}
	}
	baseNames = m
	altItems = alt
	logf("base names %d", len(m))
}

func resolveBase(s string) string {
	if baseNames[s] {
		return s
	}
	best := ""
	for b := range baseNames {
		if len(b) > len(best) && strings.Contains(s, b) {
			best = b
		}
	}
	return best
}

func loadLeague() error {
	b, err := doReq("GET", host+"/api/trade/data/leagues", nil, nil)
	if err != nil {
		return err
	}
	var d struct {
		Result []struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(b, &d); err != nil || len(d.Result) == 0 {
		return fmt.Errorf("리그 목록을 읽지 못함")
	}
	leagues = nil
	for _, r := range d.Result {
		leagues = append(leagues, r.ID)
	}

	league = leagues[0]
	for _, l := range leagues {
		if l == cfg.League {
			league = l
		}
	}
	return nil
}

func loadStatic() {
	raw, _ := cachedGet("static", host+"/api/trade/data/static")
	var d struct {
		Result []struct {
			Entries []struct {
				ID   string `json:"id"`
				Text string `json:"text"`
			} `json:"entries"`
		} `json:"result"`
	}
	if raw == nil || json.Unmarshal(raw, &d) != nil {
		return
	}
	m := map[string]string{}
	for _, g := range d.Result {
		for _, e := range g.Entries {
			if e.ID != "" && e.Text != "" {
				if _, dup := m[e.Text]; !dup {
					m[e.Text] = e.ID
				}
			}
		}
	}
	staticIDs = m
	logf("static items %d", len(m))
}
