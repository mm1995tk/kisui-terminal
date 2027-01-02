package backend

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// workspaceLink is the name under which the subcommands of shj in the terminals
// of a workspace of kisui-terminal look for its editor (core.GUILinkPath). There
// is one for a workspace, whatever editors it has: each takes it when it starts
// and when its pane gets the keys, and the editors that are left take it when the
// one that had it has ended (keep).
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

// linkCheck is how often keep looks at the link.
const linkCheck = time.Second

// keep takes the link whenever it leads to no editor, until stop is called.
func (l workspaceLink) keep() (stop func()) {
	if l.path == "" {
		return func() {}
	}
	done, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		tick := time.NewTicker(linkCheck)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				l.restore()
			}
		}
	}()
	return func() {
		close(done)
		<-ended
	}
}

// restore points the link to this editor when it is missing or its editor has
// ended.
func (l workspaceLink) restore() {
	if to, err := os.Readlink(l.path); err == nil {
		if to == l.socket || !noListener(to) {
			return
		}
		_ = os.Remove(l.path)
	}
	// Symlink fails when another editor has put its link there in between.
	if os.MkdirAll(filepath.Dir(l.path), 0o700) == nil {
		_ = os.Symlink(l.socket, l.path)
	}
}

// noListener says whether socket is what an ended editor left. When that cannot
// be known, it is not.
func noListener(socket string) bool {
	c, err := net.DialTimeout("unix", socket, 100*time.Millisecond)
	if err == nil {
		c.Close()
	}
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED)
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
