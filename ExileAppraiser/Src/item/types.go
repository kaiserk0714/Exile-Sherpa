package main

import (
	"strings"
)

type Filter struct {
	ID    string
	Label string
	Min   float64
	HasV  bool
	Key   string
	V     float64
	Short string
	Grp   string
	Kind  string
	Tier  int
}

func keyOf(id string) string {
	if strings.HasPrefix(id, "pseudo.") {
		return id
	}
	return id[strings.LastIndex(id, ".")+1:]
}

type Mod struct {
	Text string
	NKey string
	Pos  string
	Tag  string
	Kind string
	V    float64
	HasV bool
	Keys []string
	Grp  string
}

type Item struct {
	Class, Rarity, Name, Base string
	Ilvl                      int
	Unidentified              bool
	NoType                    bool
	MinIlvl                   int
	Full                      string
	Disc                      string
	Simple                    bool
	MiscF, MapF               map[string]any
	FMax                      map[string]float64
	FTier                     map[string]int
	FKind                     map[string]string
	AnyAge                    bool
	Corrupted                 bool
	Synth, BaseKnown          bool
	Filters                   []Filter
	Skipped                   []string
	Crafted                   []string
	Mods                      []Mod
	Props                     [][2]string
	PDPS, EDPS, DPS           float64
	Influence                 string
	Life, Ele, Chaos          float64
}

func cloneItem(it *Item) *Item {
	c := *it
	return &c
}
