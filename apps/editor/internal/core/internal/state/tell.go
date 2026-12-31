package state

import (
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
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// tell.go is what a UI may tell the parts of State, whose fields it does not see, and
// what it asks of them for a place it names. What it reads without naming one is in
// Facts.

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

// KeepScroll leaves the view where it is, though the cursor has moved: for a UI
// where what is pressed is in view.
func (a *State) KeepScroll() { a.desk.Stay() }

// FollowCursor makes the next frame scroll to the cursor.
func (a *State) FollowCursor() { a.desk.Follow() }

// WheelEditor scrolls the current tab by wheel rows.
func (a *State) WheelEditor(wheel int) { a.desk.Wheel(wheel, a.texts().Sight(a.desk.Cur())) }

// WheelPreview scrolls the Markdown preview of the current tab by wheel rows of the
// rendered document, and leaves the cursor where it is.
func (a *State) WheelPreview(wheel int) { a.desk.WheelPreview(wheel) }

// ScrollCols moves the view of t cols columns sideways without moving the cursor.
func (a *State) ScrollCols(t *desk.Tab, cols int) { a.desk.ScrollCols(t, cols, a.texts().Sight(t)) }

// ScrollText puts display row row of the text of t at the top of its view, and column
// col at its left.
func (a *State) ScrollText(t *desk.Tab, row, col int) {
	a.desk.ScrollTo(t, row, col, a.texts().Sight(t))
}

// TextBarClick scrolls the plain editor of t, h rows high, to the part of the file that
// cell i of its scroll bar stands for.
func (a *State) TextBarClick(t *desk.Tab, h, i int) {
	v := a.texts().Sight(t)
	v.Sizes.EditRows = h
	a.desk.PressBar(t, i, v)
}

// TextTop is the row at the top of the view of the text of t, counted as AtText.Row is.
func (a *State) TextTop(t *desk.Tab) int { return a.desk.TextTop(t, a.texts().Hang(t)) }

// PreviewImage is the image called blob of the Markdown previews.
func (a *State) PreviewImage(blob string) *picture.View { return a.desk.Previews().Image(blob) }

// ---- the hover popup and the review card ----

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
	Cfg       *settings.Config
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
	Commands  *[]palette.Command
	Previews  *markdown.State
	Panes     scene.Panes // what the panes are drawn from, as it was when Parts was asked for
	Stage     stage.Stage
	Files     stage.Files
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
		Review:    a.pulls.Review(),
		Status:    &a.status,
		LineFlip:  &a.lineFlip,
		Commands:  &a.commands,
		Previews:  a.desk.Previews(),
		Panes:     a.panes(),
		Stage:     a.stage(),
		Files:     a.files(),
	}
}

// SetParts puts cfg and tree in the place of the configuration and the file tree of
// a, for the tests of the UIs; nil leaves the one there.
func SetParts(a *State, cfg *settings.Config, tree *explorer.Tree) {
	if cfg != nil {
		a.cfg = cfg
	}
	if tree != nil {
		a.explorer = tree
	}
}
