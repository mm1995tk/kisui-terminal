package editor

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/paths"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/widget"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/worktree"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/jumplist"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/panes"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/port/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/port/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/port/prhost"
)

// State is what decides what is shown: the files, the cursor, the
// keys' state, the language servers. The terminal front end (ui/tui.App)
// keeps what only a terminal has: which regions are
// shown, the terminal panel and the pane sizes the user picked.
type State struct {
	sizes  Sizes  // the sizes the UI last gave (SetSizes)
	layout Layout // the regions the UI last said it shows (SetLayout)
	// keyHelp is the place whose `?` list is open (AreaNone: none). See areakeys.go.
	keyHelp Area

	root     string
	cfg      *config.Config
	port     Port // the UI's side of what the core cannot do itself (New)
	releases bool // the terminal reports key releases (the ReleasesReported input)
	restarts bool // the UI can start the editor again (the RestartReported input)
	lsp      *lsp.Manager
	focus    Focus
	explorer *explorer.Tree // the file tree (explorer.go)
	shared   *Shared        // what the process has one of (open files, the build)
	pal      *Palette
	search   *search.Panel
	tabs     panes.State[*Tab] // the open files, and what the one or two panes show (tabs.go, window.go)
	jumps    jumplist.List     // positions to return to (Ctrl+O / Ctrl+I; jumplist.go)
	repo     worktree.Repo     // the git repository Root is in
	gd       gitdiff.State
	confirm  *YesNo      // a y/n question on the status line
	trust    folderTrust // whether the folder is trusted, and the questions about it (trust.go)

	editKeys editkeys.State // the modal editing: the mode, the keys pending, the register and what "." repeats (editkeys.go)

	cmd  CmdLine  // the bottom command line ("#" go to line, "s" select; cmdline.go)
	find find.Box // the find box ("/" and "?", Ctrl+F in insert mode; findbox.go)

	yanks   yanks.History // the texts that were yanked (yanks.go)
	lspUI   lspui.State   // what is shown of the language servers: the hover, the completion list, the signature help and the project's symbols (lspui.go)
	snip    snippet.State // the snippet of a completion being filled in
	agent   agent.State   // what agents show (the lines pointed at, the tour and the marks) and the context to send to one (agent.go)
	copied  titleCopied   // the copy icon of the title row showing a copy (copypath.go)
	noteFit noteFit       // the cursor as the last frame showed it, to keep it in view when note rows come or go (FitCursor)

	ide       IDELink        // the Claude Code IDE integration (idecall.go)
	proposals proposal.State // the changes Claude Code asks to make (ideproposal.go)
	review    review.State   // the review of the pull request shown: its threads, the open card and the comment editor (prreview.go)

	status   StatusMsg // the message of the status line
	leaving  *YesNo    // the question before quitting with unsaved changes, which is before every other one and takes the keys from everything (quit.go)
	closing  closeAsk  // what else auto-save waits for before unsaved changes are lost (quit.go)
	follow   bool      // scroll to the cursor on next render
	lineFlip bool      // line numbers shown the other way (\ held, or toggled with \)

	embedded *fieldState // what a field of another App has; nil = not a field (field.go)
	single   bool        // 単体編集モード: 1 つのファイルだけを開き、閉じたら終了する
	commands []Command
	previews markdown.State // what the Markdown previews share: their diagrams and images, and the text picked in one (preview.go)
}

