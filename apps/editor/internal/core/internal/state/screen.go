package state

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// screen.go turns the state into the shapes the UIs draw (package view): the
// panes of the editor here, the rows above and below them in screenbars.go, the
// side bar in screenside.go and what is over them in popups.go. A UI draws the
// shapes and knows no feature.

// PaneRoom is the room a UI has for one pane of the editor, in cells.
type PaneRoom struct {
	Width       int      // the whole pane: the text, the scroll bar and the preview
	Cols        int      // the text with its line numbers; 0 while a full preview hides it
	Rows        int      // the rows of text
	PreviewCols int      // the text of the Markdown preview; 0 = none is shown
	Diff        DiffGeom // the parts of the diff view

	// Hold and HoldPreview are the rows of the text and of its preview to make,
	// for a UI that scrolls by itself and holds rows around those in view. With
	// none, the rows in view are made.
	Hold, HoldPreview RowRange
}

// RowRange is the display rows [From, To) of a text.
type RowRange struct{ From, To int }

// orView is r within the total rows of a text, or without any row, the rows in
// view: rows of them from top on.
func (r RowRange) orView(top, rows, total int) RowRange {
	if r.From >= r.To {
		return RowRange{From: top, To: top + rows}
	}
	from := Clamp(r.From, 0, total)
	return RowRange{From: from, To: Clamp(r.To, from, total)}
}

// Room is the room a UI has for the parts of the screen, in cells.
type Room struct {
	Main     PaneRoom // the pane with the focus
	Other    PaneRoom // the other one while the editor is split
	Split    bool     // the editor is wide enough for two panes and has them
	SideRows int      // the height of the side bar
	Whole    bool     // the trees have all their nodes, for a UI that scrolls them by itself
}

// Fit brings what depends on the room r and on what is open up to date for the frame
// about to be drawn: the diffs and the Markdown previews of the panes, the scrolls,
// and the popups. A UI calls it once before Screen and Popups, which only read the
// state.
func (a *State) Fit(r Room) {
	a.fitPane(a.Cur(), r.Main)
	if r.Split {
		a.fitPane(a.OtherTab(), r.Other)
	}
	if !r.Whole { // a UI that scrolls by itself keeps these where they are
		if !a.FocusIn(regions.FocusEditor) {
			a.keepCursorIn(a.Cur(), r.Main)
		}
		if r.Split {
			a.keepCursorIn(a.OtherTab(), r.Other)
		}
	}
	if t := a.CurText(); t != nil {
		a.fitCursor(t, r.Main.Cols, r.Main.Rows)
	}
	if !r.Whole && a.regions.Layout().SideShown {
		a.fitSide(r.SideRows)
	}
	a.fitPopups(r)
}

