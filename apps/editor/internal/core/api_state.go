package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/filetree"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/langserver"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/pointing"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/previewing"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/state"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The editor itself: the state that decides what is shown.
type (
	// State is the editor. The UIs hold it, hand it what happens, and draw what it
	// answers with.
	State = state.State
	// NodeAct is something to do with a node of the file tree besides opening it.
	NodeAct = filetree.NodeAct
)

// What a UI gives the core when it makes one.
type (
	// Port is the one interface the core knows its UI by.
	Port = event.Port
	// Build is what the UI says about the build it runs in.
	Build = state.Build
	// FieldHost is what a field asks of the App it is in.
	FieldHost = state.FieldHost
	// FieldItem is a candidate of a FieldHost.
	FieldItem = state.FieldItem
	// URLToOpen is a URL the core asks the UI to open.
	URLToOpen = event.URLToOpen
	// OpenURLResult is how opening a URLToOpen went.
	OpenURLResult = event.OpenURLResult
	// ClipboardRead is the answer to a ReadClipboard of the Port.
	ClipboardRead = event.ClipboardRead
	// NoClipboardError is the Err of a ClipboardRead when there is nothing to read it with.
	NoClipboardError = event.NoClipboardError
	// RemoteSessionError is the Err of an OpenURLResult when the UI did not try.
	RemoteSessionError = event.RemoteSessionError
)

// What a UI reads of the editor.
type (
	// Facts is how things are at the moment it is asked for (State.Facts).
	Facts = state.Facts
	// PaneFacts is what a UI reads of a pane.
	PaneFacts = state.PaneFacts
	// Typing is where the text that is typed goes (State.Caret).
	Typing = state.Typing
	// TypingIn is what that text goes into.
	TypingIn = state.TypingIn
)

// The values of TypingIn.
const (
	TypingNowhere  = state.TypingNowhere
	TypingComposer = state.TypingComposer
	TypingCmdline  = state.TypingCmdline
	TypingSearch   = state.TypingSearch
	TypingPalette  = state.TypingPalette
	TypingFind     = state.TypingFind
	TypingTerminal = state.TypingTerminal
	TypingText     = state.TypingText
)

// The sizes and places on the screen that the UI and the core tell each other.
type (
	// Resting is where a pointer with no button held is.
	Resting = pointing.Resting
	// PointerAct is what the pointer did.
	PointerAct = ops.PointerAct
	// OverHover is what of the hover popup the pointer is on.
	OverHover = langserver.OverHover
	// OverPreview is where the pointer is in the Markdown preview.
	OverPreview = previewing.OverPreview
)

// Event is something that happened outside the input, which the UI hands to the
// core.
type Event = event.Event

// The events.
type (
	AutoSaveDue      = event.AutoSaveDue
	CtlCall          = event.CtlCall
	HoldScrollTick   = event.HoldScrollTick
	HoverDwell       = event.HoverDwell
	KeyReleased      = event.KeyReleased
	LspEventMsg      = event.LspEventMsg
	MdImageDoneMsg   = event.MdImageDoneMsg
	MermaidDoneMsg   = event.MermaidDoneMsg
	MermaidStartMsg  = event.MermaidStartMsg
	ReleasesReported = event.ReleasesReported
	RestartReported  = event.RestartReported
	TitleCopiedFade  = event.TitleCopiedFade
)

// Effect is what the core asks its UI to do.
type Effect = event.Effect

// The effects.
type (
	ReplyCtl   = event.ReplyCtl
	ReplyIDE   = event.ReplyIDE
	Run        = event.Run
	RunLSP     = event.RunLSP
	RunSearch  = event.RunSearch
	StartTimer = event.StartTimer
	WaitLSP    = event.WaitLSP
)

// The kinds of a Tab.

// The parts of the screen that take the keys.

// The borders the user moves.

// The kinds of a Pane.

// What the title row of a pane shows and does when it is clicked.

// The sizes and times the UIs share with the core.
const (
	// LspTimeout is how long a RunLSP may take.
	LspTimeout = event.LspTimeout
	// MinSideSectionH is the least height of a section of the diff mode sidebar.
	MinSideSectionH = regions.MinSideSectionH
)

// New creates the core rooted at dir, optionally opening file (state.New).
func New(p Port, dir, file string, b Build) (*State, error) { return state.New(p, dir, file, b) }

// NewSingle creates the core that edits only file (state.NewSingle).
func NewSingle(p Port, file string, b Build) (*State, error) { return state.NewSingle(p, file, b) }

// NewField creates the core as a field of another App (state.NewField).
func NewField(p Port, h FieldHost, name string, b Build) (*State, error) {
	return state.NewField(p, h, name, b)
}

// ControlHandler hands the requests of the control socket to a running UI through
// send (state.ControlHandler).
func ControlHandler(send func(any)) ctl.Handler {
	return state.ControlHandler(send)
}

// IDEHandler hands the calls of the IDE server to a running UI through send
// (state.IDEHandler).
func IDEHandler(send func(msg any)) ide.Handler { return state.IDEHandler(send) }

// WatchTimer schedules the next look at the files on disk.
func WatchTimer() Effect { return state.WatchTimer() }

// KeyTableLabels is every label and heading in the tables of the keys.
func KeyTableLabels() []dict.Sentence { return state.KeyTableLabels() }

// DiagColor is the color of a diagnostic of severity sev.
func DiagColor(sev int) string { return state.DiagColor(sev) }

// LimitImageCells sets the largest number of rows or columns an image may span.
func LimitImageCells(n int) { state.LimitImageCells(n) }

// UpdateCellSize records the cell size in pixels the UI's terminal reports.
func UpdateCellSize(w, h int) { state.UpdateCellSize(w, h) }

// ActivateTheme makes t the theme core reads.
func ActivateTheme(t *theme.Theme) { state.ActivateTheme(t) }

// NarrowAmbiguous has the characters of ambiguous width measured as one cell.
func NarrowAmbiguous() { state.NarrowAmbiguous() }
