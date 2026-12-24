package gui

import (
	"cmp"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
)

// maxRunes is where a line is cut: a file of one line of megabytes (a minified
// script) would stop the window.
const maxRunes = 4000

// lineMaker makes the lines of text as they are sent: the ranges, which the core
// has in runes of a line, in cells, and the looks of a line as colors.
type lineMaker struct {
	text  core.Text
	popup bool
	// selected gives the cells of a line that is only read that are selected; nil
	// when nothing is.
	selected func(core.PaneLine) (from, to int)
}

// line is l as it is sent.
func (lm lineMaker) line(l core.PaneLine) line {
	switch {
	case l.Note != "":
		return between(l.No, core.StyleMarkBg, core.VisibleText(l.Note), false)
	case l.Blank && lm.text.Side != core.SideNone: // only the other side has a line here
		return between(-1, core.StyleSideBg, "", false)
	case l.Blank:
		return between(-1, "", "", false)
	case l.Rule:
		return between(l.No, "", "", true)
	}
	spans, runes, cut := lm.spans(l)
	no := l.No
	bg, sg, fixed := lm.look(l)
	if lm.popup && lm.text.Edit != nil && sg != nil {
		no = -1 // a line that is not in the file as it is
	}
	guides, bright := guidesOf(l)
	under, after := diagnosticsOf(l, runes)
	return line{
		No: no, W: runes.at[len(runes.runes)], Spans: spans, Bg: bg, Sign: sg, Guides: guides, Bright: bright, Marked: lm.marks(l, runes), Under: under, After: after,
		Right: spansOf(l.Right), Rule: false, Note: "", Cut: cut, Fixed: fixed,
	}
}

// between is a row with no text of the file.
func between(no int, bg core.Style, note string, rule bool) line {
	return line{
		No: no, W: 0, Spans: nil, Bg: bg, Sign: nil, Guides: nil, Bright: nil, Marked: nil, Under: nil, After: nil, Right: nil, Rule: rule, Note: note,
		Cut: false, Fixed: false,
	}
}

// runeCells is the runes of a line and the first cell of each.
type runeCells struct {
	runes []rune
	at    []int // one more than runes: the end of the line is the last
}

// cell is where rune i is; past the end each one more is a cell.
func (r runeCells) cell(i int) int {
	last := len(r.at) - 1
	return r.at[core.Clamp(i, 0, last)] + max(0, i-last)
}

// add adds the runes [from, to) in color to ms, unless they are no cell.
func (r runeCells) add(ms []mark, from, to int, color core.Style) []mark {
	if m := (mark{From: r.cell(from), To: r.cell(to), Color: color}); m.From < m.To {
		return append(ms, m)
	}
	return ms
}

// spans is the text of l, with spaces for its tabs and signs for its control
// characters. cut says that it is long, and its end left out.
func (lm lineMaker) spans(l core.PaneLine) (out []span, rs runeCells, cut bool) {
	var runes []rune
	at := []int{0}
	cells := 0
	for _, s := range l.Spans {
		sp := s
		var text []rune
		for _, r := range s.Text {
			if len(runes) >= maxRunes {
				cut = true
				break
			}
			w := core.RuneWidth(r, cells)
			if r == '\t' {
				for range w {
					text = append(text, ' ')
				}
			} else {
				text = append(text, core.VisibleRune(r))
			}
			cells += w
			runes = append(runes, r)
			at = append(at, cells)
		}
		if l.Dim {
			sp.Style = core.StyleDim
		}
		if len(text) > 0 || s.Bg != "" { // a match of no width has a color and no text
			sp.Text = string(text)
			out = append(out, spanOf(sp))
		}
		if cut {
			break
		}
	}
	return out, runeCells{runes: runes, at: at}, cut
}

