package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/diff"
)

// facts.go is what a UI may ask and tell of the parts of State, whose fields it
// does not see.

// Root is the folder the editor is open on.
func (a *State) Root() string { return a.root }

// Focus is the part of the screen that takes the keys.
func (a *State) Focus() regions.Focus { return a.regions.Focus() }

// FollowsPointer reports whether the editor wants to be told of a pointer that
// moves with no button held (the setting mouse-hover).
func (a *State) FollowsPointer() bool { return a.cfg.Editor.MouseHover }

// SetIDE hands the editor the Claude Code IDE server it answers.
func (a *State) SetIDE(s *ide.Server) { a.link.Serve(s) }

// ---- the status line ----

// Fail shows err on the status line.
func (a *State) Fail(err error) { a.status.Fail(err) }

// Info shows the notice m on the status line.
func (a *State) Info(m msg.Msg) { a.status.Info(m) }

// ClearStatus takes the message off the status line.
func (a *State) ClearStatus() { a.status.Clear() }

// ---- the panes ----

// PaneSide is the pane that has the focus (0 = left, 1 = right).
func (a *State) PaneSide() int { return a.desk.PaneSide() }

// OtherSide is the pane beside the one that has the focus.
func (a *State) OtherSide() int { return a.desk.OtherSide() }

// OtherTab is the file of the pane that is not focused while the editor is
// split (nil = empty or not split).
func (a *State) OtherTab() *desk.Tab { return a.desk.Other() }

// SplitWanted reports whether the editor area is split now.
func (a *State) SplitWanted() bool { return a.desk.SplitWanted() }

// DiffFileOf is the changed file shown by t in diff mode, or nil
// when t is shown as a plain editor.
func (a *State) DiffFileOf(t *desk.Tab) *diff.File { return a.desk.DiffFileOf(t) }

// DiffLeft is the left side of the diff of t when the cursor is there, or nil.
func (a *State) DiffLeft(t *desk.Tab) *desk.Tab { return a.desk.DiffLeft(t) }

// DiffOn reports whether the diff mode is on.
func (a *State) DiffOn() bool { return a.desk.Diff().On() }

// DiffBandRows is how many rows the band under the compare bar takes, 0 without one.
func (a *State) DiffBandRows() int { return a.desk.Diff().BandRows() }

// DiffSplit reports whether t shows its diff in two sides.
func (a *State) DiffSplit(t *desk.Tab) bool { return a.desk.Diff().SplitShown(a.desk.DiffFileOf(t)) }

// KeepScroll leaves the view where it is, though the cursor has moved: for a UI
// where what is pressed is in view.
func (a *State) KeepScroll() { a.desk.Stay() }

// FollowCursor makes the next frame scroll to the cursor.
func (a *State) FollowCursor() { a.desk.Follow() }

// WheelEditor scrolls the current tab by wheel rows.
func (a *State) WheelEditor(wheel int) { a.desk.Wheel(wheel, a.sight(a.Cur())) }

// WheelPreview scrolls the Markdown preview of the current tab by wheel rows of the
// rendered document, and leaves the cursor where it is.
func (a *State) WheelPreview(wheel int) { a.desk.WheelPreview(wheel) }

// ScrollCols moves the view of t cols columns sideways without moving the cursor.
func (a *State) ScrollCols(t *desk.Tab, cols int) { a.desk.ScrollCols(t, cols, a.sight(t)) }

// ScrollText puts display row row of the text of t at the top of its view, and column
// col at its left.
func (a *State) ScrollText(t *desk.Tab, row, col int) { a.desk.ScrollTo(t, row, col, a.sight(t)) }

// TextBarClick scrolls the plain editor of t, h rows high, to the part of the file that
// cell i of its scroll bar stands for.
func (a *State) TextBarClick(t *desk.Tab, h, i int) {
	v := a.sight(t)
	v.Sizes.EditRows = h
	a.desk.PressBar(t, i, v)
}

// TextTop is the row at the top of the view of the text of t, counted as AtText.Row is.
func (a *State) TextTop(t *desk.Tab) int { return a.desk.TextTop(t, a.hang(t)) }

// FullPreview reports whether t is showing the Markdown preview alone.
func (a *State) FullPreview(t *desk.Tab) bool { return a.desk.FullPreview(t) }

// PreviewImage is the image called blob of the Markdown previews.
func (a *State) PreviewImage(blob string) *picture.View { return a.desk.Previews().Image(blob) }

// ---- where typed text goes ----

// CmdlineOpen reports whether the command line is open.
func (a *State) CmdlineOpen() bool { return a.cmd.IsOpen() }

