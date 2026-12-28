// Package reach opens what others reach a running editor through. The command
// (package cli) and the App in a pane of kisui-terminal (package backend) share it.
package reach

import (
	"errors"
	"os"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/buildinfo"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/i18n"
)

// Reachable is what of a running editor is told how others reach it.
type Reachable interface {
	SetIDE(*core.IDEServer)
	// Fail shows err on the status line.
	Fail(err error)
}

// Reach is what others reach a running editor through: the IDE integration,
// which a Claude Code started from the editor finds by itself, and the control
// socket of the subcommands of shj.
type Reach struct {
	// Socket is the path of the control socket, "" when there is none.
	Socket string
	ide    *core.IDEServer
	ctl    *core.CtlServer
}

// Listen starts both for the editor of the folder root ("" when it is not
// known), whose loop send hands a message to, and tells the programs that this
// process starts (core.ReachEnv). Both are best-effort: the editor works
// without them. A socket directory that is not used (it is not this user's own
// private directory) is told on the status line, so the user knows why shj
// commands cannot find this editor. An editor of a single file has neither.
func Listen(e Reachable, root string, send func(any)) *Reach {
	reach := Reach{Socket: "", ide: nil, ctl: nil}
	r := &reach
	if root != "" {
		if srv, err := core.StartIDE(root, core.IDEHandler(send)); err == nil {
			r.ide = srv
			e.SetIDE(srv)
			core.SetIDEEnv(srv.Port())
		}
	}
	path, err := core.SocketPath(buildinfo.Suffix())
	if err != nil {
		if me, ok := errors.AsType[*core.MsgError](err); ok && strings.HasPrefix(me.Msg.Key, "socketdir.") {
			e.Fail(err)
		}
		return r
	}
	if srv, err := core.ListenCtl(path, core.ControlHandler(send, i18n.Text), i18n.Text); err == nil {
		r.Socket, r.ctl = path, srv
		os.Setenv(core.EnvSocket, path)
	}
	return r
}

// Close ends both.
func (r *Reach) Close() {
	if r.ctl != nil {
		r.ctl.Close()
	}
	if r.ide != nil {
		r.ide.Close()
	}
}
