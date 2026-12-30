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
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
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
	b, onText := a.desk.PointAt(t, row, col, extend, a.sight(t))
	if b != nil {
		a.editKeys.Pick(b)
	}
	return onText
}

// ScrollPreview puts row row of the Markdown preview of t at the top of its view.
func (a *State) ScrollPreview(t *desk.Tab, row int) { t.Preview().ScrollTo(row) }

// PlaceOf is where the character at p is in the text of t, or when base is set,
// where the character at p of the base is in the text beside it.
func (a *State) PlaceOf(t *desk.Tab, base bool, p buffer.Pos) view.AtText {
	dv := a.DiffOf(t)
	if !base || dv == nil || dv.Left == nil || len(dv.Old()) == 0 {
		return a.textAt(t, p)
	}
	return view.AtText{
		ID: shape.BasePaneID(t.Path()), Row: dv.OldRow(p.Row), Rows: 1,
		Col: buffer.VisualCol(dv.Left.Buf.Lines[p.Row], p.Col), Above: false,
	}
}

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
			a.SetDiffSide(false)
		}
		if th := a.threadAt(t, base, row, col); th != nil {
			a.ShowCard(th, t.Buf.Path, false)
			return nil, false
		}
		// the base side: the cursor moves there and selects, and it cannot change
		if base && !a.SetDiffSide(true) {
			return nil, false
		}
	}
	a.CloseCompletion()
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

// threadAt is the review thread whose mark is at row and col of the diff of t,
// nil when there is none. The mark is in the first cell of the line numbers.
func (a *State) threadAt(t *desk.Tab, base bool, row, col int) *prdata.Thread {
	dv := a.DiffFor(t)
	if dv == nil || !a.desk.Diff().PrShown() {
		return nil
	}
	lines := len(t.Buf.Lines)
	if base {
		lines = len(dv.Old())
	}
	if col > -textline.GutterWidthFor(lines) {
		return nil
	}
	if ts := a.RowThreads(t, row, base && dv.TwoPanes()); len(ts) > 0 {
		return ts[0]
	}
	return nil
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
		a.review().ClosePointerCard()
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
			if a.review().RestOnMark(th, a.desk.RepoPath(t.Buf.Path)) {
				a.lang.Popups().Hover().Close()
			}
			return nil
		}
	}
	if !r.OnCard {
		a.review().ClosePointerCard()
	}
	if a.lang.Popups().Hover().RestedOn(r.Cell) {
		return nil
	}
	var pos buffer.Pos
	var word lspui.WordSpan
	ok := false
	if onText {
		var cols textline.Cols
		pos, cols, ok = a.desk.WordAt(t, r.Row, r.Col, a.hang(t))
		word = lspui.NewWordSpan(pos.Row, cols.Start, cols.End)
	}
	return a.pointerRests(pos, word, ok, r.OnHover)
}

// PressElsewhere closes what a press outside it closes: the hover popup, the find
// box and the review card. A UI calls it before it does what the press is on.
func (a *State) PressElsewhere() {
	a.LeaveFind()
	a.review().CloseCard()
	a.lang.Popups().Hover().PointerMoved()
}

// Dismiss is a press outside the popup called name, which closes it if it is one
// that a press closes.
func (a *State) Dismiss(name view.PopupName) {
	switch name {
	case view.PopupHover, view.PopupCard, view.PopupFind:
		a.PressElsewhere()
	case view.PopupCompletion:
		a.CloseCompletion()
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
		return a.lspDid(a.lang.Popups().PickCompletion(row, a.shownBuf()))
	case view.PopupPalette:
		if a.pal.Open() {
			return a.paletteDid(a.pal.Choose(row))
		}
	case view.PopupSearch:
		return a.pressSearch(list, row)
	case view.PopupFind:
		return a.pressFind(list, row)
	case view.PopupConfirm:
		if keys := ask.Keys(); a.ask.Current() != nil && row >= 0 && row < len(keys) {
			return a.answer(keys[row])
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
		if c := a.review().Card(); c != nil {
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
