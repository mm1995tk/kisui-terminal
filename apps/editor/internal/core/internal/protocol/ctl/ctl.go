// Package ctl is what the control socket promises its two sides: the messages
// (newline-delimited JSON, one Request in and one Response out per
// connection), the names of the environment variables and where the sockets
// live. The server is internal/core/internal/external/ctlserver and the client is
// ui/cli/ctlclient.
package ctl

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// EnvSocket is the environment variable that carries the socket path.
const EnvSocket = "SHIJIMI_SOCKET"

// EnvGUIPrimary is set by "kisui serve" in every terminal of a GUI
// workspace, and its value is that terminal's id. A TUI shj removes it from its
// own environment, so that nothing it starts takes itself for a program of that
// terminal.
const EnvGUIPrimary = "SHIJIMI_GUI_PRIMARY"

// EnvGUIWorkspace is set by "kisui serve" in every terminal of a GUI workspace;
// its value is the workspace id. The shj subcommands use it to reach the editor
// of that workspace (GUILinkPath), even when it was started after the terminal.
// A terminal's environment cannot change after it starts, so the variable names
// the workspace and the link says where the editor is now.
const EnvGUIWorkspace = "SHIJIMI_GUI_WORKSPACE"

// The herdr terminal multiplexer sets these in the panes it runs. The editor
// uses them to publish its socket under a name that shj can build from the
// same variables when SHIJIMI_SOCKET is not passed along (herdr's key bound
// shell commands, for example).
const (
	EnvHerdr          = "HERDR_ENV"
	EnvHerdrWorkspace = "HERDR_WORKSPACE_ID"
	EnvHerdrPane      = "HERDR_PANE_ID"
)

// Request is sent by the CLI to the editor.
type Request struct {
	Cmd   string     `json:"cmd"`             // diff | exec | open | point | tour | mark
	Op    string     `json:"op,omitempty"`    // mark: add | list | clear
	Path  string     `json:"path,omitempty"`  // diff, open, point, mark add: an absolute path; mark clear: the file whose marks to remove ("" = all)
	Line  string     `json:"line,omitempty"`  // exec: the ":" command to run; point: the lines, "35" or "35-37" (1-based); mark add: the line, "35" (1-based)
	Text  string     `json:"text,omitempty"`  // point: the words of the bubble under the lines ("" = no bubble); mark add: the words of the mark
	Stops []TourStop `json:"stops,omitempty"` // tour: the places, in order
}

// TourStop is one place of a tour: what "point" takes, for each stop.
type TourStop struct {
	Path string `json:"path"`           // an absolute path
	Line string `json:"line"`           // the lines, "35" or "35-37" (1-based)
	Text string `json:"text,omitempty"` // the words of the bubble ("" = no bubble)
}

// Response is the editor's reply.
type Response struct {
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"` // exec: the status line after the command
}

// Handler runs a request inside the editor and returns the reply.
type Handler func(Request) Response

// SocketDir returns the private (0700) directory that holds the sockets of
// this user's editors: $XDG_RUNTIME_DIR/shijimi<suffix>-<uid>. The build says
// the suffix: "-nightly" for a nightly build, so that shj and shj-nightly do
// not touch each other's sockets, and "" for the stable one. Without
// XDG_RUNTIME_DIR it is under the temporary directory.
//
// With create, the directory is made (0700) when it is not there, and checked
// with CheckSocketDir whether it was there or not. One that does not pass is
// an error; its owner and permission are not changed. Without create, the
// path is returned unchecked.
func SocketDir(suffix string, create bool) (string, error) {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, fmt.Sprintf("shijimi%s-%d", suffix, os.Getuid()))
	if !create {
		return dir, nil
	}
	// The directory above is the one the environment names. It is made when
	// it is missing.
	if err := os.MkdirAll(base, 0o700); err != nil {
		return "", err
	}
	// Mkdir does not follow a symbolic link at dir, and fails when anything
	// is there. Whatever is there after it is checked: the temporary
	// directory is one that every user can write to, so a directory of that
	// name is not trusted for being there.
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	if err := CheckSocketDir(dir); err != nil {
		return "", err
	}
	return dir, nil
}

