package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// pane.go hands package shape what the panes of the editor show: the texts and the diffs
// with what the parts of the editor have on them.

// TextSource is the text of t, which holds one, with what the editor has on it: the
// cursors, the diagnostics, the marks, the pointing and the matches of a search.
func (a *State) TextSource(t *desk.Tab) shape.Source {
	var point *[2]int
	if s, e, ok := a.link.Lit(t); ok {
		point = &[2]int{s, e}
	}
	return shape.Source{
		ID:     t.Path(),
		Title:  *a.TitleOf(t),
		Buf:    t.Buf,
		Colors: t.Syntax().Colors(t.Buf),
		// Helix draws the cursor on the last selected character
		CursorAt:     a.editKeys.CursorCell(t.Buf, t.Buf.Anchor, t.Buf.Cur),
		Extras:       a.extraCursors(t.Buf),
		IndentGuides: a.cfg.Editor.IndentGuides,
		Diags:        a.lang.Diagnostics(t.Buf.Path),
		Point:        point,
		Under:        a.texts().Hang(t).Rows,
		Found:        func(lines []textline.Line) []view.Found { return a.foundIn(t, lines) },
	}
}

// extraCursors are the cursors of a multi-cursor edit of b.
func (a *State) extraCursors(b *buffer.Buffer) []shape.ExtraCursor {
	var out []shape.ExtraCursor
	for _, r := range b.Extra() {
		var anchor *buffer.Pos
		if r.HasAnchor {
			anchor = &r.Anchor
		}
		c := a.editKeys.CursorCell(b, anchor, r.Cur)
		sel := view.Range{Start: c, End: c}
		if r.HasAnchor && r.Anchor != r.Cur {
			sel = view.Range{Start: r.Start(), End: r.End()}
		}
		out = append(out, shape.ExtraCursor{At: c, Sel: sel})
	}
	return out
}

// look is how the text of a pane is drawn; focused says whether the pane has the focus.
func (a *State) look(focused bool) shape.Look {
	cursor := style.StyleCursor
	switch a.editKeys.Mode() {
	case editkeys.Insert:
		cursor = style.StyleModeInsert
	case editkeys.Select:
		cursor = style.StyleModeSelect
	case editkeys.Normal:
		// the theme's cursor color
	}
	return shape.Look{
		Focused:  focused && !a.find.Open() && !a.cmd.IsOpen(),
		Cursor:   cursor,
		Relative: a.relativeLineNumbers(),
	}
}

// DiffSource is dv, the diff of t, with what the editor has on the two sides of it.
func (a *State) DiffSource(t *desk.Tab, dv *desk.DiffView) shape.Diff {
	file := a.TextSource(t)
	file.Title = a.diffTitle(t)
	var base *shape.Source
	if dv.Left != nil {
		s := a.TextSource(dv.Left)
		base = &s
	}
	return shape.Diff{
		View: &dv.View, File: file, Base: base, Mode: a.desk.Diff(),
		OnBase: a.desk.DiffLeft(t) != nil, Marked: a.CommentMark(t),
	}
}

// diffTitle is the title of the diff of t: the path of the file, how much of it changed,
// and what the review says of it.
func (a *State) diffTitle(t *desk.Tab) shape.Title {
	b := t.Buf
	title := shape.PlainTitle(a.Rel(b.Path), t.Dirty())
	title.ReadOnly = b.ReadOnly
	title.Copy, title.Copied = b.Path != "", a.copied.justCopied(b.Path)
	if f := a.desk.DiffFileOf(t); f != nil {
		title.Added, title.Deleted = f.Added, f.Deleted
	}
	title.Note = a.pulls.Note(&a.desk, t)
	title.NoteWarn = a.desk.Diff().PrShown() && a.desk.Diff().IsStale(a.desk.RepoPath(b.Path))
	return title
}

// TitleOf is the title row of the pane showing t: the path of the file being
// edited relative to the root (just the name in single-file mode), and ● when
// it is unsaved. It is nil when no file is open.
func (a *State) TitleOf(t *desk.Tab) *shape.Title {
	if t == nil {
		return nil
	}
	name := t.Title()
	if !a.single && t.Path() != "" {
		name = a.Rel(t.Path())
	}
	title := shape.PlainTitle(name, t.Dirty())
	title.Copy, title.Copied = t.Path() != "", a.copied.justCopied(t.Path())
	return &title
}
