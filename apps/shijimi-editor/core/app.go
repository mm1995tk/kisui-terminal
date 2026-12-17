package core

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/ide"
	"github.com/mm1995tk/shijimi-editor/core/internal/lsp"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// Focus is the part of the screen that takes the keys.
type Focus int

const (
	FocusEditor Focus = iota
	FocusExplorer
	FocusTerminal
	FocusChanges // the CHANGES list in diff mode
	FocusAgent   // the suggestion panel on the right
)

type span struct{ x0, x1 int }

// Core is the state that decides what is shown: the files, the cursor, the
// keys' state, the language servers. The terminal front end (ui/tui.App)
// keeps what only a terminal has: which regions are
// shown, the terminal panel and the pane sizes the user picked.
type Core struct {
	sizes        Sizes  // the sizes the UI last gave (SetSizes)
	layout       Layout // the regions the UI last said it shows (SetLayout)
	treeHidden   bool   // the file tree is not in the sidebar (SetTreeHidden)
	changesInGUI bool   // the GUI shows the CHANGES of the diff mode against HEAD (SetChangesInGUI)
	// changesPRInGUI: the GUI shows those against a pull request too (SetChangesPRInGUI).
	changesPRInGUI bool
	// guiExplorer asks the GUI to focus its file explorer (SetGUIExplorer); nil outside a GUI workspace.
	guiExplorer func() error
	// guiChanges asks the GUI to focus its CHANGES list (SetGUIChanges); nil outside a GUI workspace.
	guiChanges func() error
	// changesSpace: the next key follows a Space pressed in the GUI CHANGES list (changes-key).
	changesSpace bool
	// keyHelp is the place whose `?` list is open (AreaNone: none). See areakeys.go.
	keyHelp Area

	Root           string
	GitTop         string
	Cfg            *config.Config
	keymap         helixKeymap
	lastIns        *insertRecord // what "." repeats
	recIns         *insertRecord // the insert being recorded, until Esc
	replaying      bool          // "." is running; do not record
	port           Port          // the UI's side of what the core cannot do itself (New)
	releases       bool          // the terminal reports key releases (the ReleasesReported input)
	copyOnOpenFail string        // the URL openPRURL asked to open: copy it if that fails
	Lsp            *lspManager
	Focus          Focus
	Explorer       *Explorer
	treeTicks      int     // watch ticks since the tree was last reloaded
	shared         *Shared // what the process has one of (open files, the build)
	ownShared      bool    // the core made shared itself (New), so Close closes it
	Pal            *Palette
	wsSyms         []lsp.Symbol // rows of the project symbol picker
	wsClient       *lsp.Client  // server the project symbol picker asks
	Search         *SearchPanel
	Tabs           []*Tab
	jumps          []jumpLoc // positions to return to (Ctrl+O / Ctrl+I)
	jumpIdx        int       // where in jumps the user is; len(jumps) = at the newest
	Active         int
	Branch         string
	Gd             gitDiff
	onLeft         bool      // while a key acts on the left side of diff mode, Cur is its tab (diffleft.go)
	Confirm        *YesNo    // a y/n question on the status line
	Restricted     bool      // the folder is not trusted: restricted mode (trust.go)
	TrustAsk       *TrustAsk // the question whether to trust the folder (trust.go)
	// prFetchDeclined: the user did not trust the folder when a pull request
	// was to be fetched; while this editor runs, pull requests open without
	// fetching and without asking again (trust.go)
	prFetchDeclined bool
	Card            *PrCard   // a review thread shown like a hover
	Composer        *composer // the editor for a review comment

	// pane sizes picked by the user (0 = automatic), see resize.go

	// Helix modal state
	Mode           EditMode
	Pending        string
	count          int
	lastSearch     string
	searchBackward bool

	// bottom command line (":" commands and "/" search)
	CmdOpen  bool
	cmdKind  string
	cmdInput InputField
	cmdFrom  buffer.Pos

	// find bar (Ctrl+F in insert mode)
	FindOpen   bool
	FindInput  InputField
	findOrigin buffer.Pos

	Comp        *CompletionPopup
	sig         *SignaturePopup
	sigSeq      int // bumped on every request and close; stale replies are dropped
	snip        *snippetSession
	HoverText   string
	HoverScroll int
	hov         hoverState  // the popup's diagnostics, current section and zoom (hoversec.go)
	HoverAt     *buffer.Pos // the character a mouse-triggered popup hangs from (a place in the file, not on the screen); nil = at the cursor
	HoverWord   WordSpan    // word the pointer's pending or open hover belongs to
	HoverCell   ScreenPt    // last cell the pointer rested on without a button
	hoverPos    buffer.Pos  // the character under that cell (hoverPosOK: there is one)
	hoverPosOK  bool
	HoverSeq    int // bumped on every input; stale dwell timers and replies are dropped
	Ctx         *CtxPreview
	Point       *Pointer    // the lines an agent points at and its bubble (point.go); nil = none
	pointSeq    int         // bumped on every pointing; the timer of an older one's light is dropped
	copied      titleCopied // the copy icon of the title row showing a copy (titlecopy.go)
	marks       *markState  // the marks of agents (mark.go); nil until first needed
	markGen     int         // bumped on every change of the marks; a diff view built before it is out of date
	noteFit     noteFit     // the cursor as the last frame showed it, to keep it in view when note rows come or go (FitCursor)
	Tour        *Tour       // the tour being shown (tour.go); nil = none

	// Claude Code IDE integration (see ide.go)
	ide       *ide.Server
	props     Proposals     // agent changes waiting for the user's decision
	propShown *ProposalView // the first of them as drawn (PropView)
	selTrack  SelectionTracker

	// suggestion panel and ACP agent (see suggest.go, agent.go)
	Ag *agentState
	// PrevSel is the text of the Markdown preview picked with the mouse.
	PrevSel PreviewSel
	Sg      suggestState

	Clipboard    string
	Msg          msg.Msg
	MsgErr       bool
	confirmQuit  bool
	confirmClose bool
	closeAsked   bool // CloseTab asked the question during this key
	Follow       bool // scroll to the cursor on next render
	dragging     bool
	Hold         holdScroll
	HoldSeq      int  // tells the current hold-scroll tick chain from stale ones
	LineFlip     bool // line numbers shown the other way (\ held, or toggled with \)

	single  bool // 単体編集モード: 1 つのファイルだけを開き、閉じたら終了する
	PrevTab *Tab // the file shown before the current one (ga)
	// side by side editor panes (see window.go): the focused pane shows cur(), the
	// other one shows other, and pane is the side (0 = left) the focused one is on
	Split     bool
	Pane      int
	Other     *Tab
	otherPrev *Tab // PrevTab of the other pane
	seenTab   *Tab // the file shown when the last event was handled
	Commands  []Command
	Mermaid   map[string]*previewJob
	MdImages  map[string]*previewJob // images in the Markdown preview, by file path
	// PreviewGen counts finished jobs, so the preview is drawn again when one
	// finishes
	PreviewGen int
}

