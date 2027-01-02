package scene

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
)

// Panes is the one or two panes of the editor: the file, its diff, its Markdown preview, an
// image, or the first screen.
type Panes struct {
	Texts    Texts
	Previews Previews
	from     PaneParts
}

// PaneParts is what the panes are drawn from beside the texts and their previews.
type PaneParts struct {
	Keys  *editkeys.State
	Lang  *language.State // the diagnostics
	Pulls *pullreq.State  // what the review says of a file
	Find  *find.Box
	Set   *settings.Editor

	Root     string
	Single   bool   // single-file mode: a title is only the name
	Copied   string // the file whose path was just copied, "" for none
	Relative bool   // line numbers count from the cursor
	Typing   bool   // the command line has the cursor
}

// NewPanes is the panes that show texts and previews.
func NewPanes(texts Texts, previews Previews, from PaneParts) Panes {
	return Panes{Texts: texts, Previews: previews, from: from}
}

// Both is the panes in the room r. focused says whether the keys go to the current one.
func (x Panes) Both(r frame.Room, focused bool) view.View {
	d := x.Texts.desk
	cur := x.Pane(d.Cur(), r.Main, true, focused)
	if !r.Split {
		return cur
	}
	other := x.Pane(d.Other(), r.Other, false, false)
	if d.PaneSide() == 0 {
		return view.Split{Head: view.NoBar(), Border: view.BorderPanes, First: cur, Second: other, Active: 0}
	}
	return view.Split{Head: view.NoBar(), Border: view.BorderPanes, First: other, Second: cur, Active: 1}
}

// Pane is what the pane of t shows in the room r: the file, its diff, its
// Markdown preview, an image, or the first screen when no file is open.
// current says whether it is the pane the editor is in, and focused whether the keys go
// to it.
func (x Panes) Pane(t *desk.Tab, r frame.PaneRoom, current, focused bool) view.View {
	switch {
	case t == nil:
		return shape.Welcome(r)
	case t.Kind() == desk.TabImage:
		return shape.Image(t.Image(), r, x.head(t, current))
	}
	look := x.look(focused)
	if dv := x.Texts.DiffOf(t); dv != nil {
		return x.Diff(t, dv).Shown(look, r, x.from.Set.FileIcons)
	}
	head := x.head(t, current)
	switch t.Preview().Mode() {
	case markdown.PreviewFull:
		return x.Previews.view(t, r, head)
	case markdown.PreviewSplit:
		return view.Split{
			Head:   head,
			Border: view.BorderPreview,
			First:  shape.Text(x.Text(t), look, r, view.NoBar()),
			Second: x.Previews.view(t, r, view.NoBar()),
			Active: 0,
		}
	case markdown.PreviewOff:
		// handled after the switch
	}
	return shape.Text(x.Text(t), look, r, head)
}

// head is the title row of the pane of t.
func (x Panes) head(t *desk.Tab, current bool) view.Bar {
	return shape.TitleBar(x.Title(t), current, x.from.Set.FileIcons)
}

// Text is the text of t, which holds one, with what the editor has on it: the
// cursors, the diagnostics, the marks, the pointing and the matches of a search.
func (x Panes) Text(t *desk.Tab) shape.Source {
	var point *[2]int
	if s, e, ok := x.Texts.link.Lit(t); ok {
		point = &[2]int{s, e}
	}
	return shape.Source{
		ID:     t.Path(),
		Title:  *x.Title(t),
		Buf:    t.Buf,
		Colors: t.Syntax().Colors(t.Buf),
		// Helix draws the cursor on the last selected character
		CursorAt:     x.from.Keys.CursorCell(t.Buf, t.Buf.Anchor, t.Buf.Cur),
		Extras:       x.extraCursors(t.Buf),
		IndentGuides: x.from.Set.IndentGuides,
		Diags:        x.from.Lang.Diagnostics(t.Buf.Path),
		Point:        point,
		Under:        x.Texts.Hang(t).Rows,
		Found:        func(lines []textline.Line) []view.Found { return x.Matches(t, lines) },
	}
}

