package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"

// What goes over the control socket of an editor.
type (
	// CtlRequest is sent by the CLI to the editor.
	CtlRequest = ctl.Request
	// CtlResponse is the editor's reply.
	CtlResponse = ctl.Response
	// TourStop is one place of a tour.
	TourStop = ctl.TourStop
	// CtlHandler runs a request inside the editor and returns the reply.
	CtlHandler = ctl.Handler
)

// What a program in a terminal of kisui-terminal and "kisui serve" say to each
// other (docs/editor/design/kisui-shj-protocol.md).
type (
	// AppRequest asks for an App of kisui-terminal in place of the terminal,
	// AppReply answers it, and AppResult says how the App ended.
	AppRequest = ctl.AppRequest
	AppReply   = ctl.AppReply
	AppResult  = ctl.AppResult
)

// OpApp is AppRequest.Op.
const OpApp = ctl.OpApp

// The environment variables that say where the sockets are and what is around
// the editor.
const (
	EnvSocket         = ctl.EnvSocket
	EnvGUIPrimary     = ctl.EnvGUIPrimary
	EnvGUIWorkspace   = ctl.EnvGUIWorkspace
	EnvHerdr          = ctl.EnvHerdr
	EnvHerdrWorkspace = ctl.EnvHerdrWorkspace
	EnvHerdrPane      = ctl.EnvHerdrPane
)

// ServePrimaryName is the file name of the socket on which "kisui serve" takes
// what the programs in its terminals ask for.
const ServePrimaryName = ctl.ServePrimaryName

// SocketDir returns the private directory that holds the sockets of this
// user's editors, made when create is set. suffix is the build's ("-nightly").
func SocketDir(suffix string, create bool) (string, error) { return ctl.SocketDir(suffix, create) }

// CheckSocketDir checks that only this user can use dir.
func CheckSocketDir(dir string) error { return ctl.CheckSocketDir(dir) }

// SocketPath returns a fresh socket path inside the socket directory.
func SocketPath(suffix string) (string, error) { return ctl.SocketPath(suffix) }

// ServePrimarySocketPath returns the path of that socket (ServePrimaryName).
func ServePrimarySocketPath(suffix string) (string, error) { return ctl.ServePrimarySocketPath(suffix) }

// HerdrDir is the directory of the links of the editors of one herdr workspace.
func HerdrDir(dir, ws string) string { return ctl.HerdrDir(dir, ws) }

// GUILinkPath is the link to the control socket of the editor of GUI workspace ws.
func GUILinkPath(dir, ws string) string { return ctl.GUILinkPath(dir, ws) }

// SafeSocketName makes a herdr id usable as a file name.
func SafeSocketName(id string) string { return ctl.SafeName(id) }