// New creates the core rooted at dir, optionally opening file. p is the Port of the
// UI it is drawn by (nil: one that does nothing). The core has the process-wide parts (Shared) to itself,
// as in the TUI: Close closes them too.
//
// A mistake in a configuration file is an *config.Error and no core: shijimi
// does not start with settings it cannot read as written.
func New(p Port, dir, file string, b Build) (*Core, error) {
	a, err := newCore(NewShared(b), p, dir, file)
	if err != nil {
		return nil, err
	}
	a.ownShared = true
	return a, nil
}

func newCore(sh *Shared, p Port, dir, file string) (*Core, error) {
	abs, _ := filepath.Abs(dir)
	untrusted := !isTrusted(sh.Build.Config, abs)
	restricted := untrusted && needsTrust(abs)
	// before the first git the editor runs in it
	restrict(abs, restrictModeOf(untrusted, restricted))
	o := sh.Build.Config
	o.NoProject = restricted
	cfg, err := config.Load(abs, o)
	// also with a mistake: the settings that did read give the language of the report
	p.ConfigRead(cfg)
	if err != nil {
		restrict(abs, restrictOff)
		return nil, err
	}
	usePRSettings(cfg, o)
	a := &Core{
		Root:       abs,
		Restricted: restricted,
		Cfg:        cfg,
		Lsp:        newLSPManager(cfg, abs),
		Explorer:   NewExplorer(abs),
		shared:     sh,
		Pal:        newPalette(),
		Search:     newSearchPanel(cfg.Search),
		Focus:      FocusExplorer,
		Gd:         gitDiff{Split: true},
		Ag:         newAgentState(),
		port:       portOrNop(p),
	}
	a.Pal.tr = a.text
	a.markList() // the marks of agents kept for the folder (mark.go)
	a.Explorer.Icons = cfg.Editor.FileIcons
	if cfg.Editor.Theme != "" {
		a.port.SetPalette(ThemeOrDefault(cfg.Editor.Theme))
	}
	a.FindInput = NewInputField(0)
	a.FindInput.Placeholder = msg.T("app.find")
	a.cmdInput = NewInputField(0)
	a.Commands = defaultCommands()
	if out, err := run(abs, nil, "git", "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		a.Branch = strings.TrimSpace(string(out))
	}
	if top, err := gitTop(abs); err == nil {
		a.GitTop = top
	}
	if file != "" && a.OpenFile(file) {
		a.Focus = FocusEditor
	}
	if restricted {
		a.askTrust(trustOnOpen)
	}
	a.warnConfig()
	a.loadKeymap()
	return a, nil
}

// NewSingle creates the core in single-file mode: only file is edited, with no
// file tree, language server, terminal, diff mode or agent panel, and the app
// ends when the file is closed. A file that does not exist opens as an empty
// buffer, which creates the file when saved. It is meant for $EDITOR.
func NewSingle(p Port, file string, b Build) (*Core, error) {
	abs, _ := filepath.Abs(file)
	dir := filepath.Dir(abs)
	// Single-file mode does not ask (it is the $EDITOR of other programs): a
	// folder that is not trusted opens in restricted mode.
	untrusted := !isTrusted(b.Config, dir)
	restricted := untrusted && needsTrust(dir)
	restrict(dir, restrictModeOf(untrusted, restricted))
	o := b.Config
	o.NoProject = restricted
	cfg, err := config.Load(dir, o)
	p.ConfigRead(cfg)
	if err != nil {
		restrict(dir, restrictOff)
		return nil, err
	}
	usePRSettings(cfg, o)
	a := &Core{
		Root:       dir,
		Restricted: restricted,
		Cfg:        cfg,
		Lsp:        newLSPManager(cfg, dir),
		Explorer:   &Explorer{root: &Node{Name: filepath.Base(dir), Path: dir, isDir: true, expanded: true, depth: -1}}, // not loaded: no tree is shown
		shared:     NewShared(b),
		ownShared:  true,
		Pal:        newPalette(),
		Search:     newSearchPanel(cfg.Search),
		Focus:      FocusEditor,
		Gd:         gitDiff{Split: true},
		Ag:         newAgentState(),
		single:     true,
		port:       portOrNop(p),
	}
	a.Pal.tr = a.text
	if cfg.Editor.Theme != "" {
		a.port.SetPalette(ThemeOrDefault(cfg.Editor.Theme))
	}
	a.FindInput = NewInputField(0)
	a.FindInput.Placeholder = msg.T("app.find")
	a.cmdInput = NewInputField(0)
	// The command palette is not reachable in this mode; with no commands, it
	// cannot open the views single-file mode leaves out even if it were.
	if !a.OpenFile(abs) {
		m := msg.T("app.cantopen")
		if !a.Msg.IsZero() {
			m = a.Msg
		}
		return nil, msg.ErrOf(m)
	}
	a.warnConfig()
	a.loadKeymap()
	return a, nil
}

// typing reports whether the editor accepts typed text right now (Helix insert mode).
func (a *Core) typing() bool {
	return a.Focus == FocusEditor && a.CurText() != nil && a.Mode == ModeInsert
}

// singleBlocked reports whether key opens something single-file mode does not
// have: the terminal.
func singleBlocked(key string) bool { return key == "ctrl+`" }

// singleBlockedCommand reports whether the ":" command is unavailable in
// single-file mode.
func singleBlockedCommand(name string) bool {
	switch name {
	case "o", "open", "e", "edit", "n", "new", "vsplit", "vs", "split", "sp", "only", "on", "sh", "run", "!", "gitdiff", "gd", "review",
		"pr", "grep", "rg", "replace", "rep", "agent", "tree", "explorer", "lsp-restart":
		return true
	}
	return false
}

// Close stops language servers; call after the program exits.
func (a *Core) Close() {
	for _, t := range a.Tabs {
		if t.Kind == TabText {
			t.Buf.Release()
		}
	}
	a.Lsp.stopAll()
	if a.Ag.Client != nil {
		a.stopAgent()
	}
	if a.ownShared && a.shared != nil {
		a.shared.Close()
	}
	restrict(a.Root, restrictOff)
}

// ---- helpers ----

// Cur is the tab shown in the focused pane, or nil when there is none: the
// tab, or its HEAD view while diff mode shows HEAD on the right (curTab is
// the tab itself).
func (a *Core) Cur() *Tab {
	t := a.shownTab(a.curTab())
	if a.onLeft && t != nil && t.Dv != nil && t.Dv.Left != nil {
		return t.Dv.Left // a key acts on the left side of diff mode (diffleft.go)
	}
	return t
}

// CurText is the current tab when it holds text, or nil.
func (a *Core) CurText() *Tab {
	if t := a.Cur(); t != nil && t.Kind == TabText {
		return t
	}
	return nil
}

func (a *Core) withBuf(f func(b *buffer.Buffer)) {
	if t := a.CurText(); t != nil {
		f(t.Buf)
		a.Follow = true
	}
}

// Info shows a message on the status line.
func (a *Core) Info(key string, args ...any) {
	a.Msg, a.MsgErr = msg.T(key, args...), false
}

