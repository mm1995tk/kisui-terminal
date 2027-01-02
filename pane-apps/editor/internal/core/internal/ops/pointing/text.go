package pointing

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// text.go is what the pointer and the scroll of a UI do to a text. A place is
// a display row of the whole text, counted as AtText.Row is, and a column of its
// text: 0 is the left end of the line however far the view is scrolled sideways,
// and it is negative over the line numbers, -1 beside the text.

// TextPointer is what the pointer does to the text of the pane with the focus.
type TextPointer struct {
	desk    *desk.State
	texts   scene.Texts     // where the text is on the screen
	keys    *editkeys.State // a text picked with the pointer is picked for the keys too
	stage   stage.Stage
	sides   stage.DiffSides // a press goes to the side of the diff that it is on
	pulls   *pullreq.State  // the marks of the threads in a diff
	servers *language.State
	follows bool // a hover opens for a pointer that rests (the setting mouse-hover)
	covered bool // something that owns the keys is open, so a popup must not appear over it
}

// NewTextPointer is the pointer over the text of the pane with the focus.
func NewTextPointer(
	desk *desk.State, texts scene.Texts, keys *editkeys.State, stage stage.Stage, sides stage.DiffSides, pulls *pullreq.State,
	servers *language.State, follows, covered bool,
) TextPointer {
	return TextPointer{
		desk: desk, texts: texts, keys: keys, stage: stage, sides: sides, pulls: pulls, servers: servers, follows: follows, covered: covered,
	}
}

// PointAt moves the cursor of the current text to row and col, or extends the selection
// to it (desk.State.PointAt). It reports whether the pointer is on text.
func (x TextPointer) PointAt(row, col int, extend bool) (onText bool) {
	d := x.desk
	t := d.CurText()
	if t == nil {
		return false
	}
	b, onText := d.PointAt(t, row, col, extend, x.texts.Sight(t))
	if b != nil {
		x.keys.Pick(b)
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
	d := x.desk
	t := d.CurText()
	if t == nil {
		return false
	}
	if d.DiffFileOf(t) != nil {
		if !base {
			x.sides.SetDiffSide(false)
		}
		if th := x.threadAt(t, base, row, col); th != nil {
			x.pulls.Review().OpenOnMark(th, d.RepoPath(t.Buf.Path), false)
			return false
		}
		// the base side: the cursor moves there and selects, and it cannot change
		if base && !x.sides.SetDiffSide(true) {
			return false
		}
	}
	x.servers.Popups().CloseCompletion()
	onText := x.PointAt(row, col, false)
	switch {
	case onText && word:
		d.SelectWord()
		x.keys.Pick(t.Buf)
	case col >= 0 && x.keys.Mode() == editkeys.Insert:
		b := t.Buf
		if left := d.DiffLeft(t); left != nil {
			b = left.Buf
		}
		b.SetCursorBeside(col, right)
	}
	x.stage.Focus(regions.FocusEditor)
	return true
}

// threadAt is the review thread whose mark is at row and col of the diff of t
// (pullreq.State.ThreadAt).
func (x TextPointer) threadAt(t *desk.Tab, base bool, row, col int) *prdata.Thread {
	return x.pulls.ThreadAt(x.desk, t, x.sides.DiffFor(t), base, row, col)
}

// RestOnText is the pointer moving over the current text with no button held, at
// row and col, on the base side of its diff when base is set. It never moves the
// cursor: it starts the wait for the hover of the word there, shows the thread
// whose mark it rests on, and closes what the pointer opened and left.
func (x TextPointer) RestOnText(base bool, row, col int) []event.Effect {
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
func (x TextPointer) Rest(r Resting) []event.Effect {
	if !r.OnCard && (!x.follows || x.covered || x.stage.Regions.Focus() != regions.FocusEditor) {
		x.pulls.Review().ClosePointerCard()
	}
	return x.rest(r)
}

func (x TextPointer) rest(r Resting) []event.Effect {
	if !x.follows || x.covered {
		return nil
	}
	d, hover := x.desk, x.servers.Popups().Hover()
	t := d.CurText()
	onText := r.OnText && t != nil
	if x.stage.Regions.Focus() != regions.FocusEditor { // the keys belong to something else: a popup must not open over them
		if hover.ByPointer() {
			hover.Close()
		}
		return nil
	}
	if onText && d.DiffFileOf(t) != nil {
		if th := x.threadAt(t, r.Base, r.Row, r.Col); th != nil {
			if x.pulls.Review().RestOnMark(th, d.RepoPath(t.Buf.Path)) {
				hover.Close()
			}
			return nil
		}
	}
	if !r.OnCard {
		x.pulls.Review().ClosePointerCard()
	}
	if hover.RestedOn(r.Cell) {
		return nil
	}
	var pos buffer.Pos
	var word lspui.WordSpan
	ok := false
	if onText {
		var cols textline.Cols
		pos, cols, ok = d.WordAt(t, r.Row, r.Col, x.texts.Hang(t))
		word = lspui.NewWordSpan(pos.Row, cols.Start, cols.End)
	}
	if d, wait := hover.Rest(pos, word, ok, r.OnHover); wait {
		return []event.Effect{event.StartTimer{After: d.After, Fire: event.HoverDwell{Seq: d.Seq}}}
	}
	return nil
}

// Dwell asks the language server about the word under a pointer that has rested.
func (x TextPointer) Dwell(ev event.HoverDwell) []event.Effect {
	if x.stage.Regions.Focus() != regions.FocusEditor || x.covered {
		return nil
	}
	return event.AskServers(x.servers.Dwelt(x.desk, ev.Seq))
}
