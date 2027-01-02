package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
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
		Root: a.root, Single: a.single, Field: a.embedded != nil, Unsaved: a.Leaving().Unsaved() > 0,

		Focus: a.regions.Focus(), Overlaid: a.overlayOpen(), FollowsPointer: a.settings.Config.Editor.MouseHover, WantsReleases: a.textKeys().WantsReleases(),

		Layout: a.regions.Layout(), EditorBorder: a.Regions().EditorBorder(), BorderAcross: a.Regions().BorderAcross(),
		BodyH: a.SideBar().BodyH(), ExplorerH: a.SideBar().TreeH(), DiffOn: a.desk.Diff().On(), DiffBandRows: a.desk.Diff().BandRows(),

		Split: a.desk.SplitWanted(), Side: a.desk.PaneSide(), Cur: paneFacts(&a.desk, a.desk.Cur()), Other: paneFacts(&a.desk, a.desk.Other()),

		FindOpen: a.find.Open(),
		Card:     a.pulls.Review().Card(), CardShown: a.pulls.Review().CardShown(), CardByPointer: a.pulls.Review().PointerCard(), Composing: a.pulls.Review().Composing(),
		HoverOpen: hover.Open(), HoverSelecting: hover.Selecting(), HoverSelected: hover.HasSel(),
		PreviewDragging: a.desk.Previews().Dragging(), PointerOwner: a.PopupPointer().Owner(), SearchGeom: a.SearchView().Geom(),
	}
}

// paneFacts is what a UI reads of the pane of d that shows t.
func paneFacts(d *desk.State, t *desk.Tab) PaneFacts {
	f := d.DiffFileOf(t)
	return PaneFacts{Tab: t, Diff: f, Split: d.Diff().SplitShown(f), Left: d.DiffLeft(t), Full: d.FullPreview(t)}
}
