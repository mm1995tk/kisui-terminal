package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/diff"
)

// Facts is what a UI reads of the editor to lay out its screen and to send the pointer
// to the right part of it. It is how things are at the moment it is asked for: what
// changes the editor makes a Facts from before out of date.
type Facts struct {
	Root    string // the folder the editor is open on
	Single  bool   // it is open on one file (shj <file> --single)
	Field   bool   // it is a field of an App
	Unsaved bool   // a file has changes that are not saved

	Focus          regions.Focus // the part of the screen that takes the keys
	Overlaid       bool          // a floating window (the palette, the project search) has them instead
	FollowsPointer bool          // it wants to be told of a pointer that moves with no button held (the setting mouse-hover)
	WantsReleases  bool          // Ctrl+D / Ctrl+U would scroll now, so it wants to know when a key is let go

	Layout       frame.Layout       // what the UI shows, as the editor last heard or asked
	EditorBorder frame.ResizeTarget // the border inside the pane with the focus
	BorderAcross frame.ResizeTarget // the border that ← and → move in the resize mode
	BodyH        int                // the rows between the diff mode header and the help and status lines
	ExplorerH    int                // the rows of the file tree
	DiffOn       bool               // the diff mode is on
	DiffBandRows int                // the rows of the band under its compare bar, 0 without one

	Split bool      // the editor area is split
	Side  int       // the side of the pane with the focus (0 = left, 1 = right)
	Cur   PaneFacts // the pane with the focus
	Other PaneFacts // the pane beside it

	FindOpen        bool           // the find box is open
	Card            *review.Card   // the open review card, nil when there is none
	CardShown       bool           // it is on the screen
	CardByPointer   bool           // the pointer opened it
	Composing       bool           // the comment editor is open
	HoverOpen       bool           // the hover popup is open
	HoverSelecting  bool           // a selection of its text is being dragged
	HoverSelected   bool           // some of its text is selected
	PreviewDragging bool           // a selection of the text of a Markdown preview is being dragged
	PointerOwner    view.PopupName // the open popup that owns the pointer wherever it is, "" when there is none
	SearchGeom      search.Geom    // where the parts of the search window are on the screen
}

// PaneFacts is what a UI reads of a pane.
type PaneFacts struct {
	Tab   *desk.Tab  // what it shows, nil when it is empty
	Diff  *diff.File // the changed file whose diff it shows, nil when it shows the file as it is
	Split bool       // a diff here has a side for the base
	Left  *desk.Tab  // that side when the cursor is in it, or nil
	Full  bool       // it shows the Markdown preview alone
}

// Text is what the pane shows when that is a text, or nil.
func (p PaneFacts) Text() *desk.Tab {
	if p.Tab.IsText() {
		return p.Tab
	}
	return nil
}

// Of is the pane that shows t. A tab that neither pane shows has nothing but itself.
func (f Facts) Of(t *desk.Tab) PaneFacts {
	switch t {
	case f.Cur.Tab:
		return f.Cur
	case f.Other.Tab:
		return f.Other
	}
	return PaneFacts{Tab: t, Diff: nil, Split: false, Left: nil, Full: false}
}

// Facts is how things are now.
func (a *State) Facts() Facts {
	hover := a.lang.Popups().Hover()
	return Facts{
		Root: a.root, Single: a.single, Field: a.isField(), Unsaved: a.Leaving().Unsaved() > 0,

		Focus: a.regions.Focus(), Overlaid: a.overlayOpen(), FollowsPointer: a.cfg.Editor.MouseHover, WantsReleases: a.wantsReleases(),

		Layout: a.regions.Layout(), EditorBorder: a.editorBorder(), BorderAcross: a.borderAcross(),
		BodyH: a.bodyH(), ExplorerH: a.explorerH(), DiffOn: a.desk.Diff().On(), DiffBandRows: a.desk.Diff().BandRows(),

		Split: a.desk.SplitWanted(), Side: a.desk.PaneSide(), Cur: a.paneFacts(a.desk.Cur()), Other: a.paneFacts(a.desk.Other()),

		FindOpen: a.find.Open(),
		Card:     a.pulls.Review().Card(), CardShown: a.pulls.Review().CardShown(), CardByPointer: a.pulls.Review().PointerCard(), Composing: a.pulls.Review().Composing(),
		HoverOpen: hover.Open(), HoverSelecting: hover.Selecting(), HoverSelected: hover.HasSel(),
		PreviewDragging: a.desk.Previews().Dragging(), PointerOwner: a.pointerOwner(), SearchGeom: a.searchGeom(),
	}
}

