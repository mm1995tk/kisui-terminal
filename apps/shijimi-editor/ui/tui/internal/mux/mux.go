// Package mux drives the terminal multiplexers (herdr, tmux, zellij, cmux, and
// the GUI of kisui-terminal) that the terminal commands of the editor can use
// instead of the built-in terminal panel.
package mux

import "os"

// Backend is what a multiplexer has to do for the terminal commands.
// Adding a multiplexer means implementing it and adding it to makeBackend
// (ui/tui/mux.go) and muxProcessNames.
type Backend interface {
	Name() string
	// Split creates a pane below the editor's pane in cwd with env added to
	// its environment, focuses it and returns its id.
	Split(cwd string, env []string) (id string, err error)
	Alive(id string) bool
	// Show shows the pane again and moves focus to it.
	Show(id string) error
	// Hide hides the pane (by zooming the editor's pane).
	Hide() error
	// Send writes text to the pane: a command line that is run (Enter
	// included), or pasted text that is left for the person to confirm.
	Send(id, text string, enter bool) error
	Close(id string)
}

// Usable reports whether the editor can use the supported multiplexer kind
// in this environment.
func Usable(kind string) bool {
	switch kind {
	case "herdr":
		return os.Getenv(envHerdr) == "1"
	case "tmux":
		return os.Getenv(envTmux) != ""
	case "zellij":
		return os.Getenv(envZellij) != ""
	case "cmux":
		return CmuxGOOS == cmuxOS && os.Getenv(EnvCmuxWorkspace) != "" && os.Getenv(EnvCmuxSurface) != ""
	case "gui":
		return true // makeBackend has it only for the primary shj
	}
	return true
}
