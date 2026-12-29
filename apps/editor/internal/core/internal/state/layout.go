package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Layout is what the UI shows of the regions it lays out, as far as the core
// needs to know: whether the sidebar and the terminal panel are open, and
// the shares the user dragged the borders to. The UI owns
// them (a GUI keeps its own) and hands the core a Layout whenever
// one changes. The core asks for a change through the Port (ShowSide, ...) and
// reads the last Layout it was given.
type Layout struct {
	SideShown, TermShown bool
	// ExplorerShare is the file tree's share of the diff mode sidebar in
	// percent (0 = automatic).
	ExplorerShare int
	// ResizeMode is whether the keys move the borders.
	ResizeMode bool
	// TermInPane is whether the terminal is not a panel of the UI but a pane
	// of something outside it (kisui-terminal). The core then leaves
	// showing, focusing and hiding it to the UI: it says TermToggle, ShowTerm,
	// TermRun and TermPaste, and keeps neither TermShown nor the terminal focus.
	TermInPane bool
}

// ResizeTarget is a border the user drags or moves with the keys.
type ResizeTarget int

const (
	ResizeNone ResizeTarget = iota
	ResizeSide
	ResizeTerm
	ResizePreview
	ResizeDiff
	ResizeExplorer
)

// SetLayout takes the layout the UI gave.
func (a *State) SetLayout(l Layout) { a.layout = l }

// SideShown reports whether the sidebar is on screen.
func (a *State) SideShown() bool { return a.layout.SideShown }

// TermShown reports whether the terminal panel is on screen.
func (a *State) TermShown() bool { return a.layout.TermShown }

// TermInPane reports whether the UI's terminal is a pane outside the UI.
func (a *State) TermInPane() bool { return a.layout.TermInPane }

// ExplorerShare is the file tree's share of the diff mode sidebar in percent
// (0 = automatic).
func (a *State) ExplorerShare() int { return a.layout.ExplorerShare }

// InResizeMode reports whether the keys move the borders.
func (a *State) InResizeMode() bool { return a.layout.ResizeMode }

// SetSide shows or hides the sidebar. The core goes on as if it were done;
// the UI's Layout confirms it.
func (a *State) SetSide(on bool) { a.layout.SideShown = on; a.out.ui.ShowSide(on) }

// SetTerm shows or hides the terminal panel.
func (a *State) SetTerm(on bool) { a.layout.TermShown = on; a.out.ui.ShowTerm(on) }

// DragBorder starts a drag of the border r with the pointer.
func (a *State) DragBorder(r ResizeTarget) { a.out.ui.DragBorder(r) }

// StartResize starts moving the borders with the keys.
func (a *State) StartResize() []Effect {
	a.CloseCompletion()
	a.lspUI.Hover.Close()
	a.layout.ResizeMode = true
	a.status.Info(msg.T(dict.Dict.ResizeHint))
	a.out.ui.StartResize()
	return nil
}

// ResetPanes puts the borders back where they start.
func (a *State) ResetPanes() {
	a.layout.ExplorerShare = 0
	a.out.ui.ResetPanes()
}

// EditorBorder is the border inside the pane with the focus: the one between the
// sides of a diff or the one beside the Markdown preview.
func (a *State) EditorBorder() ResizeTarget {
	switch t := a.CurText(); {
	case t == nil:
	case a.DiffFileOf(t) != nil:
		if a.SplitShown() {
			return ResizeDiff
		}
	case t.Md.Mode == markdown.PreviewSplit:
		return ResizePreview
	}
	return ResizeNone
}

// BorderAcross is the border that ← and → move in the resize mode: the one beside
// what has the keys.
func (a *State) BorderAcross() ResizeTarget {
	if a.focus == FocusEditor {
		if b := a.EditorBorder(); b != ResizeNone {
			return b
		}
	}
	return ResizeSide
}

// ResizeExitKey reports whether key leaves the resize mode. The core leaves it
// itself on these keys, as the UI may not push a Layout back (a GUI keeps its
// borders to itself); the UI still gets the key to stop its own drawing.
func ResizeExitKey(key string) bool {
	switch key {
	case "esc", "enter", "q", "alt+r":
		return true
	}
	return false
}

// ToggleTerm shows or hides the terminal panel and moves the focus with it.
func (a *State) ToggleTerm() []Effect {
	if a.single {
		return nil
	}
	if a.TermInPane() {
		a.out.ui.TermToggle()
		return nil
	}
	if a.TermShown() && a.focus == FocusTerminal {
		a.SetTerm(false)
		return a.SetFocus(FocusEditor)
	}
	a.SetTerm(true)
	return a.SetFocus(FocusTerminal)
}
