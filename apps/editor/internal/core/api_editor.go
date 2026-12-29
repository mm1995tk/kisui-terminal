package core

import (
	"context"
	"encoding/json"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/diff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/picture"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/editor"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/port/ide"
)

// The editor itself: the state that decides what is shown.
type (
	// State is the editor. The UIs hold it, hand it what happens, and draw what it
	// answers with.
	State = editor.State
	// Tab is one item in the editor area: a text or an image.
	Tab = editor.Tab
	// Focus is the part of the screen that takes the keys.
	Focus = editor.Focus
	// Command is an entry of the command palette.
	Command = editor.Command
	// YesNo is a question answered with y or n on the status line.
	YesNo = editor.YesNo
	// NodeAct is something to do with a node of the file tree besides opening it.
	NodeAct = editor.NodeAct
)

// What a UI gives the core when it makes one.
type (
	// Port is the one interface the core knows its UI by.
	Port = editor.Port
	// Build is what the UI says about the build it runs in.
	Build = editor.Build
	// FieldHost is what a field asks of the App it is in.
	FieldHost = editor.FieldHost
	// FieldItem is a candidate of a FieldHost.
	FieldItem = editor.FieldItem
	// URLToOpen is a URL the core asks the UI to open.
	URLToOpen = editor.URLToOpen
	// OpenURLResult is how opening a URLToOpen went.
	OpenURLResult = editor.OpenURLResult
	// RemoteSessionError is the Err of an OpenURLResult when the UI did not try.
	RemoteSessionError = editor.RemoteSessionError
)

// The sizes and places on the screen that the UI and the core tell each other.
type (
	// Sizes is how big the screen and the editor's panes are, in cells.
	Sizes = editor.Sizes
	// Layout is what the UI shows of the regions it lays out.
	Layout = editor.Layout
	// ResizeTarget is a border the user drags or moves with the keys.
	ResizeTarget = editor.ResizeTarget
	// Room is the room a UI has for the parts of the screen, in cells.
	Room = editor.Room
	// PaneRoom is the room a UI has for one pane of the editor, in cells.
	PaneRoom = editor.PaneRoom
	// Pane is one pane of the editor: a diff has two, side by side.
	Pane = editor.Pane
	// PaneImage is the image a Pane shows.
	PaneImage = editor.PaneImage
	// RowRange is the display rows [From, To) of a text.
	RowRange = editor.RowRange
	// DiffGeom is where the parts of a diff view sit on screen, in cells.
	DiffGeom = editor.DiffGeom
	// DiffView is the comparison of a tab's text with its base.
	DiffView = editor.DiffView
	// Resting is where a pointer with no button held is.
	Resting = editor.Resting
	// PointerAct is what the pointer did.
	PointerAct = editor.PointerAct
	// OverHover is what of the hover popup the pointer is on.
	OverHover = editor.OverHover
	// OverPreview is where the pointer is in the Markdown preview.
	OverPreview = editor.OverPreview
)

// Event is something that happened outside the input, which the UI hands to the
// core.
type Event = editor.Event

// The events.
type (
	AutoSaveDue      = editor.AutoSaveDue
	ChangesLoadedMsg = editor.ChangesLoadedMsg
	CompletionMsg    = editor.CompletionMsg
	CtlCall          = editor.CtlCall
	HoldScrollTick   = editor.HoldScrollTick
	HoverDwell       = editor.HoverDwell
	HoverMsg         = editor.HoverMsg
	KeyReleased      = editor.KeyReleased
	LspEventMsg      = editor.LspEventMsg
	MdImageDoneMsg   = editor.MdImageDoneMsg
	MermaidDoneMsg   = editor.MermaidDoneMsg
	MermaidStartMsg  = editor.MermaidStartMsg
	PrCheckedOutMsg  = editor.PrCheckedOutMsg
	PrFoundMsg       = editor.PrFoundMsg
	ReleasesReported = editor.ReleasesReported
	RestartReported  = editor.RestartReported
	TitleCopiedFade  = editor.TitleCopiedFade
)

// Effect is what the core asks its UI to do.
type Effect = editor.Effect

// The effects.
type (
	ReplyCtl   = editor.ReplyCtl
	ReplyIDE   = editor.ReplyIDE
	Run        = editor.Run
	RunLSP     = editor.RunLSP
	RunSearch  = editor.RunSearch
	StartTimer = editor.StartTimer
	WaitLSP    = editor.WaitLSP
)

// CtlAnswer is the answer to a CtlCall.
type CtlAnswer = editor.CtlAnswer

// The kinds of a Tab.
const (
	TabText  = editor.TabText
	TabImage = editor.TabImage
)

// The parts of the screen that take the keys.
const (
	FocusEditor   = editor.FocusEditor
	FocusExplorer = editor.FocusExplorer
	FocusTerminal = editor.FocusTerminal
	FocusChanges  = editor.FocusChanges
)

// The borders the user moves.
const (
	ResizeNone     = editor.ResizeNone
	ResizeExplorer = editor.ResizeExplorer
	ResizeSide     = editor.ResizeSide
	ResizeTerm     = editor.ResizeTerm
	ResizeDiff     = editor.ResizeDiff
	ResizePreview  = editor.ResizePreview
)

// The kinds of a Pane.
const (
	KindDiff    = editor.KindDiff
	KindImage   = editor.KindImage
	KindPreview = editor.KindPreview
)

// What the title row of a pane shows and does when it is clicked.
const (
	GlyphCopy     = editor.GlyphCopy
	GlyphCopied   = editor.GlyphCopied
	PressCopyPath = editor.PressCopyPath
	PressSplit    = editor.PressSplit
)