// Fail shows err on the status line as an error.
func (a *Core) Fail(err error) {
	a.Msg, a.MsgErr = msg.Of(err), true
}

// SetFocus moves the keys to f (always the editor in single-file mode).
func (a *Core) SetFocus(f Focus) []Effect {
	if a.single {
		f = FocusEditor
	}
	if f == FocusExplorer {
		f = a.explorerFocus()
	}
	if f != a.Focus {
		a.keyHelp = AreaNone // the list belongs to the place that had the focus
	}
	a.Focus = f
	a.port.TermFocus(f == FocusTerminal)
	return nil
}

// Rel is p relative to the project root.
func (a *Core) Rel(p string) string { return RelTo(a.Root, p) }

func (a *Core) addTab(t *Tab) {
	a.Tabs = append(a.Tabs, t)
	a.Active = len(a.Tabs) - 1
	a.Follow = true
	a.Mode = ModeNormal
}

// reveal selects path in the file tree, which single-file mode does not have.
func (a *Core) reveal(path string) {
	if !a.single {
		a.Explorer.Reveal(path)
	}
}

// maxOpenSize is the largest file (in bytes) the editor opens as text.
const maxOpenSize = 10 << 20

// OpenFile shows the file at path, opening a tab for it unless one is open. It
// reports whether the file is shown.
func (a *Core) OpenFile(path string) bool {
	abs, _ := filepath.Abs(path)
	for i, t := range a.Tabs {
		if t.Path() == abs {
			a.Active = i
			t.Transient = false
			a.reveal(abs)
			return true
		}
	}
	if st, err := os.Stat(abs); err == nil {
		if st.IsDir() {
			a.reveal(abs)
			return false
		}
		if kind := MediaKind(abs); kind != "" {
			if v, isV := a.port.(PaneOpener); isV {
				if ok, err := v.OpenMedia(kind, abs); ok {
					if err != nil {
						a.Fail(err)
						return false
					}
					return true
				}
			}
		}
		if isImage(abs) {
			a.addTab(&Tab{Kind: TabImage, Img: NewImageView(abs)})
			a.reveal(abs)
			return true
		}
		if !st.Mode().IsRegular() {
			a.Fail(msg.Err("app.notregular", a.Rel(abs)))
			return false
		}
		if st.Size() > maxOpenSize {
			a.Fail(msg.Err("app.toolarge", a.Rel(abs)))
			return false
		}
	}
	b, err := a.shared.buffers().Open(abs)
	if err != nil {
		a.Fail(err)
		return false
	}
	t := NewTab(b)
	a.addTab(t)
	a.attachLSP(t)
	a.reveal(abs)
	return true
}

// openTransient opens path as the transient tab, which takes the place of the
// previous transient tab. A file already open is just shown as it is.
func (a *Core) openTransient(path string) bool {
	abs, _ := filepath.Abs(path)
	for i, t := range a.Tabs {
		if t.Path() == abs {
			a.Active = i
			a.reveal(abs)
			return true
		}
	}
	old := slices.IndexFunc(a.Tabs, func(t *Tab) bool { return t.Transient })
	n := len(a.Tabs)
	if !a.OpenFile(abs) || len(a.Tabs) == n {
		return false
	}
	t := a.Tabs[a.Active]
	t.Transient = true
	if t.Kind == TabText {
		t.transientVer = t.Buf.Version
	}
	if old >= 0 {
		a.dropTab(old)
		a.Tabs = slices.Insert(a.Tabs[:len(a.Tabs)-1], old, t)
		a.Active = old
	}
	return true
}

// KeepTransients turns transient tabs that have been edited into normal tabs.
func (a *Core) KeepTransients() {
	for _, t := range a.Tabs {
		if t.Transient && t.Kind == TabText && t.Buf.Version != t.transientVer {
			t.Transient = false
		}
	}
}

func (a *Core) save() []Effect {
	t := a.CurText()
	if t == nil {
		return nil
	}
	if t.Buf.Path == "" {
		return a.saveAs()
	}
	return a.saveTab(t)
}

func (a *Core) saveTab(t *Tab) []Effect {
	if !a.writeTab(t) {
		return nil
	}
	return Batch(a.settleMarks(t), a.afterSave())
}

// writeTab writes t to its file and tells the language servers. The answer
// is false when it could not be written (the reason is on the status line).
func (a *Core) writeTab(t *Tab) bool {
	if err := t.Buf.Save(); err != nil {
		a.Fail(err)
		return false
	}
	cs, _ := a.Lsp.clientsFor(t)
	a.SyncLSP()
	for _, c := range cs {
		c.DidSave(t.Buf.Path)
	}
	a.Explorer.loadGitStatus()
	a.Info("app.saved", a.Rel(t.Buf.Path))
	return true
}

// saveAll writes every changed file. The answer is the writes of the marks
// file for the marks whose lines moved (settleMarks).
func (a *Core) saveAll() []Effect {
	n := 0
	var marks []Effect
	for _, t := range a.Tabs {
		if t.dirty() && t.Buf.Path != "" {
			if !a.writeTab(t) {
				return marks
			}
			marks = Batch(marks, a.settleMarks(t))
			n++
		}
	}
	a.Info("app.savedmany", n)
	return marks
}

func (a *Core) saveAs() []Effect {
	t := a.CurText()
	if t == nil {
		return nil
	}
	if t.Buf.ReadOnly {
		a.Fail(msg.Err("buffer.readonly"))
		return nil
	}
	initial := a.Explorer.targetDir() + string(filepath.Separator)
	if t.Buf.Path != "" {
		initial = t.Buf.Path
	}
	return a.Pal.Ask(msg.T("app.saveas"), initial, func(v string) []Effect {
		return a.saveTo(t, v)
	})
}

