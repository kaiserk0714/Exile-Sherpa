package main

import (
	"net/http"
	"testing"
)

func TestLeftUsesMatchingWindow(t *testing.T) {
	l := &limiter{name: "t", rules: [][2]int{{4, 11}, {13, 62}, {26, 305}}}
	h := http.Header{}
	h.Set("X-Rate-Limit-Ip", "5:10:60,15:60:300,30:300:1800,600:21600:3600")
	h.Set("X-Rate-Limit-Ip-State", "1:10:0,1:60:0,2:300:0,140:21600:0")
	l.observe(h)
	if got := l.left(); got != 24 {
		t.Fatalf("남은 횟수 %d, 기대 24 (5분 창에서 2번 사용)", got)
	}
	h.Set("X-Rate-Limit-Ip-State", "1:10:0,9:60:0,26:300:0,140:21600:0")
	l.observe(h)
	if got := l.left(); got != 0 {
		t.Fatalf("남은 횟수 %d, 기대 0", got)
	}
}
