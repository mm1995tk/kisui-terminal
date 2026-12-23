package core

import (
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/cells"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/markdown"
)

// Text of the Markdown preview picked with the mouse. A press on the preview
// starts it, a drag widens it, and the release copies what it covers, as the
// agent panel and the hover popup do. Copying takes the text as a browser
// copies a rendered page (MdCopy): no bullets, borders or rules, the cells of
// a table separated by tabs, and the rows of a paragraph cut by the width
// joined up again.

// PreviewSel is the picked text of one preview. A and B are cells of the
// rendered document (Row counts its rows, so the selection stays on the same
// text while the preview scrolls; Col counts the columns of the preview text).
// It belongs to the document it was made in: when the tab, the width, the
// buffer or an image of the preview changes, it is nothing.
type PreviewSel struct {
	On, Dragging bool
	A, B         TextPos

	tab      *Tab
	w        int
	ver, gen int
	// details is 1 + the ID of the <details> whose summary the press was on,
	// or 0: a release with no drag opens or closes it
	details int
}

// PreviewDragging reports whether the pointer is selecting text in the
// preview.
func (a *Core) PreviewDragging() bool { return a.PrevSel.Dragging }

// previewSelLive reports whether the selection is of the document t shows at
// width w now.
func (a *Core) previewSelLive(t *Tab, w int) bool {
	s := a.PrevSel
	return s.tab != nil && s.tab == t && s.w == w && s.ver == t.Buf.Version && s.gen == a.Previews.Gen
}

// previewDoc is the document of t's preview at width w.
func (a *Core) previewDoc(t *Tab, w int) markdown.Doc {
	if a.Previews.fresh(t, w) {
		return *t.Md.cache
	}
	return a.renderPreview(t, w)
}

// clampPreviewPos keeps p on the rows and columns of t's preview at width w.
func (a *Core) clampPreviewPos(t *Tab, w int, p TextPos) TextPos {
	n := len(a.previewDoc(t, w).Lines)
	return TextPos{Row: Clamp(p.Row, 0, max(0, n-1)), Col: Clamp(p.Col, 0, max(0, w-1))}
}

// PreviewSelStart starts a selection at cell p of t's preview, w columns of
// text wide.
func (a *Core) PreviewSelStart(t *Tab, w int, p TextPos) {
	id, onSummary := a.PreviewDetailsAt(t, w, p.Row) // before the clamp: a press below the text is on no summary
	p = a.clampPreviewPos(t, w, p)
	a.PrevSel = PreviewSel{
		Dragging: true,
		A:        p,
		B:        p,
		tab:      t,
		w:        w,
		ver:      t.Buf.Version,
		gen:      a.Previews.Gen,
		On:       false,
		details:  0,
	}
	if onSummary {
		a.PrevSel.details = id + 1
	}
}

// PreviewSelMove moves the end of the selection being dragged to cell p of
// t's preview, w columns of text wide. The release copies the text it covers.
// When the preview is no longer the one the drag began in (another tab, a
// resize, an edit), the selection ends.
func (a *Core) PreviewSelMove(t *Tab, w int, p TextPos, release bool) {
	s := &a.PrevSel
	if !s.Dragging {
		return
	}
	if !a.previewSelLive(t, w) {
		a.PrevSel = PreviewSel{
			On:       false,
			Dragging: false,
			A:        TextPos{Row: 0, Col: 0},
			B:        TextPos{Row: 0, Col: 0},
			tab:      nil,
			w:        0,
			ver:      0,
			gen:      0,
			details:  0,
		}
		return
	}
	s.B = a.clampPreviewPos(s.tab, s.w, p)
	s.On = s.A != s.B
	if !release {
		return
	}
	s.Dragging = false
	if !s.On {
		if s.details > 0 { // a click on the summary of a <details>
			a.ToggleDetails(s.tab, s.details-1)
		}
		return
	}
	if txt := previewSelText(a.previewDoc(s.tab, s.w), s.A, s.B, s.w); txt != "" {
		a.CopyText(txt)
		a.Status.Info("preview.selcopied", utf8.RuneCountInString(txt))
		a.port.SelectionCopied()
	}
}

// PreviewSelCols returns the columns [s0, s1) of row of t's preview, w
// columns wide, that are drawn selected; s0 == s1 when none are.
func (a *Core) PreviewSelCols(t *Tab, w int, row int, l style.Line) (int, int) {
	s := a.PrevSel
	if !s.On || !a.previewSelLive(t, w) {
		return 0, 0
	}
	return TextSel{
		On:       true,
		A:        s.A,
		B:        s.B,
		Dragging: false,
	}.rowCols(row, linePlain(l), w)
}

// linePlain is the text of a row of the preview as it is drawn.
func linePlain(l style.Line) string {
	var sb strings.Builder
	for _, sp := range l.Spans {
		sb.WriteString(cells.Visible(sp.Text))
	}
	return sb.String()
}

// previewSelText is the text from cell a to cell b of doc, both included, as
// MdCopy says each row is copied.
func previewSelText(doc markdown.Doc, a, b TextPos, w int) string {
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
