package desk

import (
	"cmp"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// point.go is the places of a text: the display rows of all of it, and the columns of
// its text, 0 being the left end of a line however far the view is scrolled sideways.

// TextTop is the display row at the top of the view of the text of t.
func (s *State) TextTop(t *Tab, h Hang) int {
	if dv := s.DiffOf(t, h); dv != nil {
		return dv.Start(t.Buf.ScrollRow)
	}
	_, top := BarRows(t, h)
	return top
}

// RowAt is the display row that line of t is on.
func (s *State) RowAt(t *Tab, line int, h Hang) int {
	if dv := s.DiffOf(t, h); dv != nil {
		return dv.NewRow(line)
	}
	return line + h.Rows.In(0, line)
}

// LineAt is the line that display row row of t shows, on the side of its diff
// that the cursor is on. ok is false when the row has none there, and line the
// one it stands for: the next line, or the last one (-1: there is none).
func (s *State) LineAt(t *Tab, row int, h Hang) (line int, ok bool) {
	dv := s.DiffFor(t, h)
	if dv == nil {
		n := len(t.Buf.Lines)
		l, under := h.Rows.LineAt(0, row)
		return min(l, n-1), !under && l < n
	}
	if s.DiffLeft(t) != nil {
		return dv.NearestOld(row), dv.HasOld(row)
	}
	return dv.NearestNew(row), dv.HasNew(row)
}

// PointAt moves the cursor of the text of t, on the side of its diff that it
// is on, to row and col, or extends the selection to it (a drag). A drag to a row
// out of view moves it by a line and to the edge of the view. A press is where it
// says also when that is out of view: a UI that scrolls by itself can be further
// than the core knows. The answer is the text whose cursor it is, nil when there was
// no line to go to, and whether the pointer is on text: a cell of a line, not the line
// numbers, the space past the last line, a row that has no line there, or in a drag one
// out of view.
func (s *State) PointAt(t *Tab, row, col int, extend bool, v Sight) (b *buffer.Buffer, onText bool) {
	b, cols := t.Buf, v.Sizes.TextCols-textline.GutterWidth(t.Buf)
	if dv, left := s.DiffFor(t, v.Hang), s.DiffLeft(t); left != nil {
		b, cols = left.Buf, v.Sizes.DiffBaseCols-textline.GutterWidthFor(len(dv.Old()))
	}
	at, first := max(0, row), t.Buf.ScrollCol // the row to go to, and the first column in view
	if extend {
		top, rows := s.TextTop(t, v.Hang), max(1, v.Sizes.EditRows)
		at = frame.Clamp(row, top, top+rows-1)
		if row != at {
			b.MoveLines(cmp.Compare(row, at), true)
		}
	}
	line, ok := s.LineAt(t, at, v.Hang)
	if line < 0 {
		return nil, false
	}
	switch {
	case extend:
		b.SetCursorDrag(line, frame.Clamp(col, first, first+max(0, cols-1)))
	case col < 0: // the line numbers
		b.StartDrag(line, first)
	default:
		b.StartDrag(line, col)
	}
	s.follow = true
	return b, row == at && ok && col >= 0
}

// WordAt is the character at row and col of t and the columns of its word. ok is false
// outside the text of a plain editor, past the end of a line too.
func (s *State) WordAt(t *Tab, row, col int, h Hang) (pos buffer.Pos, word textline.Cols, ok bool) {
	if s.DiffFor(t, h) != nil || col < 0 || row < 0 {
		return pos, word, false
	}
	line, on := s.LineAt(t, row, h)
	if !on {
		return pos, word, false
	}
	text := t.Buf.Lines[line]
	if col >= buffer.VisualCol(text, len(text), t.Buf.TabWidth()) {
		return pos, word, false
	}
	pos = buffer.Pos{Row: line, Col: buffer.ColFromVisual(text, col, t.Buf.TabWidth())}
	start, end := buffer.WordRange(text, pos.Col)
	return pos, textline.Cols{Start: start, End: end}, true
}

// PutCursor puts the cursor of t at p, or as near as its text allows, with nothing
// selected, and has the view follow it.
func (s *State) PutCursor(t *Tab, p buffer.Pos) {
	t.Buf.Anchor = nil
	t.Buf.Cur = t.Buf.ClampPos(p)
	s.follow = true
}
