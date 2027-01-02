package desk

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// scroll.go is how far a text tab scrolls, and the scroll that follows its cursor.
//
// A scroll is the buffer's row at the top. The rows of the plain editor are not its
// lines: some hang under them (Hang). The rows of a diff are its own.

// Sight is what decides which part of a text is in view: the sizes that the UI gave,
// and what hangs under the lines of the text.
type Sight struct {
	Sizes frame.Sizes
	Hang  Hang
}

// rows is the rows of text the editor shows.
func (v Sight) rows() int { return max(0, v.Sizes.EditRows) }

// fitted is the cursor of the text tab as the last frame showed it: whether it was in
// view, the generation of the marks the note rows were placed by, whether the text was
// drawn as a diff, and the rows of the view.
type fitted struct {
	tab   *Tab
	marks int
	shown bool
	diff  bool
	rows  int
}

// Fit scrolls t, the current text tab, to the cursor if something asked to follow it
// (Follow), and keeps the scroll inside the file.
func (s *State) Fit(t *Tab, v Sight) {
	dv := s.DiffFor(t, v.Hang)
	if dv != nil {
		dv.DropStaleSub(t.Buf.ScrollRow)
	}
	if s.pushedOut(t, v, dv != nil) {
		s.follow = true
	}
	switch {
	case !s.follow:
		s.keepThroughNotes(t, v)
	case dv != nil:
		if l := s.DiffLeft(t); l != nil {
			dv.showLeft(t, l, v)
		} else {
			ShowCursor(t.Buf, v.Sizes.TextCols, v.rows())
			dv.FollowNew(t.Buf, v.rows())
		}
	case !s.FullPreview(t): // the hidden editor is 0 wide: following it would scroll to the cursor column
		ShowCursor(t.Buf, v.Sizes.TextCols, v.Sizes.EditRows)
		// further down when the rows that hang above the cursor push it below the margin
		t.Buf.ScrollRow = v.Hang.Rows.ScrollAbove(t.Buf.ScrollRow, t.Buf.Cur.Row, v.Sizes.EditRows)
	}
	s.follow = false
	t.Buf.ScrollRow = frame.Clamp(t.Buf.ScrollRow, 0, s.MaxScroll(t, v))
	row, ok := s.cursorRow(t, v)
	s.fitted = fitted{tab: t, marks: v.Hang.Gen, shown: ok && row >= 0 && row < v.Sizes.EditRows, diff: dv != nil, rows: v.Sizes.EditRows}
}

// pushedOut reports whether the cursor of t, which the last frame showed, is out of view
// since t is drawn as a diff or has fewer rows. Both come after diff mode opened, when Follow
// has been used up: the diff is read, its deleted lines go above the cursor, and a window
// measures the rows that its own bars left.
func (s *State) pushedOut(t *Tab, v Sight, diff bool) bool {
	f := s.fitted
	if f.tab != t || !f.shown || (f.diff || !diff) && v.Sizes.EditRows >= f.rows {
		return false
	}
	row, ok := s.cursorRow(t, v)
	return ok && (row < 0 || row >= v.Sizes.EditRows)
}

// showLeft scrolls the view (the rows of the buffer of t and the columns both sides
// share) so that the cursor of the left side l is on screen.
func (dv *DiffView) showLeft(t, l *Tab, v Sight) {
	l.Buf.ScrollCol = t.Buf.ScrollCol
	ShowCursor(l.Buf, v.Sizes.DiffBaseCols, v.rows())
	t.Buf.ScrollCol = l.Buf.ScrollCol
	dv.FollowOld(t.Buf, l.Buf.Cur.Row, v.rows())
}

