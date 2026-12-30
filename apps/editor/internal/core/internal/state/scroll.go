package state

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// How far a text tab scrolls, and the scroll that follows its cursor. The UI
// works out the cells of a frame and hands these the numbers.

// FollowCursor makes the next frame scroll to the cursor.
func (a *State) FollowCursor() { a.desk.Follow() }

// fitCursor scrolls t, the current text tab, to the cursor if something asked
// to follow it (FollowCursor), and keeps the scroll inside the file. editW and
// editH are the cells of its text.
func (a *State) fitCursor(t *desk.Tab, editW, editH int) {
	if dv := a.DiffFor(t); dv != nil {
		dv.DropStaleSub(t.Buf.ScrollRow)
	}
	if a.desk.Follows() {
		if dv := a.DiffFor(t); dv != nil {
			if l := a.desk.DiffLeft(t); l != nil {
				a.ensureLeftVisible(t, dv, l, diffRows(editH))
			} else {
				h := diffRows(editH)
				EnsureCursorVisible(t.Buf, editW, h)
				dv.FollowNew(t.Buf, h)
			}
		} else if !a.FullPreview(t) { // the hidden editor is 0 wide: following it would scroll to the cursor column
			EnsureCursorVisible(t.Buf, editW, editH)
			a.keepCursorAboveUnder(t, editH)
		}
		a.desk.Stay()
	} else {
		a.keepCursorThroughNotes(t, editH)
	}
	t.Buf.ScrollRow = Clamp(t.Buf.ScrollRow, 0, a.maxScrollRow(t, editH))
	row, h, ok := a.cursorRowShown(t, editH)
	a.noteFit = noteFit{tab: t, marks: a.agent.Marks().Gen(), shown: ok && row >= 0 && row < h}
}

// noteFit is the cursor of the text tab as the last frame showed it: whether
// it was in view, and the marks (Marks.Gen) the note rows were placed by.
type noteFit struct {
	tab   *desk.Tab
	marks int
	shown bool
}

// keepCursorThroughNotes scrolls t so that its cursor stays in view when
// note rows came above it (marks put since the last frame) and pushed it out
// at the bottom. Only a cursor the last frame showed is kept: a view the
// person scrolled away from the cursor stays where it is.
func (a *State) keepCursorThroughNotes(t *desk.Tab, editH int) {
	if f := a.noteFit; f.tab != t || f.marks == a.agent.Marks().Gen() || !f.shown {
		return
	}
	b := t.Buf
	for b.ScrollRow < b.Cur.Row {
		row, h, ok := a.cursorRowShown(t, editH)
		if !ok || row < h {
			return
		}
		b.ScrollRow++
	}
}

// cursorRowShown is the row of t's view (0 = the first row of the text) that
// its cursor is on, counting the rows that hang under the lines, and the rows of the view; ok is
// false where the rows are not counted so (the base side of a diff, a full
// preview).
func (a *State) cursorRowShown(t *desk.Tab, editH int) (row, h int, ok bool) {
	b := t.Buf
	if dv := a.DiffFor(t); dv != nil {
		if a.desk.DiffLeft(t) != nil {
			return 0, 0, false
		}
		return dv.NewRow(b.Cur.Row) - dv.Start(b.ScrollRow), diffRows(editH), true
	}
	if a.FullPreview(t) {
		return 0, 0, false
	}
	return a.TextRowOf(t, b.Cur.Row), editH, true
}

// maxScrollRow is the last ScrollRow of t, a text tab whose editor is editH
// rows high. It is the one place that says how far a text tab may scroll, and
// every way of scrolling (the wheel, the cursor, half a page, a held key, the
// first change, the change bar) is clamped by it.
//
// The scroll is the buffer's row at the top, but the diff view counts in its
// own rows (the deleted lines are rows of it), so there the last scroll is the
// one that puts the last display row on the bottom row: see
// gitdiff.View.MaxScroll.
func (a *State) maxScrollRow(t *desk.Tab, editH int) int {
	if dv := a.DiffFor(t); dv != nil {
		return dv.MaxScroll(diffRows(editH))
	}
	return a.under(t).MaxScroll(len(t.Buf.Lines), editH)
}