// SocketPath returns a fresh socket path inside the socket directory:
// <SocketDir>/<pid>.sock. shj lists this directory to find a running editor
// when SHIJIMI_SOCKET is not set, so the directory holds nothing else but the
// per-workspace directories of the herdr links.
func SocketPath(suffix string) (string, error) {
	dir, err := SocketDir(suffix, true)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, fmt.Sprintf("%d.sock", os.Getpid())), nil
}

// ServeSocketPath returns the socket of "kisui serve": <SocketDir>/serve.rpc.
// The name does not end in ".sock" on purpose: ctlclient.FindSocket treats
// every "*.sock" in the directory as an editor and would count the server as
// one.
func ServeSocketPath(suffix string) (string, error) {
	dir, err := SocketDir(suffix, true)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "serve.rpc"), nil
}

// ServeLockPath returns the lock file that "kisui attach" takes with flock while
// it starts "kisui serve": <SocketDir>/serve.lock.
func ServeLockPath(suffix string) (string, error) {
	dir, err := SocketDir(suffix, true)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "serve.lock"), nil
}

// HerdrDir is the directory of the links of the editors of one herdr workspace.
func HerdrDir(dir, ws string) string {
	return filepath.Join(dir, "herdr-"+SafeName(ws))
}

// GUILinkPath is the link to the control socket of the editor of GUI workspace
// ws: <dir>/gui-<ws>/primary.sock, a symbolic link to <pid>.sock. It lives in a
// directory of its own so that FindSocket's search of dir for "*.sock" does not
// count it twice.
func GUILinkPath(dir, ws string) string {
	return filepath.Join(dir, "gui-"+SafeName(ws), "primary.sock")
}

// SafeName makes a herdr id usable as a file name: anything but letters,
// digits, ".", "_" and "-" becomes "_".
func SafeName(id string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		}
		return '_'
	}, id)
}

// ServePrimaryName is the file name of the socket on which "kisui serve" takes
// what the programs in its terminals ask for: <SocketDir>/serve-primary.rpc.
// Like serve.rpc it does not end in ".sock".
const ServePrimaryName = "serve-primary.rpc"

// ServePrimarySocketPath returns the path of that socket.
func ServePrimarySocketPath(suffix string) (string, error) {
	dir, err := SocketDir(suffix, true)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ServePrimaryName), nil
}

// OpApp is AppRequest.Op.
const OpApp = "app"

// AppRequest is the one line a program that runs in a terminal of a GUI
// workspace sends on the primary socket to have the GUI show an App of kisui
// (App, by name: "editor" is shj's own screen) in place of that terminal.
// TermID is the terminal, the value of EnvGUIPrimary. The App starts with the
// arguments Args, in the folder Cwd (absolute) and with the environment Env
// ("NAME=value", the whole of it; EnvGUIPrimary is left out of it either way).
//
// The server answers with one AppReply. When it is OK, the terminal is hidden
// behind the App, and the connection stays open for as long as the App is
// there. Then the server sends one AppResult and closes the connection, and
// the GUI shows the terminal again. Closing the connection from the other side
// (the asking program has ended) ends the App. When it is not OK (no window
// that can do this is connected, the App is not known, the terminal shows an
// App already, the process that connected is not in the session of the
// terminal's shell but in a terminal inside of it), the server closes the
// connection, and the program goes on in the terminal. A kisui from before this
// answers with a reply that is not OK too, as to any Op it does not know.
type AppRequest struct {
	Op     string   `json:"op"` // OpApp
	TermID string   `json:"termId"`
	App    string   `json:"app"`
	Args   []string `json:"args,omitempty"`
	Cwd    string   `json:"cwd"`
	Env    []string `json:"env,omitempty"`
}

// AppReply answers an AppRequest.
type AppReply struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// AppResult is how an App that an AppRequest started has ended: its exit code,
// and, when that is not 0, what it wrote to its standard error.
type AppResult struct {
	Exit  int    `json:"exit"`
	Error string `json:"error,omitempty"`
}
