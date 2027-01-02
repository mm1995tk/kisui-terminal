// Package ctl is the names that kisui shares with the shj in its panes: the
// environment variables and where the sockets live. It is the kisui side of the
// agreement in docs/protocol.md; shj keeps its own copy of the same names
// (pane-apps/editor/internal/core/internal/protocol/ctl). Nothing is imported across.
package ctl

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// EnvGUIPrimary is set by "kisui serve" in every terminal of a GUI workspace,
// and its value is that terminal's id.
const EnvGUIPrimary = "SHIJIMI_GUI_PRIMARY"

// EnvGUIWorkspace is set by "kisui serve" in every terminal of a GUI workspace;
// its value is the workspace id. The shj subcommands use it to reach the editor
// of that workspace, even when it was started after the terminal.
const EnvGUIWorkspace = "SHIJIMI_GUI_WORKSPACE"

// SocketDir returns the private (0700) directory that holds the sockets of
// this user's editors: $XDG_RUNTIME_DIR/shijimi<suffix>-<uid>. The build says
// the suffix: "-nightly" for a nightly build, so that shj and shj-nightly do
// not touch each other's sockets, and "" for the stable one. Without
// XDG_RUNTIME_DIR it is under the temporary directory.
//
// With create, the directory is made (0700) when it is not there, and checked
// with CheckSocketDir whether it was there or not: the temporary directory is
// one that every user can write to, so a directory of that name is not
// trusted for being there. One that does not pass is an error
// (*SocketDirError); its owner and permission are not changed. Without
// create, the path is returned unchecked.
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
	// is there. Whatever is there after it is checked.
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	if err := CheckSocketDir(dir); err != nil {
		return "", err
	}
	return dir, nil
}

// ServeSocketPath returns the socket of "kisui serve": <SocketDir>/serve.rpc.
// The name does not end in ".sock" on purpose: shj treats every "*.sock" in the
// directory as an editor and would count the server as one.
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

// ServePrimaryName is the file name of the socket of "kisui serve" that the
// programs in its terminals ask on (<SocketDir>/serve-primary.rpc). Like
// serve.rpc it does not end in ".sock".
const ServePrimaryName = "serve-primary.rpc"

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
