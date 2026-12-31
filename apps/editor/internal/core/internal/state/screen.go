package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// screen.go puts the shapes the UIs draw (package shape) together: the panes of the
// editor here, the side bar in sidebar.go and what is over them in popups.go. A UI
// draws the shapes and knows no feature.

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
			a.keepCursorIn(a.desk.Cur(), r.Main)
		}
		if r.Split {
			a.keepCursorIn(a.desk.Other(), r.Other)
		}
	}
	if t := a.desk.CurText(); t != nil {
		v := a.texts().Sight(t)
		v.Sizes.TextCols, v.Sizes.EditRows = r.Main.Cols, r.Main.Rows
		a.desk.Fit(t, v)
	}
	if !r.Whole && a.regions.Layout().SideShown {
		a.fitSide(r.SideRows)
	}
	a.fitPopups(r)
}

// fitPane makes the diff and the preview of t for the pane it is in.
func (a *State) fitPane(t *desk.Tab, r frame.PaneRoom) {
	if !t.IsText() {
		return
	}
	a.DiffFor(t)
	if r.PreviewCols > 0 {
		a.FitPreview(t, r.PreviewCols)
	}
}

// keepCursorIn scrolls t, which is not being edited, to its cursor: the width of its
// pane can have changed under it.
func (a *State) keepCursorIn(t *desk.Tab, r frame.PaneRoom) {
	if t.IsText() && !a.desk.FullPreview(t) {
		desk.ShowCursor(t.Buf, r.Cols, r.Rows)
	}
}

// Screen is what is on the screen now, except the popups over it and the
// terminal panel, which is the UI's own.
func (a *State) Screen(r frame.Room) view.Screen {
	return view.Screen{
		Head: shape.HeadBars(a.desk.Diff(), a.pulls.Branch()),
		Side: a.sideView(r),
		Main: a.mainView(r),
		Foot: a.footBars(),
	}
}

func (a *State) mainView(r frame.Room) view.View {
	cur := a.PaneView(a.desk.Cur(), r.Main, true)
	if !r.Split {
		return cur
	}
	other := a.PaneView(a.desk.Other(), r.Other, false)
	if a.desk.PaneSide() == 0 {
		return view.Split{Head: view.NoBar(), Border: view.BorderPanes, First: cur, Second: other, Active: 0}
	}
	return view.Split{Head: view.NoBar(), Border: view.BorderPanes, First: other, Second: cur, Active: 1}
}

// PaneView is what the pane of t shows in the room r: the file, its diff, its
// Markdown preview, an image, or the first screen when no file is open.
// current says whether it is the pane the editor is in.
func (a *State) PaneView(t *desk.Tab, r frame.PaneRoom, current bool) view.View {
	focused := current && a.focusIn(regions.FocusEditor)
	switch {
	case t == nil:
		return shape.Welcome(r)
	case t.Kind() == desk.TabImage:
		return shape.Image(t.Image(), r, shape.TitleBar(a.TitleOf(t), current, a.cfg.Editor.FileIcons))
	}
	if dv := a.DiffOf(t); dv != nil {
		return a.DiffSource(t, dv).Shown(a.look(focused), r, a.cfg.Editor.FileIcons)
	}
	head := shape.TitleBar(a.TitleOf(t), current, a.cfg.Editor.FileIcons)
	switch t.Preview().Mode() {
	case markdown.PreviewFull:
		return a.previewView(t, r, head)
	case markdown.PreviewSplit:
		return view.Split{
			Head:   head,
			Border: view.BorderPreview,
			First:  shape.Text(a.TextSource(t), a.look(focused), r, view.NoBar()),
			Second: a.previewView(t, r, view.NoBar()),
			Active: 0,
		}
	case markdown.PreviewOff:
		// handled after the switch
	}
	return shape.Text(a.TextSource(t), a.look(focused), r, head)
}

// previewView is the Markdown preview of t.
func (a *State) previewView(t *desk.Tab, r frame.PaneRoom, head view.Bar) view.Text {
	p := a.BuildPreviewPane(t, r.PreviewCols, r.Rows)
	from, rows := p.Viewport.Top, *p.Preview
	if h := r.HoldPreview; h.From < h.To {
		h = h.OrView(0, 0, p.Viewport.Total)
		from, rows = h.From, a.desk.Previews().Part(a.mdShown(t, r.PreviewCols), h.From, h.To)
	}
	return shape.Preview(p, from, rows, head)
}

// footBars is what is below everything: the keys of diff mode, and the status
// line.
func (a *State) footBars() []view.Bar {
	var bars []view.Bar
	if a.desk.Diff().On() {
		bars = append(bars, view.Caption(style.StyleSideBg, view.Say(shape.Say(a.diffKeys().Help()), style.StyleDim)))
	}
	return append(bars, shape.StatusBar(a.StatusOf(), a.ask.Current()))
}
