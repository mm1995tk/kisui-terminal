package lspui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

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

// hoverTitle is the heading of a section of kind k.
func hoverTitle(k HoverKind) msg.Msg {
	switch k {
	case HoverDiagnostic:
		return msg.T(dict.Dict.HoverSectionDiagnostic)
	case HoverSignature:
		return msg.T(dict.Dict.HoverSectionSignature)
	case HoverDoc:
		// handled after the switch
	}
	return msg.T(dict.Dict.HoverSectionDoc)
}

func hoverSeverity(sev int) msg.Msg {
	switch lspdata.SeverityOf(sev) {
	case lspdata.SeverityWarning:
		return msg.T(dict.Dict.HoverSeverityWarning)
	case lspdata.SeverityInfo:
		return msg.T(dict.Dict.HoverSeverityInfo)
	case lspdata.SeverityHint:
		return msg.T(dict.Dict.HoverSeverityHint)
	case lspdata.SeverityError:
		// handled after the switch
	}
	return msg.T(dict.Dict.HoverSeverityError)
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

// SectionRow is the line of section i's heading.
func (v HoverView) SectionRow(i int) int {
	if i < 0 || i >= len(v.secRow) {
		return 0
	}
	return v.secRow[i]
}

// NewHoverView lays text and diags out inside a box of at most boxW x boxH
// cells (borders, padding and the keys included), in the colors of the
// current theme. With fill the box is that size whatever the text is (the
// zoomed popup).
func NewHoverView(text string, diags []HoverDiag, boxW, boxH int, fill bool) HoverView {
	cw := max(boxW-4, 1)
	secs := hoverSections(text, diags, true)
	for i := range secs {
		if secs[i].kind == HoverDiagnostic {
			secs[i].sevStyle = lspdata.DiagStyle(lspdata.SeverityOf(secs[i].sev))
		}
	}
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

// InView is the rows in view when scrolled by scroll, and top, the line the first
// of them is. A zoomed popup has rows for all of its height.
func (v HoverView) InView(scroll int) (top int, lines []HoverLine) {
	top = clamp(scroll, 0, v.MaxScroll())
	for i, l := range v.lines[top:min(top+v.Height, len(v.lines))] {
		lines = append(lines, HoverLine{No: top + i, Rule: l.rule, Spans: cellSpans(l.cells), Head: v.head(l)})
	}
	for v.fill && len(lines) < v.Height {
		lines = append(lines, HoverLine{No: -1, Rule: false, Spans: nil, Head: nil})
	}
	return top, lines
}

// Total is how many lines there are, in view or not.
func (v HoverView) Total() int { return len(v.lines) }

// head is the heading l is, or nil.
func (v HoverView) head(l hoverLine) *HoverHead {
	if l.head == 0 {
		return nil
	}
	h := v.headOf(l.head - 1)
	return &h
}

// headOf is the heading of section i.
func (v HoverView) headOf(i int) HoverHead {
	s := v.secs[i]
	severity := msg.S("")
	if s.kind == HoverDiagnostic {
		severity = hoverSeverity(s.sev)
	}
	return HoverHead{Section: i, Title: hoverTitle(s.kind), Severity: severity, SevStyle: s.sevStyle}
}

// HoverPart is a section as it was written, for a UI that wraps the words itself.
type HoverPart struct {
	Head   HoverHead
	Blocks []HoverBlock
}

// HoverBlock is lines of code that follow one another, or a paragraph: lines
// with no blank one among them.
type HoverBlock struct {
	Code  bool
	Lines [][]style.Span
}

// Parts is the sections of v.
func (v HoverView) Parts() []HoverPart {
	out := make([]HoverPart, len(v.secs))
	for i, s := range v.secs {
		var blocks []HoverBlock
		apart := true // the next line begins a block
		for _, l := range s.lines {
			if isBlank(l) {
				apart = true
				continue
			}
			if n := len(blocks); apart || blocks[n-1].Code != l.code {
				blocks = append(blocks, HoverBlock{Code: l.code, Lines: nil})
			}
			last := &blocks[len(blocks)-1]
			last.Lines = append(last.Lines, cellSpans(l.cells))
			apart = false
		}
		out[i] = HoverPart{Head: v.headOf(i), Blocks: blocks}
	}
	return out
}

// cellSpans is cs in runs of one color and one link. A link is underlined, and
// the words of a heading are bold.
func cellSpans(cs []HoverCell) []style.Span {
	var spans []style.Span
	for i := 0; i < len(cs); {
		j := i
		var text strings.Builder
		for ; j < len(cs) && cs[j].St == cs[i].St && cs[j].Link == cs[i].Link; j++ {
			text.WriteRune(cs[j].R)
		}
		spans = append(spans, style.Span{
			Text:      text.String(),
			Style:     cs[i].St,
			Bg:        "",
			Bold:      cs[i].St == style.StyleHoverHead,
			Italic:    false,
			Underline: cs[i].Link != "",
			Strike:    false,
			Link:      cs[i].Link,
		})
		i = j
	}
	return spans
}

// HoverPt is a cell of the text in a hover popup: Row counts the laid-out
// lines from the first one (not from the top of the view, so a scroll does
// not move it), Col the cells from the left of the text.
type HoverPt struct{ Row, Col int }

func (p HoverPt) less(q HoverPt) bool {
	return p.Row < q.Row || (p.Row == q.Row && p.Col < q.Col)
}

// HoverSelCols is the columns [s0, s1) of line row, w cells wide, that the
// selection from a to b (either order) covers; s0 == s1 when it covers none of
// it.
func HoverSelCols(row, w int, a, b HoverPt) (s0, s1 int) {
	if b.less(a) {
		a, b = b, a
	}
	if row < a.Row || row > b.Row {
		return 0, 0
	}
	s0, s1 = 0, w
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
		s0, s1 := HoverSelCols(row, v.Width, a, b)
		var sb []rune
		for i, in := range selectedCells(l.cells, s0, s1) {
			if in {
				sb = append(sb, l.cells[i].R)
			}
		}
		out = append(out, string(sb))
	}
	return strings.Join(out, "\n")
}

// selectedCells says for each cell of a line whether the columns [s0, s1)
// cover it. A character of width 0 (a combining mark) goes with the character
// before it.
func selectedCells(cs []HoverCell, s0, s1 int) []bool {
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
