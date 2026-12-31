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

// DragBorder starts a drag of the border r with the pointer.
func (a *State) DragBorder(r frame.ResizeTarget) { a.out.ui.DragBorder(r) }

// StartResize starts moving the borders with the keys.
func (a *State) StartResize() []Effect {
	a.lang.Popups().CloseCompletion()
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
		if a.desk.Diff().SplitShown(a.desk.DiffFileOf(t)) {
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

// layoutOperations is the operations on the regions of the screen.
var layoutOperations = operations{
	"toggle_sidebar": quiet(func(a *State) { a.stage().ToggleSide() }),
	"resize_window":  (*State).StartResize,
	"reset_sizes":    quiet((*State).ResetPanes),
}

// layoutCommand carries out the ":" command c, which is about the regions of the screen.
func (a *State) layoutCommand(c excmd.Layout) []Effect {
	switch c.Do {
	case excmd.Shell:
		a.stage().Run(c.Arg)
	case excmd.Preview:
		return a.TogglePreview()
	case excmd.Split:
		return a.TwoPanes().Split()
	case excmd.Unsplit:
		a.files().Did(a.desk.Unsplit(true))
	case excmd.Tree:
		a.stage().ToSide(regions.FocusExplorer)
	}
	return nil
}
