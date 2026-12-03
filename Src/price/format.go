package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

func fmtCx(c float64) string {
	s := fmtC(c)
	if !strings.HasSuffix(s, " 디바인") || divRate <= 0 {
		return s
	}
	whole := math.Floor(c/divRate + 1e-9)
	rest := math.Round(c - whole*divRate)
	if rest < 1 || rest >= divRate-0.5 || !strings.Contains(s, ".") {
		return s
	}
	if whole < 1 {
		return fmt.Sprintf("%s (%s 카오스)", s, comma(int(math.Round(c))))
	}
	return fmt.Sprintf("%s (%s 카오스 = %s 디바인 + %s 카오스)", s, comma(int(math.Round(c))), comma(int(whole)), comma(int(rest)))
}

func fmtC(c float64) string {
	if c >= divRate*0.95 {
		return strconv.FormatFloat(math.Round(c/divRate*10)/10, 'f', -1, 64) + " 디바인"
	}
	if c < 1 {
		return strconv.FormatFloat(math.Round(c*10)/10, 'f', -1, 64) + " 카오스"
	}
	return strconv.FormatFloat(math.Round(c), 'f', -1, 64) + " 카오스"
}

func num(i int) string {
	if i < 20 {
		return string(rune(0x2460 + i))
	}
	return fmt.Sprintf("(%d)", i+1)
}

func rangeText(p []float64) string {
	s := append([]float64{}, p...)
	sortF(s)
	if fmtC(s[0]) == fmtC(s[len(s)-1]) {
		return fmtC(s[0])
	}
	return fmtC(s[0]) + " ~ " + fmtC(s[len(s)-1])
}

func priceColor(s string) uint32 {
	if strings.Contains(s, "디바인") {
		return cTitle
	}
	return cText
}

func countText(n int) string {
	if n == 0 {
		return "없음"
	}
	if n >= 10000 {
		return "1만 건 이상"
	}
	return fmt.Sprintf("%d건", n)
}

func ago(t time.Time) string {
	if t.IsZero() {
		return "등록 시각 모름"
	}
	d := time.Since(t)
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%d분 전 등록", int(d.Minutes())+1)
	case d < 24*time.Hour:
		return fmt.Sprintf("%d시간 전 등록", int(d.Hours()))
	}
	return fmt.Sprintf("%d일 전 등록", int(d.Hours()/24))
}

func g1(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }

func comma(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func numText(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func g2(v float64) string {
	switch {
	case v >= 100:
		return comma(int(math.Round(v)))
	case v >= 10:
		return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64)
	case v >= 0.1:
		return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
	}
	return strconv.FormatFloat(math.Round(v*10000)/10000, 'f', -1, 64)
}
