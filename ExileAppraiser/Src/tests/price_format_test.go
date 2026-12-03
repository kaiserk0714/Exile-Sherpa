package main

import "testing"

func TestFmtCx(t *testing.T) {
	divRate = 172
	for c, want := range map[float64]string{275: "1.6 디바인 (275 카오스 = 1 디바인 + 103 카오스)", 344: "2 디바인 (344 카오스)", 40: "40 카오스", 165: "1 디바인 (165 카오스)", 430: "2.5 디바인 (430 카오스 = 2 디바인 + 86 카오스)"} {
		if g := fmtCx(c); g != want {
			t.Errorf("%v: %q want %q", c, g, want)
		}
	}
}
