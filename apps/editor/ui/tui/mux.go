package tui

import (
	"fmt"
	"os"
	"slices"

	tuicfg "github.com/mm1995tk/kisui-terminal/apps/editor/internal/config/tui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mux"
)

// Inside a terminal multiplexer (herdr, tmux, zellij, cmux), the terminal
// commands (Ctrl+`, :sh, :run, :!, Space t, Space a) use a pane of the
// multiplexer instead of the built-in terminal panel, so that the multiplexer
// detects, notifies about and restores the agents run there. The pane is
// created below the editor's own pane, hidden by zooming the editor's pane, and
// closed when the editor quits. The built-in panel stays in use when
// [experimental] multiplexer is off, [terminal] multiplexer is "none", or the
// editor does not run in a multiplexer that is supported.

// muxPane is the pane of the multiplexer that stands in for the terminal panel.
type muxPane struct {
	b        mux.Backend // nil until resolved, and when the built-in terminal is used
	resolved bool
	cfg      *core.Config // the configuration it was resolved for; a reload makes a new one
	id       string       // "" until a pane has been created
	visible  bool

	// Tests replace these.
	newBackend func(kind string) mux.Backend
	parents    func(pid int) (ppid int, comm string, ok bool)
}

// makeBackend returns the backend of a multiplexer that is supported, or nil.
func (m *muxPane) makeBackend(kind string) mux.Backend {
	if m.newBackend != nil {
		return m.newBackend(kind)
	}
	switch kind {
	case "herdr":
		herdr := mux.Herdr{Call: nil}
		return &herdr
	case "tmux":
		return mux.NewTmux()
	case "zellij":
		return mux.NewZellij()
	case "cmux":
		return mux.NewCmux()
	}
	return nil
}

// The keys of what resolveMux says on the status line when a named multiplexer
// cannot be used and the built-in terminal stays.
const (
	keyMuxUnavailable = "mux.unavailable"
	keyMuxUnsupported = "mux.unsupported"
)

// resolveMux decides which multiplexer the terminal commands use from the
// current configuration. It runs on first use and again after
// :config-reload. A pane of a multiplexer that is no longer used is
// closed.
func (a *App) resolveMux() {
	m := &a.mux
	m.resolved, m.cfg = true, a.core.Cfg
	old := m.b
	m.b = nil
	want := tuicfg.Of(a.core.Cfg).Terminal.Multiplexer
	explicit := want != "auto" && want != "" && want != "none"
	kind := want
	var around []string
	if want != "none" {
		around = mux.Around(os.Getpid(), m.parents)
	}
	if !explicit && len(around) > 0 {
		kind = around[0]
	}
	if explicit || len(around) > 0 {
		switch b := m.makeBackend(kind); {
		case b == nil:
			if explicit {
				a.core.Status.Info(keyMuxUnsupported, want)
			}
		case !slices.Contains(around, kind) || !mux.Usable(kind):
			if explicit {
				a.core.Status.Info(keyMuxUnavailable, want)
			}
		default:
			m.b = b
		}
	}
	if old != nil && m.id != "" && (m.b == nil || m.b.Name() != old.Name()) {
		if old.Alive(m.id) {
			old.Close(m.id)
		}
		m.id, m.visible = "", false
	}
}

// muxOn reports whether the terminal commands should use a multiplexer pane.
// It looks for the multiplexer again when the configuration was replaced
// (:config-reload), which closes the pane of one that is no longer used; the layout (pushLayout) asks it after every
// message.
func (a *App) muxOn() bool {
	if a.core.SingleFile() {
		return false
	}
	if !tuicfg.Of(a.core.Cfg).Experimental.Multiplexer {
		return false
	}
	if !a.mux.resolved || a.mux.cfg != a.core.Cfg {
		a.resolveMux()
	}
	return a.mux.b != nil
}

// muxError names the multiplexer in an error of one of its commands.
func (a *App) muxError(err error) error {
	if err != nil {
		return fmt.Errorf(i18n.T("mux.failed"), a.mux.b.Name(), err)
	}
	return nil
}

// muxCreate splits a new pane off the editor's pane and focuses it.
func (a *App) muxCreate() error {
	m := &a.mux
	id, err := m.b.Split(a.core.Root, core.ReachEnv())
	if err != nil {
		return err
	}
	m.id, m.visible = id, true
	return nil
}

// muxOpen shows the pane and moves focus to it, creating it the first time
// and again after it has ended.
func (a *App) muxOpen() error {
	m := &a.mux
	if m.id == "" || !m.b.Alive(m.id) {
		m.id, m.visible = "", false
		return a.muxCreate()
	}
	if err := m.b.Show(m.id); err != nil {
		return err
	}
	m.visible = true
	return nil
}

// muxHide hides the multiplexer pane.
func (a *App) muxHide() error {
	if err := a.mux.b.Hide(); err != nil {
		return err
	}
	a.mux.visible = false
	return nil
}

// muxToggle is the toggle of Ctrl+`, Space t and :sh.
func (a *App) muxToggle() {
	var err error
	if a.mux.visible && a.mux.id != "" && a.mux.b.Alive(a.mux.id) {
		err = a.muxHide()
	} else {
		err = a.muxOpen()
	}
	a.muxResult(err)
}

// muxSend opens the pane and sends text to it.
func (a *App) muxSend(text string, enter bool) {
	if err := a.muxOpen(); err != nil {
		a.muxResult(err)
		return
	}
	a.muxResult(a.mux.b.Send(a.mux.id, text, enter))
}

// muxClose closes the pane that this editor created, if it is still there.
func (a *App) muxClose() {
	m := &a.mux
	if m.b != nil && m.id != "" && m.b.Alive(m.id) {
		m.b.Close(m.id)
	}
	m.id, m.visible = "", false
}

// muxResult reports err from a multiplexer call on the status line.
func (a *App) muxResult(err error) {
	if err != nil {
		a.core.Status.Fail(a.muxError(err))
	}
}
