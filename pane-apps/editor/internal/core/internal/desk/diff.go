package desk

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

// diff.go is the diff of a tab in diff mode: the view that compares its text with the
// base, and the left side of it as a place for the cursor.
//
// The left side is a read-only tab of its own (DiffView.Left, made when the
// cursor first goes there), holding the base as the diff has it, so the cursor,
// the selection, the search and the keys of both modes work on it as they do
// on any buffer. A key or a paste is handled with the tab it acts on as an
// argument (OnSide): that one, with the cursor on the left. So are the commands
// that edit where the cursor is, which are refused there. Everything
// else (drawing, saving, the review, the other commands of Space) keeps to the
// file's tab, Cur. The two sides scroll together: the view is the file's
// buffer scroll (and sub, below), and the left tab's scroll is made from it
// before a key and written back after it. The keys of the bottom line (a search,
// Go to line) act on the side of the cursor in the same way.

// Hang is what hangs under the lines of a tab as it is shown now: the notes of the
// marks and the room of the bubble. The rows of a diff are made with it.
type Hang struct {
	Rows hang.Rows
	Gen  int // the generation of the marks
}

// DiffView caches the comparison of one tab's buffer with its base.
type DiffView struct {
	gitdiff.View

	// Left is the base as a read-only tab, the one the keys act on while the
	// cursor is on the left side. It is made when that side first takes the
	// cursor.
	Left *Tab
}

// DiffFileOf returns the changed file shown by tab t in diff mode, or nil
// when t is shown as a plain editor.
func (s *State) DiffFileOf(t *Tab) *diff.File {
	if !t.IsText() || t.IsBase() {
		return nil
	}
	return s.diff.FileAt(t.Buf.Path)
}

// DiffFor returns the up-to-date diff view of t, or nil outside diff mode. It
// keeps the view on t, made again when it is out of date: the front
// end calls it before drawing (fit) and on keys; drawing reads DiffOf.
func (s *State) DiffFor(t *Tab, h Hang) *DiffView {
	f := s.DiffFileOf(t)
	if f == nil {
		return nil
	}
	if !s.fresh(t.view, f) {
		t.view = s.newView(f)
	}
	dv := t.view
	if !s.built(dv, t, h) {
		dv.Build(t.Buf, s.diff.Split(), h.Rows, h.Gen)
	}
	if s.diff.Left() && dv.Left == nil && s.diff.Split() && !dv.Single() {
		dv.Left = newLeft(dv, t)
	}
	return dv
}

// DiffOf is DiffFor that changes nothing, for drawing: the view kept on t
// when it is up to date (DiffFor made it so before the frame), otherwise one
// made for this call alone. nil outside diff mode.
func (s *State) DiffOf(t *Tab, h Hang) *DiffView {
	f := s.DiffFileOf(t)
	if f == nil {
		return nil
	}
	if dv := t.view; s.fresh(dv, f) && s.built(dv, t, h) {
		return dv
	}
	dv := s.newView(f)
	dv.Build(t.Buf, s.diff.Split(), h.Rows, h.Gen)
	return dv
}

// fresh reports whether dv (nil: none) compares against the base of
// the changed file f as diff mode has it now.
func (s *State) fresh(dv *DiffView, f *diff.File) bool {
	return dv != nil && s.diff.Fresh(&dv.View, f)
}

// built reports whether dv's rows are built from t's buffer as it is, for
// the layout (split or unified) diff mode has now and with what hangs under its lines
// as it is.
func (s *State) built(dv *DiffView, t *Tab, h Hang) bool {
	return dv.Built(t.Buf.Version, s.diff.Split(), h.Gen, h.Rows.Bubble)
}

// newView is the diff view of the changed file f against the compared
// revision, not built yet.
func (s *State) newView(f *diff.File) *DiffView {
	dv := DiffView{View: gitdiff.NewView(f, s.diff.Rev(), s.Top()), Left: nil}
	return &dv
}

