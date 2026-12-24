package app

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
)

// workspaceLink is the name under which the subcommands of shj in the terminals
// of a workspace of kisui-terminal look for its editor (core.GUILinkPath). There
// is one for a workspace, whatever editors it has: each takes it when it starts
// and when its pane gets the keys.
type workspaceLink struct {
	path   string // "" when the editor is in no workspace, or has no socket
	socket string // of this editor
}

// linkIn is the link of the workspace for the editor with the control socket
// socket. It is best-effort, as the socket is.
func linkIn(workspace, socket string) workspaceLink {
	if workspace == "" || socket == "" {
		return workspaceLink{path: "", socket: ""}
	}
	return workspaceLink{path: core.GUILinkPath(filepath.Dir(socket), workspace), socket: socket}
}

// take points the link to this editor.
func (l workspaceLink) take() {
	if l.path == "" || l.mine() || os.MkdirAll(filepath.Dir(l.path), 0o700) != nil {
		return
	}
	// Renamed into place, so that the link is never missing.
	tmp := fmt.Sprintf("%s.%d", l.path, os.Getpid())
	_ = os.Remove(tmp)
	if os.Symlink(l.socket, tmp) == nil && os.Rename(tmp, l.path) != nil {
		_ = os.Remove(tmp)
	}
}

// drop removes the link, unless another editor has taken it.
func (l workspaceLink) drop() {
	if l.path != "" && l.mine() {
		_ = os.Remove(l.path)
		_ = os.Remove(filepath.Dir(l.path)) // only goes when it is empty
	}
}

func (l workspaceLink) mine() bool {
	to, err := os.Readlink(l.path)
	return err == nil && to == l.socket
}
