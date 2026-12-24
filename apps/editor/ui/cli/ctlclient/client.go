// Package ctlclient is the side of the control socket that runs in the shj
// subcommands ("shj diff", "shj exec", ...): it finds the editor's socket,
// sends one request and prints the reply.
package ctlclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/buildinfo"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
)

// Subcommands are matched before file paths; write "./diff" to open a file
// with the same name.
var Subcommands = []string{"diff", "exec", "point", "tour", "mark", "skill"}

// IsSubcommand reports whether arg selects a subcommand.
func IsSubcommand(arg string) bool {
	return slices.Contains(Subcommands, arg)
}

// FindSocket returns the socket shj talks to: in a terminal of a GUI workspace
// (SHIJIMI_GUI_WORKSPACE) whose primary terminal runs a shj, that shj's socket;
// otherwise SHIJIMI_SOCKET when it is set; otherwise, inside a herdr workspace, the link of the pane HERDR_PANE_ID or
// the only live link of the workspace; otherwise the only live socket of this
// user. Sockets that do not accept a connection (left behind by an editor that
// was killed) are skipped. More than one candidate is an error, because shj
// cannot tell which editor is meant.
func FindSocket() (string, error) {
	if p := guiPrimarySocket(); p != "" {
		return p, nil
	}
	if sock := os.Getenv(core.EnvSocket); sock != "" {
		return sock, nil
	}
	dir, err := core.SocketDir(buildinfo.Suffix(), false)
	if err != nil {
		return "", fmt.Errorf(i18n.T("ctl.nosocket"), core.EnvSocket)
	}
	// A directory that another user could have made or written to may hold
	// sockets that are not this user's editors: do not connect to them.
	if err := core.CheckSocketDir(dir); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf(i18n.T("ctl.nosocket"), core.EnvSocket)
		}
		return "", errors.New(i18n.ErrText(err))
	}
	var live []string
	if ws := os.Getenv(core.EnvHerdrWorkspace); ws != "" {
		wsDir := core.HerdrDir(dir, ws)
		if pane := os.Getenv(core.EnvHerdrPane); pane != "" {
			if p := filepath.Join(wsDir, core.SafeSocketName(pane)+".sock"); alive(p) {
				return p, nil
			}
		}
		live = liveSockets(wsDir)
	} else {
		live = liveSockets(dir)
	}
	switch len(live) {
	case 0:
		return "", fmt.Errorf(i18n.T("ctl.nosocket"), core.EnvSocket)
	case 1:
		return live[0], nil
	}
	return "", fmt.Errorf(i18n.T("ctl.ambiguous"), core.EnvSocket, len(live), core.EnvSocket)
}

// guiPrimarySocket returns the link to the shj in the primary terminal of this
// terminal's GUI workspace, or "" when this is not a GUI terminal or that shj
// is not running (the link is missing or dangling).
func guiPrimarySocket() string {
	ws := os.Getenv(core.EnvGUIWorkspace)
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

// Call sends req to the editor found by FindSocket.
func Call(req core.CtlRequest) (core.CtlResponse, error) {
	sock, err := FindSocket()
	if err != nil {
		return core.CtlResponse{OK: false, Error: "", Message: ""}, err
	}
	c, err := net.DialTimeout("unix", sock, 3*time.Second)
	if err != nil {
		return core.CtlResponse{OK: false, Error: "", Message: ""}, fmt.Errorf(i18n.T("ctl.connect"), sock, err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return core.CtlResponse{OK: false, Error: "", Message: ""}, err
	}
	var resp core.CtlResponse
	if err := json.NewDecoder(c).Decode(&resp); err != nil {
		return core.CtlResponse{OK: false, Error: "", Message: ""}, err
	}
	return resp, nil
}

// Run executes a subcommand and returns the process exit code.
func Run(args []string, stdout, stderr func(string)) int {
	var req core.CtlRequest
	switch args[0] {
	case "diff":
		if len(args) > 2 {
			stderr("usage: shj diff [path]")
			return 2
		}
		path := ""
		if len(args) == 2 {
			abs, err := filepath.Abs(args[1])
			if err != nil {
				stderr(err.Error())
				return 1
			}
			path = abs
		}
		req = core.CtlRequest{
			Cmd:   "diff",
			Op:    "",
			Path:  path,
			Line:  "",
			Text:  "",
			Stops: nil,
		}
	case "exec":
		if len(args) < 2 {
			stderr(i18n.T("ctl.usage.exec"))
			return 2
		}
		req = core.CtlRequest{
			Cmd:   "exec",
			Line:  strings.Join(args[1:], " "),
			Op:    "",
			Path:  "",
			Text:  "",
			Stops: nil,
		}
	case "point":
		if len(args) < 3 {
			stderr(i18n.T("ctl.usage.point"))
			return 2
		}
		abs, err := filepath.Abs(args[1])
		if err != nil {
			stderr(err.Error())
			return 1
		}
		req = core.CtlRequest{
			Cmd:   "point",
			Path:  abs,
			Line:  args[2],
			Text:  strings.Join(args[3:], " "),
			Op:    "",
			Stops: nil,
		}
	case "tour":
		if len(args) != 2 {
			stderr(i18n.T("ctl.usage.tour"))
			return 2
		}
		stops, err := readTour(args[1])
		if err != nil {
			stderr(err.Error())
			return 1
		}
		req = core.CtlRequest{
			Cmd:   "tour",
			Stops: stops,
			Op:    "",
			Path:  "",
			Line:  "",
			Text:  "",
		}
	case "mark":
		r, ok, err := markRequest(args[1:])
		if err != nil {
			stderr(err.Error())
			return 1
		}
		if !ok {
			stderr(i18n.T("ctl.usage.mark"))
			return 2
		}
		req = r
	case "skill":
		return runSkill(args[1:], stdout, stderr)
	default:
		stderr(i18n.T("ctl.unknownsub") + args[0])
		return 2
	}
	resp, err := Call(req)
	if err != nil {
		stderr(err.Error())
		return 1
	}
	if !resp.OK {
		stderr(resp.Error)
		return 1
	}
	if resp.Message != "" {
		stdout(resp.Message)
	}
	return 0
}
