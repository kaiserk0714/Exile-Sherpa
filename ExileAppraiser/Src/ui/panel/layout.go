//go:build windows

package main

import (
	"strings"
	"syscall"
	"unsafe"
)

func fontOf(l Line) uintptr {
	if l.Title {
		return fontT
	}
	if l.Bold {
		return fontB
	}
	return font
}

func textW(dc uintptr, s string) int32 {
	u, _ := syscall.UTF16FromString(s)
	var sz [2]int32
	pGetTextExtent.Call(dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	return sz[0]
}

func layout(lines []Line) ([]int32, int32) {
	ys := make([]int32, len(lines))
	y := int32(padY)
	for i, l := range lines {
		if l.Sep {
			y += sepGap
		}
		ys[i] = y
		if l.Title {
			y += titleH
		} else {
			y += rowH
		}
	}
	return ys, y + padY
}

const segGap = 22

const maxColW = 330

func wrapWords(dc uintptr, s string, maxW int32) []string {
	var out []string
	cur := ""
	flush := func() {
		if cur != "" {
			out = append(out, cur)
			cur = ""
		}
	}
	for _, word := range strings.Split(s, " ") {
		try := word
		if cur != "" {
			try = cur + " " + word
		}
		if textW(dc, try) <= maxW {
			cur = try
			continue
		}
		flush()
		if textW(dc, word) <= maxW {
			cur = word
			continue
		}
		for _, r := range word {
			if cur != "" && textW(dc, cur+string(r)) > maxW {
				flush()
			}
			cur += string(r)
		}
	}
	flush()
	return out
}

func wrapText(dc uintptr, s string, maxW int32) []string {
	if textW(dc, s) <= maxW {
		return []string{s}
	}

	var chunks []string
	rest := s
	for {
		a, b := strings.Index(rest, " / "), strings.Index(rest, " · ")
		cut, n := -1, 0
		if a >= 0 && (b < 0 || a < b) {
			cut, n = a, len(" /")
		} else if b >= 0 {
			cut, n = b, len(" ·")
		}
		if cut < 0 {
			chunks = append(chunks, rest)
			break
		}
		chunks = append(chunks, rest[:cut+n])
		rest = rest[cut+n+1:]
	}
	var out []string
	cur := ""
	for _, ch := range chunks {
		try := ch
		if cur != "" {
			try = cur + " " + ch
		}
		if textW(dc, try) <= maxW {
			cur = try
			continue
		}
		if cur != "" {
			out = append(out, cur)
			cur = ""
		}
		if textW(dc, ch) <= maxW {
			cur = ch
			continue
		}
		parts := wrapWords(dc, ch, maxW)
		out = append(out, parts[:len(parts)-1]...)
		cur = parts[len(parts)-1]
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func measure(p *panel, lines []Line, minW int32) (int32, int32, []Line) {
	dc, _, _ := pGetDC.Call(p.hwnd)
	w := minW
	var col0, colW, ncol int32
	for _, l := range lines {
		pSelectObject.Call(dc, fontOf(l))
		tw := textW(dc, l.Text)
		if l.Table {
			if tw+20 > col0 {
				col0 = tw + 20
			}
			if int32(len(l.Cells)) > ncol {
				ncol = int32(len(l.Cells))
			}
			for _, c := range l.Cells {
				cw := textW(dc, c.Text) + 30
				if c.Tag != "" {
					cw += 8 + textW(dc, c.Tag)
				}
				if cw > colW {
					colW = cw
				}
			}
			continue
		}
		if l.Right != "" {
			tw += 28 + textW(dc, l.Right)
		}
		if len(l.Boxes) == 2 {
			tw += 28 + boxW*2 + boxGap
		}
		for _, sg := range l.Segs {
			tw += textW(dc, sg.Text) + segGap
		}
		if len(l.Segs) == 0 && tw+padX*2 > w {
			w = tw + padX*2
		}
	}
	if colW < 96 {
		colW = 96
	}
	if colW > maxColW {
		colW = maxColW
	}
	var out []Line
	for _, l := range lines {
		if !l.Table {
			out = append(out, l)
			continue
		}
		pSelectObject.Call(dc, fontOf(l))
		parts := make([][]string, len(l.Cells))
		tagRow := make([]int, len(l.Cells))
		rows := 1
		for k, c := range l.Cells {
			avail := colW - 30
			parts[k] = wrapText(dc, c.Text, avail)
			tagRow[k] = len(parts[k]) - 1

			if c.Tag != "" && textW(dc, parts[k][tagRow[k]])+8+textW(dc, c.Tag) > avail {
				parts[k] = append(parts[k], "")
				tagRow[k]++
			}
			if len(parts[k]) > rows {
				rows = len(parts[k])
			}
		}
		for r := 0; r < rows; r++ {
			nl := l
			nl.Cells = make([]Cell, len(l.Cells))
			nl.NoRule = r < rows-1
			if r > 0 {
				nl.Text, nl.Sep = "", false
			}
			for k, c := range l.Cells {
				cc := Cell{Color: c.Color, TColor: c.TColor, Click: c.Click}
				if r < len(parts[k]) {
					cc.Text = parts[k][r]
					if r == tagRow[k] {
						cc.Tag = c.Tag
					}
				}
				nl.Cells[k] = cc
			}
			out = append(out, nl)
		}
	}
	p.col0, p.colW = col0, colW
	if tw := padX*2 + col0 + ncol*colW; ncol > 0 && tw > w {
		w = tw
	}

	var out2 []Line
	for _, l := range out {
		if len(l.Segs) == 0 {
			out2 = append(out2, l)
			continue
		}
		pSelectObject.Call(dc, fontOf(l))
		cur := l
		cur.Segs = nil
		x := int32(0)
		for _, sg := range l.Segs {
			sw := textW(dc, sg.Text) + segGap
			if x > 0 && x+sw > w-padX*2 {
				out2 = append(out2, cur)
				cur = Line{}
				x = 0
			}
			cur.Segs = append(cur.Segs, sg)
			x += sw
		}
		out2 = append(out2, cur)
	}
	out = out2
	pReleaseDC.Call(p.hwnd, dc)
	_, h := layout(out)
	return w, h, out
}

func rowAt(p *panel, y int32) int {
	mu.Lock()
	lines := p.lines
	mu.Unlock()
	ys, _ := layout(lines)
	for i := range lines {
		if y >= ys[i]-2 && y < ys[i]+rowH-2 {
			return i
		}
	}
	return -1
}

func cellAt(p *panel, x int32) int {
	if p.colW <= 0 || x < padX+p.col0 {
		return -1
	}
	return int((x - padX - p.col0) / p.colW)
}
