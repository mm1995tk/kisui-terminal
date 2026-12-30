package state

import (
	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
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
	a.fitPane(a.Cur(), r.Main)
	if r.Split {
		a.fitPane(a.desk.Other(), r.Other)
	}
	if !r.Whole { // a UI that scrolls by itself keeps these where they are
		if !a.FocusIn(regions.FocusEditor) {
			a.keepCursorIn(a.Cur(), r.Main)
		}
		if r.Split {
			a.keepCursorIn(a.desk.Other(), r.Other)
		}
	}
	if t := a.CurText(); t != nil {
		v := a.sight(t)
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
		Head: shape.HeadBars(a.desk.Diff(), a.repo.Branch),
		Side: a.sideView(r),
		Main: a.mainView(r),
		Foot: a.footBars(),
	}
}

func (a *State) mainView(r frame.Room) view.View {
	cur := a.PaneView(a.Cur(), r.Main, true)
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
	focused := current && a.FocusIn(regions.FocusEditor)
	switch {
	case t == nil:
		return shape.Welcome(r)
	case t.Kind() == desk.TabImage:
		return a.imageView(t, r, current)
	}
	if dv := a.DiffOf(t); dv != nil {
		return a.diffView(t, dv, r, focused)
	}
	head := shape.TitleBar(a.TitleOf(t), current, a.cfg.Editor.FileIcons)
	switch t.Preview().Mode() {
	case markdown.PreviewFull:
		return a.previewView(t, r, head)
	case markdown.PreviewSplit:
		return view.Split{
			Head:   head,
			Border: view.BorderPreview,
			First:  a.textView(t, r, focused, view.NoBar()),
			Second: a.previewView(t, r, view.NoBar()),
			Active: 0,
		}
	case markdown.PreviewOff:
		// handled after the switch
	}
	return a.textView(t, r, focused, head)
}

// editOf is what o and p say of the cursors, the selections and the line
// numbers of a pane of text, which is that of t.
func (a *State) editOf(t *desk.Tab, p Pane, o EditorOpts, lit bool) *view.Edit {
	sel := make([]view.Range, len(p.Selections))
	for i, s := range p.Selections {
		sel[i] = view.Range(s)
	}
	found := a.foundIn(t, p.Lines)
	edit := view.Edit{
		CurLine:    p.CurLine,
		Lit:        lit,
		Cursors:    p.Cursors,
		Selections: withoutFound(sel, found),
		Cursor:     o.Cursor,
		Focused:    o.Focused,
		Relative:   o.Relative,
		Numbers:    p.Viewport.Total,
		Found:      found,
	}
	return &edit
}

// textView is the text of t with nothing beside it.
func (a *State) textView(t *desk.Tab, r frame.PaneRoom, focused bool, head view.Bar) view.Text {
	o := a.EditorOpts(t, focused)
	total, top := desk.BarRows(t, a.hang(t)) // with the rows that hang under the lines
	hold := r.Hold.OrView(top, r.Rows, total)
	p := buildTextPane(t, r.Cols, r.Rows, o.PaneOpts, hold)
	vw := p.Viewport
	vw.Top, vw.Total = top, total
	return view.Text{
		ID:     p.ID,
		Head:   head,
		View:   vw,
		From:   hold.From,
		Lines:  p.Lines,
		Edit:   a.editOf(t, p, o, true),
		Side:   view.SideNone,
		Dim:    false,
		Images: nil,
		Bar:    shape.ScrollOf(vw, nil, false),
		Start:  nil,
	}
}