// FindOpen reports whether the find box is open.
func (a *State) FindOpen() bool { return a.find.Open() }

// SearchOpen reports whether the project search is open.
func (a *State) SearchOpen() bool { return a.search.Open() }

// PaletteOpen reports whether the palette is open.
func (a *State) PaletteOpen() bool { return a.pal.Open() }

// PaletteCaretCols is how many columns of the palette's input are before its cursor.
func (a *State) PaletteCaretCols() int { return a.pal.CaretCols() }

// ComposerCaret is the cell of the cursor in the comment editor, which is open
// (Composing); ok is false when it is out of view.
func (a *State) ComposerCaret() (x, y int, ok bool) {
	return a.review().Composer().Input().CursorCell()
}

// TreeCursor is the selected row of the file tree, counted from the first of the
// rows in view, and how many levels down its name is. ok is false when it is out
// of view.
func (a *State) TreeCursor(rows int) (row, depth int, ok bool) {
	e := a.explorer
	if e.Sel() < e.Scroll() || e.Sel() >= min(len(e.Flat()), e.Scroll()+rows) {
		return 0, 0, false
	}
	return e.Sel() - e.Scroll(), e.Flat()[e.Sel()].Depth(), true
}

// ---- the hover popup and the review card ----

// Card is the open review card, nil when there is none.
func (a *State) Card() *review.Card { return a.review().Card() }

// HoverOpen reports whether the hover popup is open.
func (a *State) HoverOpen() bool { return a.lang.Popups().Hover().Open() }

// HoverSelecting reports whether a selection of its text is being dragged.
func (a *State) HoverSelecting() bool { return a.lang.Popups().Hover().Selecting() }

// HoverSelected reports whether some of its text is selected.
func (a *State) HoverSelected() bool { return a.lang.Popups().Hover().HasSel() }

// HoverSelCols is the columns [from, to) of row of its text, w columns wide, that
// are drawn selected; from == to when none are.
func (a *State) HoverSelCols(row, w int) (from, to int) {
	return a.lang.Popups().Hover().SelCols(row, w)
}

// StartHoverSel starts a selection of its text at p. ok is false when it is not open.
func (a *State) StartHoverSel(p lspui.HoverPt) (ok bool) {
	if !a.lang.Popups().Hover().Open() {
		return false
	}
	a.lang.Popups().Hover().StartSel(p)
	return true
}

// PointerLeft is the pointer leaving the text. An open popup stays: the pointer may
// be going to it.
func (a *State) PointerLeft() { a.lang.Popups().Hover().StaleMouse() }

// ---- the tests of the UIs ----

// Parts is the fields of State, for the tests of the UIs (core/coretest).
type Parts struct {
	Root      *string
	Cfg       *config.Config
	Regions   *regions.State
	Explorer  *explorer.Tree
	Pal       *Palette
	Search    *search.Panel
	Desk      *desk.State
	Pulls     *pullreq.State
	Ask       *ask.State[func() []Effect]
	Trust     *trust.State
	EditKeys  *editkeys.State
	Cmd       *cmdline.State
	Find      *find.Box
	LspUI     *lspui.State
	Agent     *agent.State
	Proposals *proposal.State
	Review    *review.State
	Status    *statusline.State
	LineFlip  *bool
	Commands  *[]Command
	Previews  *markdown.State
}

// PartsOf is the Parts of a.
func PartsOf(a *State) Parts {
	return Parts{
		Root:      &a.root,
		Cfg:       a.cfg,
		Regions:   &a.regions,
		Explorer:  a.explorer,
		Pal:       a.pal,
		Search:    a.search,
		Desk:      &a.desk,
		Pulls:     &a.pulls,
		Ask:       &a.ask,
		Trust:     &a.trust,
		EditKeys:  &a.editKeys,
		Cmd:       &a.cmd,
		Find:      &a.find,
		LspUI:     a.lang.Popups(),
		Agent:     a.link.Agent(),
		Proposals: a.link.Proposals(),
		Review:    a.review(),
		Status:    &a.status,
		LineFlip:  &a.lineFlip,
		Commands:  &a.commands,
		Previews:  a.desk.Previews(),
	}
}

// SetParts puts cfg and tree in the place of the configuration and the file tree of
// a, for the tests of the UIs; nil leaves the one there.
func SetParts(a *State, cfg *config.Config, tree *explorer.Tree) {
	if cfg != nil {
		a.cfg = cfg
	}
	if tree != nil {
		a.explorer = tree
	}
}