// The sizes and times the UIs share with the core.
const (
	// LspTimeout is how long a RunLSP may take.
	LspTimeout = editor.LspTimeout
	// HscrollWheel is how many columns one horizontal wheel notch scrolls.
	HscrollWheel = editor.HscrollWheel
	// MinSideSectionH is the least height of a section of the diff mode sidebar.
	MinSideSectionH = editor.MinSideSectionH
	// MinSplitW is the narrowest editor area that is split.
	MinSplitW = editor.MinSplitW
	// TreeFiles is the file tree, as one of the lists of the sidebar.
	TreeFiles = editor.TreeFiles
)

// New creates the core rooted at dir, optionally opening file (editor.New).
func New(p Port, dir, file string, b Build) (*State, error) { return editor.New(p, dir, file, b) }

// NewSingle creates the core that edits only file (editor.NewSingle).
func NewSingle(p Port, file string, b Build) (*State, error) { return editor.NewSingle(p, file, b) }

// NewField creates the core as a field of another App (editor.NewField).
func NewField(p Port, h FieldHost, name string, b Build) (*State, error) {
	return editor.NewField(p, h, name, b)
}

// NewTab is a text tab holding b.
func NewTab(b *buffer.Buffer) *Tab { return editor.NewTab(b) }

// NewImageTab is a tab that shows the image v.
func NewImageTab(v *picture.View) *Tab { return editor.NewImageTab(v) }

// ControlHandler hands the requests of the control socket to a running UI through
// send (editor.ControlHandler).
func ControlHandler(send func(any), text func(msg.Msg) string) ctl.Handler {
	return editor.ControlHandler(send, text)
}

// IDEHandler hands the calls of the IDE server to a running UI through send
// (editor.IDEHandler).
func IDEHandler(send func(msg any)) ide.Handler { return editor.IDEHandler(send) }

// StartIDE starts the IDE server for the workspace folder root, answering through
// h.
func StartIDE(root string, h func(ctx context.Context, tool string, args json.RawMessage) ([]ide.Content, error)) (*ide.Server, error) {
	return editor.StartIDE(root, h)
}

// IDEEnvKeys are the environment variables that point a Claude Code at the IDE
// server.
func IDEEnvKeys() []string { return editor.IDEEnvKeys() }

// ReachEnv is the environment ("NAME=value") that lets the programs of a terminal
// beside the editor reach it.
func ReachEnv() []string { return editor.ReachEnv() }

// LoadChanges lists the files changed against base (editor.LoadChanges).
func LoadChanges(gen int, root, base string, pr *prdata.Info) Event {
	return editor.LoadChanges(gen, root, base, pr)
}

// LoadSides lists the files changed from base to right (editor.LoadSides).
func LoadSides(gen int, root, base, right string, pr *prdata.Info) Event {
	return editor.LoadSides(gen, root, base, right, pr)
}

// WatchTimer schedules the next look at the files on disk.
func WatchTimer() Effect { return editor.WatchTimer() }

// BuildTextPane makes the Pane of the text of t as it is now
// (editor.BuildTextPane).
func BuildTextPane(t *Tab, w, h int, o editor.PaneOpts) Pane { return editor.BuildTextPane(t, w, h, o) }

// TextImages are the images of a Markdown document as the images on its text.
func TextImages(images []markdown.PreviewImage) []view.Image { return editor.TextImages(images) }

// ColsOf is spans as the column ranges of a PaneLine.
func ColsOf(spans []diff.Span) []textline.Cols { return editor.ColsOf(spans) }

// GutterWidth is the width of the line number gutter for b.
func GutterWidth(b *buffer.Buffer) int { return editor.GutterWidth(b) }

// GutterWidthFor is the width of the line number gutter for a file of total lines.
func GutterWidthFor(total int) int { return editor.GutterWidthFor(total) }

// MaxScrollRow is the last first row of a view h rows high over n lines.
func MaxScrollRow(n, h int) int { return editor.MaxScrollRow(n, h) }

// ResizeExitKey reports whether key leaves the resize mode.
func ResizeExitKey(key string) bool { return editor.ResizeExitKey(key) }

// KeyName is how a list shows key: "ctrl+d" is "Ctrl+D".
func KeyName(key string) string { return editor.KeyName(key) }

// KeyTableLabels is the key of every label and heading in the tables of the keys.
func KeyTableLabels() []string { return editor.KeyTableLabels() }

// DiagColor is the color of a diagnostic of severity sev.
func DiagColor(sev int) string { return editor.DiagColor(sev) }

// FirstLine is s up to its first line break.
func FirstLine(s string) string { return editor.FirstLine(s) }

// Clamp is v kept within [lo, hi].
func Clamp(v, lo, hi int) int { return editor.Clamp(v, lo, hi) }

// EnsureCursorVisible adjusts the scrolling of b so the cursor is on screen.
func EnsureCursorVisible(b *buffer.Buffer, w, h int) { editor.EnsureCursorVisible(b, w, h) }

// SetIDEEnv makes a Claude Code started from this process connect to the IDE
// server on port.
func SetIDEEnv(port int) { editor.SetIDEEnv(port) }

// LimitImageCells sets the largest number of rows or columns an image may span.
func LimitImageCells(n int) { editor.LimitImageCells(n) }

// UpdateCellSize records the cell size in pixels the UI's terminal reports.
func UpdateCellSize(w, h int) { editor.UpdateCellSize(w, h) }

// ActivateTheme makes t the theme core reads.
func ActivateTheme(t *theme.Theme) { editor.ActivateTheme(t) }

// NarrowAmbiguous has the characters of ambiguous width measured as one cell.
func NarrowAmbiguous() { editor.NarrowAmbiguous() }