// diffView is the diff of t: the base and the file side by side, or one text
// with the deleted lines among the others.
func (a *State) diffView(t *desk.Tab, dv *desk.DiffView, r frame.PaneRoom, focused bool) view.View {
	o := a.EditorOpts(t, focused)
	hold := r.Hold.OrView(dv.Start(t.Buf.ScrollRow), r.Diff.H, len(dv.Rows()))
	panes := a.buildDiffPanes(t, dv, r.Diff, o.PaneOpts, hold)
	onLeft := a.desk.DiffLeft(t) != nil
	marked := a.CommentMark(t)
	side := func(p Pane, left bool, head view.Bar) view.Text {
		so, of := o, t
		if left {
			of = dv.Left
		}
		so.Focused = o.Focused && left == onLeft // the cursor is on one side only
		vw := p.Viewport
		vw.Top, vw.Total = p.Diff.Top, p.Diff.Rows
		if marked != nil {
			for i := range p.Lines {
				if marked(hold.From+i, left) && !p.Lines[i].Blank {
					p.Lines[i].Marks = append(p.Lines[i].Marks, style.Mark{Kind: style.MarkThread, Style: style.StyleGitRenamed})
				}
			}
		}
		var bar *view.Scroll
		if !left {
			bar = shape.ScrollOf(vw, p.Diff.Hunks, p.Dim)
		}
		return view.Text{
			ID:     p.ID,
			Head:   head,
			View:   vw,
			From:   hold.From,
			Lines:  p.Lines,
			Edit:   a.editOf(of, p, so, left == onLeft),
			Side:   p.Diff.Side,
			Dim:    p.Dim,
			Images: nil,
			Bar:    bar,
			Start:  nil,
		}
	}
	cur := panes[len(panes)-1]
	head := shape.DiffBar(cur.Title, dv.Single(), a.desk.Diff().Split(), cur.Dim, a.cfg.Editor.FileIcons)
	if len(panes) == 1 {
		return side(cur, false, head)
	}
	active := 1
	if onLeft {
		active = 0
	}
	return view.Split{
		Head:   head,
		Border: view.BorderDiff,
		First:  side(panes[0], true, view.NoBar()),
		Second: side(cur, false, view.NoBar()),
		Active: active,
	}
}

// previewView is the Markdown preview of t.
func (a *State) previewView(t *desk.Tab, r frame.PaneRoom, head view.Bar) view.Text {
	p := a.BuildPreviewPane(t, r.PreviewCols, r.Rows)
	from, rows := p.Viewport.Top, *p.Preview
	if h := r.HoldPreview; h.From < h.To {
		h = h.OrView(0, 0, p.Viewport.Total)
		from, rows = h.From, a.desk.Previews().Part(a.mdShown(t, r.PreviewCols), h.From, h.To)
	}
	return view.Text{
		ID:     p.ID,
		Head:   head,
		View:   p.Viewport,
		From:   from,
		Lines:  shape.PlainLines(rows.Lines),
		Edit:   nil,
		Side:   view.SideNone,
		Dim:    false,
		Images: shape.TextImages(rows.Images),
		Bar:    shape.ScrollOf(p.Viewport, nil, false),
		Start:  nil,
	}
}

// imageView is the image tab t: a line that says what the image is, and the
// image under it.
func (a *State) imageView(t *desk.Tab, r frame.PaneRoom, current bool) view.Text {
	p := a.BuildImagePane(t, r.Cols, r.Rows)
	lines := []textline.Line{textline.Plain(0, []style.Span{view.Say(ansi.Truncate("  "+shape.Say(p.Caption), r.Cols, "…"), style.StyleLineNo)})}
	var images []view.Image
	if im := p.Image; im != nil && r.Rows > 1 {
		images = []view.Image{{Row: 1, Rows: r.Rows - 1, Col: 0, Blob: im.Blob, W: im.Width, H: im.Height}}
	}
	for i := 1; i < r.Rows; i++ {
		lines = append(lines, textline.Plain(i, nil))
	}
	return view.Text{
		ID:     p.ID,
		Head:   shape.TitleBar(a.TitleOf(t), current, a.cfg.Editor.FileIcons),
		View:   p.Viewport,
		From:   0,
		Lines:  lines,
		Edit:   nil,
		Side:   view.SideNone,
		Dim:    false,
		Images: images,
		Bar:    nil,
		Start:  nil,
	}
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
