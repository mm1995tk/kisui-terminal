package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// caret.go is where the keys are on the screen, for a UI that puts the cursor of the
// terminal or the window there.

// TypingIn is what the text that is typed goes into.
type TypingIn int

// The values of TypingIn.
const (
	TypingNowhere  TypingIn = iota // the keys answer a question or move something: the side bar, a full Markdown preview
	TypingComposer                 // the comment editor
	TypingCmdline                  // the command line
	TypingSearch                   // a field of the project search
	TypingPalette                  // the input of the palette
	TypingFind                     // the find box
	TypingTerminal                 // the terminal panel
	TypingText                     // the text of the current tab
)

// Typing is where the text that is typed goes. Where the place itself is on the screen
// is the UI's to know.
type Typing struct {
	In    TypingIn
	Col   int  // the cells before the cursor: in the comment editor, the command line, the palette and the find box; on the screen for the project search
	Row   int  // the rows above it, counted as Col is; 0 where there is one row
	Shown bool // the cursor is in view, as far as the editor knows
	Width int  // the width of the window of the palette, 0 for the others
}

// Caret is what says where the keys are on the screen: which of the open things has them,
// and the places that show a cursor.
type Caret struct {
	taker    taker
	regions  *regions.State
	side     scene.Side
	search   *search.Panel
	pal      *ops.Palette
	paletteW int // the width of the window of the palette
	review   *review.State
	cmd      *cmdline.State
	find     *find.Box
}

// Caret is where the keys are on the screen now.
func (a *State) Caret() Caret {
	return Caret{
		taker: a.taker(), regions: &a.regions, side: a.side(), search: a.search, pal: a.pal, paletteW: ops.PaletteWidth(a.regions.Sizes()),
		review: a.pulls.Review(), cmd: &a.cmd, find: &a.find,
	}
}

// Typing is where the text that is typed now goes.
func (c Caret) Typing() Typing {
	in := func(p TypingIn, col int) Typing { return Typing{In: p, Col: col, Row: 0, Shown: true, Width: 0} }
	nowhere := Typing{In: TypingNowhere, Col: 0, Row: 0, Shown: false, Width: 0}
	switch c.taker {
	case takerSearch:
		x, y, ok := c.search.Caret()
		return Typing{In: TypingSearch, Col: x, Row: y, Shown: ok, Width: 0}
	case takerPalette:
		return Typing{In: TypingPalette, Col: c.pal.CaretCols(), Row: 0, Shown: true, Width: c.paletteW}
	case takerComposer:
		x, y, ok := c.review.Composer().Input().CursorCell()
		return Typing{In: TypingComposer, Col: x, Row: y, Shown: ok, Width: 0}
	case takerCmdline:
		return in(TypingCmdline, c.cmd.CaretCols())
	case takerFind:
		return in(TypingFind, shape.FindCaretCols(c.find))
	case takerLeaving, takerTrust, takerConfirm, takerProposal, takerContext, takerResizeMode:
		return nowhere // a key answers it or moves something
	case takerNone:
		// the place with the focus, after the switch
	}
	switch c.regions.Focus() {
	case regions.FocusTerminal:
		return in(TypingTerminal, 0)
	case regions.FocusEditor:
		if t := c.side.Desk.CurText(); t != nil && !c.side.Desk.FullPreview(t) {
			return in(TypingText, 0)
		}
	case regions.FocusExplorer, regions.FocusChanges:
		// their keys move something
	}
	return nowhere
}

// Side is the selected row of the list of the side bar that has the keys (the file tree or
// the list of changes), counted from the top of the side bar, and how many levels down its
// name is. ok is false when it is out of view, and when neither has them.
func (c Caret) Side() (row, depth int, ok bool) {
	if !c.regions.Layout().SideShown {
		return 0, 0, false
	}
	d := c.side.Desk.Diff()
	h, _ := c.regions.SideHeights(d.On(), d.BandRows())
	return c.side.Cursor(c.regions.Focus(), h)
}

// typesInto reports whether t has what is typed go into the popup name. More
// than one popup with a field can be open, and only one of them has the cursor.
func (t taker) typesInto(name view.PopupName) bool {
	switch t {
	case takerSearch:
		return name == view.PopupSearch
	case takerPalette:
		return name == view.PopupPalette
	case takerComposer:
		return name == view.PopupComposer
	case takerCmdline:
		return name == view.PopupCmdline
	case takerFind:
		return name == view.PopupFind
	case takerNone, takerLeaving, takerTrust, takerConfirm, takerProposal, takerContext, takerResizeMode:
		// into no popup
	}
	return false
}