func (a *State) paneFacts(t *desk.Tab) PaneFacts {
	f := a.desk.DiffFileOf(t)
	return PaneFacts{Tab: t, Diff: f, Split: a.desk.Diff().SplitShown(f), Left: a.desk.DiffLeft(t), Full: a.desk.FullPreview(t)}
}

// ---- where the keys are on the screen ----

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

// Typing is where the text that is typed now goes.
func (a *State) Typing() Typing {
	in := func(p TypingIn, col int) Typing { return Typing{In: p, Col: col, Row: 0, Shown: true, Width: 0} }
	nowhere := Typing{In: TypingNowhere, Col: 0, Row: 0, Shown: false, Width: 0}
	switch a.taker() {
	case takerSearch:
		x, y, ok := a.search.Caret()
		return Typing{In: TypingSearch, Col: x, Row: y, Shown: ok, Width: 0}
	case takerPalette:
		return Typing{In: TypingPalette, Col: a.pal.CaretCols(), Row: 0, Shown: true, Width: a.paletteWidth()}
	case takerComposer:
		x, y, ok := a.pulls.Review().Composer().Input().CursorCell()
		return Typing{In: TypingComposer, Col: x, Row: y, Shown: ok, Width: 0}
	case takerCmdline:
		return in(TypingCmdline, a.cmd.CaretCols())
	case takerFind:
		return in(TypingFind, shape.FindCaretCols(&a.find))
	case takerLeaving, takerTrust, takerConfirm, takerProposal, takerContext, takerResizeMode:
		return nowhere // a key answers it or moves something
	case takerNone:
		// the place with the focus, after the switch
	}
	switch a.regions.Focus() {
	case regions.FocusTerminal:
		return in(TypingTerminal, 0)
	case regions.FocusEditor:
		if t := a.desk.CurText(); t != nil && !a.desk.FullPreview(t) {
			return in(TypingText, 0)
		}
	case regions.FocusExplorer, regions.FocusChanges:
		// their keys move something
	}
	return nowhere
}

// takesTyping reports whether the text that is typed now goes into the popup name. More
// than one popup with a field can be open, and only one of them has the cursor.
func (a *State) takesTyping(name view.PopupName) bool {
	switch a.taker() {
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

// SideCursor is the selected row of the list of the side bar that has the keys (the
// file tree or the list of changes), counted from the top of the side bar, and how many
// levels down its name is. ok is false when it is out of view, and when neither has
// them.
func (a *State) SideCursor() (row, depth int, ok bool) {
	if !a.regions.Layout().SideShown {
		return 0, 0, false
	}
	treeH := a.explorerH()
	switch a.regions.Focus() {
	case regions.FocusExplorer:
		e := a.explorer
		if e.Sel() >= e.Scroll() && e.Sel() < min(len(e.Flat()), e.Scroll()+treeH-1) {
			return 1 + e.Sel() - e.Scroll(), e.Flat()[e.Sel()].Depth(), true // the first row is its title
		}
	case regions.FocusChanges:
		if !a.desk.Diff().On() {
			break
		}
		for i, r := range a.side().Changes(a.bodyH() - treeH).Rows {
			if r.Selected {
				return treeH + 1 + i, r.Depth, true
			}
		}
	case regions.FocusEditor, regions.FocusTerminal:
		// not in the side bar
	}
	return 0, 0, false
}
