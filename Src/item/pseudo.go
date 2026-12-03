package main

import (
	"regexp"
	"strings"
)

const (
	pkLife  = "pseudo.pseudo_total_life"
	pkEle   = "pseudo.pseudo_total_elemental_resistance"
	pkChaos = "pseudo.pseudo_total_chaos_resistance"
)

var hybChaos = regexp.MustCompile(`^(화염|냉기|번개) 및 카오스 저항(력)? #%$|^#% to (Fire|Cold|Lightning) and Chaos Resistances$`)

func pseudoOf(key string) map[string]float64 {
	switch {
	case key == "생명력 최대치 #" || key == "# to maximum Life":
		return map[string]float64{pkLife: 1}
	case allRes.MatchString(key):
		return map[string]float64{pkEle: 3}
	case hybChaos.MatchString(key):
		return map[string]float64{pkEle: 1, pkChaos: 1}
	case resRe.MatchString(key):
		if strings.Contains(key, " 및 ") || strings.Contains(key, " and ") {
			return map[string]float64{pkEle: 2}
		}
		return map[string]float64{pkEle: 1}
	case chaosRe.MatchString(key):
		return map[string]float64{pkChaos: 1}
	}
	return nil
}