// New creates the core rooted at dir, optionally opening file. p is the Port of the
// UI it is drawn by (nil: one that does nothing). The core has the process-wide parts (Shared) to itself,
// as in the TUI: Close closes them too.
//
// A mistake in a configuration file is an *config.Error and no core: shijimi
// does not start with settings it cannot read as written.
func New(p Port, dir, file string, b Build) (*State, error) {
	abs, _ := filepath.Abs(dir)
	a, err := build(NewShared(b), p, abs, false)
	if err != nil {
		return nil, err
	}
	a.marks() // the marks of agents kept for the folder (mark.go)
	a.repo = worktree.Read(abs)
	if file != "" && a.OpenFile(file) {
		a.focus = FocusEditor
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
func startView(root string, single bool) (*explorer.Tree, Focus, []Command) {
	if single {
		return explorer.Unread(root), FocusEditor, nil
	}
	return explorer.New(root), FocusExplorer, defaultCommands()
}

// build is what New and NewSingle share: the trust of the folder root, the
// configuration, and the State with every part it starts with. single is
// single-file mode.
func build(sh *Shared, p Port, root string, single bool) (*State, error) {
	folder := trust.Open(sh.Build.Config, root) // before the first git the editor runs in it
	o := sh.Build.Config
	o.NoProject = o.NoProject || folder.Restricted
	cfg, err := config.Load(root, o)
	// also with a mistake: the settings that did read give the language of the report
	p.ConfigRead(cfg)
	if err != nil {
		extcmd.Restrict(root, extcmd.Off)
		return nil, err
	}
	prhost.UseSettings(cfg, o)
	tree, focus, commands := startView(root, single)
	tree.Icons = cfg.Editor.FileIcons
	core := State{
		root:     root,
		trust:    folderTrust{State: folder, pr: waitingPR{open: nil, seq: 0}},
		cfg:      cfg,
		lsp:      lsp.NewManager(cfg, root),
		explorer: tree,
		shared:   sh,
		pal:      newPalette(portOrNop(p).Text),
		search:   search.NewPanel(cfg.Search),
		focus:    focus,
		gd:       gitdiff.NewState(),
		embedded: nil,
		single:   single,
		port:     portOrNop(p),
		find:     find.New(),
		cmd:      CmdLine{Open: false, kind: "", input: widget.NewInputField(0)},
		commands: commands,
		sizes: Sizes{
			ScreenW:      0,
			ScreenH:      0,
			EditRows:     0,
			EditorCols:   0,
			TextCols:     0,
			DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0,
		},
		layout: Layout{
			SideShown:     false,
			TermShown:     false,
			ExplorerShare: 0,
			ResizeMode:    false,
			TermInPane:    false,
		},
		keyHelp:  0,
		releases: false,
		restarts: false,
		tabs:     panes.State[*Tab]{},
		jumps:    jumplist.List{},
		repo:     worktree.Repo{Top: "", Branch: ""},
		confirm:  nil,
		review:   review.NewState(),
		editKeys: editkeys.State{
			Mode:     editkeys.Normal,
			Pending:  "",
			Register: "",
			Search:   nil,
			Hold:     editkeys.Hold{Buf: nil, Keep: false, Seq: 0},
		},
		yanks: yanks.History{},
		lspUI: lspui.NewState(),
		snip:  snippet.State{},
		agent: agent.State{
			Point:   agent.Pointing{},
			Tour:    nil,
			Marks:   agent.Marks{},
			Context: nil,
		},
		copied:    titleCopied{path: "", seq: 0},
		noteFit:   noteFit{tab: nil, marks: 0, shown: false},
		ide:       IDELink{server: nil, sel: ide.SelectionTracker{}, asked: nil},
		proposals: proposal.State{},
		status:    StatusMsg{Msg: msg.Msg{Key: "", Args: nil}, Err: false},
		leaving:   nil,
		closing:   closeAsk{refused: "", window: false, left: false},
		follow:    false,
		lineFlip:  false,
		previews: markdown.State{
			Mermaid: nil,
			Images:  nil,
			Gen:     0,
			Sel: markdown.Sel{
				On:       false,
				Dragging: false,
				A:        markdown.TextPos{Row: 0, Col: 0},
				B:        markdown.TextPos{Row: 0, Col: 0},
			},
		},
	}
	a := &core
	if cfg.Editor.Theme != "" {
		a.port.SetPalette(theme.OrDefault(cfg.Editor.Theme))
	}
	return a, nil
}

// finishStart is the last of New and NewSingle, once the file is open: the
// notices about the configuration and the keys it binds.
func (a *State) finishStart() {
	a.status.warnConfig(a.cfg.Warnings)
	a.loadKeymap()
}

// Close stops language servers; call after the program exits.
func (a *State) Close() {
	for _, t := range a.tabs.All() {
		if t.Kind() == TabText {
			t.Buf.Release()
		}
	}
	a.lsp.StopAll()
	extcmd.Restrict(a.root, extcmd.Off)
}

// Rel is p relative to the project root.
func (a *State) Rel(p string) string { return paths.RelTo(a.root, p) }

// text is m in the UI's language. The core uses it only where it has to lay out
// or match words (see Port.Text).
func (a *State) text(m msg.Msg) string { return a.port.Text(m) }
