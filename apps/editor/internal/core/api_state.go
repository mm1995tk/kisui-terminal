package core

import (
	"context"
	"encoding/json"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/state"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/diff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The editor itself: the state that decides what is shown.
type (
	// State is the editor. The UIs hold it, hand it what happens, and draw what it
	// answers with.
	State = state.State
	// Tab is one item in the editor area: a text or an image.
	Tab = state.Tab
	// Focus is the part of the screen that takes the keys.
	Focus = regions.Focus
	// Command is an entry of the command palette.
	Command = state.Command
	// NodeAct is something to do with a node of the file tree besides opening it.
	NodeAct = state.NodeAct
)

// What a UI gives the core when it makes one.
type (
	// Port is the one interface the core knows its UI by.
	Port = state.Port
	// Build is what the UI says about the build it runs in.
	Build = state.Build
	// FieldHost is what a field asks of the App it is in.
	FieldHost = state.FieldHost
	// FieldItem is a candidate of a FieldHost.
	FieldItem = state.FieldItem
	// URLToOpen is a URL the core asks the UI to open.
	URLToOpen = state.URLToOpen
	// OpenURLResult is how opening a URLToOpen went.
	OpenURLResult = state.OpenURLResult
	// RemoteSessionError is the Err of an OpenURLResult when the UI did not try.
	RemoteSessionError = state.RemoteSessionError
)

// The sizes and places on the screen that the UI and the core tell each other.
type (
	// Sizes is how big the screen and the editor's panes are, in cells.
	Sizes = frame.Sizes
	// Layout is what the UI shows of the regions it lays out.
	Layout = frame.Layout
	// ResizeTarget is a border the user drags or moves with the keys.
	ResizeTarget = frame.ResizeTarget
	// Room is the room a UI has for the parts of the screen, in cells.
	Room = state.Room
	// PaneRoom is the room a UI has for one pane of the editor, in cells.
	PaneRoom = state.PaneRoom
	// Pane is one pane of the editor: a diff has two, side by side.
	Pane = state.Pane
	// PaneImage is the image a Pane shows.
	PaneImage = state.PaneImage
	// RowRange is the display rows [From, To) of a text.
	RowRange = state.RowRange
	// DiffGeom is where the parts of a diff view sit on screen, in cells.
	DiffGeom = state.DiffGeom
	// DiffView is the comparison of a tab's text with its base.
	DiffView = state.DiffView
	// Resting is where a pointer with no button held is.
	Resting = state.Resting
	// PointerAct is what the pointer did.
	PointerAct = state.PointerAct
	// OverHover is what of the hover popup the pointer is on.
	OverHover = state.OverHover
	// OverPreview is where the pointer is in the Markdown preview.
	OverPreview = state.OverPreview
)

// Event is something that happened outside the input, which the UI hands to the
// core.
type Event = state.Event

// The events.
type (
	AutoSaveDue      = state.AutoSaveDue
	ChangesLoadedMsg = state.ChangesLoadedMsg
	CompletionMsg    = state.CompletionMsg
	CtlCall          = state.CtlCall
	HoldScrollTick   = state.HoldScrollTick
	HoverDwell       = state.HoverDwell
	HoverMsg         = state.HoverMsg
	KeyReleased      = state.KeyReleased
	LspEventMsg      = state.LspEventMsg
	MdImageDoneMsg   = state.MdImageDoneMsg
	MermaidDoneMsg   = state.MermaidDoneMsg
	MermaidStartMsg  = state.MermaidStartMsg
	PrCheckedOutMsg  = state.PrCheckedOutMsg
	PrFoundMsg       = state.PrFoundMsg
	ReleasesReported = state.ReleasesReported
	RestartReported  = state.RestartReported
	TitleCopiedFade  = state.TitleCopiedFade
)

// Effect is what the core asks its UI to do.
type Effect = state.Effect

// The effects.
type (
	ReplyCtl   = state.ReplyCtl
	ReplyIDE   = state.ReplyIDE
	Run        = state.Run
	RunLSP     = state.RunLSP
	RunSearch  = state.RunSearch
	StartTimer = state.StartTimer
	WaitLSP    = state.WaitLSP
)

// CtlAnswer is the answer to a CtlCall.
type CtlAnswer = state.CtlAnswer

// The kinds of a Tab.
const (
	TabText  = state.TabText
	TabImage = state.TabImage
)

// The parts of the screen that take the keys.
const (
	FocusEditor   = regions.FocusEditor
	FocusExplorer = regions.FocusExplorer
	FocusTerminal = regions.FocusTerminal
	FocusChanges  = regions.FocusChanges
)

// The borders the user moves.
const (
	ResizeNone     = frame.ResizeNone
	ResizeExplorer = frame.ResizeExplorer
	ResizeSide     = frame.ResizeSide
	ResizeTerm     = frame.ResizeTerm
	ResizeDiff     = frame.ResizeDiff
	ResizePreview  = frame.ResizePreview
)

// The kinds of a Pane.
const (
	KindDiff    = state.KindDiff
	KindImage   = state.KindImage
	KindPreview = state.KindPreview
)

// What the title row of a pane shows and does when it is clicked.
const (
	GlyphCopy     = state.GlyphCopy
	GlyphCopied   = state.GlyphCopied
	PressCopyPath = state.PressCopyPath
	PressSplit    = state.PressSplit
)

// The sizes and times the UIs share with the core.
const (
	// LspTimeout is how long a RunLSP may take.
	LspTimeout = state.LspTimeout
	// HscrollWheel is how many columns one horizontal wheel notch scrolls.
	HscrollWheel = state.HscrollWheel
	// MinSideSectionH is the least height of a section of the diff mode sidebar.
	MinSideSectionH = state.MinSideSectionH
	// MinSplitW is the narrowest editor area that is split.
	MinSplitW = state.MinSplitW
	// TreeFiles is the file tree, as one of the lists of the sidebar.
	TreeFiles = state.TreeFiles
)

// New creates the core rooted at dir, optionally opening file (state.New).
func New(p Port, dir, file string, b Build) (*State, error) { return state.New(p, dir, file, b) }

// NewSingle creates the core that edits only file (state.NewSingle).
func NewSingle(p Port, file string, b Build) (*State, error) { return state.NewSingle(p, file, b) }

// NewField creates the core as a field of another App (state.NewField).
func NewField(p Port, h FieldHost, name string, b Build) (*State, error) {
	return state.NewField(p, h, name, b)
}

// NewTab is a text tab holding b.
func NewTab(b *buffer.Buffer) *Tab { return state.NewTab(b) }

// NewImageTab is a tab that shows the image v.
func NewImageTab(v *picture.View) *Tab { return state.NewImageTab(v) }

// ControlHandler hands the requests of the control socket to a running UI through
// send (state.ControlHandler).
func ControlHandler(send func(any)) ctl.Handler {
	return state.ControlHandler(send)
}

// IDEHandler hands the calls of the IDE server to a running UI through send
// (state.IDEHandler).
func IDEHandler(send func(msg any)) ide.Handler { return state.IDEHandler(send) }

// StartIDE starts the IDE server for the workspace folder root, answering through
// h.
func StartIDE(root string, h func(ctx context.Context, tool string, args json.RawMessage) ([]ide.Content, error)) (*ide.Server, error) {
	return state.StartIDE(root, h)
}

// IDEEnvKeys are the environment variables that point a Claude Code at the IDE
// server.
func IDEEnvKeys() []string { return state.IDEEnvKeys() }

// ReachEnv is the environment ("NAME=value") that lets the programs of a terminal
// beside the editor reach it.
func ReachEnv() []string { return state.ReachEnv() }

// LoadChanges lists the files changed against base (state.LoadChanges).
func LoadChanges(gen int, root, base string, pr *prdata.Info) Event {
	return state.LoadChanges(gen, root, base, pr)
}

// LoadSides lists the files changed from base to right (state.LoadSides).
func LoadSides(gen int, root, base, right string, pr *prdata.Info) Event {
	return state.LoadSides(gen, root, base, right, pr)
}

// WatchTimer schedules the next look at the files on disk.
func WatchTimer() Effect { return state.WatchTimer() }

// BuildTextPane makes the Pane of the text of t as it is now
// (state.BuildTextPane).
func BuildTextPane(t *Tab, w, h int, o state.PaneOpts) Pane { return state.BuildTextPane(t, w, h, o) }

// TextImages are the images of a Markdown document as the images on its text.
func TextImages(images []markdown.PreviewImage) []view.Image { return state.TextImages(images) }

// ColsOf is spans as the column ranges of a PaneLine.
func ColsOf(spans []diff.Span) []textline.Cols { return state.ColsOf(spans) }

// GutterWidth is the width of the line number gutter for b.
func GutterWidth(b *buffer.Buffer) int { return state.GutterWidth(b) }

// GutterWidthFor is the width of the line number gutter for a file of total lines.
func GutterWidthFor(total int) int { return state.GutterWidthFor(total) }

// MaxScrollRow is the last first row of a view h rows high over n lines.
func MaxScrollRow(n, h int) int { return state.MaxScrollRow(n, h) }

// ResizeExitKey reports whether key leaves the resize mode.
func ResizeExitKey(key string) bool { return regions.ResizeExitKey(key) }

// KeyName is how a list shows key: "ctrl+d" is "Ctrl+D".
func KeyName(key string) string { return state.KeyName(key) }

// KeyTableLabels is every label and heading in the tables of the keys.
func KeyTableLabels() []dict.Sentence { return state.KeyTableLabels() }

// DiagColor is the color of a diagnostic of severity sev.
func DiagColor(sev int) string { return state.DiagColor(sev) }

// FirstLine is s up to its first line break.
func FirstLine(s string) string { return state.FirstLine(s) }

// Clamp is v kept within [lo, hi].
func Clamp(v, lo, hi int) int { return state.Clamp(v, lo, hi) }

// SetIDEEnv makes a Claude Code started from this process connect to the IDE
// server on port.
func SetIDEEnv(port int) { state.SetIDEEnv(port) }

// LimitImageCells sets the largest number of rows or columns an image may span.
func LimitImageCells(n int) { state.LimitImageCells(n) }

// UpdateCellSize records the cell size in pixels the UI's terminal reports.
func UpdateCellSize(w, h int) { state.UpdateCellSize(w, h) }

// ActivateTheme makes t the theme core reads.
func ActivateTheme(t *theme.Theme) { state.ActivateTheme(t) }

// NarrowAmbiguous has the characters of ambiguous width measured as one cell.
func NarrowAmbiguous() { state.NarrowAmbiguous() }
