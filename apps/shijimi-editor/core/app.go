package core

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/extcmd"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/paths"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/theme"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/widget"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/worktree"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/agent"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/explorer"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/gitdiff"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/helix"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/jumplist"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/markdown"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/proposal"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/review"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/search"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/snippet"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/trust"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/ide"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/prhost"
)

// Core is the state that decides what is shown: the files, the cursor, the
// keys' state, the language servers. The terminal front end (ui/tui.App)
// keeps what only a terminal has: which regions are
// shown, the terminal panel and the pane sizes the user picked.
type Core struct {
	sizes  Sizes    // the sizes the UI last gave (SetSizes)
	layout Layout   // the regions the UI last said it shows (SetLayout)
	GUI    GUIFront // what the GUI around the editor (kisui-terminal) shows and asks for (layout.go)
	// keyHelp is the place whose `?` list is open (AreaNone: none). See areakeys.go.
	keyHelp Area

	Root           string
	GitTop         string
	Cfg            *config.Config
	port           Port   // the UI's side of what the core cannot do itself (New)
	releases       bool   // the terminal reports key releases (the ReleasesReported input)
	copyOnOpenFail string // the URL openPRURL asked to open: copy it if that fails
	Lsp            *lsp.Manager
	Focus          Focus
	Explorer       *explorer.Tree // the file tree (explorer.go)
	shared         *Shared        // what the process has one of (open files, the build)
	Pal            *Palette
	symbolServer   *lsp.Client // the server the open list of the project's symbols asks (symbols.go)
	Search         *search.Panel
	Tabs           []*Tab
	jumps          jumplist.List // positions to return to (Ctrl+O / Ctrl+I; jumplist.go)
	Active         int
	Branch         string
	Gd             gitdiff.State
	onLeft         bool        // while a key acts on the left side of diff mode, Cur is its tab (diffleft.go)
	Confirm        *YesNo      // a y/n question on the status line
	Trust          folderTrust // whether the folder is trusted, and the questions about it (trust.go)

	Helix helix.State // the modal editing: the mode, the keys pending, the register and what "." repeats (helix.go)

	Cmd  CmdLine // the bottom command line ("/" search, "#" go to line, "s" select; cmdline.go)
	Find FindBar // the find bar (Ctrl+F in insert mode; findbar.go)

	LspUI   lspui.State   // what is shown of the language servers: the hover, the completion list, the signature help and the project's symbols (lspui.go)
	snip    snippet.State // the snippet of a completion being filled in
	Agent   agent.State   // what agents show (the lines pointed at, the tour and the marks) and the context to send to one (agent.go)
	copied  titleCopied   // the copy icon of the title row showing a copy (copypath.go)
	noteFit noteFit       // the cursor as the last frame showed it, to keep it in view when note rows come or go (FitCursor)

	IDE       IDELink        // the Claude Code IDE integration (idecall.go)
	Proposals proposal.State // the changes Claude Code asks to make (ideproposal.go)
	Review    review.State   // the review of the pull request shown: its threads, the open card and the comment editor (prreview.go)

	Status   StatusMsg // the message of the status line
	closing  closeAsk  // the questions before quitting or closing a tab with unsaved changes (quit.go)
	Follow   bool      // scroll to the cursor on next render
	LineFlip bool      // line numbers shown the other way (\ held, or toggled with \)

	single   bool      // 単体編集モード: 1 つのファイルだけを開き、閉じたら終了する
	Panes    PaneSplit // the editor panes side by side (window.go)
	seenTab  *Tab      // the file shown when the last event was handled
	Commands []Command
	Previews markdown.State // what the Markdown previews share: their diagrams and images, and the text picked in one (preview.go)
}

