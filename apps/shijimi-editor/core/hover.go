package core

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// Hover popup colors; set by applyTheme.

// hoverLines converts hover markdown into wrapped lines at most w cells wide.
func hoverLines(text string, w int) []hoverLine { return wrapHover(parseHover(text), w) }

// wrapHover wraps each logical line to w cells. A rule and a heading are left
// as they are: the UI draws them at the popup width.
func wrapHover(lines []hoverLine, w int) []hoverLine {
	w = max(w, 1)
	var out []hoverLine
	for _, l := range lines {
		if l.rule || l.head > 0 {
			out = append(out, l)
			continue
		}
		out = append(out, wrapCells([][]HoverCell{l.cells}, w, l.code)...)
	}
	return out
}

// wrapCells wraps each logical line to w cells with cells.Wrap: a text line as
// prose, a code line cut at the width.
func wrapCells(lines [][]HoverCell, w int, code bool) []hoverLine {
	var out []hoverLine
	for _, cs := range lines {
		texts, widths := make([]string, len(cs)), make([]int, len(cs))
		for i, c := range cs {
			texts[i], widths[i] = string(c.R), cellWidth(c)
		}
		for _, r := range cells.Wrap(texts, widths, w, !code) {
			out = append(out, hoverLine{
				cells: cs[r.Start:r.End],
				code:  code,
				head:  0,
				rule:  false,
			})
		}
	}
	if len(lines) == 0 {
		out = append(out, hoverLine{
			code:  code,
			cells: nil,
			head:  0,
			rule:  false,
		})
	}
	return out
}

func cellWidth(c HoverCell) int { return ansi.StringWidth(string(c.R)) }

func cellsWidth(cs []HoverCell) int {
	w := 0
	for _, c := range cs {
		w += cellWidth(c)
	}
	return w
}

// HoverKeys is the line of keys at the bottom of the hover popup.
func HoverKeys() msg.Msg { return msg.T("hover.keys") }

// hoverTitle is the heading of a section of kind k.
func hoverTitle(k HoverKind) msg.Msg {
	switch k {
	case HoverDiagnostic:
		return msg.T("hover.sec.diagnostic")
	case HoverSignature:
		return msg.T("hover.sec.signature")
	case HoverDoc:
		// handled after the switch
	}
	return msg.T("hover.sec.doc")
}

func hoverSeverity(sev int) msg.Msg {
	switch sevRank(sev) {
	case 2:
		return msg.T("hover.sev.warning")
	case 3:
		return msg.T("hover.sev.info")
	case 4:
		return msg.T("hover.sev.hint")
	}
	return msg.T("hover.sev.error")
}

// hoverMinWidth is the narrowest text of a popup, so that a heading (the
// mark, the longest title, a severity and the copy icon) fits.
const hoverMinWidth = 30

// HoverView is a laid-out hover popup: its sections, each a heading and its
// lines, with a rule between two. The keys at the bottom stay out of the
// lines: they do not scroll.
type HoverView struct {
	lines  []hoverLine
	secs   []hoverSection
	secRow []int // the line of each section's heading
	fill   bool  // the popup keeps its whole size (zoomed)
	Width  int   // content width
	Height int   // visible rows of lines
}

// MaxScroll is the largest valid scroll offset.
func (v HoverView) MaxScroll() int { return max(0, len(v.lines)-v.Height) }

// Sections is how many sections the popup has.
func (v HoverView) Sections() int { return len(v.secs) }

// SectionRow is the line of section i's heading.
func (v HoverView) SectionRow(i int) int {
	if i < 0 || i >= len(v.secRow) {
		return 0
	}
	return v.secRow[i]
}

