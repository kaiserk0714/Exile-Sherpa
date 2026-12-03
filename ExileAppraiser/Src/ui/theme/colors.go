package main

type theme struct {
	name  string
	light bool

	background, sidebar, header, surface, surfaceHover, surfaceSelected, border, divider uint32

	primary, primaryHover, primaryPressed, primaryText uint32

	textPrimary, textSecondary, textMuted, textDisabled uint32

	inputBackground, inputBorder, inputFocus uint32

	tableHeader, tableRow, tableAlternateRow, tableHover, tableSelected uint32

	scrollbarTrack, scrollbarThumb uint32

	success, warning, error, info uint32

	chartPrimary, chartSecondary, chartGrid uint32

	frame, headerText, headerSub, heading, price uint32
	star, plus, craft, fract, impl               uint32
}

func mix(a, b uint32, t float64) uint32 {
	ch := func(sh uint) uint32 {
		x, y := float64((a>>sh)&0xff), float64((b>>sh)&0xff)
		return uint32(x+(y-x)*t+0.5) & 0xff
	}
	return ch(16)<<16 | ch(8)<<8 | ch(0)
}

func lum(c uint32) float64 {
	f := func(v uint32) float64 {
		x := float64(v&0xff) / 255
		if x <= 0.03928 {
			return x / 12.92
		}

		return pow24((x + 0.055) / 1.055)
	}
	return 0.2126*f(c>>16) + 0.7152*f(c>>8) + 0.0722*f(c)
}

func pow24(x float64) float64 {
	if x <= 0 {
		return 0
	}
	r := x
	for i := 0; i < 40; i++ {
		r = r - (r*r*r*r*r-x)/(5*r*r*r*r)
	}
	return x * x * r * r
}

func contrast(a, b uint32) float64 {
	x, y := lum(a)+0.05, lum(b)+0.05
	if x < y {
		x, y = y, x
	}
	return x / y
}

func legible(c, text uint32, grounds []uint32) uint32 {
	for i := 0; i < 20; i++ {
		ok := true
		for _, g := range grounds {
			if contrast(c, g) < 4.6 {
				ok = false
			}
		}
		if ok {
			break
		}
		c = mix(c, text, 0.08)
	}
	return c
}

func mkTheme(name string, bg, side, panel, accent, text uint32) theme {
	light := lum(bg) > 0.5
	t := theme{name: name, light: light}
	t.background, t.sidebar, t.header, t.surface = bg, side, side, panel
	t.surfaceHover = mix(panel, text, 0.06)
	t.surfaceSelected = mix(panel, accent, 0.14)
	t.border, t.divider = mix(bg, text, 0.20), mix(bg, text, 0.11)
	t.primary = accent
	if light {
		t.primaryHover, t.primaryPressed = mix(accent, 0x000000, 0.10), mix(accent, 0x000000, 0.22)
	} else {
		t.primaryHover, t.primaryPressed = mix(accent, 0xffffff, 0.14), mix(accent, 0x000000, 0.18)
	}
	t.primaryText = 0xffffff
	if contrast(0x101418, accent) > contrast(0xffffff, accent) {
		t.primaryText = 0x101418
	}
	t.textPrimary = text
	t.textSecondary, t.textMuted, t.textDisabled = mix(text, bg, 0.32), mix(text, bg, 0.46), mix(text, bg, 0.66)
	t.inputBackground, t.inputBorder, t.inputFocus = panel, t.border, accent
	t.tableHeader, t.tableRow, t.tableAlternateRow = side, panel, mix(panel, bg, 0.6)
	t.tableHover, t.tableSelected = t.surfaceHover, t.surfaceSelected
	t.scrollbarTrack, t.scrollbarThumb = side, mix(side, text, 0.30)
	if light {
		t.success, t.warning, t.error, t.info = 0x1a7f3c, 0x8a5200, 0xc62828, 0x1d5fd0
		t.star, t.plus, t.craft, t.fract, t.impl = 0xb45309, 0x7a5c2e, 0x4338ca, 0x8a6d00, t.textSecondary
	} else {
		t.success, t.warning, t.error, t.info = 0x6fdc8c, 0xffcc66, 0xff8a80, 0x7cc4ff
		t.star, t.plus, t.craft, t.fract, t.impl = 0xffa540, 0xd8b890, 0xb4b4ff, 0xe0c862, t.textSecondary
	}
	t.chartPrimary, t.chartSecondary, t.chartGrid = accent, mix(accent, text, 0.5), t.divider
	t.frame = mix(bg, text, 0.36)
	t.headerText, t.headerSub = text, mix(text, side, 0.32)
	t.heading = accent

	grounds := []uint32{t.background, t.surface, t.surfaceSelected, t.surfaceHover, t.sidebar}
	for _, c := range []*uint32{&t.textSecondary, &t.headerSub, &t.heading, &t.success, &t.warning, &t.error, &t.info, &t.star, &t.plus, &t.craft, &t.fract, &t.impl} {
		*c = legible(*c, text, grounds)
	}
	t.price = t.warning
	return t
}

var themes = []theme{
	mkTheme("01. 라이트 블루", 0xF5F7FB, 0xEDF2FA, 0xFFFFFF, 0x3478F6, 0x172033),
	mkTheme("02. 다크 모드", 0x171B22, 0x20252E, 0x292F3A, 0x9B72FF, 0xF1F3F5),
	mkTheme("03. 그린 내추럴", 0xF4F8F3, 0xE8F2E6, 0xFFFFFF, 0x328A40, 0x203326),
	mkTheme("04. 퍼플 크리에이티브", 0xF7F5FC, 0xEEE9FA, 0xFFFFFF, 0x7950F2, 0x29213D),
	mkTheme("05. 오렌지 에너지", 0xFCF8F3, 0xFFF0DF, 0xFFFFFF, 0xF58220, 0x39291E),
	mkTheme("06. 네이비 프로페셔널", 0x101D30, 0x14243B, 0x1E3048, 0x438EFF, 0xE8EFF9),
	mkTheme("07. 핑크 소프트", 0xFFF5F8, 0xFCE8EF, 0xFFFFFF, 0xE96398, 0x402D36),
	mkTheme("08. 민트 클린", 0xF1FAF9, 0xE1F5F3, 0xFFFFFF, 0x009FA6, 0x173B3C),
	mkTheme("09. 모노톤 미니멀", 0xF5F5F5, 0xEAEAEA, 0xFFFFFF, 0x333333, 0x171717),
	mkTheme("10. 다크 틸", 0x081E25, 0x0D2932, 0x15353E, 0x00D4D8, 0xE3F5F5),
}

const defaultTheme = 1

func themeIndex() int {
	if cfg.Theme2 >= 1 && cfg.Theme2 <= len(themes) {
		return cfg.Theme2 - 1
	}
	return defaultTheme
}
