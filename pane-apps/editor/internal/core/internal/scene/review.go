package scene

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// Review is the popups of the review of a pull request: the card of a thread and the
// comment editor.
type Review struct {
	Texts    Texts
	Previews Previews // the diagrams in the comments
	Review   *review.State
}

// CardIn is how the open card, which is shown, fits the room r: its rows of text, and how
// many of them the popup shows at most. ok is false when there is no room for it.
func (x Review) CardIn(r frame.PaneRoom) (rows, most int, ok bool) {
	cols, most, ok := review.Size(r.Width, r.Rows)
	if !ok {
		return 0, 0, false
	}
	return len(shape.CardDoc(x.Review.Card(), cols, x.Previews.Diagram).Lines), most, true
}

// Card is the open review card. It hangs from the mark that opened it, or from
// the cursor when that is on the line of the thread, on its side of the diff.
func (x Review) Card(r frame.PaneRoom) (p view.Popup, ok bool) {
	if !x.Review.CardShown() {
		return p, false
	}
	cols, most, ok := review.Size(r.Width, r.Rows)
	if !ok {
		return p, false
	}
	c := x.Review.Card()
	return shape.Card(c, shape.CardDoc(c, cols, x.Previews.Diagram), x.cardAt(c), cols, most), true
}

// cardAt is where the card c hangs.
func (x Review) cardAt(c *review.Card) view.Anchor {
	d := x.Texts.desk
	if t := d.CurText(); t != nil && t.Path() != "" && d.RepoPath(t.Path()) == c.Path() {
		if at, ok := x.Texts.Mark(t, c.Thread()); ok && c.OnMark() {
			return at
		}
		if x.Texts.OnThread(t, c.Thread()) {
			return x.Texts.Cursor(t)
		}
	}
	return view.AtPlace{Place: view.PlaceHead}
}

// ComposerSize is review.ComposerSize for the input ta in the room r, without
// what the frame takes in this UI.
func (x Review) ComposerSize(r frame.PaneRoom, ta *widget.TextArea) (cols, previewRows int) {
	return review.ComposerSize(r.Width-x.Texts.sizes.PopupPadCols, r.Rows-x.Texts.sizes.PopupPad, ta.Rows())
}

// Composer is the comment editor.
func (x Review) Composer(r frame.PaneRoom) (p view.Popup, ok bool) {
	if !x.Review.Composing() {
		return p, false
	}
	c := x.Review.Composer()
	cols, rows := x.ComposerSize(r, c.Input())
	return shape.Composer(c, cols, rows, x.Previews.Diagram), true
}