func (a *Core) saveTo(t *Tab, v string) []Effect {
	if t.Buf.ReadOnly {
		// the HEAD view of diff mode: it is no file, and naming it one would end the view
		a.Fail(msg.Err("buffer.readonly"))
		return nil
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	if !filepath.IsAbs(v) {
		v = filepath.Join(a.Root, v)
	}
	isNew := t.Buf.Path != v
	t.Buf.SetPath(v)
	t.Hl = NewHighlighter(v)
	cmd := a.saveTab(t)
	if isNew {
		a.attachLSP(t)
	}
	a.Explorer.Refresh()
	a.Explorer.Reveal(v)
	return cmd
}

// newFile asks for a name and creates the file. A file without a name has
// nowhere to be saved, so one is never created.
func (a *Core) newFile() []Effect {
	if a.single {
		return nil
	}
	return a.newFileIn(a.Root)
}

func (a *Core) newFileIn(dir string) []Effect {
	return a.Pal.Ask(msg.T("app.newfile"), dir+string(filepath.Separator), func(v string) []Effect {
		return a.createFile(v)
	})
}

// createFile creates the file at v (relative to the root unless absolute),
// with its parent folders, unless it exists, and opens it.
func (a *Core) createFile(v string) []Effect {
	v = strings.TrimSpace(v)
	if v == "" || strings.HasSuffix(v, string(filepath.Separator)) {
		return nil
	}
	if !filepath.IsAbs(v) {
		v = filepath.Join(a.Root, v)
	}
	if _, err := os.Stat(v); err != nil {
		if err := os.MkdirAll(filepath.Dir(v), 0o755); err != nil {
			a.Fail(err)
			return nil
		}
		if err := os.WriteFile(v, nil, 0o644); err != nil {
			a.Fail(err)
			return nil
		}
	}
	a.Explorer.Refresh()
	if a.OpenFile(v) {
		return a.SetFocus(FocusEditor)
	}
	return nil
}

func (a *Core) newFolder() []Effect {
	return a.Pal.Ask(msg.T("app.newfolder"), a.Explorer.targetDir()+string(filepath.Separator), func(v string) []Effect {
		v = strings.TrimSpace(v)
		if v == "" {
			return nil
		}
		if !filepath.IsAbs(v) {
			v = filepath.Join(a.Root, v)
		}
		if err := os.MkdirAll(v, 0o755); err != nil {
			a.Fail(err)
			return nil
		}
		a.Explorer.Refresh()
		a.Explorer.Reveal(v)
		return nil
	})
}

func (a *Core) renameFile() []Effect {
	n := a.Explorer.selected()
	if n == nil {
		return nil
	}
	old := n.Path
	return a.Pal.Ask(msg.T("app.newname"), old, func(v string) []Effect {
		v = strings.TrimSpace(v)
		if v == "" || v == old {
			return nil
		}
		if !filepath.IsAbs(v) {
			v = filepath.Join(filepath.Dir(old), v)
		}
		if _, err := os.Stat(v); err == nil {
			a.Fail(msg.Err("app.exists", a.Rel(v)))
			return nil
		}
		if err := os.Rename(old, v); err != nil {
			a.Fail(err)
			return nil
		}
		a.MovePaths(old, v)
		a.Explorer.Refresh()
		a.Explorer.Reveal(v)
		a.Info("app.renamed", a.Rel(v))
		return nil
	})
}

func (a *Core) deleteFile() []Effect {
	n := a.Explorer.selected()
	if n == nil {
		return nil
	}
	target := n.Path
	return a.Pal.Ask(msg.T("app.confirmdelete", a.Rel(target)), "", func(v string) []Effect {
		if strings.TrimSpace(strings.ToLower(v)) != "y" {
			return nil
		}
		if err := os.RemoveAll(target); err != nil {
			a.Fail(err)
			return nil
		}
		a.Explorer.Refresh()
		a.Info("app.deleted", a.Rel(target))
		return nil
	})
}

// CloseTab closes the current tab; force closes it without asking about unsaved
// changes.
func (a *Core) CloseTab(force bool) []Effect {
	t := a.curTab()
	if t == nil {
		return nil
	}
	if !force && t.dirty() && !a.confirmClose {
		a.confirmClose = true
		a.closeAsked = true
		a.Msg, a.MsgErr = msg.T("app.closeunsaved"), true
		return nil
	}
	a.confirmClose = false
	keep := a.Other
	a.dropTab(a.Active)
	switch {
	case a.Split && keep != nil:
		// the pane of the closed file goes, and the other file fills the area
		a.Split, a.Pane, a.Other, a.otherPrev = false, 0, nil, nil
		a.Active = a.tabIndex(keep)
	case a.Active >= len(a.Tabs):
		a.Active = len(a.Tabs) - 1
	}
	a.Comp = nil
	a.Mode = ModeNormal
	if a.single {
		return a.Quit()
	}
	if len(a.Tabs) == 0 && a.Focus == FocusEditor {
		a.Focus = a.explorerFocus()
	}
	return nil
}

// CloseTabs closes every tab but keep (nil keeps none). When any tab to close
// has unsaved changes and force is off, nothing is closed.
func (a *Core) CloseTabs(keep *Tab, force bool) []Effect {
	if a.single {
		return nil
	}
	n := 0
	for _, t := range a.Tabs {
		if t != keep && t.dirty() {
			n++
		}
	}
	if !force && n > 0 {
		a.Fail(msg.Err("app.closeunsavedn", n))
		return nil
	}
	for i, v := range slices.Backward(a.Tabs) {
		if v != keep {
			a.dropTab(i)
		}
	}
	a.Split, a.Pane, a.Other, a.otherPrev, a.PrevTab = false, 0, nil, nil, nil
	a.Active = max(a.tabIndex(keep), 0)
	a.seenTab = a.curTab()
	a.confirmClose = false
	a.Comp = nil
	a.Mode = ModeNormal
	if len(a.Tabs) == 0 && a.Focus == FocusEditor {
		a.Focus = FocusExplorer
	}
	return nil
}

// dropTab removes tab i and releases what it holds; the caller fixes active.
func (a *Core) dropTab(i int) {
	t := a.Tabs[i]
	if t.Kind == TabText && t.Lang != nil {
		a.detachLSP(t)
	}
	if t.Img != nil {
		a.port.ImageClosed(t.Img.Id)
	}
	if t.Kind == TabText {
		t.Buf.Release()
	}
	a.Tabs = append(a.Tabs[:i], a.Tabs[i+1:]...)
}

// SwitchLast shows the file shown before the current one (ga).
func (a *Core) SwitchLast() {
	i := slices.Index(a.Tabs, a.PrevTab)
	if a.PrevTab == nil || i < 0 || i == a.Active {
		a.InfoText(msg.T("app.nolast"))
		return
	}
	a.pushJump()
	a.showInPane(i)
}

// TrackLast remembers the file that was current before the active one changed.
// A file that was closed in the meantime is not remembered.
func (a *Core) TrackLast() {
	cur := a.curTab()
	if cur != a.seenTab {
		if a.seenTab != nil && slices.Contains(a.Tabs, a.seenTab) {
			a.PrevTab = a.seenTab
		}
		a.seenTab = cur
	}
}

// ToggleSide shows or hides the sidebar.
func (a *Core) ToggleSide() {
	if a.single || (a.treeHidden && !a.ChangesListShown()) {
		return // nothing to show or hide: the tree is elsewhere and there is no CHANGES list
	}
	a.SetSide(!a.SideShown())
	if !a.SideShown() && (a.Focus == FocusExplorer || a.Focus == FocusChanges) {
		a.Focus = FocusEditor
	}
}

// ToggleTerm shows or hides the terminal panel and moves the focus with it.
func (a *Core) ToggleTerm() []Effect {
	if a.single {
		return nil
	}
	if a.TermInPane() {
		a.port.TermToggle()
		return nil
	}
	if a.TermShown() && a.Focus == FocusTerminal {
		a.SetTerm(false)
		return a.SetFocus(FocusEditor)
	}
	a.SetTerm(true)
	return a.SetFocus(FocusTerminal)
}

func (a *Core) dirtyCount() int {
	n := 0
	for _, t := range a.Tabs {
		if t.dirty() {
			n++
		}
	}
	return n
}

// Quit ends the program, asking first when files have unsaved changes.
func (a *Core) Quit() []Effect {
	if d := a.dirtyCount(); d > 0 && !a.confirmQuit {
		a.confirmQuit = true
		a.Msg, a.MsgErr = msg.T("app.quitunsaved", d), true
		return nil
	}
	a.port.TermClose()
	return a.exit()
}

// exit says the program may end (the Port's Exit).
func (a *Core) exit() []Effect {
	a.flushMarks() // a write of the marks file that has not run yet would be lost
	a.port.Exit()
	return nil
}

// OpenFind opens the find bar on the current file.
func (a *Core) OpenFind() []Effect {
	t := a.CurText()
	if t == nil {
		return nil
	}
	a.FindOpen = true
	a.Focus = FocusEditor
	a.findOrigin = t.Buf.Cur
	if sel := t.Buf.SelectedText(); sel != "" && !strings.Contains(sel, "\n") {
		a.FindInput.SetValue(sel)
	}
	a.FindInput.CursorEnd()
	a.FindInput.Focus()
	return nil
}

func (a *Core) closeFind() {
	a.FindOpen = false
	a.FindInput.Blur()
}

func (a *Core) findNext(from buffer.Pos, backward bool) {
	t := a.CurText()
	q := a.FindInput.Value()
	if t == nil || q == "" {
		return
	}
	p, ok := t.Buf.Find(q, from, backward)
	if !ok {
		a.Msg, a.MsgErr = msg.T("app.notfound").Add(q), true
		return
	}
	a.Msg = msg.Msg{}
	t.Buf.SelectRange(p, buffer.Pos{Row: p.Row, Col: p.Col + len([]rune(q))})
	a.Follow = true
}

func (a *Core) toggleComment() {
	if t := a.CurText(); t != nil {
		t.Buf.ToggleComment(commentPrefix(t.Buf.Path))
		a.Follow = true
	}
}

// CopyText puts s in the clipboard register and on the user's clipboard (the
// Port's WriteClipboard).
func (a *Core) CopyText(s string) {
	a.Clipboard = s
	a.port.WriteClipboard(s)
}

// activePath is the file of the current tab, or "" when it has none.
func (a *Core) activePath() string {
	if t := a.Cur(); t != nil {
		return t.Path()
	}
	return ""
}

// copyPath copies p to the clipboard (relative to the root unless abs) and
// shows what was copied.
func (a *Core) copyPath(p string, abs bool) {
	if p == "" {
		a.Fail(msg.Err("app.nopathfile"))
		return
	}
	if abs {
		if ap, err := filepath.Abs(p); err == nil {
			p = ap
		}
	} else {
		p = a.Rel(p)
	}
	a.CopyText(p)
	a.Info("app.pathcopied", p)
}

func (a *Core) pasteText() string {
	if s, ok := ReadSystemClipboard(); ok {
		return s
	}
	return a.Clipboard
}

// ---- update ----

// ScheduleAutoSave starts a timer for every named tab edited since the last
// call. The timer is ignored if the buffer changed again before it fires.
func (a *Core) ScheduleAutoSave() []Effect {
	if !a.Cfg.Editor.AutoSave {
		return nil
	}
	var effs []Effect
	for _, t := range a.Tabs {
		if !t.dirty() || t.Buf.Path == "" || t.AutoVer == t.Buf.Version {
			continue
		}
		t.AutoVer = t.Buf.Version
		effs = append(effs, StartTimer{After: a.Cfg.Editor.AutoSaveDelay, Fire: AutoSaveDue{tab: t, ver: t.Buf.Version}})
	}
	return effs
}

func (a *Core) handleAutoSave(m AutoSaveDue) []Effect {
	t := m.tab
	if !t.dirty() || t.Buf.Version != m.ver || t.Buf.Path == "" || !slices.Contains(a.Tabs, t) {
		return nil
	}
	if t.Buf.DiskChanged() {
		return nil // never overwrite another process's change silently
	}
	return a.saveTab(t)
}

// Update takes an Input or an Event (or one of the front end's notices:
// KeyReleased, ReleasesReported), brings the state up to date (transients,
// split, last tab, LSP, selection) and returns the Effects of the message and
// the ones every round owes (auto-save, preview, lexing).
func (a *Core) Update(msg any) []Effect {
	a.settleViews()
	return a.round(a.handle(msg))
}

// Apply is Update for a change that is not a message: fn changes the state
// (the TUI's mouse handling and terminal events), and the round's bookkeeping follows
// as after any message.
func (a *Core) Apply(fn func() []Effect) []Effect {
	a.settleViews()
	return a.round(fn())
}

// round brings the state up to date after a message and adds the Effects
// every round owes to effs.
func (a *Core) round(effs []Effect) []Effect {
	a.KeepTransients()
	a.NormalizeSplit()
	a.TrackLast()
	a.syncHeads()
	a.tellRefused()
	a.SyncLSP()
	a.NotifySelection()
	return Batch(effs, a.ScheduleAutoSave(), a.SyncPreview(), a.LexTabs(), a.SemanticTabs())
}

func (a *Core) handle(msg any) []Effect {
	switch msg := msg.(type) {
	case Event:
		return a.HandleEvent(msg)
	case ReleasesReported:
		a.releases = msg.On
	case KeyReleased:
		a.holdScrollRelease(msg.Key)
		a.lineFlipRelease(msg.Key)
	case Input:
		return a.handleInput(msg)
	}
	return nil
}

// handleInput takes an Input from whichever front end made it.
func (a *Core) handleInput(in Input) []Effect {
	switch msg := in.(type) {
	case Key:
		a.Ag.Sel = AgentSel{}
		a.PrevSel = PreviewSel{}
		if a.Hold.Buf != nil && !a.Hold.continues(msg) {
			a.stopHoldScroll() // another key ends the scroll
		}
		a.lineFlipOtherKey(msg)
		a.staleMouseHover() // a pending mouse hover is stale once the user types
		// Fast typing can deliver several runes in one message; Helix-style
		// commands need them one at a time.
		if utf8.RuneCountInString(msg.Text) > 1 {
			var cmds [][]Effect
			for _, r := range msg.Text {
				cmds = append(cmds, a.HandleKey(Key{Code: r, Text: string(r), Mod: msg.Mod}))
			}
			return Batch(cmds...)
		}
		return a.HandleKey(msg)
	case Paste:
		a.staleMouseHover()
		return a.HandlePaste(msg)
	case Sizes:
		a.SetSizes(msg)
	case Layout:
		a.SetLayout(msg)
	}
	return nil
}

func (a *Core) handleLSPEvent(e lsp.Event) []Effect {
	switch {
	case e.Resolved != nil:
		a.tsgoResolved(*e.Resolved)
	case e.Err != nil:
		a.Fail(e.Err)
	case e.Message != "":
		a.InfoText(msg.S(fmt.Sprintf("[%s] %s", e.Server, FirstLine(e.Message))))
	case e.Edit != nil:
		if len(e.Edit) > 0 {
			a.applyWorkspaceEdit(e.Edit)
		}
	case e.Document != "":
		if strings.HasPrefix(e.Document, "file:") {
			if a.OpenFile(lsp.Path(e.Document)) {
				return a.SetFocus(FocusEditor)
			}
			return nil
		}
		return a.openURL(e.Document)
	case e.URI != "":
		p := lsp.Path(e.URI)
		if a.Lsp.Diags[p] == nil {
			a.Lsp.Diags[p] = map[string][]lsp.Diagnostic{}
		}
		a.Lsp.Diags[p][e.Server] = e.Diagnostics
	}
	return nil
}

// HandleKey is the entry for every key press: it closes what a key closes (the
// pointer's popups, the signature help) and hands the key to whatever takes
// it: an open overlay, the command line, the resize mode, or the focused
// region.
func (a *Core) HandleKey(in Key) []Effect {
	key := in.String()
	// The question "discard and close?" is answered by asking to close again, by
	// any key that does it (Space b d, or a key the user bound to :bc). It ends
	// with the first key that neither asks again nor continues a Space sequence.
	a.closeAsked = false
	defer func() {
		if !a.closeAsked && key != "q" && key != "esc" && !a.InSpaceTree() {
			a.confirmClose = false
		}
	}()
	a.Msg = msg.Msg{}
	if a.sig != nil && (key == "esc" || !a.sigVisible()) {
		a.closeSignature()
	}
	if a.HoverAt != nil {
		// A popup the pointer opened never takes keys: it closes whatever has the
		// focus, and the key goes on to it.
		a.HoverText, a.HoverAt = "", nil
	}
	if a.Card != nil && a.Card.ByPointer {
		a.Card = nil // the same for a comment card the pointer opened
	}
	if key != "ctrl+q" {
		a.confirmQuit = false
	}
	if a.keyHelp != a.activeArea() {
		// The `?` list of a place that no longer has the keys (the pointer moved
		// the focus, a popup came over it) does not come back.
		a.keyHelp = AreaNone
	}

	if a.TrustAsk != nil {
		return a.handleTrustKey(key)
	}
	if a.Search.Open {
		return a.HandleSearchKey(in)
	}
	if a.Pal.Open {
		return a.handlePaletteKey(in)
	}
	if a.Composer != nil {
		return a.HandleComposerKey(in)
	}
	if a.Confirm != nil {
		return a.handleConfirmKey(key)
	}
	if a.props.Len() > 0 {
		return a.handleProposalKey(in)
	}
	if a.Ctx != nil {
		return a.HandleContextKey(in)
	}
	if a.CmdOpen {
		return a.handleCmdlineKey(in)
	}
	if a.InResizeMode() {
		if ResizeExitKey(key) {
			a.layout.ResizeMode = false
			a.ClearMsg()
		} else {
			a.Info("resize.hint")
		}
		a.port.ResizeKey(key)
		return nil
	}
	if a.changesSpace {
		// The Space the GUI pressed in its CHANGES list: this key follows it, whatever has the focus here.
		a.changesSpace = false
		if key == "esc" {
			a.Pending = ""
			return nil
		}
		if !a.InSpaceTree() {
			a.Pending = " "
		}
		cmd := a.spaceKey(key)
		// A group of the Space tree waits for one more key, which follows the same way.
		a.changesSpace = a.InSpaceTree()
		return cmd
	}
	if a.Card != nil {
		if cmd, handled := a.handleCardKey(in); handled {
			return cmd
		}
	}
	if a.Point != nil && a.Point.Bubble && a.Focus != FocusTerminal {
		// The bubble of a pointing closes at a key that does not go to the
		// terminal (where the person may be talking to the agent): Esc only
		// closes it, any other key closes it and goes on.
		a.closePointBubble()
		if key == "esc" {
			return nil
		}
	}
	if a.HoverText != "" {
		if d := hoverScrollKey(key); d != 0 {
			a.ScrollHover(d)
			return nil
		}
		switch key {
		case "y":
			return a.CopyHover()
		case "tab":
			a.NextHoverSection()
			return nil
		case "z":
			a.ToggleHoverZoom()
			return nil
		}
		a.HoverText = ""
		if key == "esc" {
			return nil
		}
	}
	if a.Comp != nil {
		if cmd, handled := a.handleCompletionKey(in); handled {
			return cmd
		}
	}
	if a.snip != nil {
		if cmd, handled := a.handleSnippetKey(in); handled {
			return cmd
		}
	}

	if a.Focus == FocusTerminal {
		// The shell owns the keyboard; only these two stay global. Ctrl+J is not
		// one of them: many terminals send Shift+Enter as LF, which arrives as
		// ctrl+j, and the program in the shell takes it as a newline.
		switch key {
		case "ctrl+q":
			return a.Quit()
		case "ctrl+`":
			return a.ToggleTerm()
		}
		a.port.TermKey(in)
		return nil
	}

	if a.single && singleBlocked(key) {
		return nil
	}
	switch key {
	case "ctrl+q":
		return a.Quit()
	case "ctrl+s":
		return a.save()
	case "ctrl+`":
		return a.ToggleTerm()
	}

	switch a.Focus {
	case FocusExplorer:
		return a.HandleExplorerKey(in)
	case FocusChanges:
		return a.handleChangesKey(in)
	case FocusAgent:
		return a.handleAgentKey(in)
	}
	t := a.Cur()
	if t == nil {
		if a.treeHidden {
			// The keys stay in the editor with no tab to show: the Space leader works
			// here as it does in the tree.
			if a.InSpaceTree() {
				return a.spaceKey(key)
			}
			if key == "space" {
				a.Pending = " "
				return nil
			}
		}
		if key == "esc" || key == "tab" || key == "space" {
			a.SetSide(true)
			return a.SetFocus(FocusExplorer)
		}
		if key == ":" {
			return a.openCmdline(":")
		}
		return nil
	}
	switch t.Kind {
	case TabImage:
		if a.InSpaceTree() {
			return a.spaceKey(key)
		}
		switch key {
		case "q", "esc":
			return a.CloseTab(true)
		case ":":
			return a.openCmdline(":")
		case "space":
			a.Pending = " "
		}
		return nil
	}
	if a.tourHasKeys() {
		// n, p, q and ? are the tour's while it lasts (the editor's n and p come
		// back when it ends); any other key goes on to the editor.
		if cmd, handled := a.areaKey(AreaTour, key); handled {
			return cmd
		}
	}
	if l := a.DiffLeft(t); l != nil {
		return a.keyOnLeft(t, l, in)
	}
	return a.dispatchEditorKey(in)
}

// dispatchEditorKey hands a key to the editor: the find bar, or the keys of the mode.
func (a *Core) dispatchEditorKey(in Key) []Effect {
	if a.FindOpen {
		return a.handleFindKey(in)
	}
	return a.HandleHelixKey(in)
}

func (a *Core) handleCompletionKey(msg Key) ([]Effect, bool) {
	if !a.completionApplies() {
		// Something other than typing moved the cursor (shj point, the IDE
		// connection's openFile, ...): the popup would replace from where it was
		// opened to the cursor. It goes, and the key goes on.
		a.Comp = nil
		return nil, false
	}
	c := a.Comp
	switch msg.String() {
	case "up", "ctrl+k", "shift+tab":
		c.Sel = (c.Sel - 1 + len(c.Items)) % len(c.Items)
		return nil, true
	case "down", "ctrl+j":
		c.Sel = (c.Sel + 1) % len(c.Items)
		return nil, true
	case "tab", "enter":
		a.acceptCompletion()
		return nil, true
	case "esc":
		a.Comp = nil
		return nil, false
	}
	return nil, false
}

func (a *Core) handlePaletteKey(msg Key) []Effect {
	p := a.Pal
	// A text prompt (Palette.Ask) has no list: Ctrl+J / Ctrl+K are the input's.
	if !p.prompt.IsZero() {
		if k := msg.String(); k == "ctrl+j" || k == "ctrl+k" {
			return a.paletteInput(msg)
		}
	}
	switch msg.String() {
	case "esc", "ctrl+c":
		p.Close()
		return nil
	case "up", "ctrl+k", "shift+tab":
		if p.Sel > 0 {
			p.Sel--
		}
		return nil
	case "down", "ctrl+j", "tab":
		if p.Sel < len(p.items)-1 {
			p.Sel++
		}
		return nil
	case "enter":
		return a.submitPalette()
	}
	return a.paletteInput(msg)
}

// paletteInput passes a key or a paste to the palette's query.
func (a *Core) paletteInput(msg Input) []Effect {
	p := a.Pal
	old := p.Input.Value()
	a.lineInputUpdate(&p.Input, msg)
	p.Sel = 0
	p.filter(a.Commands)
	if p.picking && p.live && p.Input.Value() != old {
		return p.queryLater()
	}
	return nil
}

func (a *Core) submitPalette() []Effect {
	p := a.Pal
	v := p.Input.Value()
	p.Close()
	if p.picking {
		if p.Sel < len(p.items) && p.OnPick != nil {
			return p.OnPick(p.items[p.Sel].index)
		}
		return nil
	}
	if !p.prompt.IsZero() {
		if p.onSubmit != nil {
			return p.onSubmit(v)
		}
		return nil
	}
	switch {
	case strings.HasPrefix(v, ":"):
		return a.ExecCommand(strings.TrimSpace(v[1:]))
	case strings.HasPrefix(v, ">"):
		if p.Sel < len(p.items) {
			return a.Commands[p.items[p.Sel].index].run(a)
		}
	default:
		if p.Sel < len(p.items) {
			f := p.files[p.items[p.Sel].index]
			a.pushJump()
			if a.OpenFile(filepath.Join(a.Root, f)) {
				return a.SetFocus(FocusEditor)
			}
		}
	}
	return nil
}

// HandleExplorerKey handles a key press while the file tree has the focus.
func (a *Core) HandleExplorerKey(in Key) []Effect {
	key := in.String()
	if a.InSpaceTree() {
		return a.spaceKey(key)
	}
	effs, _ := a.areaKey(AreaTree, key)
	return effs
}

func (a *Core) handleFindKey(msg Key) []Effect {
	t := a.CurText()
	if t == nil {
		a.closeFind()
		return nil
	}
	switch msg.String() {
	case "esc":
		a.closeFind()
		return nil
	case "enter", "down", "f3":
		a.findNext(t.Buf.Cur, false)
		return nil
	case "up", "shift+tab", "shift+f3":
		s, _, ok := t.Buf.Selection()
		if !ok {
			s = t.Buf.Cur
		}
		a.findNext(s, true)
		return nil
	case "ctrl+f":
		return nil
	}
	return a.findInputUpdate(msg)
}

// findInputUpdate passes a key or a paste to the find bar.
func (a *Core) findInputUpdate(msg Input) []Effect {
	before := a.FindInput.Value()
	a.lineInputUpdate(&a.FindInput, msg)
	if a.FindInput.Value() != before {
		a.findNext(a.findOrigin, false)
	}
	return nil
}

// handleEditorKey is the modeless editing used by Helix insert mode.
func (a *Core) handleEditorKey(msg Key) []Effect {
	t := a.CurText()
	if t != nil && t.Buf.HasExtra() && multiEditable(msg) {
		a.Comp = nil
		t.Buf.ForEachCursor(func() { a.editorKey(t, msg) })
		a.Follow = true
		return nil
	}
	return a.editorKey(t, msg)
}

// multiEditable reports whether msg is a movement or editing key that
// applies to every cursor.
func multiEditable(msg Key) bool {
	if Typed(msg) != "" {
		return true
	}
	switch msg.String() {
	case "left", "right", "up", "down", "shift+left", "shift+right", "shift+up", "shift+down",
		"home", "end", "shift+home", "shift+end", "ctrl+left", "ctrl+right", "alt+b", "alt+f",
		"ctrl+shift+left", "ctrl+shift+right", "enter", "tab", "backspace", "ctrl+h", "delete", "space":
		return true
	}
	return false
}

func (a *Core) editorKey(t *Tab, in Key) []Effect {
	if t == nil {
		return nil
	}
	b := t.Buf
	a.Follow = true
	page := a.PageSize()

	switch in.String() {
	case "esc":
		b.ClearSelection()
		b.ClearExtra()
		a.Comp = nil
	case "alt+left":
		return a.jumpMove(-1)
	case "alt+right":
		return a.jumpMove(1)
	case "alt+pgup":
		a.scrollHalfScreen(t, -1)
	case "alt+pgdown":
		a.scrollHalfScreen(t, 1)
	case "left":
		b.MoveCursor(buffer.Left, false)
	case "right":
		b.MoveCursor(buffer.Right, false)
	case "up":
		b.MoveCursor(buffer.Up, false)
	case "down":
		b.MoveCursor(buffer.Down, false)
	case "shift+left":
		b.MoveCursor(buffer.Left, true)
	case "shift+right":
		b.MoveCursor(buffer.Right, true)
	case "shift+up":
		b.MoveCursor(buffer.Up, true)
	case "shift+down":
		b.MoveCursor(buffer.Down, true)
	case "home":
		b.MoveCursor(buffer.Home, false)
	case "end":
		b.MoveCursor(buffer.End, false)
	case "shift+home":
		b.MoveCursor(buffer.Home, true)
	case "shift+end":
		b.MoveCursor(buffer.End, true)
	case "ctrl+left", "alt+b":
		b.MoveCursor(buffer.WordLeft, false)
	case "ctrl+right", "alt+f":
		b.MoveCursor(buffer.WordRight, false)
	case "ctrl+shift+left":
		b.MoveCursor(buffer.WordLeft, true)
	case "ctrl+shift+right":
		b.MoveCursor(buffer.WordRight, true)
	case "ctrl+home":
		b.MoveCursor(buffer.DocStart, false)
	case "ctrl+end":
		b.MoveCursor(buffer.DocEnd, false)
	case "ctrl+shift+home":
		b.MoveCursor(buffer.DocStart, true)
	case "ctrl+shift+end":
		b.MoveCursor(buffer.DocEnd, true)
	case "pgup":
		b.MoveLines(-page, false)
	case "pgdown":
		b.MoveLines(page, false)
	case "shift+pgup":
		b.MoveLines(-page, true)
	case "shift+pgdown":
		b.MoveLines(page, true)
	case "alt+up":
		b.MoveLine(-1)
	case "alt+down":
		b.MoveLine(1)
	case "enter":
		b.Newline()
	case "tab":
		b.Indent()
	case "shift+tab":
		b.Outdent()
	case "backspace", "ctrl+h":
		b.Backspace()
		return a.refreshCompletion()
	case "delete":
		b.Delete()
	case "ctrl+z":
		b.Undo()
	case "ctrl+y", "ctrl+shift+z":
		b.Redo()
	case "ctrl+a":
		b.SelectAll()
	case "ctrl+c":
		if s := b.SelectedText(); s != "" {
			a.CopyText(s)
		} else {
			a.CopyText(string(b.Lines[b.Cur.Row]) + "\n")
		}
		a.InfoText(msg.T("app.copied"))
	case "ctrl+x":
		if s := b.SelectedText(); s != "" {
			a.CopyText(s)
			b.DeleteSelection()
		} else {
			a.CopyText(b.CutLine())
		}
	case "ctrl+v":
		if s := a.pasteText(); s != "" {
			b.InsertBlock(s)
		}
	case "ctrl+f":
		return a.OpenFind()
	case "ctrl+_", "ctrl+/":
		a.toggleComment()
	case "ctrl+space":
		return a.completion()
	case "f12":
		return a.gotoDefinition()
	case "shift+f12":
		return a.references()
	case "f2":
		return a.rename()
	case "space":
		b.Insert(" ")
		a.Comp = nil
	default:
		if s := Typed(in); s != "" {
			if rs := []rune(s); len(rs) == 1 {
				b.TypeRune(rs[0])
			} else {
				b.Insert(s)
			}
			return a.afterTyping(t, []rune(s))
		}
	}
	return nil
}

// afterTyping opens or refreshes the completion and signature popups.
func (a *Core) afterTyping(t *Tab, typed []rune) []Effect {
	if len(typed) != 1 {
		return nil
	}
	return Batch(a.signatureTyped(t, typed[0]), a.completionTyped(t, typed[0]))
}

func (a *Core) completionTyped(t *Tab, r rune) []Effect {
	if a.Comp != nil {
		if isIdent(r) {
			a.Comp.filter()
			if len(a.Comp.Items) == 0 {
				a.Comp = nil
			}
			return nil
		}
		a.Comp = nil
	}
	// Typing must not report a missing or starting server; only an explicit
	// request does.
	if a.Lsp.client(t, "completionProvider") == nil {
		return nil
	}
	cs, _ := a.Lsp.clientsFor(t)
	for _, c := range cs {
		if c.IsCompletionTrigger(r) {
			return a.completion()
		}
	}
	if isIdent(r) {
		ws := wordStart(t.Buf)
		if t.Buf.Cur.Col-ws.Col == 2 {
			return a.completion()
		}
	}
	return nil
}

func (a *Core) refreshCompletion() []Effect {
	if a.Comp == nil {
		return nil
	}
	if leftCompletionWord(a.Comp.Tab.Buf, a.Comp.start) {
		a.Comp = nil
		return nil
	}
	a.Comp.filter()
	if len(a.Comp.Items) == 0 {
		a.Comp = nil
	}
	return nil
}

// EditorOpts are the options a text pane of t is drawn with; focused says
// whether its pane has the focus.
func (a *Core) EditorOpts(t *Tab, focused bool) EditorOpts {
	o := EditorOpts{
		Focused:      focused && !a.FindOpen && !a.CmdOpen,
		CursorColor:  CurTheme.Cursor,
		cursorAt:     t.Buf.Cur,
		Relative:     a.relativeLineNumbers(),
		IndentGuides: a.Cfg.Editor.IndentGuides,
		title:        a.TitleOf(t),
		diags:        a.Lsp.diagnostics(t.Buf.Path),
	}
	if s, e, ok := a.pointLit(t); ok {
		o.point = &[2]int{s, e}
	}
	o.marks = a.marksOn(t)
	if a.FindOpen {
		o.Query = a.FindInput.Value()
	}
	if a.CmdOpen && (a.cmdKind == "/" || a.cmdKind == "?") {
		o.Query = a.cmdInput.Value()
	}
	switch a.Mode {
	case ModeInsert:
		o.CursorColor = CurTheme.ModeInsert
	case ModeSelect:
		o.CursorColor = CurTheme.ModeSelect
	}
	// Helix draws the cursor on the last selected character
	o.cursorAt = a.cursorCell(t.Buf, t.Buf.Anchor, t.Buf.Cur)
	for _, r := range t.Buf.Extra() {
		var anchor *buffer.Pos
		if r.HasAnchor {
			anchor = &r.Anchor
		}
		c := a.cursorCell(t.Buf, anchor, r.Cur)
		sel := [2]buffer.Pos{c, c}
		if r.HasAnchor && r.Anchor != r.Cur {
			sel = [2]buffer.Pos{r.Start(), r.End()}
		}
		o.extras = append(o.extras, extraCursor{cursor: c, sel: sel})
	}
	return o
}

// FindLabel is the label of the find bar.
func FindLabel() msg.Msg { return msg.T("app.findlabel") }

// hoverScrollKey maps a key to a hover scroll amount (0 = not a scroll key).
func hoverScrollKey(key string) int {
	switch key {
	case "ctrl+d", "pgdown":
		return 5
	case "ctrl+u", "pgup":
		return -5
	}
	return 0
}

// overlayOpen reports whether a floating window (palette or project search)
// has the keyboard.
func (a *Core) overlayOpen() bool { return a.Pal.Open || a.Search.Open }

// InfoText shows a message that is already built (a Msg, or msg.S for text that
// is not translated) in the status line.
func (a *Core) InfoText(s msg.Msg) {
	a.Msg, a.MsgErr = s, false
}

// text is m in the UI's language. The core uses it only where it has to lay out
// or match words (see Port.Text).
func (a *Core) text(m msg.Msg) string { return a.port.Text(m) }

// errText is the text of err in the UI's language.
func (a *Core) errText(err error) string { return a.port.Text(msg.Of(err)) }

// MovePaths follows a rename of old to v on disk: the open text and image
// tabs on old, or on a file under old, move to the new path.
func (a *Core) MovePaths(old, v string) {
	for _, t := range a.Tabs {
		switch {
		case t.Kind == TabText && t.Buf.Path == old:
			t.Buf.SetPath(v)
			t.Hl = NewHighlighter(v)
		case t.Kind == TabText && strings.HasPrefix(t.Buf.Path, old+string(filepath.Separator)):
			t.Buf.SetPath(v + t.Buf.Path[len(old):])
		case t.Kind == TabImage && t.Img.Path == old:
			t.Img.Path = v
		}
	}
}

// warnConfig tells on the status line which keys of the configuration files
// were ignored because this version does not read them (they may be for a
// newer version). The editor runs as usual.
func (a *Core) warnConfig() {
	if ws := a.Cfg.Warnings; len(ws) > 0 {
		a.Msg, a.MsgErr = msg.T("config.warn.ignored", config.Summary(ws)), true
	}
}
