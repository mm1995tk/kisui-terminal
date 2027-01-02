// Package tui implements the shijimi terminal IDE: it draws a core.State to a
// terminal and turns what bubbletea delivers into the State's Input and Events.
package tui

import (
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/caret"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/mouse"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/termpanel"
)

// App is the root Bubble Tea model: a core.State and what draws it to a
// terminal. It holds only what a terminal has (the size of the screen, which
// regions are shown, the pane sizes the user dragged to, the terminal under
// the editor); the State is drawn by it and calls it as its Port.
type App struct {
	core *core.State // the editor; App draws it and is its Port

	out         *caret.Writer     // the terminal, for what is not in a frame: images, and copies with OSC 52
	images      sentImages        // the images that the terminal holds (image_send.go)
	cellSize    func() (w, h int) // terminal cell size in pixels; nil keeps the size core assumes
	w, h        int
	term        *termpanel.Panel
	cardFrom    pointerCard  // the review card the pointer opened, and where
	toast       copiedToast  // the "Copied" notice (toast.go)
	areas       areaSizes    // which areas are shown and the sizes the user picked (resize.go)
	ptr         pointerState // what the pointer is doing (inputtea.go)
	askReleases bool         // key releases were asked for in the last View
	quitting    bool         // tea.Quit was returned (see exit)
	clipAsked   int          // the read of the clipboard the core asked for (ReadClipboard); 0 = none
	later       []tea.Cmd    // work the core asked for through the Port, started by the next effectCmd

}

// Options is what an App opens.
type Options struct {
	Dir     string // the project; not used when Single
	File    string // the file to open; "" for none
	Single  bool   // edit only File, as $EDITOR does (see New)
	Preview bool   // start with the Markdown preview of File; only when Single
	Build   core.Build
}

// New makes the App that opens o on the terminal out, and gives with it the editor
// that it shows, for what is told to the editor and not through the screen. A mistake in
// a configuration file is the error (a *core.ConfigError), and there is no app.
//
// With Single there is no file tree, language server, terminal or diff mode, and the app
// ends when the file is closed. A file that does not exist opens as an empty buffer, which
// creates the file when saved.
func New(o Options, out *caret.Writer) (*App, *core.State, error) {
	dir, _ := filepath.Abs(o.Dir)
	if o.Single {
		file, _ := filepath.Abs(o.File)
		dir = filepath.Dir(file)
	}
	app := App{
		term:     termpanel.New(dir),
		areas:    areaSizes{showSide: !o.Single, showTerm: false, sideW: 0, panelH: 0, previewPct: 0, diffLeftPct: 0, explorerPct: 0, resizeMode: false, resizing: core.ResizeNone},
		core:     nil,
		out:      out,
		images:   newSentImages(),
		cellSize: nil,
		w:        0,
		h:        0,
		cardFrom: pointerCard{card: nil, x: 0, y: 0},
		toast:    copiedToast{seq: 0, on: false},
		ptr: pointerState{
			capture:    0,
			clicks:     mouse.ClickCounter{},
			dragging:   false,
			dragButton: false,
			wheelAxis:  mouse.WheelLock{},
		},
		askReleases: false,
		quitting:    false,
		clipAsked:   0,
		later:       nil,
	}
	a := &app
	c, err := newCore(a, o)
	if err != nil {
		return nil, nil, err
	}
	a.core = c
	a.pushLayout()
	if o.Single && o.Preview {
		c.Preview().Show()
	}
	return a, c, nil
}

// newCore makes the editor of o, with a as its Port.
func newCore(a *App, o Options) (*core.State, error) {
	if o.Single {
		return core.NewSingle(a, o.File, o.Build)
	}
	return core.New(a, o.Dir, o.File, o.Build)
}

// Close stops language servers and removes what the program left in the
// terminal's way; call after the program exits.
func (a *App) Close() {
	a.core.Close()
}
