package main

type Line struct {
	Text   string
	Color  uint32
	Right  string
	RColor uint32
	Table  bool
	Cells  []Cell
	NoRule bool
	Segs   []Cell
	Bold   bool
	Title  bool
	Sep    bool
	Click  int
	Boxes  []string
	BoxSel int
}

type Cell struct {
	Text   string
	Tag    string
	Color  uint32
	TColor uint32
	Click  int
}

func L(t string, c uint32) Line { return Line{Text: t, Color: c} }

const (
	cTitle = 0x0066CCFF
	cText  = 0x00E6E6E6
	cDim   = 0x00909090
	cGood  = 0x0080E080
	cWarn  = 0x006060FF
	cHead  = 0x00FFD080
	cStar  = 0x0040A5FF
	cPlus  = 0x0090B8D8
	cCraft = 0x00FFB4B4
	cFract = 0x0062C8E0
	cImpl  = 0x00B0B0B0
)
