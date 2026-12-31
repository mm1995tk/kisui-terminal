package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
)

// Scroll is how far the texts of the panes are scrolled, as a UI moves them. What hangs
// under the lines and the sizes of the panes decide how far they go.
type Scroll struct {
	texts scene.Texts
}

// Scroll is the scrolls of the panes.
func (a *State) Scroll() Scroll { return Scroll{texts: a.texts()} }

// Stay leaves the view where it is, though the cursor has moved: for a UI where what is
// pressed is in view.
func (s Scroll) Stay() { s.texts.Desk.Stay() }

// Follow makes the next frame scroll to the cursor.
func (s Scroll) Follow() { s.texts.Desk.Follow() }

// Wheel scrolls the current tab by rows.
func (s Scroll) Wheel(rows int) {
	d := s.texts.Desk
	d.Wheel(rows, s.texts.Sight(d.Cur()))
}

// WheelPreview scrolls the Markdown preview of the current tab by rows of the rendered
// document, and leaves the cursor where it is.
func (s Scroll) WheelPreview(rows int) { s.texts.Desk.WheelPreview(rows) }

// Cols moves the view of t cols columns sideways without moving the cursor.
func (s Scroll) Cols(t *desk.Tab, cols int) { s.texts.Desk.ScrollCols(t, cols, s.texts.Sight(t)) }

// To puts display row row of the text of t at the top of its view, and column col at its
// left.
func (s Scroll) To(t *desk.Tab, row, col int) {
	s.texts.Desk.ScrollTo(t, row, col, s.texts.Sight(t))
}

// PressBar scrolls the plain editor of t, h rows high, to the part of the file that cell i
// of its scroll bar stands for.
func (s Scroll) PressBar(t *desk.Tab, h, i int) {
	v := s.texts.Sight(t)
	v.Sizes.EditRows = h
	s.texts.Desk.PressBar(t, i, v)
}

// Top is the row at the top of the view of the text of t, counted as AtText.Row is.
func (s Scroll) Top(t *desk.Tab) int { return s.texts.Desk.TextTop(t, s.texts.Hang(t)) }
