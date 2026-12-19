// Package tui implements the shijimi terminal IDE: it draws a core.Core to a
// terminal and turns what bubbletea delivers into the Core's Input and Events.
package tui

import (
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/ui/tui/caret"
)

// App is the root Bubble Tea model: a core.Core and what draws it to a
// terminal. It holds only what a terminal has (the size of the screen, which
// regions are shown, the pane sizes the user dragged to, the terminal under
// the editor); the Core is drawn by it and calls it as its Port.
type App struct {
	core *core.Core // the editor; App draws it and is its Port

	caret       *caret.Writer     // the terminal output; nil in tests
	cellSize    func() (w, h int) // terminal cell size in pixels; nil in tests
	w, h        int
	term        *terminal
	hsel        hoverSel // the mouse selection in the hover popup
	hview       hoverViewCache
	toast       copiedToast // the "Copied" notice (toast.go)
	mux         muxPane     // the multiplexer pane that replaces term inside a multiplexer
	showSide    bool
	showTerm    bool
	sideWPref   int
	panelHPref  int
	previewPct  int
	diffLeftPct int // base pane share of a split diff; 0 = half
	explorerPct int // file tree share of the diff mode sidebar; 0 = 7/10
	resizeMode  bool
	resizing    input.ResizeTarget // border being dragged with the mouse
	capture     input.Region       // the region a held pointer button is captured by (see locate)
	lastClick   click              // the previous left press (see clicks in inputtea.go)
	dragButton  bool               // the terminal has said which button a drag holds (see locate)
	wheelAxis   wheelLock          // the axis the current wheel gesture is locked to (see wheellock.go)
	askReleases bool               // key releases were asked for in the last View
	quitting    bool               // tea.Quit was returned (see exit)
	later       []tea.Cmd          // work the core asked for through the Port, started by the next effectCmd

	fileReport   func(ctl.PrimaryFile) // SetFileReporter
	reportedFile ctl.PrimaryFile       // what fileReport was last called with
	reported     bool                  // fileReport has been called
}

// New creates the app rooted at dir, optionally opening file. A mistake in a
// configuration file is the error (a *config.Error), and there is no app.
func New(dir, file string, b core.Build) (*App, error) {
	abs, _ := filepath.Abs(dir)
	return start(abs, true, func(a *App) (*core.Core, error) { return core.New(a, dir, file, b) })
}

// NewSingle creates the app in single-file mode: only file is edited, with no
// file tree, language server, terminal or diff mode, and the app
// ends when the file is closed. A file that does not exist opens as an empty
// buffer, which creates the file when saved. It is meant for $EDITOR.
func NewSingle(file string, b core.Build) (*App, error) {
	abs, _ := filepath.Abs(file)
	return start(filepath.Dir(abs), false, func(a *App) (*core.Core, error) { return core.NewSingle(a, file, b) })
}

// start is what New and NewSingle share: the App whose terminal starts in dir,
// around the core newCore makes with the App as its Port.
func start(dir string, showSide bool, newCore func(*App) (*core.Core, error)) (*App, error) {
	a := &App{term: newTerminal(dir), showSide: showSide}
	c, err := newCore(a)
	if err != nil {
		return nil, err
	}
	a.core = c
	a.pushLayout()
	return a, nil
}

// Close stops language servers and removes what the program left in the
// terminal's way; call after the program exits.
func (a *App) Close() {
	a.core.Close()
	a.muxClose()
}
