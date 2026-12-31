package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// fitReview keeps the scroll of the open review card inside its rows in the room
// r (the keys scroll it without an upper bound), and gives the text of the
// comment editor its width.
func (a *State) fitReview(r frame.PaneRoom) {
	if cols, maxH, ok := review.Size(r.Width, r.Rows); ok && a.review().CardShown() {
		c := a.review().Card()
		c.Fit(len(shape.CardDoc(c, cols, a.previews().Diagram).Lines), maxH)
	}
	if a.review().Composing() {
		ta := a.review().Composer().Input()
		cols, _ := a.composerSize(r, ta)
		ta.SetWidth(cols)
	}
}

// cardAt is where the review card c hangs.
func (a *State) cardAt(c *review.Card) view.Anchor {
	if t := a.desk.CurText(); t != nil && t.Path() != "" && a.desk.RepoPath(t.Path()) == c.Path() {
		if at, ok := a.texts().Mark(t, c.Thread()); ok && c.OnMark() {
			return at
		}
		if a.texts().OnThread(t, c.Thread()) {
			return a.CursorAt(t)
		}
	}
	return view.AtPlace{Place: view.PlaceHead}
}

// composerSize is review.ComposerSize for the input ta in the room r, without
// what the frame takes in this UI.
func (a *State) composerSize(r frame.PaneRoom, ta *widget.TextArea) (cols, previewRows int) {
	return review.ComposerSize(r.Width-a.regions.Sizes().PopupPadCols, r.Rows-a.regions.Sizes().PopupPad, ta.Rows())
}

// cardPopup is the open review card. It hangs from the mark that opened it, or from
// the cursor when that is on the line of the thread, on its side of the diff.
func (a *State) cardPopup(r frame.PaneRoom) (p view.Popup, ok bool) {
	if !a.review().CardShown() {
		return p, false
	}
	cols, maxH, ok := review.Size(r.Width, r.Rows)
	if !ok {
		return p, false
	}
	c := a.review().Card()
	return shape.Card(c, shape.CardDoc(c, cols, a.previews().Diagram), a.cardAt(c), cols, maxH), true
}

// composerPopup is the comment editor.
func (a *State) composerPopup(r frame.PaneRoom) (p view.Popup, ok bool) {
	if !a.review().Composing() {
		return p, false
	}
	c := a.review().Composer()
	cols, rows := a.composerSize(r, c.Input())
	return shape.Composer(c, cols, rows, a.previews().Diagram), true
}