// NewHoverView lays text and diags out inside a box of at most boxW x boxH
// cells (borders, padding and the keys included). With fill the box is that
// size whatever the text is (the zoomed popup).
func NewHoverView(text string, diags []HoverDiag, boxW, boxH int, fill bool) HoverView {
	cw := max(boxW-4, 1)
	secs := hoverSections(text, diags, true)
	var lines []hoverLine
	var secRow []int
	for i, s := range secs {
		if i > 0 {
			lines = append(lines, hoverLine{
				rule:  true,
				cells: nil,
				code:  false,
				head:  0,
			})
		}
		secRow = append(secRow, len(lines))
		lines = append(lines, hoverLine{
			head:  i + 1,
			cells: nil,
			code:  false,
			rule:  false,
		})
		lines = append(lines, wrapHover(s.lines, cw)...)
	}
	w := min(hoverMinWidth, cw)
	for _, l := range lines {
		w = max(w, cellsWidth(l.cells))
	}
	if fill {
		w = cw
	}
	return HoverView{
		secs:   secs,
		fill:   fill,
		lines:  lines,
		secRow: secRow,
		Width:  max(w, 1),
		Height: max(boxH-4, 1), // the borders, the rule above the keys and the keys
	}
}

// Overlay is the popup as a screen.Overlay: the rows in view when scrolled by
// scroll (the rest stays in core), with View telling where they are among all
// of them. focus is the current section, copied the one just copied (-1:
// none). The caller says which pane it hangs on and from where.
func (v HoverView) Overlay(scroll, focus, copied int) screen.Overlay {
	scroll = Clamp(scroll, 0, v.MaxScroll())
	end := min(scroll+v.Height, len(v.lines))
	viewport := screen.Viewport{
		Top:   scroll,
		Rows:  v.Height,
		Cols:  v.Width,
		Total: len(v.lines),
		Left:  0,
	}
	var lines []screen.Line
	for i, l := range v.lines[scroll:end] {
		var head *screen.HoverHead
		var spans []screen.Span
		if l.head > 0 {
			sec := l.head - 1
			s := v.secs[sec]
			severity, sevStyle := msg.Msg{Key: "", Args: nil}, screen.Style("")
			if s.kind == HoverDiagnostic {
				severity, sevStyle = hoverSeverity(s.sev), DiagStyle(screen.Severity(sevRank(s.sev)))
			}
			hoverHead := screen.HoverHead{
				Title:    hoverTitle(s.kind),
				Focus:    sec == focus,
				Copied:   sec == copied,
				Severity: severity,
				SevStyle: sevStyle,
			}
			head = &hoverHead
		}
		for j := 0; j < len(l.cells); {
			k := j
			for k < len(l.cells) && l.cells[k].St == l.cells[j].St && l.cells[k].Link == l.cells[j].Link {
				k++
			}
			runes := make([]rune, 0, k-j)
			for _, c := range l.cells[j:k] {
				runes = append(runes, c.R)
			}
			spans = append(spans, screen.Span{
				Text:      string(runes),
				Style:     l.cells[j].St,
				Link:      l.cells[j].Link,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: l.cells[j].Link != "",
				Strike:    false,
			})
			j = k
		}
		lines = append(lines, screen.Line{
			No:     scroll + i,
			Rule:   l.rule,
			Spans:  spans,
			Marks:  nil,
			Diag:   nil,
			Guides: nil,
			Blank:  false,
			Words:  nil,
			Indent: 0,
			Band:   "",
			Dim:    false,
			Point:  false,
			Note:   "",
			Head:   head,
		})
	}
	for v.fill && len(lines) < v.Height { // the zoomed popup keeps its size
		lines = append(lines, screen.Line{
			No:     -1,
			Spans:  nil,
			Marks:  nil,
			Diag:   nil,
			Guides: nil,
			Blank:  false,
			Words:  nil,
			Indent: 0,
			Band:   "",
			Dim:    false,
			Rule:   false,
			Point:  false,
			Note:   "",
			Head:   nil,
		})
	}
	return screen.Overlay{
		Kind:      screen.OverlayHover,
		View:      &viewport,
		Hint:      HoverKeys(),
		Pane:      "",
		At:        nil,
		Title:     msg.Msg{Key: "", Args: nil},
		Lines:     lines,
		Items:     nil,
		Active:    0,
		Field:     nil,
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
}

// lineAt is the line under the box row row when the view is scrolled by
// scroll, or -1 when the row is not on a line.
func (v HoverView) lineAt(row, scroll int) int {
	scroll = Clamp(scroll, 0, v.MaxScroll())
	if row < 1 || row > v.Height {
		return -1
	}
	if n := scroll + row - 1; n < len(v.lines) {
		return n
	}
	return -1
}

// HeadAt is the section whose heading is on box row row (0 is the top
// border) when the view is scrolled by scroll.
func (v HoverView) HeadAt(row, scroll int) (sec int, ok bool) {
	n := v.lineAt(row, scroll)
	if n < 0 || v.lines[n].head == 0 {
		return 0, false
	}
	return v.lines[n].head - 1, true
}

// LinkAt is the URL of the link under the box cell (col, row), or "".
func (v HoverView) LinkAt(col, row, scroll int) string {
	n := v.lineAt(row, scroll)
	if n < 0 {
		return ""
	}
	x := 0
	for _, c := range v.lines[n].cells {
		w := cellWidth(c)
		if col-2 >= x && col-2 < x+w {
			return c.Link
		}
		x += w
	}
	return ""
}

// HoverPt is a cell of the text in a hover popup: Row counts the laid-out
// lines from the first one (not from the top of the view, so a scroll does
// not move it), Col the cells from the left of the text.
type HoverPt struct{ Row, Col int }

func (p HoverPt) less(q HoverPt) bool {
	return p.Row < q.Row || (p.Row == q.Row && p.Col < q.Col)
}

// PointAt is the cell of the text under the box cell (col, row), counted from
// the box's top-left corner, when the view is scrolled by scroll. A point on
// the border, the padding or past the text is brought to the nearest cell of
// the text in view, so a drag past the edge of the box stops at the edge.
func (v HoverView) PointAt(col, row, scroll int) HoverPt {
	scroll = Clamp(scroll, 0, v.MaxScroll())
	r := Clamp(row-1, 0, v.Height-1)
	return HoverPt{Row: min(scroll+r, max(len(v.lines)-1, 0)), Col: Clamp(col-2, 0, v.Width-1)}
}

// SelCols is the columns [s0, s1) of line row that the selection from a to b
// (either order) covers; s0 == s1 when it covers none of it.
func (v HoverView) SelCols(row int, a, b HoverPt) (s0, s1 int) {
	if b.less(a) {
		a, b = b, a
	}
	if row < a.Row || row > b.Row {
		return 0, 0
	}
	s0, s1 = 0, v.Width
	if row == a.Row {
		s0 = a.Col
	}
	if row == b.Row {
		s1 = b.Col + 1
	}
	return s0, s1
}

// SelText is the text the selection from a to b (either order) covers, one
// line of the popup per line. The headings and the rules between the sections
// are not text: they are left out.
func (v HoverView) SelText(a, b HoverPt) string {
	if b.less(a) {
		a, b = b, a
	}
	var out []string
	for row := a.Row; row <= b.Row && row < len(v.lines); row++ {
		l := v.lines[row]
		if l.rule || l.head > 0 {
			continue
		}
		s0, s1 := v.SelCols(row, a, b)
		var sb []rune
		for i, in := range SelectedCells(l.cells, s0, s1) {
			if in {
				sb = append(sb, l.cells[i].R)
			}
		}
		out = append(out, string(sb))
	}
	return strings.Join(out, "\n")
}

// SelectedCells says for each cell of a line whether the columns [s0, s1)
// cover it. A character of width 0 (a combining mark) goes with the character
// before it. The drawing and the copy both use this, so they agree.
func SelectedCells(cs []HoverCell, s0, s1 int) []bool {
	out := make([]bool, len(cs))
	x := 0
	prev := false
	for i, c := range cs {
		w := ansi.StringWidth(string(c.R))
		if w == 0 {
			out[i] = prev
			continue
		}
		prev = x+w > s0 && x < s1
		out[i] = prev
		x += w
	}
	return out
}

// HoverPopup is the hover popup of the language server: its text, where it
// hangs from, how it is scrolled, and the pointer that opens it.
type HoverPopup struct {
	Text   string
	Scroll int
	sec    hoverState  // the popup's diagnostics, current section and zoom (hoversec.go)
	At     *buffer.Pos // the character a mouse-triggered popup hangs from (a place in the file, not on the screen); nil = at the cursor
	Word   WordSpan    // word the pointer's pending or open hover belongs to
	Cell   ScreenPt    // last cell the pointer rested on without a button
	pos    buffer.Pos  // the character under that cell (posOK: there is one)
	posOK  bool
	Seq    int // bumped on every input; stale dwell timers and replies are dropped
}
