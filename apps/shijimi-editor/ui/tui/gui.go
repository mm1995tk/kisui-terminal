package tui

import (
	"errors"

	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// guiBackend is the muxBackend for the GUI. It is for the shj that runs in the
// primary terminal of a GUI workspace and that "kisui serve" accepted as the
// primary: the panes are terminals of the same workspace, which "kisui serve"
// starts and the GUI lays out beside the primary (docs/design/gui-protocol.md,
// "Panes of the primary shj"). Every operation is one ctl.PaneRequest.
type guiBackend struct {
	// do sends a request to "kisui serve"; tests replace it.
	do func(ctl.PaneRequest) (ctl.PaneReply, error)
}

func (*guiBackend) name() string { return "gui" }

// SetGUIPane makes the GUI a multiplexer that the terminal commands can use.
// do sends a ctl.PaneRequest to "kisui serve" (ctlclient.Pane.Do). It is called
// only for the shj that is the primary of a GUI workspace; any other shj has
// no GUI backend and keeps the built-in terminal. New has already looked for a
// multiplexer by then (pushLayout), so the next muxOn looks again, and what
// that first look said on the status line (the built-in terminal, because the
// named multiplexer is not around) no longer holds.
func (a *App) SetGUIPane(do func(ctl.PaneRequest) (ctl.PaneReply, error)) {
	guiBackend2 := guiBackend{do: do}
	a.mux.gui = &guiBackend2
	a.mux.resolved = false
	if isMuxFallback(a.core.Status.Msg.Key) {
		a.core.Status.Msg = msg.Msg{Key: "", Args: nil}
	}
}

func (g *guiBackend) split(cwd string, env []string) (string, error) {
	r, err := g.do(ctl.PaneRequest{
		Op:     "split",
		Cwd:    cwd,
		Env:    env,
		TermID: "",
		PID:    0,
		ID:     "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Text:   "",
		Enter:  false,
		N:      0,
	})
	if err != nil {
		return "", err
	}
	if r.ID == "" {
		return "", errors.New("no pane id")
	}
	return r.ID, nil
}

func (g *guiBackend) alive(id string) bool {
	r, err := g.do(ctl.PaneRequest{
		Op:     "alive",
		ID:     id,
		TermID: "",
		PID:    0,
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	return err == nil && r.Alive
}

func (g *guiBackend) show(id string) error {
	_, err := g.do(ctl.PaneRequest{
		Op:     "show",
		ID:     id,
		TermID: "",
		PID:    0,
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	return err
}

func (g *guiBackend) hide() error {
	_, err := g.do(ctl.PaneRequest{
		Op:     "hide",
		TermID: "",
		PID:    0,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	return err
}

func (g *guiBackend) send(id, text string, enter bool) error {
	_, err := g.do(ctl.PaneRequest{
		Op:     "send",
		ID:     id,
		Text:   text,
		Enter:  enter,
		TermID: "",
		PID:    0,
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		N:      0,
	})
	return err
}

func (g *guiBackend) close(id string) {
	_, _ = g.do(ctl.PaneRequest{
		Op:     "close",
		ID:     id,
		TermID: "",
		PID:    0,
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
}

func (g *guiBackend) openMedia(kind, path string) error {
	_, err := g.do(ctl.PaneRequest{
		Op:     "open",
		Kind:   kind,
		Path:   path,
		TermID: "",
		PID:    0,
		ID:     "",
		Cwd:    "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	return err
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
	return true, a.mux.gui.openMedia(kind, path)
}

func (g *guiBackend) openBrowser(url string) error {
	_, err := g.do(ctl.PaneRequest{
		Op:     "open",
		Kind:   "browser",
		URL:    url,
		TermID: "",
		PID:    0,
		ID:     "",
		Cwd:    "",
		Path:   "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	return err
}
