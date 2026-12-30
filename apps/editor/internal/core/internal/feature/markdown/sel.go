package markdown

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
)

// Text of the Markdown preview picked with the mouse. A press on the preview
// starts it, a drag widens it, and the release copies what it covers, as the
// agent panel and the hover popup do. Copying takes the text as a browser
// copies a rendered page (Copy): no bullets, borders or rules, the cells of
// a table separated by tabs, and the rows of a paragraph cut by the width
// joined up again.

// TextPos is a cell of the shown text: Row indexes the whole text, so it stays
// on the same text while the view scrolls.
type TextPos struct{ Row, Col int }

func (p TextPos) less(q TextPos) bool {
	return p.Row < q.Row || p.Row == q.Row && p.Col < q.Col
}

// Sel is the picked text of one preview. A is where the drag started and B
// where it is now, both cells of the rendered document and both included (Row
// counts its rows, so the selection stays on the same text while the preview
// scrolls; Col counts the columns of the preview text). It belongs to the
// document it was made in: when the preview, the width, the buffer or an image
// of the preview changes, it is nothing.
type Sel struct {
	on       bool // something is selected and drawn
	dragging bool
	a, b     TextPos

	of       *Preview
	w        int
	ver, gen int
	// details is 1 + the ID of the <details> whose summary the press was on,
	// or 0: a release with no drag opens or closes it
	details int
}

// Dragging reports whether the pointer is selecting text.
func (s *State) Dragging() bool { return s.sel.dragging }

// DropSel ends the selection.
func (s *State) DropSel() {
	s.sel = Sel{
		on:       false,
		dragging: false,
		a:        TextPos{Row: 0, Col: 0},
		b:        TextPos{Row: 0, Col: 0},
		of:       nil,
		w:        0,
		ver:      0,
		gen:      0,
		details:  0,
	}
}

// EndDrag ends the drag, as when its release was lost. What is selected stays.
func (s *State) EndDrag() { s.sel.dragging = false }

// selLive reports whether the selection is of the document v shows now.
func (s *State) selLive(v Shown) bool {
	l := s.sel
	return l.of != nil && l.of == v.Preview && l.w == v.Width && l.ver == v.Buf.Version && l.gen == s.gen
}

// clampPos keeps p on the rows and columns of v.
func (s *State) clampPos(v Shown, p TextPos) TextPos {
	n := len(s.doc(v).Lines)
	return TextPos{Row: max(0, min(p.Row, n-1)), Col: max(0, min(p.Col, v.Width-1))}
}

// SelStart starts a selection at cell p of v.
func (s *State) SelStart(v Shown, p TextPos) {
	details := 0
	if id, onSummary := s.detailsAt(v, p.Row); onSummary { // before the clamp: a press below the text is on no summary
		details = id + 1
	}
	p = s.clampPos(v, p)
	s.sel = Sel{
		on:       false,
		dragging: true,
		a:        p,
		b:        p,
		of:       v.Preview,
		w:        v.Width,
		ver:      v.Buf.Version,
		gen:      s.gen,
		details:  details,
	}
}

// SelMove moves the end of the selection being dragged to cell p of v. The
// release copies the text it covers, or, with no drag, opens or closes the
// <details> whose summary was pressed. When v is no longer the preview the drag
// began in (another tab, a resize, an edit), the selection ends.
func (s *State) SelMove(v Shown, p TextPos, release bool) []Outcome {
	l := &s.sel
	if !l.dragging {
		return nil
	}
	if !s.selLive(v) {
		s.DropSel()
		return nil
	}
	l.b = s.clampPos(v, p)
	l.on = l.a != l.b
	if !release {
		return nil
	}
	l.dragging = false
	if !l.on {
		if l.details > 0 {
			s.toggleDetails(v, l.details-1)
		}
		return nil
	}
	txt := selText(s.doc(v), l.a, l.b, l.w)
	if txt == "" {
		return nil
	}
	return []Outcome{Copied{Text: txt}}
}

// SelCols returns the columns [s0, s1) of row of v, the line l, that are drawn
// selected; s0 == s1 when none are.
func (s *State) SelCols(v Shown, row int, l style.Line) (int, int) {
	a, b := s.sel.a, s.sel.b
	if b.less(a) {
		a, b = b, a
	}
	if !s.sel.on || !s.selLive(v) || row < a.Row || row > b.Row {
		return 0, 0
	}
	c0, c1 := 0, v.Width
	if row == a.Row {
		c0 = a.Col
	}
	if row == b.Row {
		c1 = b.Col + 1
	}
	return snapCols(linePlain(l), c0, c1)
}

