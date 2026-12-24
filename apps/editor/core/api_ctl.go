package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/ctl"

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

// What a shj and the kisui-terminal around it say to each other
// (docs/design/kisui-shj-protocol.md).
type (
	// PrimaryHello announces a shj on the primary socket, and PrimaryReply answers it.
	PrimaryHello = ctl.PrimaryHello
	PrimaryReply = ctl.PrimaryReply
	// PrimaryFile is what the shj shows now, with PrimaryGit and PrimaryDiff in it.
	PrimaryFile = ctl.PrimaryFile
	PrimaryGit  = ctl.PrimaryGit
	PrimaryDiff = ctl.PrimaryDiff
	// CtlDiffFile is a changed file of PrimaryDiff.
	CtlDiffFile = ctl.DiffFile
	// PaneRequest asks for a pane of the GUI, and PaneReply answers it.
	PaneRequest = ctl.PaneRequest
	PaneReply   = ctl.PaneReply
	// AppRequest asks for an App of kisui-terminal in place of the terminal,
	// AppReply answers it, and AppResult says how the App ended.
	AppRequest = ctl.AppRequest
	AppReply   = ctl.AppReply
	AppResult  = ctl.AppResult
)

const (
	// PrimaryProtocol is the version of that protocol this shj speaks.
	PrimaryProtocol = ctl.PrimaryProtocol
	// ReplyCodeVersion is PrimaryReply.Code when the version is not accepted.
	ReplyCodeVersion = ctl.ReplyCodeVersion
	// CtlBasePR is PrimaryDiff.Base for a pull request.
	CtlBasePR = ctl.BasePR
	// OpApp is AppRequest.Op.
	OpApp = ctl.OpApp
)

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

// ServePrimaryName is the file name of the primary socket of "kisui serve".
const ServePrimaryName = ctl.ServePrimaryName

// SocketDir returns the private directory that holds the sockets of this
// user's editors, made when create is set. suffix is the build's ("-nightly").
func SocketDir(suffix string, create bool) (string, error) { return ctl.SocketDir(suffix, create) }

// CheckSocketDir checks that only this user can use dir.
func CheckSocketDir(dir string) error { return ctl.CheckSocketDir(dir) }

// SocketPath returns a fresh socket path inside the socket directory.
func SocketPath(suffix string) (string, error) { return ctl.SocketPath(suffix) }

// ServePrimarySocketPath returns the path of the primary socket of "kisui serve".
func ServePrimarySocketPath(suffix string) (string, error) { return ctl.ServePrimarySocketPath(suffix) }

// HerdrDir is the directory of the links of the editors of one herdr workspace.
func HerdrDir(dir, ws string) string { return ctl.HerdrDir(dir, ws) }

// GUILinkPath is where the socket of the shj in the primary terminal of the GUI
// workspace ws is linked.
func GUILinkPath(dir, ws string) string { return ctl.GUILinkPath(dir, ws) }

// SafeSocketName makes a herdr id usable as a file name.
func SafeSocketName(id string) string { return ctl.SafeName(id) }
