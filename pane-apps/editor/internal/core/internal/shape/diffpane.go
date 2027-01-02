package shape

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/guide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

// Diff is the diff of a file as its pane shows it.
type Diff struct {
	View *gitdiff.View
	File Source
	Base *Source // the base as a text that the cursor can be in; nil until it was
	Mode *gitdiff.State
	// OnBase says that the cursor is on the side of the base.
	OnBase bool
	// Marked says which display rows, in which pane (left is that of the base), have the
	// mark of a review thread; nil when none has.
	Marked func(row int, left bool) bool
}

// BasePaneID is the ID of the pane that shows the base of the file at path
// in a side by side diff.
func BasePaneID(path string) string { return path + ":base" }

// InView is the display rows that the diff laid out by g shows.
func (d Diff) InView(g frame.DiffGeom) frame.RowRange {
	top := d.View.Start(d.File.Buf.ScrollRow)
	return frame.RowRange{From: top, To: top + g.H}
}

// Panes makes the Panes of the diff that g lays out: the
// base and the buffer side by side when the diff is split (rows that have no
// line on one side are a Blank line there), otherwise one Pane with the
// deleted lines between the current ones. Its lines are the display rows in hold. It
// changes nothing.
func (d Diff) Panes(g frame.DiffGeom, hold frame.RowRange) []Pane {
	dv, b := d.View, d.File.Buf
	two, rows := dv.TwoPanes(), dv.Rows()
	start := hold.From
	info := func(side gitdiff.DiffSide) *gitdiff.DiffInfo {
		diffInfo := gitdiff.DiffInfo{Side: side, Top: dv.Start(b.ScrollRow), Rows: len(rows), Hunks: dv.Hunks()}
		return &diffInfo
	}

	right := d.File.head(g.RightW, g.H)
	right.Kind = KindDiff
	side := gitdiff.SideUnified
	if two {
		side = gitdiff.SideNew
	}
	right.Diff = info(side)
	var leftLines []textline.Line
	leftTop := 0

	lines := d.File.lines()
	block := d.File.block()
	var leftBlock *guide.Block // of the cursor of the left side
	if two && d.Base != nil {
		base := *d.Base
		base.IndentGuides = d.File.IndentGuides
		leftBlock = base.block()
	}
	lastNew := -1 // the last line of the buffer before the row
	for i := min(start, len(rows)) - 1; i >= 0 && lastNew < 0; i-- {
		lastNew = rows[i].New // -1 on a row that has none
	}
	topOld := true
	for i := start; i < min(hold.To, len(rows)); i++ {
		r := rows[i]
		if topOld && r.Old >= 0 {
			leftTop, topOld = r.Old, false
		}
		switch {
		case r.Note:
			right.Lines = append(right.Lines, textline.Note(r.NoteOf, d.File.Under.Notes[r.NoteOf]))
		case r.New >= 0:
			ln := lines.Line(b, d.File.Colors, r.New)
			lastNew = r.New
			if block.Has(r.New) {
				ln.Brighten(block)
			}
			if r.Changed {
				kind := gitdiff.HunkMark(r.Hunk)
				sign := style.StyleDiffAddSign
				if kind == style.MarkModified {
					sign = style.StyleDiffModSign
				}
				m := style.Mark{Kind: kind, Style: sign}
				ln.Marks = append(ln.Marks, m)
				ln.Words = ColsOf(dv.NewSpans()[r.New])
			}
			right.Lines = append(right.Lines, ln)
		case two || r.Bubble: // the bubble is drawn over its rows
			right.Lines = append(right.Lines, textline.Blank())
		default:
			ln := oldLine(dv, r, lines.Unit, d.File.Buf.TabWidth())
			// a deleted line does not cut the bright guide of the lines around it
			if block.Has(lastNew) || block.Has(lastNew+1) {
				ln.Brighten(block)
			}
			right.Lines = append(right.Lines, ln)
		}
		if two {
			if r.Old >= 0 {
				ln := oldLine(dv, r, lines.Unit, d.File.Buf.TabWidth())
				if leftBlock.Has(r.Old) {
					ln.Brighten(leftBlock)
				}
				leftLines = append(leftLines, ln)
			} else {
				leftLines = append(leftLines, textline.Blank())
			}
		}
	}
	// HEAD has drifted from its remote: the lines that come from HEAD are drawn gray
	dl, dr, _ := d.Mode.DriftSides()
	right.Dim = dr
	for i := range right.Lines {
		if ln := &right.Lines[i]; !ln.Blank {
			ln.Dim = dr || (dl && !two && ln.HasMark(style.MarkDeleted))
		}
	}
	if !two {
		return []Pane{right}
	}
	for i := range leftLines {
		leftLines[i].Dim = dl && !leftLines[i].Blank
	}
	left := d.basePane(g, leftTop)
	left.Diff, left.Lines, left.Dim = info(gitdiff.SideOld), leftLines, dl
	return []Pane{left, right}
}

