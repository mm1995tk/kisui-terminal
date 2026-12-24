package mux

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
)

// Herdr is the Backend for the herdr terminal multiplexer. Every
// operation is a call of its CLI.

const (
	envHerdr    = "HERDR_ENV"
	envHerdrBin = "HERDR_BIN_PATH"

	herdrRatio   = "0.3"
	herdrTimeout = 5 * time.Second
)

type Herdr struct {
	// Call runs a herdr command and returns its output; tests replace it.
	Call func(args ...string) ([]byte, error)
}

func (*Herdr) Name() string { return "herdr" }

func herdrBin() string {
	if b := os.Getenv(envHerdrBin); b != "" {
		return b
	}
	return "herdr"
}

func herdrExec(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), herdrTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, herdrBin(), args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			var e struct {
				Error struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			if json.Unmarshal([]byte(msg), &e) == nil && e.Error.Message != "" {
				msg = e.Error.Message
			}
			err = errors.New(msg)
		}
		return out, err
	}
	return out, nil
}

func (h *Herdr) do(args ...string) ([]byte, error) {
	if h.Call != nil {
		return h.Call(args...)
	}
	return herdrExec(args...)
}

func (h *Herdr) Alive(id string) bool {
	_, err := h.do("pane", "get", id)
	return err == nil
}

func (h *Herdr) Split(cwd string, env []string) (string, error) {
	args := []string{"pane", "split", "--current", "--direction", "down", "--ratio", herdrRatio, "--cwd", cwd, "--focus"}
	for _, e := range env {
		args = append(args, "--env", e)
	}
	out, err := h.do(args...)
	if err != nil {
		return "", err
	}
	var r struct {
		Result struct {
			Pane struct {
				ID string `json:"pane_id"`
			} `json:"pane"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &r); err != nil || r.Result.Pane.ID == "" {
		return "", errors.New(i18n.T("herdr.badreply"))
	}
	return r.Result.Pane.ID, nil
}

func (h *Herdr) Show(string) error {
	if _, err := h.do("pane", "zoom", "--current", "--off"); err != nil {
		return err
	}
	_, err := h.do("pane", "focus", "--current", "--direction", "down")
	return err
}

func (h *Herdr) Hide() error {
	_, err := h.do("pane", "zoom", "--current", "--on")
	return err
}

func (h *Herdr) Send(id, text string, enter bool) error {
	verb := "send-text"
	if enter {
		verb = "run"
	}
	_, err := h.do("pane", verb, id, text)
	return err
}

func (h *Herdr) Close(id string) { _, _ = h.do("pane", "close", id) }