// newLeft is the left side of the diff dv of t: the base as a read-only
// tab, with the cursor on the line the cursor of t is level with.
func newLeft(dv *DiffView, t *Tab) *Tab {
	l := NewTab(buffer.NewReadOnly(t.Buf.Path, strings.Join(dv.Old(), "\n")))
	l.leftOf = t
	l.Buf.IndentLike(t.Buf)
	l.Buf.Cur = l.Buf.ClampPos(buffer.Pos{Row: dv.NearestOld(dv.NewRow(t.Buf.Cur.Row)), Col: 0})
	return l
}

// DiffLeft returns the left side of the diff of t when the cursor is there, or
// nil: the cursor is on the right side, or t has no left side (it is not a
// diff, the diff is unified, or the file is new).
func (s *State) DiffLeft(t *Tab) *Tab {
	if !s.diff.Left() || !s.diff.Split() || t == nil {
		return nil
	}
	f := s.DiffFileOf(t)
	if f == nil || gitdiff.Single(f) || !s.fresh(t.view, f) {
		return nil
	}
	return t.view.Left
}

// Side is the tab the cursor is in: the left side of the diff when the
// cursor is there, otherwise Cur.
func (s *State) Side() *Tab {
	t := s.Cur()
	if l := s.DiffLeft(t); l != nil {
		return l
	}
	return t
}

// SideDoc is the text that the cursor is in, nil when it is in none.
func (s *State) SideDoc() *buffer.Doc {
	if t := s.Side(); t.IsText() {
		return t.Buf.Doc
	}
	return nil
}

// Editable is the tab that a command that edits the text at the cursor acts on.
// It is nil when there is none: no text is open, or the one the cursor is in is
// read-only (a side of a diff), which the person is told.
func (s *State) Editable() *Tab {
	t := s.Side()
	if !t.IsText() || t.Buf.Refuse() {
		return nil
	}
	return t
}

// SameSide is the tab that the rest of what a key does acts on, when it began
// on t: a step of it may have shown another file, which it goes on in on the
// same side. hang says what hangs under the lines of a tab.
func (s *State) SameSide(t *Tab, hang func(*Tab) Hang) *Tab {
	if !t.IsBase() {
		return s.Cur()
	}
	if cur := s.CurText(); cur != nil && cur.view != nil && cur.view.Left != nil {
		s.DiffFor(cur, hang(cur)) // it may be out of date, and the left side with it
	}
	return s.Side()
}

// OnSide has handle act on the side of the diff that the cursor is on: it is given
// the tab (nil: no tab is open). rows is the rows of the editor.
func (s *State) OnSide(rows int, handle func(t *Tab)) {
	t := s.Cur()
	l := s.DiffLeft(t)
	if l == nil {
		handle(t)
		return
	}
	dv := t.view
	l.Buf.ScrollCol = t.Buf.ScrollCol
	l.Buf.ScrollRow = dv.LeftTop(t.Buf.ScrollRow)
	top, col := l.Buf.ScrollRow, l.Buf.ScrollCol
	handle(l)
	if l.Buf.ScrollCol != col { // otherwise the key may have scrolled the file (to a mark)
		t.Buf.ScrollCol = l.Buf.ScrollCol
	}
	if l.Buf.ScrollRow != top { // a key that scrolls (Ctrl+D)
		dv.SetLeftTop(t.Buf, l.Buf.ScrollRow, rows)
	}
}

// SelectWord selects the word under the cursor, on the side of the diff that has it.
func (s *State) SelectWord() {
	if t := s.CurText(); t != nil {
		if l := s.DiffLeft(t); l != nil {
			t = l
		}
		t.Buf.SelectWordAtCursor()
	}
}

// ForgetDiff drops the diff view kept on t, for the tests of what makes it again.
func ForgetDiff(t *Tab) { t.view = nil }

// KeptDiff is the diff view kept on t, or nil, for the tests of what keeps it.
func KeptDiff(t *Tab) *DiffView { return t.view }

// RepoPath is abs from the top of the repository, as the hosts name files.
func (d *State) RepoPath(abs string) string {
	if r, err := filepath.Rel(d.Top(), abs); err == nil {
		return filepath.ToSlash(r)
	}
	return abs
}