// snapCols widens the columns [c0, c1) to whole characters of plain.
func snapCols(plain string, c0, c1 int) (int, int) {
	x := 0
	s0, s1 := c0, c1
	for _, w := range cells.Graphemes(plain) {
		if x < c0 && x+w > c0 {
			s0 = x
		}
		if x < c1 && x+w > c1 {
			s1 = x + w
		}
		x += w
	}
	return s0, s1
}

// CutCols returns the characters of plain that cover columns [c0, c1).
func CutCols(plain string, c0, c1 int) string {
	var sb strings.Builder
	x := 0
	for ch, w := range cells.Graphemes(plain) {
		if x < c1 && x+w > c0 {
			sb.WriteString(ch)
		}
		x += w
	}
	return sb.String()
}

// linePlain is the text of a row of the preview as it is drawn.
func linePlain(l style.Line) string {
	var sb strings.Builder
	for _, sp := range l.Spans {
		sb.WriteString(cells.Visible(sp.Text))
	}
	return sb.String()
}

// selText is the text from cell a to cell b of doc, both included, as
// Copy says each row is copied.
func selText(doc Doc, a, b TextPos, w int) string {
	if b.less(a) {
		a, b = b, a
	}
	type line struct {
		text string
		gap  bool // the empty line between blocks, which the ends leave out
	}
	var lines []line
	var cells []string // the cells of the table row being read
	var picked []bool  // which of them the selection covers
	flushCells := func() {
		if cells == nil {
			return
		}
		var out []string
		for ci, c := range cells {
			if picked[ci] {
				out = append(out, c)
			}
		}
		if out != nil {
			lines = append(lines, line{text: strings.Join(out, "\t"), gap: false})
		}
		cells, picked = nil, nil
	}
	lastGap := func() bool { return len(lines) > 0 && lines[len(lines)-1].gap }
	for i := a.Row; i <= b.Row && i < len(doc.Lines) && i < len(doc.Copy); i++ {
		c := doc.Copy[i]
		plain := linePlain(doc.Lines[i])
		c0, c1 := 0, w
		if i == a.Row {
			c0 = a.Col
		}
		if i == b.Row {
			c1 = b.Col + 1
		}
		if c.Skip {
			flushCells()
			continue
		}
		if c.Cells != nil {
			if !c.Cont || len(cells) != len(c.Cells) {
				flushCells()
				cells, picked = make([]string, len(c.Cells)), make([]bool, len(c.Cells))
			}
			for ci, x := range c.Cells {
				from, to := max(c0, x[0]), min(c1, x[1])
				if from >= to {
					continue
				}
				picked[ci] = true
				seg := strings.TrimSpace(CutCols(plain, from, to))
				if seg == "" {
					continue
				}
				if cells[ci] != "" && ci < len(c.CellSpace) && c.CellSpace[ci] {
					seg = " " + seg
				}
				cells[ci] += seg
			}
			continue
		}
		flushCells()
		var seg string
		if c.Exact {
			seg = CutCols(plain, max(c0, c.From), min(c1, c.To))
		} else {
			to := c1
			if c.To > 0 {
				to = min(c1, c.To)
			}
			seg = strings.Trim(CutCols(plain, max(c0, c.From), to), " ")
		}
		if c.Cont && len(lines) > 0 {
			if c.Space && !c.Exact && seg != "" && lines[len(lines)-1].text != "" {
				seg = " " + seg
			}
			lines[len(lines)-1].text += seg
			if seg != "" {
				lines[len(lines)-1].gap = false // the row began in the blank right of the text
			}
			continue
		}
		if seg == "" && !c.Exact {
			// the empty line between blocks; around a rule, which is left
			// out, there are two of them, and one is kept
			if !lastGap() {
				lines = append(lines, line{gap: true, text: ""})
			}
			continue
		}
		lines = append(lines, line{text: seg, gap: false})
	}
	flushCells()
	for len(lines) > 0 && lines[0].gap {
		lines = lines[1:]
	}
	for lastGap() {
		lines = lines[:len(lines)-1]
	}
	texts := make([]string, len(lines))
	for i, l := range lines {
		texts[i] = l.text
	}
	return strings.Join(texts, "\n")
}
