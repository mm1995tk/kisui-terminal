package mux

import (
	"errors"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// GUI is the Backend for the GUI. It is for the shj that runs in the
// primary terminal of a GUI workspace and that "kisui serve" accepted as the
// primary: the panes are terminals of the same workspace, which "kisui serve"
// starts and the GUI lays out beside the primary (docs/design/gui-protocol.md,
// "Panes of the primary shj"). Every operation is one core.PaneRequest.
type GUI struct {
	// Do sends a request to "kisui serve"; tests replace it.
	Do func(core.PaneRequest) (core.PaneReply, error)
}

func (*GUI) Name() string { return "gui" }

func (g *GUI) Split(cwd string, env []string) (string, error) {
	r, err := g.Do(core.PaneRequest{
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

func (g *GUI) Alive(id string) bool {
	r, err := g.Do(core.PaneRequest{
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

func (g *GUI) Show(id string) error {
	_, err := g.Do(core.PaneRequest{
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

func (g *GUI) Hide() error {
	_, err := g.Do(core.PaneRequest{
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

func (g *GUI) Send(id, text string, enter bool) error {
	_, err := g.Do(core.PaneRequest{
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

func (g *GUI) Close(id string) {
	_, _ = g.Do(core.PaneRequest{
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

func (g *GUI) OpenMedia(kind, path string) error {
	_, err := g.Do(core.PaneRequest{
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

func (g *GUI) OpenBrowser(url string) error {
	_, err := g.Do(core.PaneRequest{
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