// maxScrollRowOf is maxScrollRow for the buffer b of t, with the editor's height
// the core was given. A held scroll goes on in b also when t is another tab by
// then.
func (a *State) maxScrollRowOf(t *desk.Tab, b *buffer.Buffer) int {
	if t.IsText() && t.Buf == b {
		return a.maxScrollRow(t, a.regions.Sizes().EditRows)
	}
	return MaxScrollRow(len(b.Lines), a.regions.Sizes().EditRows)
}

// MaxScrollRow is the last first row of a view h rows high over n lines: the
// one that puts the last line on the bottom row, so the view never shows the
// empty space below the end of the file. A view with no rows (a hidden
// editor) may still start at the last line.
func MaxScrollRow(n, h int) int { return max(0, n-max(1, h)) }

// WheelEditor scrolls the current text tab by wheel rows.
func (a *State) WheelEditor(wheel int) {
	if t := a.Cur(); t != nil {
		switch t.Kind() {
		case desk.TabText:
			if a.FullPreview(t) {
				a.WheelPreview(wheel)
				break
			}
			if dv := a.DiffFor(t); dv != nil {
				dv.Wheel(t.Buf, wheel, diffRows(a.regions.Sizes().EditRows))
				break
			}
			t.Buf.ScrollRow = Clamp(t.Buf.ScrollRow+wheel, 0, a.maxScrollRow(t, a.regions.Sizes().EditRows))
		case desk.TabImage:
			// an image does not scroll
		}
	}
}

// EnsureCursorVisible adjusts scrolling so the cursor is on screen.
func EnsureCursorVisible(b *buffer.Buffer, w, h int) {
	if h <= 0 {
		return
	}
	textW := max(1, w-GutterWidth(b))
	margin := min(3, (h-1)/2)
	if b.Cur.Row < b.ScrollRow+margin {
		b.ScrollRow = max(0, b.Cur.Row-margin)
	}
	if b.Cur.Row >= b.ScrollRow+h-margin {
		b.ScrollRow = b.Cur.Row - h + margin + 1
	}
	vis := buffer.VisualCol(b.Lines[b.Cur.Row], b.Cur.Col)
	if vis < b.ScrollCol {
		b.ScrollCol = max(0, vis-textW/4)
	}
	if vis >= b.ScrollCol+textW {
		b.ScrollCol = vis - textW + 1 + textW/4
	}
}

// HscrollWheel is how many columns one horizontal wheel notch scrolls.
const HscrollWheel = 6

// ScrollCols moves the view d columns sideways without moving the cursor.
// It stops at the left edge and where the end of the longest line shows.
func (a *State) ScrollCols(t *desk.Tab, d int) {
	b := t.Buf
	textW := max(1, a.regions.Sizes().TextCols-GutterWidth(b))
	widest := 0
	for _, ln := range b.Lines {
		widest = max(widest, buffer.VisualCol(ln, len(ln)))
	}
	if dv := a.DiffFor(t); dv != nil { // the base side scrolls with it
		if dv.Split && !dv.Single { // the narrower base side decides where the end shows
			textW = max(1, min(textW, a.regions.Sizes().DiffBaseCols-GutterWidthFor(len(dv.Old))))
		}
		for _, ln := range dv.Old {
			widest = max(widest, ansi.StringWidth(strings.ReplaceAll(ln, "\t", "    ")))
		}
	}
	b.ScrollCol = Clamp(b.ScrollCol+d, 0, max(0, widest-textW))
	a.desk.Stay() // the view stays where it is, off the cursor if need be
}

// scrollHalfScreen scrolls dir (-1 left, 1 right) by half the text width,
// the sideways counterpart of Ctrl+U / Ctrl+D.
func (a *State) scrollHalfScreen(t *desk.Tab, dir int) {
	textW := max(1, a.regions.Sizes().TextCols-GutterWidth(t.Buf))
	a.ScrollCols(t, dir*max(1, textW/2))
}
