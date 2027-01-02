// Package ctlclient is the side of the control socket that runs in the shj
// subcommands ("shj diff", "shj exec", ...): it finds the editor's socket
// and sends one request. cmd/shj reads the arguments and prints the reply.
package ctlclient

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// Target is the editor to talk to: the one of the workspace of kisui-terminal named
// Workspace ("" outside of it) while there is one, and Otherwise when there is none.
type Target struct {
	Workspace string
	Otherwise Place
}

// Place is where an editor is looked for: a Socket, a Herdr or Only.
//
//sumtype:decl
type Place interface{ place() }

// Socket is the editor with the control socket at Path.
type Socket struct{ Path string }

// Herdr is the editor in the pane Pane of the herdr workspace Workspace, or the only
// one of that workspace when the pane has none or is not known ("").
type Herdr struct{ Workspace, Pane string }

// Only is the only editor of this user.
type Only struct{}

func (Socket) place() {}
func (Herdr) place()  {}
func (Only) place()   {}

// FindSocket returns the socket of t. Sockets that do not accept a connection (left
// behind by an editor that was killed) are skipped. More than one candidate is an
// error, because shj cannot tell which editor is meant.
func FindSocket(t Target) (string, error) {
	if p := workspaceSocket(t.Workspace); p != "" {
		return p, nil
	}
	if s, ok := t.Otherwise.(Socket); ok {
		return s.Path, nil
	}
	dir, err := core.SocketDir(buildinfo.Suffix(), false)
	if err != nil {
		return "", core.MsgErr1(dict.Dict.ControlNoSocket, core.EnvSocket)
	}
	// A directory that another user could have made or written to may hold
	// sockets that are not this user's editors: do not connect to them.
	if err := core.CheckSocketDir(dir); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", core.MsgErr1(dict.Dict.ControlNoSocket, core.EnvSocket)
		}
		return "", err
	}
	live := candidates(dir, t.Otherwise)
	switch len(live) {
	case 0:
		return "", core.MsgErr1(dict.Dict.ControlNoSocket, core.EnvSocket)
	case 1:
		return live[0], nil
	}
	return "", core.MsgErr2(dict.Dict.ControlAmbiguous, core.EnvSocket, len(live))
}

// candidates are the sockets in dir of the editors at p that run.
func candidates(dir string, p Place) []string {
	switch p := p.(type) {
	case Herdr:
		ws := core.HerdrDir(dir, p.Workspace)
		if p.Pane != "" {
			if own := filepath.Join(ws, core.SafeSocketName(p.Pane)+".sock"); alive(own) {
				return []string{own}
			}
		}
		return liveSockets(ws)
	case Only:
		return liveSockets(dir)
	case Socket: // is not looked for
		return []string{p.Path}
	}
	return nil
}

// workspaceSocket returns the link to the editor of the workspace ws of
// kisui-terminal, or "" when ws is "" or no editor is linked (the link is missing or
// dangling).
func workspaceSocket(ws string) string {
	if ws == "" {
		return ""
	}
	dir, err := core.SocketDir(buildinfo.Suffix(), false)
	if err != nil || core.CheckSocketDir(dir) != nil {
		return ""
	}
	if p := core.GUILinkPath(dir, ws); alive(p) {
		return p
	}
	return ""
}

// liveSockets lists the *.sock entries of dir that accept a connection.
func liveSockets(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var live []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sock") {
			continue
		}
		if p := filepath.Join(dir, e.Name()); alive(p) {
			live = append(live, p)
		}
	}
	return live
}

// alive reports whether a socket accepts a connection. The editor answers the
// empty connection with a "bad request" reply that nobody reads.
func alive(path string) bool {
	c, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// ask sends rq to the editor t and returns what it says, "" for nothing. What the
// editor refuses is an error.
func ask(t Target, rq core.CtlRequest) (string, error) {
	sock, err := FindSocket(t)
	if err != nil {
		return "", err
	}
	c, err := net.DialTimeout("unix", sock, 3*time.Second)
	if err != nil {
		return "", core.MsgErr2(dict.Dict.ControlConnect, sock, err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	if err := json.NewEncoder(c).Encode(rq); err != nil {
		return "", err
	}
	var resp core.CtlResponse
	if err := json.NewDecoder(c).Decode(&resp); err != nil {
		return "", err
	}
	if !resp.OK {
		return "", errors.New(resp.Error)
	}
	return resp.Message, nil
}