// keepThroughNotes scrolls t so that its cursor stays in view when note rows came
// above it (marks put since the last frame) and pushed it out at the bottom. Only a
// cursor the last frame showed is kept: a view the person scrolled away from the
// cursor stays where it is.
func (s *State) keepThroughNotes(t *Tab, v Sight) {
	if f := s.fitted; f.tab != t || f.marks == v.Hang.Gen || !f.shown {
		return
	}
	b := t.Buf
	for b.ScrollRow < b.Cur.Row {
		row, ok := s.cursorRow(t, v)
		if !ok || row < v.Sizes.EditRows {
			return
		}
		b.ScrollRow++
	}
}

// cursorRow is the row of the view of t (0 = the first row of the text) that its cursor
// is on, counting the rows that hang under the lines. ok is false where the rows are
// not counted so (the base side of a diff, a full preview).
func (s *State) cursorRow(t *Tab, v Sight) (row int, ok bool) {
	b := t.Buf
	if dv := s.DiffFor(t, v.Hang); dv != nil {
		if s.DiffLeft(t) != nil {
			return 0, false
		}
		return dv.NewRow(b.Cur.Row) - dv.Start(b.ScrollRow), true
	}
	if s.FullPreview(t) {
		return 0, false
	}
	return v.Hang.Rows.RowOf(b.ScrollRow, b.Cur.Row), true
}

// MaxScroll is the last ScrollRow of the text tab t. It is the one place that says how
// far a text tab may scroll, and every way of scrolling (the wheel, the cursor, half a
// page, a held key, the first change, the change bar) is clamped by it.
//
// The scroll is the buffer's row at the top, but the diff view counts in its
// own rows (the deleted lines are rows of it), so there the last scroll is the
// one that puts the last display row on the bottom row: see
// gitdiff.View.MaxScroll.
func (s *State) MaxScroll(t *Tab, v Sight) int {
	if dv := s.DiffFor(t, v.Hang); dv != nil {
		return dv.MaxScroll(v.rows())
	}
	return v.Hang.Rows.MaxScroll(len(t.Buf.Lines), v.Sizes.EditRows)
}

// maxScrollOf is MaxScroll for the buffer b of t. A held scroll goes on in b also when
// t is another tab by then.
func (s *State) maxScrollOf(t *Tab, b *buffer.Buffer, v Sight) int {
	if t.IsText() && t.Buf == b {
		return s.MaxScroll(t, v)
	}
	return MaxScrollRow(len(b.Lines), v.Sizes.EditRows)
}

// MaxScrollRow is the last first row of a view h rows high over n lines: the
// one that puts the last line on the bottom row, so the view never shows the
// empty space below the end of the file. A view with no rows (a hidden
// editor) may still start at the last line.
func MaxScrollRow(n, h int) int { return max(0, n-max(1, h)) }

// ShowCursor scrolls b, which has w columns with its line numbers and h rows, so that
// its cursor is in view.
func ShowCursor(b *buffer.Buffer, w, h int) {
	if h <= 0 {
		return
	}
	textW := max(1, w-textline.GutterWidth(b))
	margin := min(3, (h-1)/2)
	if b.Cur.Row < b.ScrollRow+margin {
		b.ScrollRow = max(0, b.Cur.Row-margin)
	}
	if b.Cur.Row >= b.ScrollRow+h-margin {
		b.ScrollRow = b.Cur.Row - h + margin + 1
	}
	vis := b.VisualCol(b.Cur)
	if vis < b.ScrollCol {
		b.ScrollCol = max(0, vis-textW/4)
	}
	if vis >= b.ScrollCol+textW {
		b.ScrollCol = vis - textW + 1 + textW/4
	}
}

// ---- the wheel and the scroll bar ----

// Wheel scrolls the current tab by rows: its text, or its Markdown preview when that is
// shown alone.
func (s *State) Wheel(rows int, v Sight) {
	t := s.CurText()
	if t == nil { // an image does not scroll
		return
	}
	if s.FullPreview(t) {
		s.WheelPreview(rows)
		return
	}
	if dv := s.DiffFor(t, v.Hang); dv != nil {
		dv.Wheel(t.Buf, rows, v.rows())
		return
	}
	t.Buf.ScrollRow = frame.Clamp(t.Buf.ScrollRow+rows, 0, s.MaxScroll(t, v))
}

