package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// pointer.go is what the pointer and the scroll of a UI do to a text. A place is
// a display row of the whole text, counted as AtText.Row is, and a column of its
// text: 0 is the left end of the line however far the view is scrolled sideways,
// and it is negative over the line numbers, -1 beside the text.

// TextPointer is what the pointer does to the text of the pane with the focus.
type TextPointer struct {
	Panes    TwoPanes
	Reviews  Reviews // the marks of the threads in a diff
	Language Language
	Follows  bool // a hover opens for a pointer that rests (the setting mouse-hover)
	Covered  bool // something that owns the keys is open, so a popup must not appear over it
}

// TextPointer is the pointer over the text of the pane with the focus.
func (a *State) TextPointer() TextPointer {
	return TextPointer{
		Panes: a.TwoPanes(), Reviews: a.Reviews(), Language: a.language(),
		Follows: a.settings.cfg.Editor.MouseHover, Covered: a.taker() != takerNone,
	}
}

// PointAt moves the cursor of the current text to row and col, or extends the selection
// to it (desk.State.PointAt). It reports whether the pointer is on text.
func (x TextPointer) PointAt(row, col int, extend bool) (onText bool) {
	d := x.Panes.Files.Desk
	t := d.CurText()
	if t == nil {
		return false
	}
	b, onText := d.PointAt(t, row, col, extend, x.Panes.Texts.Sight(t))
	if b != nil {
		x.Panes.Files.Keys.Pick(b)
	}
	return onText
}

// Press is a left press on the current text at row and col, on the base side
// of its diff when base is set: the cursor goes there, and a drag (PointAt) may
// follow. In insert mode, where the cursor is between two characters, it goes to
// the side of the character that is nearer; right says that the pointer is on the
// right half of the cell. word also selects the word there, if the pointer is on
// text. A press on the mark of a review thread opens the thread, and begins no drag.
func (x TextPointer) Press(base bool, row, col int, right, word bool) (drag bool) {
	d := x.Panes.Files.Desk
	t := d.CurText()
	if t == nil {
		return false
	}
	if d.DiffFileOf(t) != nil {
		if !base {
			x.Panes.SetDiffSide(false)
		}
		if th := x.threadAt(t, base, row, col); th != nil {
			x.Reviews.ShowCard(th, t.Buf.Path, false)
			return false
		}
		// the base side: the cursor moves there and selects, and it cannot change
		if base && !x.Panes.SetDiffSide(true) {
			return false
		}
	}
	x.Language.Servers.Popups().CloseCompletion()
	onText := x.PointAt(row, col, false)
	switch {
	case onText && word:
		d.SelectWord()
		x.Panes.Files.Keys.Pick(t.Buf)
	case col >= 0 && x.Panes.Files.Keys.Mode() == editkeys.Insert:
		b := t.Buf
		if left := d.DiffLeft(t); left != nil {
			b = left.Buf
		}
		b.SetCursorBeside(col, right)
	}
	x.Panes.Files.Stage.Focus(regions.FocusEditor)
	return true
}

// threadAt is the review thread whose mark is at row and col of the diff of t
// (pullreq.State.ThreadAt).
func (x TextPointer) threadAt(t *desk.Tab, base bool, row, col int) *prdata.Thread {
	return x.Reviews.pulls.ThreadAt(x.Panes.Files.Desk, t, x.Panes.DiffFor(t), base, row, col)
}

// RestOnText is the pointer moving over the current text with no button held, at
// row and col, on the base side of its diff when base is set. It never moves the
// cursor: it starts the wait for the hover of the word there, shows the thread
// whose mark it rests on, and closes what the pointer opened and left.
func (x TextPointer) RestOnText(base bool, row, col int) []Effect {
	return x.rest(Resting{Cell: lspui.ScreenPt{X: col, Y: row}, OnText: true, Base: base, Row: row, Col: col, OnHover: false, OnCard: false})
}

// Resting is where a pointer with no button held is, for a UI that is told of
// every move of it, over the popups and beside the text too.
type Resting struct {
	Cell     lspui.ScreenPt // tells one place from another
	OnText   bool           // over the current text, its line numbers included, at Row and Col
	Base     bool           // on the base side of its diff
	Row, Col int
	OnHover  bool // on the open hover popup, which stays
	OnCard   bool // on the open review card, which stays
}

// Rest is RestOnText for a pointer that can be over something else than the text.
// The review card that the pointer opened closes when the pointer leaves it, also
// while no other popup may open.
func (x TextPointer) Rest(r Resting) []Effect {
	if !r.OnCard && (!x.Follows || x.Covered || x.Panes.Files.Stage.Regions.Focus() != regions.FocusEditor) {
		x.Reviews.pulls.Review().ClosePointerCard()
	}
	return x.rest(r)
}

func (x TextPointer) rest(r Resting) []Effect {
	if !x.Follows || x.Covered {
		return nil
	}
	d, hover := x.Panes.Files.Desk, x.Language.Servers.Popups().Hover()
	t := d.CurText()
	onText := r.OnText && t != nil
	if x.Panes.Files.Stage.Regions.Focus() != regions.FocusEditor { // the keys belong to something else: a popup must not open over them
		if hover.ByPointer() {
			hover.Close()
		}
		return nil
	}
	if onText && d.DiffFileOf(t) != nil {
		if th := x.threadAt(t, r.Base, r.Row, r.Col); th != nil {
			if x.Reviews.pulls.Review().RestOnMark(th, d.RepoPath(t.Buf.Path)) {
				hover.Close()
			}
			return nil
		}
	}
	if !r.OnCard {
		x.Reviews.pulls.Review().ClosePointerCard()
	}
	if hover.RestedOn(r.Cell) {
		return nil
	}
	var pos buffer.Pos
	var word lspui.WordSpan
	ok := false
	if onText {
		var cols textline.Cols
		pos, cols, ok = d.WordAt(t, r.Row, r.Col, x.Panes.Texts.Hang(t))
		word = lspui.NewWordSpan(pos.Row, cols.Start, cols.End)
	}
	return x.Language.popupsDid(hover.Rest(pos, word, ok, r.OnHover))
}

// Dwell asks the language server about the word under a pointer that has rested.
func (x TextPointer) Dwell(ev HoverDwell) []Effect {
	if x.Panes.Files.Stage.Regions.Focus() != regions.FocusEditor || x.Covered {
		return nil
	}
	return x.Language.did(x.Language.Servers.Dwelt(x.Panes.Files.Desk, ev.Seq))
}
