package main

import (
	"regexp"
	"sort"
	"strings"
	"sync"
)

var (
	trOnce  sync.Once
	trRepl  *strings.Replacer
	trCache sync.Map
	hangul  = regexp.MustCompile(`[가-힣]`)
)

func english() bool { return cfg.Server == 1 }

func tr(s string) string {
	if !english() || s == "" || !hangul.MatchString(s) {
		return s
	}
	if v, ok := trCache.Load(s); ok {
		return v.(string)
	}
	if v, ok := trWords[strings.TrimSpace(s)]; ok {
		v = strings.Replace(s, strings.TrimSpace(s), v, 1)
		trCache.Store(s, v)
		return v
	}
	trOnce.Do(func() {
		keys := make([]string, 0, len(trWords))
		for k := range trWords {
			keys = append(keys, k)
		}

		sort.Slice(keys, func(a, b int) bool {
			if len(keys[a]) != len(keys[b]) {
				return len(keys[a]) > len(keys[b])
			}
			return keys[a] < keys[b]
		})
		var pairs []string
		for _, k := range keys {
			pairs = append(pairs, k, trWords[k])
		}
		trRepl = strings.NewReplacer(pairs...)
	})
	out := s
	for _, r := range trRules {
		out = r.re.ReplaceAllString(out, r.to)
	}
	out = trRepl.Replace(out)
	trCache.Store(s, out)
	return out
}

func trLines(in []Line) []Line {
	if !english() {
		return in
	}
	out := make([]Line, len(in))
	for i, l := range in {
		l.Text, l.Right = tr(l.Text), tr(l.Right)
		if len(l.Cells) > 0 {
			cs := make([]Cell, len(l.Cells))
			for k, c := range l.Cells {
				c.Text, c.Tag = tr(c.Text), tr(c.Tag)
				cs[k] = c
			}
			l.Cells = cs
		}
		if len(l.Segs) > 0 {
			sg := make([]Cell, len(l.Segs))
			for k, c := range l.Segs {
				c.Text, c.Tag = tr(c.Text), tr(c.Tag)
				sg[k] = c
			}
			l.Segs = sg
		}
		out[i] = l
	}
	return out
}