// fitPane makes the diff and the preview of t for the pane it is in.
func (a *State) fitPane(t *Tab, r PaneRoom) {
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
func (a *State) keepCursorIn(t *Tab, r PaneRoom) {
	if t.IsText() && !a.FullPreview(t) {
		EnsureCursorVisible(t.Buf, r.Cols, r.Rows)
	}
}

// Screen is what is on the screen now, except the popups over it and the
// terminal panel, which is the UI's own.
func (a *State) Screen(r Room) view.Screen {
	return view.Screen{
		Head: a.headBars(),
		Side: a.sideView(r),
		Main: a.mainView(r),
		Foot: a.footBars(),
	}
}

// say is m in the UI's language, with its control characters as signs.
func (a *State) say(m msg.Msg) string { return cells.Visible(m.String()) }

func (a *State) mainView(r Room) view.View {
	cur := a.PaneView(a.Cur(), r.Main, true)
	if !r.Split {
		return cur
	}
	other := a.PaneView(a.OtherTab(), r.Other, false)
	if a.tabs.Side() == 0 {
		return view.Split{Head: view.NoBar(), Border: view.BorderPanes, First: cur, Second: other, Active: 0}
	}
	return view.Split{Head: view.NoBar(), Border: view.BorderPanes, First: other, Second: cur, Active: 1}
}

// PaneView is what the pane of t shows in the room r: the file, its diff, its
// Markdown preview, an image, or the first screen when no file is open.
// current says whether it is the pane the editor is in.
func (a *State) PaneView(t *Tab, r PaneRoom, current bool) view.View {
	focused := current && a.FocusIn(regions.FocusEditor)
	switch {
	case t == nil:
		return a.welcomeView(r)
	case t.Kind() == TabImage:
		return a.imageView(t, r, current)
	}
	if dv := a.DiffOf(t); dv != nil {
		return a.diffView(t, dv, r, focused)
	}
	head := a.titleBar(a.TitleOf(t), current)
	switch t.Md.Mode {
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
func (a *State) editOf(t *Tab, p Pane, o EditorOpts, lit bool) *view.Edit {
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
func (a *State) textView(t *Tab, r PaneRoom, focused bool, head view.Bar) view.Text {
	o := a.EditorOpts(t, focused)
	total, top := a.TextBarRows(t) // with the rows that hang under the lines
	hold := r.Hold.orView(top, r.Rows, total)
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
		Bar:    scrollOf(vw, nil, false),
		Start:  nil,
	}
}

func scrollOf(vw style.Viewport, marks []view.Stripe, dim bool) *view.Scroll {
	s := view.Scroll{Total: vw.Total, Top: vw.Top, Rows: vw.Rows, Marks: marks, Dim: dim}
	return &s
}

// diffView is the diff of t: the base and the file side by side, or one text
// with the deleted lines among the others.
func (a *State) diffView(t *Tab, dv *DiffView, r PaneRoom, focused bool) view.View {
	o := a.EditorOpts(t, focused)
	hold := r.Hold.orView(dv.Start(t.Buf.ScrollRow), r.Diff.H, len(dv.Rows))
	panes := a.buildDiffPanes(t, dv, r.Diff, o.PaneOpts, hold)
	onLeft := a.DiffLeft(t) != nil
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
			bar = scrollOf(vw, p.Diff.Hunks, p.Dim)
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
	head := a.diffBar(cur.Title, dv, cur.Dim)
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
func (a *State) previewView(t *Tab, r PaneRoom, head view.Bar) view.Text {
	p := a.BuildPreviewPane(t, r.PreviewCols, r.Rows)
	from, rows := p.Viewport.Top, *p.Preview
	if h := r.HoldPreview; h.From < h.To {
		h = h.orView(0, 0, p.Viewport.Total)
		from, rows = h.From, a.previews.Part(a.mdShown(t, r.PreviewCols), h.From, h.To)
	}
	return view.Text{
		ID:     p.ID,
		Head:   head,
		View:   p.Viewport,
		From:   from,
		Lines:  plainLines(rows.Lines),
		Edit:   nil,
		Side:   view.SideNone,
		Dim:    false,
		Images: TextImages(rows.Images),
		Bar:    scrollOf(p.Viewport, nil, false),
		Start:  nil,
	}
}

func plainLines(ls []style.Line) []textline.Line {
	out := make([]textline.Line, len(ls))
	for i, l := range ls {
		out[i] = textline.Plain(l.No, l.Spans)
	}
	return out
}

// TextImages are the images of a Markdown document as the images on its text.
func TextImages(images []markdown.PreviewImage) []view.Image {
	out := make([]view.Image, len(images))
	for i, im := range images {
		out[i] = view.Image{Row: im.Row, Rows: im.Rows, Col: im.Col, Blob: im.Image.Blob, W: im.Image.Width, H: im.Image.Height}
	}
	return out
}

// imageView is the image tab t: a line that says what the image is, and the
// image under it.
func (a *State) imageView(t *Tab, r PaneRoom, current bool) view.Text {
	p := a.BuildImagePane(t, r.Cols, r.Rows)
	lines := []textline.Line{textline.Plain(0, []style.Span{view.Say(ansi.Truncate("  "+a.say(p.Caption), r.Cols, "…"), style.StyleLineNo)})}
	var images []view.Image
	if im := p.Image; im != nil && r.Rows > 1 {
		images = []view.Image{{Row: 1, Rows: r.Rows - 1, Col: 0, Blob: im.Blob, W: im.Width, H: im.Height}}
	}
	for i := 1; i < r.Rows; i++ {
		lines = append(lines, textline.Plain(i, nil))
	}
	return view.Text{
		ID:     p.ID,
		Head:   a.titleBar(a.TitleOf(t), current),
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

// welcomeView is the first screen, while no file is open.
func (a *State) welcomeView(r PaneRoom) view.Text {
	const title = "shijimi"
	var hints []view.Hint
	rows := []style.Span{view.Loud(title, style.StyleHeading), view.Say("", "")}
	for _, key := range []dict.Sentence{
		dict.Dict.WelcomeOpenFile, dict.Dict.WelcomePalette, dict.Dict.WelcomeTree, dict.Dict.WelcomeDiffPR, dict.Dict.WelcomeDiffHead, dict.Dict.WelcomeTerminal, dict.Dict.WelcomeQuit,
	} {
		for _, h := range a.hintsIn(msg.T(key)) {
			hints = append(hints, h)
			rows = append(rows, view.Say(cells.Fit(h.Key, 14)+h.Name, style.StyleDim))
		}
	}
	lines := make([]textline.Line, r.Rows)
	for i := range lines {
		lines[i] = textline.Plain(i, nil)
	}
	top := max(0, (r.Rows-len(rows))/2)
	for i, s := range rows {
		if top+i >= r.Rows {
			break
		}
		pad := max(0, (r.Cols-34)/2)
		if i == 0 {
			pad = max(0, (r.Cols-ansi.StringWidth(s.Text))/2)
		}
		s.Text = ansi.Truncate(strings.Repeat(" ", pad)+s.Text, r.Cols, "…")
		lines[top+i].Spans = []style.Span{s}
	}
	start := view.Start{Title: title, Keys: hints}
	return view.Text{
		ID:     "",
		Head:   a.titleBar(nil, true),
		View:   style.Viewport{Top: 0, Rows: r.Rows, Cols: r.Cols, Left: 0, Total: r.Rows},
		From:   0,
		Lines:  lines,
		Edit:   nil,
		Side:   view.SideNone,
		Dim:    false,
		Images: nil,
		Bar:    nil,
		Start:  &start,
	}
}
