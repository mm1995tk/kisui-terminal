package lspui

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"

// HoverParts is what HoverPartsForTest gives.
type HoverParts struct {
	Text   *string
	Scroll *int
	At     **buffer.Pos
	Word   *WordSpan
	Cell   *ScreenPt
	Seq    *int
}

// HoverPartsForTest is the parts of the hover popup of s that only its operations change,
// for the tests of other packages.
func HoverPartsForTest(s *State) HoverParts {
	hp := &s.hover
	return HoverParts{Text: &hp.text, Scroll: &hp.scroll, At: &hp.at, Word: &hp.word, Cell: &hp.cell, Seq: &hp.seq}
}
