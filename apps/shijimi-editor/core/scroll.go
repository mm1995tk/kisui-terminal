package core

import "github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"

// How far a text tab scrolls, and the scroll that follows its cursor. The UI
// works out the cells of a frame and hands these the numbers.

// FollowCursor makes the next frame scroll to the cursor.
func (a *Core) FollowCursor() { a.Follow = true }

// FitCursor scrolls t, the current text tab, to the cursor if something asked
// to follow it (FollowCursor), and keeps the scroll inside the file. editW and
// editH are the cells of its text.
func (a *Core) FitCursor(t *Tab, editW, editH int) {
	if dv := a.DiffFor(t); dv != nil {
		dv.DropStaleSub(t.Buf.ScrollRow)
	}
	if a.Follow {
		if dv := a.DiffFor(t); dv != nil {
			if l := a.DiffLeft(t); l != nil {
				a.ensureLeftVisible(t, dv, l, diffRows(editH))
			} else {
				dv.Sub = 0
				dv.ensureVisible(t.Buf, editW, diffRows(editH))
			}
		} else if !a.FullPreview(t) { // the hidden editor is 0 wide: following it would scroll to the cursor column
			EnsureCursorVisible(t.Buf, editW, editH)
			a.keepCursorAboveUnder(t, editH)
		}
		a.Follow = false
	} else {
		a.keepCursorThroughNotes(t, editH)
	}
	t.Buf.ScrollRow = Clamp(t.Buf.ScrollRow, 0, a.maxScrollRow(t, editH))
	row, h, ok := a.cursorRowShown(t, editH)
	a.noteFit = noteFit{tab: t, marks: a.Agent.Marks.Gen(), shown: ok && row >= 0 && row < h}
}

// noteFit is the cursor of the text tab as the last frame showed it: whether
// it was in view, and the marks (Marks.Gen) the note rows were placed by.
type noteFit struct {
	tab   *Tab
	marks int
	shown bool
}

// keepCursorThroughNotes scrolls t so that its cursor stays in view when
// note rows came above it (marks put since the last frame) and pushed it out
// at the bottom. Only a cursor the last frame showed is kept: a view the
// person scrolled away from the cursor stays where it is.
func (a *Core) keepCursorThroughNotes(t *Tab, editH int) {
	if f := a.noteFit; f.tab != t || f.marks == a.Agent.Marks.Gen() || !f.shown {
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
func (a *Core) cursorRowShown(t *Tab, editH int) (row, h int, ok bool) {
	b := t.Buf
	if dv := a.DiffFor(t); dv != nil {
		if a.DiffLeft(t) != nil || len(dv.NewIdx) == 0 {
			return 0, 0, false
		}
		return dv.NewIdx[min(b.Cur.Row, len(dv.NewIdx)-1)] - dv.Start(b.ScrollRow), diffRows(editH), true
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
// DiffView.maxScroll.
func (a *Core) maxScrollRow(t *Tab, editH int) int {
	if dv := a.DiffFor(t); dv != nil {
		return dv.MaxScroll(diffRows(editH))
	}
	return a.under(t).MaxScroll(len(t.Buf.Lines), editH)
}

// maxScrollRowOf is maxScrollRow for the buffer b of the current tab, with
// the editor's height the core was given.
func (a *Core) maxScrollRowOf(b *buffer.Buffer) int {
	if t := a.CurText(); t != nil && t.Buf == b {
		return a.maxScrollRow(t, a.EditRows())
	}
	return MaxScrollRow(len(b.Lines), a.EditRows())
}

// MaxScrollRow is the last first row of a view h rows high over n lines: the
// one that puts the last line on the bottom row, so the view never shows the
// empty space below the end of the file. A view with no rows (a hidden
// editor) may still start at the last line.
func MaxScrollRow(n, h int) int { return max(0, n-max(1, h)) }

// WheelEditor scrolls the current text tab by wheel rows.
func (a *Core) WheelEditor(wheel int) {
	if t := a.Cur(); t != nil {
		switch t.Kind() {
		case TabText:
			if a.FullPreview(t) {
				a.WheelPreview(wheel)
				break
			}
			if dv := a.DiffFor(t); dv != nil && len(dv.NewIdx) > 0 {
				dv.Wheel(t.Buf, wheel, diffRows(a.EditRows()))
				break
			}
			t.Buf.ScrollRow = Clamp(t.Buf.ScrollRow+wheel, 0, a.maxScrollRow(t, a.EditRows()))
		case TabImage:
			// an image does not scroll
		}
	}
}
