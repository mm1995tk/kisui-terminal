package gitdiff

import (
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

// HunkKind is the kind of change a display row belongs to.
type HunkKind byte

const (
	HunkNone HunkKind = iota
	HunkAdd           // lines only added
	HunkDel           // lines only deleted
	HunkMod           // lines on both sides
)

// Row is one screen row of a diff view. Old/New are line indexes into the
// base and the buffer, or -1 when that side has no line on this row. A note
// row (Note) has no line on either side: it shows the note of the mark
// (shj mark) on buffer line NoteOf, right under that line. A row of the room
// for the bubble of the pointing (Bubble) has no line either.
type Row struct {
	Old, New int
	Changed  bool
	Hunk     HunkKind
	Note     bool
	NoteOf   int
	Bubble   bool
}

// inlineBudget is how many bytes of changed line pairs one build compares
// afresh; pairs past it are marked as whole lines until a later build.
const inlineBudget = 256 << 10

// inlinePair is the result of comparing one changed line pair rune by rune.
type inlinePair struct {
	old, cur []diff.Span
	ok       bool
}

// View caches the comparison of one tab's buffer with its base.
type View struct {
	rev   string
	path  string // base path
	old   []string
	lexer chroma.Lexer

	single  bool // a new file shown in one pane, with no line marked
	ver     int
	split   bool
	marks   int         // the generation of the marks the note rows were placed with
	bubble  hang.Bubble // the room for the bubble of the pointing the rows have
	valid   bool
	rows    []Row
	newIdx  []int  // display row of every buffer line
	oldIdx  []int  // display row of every base line (none for a new file)
	changed []bool // buffer lines that are part of a change

	// changed parts of the lines paired up in a hunk, by line index
	oldSpans, newSpans map[int][]diff.Span
	inline             map[[2]string]inlinePair // reused across builds

	hunks []Hunk // runs of rows of one kind of change, for the change bar

	// the view starts sub rows below the display row of buffer line subRow,
	// to reach base rows that lie between two buffer lines (SetTop)
	sub, subRow int
}

// Single reports whether f is shown in one pane: a file that is not in the
// base has nothing to put on the left.
func Single(f *diff.File) bool {
	return f != nil && f.Status == "added"
}

// NewView is the diff view of the changed file f against revision rev of the
// repository whose top is top, not built yet.
func NewView(f *diff.File, rev, top string) View {
	path := f.OldPath
	if path == "" {
		path = f.Path()
	}
	var old []string
	if f.Status != "added" {
		if out, err := extcmd.Run(top, nil, "git", "show", rev+":"+path); err == nil {
			old = splitText(string(out))
		}
	}
	var lexer chroma.Lexer
	if m := lexers.Match(filepath.Base(f.Path())); m != nil {
		lexer = chroma.Coalesce(m)
	}
	return View{
		rev:      rev,
		single:   Single(f),
		path:     path,
		old:      old,
		lexer:    lexer,
		ver:      0,
		split:    false,
		marks:    0,
		bubble:   hang.Bubble{After: 0, Rows: 0},
		valid:    false,
		rows:     nil,
		newIdx:   nil,
		oldIdx:   nil,
		changed:  nil,
		oldSpans: nil,
		newSpans: nil,
		inline:   nil,
		hunks:    nil,
		sub:      0,
		subRow:   0,
	}
}

// Path is the path of the base.
func (dv *View) Path() string { return dv.path }

// Rev is the revision of the base.
func (dv *View) Rev() string { return dv.rev }

// Old is the lines of the base.
func (dv *View) Old() []string { return dv.old }

// Lexer colors the base.
func (dv *View) Lexer() chroma.Lexer { return dv.lexer }

// Single reports whether it is a new file shown in one pane, with no line marked.
func (dv *View) Single() bool { return dv.single }

// Split reports whether the rows are made for two panes.
func (dv *View) Split() bool { return dv.split }

// Rows is the display rows.
func (dv *View) Rows() []Row { return dv.rows }

// Hunks is the runs of rows of one kind of change, for the change bar.
func (dv *View) Hunks() []Hunk { return dv.hunks }

// Changed is the lines of the buffer that are part of a change.
func (dv *View) Changed() []bool { return dv.changed }

// OldSpans and NewSpans are the changed parts of the lines paired up in a hunk, by the
// index of the line.
func (dv *View) OldSpans() map[int][]diff.Span { return dv.oldSpans }

// NewSpans is OldSpans for the buffer.
func (dv *View) NewSpans() map[int][]diff.Span { return dv.newSpans }

func splitText(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

// Build compares the buffer b with the base into display rows, split (the two
// sides side by side) or not, with the rows of under below their lines: the
// notes of the marks (shj mark; gen is the generation of the marks) and the
// room for the bubble of the pointing.
func (dv *View) Build(b *buffer.Buffer, split bool, under hang.Rows, gen int) {
	lines := make([]string, len(b.Lines))
	for i, l := range b.Lines {
		lines[i] = string(l)
	}
	dv.ver, dv.split, dv.marks, dv.bubble, dv.valid = b.Version, split, gen, under.Bubble, true
	defer func() {
		dv.endHunkAboveBubble()
		dv.hunks = HunksOf(dv.rows)
	}()
	dv.rows = dv.rows[:0]
	dv.newIdx = make([]int, len(lines))
	dv.oldIdx = make([]int, len(dv.old))
	dv.changed = make([]bool, len(lines))
	dv.oldSpans, dv.newSpans = map[int][]diff.Span{}, map[int][]diff.Span{}
	prevInline := dv.inline
	dv.inline = map[[2]string]inlinePair{}
	budget := inlineBudget
	oi, ni := 0, 0
	// push adds row r and the rows that hang under its buffer line; they
	// belong to the same change as the line, so that the change bar does not
	// break there.
	push := func(r Row) {
		dv.rows = append(dv.rows, r)
		if r.New < 0 {
			return
		}
		if _, ok := under.Notes[r.New]; ok {
			dv.rows = append(dv.rows, Row{
				Old:     -1,
				New:     -1,
				Hunk:    r.Hunk,
				Note:    true,
				NoteOf:  r.New,
				Bubble:  false,
				Changed: false,
			})
		}
		if r.New != under.Bubble.After {
			return
		}
		for range under.Bubble.Rows {
			dv.rows = append(dv.rows, Row{
				Old:     -1,
				New:     -1,
				Hunk:    r.Hunk,
				Note:    false,
				NoteOf:  0,
				Bubble:  true,
				Changed: false,
			})
		}
	}
	ctx := func(n int) {
		for ; n > 0; n-- {
			dv.newIdx[ni] = len(dv.rows)
			if oi < len(dv.oldIdx) {
				dv.oldIdx[oi] = len(dv.rows)
			}
			push(Row{
				Old:     oi,
				New:     ni,
				Changed: false,
				Hunk:    0,
				Note:    false,
				NoteOf:  0,
				Bubble:  false,
			})
			oi++
			ni++
		}
	}
	if dv.single {
		// the whole file is an addition: the bar shows it, the lines are not marked
		ctx(len(lines))
		for i := range dv.rows {
			dv.rows[i].Hunk = HunkAdd
		}
		return
	}
	for _, b := range diff.Lines(dv.old, lines) {
		ctx(b.OldStart - oi)
		dels, adds := b.OldEnd-b.OldStart, b.NewEnd-b.NewStart
		kind := HunkMod
		switch {
		case dels == 0:
			kind = HunkAdd
		case adds == 0:
			kind = HunkDel
		}
		add := func(o, n int) {
			if n >= 0 {
				dv.newIdx[n] = len(dv.rows)
				dv.changed[n] = true
			}
			if o >= 0 {
				dv.oldIdx[o] = len(dv.rows)
			}
			push(Row{
				Old:     o,
				New:     n,
				Changed: true,
				Hunk:    kind,
				Note:    false,
				NoteOf:  0,
				Bubble:  false,
			})
		}
		// the k-th deleted line pairs with the k-th added line, as split
		// view shows them side by side
		for k := 0; k < min(dels, adds); k++ {
			o, n := b.OldStart+k, b.NewStart+k
			key := [2]string{dv.old[o], lines[n]}
			p, seen := prevInline[key]
			if !seen {
				if budget -= len(key[0]) + len(key[1]); budget < 0 {
					continue // too much to compare; whole lines are marked
				}
				p.old, p.cur, p.ok = diff.Inline(key[0], key[1])
			}
			dv.inline[key] = p
			if p.ok && len(p.old) > 0 {
				dv.oldSpans[o] = p.old
			}
			if p.ok && len(p.cur) > 0 {
				dv.newSpans[n] = p.cur
			}
		}
		if split {
			for k := 0; k < max(dels, adds); k++ {
				o, n := -1, -1
				if k < dels {
					o = b.OldStart + k
				}
				if k < adds {
					n = b.NewStart + k
				}
				add(o, n)
			}
		} else {
			for k := range dels {
				add(b.OldStart+k, -1)
			}
			for k := range adds {
				add(-1, b.NewStart+k)
			}
		}
		oi, ni = b.OldEnd, b.NewEnd
	}
	ctx(len(lines) - ni)
}

// endHunkAboveBubble takes the room of the bubble out of the change above it
// when that change ends there, so that the change bar does not show the change
// longer than it is. Room in the middle of a change stays part of it.
func (dv *View) endHunkAboveBubble() {
	first := slices.IndexFunc(dv.rows, func(r Row) bool { return r.Bubble })
	if first < 0 {
		return
	}
	next := first + dv.bubble.Rows
	if next < len(dv.rows) && dv.rows[next].Hunk == dv.rows[first].Hunk {
		return
	}
	for i := first; i < next; i++ {
		dv.rows[i].Hunk = HunkNone
	}
}

// Built reports whether dv's rows are built from version ver of the buffer,
// split or unified as split says, with the marks of generation marks and the
// room bubble for the bubble of the pointing.
func (dv *View) Built(ver int, split bool, marks int, bubble hang.Bubble) bool {
	return dv.valid && dv.ver == ver && dv.split == split && dv.marks == marks && dv.bubble == bubble
}

// DropStaleSub forgets the rows below buffer line subRow that the view
// started at (setTop) once the buffer's scroll is on another line: the ways
// of scrolling that move the buffer's scroll alone (half a page, a held key)
// leave sub as it was, and the view would start sub rows too low when the
// scroll came back to subRow.
func (dv *View) DropStaleSub(scrollRow int) {
	if scrollRow != dv.subRow {
		dv.sub = 0
	}
}

// Start is the display row at the top of the view for the buffer's scroll.
func (dv *View) Start(scrollRow int) int {
	base := 0
	if scrollRow > 0 {
		base = dv.NewRow(scrollRow)
	}
	if dv.sub > 0 && scrollRow == dv.subRow {
		base += dv.sub
	}
	return min(base, max(0, len(dv.rows)-1))
}

// ScrollFor is the buffer scroll that puts display row r at the top, or
// as close to it as the rows that only exist on the base side allow.
func (dv *View) ScrollFor(r int) int {
	for i, idx := range dv.newIdx {
		if idx >= r {
			return i
		}
	}
	return max(0, len(dv.newIdx)-1)
}

// MaxScroll is the last buffer scroll of a view h display rows high: the
// first one that has the last display row on screen, so the view stops when
// that row is on the bottom row. The scroll moves by buffer lines, so when
// deleted rows lie where the bottom row would be it stops a few rows lower
// instead, never at one that hides the last line from the cursor.
func (dv *View) MaxScroll(h int) int {
	return dv.ScrollFor(max(0, len(dv.rows)-max(1, h)))
}

// NearestOld is the line of the base that is on display row r, or the next
// one below it (the one above when there is none).
func (dv *View) NearestOld(r int) int {
	r = clamp(r, 0, len(dv.rows)-1)
	for i := r; i < len(dv.rows); i++ {
		if o := dv.rows[i].Old; o >= 0 {
			return o
		}
	}
	for i := r; i >= 0; i-- {
		if o := dv.rows[i].Old; o >= 0 {
			return o
		}
	}
	return 0
}

// NearestNew is NearestOld for the working tree side; -1 when no row has a line
// there.
func (dv *View) NearestNew(r int) int {
	r = clamp(r, 0, len(dv.rows)-1)
	for i := r; i >= 0 && i < len(dv.rows); i++ {
		if n := dv.rows[i].New; n >= 0 {
			return n
		}
	}
	for i := r; i >= 0; i-- {
		if n := dv.rows[i].New; n >= 0 {
			return n
		}
	}
	return -1
}

// FirstChange is where the first change is: line is its line of the buffer (the
// line after it when it only deletes lines), and row the first display row of
// it. ok is false when nothing changed.
func (dv *View) FirstChange() (line, row int, ok bool) {
	row = slices.IndexFunc(dv.rows, func(r Row) bool { return r.Changed })
	if row < 0 {
		return 0, 0, false
	}
	if j := slices.IndexFunc(dv.rows[row:], func(r Row) bool { return r.New >= 0 }); j >= 0 {
		return dv.rows[row+j].New, row, true
	}
	return len(dv.newIdx) - 1, row, true
}

// HasNew reports whether display row r has a line on the working tree side.
func (dv *View) HasNew(r int) bool { return r >= 0 && r < len(dv.rows) && dv.rows[r].New >= 0 }

// HasOld reports whether display row r has a line on the base side.
func (dv *View) HasOld(r int) bool { return r >= 0 && r < len(dv.rows) && dv.rows[r].Old >= 0 }

// LeftTop is the first line of the base on screen when the view starts at
// buffer line scrollRow.
func (dv *View) LeftTop(scrollRow int) int {
	for i := dv.Start(scrollRow); i < len(dv.rows); i++ {
		if o := dv.rows[i].Old; o >= 0 {
			return o
		}
	}
	return max(0, len(dv.old)-1)
}

// ScrollAtMost is the last buffer scroll whose first display row is at or
// above display row r.
func (dv *View) ScrollAtMost(r int) int {
	return max(0, sort.Search(len(dv.newIdx), func(i int) bool { return dv.newIdx[i] > r })-1)
}

// SetTop scrolls b, the buffer of the file, so that display row top is the
// first row of a view h rows high. The view starts at a buffer line, so rows
// below it that exist only on the base side (a long deletion) are reached by
// starting sub rows under that line.
func (dv *View) SetTop(b *buffer.Buffer, top, h int) {
	top = clamp(top, 0, max(0, len(dv.rows)-max(1, h)))
	i := dv.ScrollAtMost(top)
	base := 0
	if i > 0 {
		base = dv.newIdx[i]
	}
	b.ScrollRow = i
	dv.subRow, dv.sub = i, top-base
}

// Wheel scrolls the diff view of b, h rows high, by wheel display rows. It
// counts the rows that exist only on the base side, as the right side has no
// line there: moving the buffer's scroll by lines would skip a long deletion
// in one step. A view already past the last top (MaxScroll may stop a few rows
// lower) does not scroll on, nor back up when scrolled down.
func (dv *View) Wheel(b *buffer.Buffer, wheel, h int) {
	cur := dv.Start(b.ScrollRow)
	if wheel > 0 && cur >= len(dv.rows)-max(1, h) {
		return
	}
	dv.SetTop(b, cur+wheel, h)
}
