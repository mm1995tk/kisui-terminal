package tui

import (
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/listeners"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/caret"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/kittyproto"
)

// Options is what Run opens.
type Options struct {
	Dir     string // the project; not used when Single
	File    string // the file to open; "" for none
	Single  bool   // edit only File (see NewSingle)
	Preview bool   // start with the Markdown preview of File; only when Single
	Build   core.Build
}

// Run shows the editor in the terminal of this process and returns when the
// editor ends. A mistake in a configuration file is the error (a
// *core.ConfigError), and nothing is shown.
func Run(o Options) error {
	app, err := open(o)
	if err != nil {
		return err
	}
	// The terminal cursor follows the typing position so that an IME shows
	// the text being composed there, but stays hidden while shijimi runs.
	caretOut := caret.NewWriter(os.Stdout)
	app.caret = caretOut
	app.cellSize = func() (int, int) { return kittyproto.CellSize(os.Stdout) }
	core.UpdateCellSize(app.cellSize())
	p := tea.NewProgram(app, tea.WithOutput(caretOut))
	closeListeners := func() {}
	// Single-file mode starts neither the IDE integration nor the control socket.
	if !o.Single {
		root, _ := filepath.Abs(o.Dir)
		others := listeners.Start(app, root, func(m any) { p.Send(m) })
		closeListeners = others.Close
		if others.Socket != "" {
			// The terminals this shj starts belong to this shj, not to the GUI workspace it may run in.
			os.Unsetenv(core.EnvGUIWorkspace)
		}
	}
	// What this shj starts is in its terminal panel, not in the pane of kisui-terminal that the variable names.
	os.Unsetenv(core.EnvGUIPrimary)
	cleanup := sync.OnceFunc(func() {
		_ = caretOut.ShowCursor()
		app.Close()
		closeListeners()
	})
	quitOnHangup(p, cleanup, 3*time.Second)
	_, err = p.Run()
	cleanup()
	return err
}

// open makes the App of o.
func open(o Options) (*App, error) {
	if !o.Single {
		return New(o.Dir, o.File, o.Build)
	}
	app, err := NewSingle(o.File, o.Build)
	if err == nil && o.Preview {
		app.core.Preview().Show()
	}
	return app, err
}

// quitOnHangup quits p when the process gets SIGHUP (a closed terminal or pane).
// bubbletea quits on SIGINT and SIGTERM by itself, but not on SIGHUP, and Go
// ends a process that gets it without running the clean-up: the lock file of
// the IDE integration would stay. Quitting lets the clean-up after p.Run run.
// If p.Run does not return within grace, p is killed (which restores the
// terminal and stops its event loop), and cleanup runs and the process ends
// with 0, as it does when p.Run returns in time.
func quitOnHangup(p *tea.Program, cleanup func(), grace time.Duration) {
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		<-hup
		// Send blocks while the event loop is stuck, so it must not hold up the timeout.
		go p.Quit()
		time.Sleep(grace)
		p.Kill()
		cleanup()
		os.Exit(0)
	}()
}
