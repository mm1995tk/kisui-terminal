package tui

import (
	"fmt"
	"os"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
	tuicfg "github.com/mm1995tk/shijimi-editor/ui/tui/config"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/mux"
)

// Inside a terminal multiplexer (herdr, tmux, zellij, cmux) or as the shj of the
// primary terminal of the GUI, the terminal commands (Ctrl+`, :sh,
// :run, :!, Space t, Space a) use a pane of the multiplexer instead of the
// built-in terminal panel, so that the multiplexer detects, notifies about and
// restores the agents run there. The pane is created below the editor's own
// pane, hidden by zooming the editor's pane, and closed when the editor quits.
// The built-in panel stays in use when [experimental] multiplexer is off,
// [terminal] multiplexer is "none", or the editor does not run in a
// multiplexer that is supported. In the GUI the "multiplexer" is the GUI itself:
// the pane is another terminal of the workspace that kisui serve starts, and
// hiding it means the GUI hides every pane but the primary (internal/mux/gui.go). Only the
// shj that kisui serve accepted as the primary has it (SetGUIPane); there every
// value but "none" takes it ("auto" before looking at the parent processes),
// because that shj runs in the GUI whatever started kisui serve. When the
// primary keeps the built-in terminal ("none", or [experimental] multiplexer
// off), the status line says why.

// muxPane is the pane of the multiplexer that stands in for the terminal panel.
type muxPane struct {
	b        mux.Backend // nil until resolved, and when the built-in terminal is used
	resolved bool
	cfg      *config.Config // the configuration it was resolved for; a reload makes a new one
	id       string         // "" until a pane has been created
	visible  bool
	offTold  bool // the status line already said that [experimental] multiplexer is off

	// Tests replace these.
	newBackend func(kind string) mux.Backend
	parents    func(pid int) (ppid int, comm string, ok bool)

	// gui is the GUI backend; nil unless this shj is the primary of a GUI workspace (SetGUIPane).
	gui *mux.GUI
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
	case "gui":
		if m.gui != nil {
			return m.gui
		}
	}
	return nil
}

// The keys of what resolveMux says on the status line when a named multiplexer
// cannot be used and the built-in terminal stays (cleared by SetGUIPane).
const (
	keyMuxUnavailable = "mux.unavailable"
	keyMuxUnsupported = "mux.unsupported"
)

// isMuxFallback reports whether key is one resolveMux says when it keeps the
// built-in terminal for a named multiplexer.
func isMuxFallback(key string) bool {
	return key == keyMuxUnavailable || key == keyMuxUnsupported
}

// resolveMux decides which multiplexer the terminal commands use from the
// current configuration. It runs on first use and again after
// :config-reload, and after SetGUIPane (the first use, in New, comes before
// the primary is announced). A pane of a multiplexer that is no longer used is
// closed.
func (a *App) resolveMux() {
	m := &a.mux
	m.resolved, m.cfg = true, a.core.Settings()
	old := m.b
	m.b = nil
	want := tuicfg.Of(a.core.Settings()).Terminal.Multiplexer
	if m.gui != nil && want == "none" {
		a.core.Status.Info("mux.guioff.none")
	}
	if m.gui != nil && want != "none" {
		// In the primary of a GUI workspace the GUI is the multiplexer whatever
		// else is named: tmux, herdr and the like are outside the GUI.
		want = "gui"
	}
	explicit := want != "auto" && want != "" && want != "none"
	kind := want
	if want == "auto" || want == "" {
		kind = "gui"
		if m.gui == nil {
			kind = mux.Detect(os.Getpid(), m.parents)
		}
	}
	if kind != "" && kind != "none" {
		switch b := m.makeBackend(kind); {
		case b == nil && kind == "gui":
			if explicit {
				a.core.Status.Info(keyMuxUnavailable, i18n.T("mux.guiname"))
			}
		case b == nil:
			if explicit {
				a.core.Status.Info(keyMuxUnsupported, want)
			}
		case !mux.Usable(kind):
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
// (:config-reload) or the GUI became one (SetGUIPane), which closes the pane
// of one that is no longer used; the layout (pushLayout) asks it after every
// message.
func (a *App) muxOn() bool {
	if a.core.SingleFile() {
		return false
	}
	if !tuicfg.Of(a.core.Settings()).Experimental.Multiplexer {
		if a.mux.gui != nil && !a.mux.offTold {
			a.mux.offTold = true // once, not after every message
			a.core.Status.Info("mux.guioff.experimental")
		}
		return false
	}
	a.mux.offTold = false
	if !a.mux.resolved || a.mux.cfg != a.core.Settings() {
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

// muxPaneEnv is the environment the pane's shell starts with: the IDE
// integration and the control socket of this editor (as set up in cli.Main).
func (a *App) muxPaneEnv() []string {
	var env []string
	for _, k := range append([]string{ctl.EnvSocket}, core.IDEEnvKeys()...) {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

// muxCreate splits a new pane off the editor's pane and focuses it.
func (a *App) muxCreate() error {
	m := &a.mux
	id, err := m.b.Split(a.core.RootDir(), a.muxPaneEnv())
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

// SetGUIPane makes the GUI a multiplexer that the terminal commands can use.
// do sends a ctl.PaneRequest to "kisui serve" (ctlclient.Pane.Do). It is called
// only for the shj that is the primary of a GUI workspace; any other shj has
// no GUI backend and keeps the built-in terminal. New has already looked for a
// multiplexer by then (pushLayout), so the next muxOn looks again, and what
// that first look said on the status line (the built-in terminal, because the
// named multiplexer is not around) no longer holds.
func (a *App) SetGUIPane(do func(ctl.PaneRequest) (ctl.PaneReply, error)) {
	gui := mux.GUI{Do: do}
	a.mux.gui = &gui
	a.mux.resolved = false
	if isMuxFallback(a.core.Status.Msg.Key) {
		a.core.Status.Msg = msg.Msg{Key: "", Args: nil}
	}
}

// OpenMedia is core.PaneOpener's: the shj of the primary terminal of a GUI
// workspace asks the GUI to show a video, an image or a PDF in a pane beside
// the terminals (a terminal cannot play a video or show a PDF, and the GUI
// shows an image better). Any other shj has no GUI to ask (ok is false) and
// opens the file as it did before.
func (a *App) OpenMedia(kind, path string) (bool, error) {
	if a.mux.gui == nil {
		return false, nil
	}
	return true, a.mux.gui.OpenMedia(kind, path)
}