// extraCursors are the cursors of a multi-cursor edit of b.
func (x Panes) extraCursors(b *buffer.Buffer) []shape.ExtraCursor {
	var out []shape.ExtraCursor
	for _, r := range b.Extra() {
		var anchor *buffer.Pos
		if r.HasAnchor {
			anchor = &r.Anchor
		}
		c := x.from.Keys.CursorCell(b, anchor, r.Cur)
		sel := view.Range{Start: c, End: c}
		if r.HasAnchor && r.Anchor != r.Cur {
			sel = view.Range{Start: r.Start(), End: r.End()}
		}
		out = append(out, shape.ExtraCursor{At: c, Sel: sel})
	}
	return out
}

// Matches is the matches on lines, which are of the text of t: those of the find box
// while it is open, and of the last search while they are shown. Only the text that
// the cursor is in has any.
func (x Panes) Matches(t *desk.Tab, lines []textline.Line) []view.Found {
	if t != x.Texts.desk.Side() {
		return nil
	}
	var s *match.Search
	at := -1
	if x.from.Find.Open() {
		s, at = x.from.Find.Current()
	} else if s = x.from.Keys.Lit(t.Buf); s != nil {
		at = s.Selected(t.Buf)
	}
	return find.VisibleHits(t.Buf, s, at, lines)
}

// look is how the text of a pane is drawn; focused says whether the pane has the focus.
func (x Panes) look(focused bool) shape.Look {
	cursor := style.StyleCursor
	switch x.from.Keys.Mode() {
	case editkeys.Insert:
		cursor = style.StyleModeInsert
	case editkeys.Select:
		cursor = style.StyleModeSelect
	case editkeys.Normal:
		// the theme's cursor color
	}
	return shape.Look{Focused: focused && !x.from.Find.Open() && !x.from.Typing, Cursor: cursor, Relative: x.from.Relative}
}

// Diff is dv, the diff of t, with what the editor has on the two sides of it.
func (x Panes) Diff(t *desk.Tab, dv *desk.DiffView) shape.Diff {
	file := x.Text(t)
	file.Title = x.diffTitle(t)
	var base *shape.Source
	if dv.Left != nil {
		s := x.Text(dv.Left)
		base = &s
	}
	d := x.Texts.desk
	return shape.Diff{
		View: &dv.View, File: file, Base: base, Mode: d.Diff(),
		OnBase: d.DiffLeft(t) != nil, Marked: x.Marked(t),
	}
}

// Marked says which display rows of the diff of t, in which pane of it (left is the
// pane of the base), have the mark of a review thread. It is nil when no row has one.
func (x Panes) Marked(t *desk.Tab) func(idx int, left bool) bool {
	return x.from.Pulls.CommentMark(x.Texts.desk, t, x.Texts.DiffOf(t))
}

// diffTitle is the title of the diff of t: the path of the file, how much of it changed,
// and what the review says of it.
func (x Panes) diffTitle(t *desk.Tab) shape.Title {
	b, d := t.Buf, x.Texts.desk
	title := x.title(paths.RelTo(x.from.Root, b.Path), t.Dirty(), b.Path)
	title.ReadOnly = b.ReadOnly
	if f := d.DiffFileOf(t); f != nil {
		title.Added, title.Deleted = f.Added, f.Deleted
	}
	title.Note = x.from.Pulls.Note(d, t)
	title.NoteWarn = d.Diff().PrShown() && d.Diff().IsStale(d.RepoPath(b.Path))
	return title
}

// Title is the title row of the pane showing t: the path of the file being
// edited relative to the root (just the name in single-file mode), and ● when
// it is unsaved. It is nil when no file is open.
func (x Panes) Title(t *desk.Tab) *shape.Title {
	if t == nil {
		return nil
	}
	name := t.Title()
	if !x.from.Single && t.Path() != "" {
		name = paths.RelTo(x.from.Root, t.Path())
	}
	title := x.title(name, t.Dirty(), t.Path())
	return &title
}

// title is the title text of the file at path, which has a button to copy the path.
func (x Panes) title(text string, dirty bool, path string) shape.Title {
	title := shape.PlainTitle(text, dirty)
	title.Copy, title.Copied = path != "", path != "" && x.from.Copied == path
	return title
}
