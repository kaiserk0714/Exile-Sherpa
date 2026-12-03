package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type exOffer struct {
	Unit    float64
	Stock   int
	Account string
	Online  bool
	Pay     string
}

func exchange(want, have string, status func(string)) ([]exOffer, int, error) {
	if w := limExch.wait(); w > 15*time.Second {
		return nil, 0, &waitErr{w}
	} else if w > 0 {
		status(fmt.Sprintf("요청 제한 때문에 %d초 기다리는 중…", int(w.Seconds())+1))
		time.Sleep(w)
	}
	body, _ := json.Marshal(map[string]any{
		"query":  map[string]any{"status": map[string]any{"option": "online"}, "have": []string{have}, "want": []string{want}},
		"sort":   map[string]any{"have": "asc"},
		"engine": "new",
	})
	b, err := doReq("POST", host+"/api/trade/exchange/"+league, body, limExch)
	if err != nil {
		return nil, 0, err
	}
	var d struct {
		Total  int `json:"total"`
		Result map[string]struct {
			Listing struct {
				Account struct {
					Name   string          `json:"name"`
					Online json.RawMessage `json:"online"`
				} `json:"account"`
				Offers []struct {
					Exchange struct {
						Currency string  `json:"currency"`
						Amount   float64 `json:"amount"`
					} `json:"exchange"`
					Item struct {
						Amount float64 `json:"amount"`
						Stock  int     `json:"stock"`
					} `json:"item"`
				} `json:"offers"`
			} `json:"listing"`
		} `json:"result"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, 0, err
	}
	var out []exOffer
	for _, r := range d.Result {
		for _, o := range r.Listing.Offers {
			c, ok := toChaos(o.Exchange.Amount, o.Exchange.Currency)
			if !ok || o.Item.Amount <= 0 {
				continue
			}
			if mine(r.Listing.Account.Name) {
				continue
			}
			cur := map[string]string{"chaos": "카오스", "divine": "디바인"}[o.Exchange.Currency]
			out = append(out, exOffer{
				Unit:    c / o.Item.Amount,
				Stock:   o.Item.Stock,
				Account: r.Listing.Account.Name,
				Online:  len(r.Listing.Account.Online) > 0 && r.Listing.Account.Online[0] == '{',
				Pay:     fmt.Sprintf("%s %s → %s개", g1(o.Exchange.Amount), cur, g1(o.Item.Amount)),
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Unit < out[j].Unit })
	return out, d.Total, nil
}