// HscrollWheel is how many columns one horizontal wheel notch scrolls.
const HscrollWheel = 6

// ScrollCols moves the view of t cols columns sideways without moving the cursor.
// It stops at the left edge and where the end of the longest line shows.
func (s *State) ScrollCols(t *Tab, cols int, v Sight) {
	b := t.Buf
	textW := max(1, v.Sizes.TextCols-textline.GutterWidth(b))
	widest := 0
	for _, ln := range b.Lines {
		widest = max(widest, buffer.VisualCol(ln, len(ln), b.TabWidth()))
	}
	if dv := s.DiffFor(t, v.Hang); dv != nil { // the base side scrolls with it
		if dv.Split() && !dv.Single() { // the narrower base side decides where the end shows
			textW = max(1, min(textW, v.Sizes.DiffBaseCols-textline.GutterWidthFor(len(dv.Old()))))
		}
		for _, ln := range dv.Old() {
			widest = max(widest, ansi.StringWidth(strings.ReplaceAll(ln, "\t", strings.Repeat(" ", b.TabWidth()))))
		}
	}
	b.ScrollCol = frame.Clamp(b.ScrollCol+cols, 0, max(0, widest-textW))
	s.follow = false // the view stays where it is, off the cursor if need be
}

// ScrollHalfScreen scrolls dir (-1 left, 1 right) by half the text width,
// the sideways counterpart of Ctrl+U / Ctrl+D.
func (s *State) ScrollHalfScreen(t *Tab, dir int, v Sight) {
	textW := max(1, v.Sizes.TextCols-textline.GutterWidth(t.Buf))
	s.ScrollCols(t, dir*max(1, textW/2), v)
}

// ScrollTo puts display row row of the text of t at the top of its view, and
// column col at its left, or as near as its lines allow. The view does not
// follow the cursor for it.
func (s *State) ScrollTo(t *Tab, row, col int, v Sight) {
	if !t.IsText() {
		return
	}
	b := t.Buf
	b.ScrollCol = max(0, col)
	if dv := s.DiffFor(t, v.Hang); dv != nil {
		dv.SetTop(b, row, v.rows())
		return
	}
	line, _ := v.Hang.Rows.LineAt(0, max(0, row))
	b.ScrollRow = frame.Clamp(line, 0, len(b.Lines)-1)
}

// PressBar scrolls the plain editor of t to the part of the file that cell i of its
// scroll bar stands for. The bar counts the rows of the editor, those that hang under
// its lines among them (BarRows).
func (s *State) PressBar(t *Tab, i int, v Sight) {
	h := v.Sizes.EditRows
	if i < 0 || i >= h {
		return
	}
	total, _ := BarRows(t, v.Hang)
	line := v.Hang.Rows.LineOf(gitdiff.BarTarget(i, h, total), len(t.Buf.Lines))
	t.Buf.ScrollRow = min(line, s.MaxScroll(t, v))
}

// BarRows is the rows the scroll bar of the plain editor of t stands
// for: all the rows of the file, its lines and the rows that hang under them, and
// the row of them at the top of the view.
func BarRows(t *Tab, h Hang) (total, top int) {
	n := len(t.Buf.Lines)
	return n + h.Rows.In(0, n), t.Buf.ScrollRow + h.Rows.In(0, t.Buf.ScrollRow)
}

// ---- the keys that scroll ----

// The scrolling that Ctrl+D and Ctrl+U ask for (editkeys says when): how far
// a file can scroll, and which rows of the screen are lines of it, depends on
// the diff view and on the rows that hang under the lines.

// Page is how many rows a page scroll moves.
func (v Sight) Page() int { return max(1, v.Sizes.EditRows-2) }

