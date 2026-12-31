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
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// tell.go is what a UI may tell the parts of State, whose fields it does not see. What it
// does to the scrolls is in scroll.go, and what it reads is in Facts.

// SetIDE hands the editor the Claude Code IDE server it answers.
func (a *State) SetIDE(s *ide.Server) { a.link.Serve(s) }

// StatusLine is the message of the status line, where a UI says what it has to say itself.
func (a *State) StatusLine() *statusline.State { return &a.status }

// HoverPopup is the hover popup, for a UI that knows which cells of its text the pointer
// is on. What follows from letting go of a selection is DragHover's.
func (a *State) HoverPopup() *lspui.HoverPopup { return a.lang.Popups().Hover() }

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
		LineFlip:  &a.lineFlip.on,
		Commands:  &a.commands,
		Previews:  a.desk.Previews(),
		Panes:     a.Panes(),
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
