package core

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/lsp"
	"github.com/mm1995tk/shijimi-editor/core/internal/widget"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// coreq.go is what the front end's pointer, layout, terminal and multiplexer
// code asks of Core, and the few things it tells it.

// FindShown reports whether the find bar is open.
func (a *Core) FindShown() bool { return a.Find.Open }

// CmdlineOpen reports whether the bottom command line is open.
func (a *Core) CmdlineOpen() bool { return a.Cmd.Open }

// SingleFile reports whether this is the single file editor.
func (a *Core) SingleFile() bool { return a.single }

// FocusIs reports whether region f has the keys (FocusIn is the other
// question: whether a floating window is over it).
func (a *Core) FocusIs(f Focus) bool { return a.Focus == f }

// FollowCursor makes the next frame scroll to the cursor.
func (a *Core) FollowCursor() { a.Follow = true }

// ProposalCount is the number of agent changes waiting for the user.
func (a *Core) ProposalCount() int { return a.ide.props.Len() }

// LspEvents is where the language servers send what they have to say.
func (a *Core) LspEvents() <-chan lsp.Event { return a.Lsp.events }

// Settings is the configuration.
func (a *Core) Settings() *config.Config { return a.Cfg }

// RootDir is the directory the editor was opened on.
func (a *Core) RootDir() string { return a.Root }

// ClearMsg clears the message on the status line.
func (a *Core) ClearMsg() { a.Status.Msg = msg.Msg{Key: "", Args: nil} }

// CloseCompletion closes the completion popup.
func (a *Core) CloseCompletion() { a.Comp = nil }

// CmdlineCaretCols is how far into the command line (its prefix and the text
// before the cursor) the cursor is, in cells.
func (a *Core) CmdlineCaretCols() int {
	v := []rune(a.Cmd.input.Value())
	pos := Clamp(a.Cmd.input.Position(), 0, len(v))
	return ansi.StringWidth(a.text(a.cmdPrefix())) + ansi.StringWidth(string(v[:pos]))
}

// PaletteCaretCols is how far into the palette's box (its label, then the
// query) the cursor is, in cells.
func (a *Core) PaletteCaretCols() int {
	return ansi.StringWidth(a.Pal.label()) + a.Pal.Input.Caret()
}

// FindCaretCols is how far into the find bar (its label, then the query) the
// cursor is, in cells.
func (a *Core) FindCaretCols() int {
	return ansi.StringWidth(a.text(FindLabel())) + a.Find.Input.Caret()
}

// OpenCard is the review thread shown like a hover, or nil.
func (a *Core) OpenCard() *PrCard { return a.Card }

// OpenComposer is the review comment editor, or nil.
func (a *Core) OpenComposer() *composer { return a.Composer }

// ComposerArea is the text area of the comment editor (a copy to draw).
func (a *Core) ComposerArea() *widget.TextArea { return a.Composer.Ta }

// OtherPane is the side (0 = left) the pane that is not focused is on.
func (a *Core) OtherPane() int { return 1 - a.Panes.Pane }

// IsDragging reports whether a drag with the pointer is going on in the
// editor or the file tree; SetDragging starts and ends one.
func (a *Core) IsDragging() bool { return a.dragging }

// SetDragging starts or ends a drag in the editor or the file tree.
func (a *Core) SetDragging(on bool) { a.dragging = on }

// FindField is the input of the find bar.
func (a *Core) FindField() *widget.InputField { return &a.Find.Input }

// CmdField is the input of the command line.
func (a *Core) CmdField() *widget.InputField { return &a.Cmd.input }

// HoverContent is the text of the open hover popup.
func (a *Core) HoverContent() string { return a.Hover.Text }

// HoverTop is how far the hover popup is scrolled.
func (a *Core) HoverTop() int { return a.Hover.Scroll }

// SetHoverTop scrolls the hover popup to row n.
func (a *Core) SetHoverTop(n int) { a.Hover.Scroll = n }

// SearchWindow is the state of the search window.
func (a *Core) SearchWindow() *SearchPanel { return a.Search }

// ContextPreview is the context preview that is open (nil when none is).
func (a *Core) ContextPreview() *CtxPreview { return a.Ctx }
