package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// SetLayout takes the layout the UI gave.
func (a *State) SetLayout(l frame.Layout) { a.regions.LaidOut(l) }

// SetSide shows or hides the sidebar. The core goes on as if it were done;
// the UI's Layout confirms it.
func (a *State) SetSide(on bool) { a.regions.ShowSide(on); a.out.ui.ShowSide(on) }

// SetTerm shows or hides the terminal panel.
func (a *State) SetTerm(on bool) { a.regions.ShowTerm(on); a.out.ui.ShowTerm(on) }

// DragBorder starts a drag of the border r with the pointer.
func (a *State) DragBorder(r frame.ResizeTarget) { a.out.ui.DragBorder(r) }

// StartResize starts moving the borders with the keys.
func (a *State) StartResize() []Effect {
	a.CloseCompletion()
	a.lang.Popups().Hover().Close()
	a.regions.StartResize()
	a.status.Info(msg.T(dict.Dict.ResizeHint))
	a.out.ui.StartResize()
	return nil
}

// ResetPanes puts the borders back where they start.
func (a *State) ResetPanes() {
	a.regions.ResetShares()
	a.out.ui.ResetPanes()
}

// editorBorder is the border inside the pane with the focus: the one between the
// sides of a diff or the one beside the Markdown preview.
func (a *State) editorBorder() frame.ResizeTarget {
	switch t := a.desk.CurText(); {
	case t == nil:
	case a.desk.DiffFileOf(t) != nil:
		if a.splitShown() {
			return frame.ResizeDiff
		}
	case t.Preview().Mode() == markdown.PreviewSplit:
		return frame.ResizePreview
	}
	return frame.ResizeNone
}

// borderAcross is the border that ← and → move in the resize mode: the one beside
// what has the keys.
func (a *State) borderAcross() frame.ResizeTarget {
	if a.regions.Focus() == regions.FocusEditor {
		if b := a.editorBorder(); b != frame.ResizeNone {
			return b
		}
	}
	return frame.ResizeSide
}

// ToggleTerm shows or hides the terminal panel and moves the focus with it.
func (a *State) ToggleTerm() []Effect {
	if a.single {
		return nil
	}
	if a.regions.Layout().TermInPane {
		a.out.ui.TermToggle()
		return nil
	}
	if a.regions.Layout().TermShown && a.regions.Focus() == regions.FocusTerminal {
		a.SetTerm(false)
		return a.SetFocus(regions.FocusEditor)
	}
	a.SetTerm(true)
	return a.SetFocus(regions.FocusTerminal)
}

// layoutOperations is the operations on the regions of the screen.
var layoutOperations = operations{
	"toggle_sidebar": quiet((*State).ToggleSide),
	"resize_window":  (*State).StartResize,
	"reset_sizes":    quiet((*State).ResetPanes),
}

// layoutCommand carries out the ":" command c, which is about the regions of the screen.
func (a *State) layoutCommand(c excmd.Layout) []Effect {
	switch c.Do {
	case excmd.Shell:
		return a.runInTerminal(c.Arg)
	case excmd.Preview:
		return a.TogglePreview()
	case excmd.Split:
		return a.SplitOpen()
	case excmd.Unsplit:
		a.deskDid(a.desk.Unsplit(true))
	case excmd.Tree:
		a.SetSide(true)
		return a.SetFocus(regions.FocusExplorer)
	}
	return nil
}

// runInTerminal runs command in the terminal, which it shows; "hide" hides it, and ""
// shows or hides it.
func (a *State) runInTerminal(command string) []Effect {
	if command == "" {
		return a.ToggleTerm()
	}
	if !a.regions.Layout().TermInPane {
		a.SetTerm(true)
		a.SetFocus(regions.FocusTerminal)
	} else if command == "hide" {
		a.out.ui.ShowTerm(false)
		return nil
	}
	a.out.ui.TermRun(command)
	return nil
}
