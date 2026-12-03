package main

import "testing"

func TestThemes(t *testing.T) {
	if len(themes) != 10 {
		t.Fatalf("테마 수 %d", len(themes))
	}
	if themes[defaultTheme].name != "02. 다크 모드" {
		t.Fatalf("기본 테마 %s", themes[defaultTheme].name)
	}
	for _, th := range themes {
		chk := func(what string, fg, bg uint32, min float64) {
			if c := contrast(fg, bg); c < min {
				t.Errorf("%s: %s 대비 %.2f < %.1f (%06x on %06x)", th.name, what, c, min, fg, bg)
			}
		}
		for _, bg := range []struct {
			n string
			c uint32
		}{{"배경", th.background}, {"패널", th.surface}, {"선택", th.surfaceSelected}, {"hover", th.surfaceHover}} {
			chk("기본 글자/"+bg.n, th.textPrimary, bg.c, 7)
			chk("보조 글자/"+bg.n, th.textSecondary, bg.c, 4.5)
			chk("소제목/"+bg.n, th.heading, bg.c, 4.5)
			chk("가격/"+bg.n, th.price, bg.c, 4.5)
			chk("성공/"+bg.n, th.success, bg.c, 4.5)
			chk("오류/"+bg.n, th.error, bg.c, 4.5)
			chk("정보/"+bg.n, th.info, bg.c, 4.5)
			for _, m := range []uint32{th.star, th.plus, th.craft, th.fract} {
				chk("옵션 종류/"+bg.n, m, bg.c, 4.5)
			}
		}
		chk("제목 띠 글자", th.headerText, th.header, 7)
		chk("제목 띠 보조", th.headerSub, th.header, 4.5)
		chk("사이드바 글자", th.textPrimary, th.sidebar, 7)
		chk("강조 버튼 글자", th.primaryText, th.primary, 4)
		chk("강조 버튼 눌림", th.primaryText, th.primaryPressed, 3)
		chk("입력 칸 글자", th.textPrimary, th.inputBackground, 7)
		chk("테두리", th.border, th.background, 1.25)
		if th.success == th.error || th.warning == th.error || th.success == th.warning {
			t.Errorf("%s: 상태 색이 겹침", th.name)
		}
		if th.light != (lum(th.background) > 0.5) {
			t.Errorf("%s: 밝기 구분 오류", th.name)
		}
	}
}

func TestThemeIndex(t *testing.T) {
	old := cfg.Theme2
	defer func() { cfg.Theme2 = old }()
	for in, want := range map[int]int{0: defaultTheme, -3: defaultTheme, 11: defaultTheme, 1: 0, 2: 1, 10: 9} {
		cfg.Theme2 = in
		if got := themeIndex(); got != want {
			t.Errorf("Theme2=%d → %d, 기대 %d", in, got, want)
		}
	}
}

func TestPow24(t *testing.T) {
	for x, want := range map[float64]float64{1: 1, 0.5: 0.189465, 0.2: 0.021022} {
		if got := pow24(x); got < want-0.0005 || got > want+0.0005 {
			t.Errorf("pow24(%v)=%v, 기대 %v", x, got, want)
		}
	}
}
