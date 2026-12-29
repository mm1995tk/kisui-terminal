package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// NewSingle creates the core in single-file mode: only file is edited, with no
// file tree, language server, terminal or diff mode, and the app
// ends when the file is closed. A file that does not exist opens as an empty
// buffer, which creates the file when saved. It is meant for $EDITOR.
func NewSingle(p Port, file string, b Build) (*State, error) {
	abs, _ := filepath.Abs(file)
	// Single-file mode does not ask (it is the $EDITOR of other programs): a
	// folder that is not trusted opens in restricted mode.
	a, err := build(NewShared(b), p, filepath.Dir(abs), true)
	if err != nil {
		return nil, err
	}
	if !a.OpenFile(abs) {
		m := msg.T(dict.Dict.CantOpenFile)
		if !a.status.Msg.IsZero() {
			m = a.status.Msg
		}
		return nil, msg.ErrOf(m)
	}
	a.finishStart()
	return a, nil
}

// SingleFile reports whether this is the single file editor.
func (a *State) SingleFile() bool { return a.single }

// singleBlocked reports whether key opens something single-file mode does not
// have: the terminal.
func singleBlocked(key string) bool { return key == "ctrl+`" }

// singleBlockedCommand reports whether the ":" command is unavailable in
// single-file mode.
func singleBlockedCommand(name string) bool {
	switch name {
	case "o", "open", "e", "edit", "n", "new", "vsplit", "vs", "split", "sp", "only", "on", "sh", "run", "!", "gitdiff", "gd", "review",
		"pr", "grep", "rg", "replace", "rep", "tree", "explorer", "lsp-restart":
		return true
	}
	return false
}
