package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/field"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/configuring"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/pasting"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
)

// State is what decides what is shown: the files, the cursor, the
// keys' state, the language servers. The terminal front end (tui.App)
// keeps what only a terminal has: which regions are
// shown, the terminal panel and the pane sizes the user picked.
type State struct {
	regions regions.State // which region has the keys, which are shown and how big they are

	root     string
	settings configuring.InUse // the settings, and what is made from them (settings.go)
	releases bool              // the terminal reports key releases (the ReleasesReported input)
	restarts bool              // the UI can start the editor again (the RestartReported input)
	explorer *explorer.Tree    // the file tree (explorer.go)
	out      outside           // what it reaches outside itself (outside.go)
	shared   *Shared           // what the process has one of (open files, the build)
	pal      *ops.Palette
	search   *search.Panel
	desk     desk.State                       // the open files, what the one or two panes show of them, and diff mode (desk.go)
	ask      ask.State[func() []event.Effect] // what the person is asked before something is lost: the y/n questions, and quitting with unsaved changes
	trust    trust.State                      // whether the folder is trusted, and the questions about it (trust.go)

	editKeys editkeys.State // the modal editing: the mode, the keys pending, the register and what "." repeats (editkeys.go)

	cmd  cmdline.State // the bottom command line ("#" go to line, "s" select; cmdline.go)
	find find.Box      // the find box ("/" and "?", Ctrl+F in insert mode; ops/finding)

	yanks  yanks.History   // the texts that were yanked (yanks.go)
	lang   language.State  // the language servers, and what is shown of them (language.go)
	snip   snippet.State   // the snippet of a completion being filled in
	clip   pasting.Wait    // the clipboard being read for a paste (ops/pasting)
	copied ops.TitleCopied // the copy icon of the title row showing a copy (ops/curpath.go)

	link  agentlink.State // the coding agents: what they show, the changes they ask to make, and the IDE connection (agent.go)
	pulls pullreq.State   // the branch checked out, the pull request compared with and its review (pullreq.go)

	status   statusline.State // the message of the status line
	ctrlHeld bool             // Ctrl has been held for a while (HoldCtrl)
	lineFlip lineFlip         // line numbers shown the other way (\ held, or toggled with \)

	embedded *field.State // what a field of another App has; nil = not a field (ops/embedding)
	single   bool         // 単体編集モード: 1 つのファイルだけを開き、閉じたら終了する
}

// New creates the core rooted at dir, optionally opening file. p is the Port of the
// UI it is drawn by (nil: one that does nothing). The core has the process-wide parts (Shared) to itself,
// as in the TUI: Close closes them too.
//
// A mistake in a configuration file is an *settings.Error and no core: shijimi
// does not start with settings it cannot read as written.
func New(p event.Port, dir, file string, b Build) (*State, error) {
	abs, _ := filepath.Abs(dir)
	a, err := build(NewShared(b), p, abs, false)
	if err != nil {
		return nil, err
	}
	a.link.ReadMarks()
	if file != "" && a.files().Open(file) {
		a.regions.SetFocus(regions.FocusEditor)
	}
	a.trust.AskIfRestricted()
	a.finishStart()
	return a, nil
}

// startView is the file tree, the focus and the commands the editor starts
// with. Single-file mode reads no folder: its tree is not loaded (no tree is
// shown, and a large repository does not slow down $EDITOR), the editor has
// focus, and there are no commands (the command palette is not reachable in
// this mode; with no commands, it cannot open the views single-file mode
// leaves out even if it were).
func startView(root string, single bool) (*explorer.Tree, regions.Focus, []palette.Command) {
	if single {
		return explorer.Unread(root), regions.FocusEditor, nil
	}
	return explorer.New(root), regions.FocusExplorer, palette.Commands()
}

// build is what New and NewSingle share: the trust of the folder root, the
// configuration, and the State with every part it starts with. single is
// single-file mode.
func build(sh *Shared, p event.Port, root string, single bool) (*State, error) {
	folder := trust.Open(sh.Build.Config, root) // before the first git the editor runs in it
	o := sh.Build.Config
	o.NoProject = o.NoProject || folder.Restricted()
	cfg, err := settings.Load(root, o)
	// also with a mistake: the settings that did read give the language of the report
	p.ConfigRead(cfg)
	if err != nil {
		extcmd.Restrict(root, extcmd.Off)
		return nil, err
	}
	prhost.UseSettings(cfg, o)
	repo := worktree.Repo{Top: "", Branch: ""} // single-file mode asks nothing of git
	if !single {
		repo = worktree.Read(root)
	}
	tree, focus, commands := startView(root, single)
	tree.UseIcons(cfg.Editor.FileIcons)
	core := State{
		root:     root,
		trust:    folder,
		settings: configuring.InUse{Config: cfg, Commands: commands},
		explorer: tree,
		shared:   sh,
		pal:      ops.NewPalette(),
		search:   search.NewPanel(cfg.Search),
		regions:  regions.Start(focus),
		embedded: nil,
		single:   single,
		out: outside{
			ui:  event.PortOrNop(p),
			app: nil,
		},
		find:     find.New(),
		cmd:      cmdline.New(),
		releases: false,
		restarts: false,
		desk:     desk.New(desk.Place{Root: root, Top: repo.Top, Single: single}, sh.buffers()),
		pulls:    pullreq.New(root, repo),
		editKeys: editkeys.State{},
		yanks:    yanks.History{},
		lang:     language.New(cfg, root),
		snip:     snippet.State{},
		clip:     pasting.Wait{},
		copied:   ops.TitleCopied{},
		link:     agentlink.New(root, single, sh.Build.Config),
		status:   statusline.State{},
		ask:      ask.State[func() []event.Effect]{},
		ctrlHeld: false,
		lineFlip: lineFlip{on: false},
	}
	a := &core
	if cfg.Editor.Theme != "" {
		a.out.ui.SetPalette(theme.OrDefault(cfg.Editor.Theme))
	}
	return a, nil
}

// finishStart is the last of New and NewSingle, once the file is open: the
// notices about the configuration and the keys it binds.
func (a *State) finishStart() {
	a.status.WarnConfig(a.settings.Config.Warnings)
	configuring.BindKeys(&a.editKeys, &a.status, a.settings.Config.Keys)
}

// Close stops language servers; call after the program exits.
func (a *State) Close() {
	a.desk.Leave()
	a.lang.Stop()
	extcmd.Restrict(a.root, extcmd.Off)
}

// Rel is p relative to the project root.
func (a *State) Rel(p string) string { return paths.RelTo(a.root, p) }
