package mux

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
)

// Tmux is the Backend for tmux. Every operation is a call of the
// tmux command, which talks to the server of the session that the editor runs
// in (through $TMUX). It needs tmux 3.1 or later: split-window -e is 3.0, and
// -l with a percentage is 3.1.

const (
	envTmux     = "TMUX"
	envTmuxPane = "TMUX_PANE"

	tmuxSize    = "30%"
	tmuxTimeout = 5 * time.Second
)

type Tmux struct {
	// EditorPane is the pane the editor runs in (TMUX_PANE), "" when unknown.
	EditorPane string
	// Call runs a tmux command and returns its output; tests replace it.
	Call func(args ...string) ([]byte, error)
}

func NewTmux() *Tmux {
	tmuxBackend2 := Tmux{EditorPane: os.Getenv(envTmuxPane), Call: nil}
	return &tmuxBackend2
}

func (*Tmux) Name() string { return "tmux" }

func tmuxExec(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), tmuxTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "tmux", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			err = errors.New(msg)
		}
		return out, err
	}
	return out, nil
}

func (t *Tmux) do(args ...string) ([]byte, error) {
	if t.Call != nil {
		return t.Call(args...)
	}
	return tmuxExec(args...)
}

// target is the -t argument for the editor's own pane.
func (t *Tmux) target() []string {
	if t.EditorPane == "" {
		return nil
	}
	return []string{"-t", t.EditorPane}
}

func (t *Tmux) Alive(id string) bool {
	out, err := t.do("list-panes", "-a", "-F", "#{pane_id} #{pane_dead}")
	if err != nil {
		return false
	}
	for l := range strings.SplitSeq(string(out), "\n") {
		if strings.TrimSpace(l) == id+" 0" {
			return true
		}
	}
	return false
}

func (t *Tmux) Split(cwd string, env []string) (string, error) {
	args := []string{"split-window", "-v", "-l", tmuxSize, "-c", cwd, "-P", "-F", "#{pane_id}"}
	for _, e := range env {
		args = append(args, "-e", e)
	}
	args = append(args, t.target()...)
	out, err := t.do(args...)
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(string(out))
	if id == "" {
		return "", errors.New(i18n.T("tmux.badreply"))
	}
	return id, nil
}

// zoomed reports whether the window of the editor's pane is zoomed.
func (t *Tmux) zoomed() (bool, error) {
	args := append([]string{"display-message", "-p"}, t.target()...)
	out, err := t.do(append(args, "#{window_zoomed_flag}")...)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "1", nil
}

// toggleZoom is resize-pane -Z on the editor's pane, which zooms it when it is
// not zoomed and restores the layout when it is. tmux has no "on" and "off".
func (t *Tmux) toggleZoom() error {
	_, err := t.do(append([]string{"resize-pane", "-Z"}, t.target()...)...)
	return err
}

func (t *Tmux) Show(id string) error {
	z, err := t.zoomed()
	if err != nil {
		return err
	}
	if z {
		if err := t.toggleZoom(); err != nil {
			return err
		}
	}
	_, err = t.do("select-pane", "-t", id)
	return err
}

func (t *Tmux) Hide() error {
	z, err := t.zoomed()
	if err != nil || z {
		return err
	}
	return t.toggleZoom()
}

// tmuxArg protects a trailing ";" of a text: tmux takes an argument that ends
// in ";" as the end of a command and drops the ";".
func tmuxArg(s string) string {
	if strings.HasSuffix(s, ";") {
		return s[:len(s)-1] + `\;`
	}
	return s
}

const tmuxBuffer = "shijimi"

func (t *Tmux) Send(id, text string, enter bool) error {
	if enter {
		if _, err := t.do("send-keys", "-t", id, "-l", "--", tmuxArg(text)); err != nil {
			return err
		}
		_, err := t.do("send-keys", "-t", id, "Enter")
		return err
	}
	// send-keys -l sends a newline as Enter. A paste (bracketed when the
	// program in the pane asks for it) keeps a multi-line text from running.
	if _, err := t.do("set-buffer", "-b", tmuxBuffer, "--", tmuxArg(text)); err != nil {
		return err
	}
	_, err := t.do("paste-buffer", "-d", "-p", "-b", tmuxBuffer, "-t", id)
	return err
}

func (t *Tmux) Close(id string) { _, _ = t.do("kill-pane", "-t", id) }
