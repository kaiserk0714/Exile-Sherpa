package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestReal(t *testing.T) {
	raw, err := os.ReadFile("/mnt/user-data/uploads/Path of Exile/stats-cache.json")
	if err != nil {
		t.Skip(err)
	}
	statMap, statLoc = map[string]map[string]statEntry{}, map[string]map[string]statEntry{}
	if err := parseStats(raw); err != nil {
		t.Fatal(err)
	}
	log, _ := os.ReadFile("/mnt/user-data/uploads/Path of Exile/overlay-log.txt")
	if strings.Count(string(log), "clipboard:") < 4 {
		t.Skip("no item samples in the log")
	}
	s := string(log)
	i := strings.LastIndex(s, "clipboard:")
	txt := s[i+10:]
	fmt.Println(txt[:200])
	it := parseItem(txt)
	for _, f := range it.Filters {
		fmt.Println("  F", f.ID, f.Min, f.HasV, "|", f.Label)
	}
	fmt.Println("skipped", it.Skipped)
	fmt.Println(string(buildQuery(it, it.Filters, 4)))
	fmt.Println(strings.Count(s, "clipboard:"), "entries; tail:")
	for _, l := range strings.Split(s, "\n") {
		if !strings.Contains(l, "clipboard") && (strings.Contains(l, "->") || strings.Contains(l, "panic") || strings.Contains(l, "game") || strings.Contains(l, "divine")) {
			fmt.Println("LOG", strings.TrimSpace(l))
		}
	}
}
