package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Regions is how the screen is divided: the sizes and the layout that the UI gives, and
// the borders that the person moves. Which region has the keys and is shown is stage.Stage.
type Regions struct {
	state  *regions.State
	desk   *desk.State
	popups *lspui.State
	status *statusline.State
	ui     event.PanesPort
}

// Regions is how the screen is divided.
func (a *State) Regions() Regions {
	return Regions{state: &a.regions, desk: &a.desk, popups: a.lang.Popups(), status: &a.status, ui: a.out.ui}
}

// SetSizes takes the sizes the UI gave. A new screen size makes the scroll
// follow the cursor again.
func (r Regions) SetSizes(s frame.Sizes) {
	if r.state.Resize(s) {
		r.desk.Follow()
	}
}

// SetLayout takes the layout the UI gave.
func (r Regions) SetLayout(l frame.Layout) { r.state.LaidOut(l) }

// StartResize starts moving the borders with the keys.
func (r Regions) StartResize() []event.Effect {
	r.popups.CloseCompletion()
	r.popups.Hover().Close()
	r.state.StartResize()
	r.status.Info(msg.T(dict.Dict.ResizeHint))
	r.ui.StartResize()
	return nil
}

// resizeKey is a key of the resize mode: the front end moves the border.
func (r Regions) resizeKey(key string) {
	if r.state.ResizeKey(key) {
		r.status.Clear()
	} else {
		r.status.Info(msg.T(dict.Dict.ResizeHint))
	}
	r.ui.ResizeKey(key)
}

// ResetSizes puts the borders back where they start.
func (r Regions) ResetSizes() {
	r.state.ResetShares()
	r.ui.ResetPanes()
}

// editorBorder is the border inside the pane with the focus: the one between the
// sides of a diff or the one beside the Markdown preview.
func (r Regions) editorBorder() frame.ResizeTarget {
	switch t := r.desk.CurText(); {
	case t == nil:
	case r.desk.DiffFileOf(t) != nil:
		if r.desk.Diff().SplitShown(r.desk.DiffFileOf(t)) {
			return frame.ResizeDiff
		}
	case t.Preview().Mode() == markdown.PreviewSplit:
		return frame.ResizePreview
	}
	return frame.ResizeNone
}

// borderAcross is the border that ← and → move in the resize mode: the one beside
// what has the keys.
func (r Regions) borderAcross() frame.ResizeTarget {
	if r.state.Focus() == regions.FocusEditor {
		if b := r.editorBorder(); b != frame.ResizeNone {
			return b
		}
	}
	return frame.ResizeSide
}

// layoutOperations is the operations on the regions of the screen.
var layoutOperations = operations{
	"toggle_sidebar": quiet(func(a *State) { a.stage().ToggleSide() }),
	"resize_window":  func(a *State) []event.Effect { return a.Regions().StartResize() },
	"reset_sizes":    quiet(func(a *State) { a.Regions().ResetSizes() }),
}

// layoutCommand carries out the ":" command c, which is about the regions of the screen.
func (a *State) layoutCommand(c excmd.Layout) []event.Effect {
	switch c.Do {
	case excmd.Shell:
		a.stage().Run(c.Arg)
	case excmd.Preview:
		return a.Preview().Toggle()
	case excmd.Split:
		return a.TwoPanes().Split()
	case excmd.Unsplit:
		a.files().Did(a.desk.Unsplit(true))
	case excmd.Tree:
		a.stage().ToSide(regions.FocusExplorer)
	}
	return nil
}
