package scene

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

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
	Taker    route.Taker
	Regions  *regions.State
	Side     Side
	Search   *search.Panel
	Palette  *palette.State
	PaletteW int // the width of the window of the palette
	Review   *review.State
	Line     *cmdline.State
	Find     *find.Box
}

// Typing is where the text that is typed now goes.
func (c Caret) Typing() Typing {
	in := func(p TypingIn, col int) Typing { return Typing{In: p, Col: col, Row: 0, Shown: true, Width: 0} }
	nowhere := Typing{In: TypingNowhere, Col: 0, Row: 0, Shown: false, Width: 0}
	switch c.Taker {
	case route.TakerSearch:
		x, y, ok := c.Search.Caret()
		return Typing{In: TypingSearch, Col: x, Row: y, Shown: ok, Width: 0}
	case route.TakerPalette:
		return Typing{In: TypingPalette, Col: c.Palette.CaretCols(), Row: 0, Shown: true, Width: c.PaletteW}
	case route.TakerComposer:
		x, y, ok := c.Review.Composer().Input().CursorCell()
		return Typing{In: TypingComposer, Col: x, Row: y, Shown: ok, Width: 0}
	case route.TakerCmdline:
		return in(TypingCmdline, c.Line.CaretCols())
	case route.TakerFind:
		return in(TypingFind, shape.FindCaretCols(c.Find))
	case route.TakerLeaving, route.TakerTrust, route.TakerConfirm, route.TakerProposal, route.TakerContext, route.TakerResizeMode:
		return nowhere // a key answers it or moves something
	case route.TakerNone:
		// the place with the focus, after the switch
	}
	switch c.Regions.Focus() {
	case regions.FocusTerminal:
		return in(TypingTerminal, 0)
	case regions.FocusEditor:
		if t := c.Side.Desk.CurText(); t != nil && !c.Side.Desk.FullPreview(t) {
			return in(TypingText, 0)
		}
	case regions.FocusExplorer, regions.FocusChanges:
		// their keys move something
	}
	return nowhere
}

// OnSide is the selected row of the list of the side bar that has the keys (the file tree or
// the list of changes), counted from the top of the side bar, and how many levels down its
// name is. ok is false when it is out of view, and when neither has them.
func (c Caret) OnSide() (row, depth int, ok bool) {
	if !c.Regions.Layout().SideShown {
		return 0, 0, false
	}
	d := c.Side.Desk.Diff()
	h, _ := c.Regions.SideHeights(d.On(), d.BandRows())
	return c.Side.Cursor(c.Regions.Focus(), h)
}