// look is the background of l, the sign left of its number, and whether its
// number is of another file than the cursor's.
func (lm lineMaker) look(l core.PaneLine) (bg core.Style, sg *sign, fixed bool) {
	side := lm.text.Side
	deleted := l.HasMark(core.MarkDeleted)
	changed := l.HasMark(core.MarkAdded) || l.HasMark(core.MarkModified)
	sayIt := func(text string, color core.Style) *sign {
		s := sign{Text: text, Color: color}
		return &s
	}
	if lm.popup {
		switch {
		case side == core.SideUnified && l.No < 0: // the heading of a hunk
		case deleted:
			return core.StyleDiffDelBg, sayIt("-", core.StyleDiffDelSign), false
		case changed:
			return core.StyleDiffAddBg, sayIt("+", core.StyleDiffAddSign), false
		}
		return "", nil, false
	}
	if side != core.SideNone {
		switch {
		case (changed || deleted) && l.Dim: // HEAD has drifted from its remote: gray
			bg = core.StyleSideBg
		case changed:
			bg = core.StyleDiffAddBg
		case deleted:
			bg = core.StyleDiffDelBg
		}
	}
	if l.Point {
		bg = core.StylePointBg
	}
	switch thread, diag := markOf(l, core.MarkThread), markOf(l, core.MarkDiag); {
	case l.Point:
		sg = sayIt("▌", core.StylePoint)
	case thread != "":
		sg = sayIt("●", thread)
	case deleted && l.Dim:
		sg = sayIt("-", core.StyleDim)
	case deleted:
		sg = sayIt("-", core.StyleDiffDelSign)
	case l.HasMark(core.MarkNote):
		sg = sayIt("◆", core.StyleMark)
	case diag != "":
		sg = sayIt("●", diag)
	}
	return bg, sg, deleted && side == core.SideUnified
}

// markOf is the color of the mark of l of the kind k, "" when it has none.
func markOf(l core.PaneLine, k core.MarkKind) core.Style {
	for _, m := range l.Marks {
		if m.Kind == k {
			return m.Style
		}
	}
	return ""
}

// guidesOf is the columns of the indent guides of l, those of the block of the
// cursor apart.
func guidesOf(l core.PaneLine) (guides, bright []int) {
	for _, g := range l.Guides {
		if slices.Contains(l.Bright, g) {
			bright = append(bright, g)
		} else {
			guides = append(guides, g)
		}
	}
	return guides, bright
}

// marks is what is behind parts of the text: the changed words of a diff, the
// matches of a search, and the selection of a text that is only read.
func (lm lineMaker) marks(l core.PaneLine, rs runeCells) []mark {
	var out []mark
	if !l.Dim && !l.Point {
		color := core.StyleDiffAddWordBg
		if l.HasMark(core.MarkDeleted) {
			color = core.StyleDiffDelWordBg
		}
		for _, w := range l.Words {
			out = rs.add(out, w.Start, w.End, color)
		}
	}
	if e := lm.text.Edit; e != nil && e.Query != "" {
		q := []rune(strings.ToLower(e.Query))
		for _, at := range core.MatchCols(rs.runes, q) {
			out = rs.add(out, at, at+len(q), core.StyleMatch)
		}
	}
	if lm.selected != nil {
		if from, to := lm.selected(l); from < to {
			out = append(out, mark{From: from, To: to, Color: core.StyleSelection})
		}
	}
	return out
}

// diagnosticsOf is the underlines of the diagnostics of l, and the first of them
// in words.
func diagnosticsOf(l core.PaneLine, rs runeCells) (under []mark, after *span) {
	head, ok := core.HeadDiagnostic(l.Diag)
	if !ok {
		return nil, nil // one that goes on from the line before is not underlined
	}
	ds := slices.Clone(l.Diag)
	slices.SortStableFunc(ds, func(a, b core.LineDiagnostic) int { return cmp.Compare(b.Severity, a.Severity) }) // the most severe on top
	for _, d := range ds {
		under = rs.add(under, d.Start, min(d.End, len(rs.runes)), core.DiagStyle(d.Severity))
	}
	words := spanOf(core.Span{
		Text: "● " + core.FirstLine(head.Message), Style: core.DiagStyle(head.Severity), Bg: "",
		Bold: false, Italic: false, Underline: false, Strike: false, Link: "",
	})
	return under, &words
}