// basePane is the pane of the base without its lines, from its line top on.
func (d Diff) basePane(g frame.DiffGeom, top int) Pane {
	b, old := d.File.Buf, len(d.View.Old())
	title := PlainTitle(d.View.Path(), false)
	title.ReadOnly = true
	p := emptyPane(BasePaneID(b.Path), KindDiff, title, style.Viewport{
		Rows:  g.H,
		Cols:  max(0, g.LeftW-textline.GutterWidthFor(old)),
		Left:  b.ScrollCol,
		Total: old,
		Top:   top,
	})
	if d.Base != nil { // the cursor and selection of the left side
		h := d.Base.head(g.LeftW, g.H)
		p.CurLine, p.Cursors, p.Selections = h.CurLine, h.Cursors, h.Selections
	}
	return p
}

// oldLine is the line of the base that row r shows: textline.Source, as a line
// of the buffer's side is made, with the changed parts of the line and
// marked deleted when it is part of a change.
func oldLine(dv *gitdiff.View, r gitdiff.Row, unit, tab int) textline.Line {
	old := dv.Old()
	line := func(i int) []rune { return []rune(old[i]) }
	ln := textline.Source(len(old), line, syntax.Line(old[r.Old], dv.Lexer()), r.Old, unit, tab)
	ln.Words = ColsOf(dv.OldSpans()[r.Old])
	if r.Changed {
		ln.Marks = []style.Mark{{Kind: style.MarkDeleted, Style: style.StyleDiffDelSign}}
	}
	return ln
}

// ColsOf is spans as the column ranges of a line.
func ColsOf(spans []diff.Span) []textline.Cols {
	var out []textline.Cols
	for _, s := range spans {
		out = append(out, textline.Cols{Start: s.Start, End: s.End})
	}
	return out
}

// Shown is the diff in the room r: the base and the file side by side, or one text
// with the deleted lines among the others.
func (d Diff) Shown(l Look, r frame.PaneRoom, icons bool) view.View {
	hold := r.Hold.OrView(d.View.Start(d.File.Buf.ScrollRow), r.Diff.H, len(d.View.Rows()))
	panes := d.Panes(r.Diff, hold)
	cur := panes[len(panes)-1]
	head := DiffBar(cur.Title, d.View.Single(), d.Mode.Split(), cur.Dim, icons)
	if len(panes) == 1 {
		return d.side(cur, false, l, hold, head)
	}
	active := 1
	if d.OnBase {
		active = 0
	}
	return view.Split{
		Head:   head,
		Border: view.BorderDiff,
		First:  d.side(panes[0], true, l, hold, view.NoBar()),
		Second: d.side(cur, false, l, hold, view.NoBar()),
		Active: active,
	}
}

// side is p, the pane of the base (left) or of the file, with the display rows in hold.
func (d Diff) side(p Pane, left bool, l Look, hold frame.RowRange, head view.Bar) view.Text {
	src := &d.File
	if left {
		src = d.Base
	}
	l.Focused = l.Focused && left == d.OnBase // the cursor is on one side only
	vw := p.Viewport
	vw.Top, vw.Total = p.Diff.Top, p.Diff.Rows
	if d.Marked != nil {
		for i := range p.Lines {
			if d.Marked(hold.From+i, left) && !p.Lines[i].Blank {
				p.Lines[i].Marks = append(p.Lines[i].Marks, style.Mark{Kind: style.MarkThread, Style: style.StyleGitRenamed})
			}
		}
	}
	var bar *view.Scroll
	if !left {
		bar = ScrollOf(vw, p.Diff.Hunks, p.Dim)
	}
	var found []view.Found
	if src != nil {
		found = src.Found(p.Lines)
	}
	return view.Text{
		ID:     p.ID,
		Head:   head,
		View:   vw,
		From:   hold.From,
		Lines:  p.Lines,
		Edit:   editOf(p, l, left == d.OnBase, d.File.Buf.TabWidth(), found),
		Side:   p.Diff.Side,
		Dim:    p.Dim,
		Images: nil,
		Bar:    bar,
		Start:  nil,
	}
}
