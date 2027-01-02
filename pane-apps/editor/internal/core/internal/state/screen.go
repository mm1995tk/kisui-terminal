package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// screen.go is what a UI draws in a frame, but for what is over the panes (popups.go): Fit
// brings the state up to date for it, and Screen puts the parts that package scene makes
// together. A UI draws the shapes and knows no feature.

// Fit brings what depends on the room r and on what is open up to date for the frame
// about to be drawn: the diffs and the Markdown previews of the panes, the scrolls,
// and the popups. A UI calls it once before Screen and Popups, which only read the
// state.
func (a *State) Fit(r frame.Room) {
	a.fitPane(a.desk.Cur(), r.Main)
	if r.Split {
		a.fitPane(a.desk.Other(), r.Other)
	}
	if !r.Whole { // a UI that scrolls by itself keeps these where they are
		if !a.focusIn(regions.FocusEditor) {
			keepCursorIn(&a.desk, a.desk.Cur(), r.Main)
		}
		if r.Split {
			keepCursorIn(&a.desk, a.desk.Other(), r.Other)
		}
	}
	if t := a.desk.CurText(); t != nil {
		v := a.texts().Sight(t)
		v.Sizes.TextCols, v.Sizes.EditRows = r.Main.Cols, r.Main.Rows
		a.desk.Fit(t, v)
	}
	if !r.Whole && a.regions.Layout().SideShown {
		a.SideBar().Fit(r.SideRows)
	}
	a.fitPopups(r)
}

// fitPane makes the diff and the preview of t for the pane it is in.
func (a *State) fitPane(t *desk.Tab, r frame.PaneRoom) {
	if !t.IsText() {
		return
	}
	a.DiffSides().DiffFor(t)
	if r.PreviewCols > 0 {
		a.PreviewText().Fit(t, r.PreviewCols)
	}
}

// keepCursorIn scrolls t, a tab of d that is not being edited, to its cursor: the width of its
// pane can have changed under it.
func keepCursorIn(d *desk.State, t *desk.Tab, r frame.PaneRoom) {
	if t.IsText() && !d.FullPreview(t) {
		desk.ShowCursor(t.Buf, r.Cols, r.Rows)
	}
}

// Screen is what is on the screen now, except the popups over it and the
// terminal panel, which is the UI's own.
func (a *State) Screen(r frame.Room) view.Screen {
	var side view.View // nil while it is not on screen
	if a.regions.Layout().SideShown {
		side = a.side().View(r)
	}
	return view.Screen{
		Head: shape.HeadBars(a.desk.Diff(), a.pulls.Branch()),
		Side: side,
		Main: a.Panes().Both(r, a.focusIn(regions.FocusEditor)),
		Foot: footBars(a.Diffs().Keys(a.Agents().MarkHint()), a.StatusOf(), a.ask.Current()),
	}
}

// footBars is what is below everything: the keys of diff mode, and the status line with
// the question q (nil: none).
func footBars(keys shape.DiffKeys, s shape.Status, q *ops.Question) []view.Bar {
	var bars []view.Bar
	if keys.Diff.On() {
		bars = append(bars, view.Caption(style.StyleSideBg, view.Say(shape.Say(keys.Help()), style.StyleDim)))
	}
	return append(bars, shape.StatusBar(s, q))
}
