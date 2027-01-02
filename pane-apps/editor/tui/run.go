package tui

import (
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/launch"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/caret"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/kittyproto"
)

// Run shows the editor in the terminal of this process and returns when the
// editor ends. A mistake in a configuration file is the error (a
// *core.ConfigError), and nothing is shown.
func Run(o Options) error {
	// The terminal cursor follows the typing position so that an IME shows
	// the text being composed there, but stays hidden while shijimi runs.
	out := caret.NewWriter(os.Stdout)
	app, editor, err := New(o, out)
	if err != nil {
		return err
	}
	app.cellSize = func() (int, int) { return kittyproto.CellSize(os.Stdout) }
	core.UpdateCellSize(app.cellSize())
	p := tea.NewProgram(app, tea.WithOutput(out))
	closeListeners := func() {}
	// Single-file mode starts neither the IDE integration nor the control socket.
	if !o.Single {
		root, _ := filepath.Abs(o.Dir)
		others := launch.Listen(listened{editor}, root, func(m any) { p.Send(m) })
		closeListeners = others.Close
		if others.Socket != "" {
			// The terminals this shj starts belong to this shj, not to the GUI workspace it may run in.
			os.Unsetenv(core.EnvGUIWorkspace)
		}
	}
	// What this shj starts is in its terminal panel, not in the pane of kisui-terminal that the variable names.
	os.Unsetenv(core.EnvGUIPrimary)
	cleanup := sync.OnceFunc(func() {
		_ = out.ShowCursor()
		app.Close()
		closeListeners()
	})
	quitOnHangup(p, cleanup, 3*time.Second)
	_, err = p.Run()
	cleanup()
	return err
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