// HalfPage scrolls by half a page, for one press of Ctrl+D or Ctrl+U: the
// cursor's line goes to the middle of the screen, or the cursor stays.
func (s *State) HalfPage(t *Tab, o editkeys.HalfPage, v Sight) {
	b, n, half := t.Buf, o.Dir*v.Page()/2, v.Sizes.EditRows/2
	if o.Keep {
		s.scrollKeepCursor(t, b, n, o.Extend, v)
		return
	}
	b.MoveLines(n, o.Extend)
	top := s.MaxScroll(t, v)
	b.ScrollRow = frame.Clamp(b.Cur.Row-half, 0, top)
	if s.DiffFor(t, v.Hang) == nil { // the note rows above push the line down
		for b.ScrollRow < min(b.Cur.Row, top) && v.Hang.Rows.RowOf(b.ScrollRow, b.Cur.Row) > half {
			b.ScrollRow++
		}
	}
}

// ScrollLine scrolls one line of a held scroll, and reports whether it moved
// (not at the start or end of the file). It moves the cursor and the view one
// line together, so the cursor stays on its screen row while the text flows
// past it.
func (s *State) ScrollLine(t *Tab, o editkeys.ScrollLine, v Sight) bool {
	b := o.Buf
	if o.Keep {
		return s.scrollKeepCursor(t, b, o.Dir, o.Extend, v)
	}
	row := b.Cur.Row
	b.MoveLines(o.Dir, o.Extend)
	if b.Cur.Row == row {
		return false
	}
	b.ScrollRow = frame.Clamp(b.ScrollRow+o.Dir, 0, s.maxScrollOf(t, b, v))
	s.follow = true
	return true
}

// scrollKeepCursor scrolls the view by n lines (Ctrl+Alt+D / Ctrl+Alt+U) and
// leaves the cursor on its line. Once the line would leave the screen (within
// the same margin that keeps the cursor in view) the cursor is pushed along
// the edge. It reports whether the view moved; the view stops when the first
// or the last line is at the edge of the screen.
func (s *State) scrollKeepCursor(t *Tab, b *buffer.Buffer, n int, ext bool, v Sight) bool {
	h := v.Sizes.EditRows
	if h <= 0 {
		return false
	}
	old, end := b.ScrollRow, s.maxScrollOf(t, b, v)
	b.ScrollRow = frame.Clamp(old+n, 0, end)
	moved := b.ScrollRow != old
	margin := min(3, (h-1)/2)
	lo, hi := s.LineOn(t, b, margin, v.Hang), s.LineOn(t, b, h-1-margin, v.Hang)
	if b.ScrollRow == 0 {
		lo = 0 // the top of the file has no line above to keep in view
	}
	if b.ScrollRow == end {
		hi = len(b.Lines) - 1 // nor does the bottom have a line below
	}
	if row := frame.Clamp(b.Cur.Row, lo, max(lo, hi)); row != b.Cur.Row {
		b.MoveLines(row-b.Cur.Row, ext)
	}
	s.follow = false // the view must not be pulled back to the cursor
	return moved
}

// LineOn is the line of b the editor shows on row (0 = the first row of the text),
// counting the rows that hang under the lines when b is the text of t, shown in the
// plain editor (the diff view counts its display rows on its own).
func (s *State) LineOn(t *Tab, b *buffer.Buffer, row int, h Hang) int {
	if t.IsText() && t.Buf == b && s.DiffFor(t, h) == nil {
		l, _ := h.Rows.LineAt(b.ScrollRow, row)
		return l
	}
	return b.ScrollRow + row
}

// ---- bringing something into view ----

