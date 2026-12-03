package main

import (
	"encoding/json"
	"net/url"
	"sync"
	"time"
)

var divRate = 145.0

var divFresh = false

var divAt time.Time

type ninjaSaved struct {
	At  int64              `json:"at"`
	Div float64            `json:"div"`
	Cur map[string]float64 `json:"cur"`
}

func saveNinja() {
	ninjaMu.Lock()
	d := ninjaSaved{ninjaAt.UnixMilli(), divRate, ninjaCur}
	b, err := json.Marshal(d)
	ninjaMu.Unlock()
	if err == nil && divFresh && len(d.Cur) > 0 {
		cacheSave("ninja-"+league, b)
	}
}

func loadNinjaCached() bool {
	raw, _ := cacheLoad("ninja-" + league)
	var d ninjaSaved
	if raw == nil || json.Unmarshal(raw, &d) != nil || len(d.Cur) == 0 || d.Div <= 20 {
		return false
	}
	at := time.UnixMilli(d.At)
	if time.Since(at) > 30*time.Minute || time.Since(at) < 0 {
		return false
	}
	ninjaMu.Lock()
	ninjaCur, ninjaAt = d.Cur, at
	ninjaMu.Unlock()
	divRate, divFresh, divAt = d.Div, true, at
	logf("ninja prices %d from cache (%s old)", len(d.Cur), time.Since(at).Round(time.Second))
	return true
}

func refreshDivine() {
	if league == "" || time.Since(divAt) < 30*time.Minute {
		return
	}
	divAt = time.Now()
	loadDivine()
	saveNinja()
}

func loadDivine() {
	b, err := doReq("GET", "https://poe.ninja/poe1/api/economy/exchange/current/overview?league="+url.QueryEscape(league)+"&type=Currency", nil, nil)
	if err != nil {
		logf("ninja: %v", err)
		return
	}
	var d struct {
		Lines []struct {
			ID string  `json:"id"`
			V  float64 `json:"primaryValue"`
		} `json:"lines"`
	}
	if json.Unmarshal(b, &d) != nil {
		return
	}
	nc := map[string]float64{}
	for _, l := range d.Lines {
		if l.ID == "divine" && l.V > 20 && l.V < 2000 {
			divRate, divFresh, divAt = l.V, true, time.Now()
		}
		if l.V > 0 {
			nc[l.ID] = l.V
		}
	}
	ninjaMu.Lock()
	for k, v := range ninjaCur {
		if _, ok := nc[k]; !ok {
			nc[k] = v
		}
	}
	ninjaCur = nc
	ninjaMu.Unlock()
	logf("divine rate %v fresh=%v", divRate, divFresh)
}

func toChaos(amount float64, cur string) (float64, bool) {
	switch cur {
	case "chaos":
		return amount, true
	case "divine":
		return amount * divRate, true
	}

	if v := ninjaPrice(cur); v > 0 {
		return amount * v, true
	}
	return 0, false
}

var (
	staticIDs = map[string]string{}
	ninjaCur  = map[string]float64{}
	ninjaAt   time.Time
	ninjaMu   sync.Mutex
)

var ninjaTypes = []string{"Fragment", "Omen", "Tattoo", "Oil", "Essence", "Fossil", "Resonator", "DeliriumOrb", "Runegraft", "AllflameEmber", "Artifact", "Astrolabe", "DivinationCard", "EnshroudingCrystal"}

func loadNinjaExtra() {
	add := map[string]float64{}
	for _, t := range ninjaTypes {
		b, err := doReq("GET", "https://poe.ninja/poe1/api/economy/exchange/current/overview?league="+url.QueryEscape(league)+"&type="+t, nil, nil)
		if err != nil {
			logf("ninja %s: %v", t, err)
			continue
		}
		var d struct {
			Lines []struct {
				ID string  `json:"id"`
				V  float64 `json:"primaryValue"`
			} `json:"lines"`
		}
		if json.Unmarshal(b, &d) != nil {
			continue
		}
		for _, l := range d.Lines {
			if l.V > 0 {
				add[l.ID] = l.V
			}
		}
	}
	ninjaMu.Lock()
	m := map[string]float64{}
	for k, v := range ninjaCur {
		m[k] = v
	}
	for k, v := range add {
		if _, ok := m[k]; !ok {
			m[k] = v
		}
	}
	ninjaCur = m
	ninjaAt = time.Now()
	ninjaMu.Unlock()
	logf("ninja prices %d", len(m))
}

func ninjaPrice(id string) float64 {
	ninjaMu.Lock()
	defer ninjaMu.Unlock()
	return ninjaCur[id]
}
