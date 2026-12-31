package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// pointer.go is what the pointer and the scroll of a UI do to a text. A place is
// a display row of the whole text, counted as AtText.Row is, and a column of its
// text: 0 is the left end of the line however far the view is scrolled sideways,
// and it is negative over the line numbers, -1 beside the text.

// PointAt moves the cursor of the current text to row and col, or extends the selection
// to it (desk.State.PointAt). It reports whether the pointer is on text.
func (a *State) PointAt(row, col int, extend bool) (onText bool) {
	t := a.desk.CurText()
	if t == nil {
		return false
	}
	b, onText := a.desk.PointAt(t, row, col, extend, a.texts().Sight(t))
	if b != nil {
		a.editKeys.Pick(b)
	}
	return onText
}

// ScrollPreview puts row row of the Markdown preview of t at the top of its view.
func (a *State) ScrollPreview(t *desk.Tab, row int) { t.Preview().ScrollTo(row) }

// PressText is a left press on the current text at row and col, on the base side
// of its diff when base is set: the cursor goes there, and a drag (DragText) may
// follow. In insert mode, where the cursor is between two characters, it goes to
// the side of the character that is nearer; right says that the pointer is on the
// right half of the cell. word also selects the word there, if the pointer is on
// text. A press on the mark of a review thread opens the thread, and begins no drag.
func (a *State) PressText(base bool, row, col int, right, word bool) (effs []Effect, drag bool) {
	t := a.desk.CurText()
	if t == nil {
		return nil, false
	}
	if a.desk.DiffFileOf(t) != nil {
		if !base {
			a.TwoPanes().SetDiffSide(false)
		}
		if th := a.threadAt(t, base, row, col); th != nil {
			a.Reviews().ShowCard(th, t.Buf.Path, false)
			return nil, false
		}
		// the base side: the cursor moves there and selects, and it cannot change
		if base && !a.TwoPanes().SetDiffSide(true) {
			return nil, false
		}
	}
	a.lang.Popups().CloseCompletion()
	onText := a.PointAt(row, col, false)
	switch {
	case onText && word:
		a.desk.SelectWord()
		a.editKeys.Pick(t.Buf)
	case col >= 0 && a.editKeys.Mode() == editkeys.Insert:
		b := t.Buf
		if left := a.desk.DiffLeft(t); left != nil {
			b = left.Buf
		}
		b.SetCursorBeside(col, right)
	}
	return a.SetFocus(regions.FocusEditor), true
}

// threadAt is the review thread whose mark is at row and col of the diff of t
// (pullreq.State.ThreadAt).
func (a *State) threadAt(t *desk.Tab, base bool, row, col int) *prdata.Thread {
	return a.pulls.ThreadAt(&a.desk, t, a.TwoPanes().DiffFor(t), base, row, col)
}