// ShowMatch brings the line row of t, which a match is on, into view: to the middle when
// it is out of it, or in the rows at the top that the find box may be over (over of them).
func (s *State) ShowMatch(t *Tab, row, over int, v Sight) {
	s.follow = true
	file := t.File()
	b, rows := file.Buf, v.Sizes.EditRows
	away := func(at int) bool { return at < min(over, rows/2) || at >= rows }
	dv := s.DiffFor(file, v.Hang)
	if dv == nil {
		if away(v.Hang.Rows.RowOf(b.ScrollRow, row)) {
			b.ScrollRow = max(0, row-rows/2)
		}
		return
	}
	// the view of a diff has rows of its own
	at := dv.NewRow(row)
	if t.IsBase() {
		at = dv.OldRow(row)
	}
	if away(at - dv.Start(b.ScrollRow)) {
		dv.SetTop(b, at-rows/2, v.rows())
	}
}

// ShowFirstChange puts the cursor on the first change of t, with a few rows
// above it on screen. A change that only deletes lines puts the cursor on
// the line after it.
func (s *State) ShowFirstChange(t *Tab, v Sight) {
	dv := s.DiffFor(t, v.Hang)
	if dv == nil {
		return
	}
	line, row, ok := dv.FirstChange()
	if !ok {
		return
	}
	t.Buf.GotoLine(line + 1)
	t.Buf.ScrollRow = min(dv.ScrollFor(row-3), s.MaxScroll(t, v))
	s.follow = true
}

// PlaceAt puts the cursor of t on line start alone, and scrolls t so that lines start
// to end and the bubble rows under them are in view, with a few lines above them when
// there is room. The cursor is on start, so the scroll that follows the cursor leaves
// it.
func (s *State) PlaceAt(t *Tab, start, end, bubble int, v Sight) {
	b := t.Buf
	b.ClearExtra()
	b.SetCursor(start, 0, false) // also ends the column kept for j/k and the undo step being typed
	b.ScrollCol = 0
	h := v.Sizes.EditRows
	if h <= 0 {
		s.follow = true // no size yet: follow the cursor once there is one
		return
	}
	// top is the first row in view, in the rows of the view: the buffer's
	// lines, or the diff's rows (which count the deleted lines too).
	under := v.Hang.Rows
	row := func(line int) int { return line + under.In(0, line) }
	dv := s.DiffFor(t, v.Hang)
	if dv != nil {
		row = dv.NewRow
	}
	first, last := row(start), row(end)
	if _, ok := under.Notes[end]; ok {
		last++ // the bubble hangs under the note row of the last line
	}
	top := max(0, first-3, last+bubble+1-h)
	top = min(top, first) // the first line stays in view
	if dv != nil {
		dv.StartNear(b, top)
	} else {
		b.ScrollRow = 0
		for b.ScrollRow < len(b.Lines)-1 && row(b.ScrollRow) < top {
			b.ScrollRow++
		}
	}
	b.ScrollRow = frame.Clamp(b.ScrollRow, 0, s.MaxScroll(t, v))
	s.follow = false
}

// ---- the Markdown preview ----

// FullPreview reports whether t is showing the Markdown preview alone. In
// diff mode the diff takes the whole area instead, so the buffer stays
// visible and editable.
func (s *State) FullPreview(t *Tab) bool {
	return t.IsText() && t.Preview().Mode() == markdown.PreviewFull && s.DiffFileOf(t) == nil
}

// NextPreview turns the preview of t to the next of its modes: off, beside the text,
// alone. The width of the text changes with it: the view follows the cursor again from
// the left edge, or a column scrolled to in the narrower one stays scrolled when it
// widens.
func (s *State) NextPreview(t *Tab) {
	t.Preview().Next()
	t.Buf.ScrollCol = 0
	s.follow = true
}

// WheelPreview scrolls the Markdown preview of the current tab by rows
// of the rendered document, and leaves the cursor where it is.
func (s *State) WheelPreview(rows int) {
	if t := s.CurText(); t != nil && t.Preview().Mode() != markdown.PreviewOff {
		t.Preview().Scroll(rows)
	}
}
