// Package listeners starts what listens for others while an editor runs: the IDE
// integration and the control socket. The screen in a terminal (ui/tui) and the App
// in a pane of kisui-terminal (ui/gui/backend) share it. It is not in core, because
// it needs the version of the build and the text in the language of the UI, which
// core does not know.
package listeners

import (
	"errors"
	"os"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/buildinfo"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Editor is what the listeners need of the editor they are started for.
type Editor interface {
	SetIDE(*core.IDEServer)
	// Fail shows err on the status line.
	Fail(err error)
}

// Listeners is what listens for others while an editor runs: the IDE integration,
// which a Claude Code started from the editor finds by itself, and the control
// socket of the subcommands of shj.
type Listeners struct {
	// Socket is the path of the control socket, "" when there is none.
	Socket string
	ide    *core.IDEServer
	ctl    *core.CtlServer
}

// Start starts both for the editor of the folder root ("" when it is not
// known), whose loop send hands a message to, and tells the programs that this
// process starts (core.ReachEnv). Both are best-effort: the editor works
// without them. A socket directory that is not used (it is not this user's own
// private directory) is told on the status line, so the user knows why shj
// commands cannot find this editor. An editor of a single file has neither.
func Start(e Editor, root string, send func(any)) *Listeners {
	none := Listeners{Socket: "", ide: nil, ctl: nil}
	l := &none
	if root != "" {
		if srv, err := core.StartIDE(root, core.IDEHandler(send)); err == nil {
			l.ide = srv
			e.SetIDE(srv)
			core.SetIDEEnv(srv.Port())
		}
	}
	path, err := core.SocketPath(buildinfo.Suffix())
	if err != nil {
		if me, ok := errors.AsType[*core.MsgError](err); ok && strings.HasPrefix(me.Msg.Key, "socketdir.") {
			e.Fail(err)
		}
		return l
	}
	if srv, err := core.ListenCtl(path, core.ControlHandler(send, dict.Text), dict.Text); err == nil {
		l.Socket, l.ctl = path, srv
		os.Setenv(core.EnvSocket, path)
	}
	return l
}

// Close ends both.
func (l *Listeners) Close() {
	if l.ctl != nil {
		l.ctl.Close()
	}
	if l.ide != nil {
		l.ide.Close()
	}
}