// RestOnText is the pointer moving over the current text with no button held, at
// row and col, on the base side of its diff when base is set. It never moves the
// cursor: it starts the wait for the hover of the word there, shows the thread
// whose mark it rests on, and closes what the pointer opened and left.
func (a *State) RestOnText(base bool, row, col int) []Effect {
	return a.rest(Resting{Cell: lspui.ScreenPt{X: col, Y: row}, OnText: true, Base: base, Row: row, Col: col, OnHover: false, OnCard: false})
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
func (a *State) Rest(r Resting) []Effect {
	if !r.OnCard && (!a.cfg.Editor.MouseHover || a.hoverBlocked() || a.regions.Focus() != regions.FocusEditor) {
		a.pulls.Review().ClosePointerCard()
	}
	return a.rest(r)
}

func (a *State) rest(r Resting) []Effect {
	if !a.cfg.Editor.MouseHover || a.hoverBlocked() {
		return nil
	}
	t := a.desk.CurText()
	onText := r.OnText && t != nil
	if a.regions.Focus() != regions.FocusEditor { // the keys belong to something else: a popup must not open over them
		if a.lang.Popups().Hover().ByPointer() {
			a.lang.Popups().Hover().Close()
		}
		return nil
	}
	if onText && a.desk.DiffFileOf(t) != nil {
		if th := a.threadAt(t, r.Base, r.Row, r.Col); th != nil {
			if a.pulls.Review().RestOnMark(th, a.desk.RepoPath(t.Buf.Path)) {
				a.lang.Popups().Hover().Close()
			}
			return nil
		}
	}
	if !r.OnCard {
		a.pulls.Review().ClosePointerCard()
	}
	if a.lang.Popups().Hover().RestedOn(r.Cell) {
		return nil
	}
	var pos buffer.Pos
	var word lspui.WordSpan
	ok := false
	if onText {
		var cols textline.Cols
		pos, cols, ok = a.desk.WordAt(t, r.Row, r.Col, a.texts().Hang(t))
		word = lspui.NewWordSpan(pos.Row, cols.Start, cols.End)
	}
	return a.pointerRests(pos, word, ok, r.OnHover)
}

// PressElsewhere closes what a press outside it closes: the hover popup, the find
// box and the review card. A UI calls it before it does what the press is on.
func (a *State) PressElsewhere() {
	a.FindBox().Leave()
	a.pulls.Review().CloseCard()
	a.lang.Popups().Hover().PointerMoved()
}

// Dismiss is a press outside the popup called name, which closes it if it is one
// that a press closes.
func (a *State) Dismiss(name view.PopupName) {
	switch name {
	case view.PopupHover, view.PopupCard, view.PopupFind:
		a.PressElsewhere()
	case view.PopupCompletion:
		a.lang.Popups().CloseCompletion()
	case view.PopupPalette:
		a.pal.Close()
	case view.PopupSearch:
		a.search.Close()
	case view.PopupPoint, view.PopupSignature, view.PopupComposer, view.PopupMenu, view.PopupContext, view.PopupProposal, view.PopupKeys, view.PopupTrust, view.PopupCmdline, view.PopupConfirm:
		// closed with the keys
	}
}

// PressItem is a press on an item of a list of the popup called name: list is
// the place of the list among those of the popup, row that of the item in all
// of the list. It does what choosing the item with the keys does. A line of the
// search is only selected, so that the file beside it shows it; pressing the
// selected one opens it.
func (a *State) PressItem(name view.PopupName, list, row int) []Effect {
	switch name {
	case view.PopupCompletion:
		return a.language().popupsDid(a.lang.PickCompletion(&a.desk, row))
	case view.PopupPalette:
		if a.pal.Open() {
			return a.paletteDid(a.pal.Choose(row))
		}
	case view.PopupSearch:
		return a.SearchWindow().press(list, row)
	case view.PopupFind:
		a.FindBox().press(list, row)
	case view.PopupConfirm:
		if keys := ask.Keys(); a.ask.Current() != nil && row >= 0 && row < len(keys) {
			return answerKey(&a.ask, keys[row])
		}
	case view.PopupPoint, view.PopupHover, view.PopupSignature, view.PopupCard, view.PopupComposer, view.PopupMenu, view.PopupContext, view.PopupProposal, view.PopupKeys, view.PopupTrust, view.PopupCmdline:
		// chosen with the keys
	}
	return nil
}

// ScrollPopup is the wheel over the popup called name, by rows.
func (a *State) ScrollPopup(name view.PopupName, by int) {
	switch name {
	case view.PopupHover:
		a.lang.Popups().Hover().ScrollBy(by)
	case view.PopupCard:
		if c := a.pulls.Review().Card(); c != nil {
			c.ScrollBy(by)
		}
	case view.PopupSearch:
		a.search.Move(by)
	case view.PopupPalette:
		a.pal.yanks.Scroll(by)
	case view.PopupCompletion, view.PopupFind, view.PopupPoint, view.PopupSignature, view.PopupComposer, view.PopupMenu, view.PopupContext, view.PopupProposal, view.PopupKeys,
		view.PopupTrust, view.PopupCmdline, view.PopupConfirm:
		// moved with the keys
	}
}