// New creates the core rooted at dir, optionally opening file. p is the Port of the
// UI it is drawn by (nil: one that does nothing). The core has the process-wide parts (Shared) to itself,
// as in the TUI: Close closes them too.
//
// A mistake in a configuration file is an *config.Error and no core: shijimi
// does not start with settings it cannot read as written.
func New(p Port, dir, file string, b Build) (*Core, error) {
	abs, _ := filepath.Abs(dir)
	a, err := build(NewShared(b), p, abs, false)
	if err != nil {
		return nil, err
	}
	a.marks() // the marks of agents kept for the folder (mark.go)
	if out, err := extcmd.Run(abs, nil, "git", "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		a.Branch = strings.TrimSpace(string(out))
	}
	if top, err := worktree.Top(abs); err == nil {
		a.GitTop = top
	}
	if file != "" && a.OpenFile(file) {
		a.Focus = FocusEditor
	}
	a.Trust.AskIfRestricted()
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
// configuration, and the Core with every part it starts with. single is
// single-file mode.
func build(sh *Shared, p Port, root string, single bool) (*Core, error) {
	folder := trust.Open(sh.Build.Config, root) // before the first git the editor runs in it
	o := sh.Build.Config
	o.NoProject = folder.Restricted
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
	findInput := widget.NewInputField(0)
	findInput.Placeholder = msg.T("app.find")
	core := Core{
		Root:     root,
		Trust:    folderTrust{State: folder, pr: waitingPR{open: nil, seq: 0}},
		Cfg:      cfg,
		Lsp:      lsp.NewManager(cfg, root),
		Explorer: tree,
		shared:   sh,
		Pal:      newPalette(portOrNop(p).Text),
		Search:   search.NewPanel(cfg.Search),
		Focus:    focus,
		Gd:       gitdiff.NewState(),
		single:   single,
		port:     portOrNop(p),
		Find:     FindBar{Open: false, Input: findInput, origin: buffer.Pos{Row: 0, Col: 0}},
		Cmd:      CmdLine{Open: false, kind: "", input: widget.NewInputField(0), from: buffer.Pos{Row: 0, Col: 0}},
		Commands: commands,
		sizes: Sizes{
			ScreenW:      0,
			ScreenH:      0,
			EditRows:     0,
			EditorCols:   0,
			TextCols:     0,
			DiffBaseCols: 0,
		},
		layout: Layout{
			SideShown:     false,
			TermShown:     false,
			ExplorerShare: 0,
			ResizeMode:    false,
			TermInPane:    false,
		},
		GUI: GUIFront{
			treeHidden:    false,
			changes:       false,
			changesPR:     false,
			focusExplorer: nil,
			focusChanges:  nil,
			changesSpace:  false,
		},
		keyHelp:        0,
		GitTop:         "",
		releases:       false,
		copyOnOpenFail: "",
		symbolServer:   nil,
		Tabs:           nil,
		jumps:          jumplist.List{},
		Active:         0,
		Branch:         "",
		onLeft:         false,
		Confirm:        nil,
		Review:         review.NewState(),
		Helix: helix.State{
			Mode:       ModeNormal,
			Pending:    "",
			Register:   "",
			LastSearch: "",
			Hold:       helix.Hold{Buf: nil, Keep: false, Seq: 0},
		},
		LspUI: lspui.NewState(),
		snip:  snippet.State{},
		Agent: agent.State{
			Point:   agent.Pointing{},
			Tour:    nil,
			Marks:   agent.Marks{},
			Context: nil,
		},
		copied:    titleCopied{path: "", seq: 0},
		noteFit:   noteFit{tab: nil, marks: 0, shown: false},
		IDE:       IDELink{server: nil, sel: ide.SelectionTracker{}, asked: nil},
		Proposals: proposal.State{},
		Status:    StatusMsg{Msg: msg.Msg{Key: "", Args: nil}, Err: false},
		closing:   closeAsk{quit: false, tab: false, asked: false},
		Follow:    false,
		LineFlip:  false,
		Panes: PaneSplit{
			Split:     false,
			Pane:      0,
			Other:     nil,
			Prev:      nil,
			otherPrev: nil,
		},
		seenTab: nil,
		Previews: markdown.State{
			Mermaid: nil,
			Images:  nil,
			Gen:     0,
			Sel: markdown.Sel{
				On:       false,
				Dragging: false,
				A:        TextPos{Row: 0, Col: 0},
				B:        TextPos{Row: 0, Col: 0},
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
func (a *Core) finishStart() {
	a.Status.warnConfig(a.Cfg.Warnings)
	a.loadKeymap()
}

// Close stops language servers; call after the program exits.
func (a *Core) Close() {
	for _, t := range a.Tabs {
		if t.Kind() == TabText {
			t.Buf.Release()
		}
	}
	a.Lsp.StopAll()
	extcmd.Restrict(a.Root, extcmd.Off)
}

// Rel is p relative to the project root.
func (a *Core) Rel(p string) string { return paths.RelTo(a.Root, p) }

// text is m in the UI's language. The core uses it only where it has to lay out
// or match words (see Port.Text).
func (a *Core) text(m msg.Msg) string { return a.port.Text(m) }
