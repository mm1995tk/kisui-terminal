// Package buffer implements the text model used by the editor: lines of
// runes, a cursor, an optional selection and undo/redo history.
package buffer

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/regular"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// UsualTabWidth is how many columns a tab takes, and how many spaces one level of
// indentation is, where the settings say nothing (Buffer.TabWidth).
const UsualTabWidth = 4

// Pos is a position in the buffer. Col is a rune index, not a screen column.
type Pos struct{ Row, Col int }

// Less reports whether p comes before q.
func (p Pos) Less(q Pos) bool {
	return p.Row < q.Row || (p.Row == q.Row && p.Col < q.Col)
}

type snapshot struct {
	lines [][]rune
	cur   Pos
}

type editKind int

const (
	editOther editKind = iota
	editTyping
	editDeleting
)

// lineSelection records the Anchor/Cur pair SelectLine produced, and the
// content version it was made at.
type lineSelection struct {
	anchor, cur Pos
	ver         int
}

// Buffer is one view of a file: the cursor, the selection and the scroll
// position are its own, and the text is the Doc's, shared with the other views
// of the file (Pool.Open).
//
// Invariant: a line's rune slice is never mutated in place once stored in
// Lines, so snapshots only need to copy the outer slice.
type Buffer struct {
	*Doc

	Cur    Pos
	Anchor *Pos // selection anchor; nil when nothing is selected

	// lineSel is the Anchor/Cur pair left by SelectLine; it identifies a
	// selection as "whole lines" only while neither end has moved.
	lineSel *lineSelection

	// drag is where the current mouse drag started; see SetCursorDrag.
	drag *dragOrigin

	ScrollRow, ScrollCol int

	wantVis int // remembered screen column for vertical movement
	seen    int // the Doc's Version this view's cursors were last made to fit

	multi // secondary cursors (see multi.go)

	marks []*Mark // positions that follow edits (see marks.go)
}

// Doc is the contents of one open file, shared by the views (Buffer) of it:
// the text, its undo history and its state against the disk. A Buffer is one
// view: the cursor, the selection and the scroll position are its own. The
// Doc's fields are reached through the Buffer (b.Lines, b.Dirty, ...).
// Whoever uses a Doc does it one at a time: the one core that has a Doc is its only user.
type Doc struct {
	Path  string
	Lines [][]rune
	Dirty bool

	// ReadOnly refuses every edit (and saving and reloading): the Doc holds
	// text that is not the file's, such as the file as a commit has it.
	// Refused records that an edit was refused, for the editor to tell.
	ReadOnly bool
	Refused  bool

	// Locked refuses every edit too, for a while: the Doc still holds the
	// file's text, and is saved, reloaded and renamed as ever.
	Locked bool

	// NotUTF8 refuses every edit and saving: the file is not UTF-8, so Lines has
	// U+FFFD where its bytes could not be read, and writing them would lose those
	// bytes. The file on disk is followed as ever.
	NotUTF8 bool

	// Version increments on every content change (used by highlight caches).
	Version int

	UseTabs    bool
	indentUnit string // what the settings say, "" for nothing
	tabWidth   int    // what the settings say, 0 for nothing
	crlf       bool
	stamp      diskStamp // file state at the last Open/Save/Reload

	undo, redo []snapshot
	lastEdit   editKind

	views []*Buffer // every view of this Doc
	pool  *Pool     // the Pool it is kept in, or nil
	key   string    // its key in pool
}

// New returns an empty, unnamed buffer.
func New() *Buffer {
	doc := Doc{
		Lines:      [][]rune{{}},
		Path:       "",
		Dirty:      false,
		ReadOnly:   false,
		Refused:    false,
		Locked:     false,
		NotUTF8:    false,
		Version:    0,
		UseTabs:    false,
		indentUnit: "",
		tabWidth:   0,
		crlf:       false,
		stamp:      diskStamp{mod: time.Time{}, size: 0, exists: false},
		undo:       nil,
		redo:       nil,
		lastEdit:   0,
		views:      nil,
		pool:       nil,
		key:        "",
	}
	d := &doc
	return d.NewView()
}

// NewReadOnly returns a read-only buffer holding text, named path (for its
// name and its syntax) but not bound to the file: it is never saved or
// reloaded.
func NewReadOnly(path, text string) *Buffer {
	doc := Doc{
		Path:       path,
		Lines:      splitLines([]rune(strings.ReplaceAll(text, "\r\n", "\n"))),
		ReadOnly:   true,
		Dirty:      false,
		Refused:    false,
		Locked:     false,
		NotUTF8:    false,
		Version:    0,
		UseTabs:    false,
		indentUnit: "",
		tabWidth:   0,
		crlf:       false,
		stamp:      diskStamp{mod: time.Time{}, size: 0, exists: false},
		undo:       nil,
		redo:       nil,
		lastEdit:   0,
		views:      nil,
		pool:       nil,
		key:        "",
	}
	d := &doc
	return d.NewView()
}

// Refuse reports whether the buffer takes no edits (ReadOnly, Locked, NotUTF8), noting the refused edit for
// the editor to tell.
func (b *Buffer) Refuse() bool {
	no := b.ReadOnly || b.Locked || b.NotUTF8
	if no {
		b.Refused = true
	}
	return no
}

// NewView is a new view of d, with its cursor at the start and its own scroll
// position.
func (d *Doc) NewView() *Buffer {
	buffer := Buffer{
		Doc:        d,
		seen:       d.Version,
		Cur:        Pos{Row: 0, Col: 0},
		Anchor:     nil,
		lineSel:    nil,
		drag:       nil,
		ScrollRow:  0,
		ScrollCol:  0,
		wantVis:    0,
		extra:      nil,
		looping:    false,
		batchBegun: false,
		all:        nil,
		active:     0,
		marks:      nil,
	}
	b := &buffer
	d.views = append(d.views, b)
	return b
}

// Release ends this view. The Doc goes away with its last view, and the edits
// it holds with it: whoever closes the last view of an unsaved file has asked
// for that. A view must not be used after it.
func (b *Buffer) Release() {
	d := b.Doc
	if d.pool != nil {
		d.pool.mu.Lock()
		defer d.pool.mu.Unlock()
	}
	d.views = slices.DeleteFunc(d.views, func(v *Buffer) bool { return v == b })
	if len(d.views) == 0 && d.pool != nil && d.pool.docs[d.key] == d {
		delete(d.pool.docs, d.key)
	}
}

// Views is how many views the Doc has: more than one when several cores have
// the file open.
func (b *Buffer) Views() int { return len(b.views) }

// Settle makes the cursors of this view fit the text after another view
// replaced it in a way that does not tell where they went (undo, a reload).
func (b *Buffer) Settle() {
	if b.seen == b.Version {
		return
	}
	b.seen = b.Version
	fit := func(p Pos) Pos {
		p.Row = clampInt(p.Row, 0, len(b.Lines)-1)
		p.Col = clampInt(p.Col, 0, len(b.Lines[p.Row]))
		return p
	}
	if b.Anchor != nil {
		a := fit(*b.Anchor)
		b.Anchor = &a
	}
	for i := range b.extra {
		b.extra[i].Cur = fit(b.extra[i].Cur)
		b.extra[i].Anchor = fit(b.extra[i].Anchor)
	}
	for _, m := range b.marks {
		m.Pos = fit(m.Pos)
	}
	b.ScrollRow = clampInt(b.ScrollRow, 0, len(b.Lines)-1)
	if old := b.Cur; true {
		b.Cur.Row = clampInt(b.Cur.Row, 0, len(b.Lines)-1)
		b.Cur.Col = clampInt(b.Cur.Col, 0, len(b.Lines[b.Cur.Row]))
		if b.Cur != old {
			b.syncWant()
		}
	}
}

// shiftPeers moves the cursors and marks of the other views of the Doc as the
// edit f describes.
func (b *Buffer) shiftPeers(f func(Pos) Pos, atStart func(Pos) bool) {
	for _, v := range b.views {
		if v == b {
			continue
		}
		v.Cur = f(v.Cur)
		if v.Anchor != nil {
			a := f(*v.Anchor)
			v.Anchor = &a
		}
		for i := range v.extra {
			v.extra[i].Cur = f(v.extra[i].Cur)
			v.extra[i].Anchor = f(v.extra[i].Anchor)
		}
		v.shiftMarks(f, atStart)
	}
}

// diskStamp identifies a file's on-disk state well enough to notice that
// another process rewrote it.
type diskStamp struct {
	mod    time.Time
	size   int64
	exists bool
}

func statStamp(path string) diskStamp {
	st, err := os.Stat(path)
	if err != nil {
		return diskStamp{mod: time.Time{}, size: 0, exists: false}
	}
	return diskStamp{mod: st.ModTime(), size: st.Size(), exists: true}
}

// DiskChanged reports whether the file was modified on disk since it was last
// read or written by this buffer. A file that no longer exists is not reported.
func (b *Buffer) DiskChanged() bool {
	if b.ReadOnly {
		return false
	}
	if b.Path == "" {
		return false
	}
	now := statStamp(b.Path)
	// a vanished file is not a change to follow: reloading would empty the buffer
	return now.exists && now != b.stamp
}

// Open reads a file into a new buffer. A missing file yields an empty buffer
// bound to that path.
func Open(path string) (*Buffer, error) {
	b := New()
	b.Path = path
	b.readTabs()
	b.stamp = statStamp(path)
	data, err := regular.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return b, nil
	}
	if err != nil {
		return nil, err
	}
	probe := data
	if len(probe) > 8000 {
		probe = probe[:8000]
	}
	if bytes.IndexByte(probe, 0) >= 0 {
		return nil, msg.Err(dict.Dict.BufferBinary)
	}
	b.NotUTF8 = !utf8.Valid(data)
	text := string(data)
	if strings.Contains(text, "\r\n") {
		b.crlf = true
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}
	b.Lines = splitLines([]rune(text))
	b.readTabs()
	return b, nil
}

func prefersTabs(path string) bool {
	base := filepath.Base(path)
	return filepath.Ext(path) == ".go" || base == "Makefile" || base == "makefile" || base == "go.mod"
}

// Name is the label shown in tabs.
func (b *Buffer) Name() string {
	if b.Path == "" {
		return "Untitled"
	}
	return filepath.Base(b.Path)
}

// Text returns the whole buffer as a string using "\n" line endings.
func (b *Buffer) Text() string {
	var sb strings.Builder
	for i, l := range b.Lines {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(string(l))
	}
	return sb.String()
}

// Encoded is the buffer as Save writes it: with the file's own line endings.
func (b *Buffer) Encoded() string {
	text := b.Text()
	if b.crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

// Save writes the buffer to its path.
func (b *Buffer) Save() error {
	if b.ReadOnly {
		return msg.Err(dict.Dict.BufferReadOnly)
	}
	if b.NotUTF8 {
		return msg.Err(dict.Dict.BufferNotUTF8)
	}
	if b.Path == "" {
		return msg.Err(dict.Dict.BufferNoName)
	}
	text := b.Encoded()
	mode := os.FileMode(0o644)
	if st, err := os.Stat(b.Path); err == nil {
		mode = st.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(b.Path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(b.Path, []byte(text), mode); err != nil {
		return err
	}
	b.Dirty = false
	b.stamp = statStamp(b.Path)
	return nil
}

// ---- history ----

func (b *Buffer) snap() snapshot {
	return snapshot{lines: append([][]rune(nil), b.Lines...), cur: b.Cur}
}

// begin records an undo point. Consecutive edits of the same kind
// (typing, deleting) are grouped into one undo step.
func (b *Buffer) begin(kind editKind) {
	if b.looping {
		// one undo step for an edit applied to every cursor
		if b.batchBegun {
			b.Dirty = true
			b.Version++
			return
		}
		b.batchBegun = true
	} else {
		b.extra = nil // an edit we cannot apply to every cursor
	}
	if kind == editOther || kind != b.lastEdit {
		b.undo = append(b.undo, b.snap())
		if len(b.undo) > 1000 {
			b.undo = b.undo[1:]
		}
	}
	b.redo = nil
	b.lastEdit = kind
	b.Dirty = true
	b.Version++
}

// ForgetUndo makes the text as it is the first one: there is nothing to undo, and
// no change to save.
func (b *Buffer) ForgetUndo() {
	b.undo, b.redo, b.lastEdit = nil, nil, 0
	b.Dirty = false
}

// Undo reverts the last edit group.
func (b *Buffer) Undo() bool {
	if b.Refuse() {
		return false
	}
	if len(b.undo) == 0 {
		return false
	}
	b.redo = append(b.redo, b.snap())
	s := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]
	b.restore(s)
	return true
}

// Redo re-applies the last undone edit group.
func (b *Buffer) Redo() bool {
	if b.Refuse() {
		return false
	}
	if len(b.redo) == 0 {
		return false
	}
	b.undo = append(b.undo, b.snap())
	s := b.redo[len(b.redo)-1]
	b.redo = b.redo[:len(b.redo)-1]
	b.restore(s)
	return true
}

func (b *Buffer) restore(s snapshot) {
	b.Lines = s.lines
	b.Cur = s.cur
	b.Anchor = nil
	b.extra = nil
	b.marks = nil // the old text is gone, so the positions mean nothing
	b.lastEdit = editOther
	b.Dirty = true
	b.Version++
	b.clamp()
}

// ---- selection ----

// Selection returns the ordered selection range and whether one exists.
func (b *Buffer) Selection() (start, end Pos, ok bool) {
	if b.Anchor == nil || *b.Anchor == b.Cur {
		return Pos{Row: 0, Col: 0}, Pos{Row: 0, Col: 0}, false
	}
	a, c := *b.Anchor, b.Cur
	if c.Less(a) {
		return c, a, true
	}
	return a, c, true
}

// SelectedText returns the selected text, or "" when nothing is selected.
func (b *Buffer) SelectedText() string {
	s, e, ok := b.Selection()
	if !ok {
		return ""
	}
	return b.textRange(s, e)
}

func (b *Buffer) textRange(s, e Pos) string {
	if s.Row == e.Row {
		return string(b.Lines[s.Row][s.Col:e.Col])
	}
	var sb strings.Builder
	sb.WriteString(string(b.Lines[s.Row][s.Col:]))
	for r := s.Row + 1; r < e.Row; r++ {
		sb.WriteByte('\n')
		sb.WriteString(string(b.Lines[r]))
	}
	sb.WriteByte('\n')
	sb.WriteString(string(b.Lines[e.Row][:e.Col]))
	return sb.String()
}

// SelectAll selects the whole buffer.
func (b *Buffer) SelectAll() {
	b.lineSel = nil
	b.extra = nil
	pos := Pos{Row: 0, Col: 0}
	b.Anchor = &pos
	last := len(b.Lines) - 1
	b.Cur = Pos{Row: last, Col: len(b.Lines[last])}
}

// ClearSelection drops the selection.
func (b *Buffer) ClearSelection() {
	b.Anchor = nil
	b.lineSel = nil
}

// startSelect sets the anchor at the cursor if extend is true and there is
// none yet; clears it otherwise.
func (b *Buffer) startSelect(extend bool) {
	b.lineSel = nil
	if !extend {
		b.Anchor = nil
		return
	}
	if b.Anchor == nil {
		a := b.Cur
		b.Anchor = &a
	}
}

// ---- editing ----

// Insert inserts text at the cursor, replacing any selection.
func (b *Buffer) Insert(text string) {
	if b.Refuse() {
		return
	}
	kind := editTyping
	if strings.ContainsRune(text, '\n') {
		kind = editOther
	}
	if _, _, ok := b.Selection(); ok {
		kind = editOther
	}
	b.insertWith(kind, text)
}

// bracketPairs maps an opening bracket to its closing one.
var bracketPairs = map[rune]rune{'(': ')', '{': '}', '[': ']'}

func isCloser(r rune) bool {
	for _, c := range bracketPairs {
		if c == r {
			return true
		}
	}
	return false
}

// TypeRune inserts one typed rune. An opening bracket also inserts the
// closing one and leaves the cursor between them (or wraps the selection);
// a closing bracket right before the cursor is stepped over.
func (b *Buffer) TypeRune(r rune) {
	if b.Refuse() {
		return
	}
	if closer, ok := bracketPairs[r]; ok {
		if s, e, sel := b.Selection(); sel {
			text := b.textRange(s, e)
			b.begin(editOther)
			b.deleteSelection()
			b.insertRaw([]rune(string(r) + text + string(closer)))
			from := Pos{Row: s.Row, Col: s.Col + 1}
			to := b.Cur
			to.Col--
			b.Anchor, b.Cur = &from, to
			b.syncWant()
			return
		}
		b.Insert(string(r) + string(closer))
		b.Cur.Col--
		b.syncWant()
		return
	}
	if isCloser(r) {
		if _, _, sel := b.Selection(); !sel {
			if line := b.Lines[b.Cur.Row]; b.Cur.Col < len(line) && line[b.Cur.Col] == r {
				b.Anchor = nil
				b.Cur.Col++
				b.syncWant()
				return
			}
		}
	}
	b.Insert(string(r))
}

// InsertBlock inserts text (e.g. a paste) as its own undo step.
func (b *Buffer) InsertBlock(text string) {
	if b.Refuse() {
		return
	}
	b.insertWith(editOther, text)
}

func (b *Buffer) insertWith(kind editKind, text string) {
	b.begin(kind)
	b.deleteSelection()
	b.insertRaw([]rune(strings.ReplaceAll(text, "\r\n", "\n")))
}

func (b *Buffer) insertRaw(text []rune) {
	start := b.Cur
	defer func() {
		f := func(p Pos) Pos { return shiftInsert(p, start, b.Cur) }
		b.shiftOthers(f)
		b.shiftMarks(f, func(p Pos) bool { return p == start })
		b.shiftPeers(f, func(p Pos) bool { return p == start })
	}()
	parts := splitLines(text)
	line := b.Lines[b.Cur.Row]
	before, after := line[:b.Cur.Col], line[b.Cur.Col:]
	if len(parts) == 1 {
		b.Lines[b.Cur.Row] = concat(before, parts[0], after)
		b.Cur.Col += len(parts[0])
	} else {
		n := len(parts)
		repl := make([][]rune, n)
		repl[0] = concat(before, parts[0])
		for i := 1; i < n-1; i++ {
			repl[i] = parts[i]
		}
		repl[n-1] = concat(parts[n-1], after)
		lines := make([][]rune, 0, len(b.Lines)+n-1)
		lines = append(lines, b.Lines[:b.Cur.Row]...)
		lines = append(lines, repl...)
		lines = append(lines, b.Lines[b.Cur.Row+1:]...)
		b.Lines = lines
		b.Cur = Pos{Row: b.Cur.Row + n - 1, Col: len(parts[n-1])}
	}
	b.Anchor = nil
	b.syncWant()
}

// After a character in indentOpeners a new line is indented one level deeper;
// before a character in indentClosers too (see OpenLine).
const (
	indentOpeners = "{[(:"
	indentClosers = "}])"
)

// Newline inserts a line break, copying the current line's indentation.
func (b *Buffer) Newline() {
	if b.Refuse() {
		return
	}
	line := b.Lines[b.Cur.Row]
	indent := leadingSpace(line)
	if len(indent) > b.Cur.Col {
		indent = indent[:b.Cur.Col]
	}
	extra := ""
	if b.Cur.Col > 0 && strings.ContainsRune(indentOpeners, line[b.Cur.Col-1]) {
		extra = b.IndentUnit()
	}
	// Between a bracket pair, keep the closing bracket on its own line at the
	// original indentation and leave the cursor on the indented line between.
	if _, _, sel := b.Selection(); !sel && extra != "" && b.Cur.Col < len(line) {
		if c, ok := bracketPairs[line[b.Cur.Col-1]]; ok && line[b.Cur.Col] == c {
			b.Insert("\n" + string(indent) + extra + "\n" + string(indent))
			b.Cur = Pos{Row: b.Cur.Row - 1, Col: len(indent) + len([]rune(extra))}
			b.syncWant()
			return
		}
	}
	b.Insert("\n" + string(indent) + extra)
}

// Indent inserts indentation; with a multi-line selection it indents every
// selected line.
func (b *Buffer) Indent() {
	if b.Refuse() {
		return
	}
	s, e, ok := b.Selection()
	if !ok || s.Row == e.Row {
		unit := b.IndentUnit()
		if unit == "\t" {
			b.Insert("\t")
			return
		}
		vis := b.VisualCol(b.Cur)
		b.Insert(strings.Repeat(" ", len(unit)-vis%len(unit)))
		return
	}
	b.begin(editOther)
	unit := []rune(b.IndentUnit())
	for r := s.Row; r <= e.Row; r++ {
		if r == e.Row && e.Col == 0 {
			break
		}
		b.Lines[r] = concat(unit, b.Lines[r])
	}
	pos := Pos{Row: s.Row, Col: 0}
	b.Anchor = &pos
	b.Cur = Pos{Row: e.Row, Col: len(b.Lines[e.Row])}
}

// Outdent removes one level of indentation from the current or selected lines.
func (b *Buffer) Outdent() {
	if b.Refuse() {
		return
	}
	s, e, ok := b.Selection()
	if !ok {
		s, e = b.Cur, b.Cur
	}
	width := b.IndentWidth()
	b.begin(editOther)
	for r := s.Row; r <= e.Row; r++ {
		l := b.Lines[r]
		n := 0
		if len(l) > 0 && l[0] == '\t' {
			n = 1
		} else {
			for n < len(l) && n < width && l[n] == ' ' {
				n++
			}
		}
		b.Lines[r] = concat(l[n:])
		if r == b.Cur.Row {
			b.Cur.Col = max(0, b.Cur.Col-n)
		}
		if b.Anchor != nil && r == b.Anchor.Row {
			b.Anchor.Col = max(0, b.Anchor.Col-n)
		}
	}
}

// Backspace deletes the selection or the character before the cursor.
func (b *Buffer) Backspace() {
	if b.Refuse() {
		return
	}
	if _, _, ok := b.Selection(); ok {
		b.begin(editOther)
		b.deleteSelection()
		return
	}
	if b.Cur.Col == 0 && b.Cur.Row == 0 {
		return
	}
	b.begin(editDeleting)
	start := b.Cur
	if line := b.Lines[start.Row]; start.Col > 0 && start.Col < len(line) {
		// empty bracket pair: remove both
		if closer, ok := bracketPairs[line[start.Col-1]]; ok && line[start.Col] == closer {
			b.deleteRange(Pos{Row: start.Row, Col: start.Col - 1}, Pos{Row: start.Row, Col: start.Col + 1})
			return
		}
	}
	if start.Col > 0 {
		start.Col = PrevCol(b.Lines[start.Row], start.Col)
	} else {
		start.Row--
		start.Col = len(b.Lines[start.Row])
	}
	b.deleteRange(start, b.Cur)
}

// Delete deletes the selection or the character after the cursor.
func (b *Buffer) Delete() {
	if b.Refuse() {
		return
	}
	if _, _, ok := b.Selection(); ok {
		b.begin(editOther)
		b.deleteSelection()
		return
	}
	end := b.Cur
	if end.Col < len(b.Lines[end.Row]) {
		end.Col = NextCol(b.Lines[end.Row], end.Col)
	} else if end.Row < len(b.Lines)-1 {
		end = Pos{Row: end.Row + 1, Col: 0}
	} else {
		return
	}
	b.begin(editDeleting)
	b.deleteRange(b.Cur, end)
}

// MoveLine swaps the current line with the one above (dir=-1) or below (dir=1).
func (b *Buffer) MoveLine(dir int) {
	if b.Refuse() {
		return
	}
	r := b.Cur.Row
	t := r + dir
	if t < 0 || t >= len(b.Lines) {
		return
	}
	b.begin(editOther)
	b.Lines[r], b.Lines[t] = b.Lines[t], b.Lines[r]
	b.Cur.Row = t
	b.Anchor = nil
}

// ToggleComment adds or removes a line comment prefix on the current or
// selected lines.
func (b *Buffer) ToggleComment(prefix string) {
	if b.Refuse() {
		return
	}
	if prefix == "" {
		return
	}
	s, e, ok := b.Selection()
	if !ok {
		s, e = b.Cur, b.Cur
	}
	if ok && e.Col == 0 && e.Row > s.Row {
		e.Row--
	}
	p := []rune(prefix + " ")
	allCommented := true
	for r := s.Row; r <= e.Row; r++ {
		t := strings.TrimLeftFunc(string(b.Lines[r]), unicode.IsSpace)
		if t != "" && !strings.HasPrefix(t, prefix) {
			allCommented = false
		}
	}
	b.begin(editOther)
	for r := s.Row; r <= e.Row; r++ {
		l := b.Lines[r]
		ind := len(leadingSpace(l))
		rest := string(l[ind:])
		if rest == "" {
			continue
		}
		if allCommented {
			rest = strings.TrimPrefix(rest, prefix)
			rest = strings.TrimPrefix(rest, " ")
			b.Lines[r] = concat(l[:ind], []rune(rest))
		} else {
			b.Lines[r] = concat(l[:ind], p, l[ind:])
		}
	}
	b.Anchor = nil
	b.clamp()
}

func (b *Buffer) deleteSelection() {
	s, e, ok := b.Selection()
	if !ok {
		return
	}
	b.deleteRange(s, e)
}

func (b *Buffer) deleteRange(s, e Pos) {
	b.shiftOthers(func(p Pos) Pos { return shiftDelete(p, s, e) })
	b.shiftMarks(func(p Pos) Pos { return shiftDelete(p, s, e) }, func(Pos) bool { return false })
	b.shiftPeers(func(p Pos) Pos { return shiftDelete(p, s, e) }, func(Pos) bool { return false })
	merged := concat(b.Lines[s.Row][:s.Col], b.Lines[e.Row][e.Col:])
	lines := make([][]rune, 0, len(b.Lines)-(e.Row-s.Row))
	lines = append(lines, b.Lines[:s.Row]...)
	lines = append(lines, merged)
	lines = append(lines, b.Lines[e.Row+1:]...)
	b.Lines = lines
	b.Cur = s
	b.Anchor = nil
	b.syncWant()
}

// ---- movement ----

// Move describes a cursor motion.
type Move int

const (
	Left Move = iota
	Right
	Up
	Down
	Home
	End
	WordLeft
	WordRight
	DocStart
	DocEnd
)

// MoveCursor moves the cursor; extend keeps or starts a selection.
func (b *Buffer) MoveCursor(m Move, extend bool) {
	_, _, hadSel := b.Selection()
	if !extend && hadSel && (m == Left || m == Right) {
		s, e, _ := b.Selection()
		if m == Left {
			b.Cur = s
		} else {
			b.Cur = e
		}
		b.Anchor = nil
		b.syncWant()
		b.lastEdit = editOther
		return
	}
	b.startSelect(extend)
	b.lastEdit = editOther
	switch m {
	case Left:
		if b.Cur.Col > 0 {
			b.Cur.Col = PrevCol(b.Lines[b.Cur.Row], b.Cur.Col)
		} else if b.Cur.Row > 0 {
			b.Cur.Row--
			b.Cur.Col = len(b.Lines[b.Cur.Row])
		}
	case Right:
		if b.Cur.Col < len(b.Lines[b.Cur.Row]) {
			b.Cur.Col = NextCol(b.Lines[b.Cur.Row], b.Cur.Col)
		} else if b.Cur.Row < len(b.Lines)-1 {
			b.Cur = Pos{Row: b.Cur.Row + 1, Col: 0}
		}
	case Up:
		if b.Cur.Row == 0 {
			b.Cur.Col = 0
		} else {
			b.Cur.Row--
			b.Cur.Col = ColFromVisual(b.Lines[b.Cur.Row], b.wantVis, b.TabWidth())
		}
		return
	case Down:
		if b.Cur.Row == len(b.Lines)-1 {
			b.Cur.Col = len(b.Lines[b.Cur.Row])
		} else {
			b.Cur.Row++
			b.Cur.Col = ColFromVisual(b.Lines[b.Cur.Row], b.wantVis, b.TabWidth())
		}
		return
	case Home:
		// Smart home: first non-blank, then column 0.
		ind := len(leadingSpace(b.Lines[b.Cur.Row]))
		if b.Cur.Col == ind {
			b.Cur.Col = 0
		} else {
			b.Cur.Col = ind
		}
	case End:
		b.Cur.Col = len(b.Lines[b.Cur.Row])
	case WordLeft:
		b.wordLeft()
	case WordRight:
		b.wordRight()
	case DocStart:
		b.Cur = Pos{Row: 0, Col: 0}
	case DocEnd:
		last := len(b.Lines) - 1
		b.Cur = Pos{Row: last, Col: len(b.Lines[last])}
	}
	b.syncWant()
}

// MoveLines moves the cursor n lines (negative = up), used for paging.
func (b *Buffer) MoveLines(n int, extend bool) {
	b.startSelect(extend)
	b.lastEdit = editOther
	b.Cur.Row = clampInt(b.Cur.Row+n, 0, len(b.Lines)-1)
	b.Cur.Col = ColFromVisual(b.Lines[b.Cur.Row], b.wantVis, b.TabWidth())
}

// SetCursor places the cursor at a row and screen column.
func (b *Buffer) SetCursor(row, vis int, extend bool) {
	if !b.looping {
		b.extra = nil
	}
	b.startSelect(extend)
	b.lastEdit = editOther
	b.Cur.Row = clampInt(row, 0, len(b.Lines)-1)
	b.Cur.Col = ColFromVisual(b.Lines[b.Cur.Row], vis, b.TabWidth())
	b.syncWant()
}

// StartDrag places the cursor at a row and screen column for a mouse press and
// remembers the character under the pointer, the one the drag that may follow
// starts on. The cursor goes where SetCursor puts it.
func (b *Buffer) StartDrag(row, vis int) {
	b.SetCursor(row, vis, false)
	line := b.Lines[b.Cur.Row]
	col, ok := charAtVisual(line, vis, b.TabWidth())
	s := Pos{Row: b.Cur.Row, Col: col}
	e := s
	if ok {
		e.Col = NextCol(line, col)
	}
	dragOrigin2 := dragOrigin{start: s, end: e}
	b.drag = &dragOrigin2
}

// SetCursorBeside puts the cursor on the side of the character under the pointer
// that the pointer is nearer to, for a cursor that is between two characters. It
// is for use right after StartDrag with the same vis; a drag that follows still
// starts on that character. right says that the pointer is on the right half of
// the screen column.
func (b *Buffer) SetCursorBeside(vis int, right bool) {
	line := b.Lines[b.Cur.Row]
	col, ok := charAtVisual(line, vis, b.TabWidth())
	if ok {
		// in quarters of a screen column: the pointer is in the middle of its half
		tab := b.TabWidth()
		at := 4*(vis-VisualCol(line, col, tab)) + 1
		if right {
			at += 2
		}
		if next := NextCol(line, col); at > 2*(VisualCol(line, next, tab)-VisualCol(line, col, tab)) {
			col = next
		}
	}
	b.Cur.Col = col
	b.syncWant()
}

// SelectWordAtCursor selects the word under the cursor, the range `miw`
// selects, for a double click. It is for use right after StartDrag. It reports
// false, leaving the selection as it is, when the cursor is not on a character
// (past the end of the line). A drag that follows (SetCursorDrag) goes on from
// the word, not from the one character.
func (b *Buffer) SelectWordAtCursor() bool {
	if !b.SelectTextObject('w', false) {
		return false
	}
	dragOrigin2 := dragOrigin{start: *b.Anchor, end: b.Cur}
	b.drag = &dragOrigin2
	return true
}

// SetCursorDrag extends the selection to the pointer at a row and screen
// column while the mouse button is held, so that the character the drag
// started on (see StartDrag) and the character under the pointer are both
// selected, whichever way the drag goes: dragging forward the cursor goes after
// the character under the pointer, dragging backward the anchor goes after the
// character the drag started on. A pointer past the end of the line stays at
// the end. The text may have got shorter since the drag started: where that was
// is kept inside it.
func (b *Buffer) SetCursorDrag(row, vis int) {
	d := dragOrigin{start: b.Cur, end: b.Cur}
	if b.drag != nil {
		d = dragOrigin{start: b.ClampPos(b.drag.start), end: b.ClampPos(b.drag.end)}
	}
	b.SetCursor(row, vis, true)
	pos := Pos{Row: d.start.Row, Col: d.start.Col}
	b.Anchor = &pos
	if col, ok := charAtVisual(b.Lines[b.Cur.Row], vis, b.TabWidth()); ok {
		if p := (Pos{Row: b.Cur.Row, Col: col}); !p.Less(d.start) {
			b.Cur.Col = NextCol(b.Lines[b.Cur.Row], col)
		} else {
			b.Cur.Col = col
			a := d.end
			b.Anchor = &a
		}
		b.syncWant()
	} else if b.Cur.Less(d.start) {
		a := d.end
		b.Anchor = &a
	}
}

// dragOrigin is where a mouse drag started: the position before the character
// the click landed on, and the position after it.
type dragOrigin struct{ start, end Pos }

// charAtVisual returns the start of the character that covers screen column
// vis; ok is false when vis is at or past the end of the line.
func charAtVisual(line []rune, vis, tab int) (col int, ok bool) {
	v := 0
	for i, r := range line {
		w := RuneWidth(r, v, tab)
		if v+w > vis {
			return startCol(line, i), true
		}
		v += w
	}
	return len(line), false
}

// GotoLine moves the cursor to a 1-based line number.
func (b *Buffer) GotoLine(n int) {
	b.extra = nil
	b.Anchor = nil
	b.Cur = Pos{Row: clampInt(n-1, 0, len(b.Lines)-1), Col: 0}
	b.syncWant()
}

// SelectRange selects [s, e) and puts the cursor at e.
func (b *Buffer) SelectRange(s, e Pos) {
	a := s
	b.Anchor = &a
	b.Cur = e
	b.syncWant()
}

func (b *Buffer) wordLeft() {
	if b.Cur.Col == 0 {
		b.MoveCursor(Left, b.Anchor != nil)
		return
	}
	l := b.Lines[b.Cur.Row]
	c := b.Cur.Col
	for c > 0 && unicode.IsSpace(l[c-1]) {
		c--
	}
	if c > 0 && isWord(l[c-1]) {
		for c > 0 && isWord(l[c-1]) {
			c--
		}
	} else if c > 0 {
		c--
	}
	b.Cur.Col = startCol(l, c)
}

func (b *Buffer) wordRight() {
	l := b.Lines[b.Cur.Row]
	if b.Cur.Col == len(l) {
		b.MoveCursor(Right, b.Anchor != nil)
		return
	}
	c := b.Cur.Col
	for c < len(l) && unicode.IsSpace(l[c]) {
		c++
	}
	if c < len(l) && isWord(l[c]) {
		for c < len(l) && isWord(l[c]) {
			c++
		}
	} else if c < len(l) {
		c++
	}
	b.Cur.Col = endCol(l, c)
}

func (b *Buffer) syncWant() {
	b.wantVis = b.VisualCol(b.Cur)
}

func (b *Buffer) clamp() {
	b.Cur.Row = clampInt(b.Cur.Row, 0, len(b.Lines)-1)
	b.Cur.Col = clampInt(b.Cur.Col, 0, len(b.Lines[b.Cur.Row]))
	b.syncWant()
}

// ---- coming back ----

// Spot is where a view of a text is: its cursors with what they select, and its
// scroll.
type Spot struct {
	main     Range
	extra    []Range
	row, col int // of the scroll
	ver      int // the version of the text
}

// Cur is where the main cursor is in s, and Start where what it selects begins.
func (s Spot) Cur() Pos   { return s.main.Cur }
func (s Spot) Start() Pos { return s.main.Start() }

// Spot is where b is now.
func (b *Buffer) Spot() Spot {
	return Spot{main: b.primaryRange(), extra: b.Extra(), row: b.ScrollRow, col: b.ScrollCol, ver: b.Version}
}

// GoBack brings b back to s, a Spot of it. When the text has changed since, the
// cursors are brought into it.
func (b *Buffer) GoBack(s Spot) {
	b.load(s.main)
	b.extra = append([]Range(nil), s.extra...)
	b.ScrollRow, b.ScrollCol = s.row, s.col
	b.seen = s.ver
	b.Settle()
}

// Place puts the cursor of b at cur, with what it selects from anchor on (nil:
// nothing), and its scroll at top and left. They may be from another time: what
// is outside of the text is brought into it.
func (b *Buffer) Place(cur Pos, anchor *Pos, top, left int) {
	b.extra, b.Anchor = nil, nil
	b.Cur = b.ClampPos(cur)
	if anchor != nil {
		a := b.ClampPos(*anchor)
		b.Anchor = &a
	}
	b.syncWant()
	b.ScrollRow, b.ScrollCol = clampInt(top, 0, len(b.Lines)-1), max(0, left)
}

// ---- helpers ----

// NarrowAmbiguous has the characters of ambiguous width (→, …, ●, ※) measured as
// one cell in every locale. Until it is called they are two in a Chinese, Japanese
// or Korean one, as its terminals may draw them. It is for a UI that draws them in
// one, which calls it before anything is measured.
func NarrowAmbiguous() { runewidth.DefaultCondition.EastAsianWidth = false }

// RuneWidth is the screen width of r at screen column vis, where a tab takes up to tab
// columns.
func RuneWidth(r rune, vis, tab int) int {
	if r == '\t' {
		return tab - vis%tab
	}
	w := runewidth.RuneWidth(r)
	if w == 0 {
		return 1
	}
	return w
}

// VisualCol is the screen column of p.
func (b *Buffer) VisualCol(p Pos) int { return VisualCol(b.Lines[p.Row], p.Col, b.TabWidth()) }

// VisualCol converts a rune index into a screen column. tab is the width of a tab.
func VisualCol(line []rune, col, tab int) int {
	vis := 0
	for i := 0; i < col && i < len(line); i++ {
		vis += RuneWidth(line[i], vis, tab)
	}
	return vis
}

// ColFromVisual converts a screen column into the nearest rune index between two
// characters. tab is the width of a tab.
func ColFromVisual(line []rune, target, tab int) int {
	col := runeFromVisual(line, target, tab)
	start := startCol(line, col)
	if start == col {
		return col
	}
	end := NextCol(line, col)
	if from := VisualCol(line, start, tab); target-from <= (VisualCol(line, end, tab)-from)/2 {
		return start
	}
	return end
}

// runeFromVisual converts a screen column into the nearest rune index.
func runeFromVisual(line []rune, target, tab int) int {
	vis := 0
	for i, r := range line {
		w := RuneWidth(r, vis, tab)
		if vis+w > target {
			if target-vis > w/2 {
				return i + 1
			}
			return i
		}
		vis += w
	}
	return len(line)
}

func splitLines(text []rune) [][]rune {
	var out [][]rune
	start := 0
	for i, r := range text {
		if r == '\n' {
			out = append(out, concat(text[start:i]))
			start = i + 1
		}
	}
	return append(out, concat(text[start:]))
}

// concat always allocates, so stored lines never share backing arrays.
func concat(parts ...[]rune) []rune {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]rune, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func leadingSpace(l []rune) []rune {
	i := 0
	for i < len(l) && (l[i] == ' ' || l[i] == '\t') {
		i++
	}
	return l[:i]
}

// WordRange returns the half-open column range of the word around col. A
// character that is not part of a word is a range of its own.
func WordRange(line []rune, col int) (start, end int) {
	if col < 0 || col >= len(line) {
		return col, col
	}
	if !isWord(line[col]) {
		return col, col + 1
	}
	start, end = col, col+1
	for start > 0 && isWord(line[start-1]) {
		start--
	}
	for end < len(line) && isWord(line[end]) {
		end++
	}
	return start, end
}

func isWord(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ---- modal (Helix-style) helpers ----

// Edit replaces the text between Start and End.
type Edit struct {
	Start, End Pos
	Text       string
}

// ApplyEdits applies non-overlapping edits as one undo step.
func (b *Buffer) ApplyEdits(edits []Edit) {
	if b.Refuse() {
		return
	}
	if len(edits) == 0 {
		return
	}
	b.begin(editOther)
	// apply from the end so earlier positions stay valid; edits sharing a
	// start go last-first too, so an insert listed before a replace at the
	// same spot ends up in front of the replacement (LSP order)
	sorted := make([]Edit, len(edits))
	for i, e := range edits {
		sorted[len(edits)-1-i] = e
	}
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j-1].Start.Less(sorted[j].Start); j-- {
			sorted[j-1], sorted[j] = sorted[j], sorted[j-1]
		}
	}
	cur := b.Cur
	for _, e := range sorted {
		s, en := b.ClampPos(e.Start), b.ClampPos(e.End)
		if en.Less(s) {
			s, en = en, s
		}
		b.deleteRange(s, en)
		b.insertRaw([]rune(e.Text))
	}
	b.Cur = cur
	b.Anchor = nil
	b.clamp()
}

// ClampPos returns p limited to valid buffer positions.
func (b *Buffer) ClampPos(p Pos) Pos {
	p.Row = clampInt(p.Row, 0, len(b.Lines)-1)
	p.Col = clampInt(p.Col, 0, len(b.Lines[p.Row]))
	return p
}

// WordEnd moves the cursor just past the end of the next word.
func (b *Buffer) WordEnd(extend bool) {
	b.startSelect(extend)
	b.lastEdit = editOther
	l := b.Lines[b.Cur.Row]
	c := b.Cur.Col
	if c >= len(l) && b.Cur.Row < len(b.Lines)-1 {
		b.Cur = Pos{Row: b.Cur.Row + 1, Col: 0}
		l, c = b.Lines[b.Cur.Row], 0
	}
	for c < len(l) && unicode.IsSpace(l[c]) {
		c++
	}
	if c < len(l) && isWord(l[c]) {
		for c < len(l) && isWord(l[c]) {
			c++
		}
	} else {
		for c < len(l) && !isWord(l[c]) && !unicode.IsSpace(l[c]) {
			c++
		}
	}
	b.Cur.Col = endCol(l, c)
	b.syncWant()
}

// SelectWord selects from the cursor to the start of the next word (Helix
// "w") or to the start of the previous word (Helix "b").
func (b *Buffer) SelectWord(forward, extend bool) {
	b.lineSel = nil
	if !extend {
		b.Anchor = nil
	}
	if forward {
		b.startSelect(true)
		b.wordRight()
		l := b.Lines[b.Cur.Row]
		for b.Cur.Col < len(l) && unicode.IsSpace(l[b.Cur.Col]) {
			b.Cur.Col++
		}
	} else {
		b.startSelect(true)
		b.wordLeft()
	}
	b.lastEdit = editOther
	b.syncWant()
}

// SelectLine selects the current line (Helix "x"); repeated calls extend
// the selection by one line.
func (b *Buffer) SelectLine() {
	s, e, ok := b.Selection()
	last := len(b.Lines) - 1
	if ok && s.Col == 0 && e.Row > s.Row && e.Col == 0 {
		pos := Pos{Row: s.Row, Col: 0}
		b.Anchor = &pos
		b.Cur = b.lineEndPos(e.Row)
	} else if ok && s.Col == 0 && e.Row > s.Row && e == (Pos{Row: last, Col: len(b.Lines[last])}) {
		// already extended to the end of the last line
	} else {
		pos2 := Pos{Row: b.Cur.Row, Col: 0}
		b.Anchor = &pos2
		b.Cur = b.lineEndPos(b.Cur.Row)
	}
	lineSelection2 := lineSelection{anchor: *b.Anchor, cur: b.Cur, ver: b.Version}
	b.lineSel = &lineSelection2
	b.lastEdit = editOther
	b.syncWant()
}

// lineEndPos returns the position just after row's newline (or its end
// for the last line).
func (b *Buffer) lineEndPos(row int) Pos {
	if row+1 < len(b.Lines) {
		return Pos{Row: row + 1, Col: 0}
	}
	return Pos{Row: row, Col: len(b.Lines[row])}
}

// LineDeleteRange returns the range "d" should delete. It is the selection,
// except when the selection was made by SelectLine, covers the last line
// (possibly empty) and a previous line exists: the newline before it is
// included so the line disappears, and widened is true. Falls back to
// SelectionOrChar.
func (b *Buffer) LineDeleteRange() (s, e Pos, widened bool) {
	if b.Anchor != nil && b.lineSel != nil && b.lineSel.ver == b.Version && *b.Anchor == b.lineSel.anchor && b.Cur == b.lineSel.cur {
		s, e = *b.Anchor, b.Cur
		last := len(b.Lines) - 1
		if s.Col == 0 && s.Row > 0 && s.Row <= last && e == (Pos{Row: last, Col: len(b.Lines[last])}) {
			return Pos{Row: s.Row - 1, Col: len(b.Lines[s.Row-1])}, e, true
		}
	}
	s, e = b.SelectionOrChar()
	return s, e, false
}

// SelectionOrChar returns the selection, or the single character under the
// cursor when nothing is selected.
func (b *Buffer) SelectionOrChar() (Pos, Pos) {
	if s, e, ok := b.Selection(); ok {
		return s, e
	}
	s := b.Cur
	e := s
	if e.Col < len(b.Lines[e.Row]) {
		e.Col = NextCol(b.Lines[e.Row], e.Col)
	} else if e.Row+1 < len(b.Lines) {
		e = Pos{Row: e.Row + 1, Col: 0}
	}
	return s, e
}

// DeleteRange deletes [s, e) as one undo step and returns the removed text.
func (b *Buffer) DeleteRange(s, e Pos) string {
	if b.Refuse() {
		return ""
	}
	if !s.Less(e) {
		return ""
	}
	text := b.textRange(s, e)
	b.begin(editOther)
	b.deleteRange(s, e)
	return text
}

// TextRange returns the text in [s, e).
func (b *Buffer) TextRange(s, e Pos) string { return b.textRange(s, e) }

// InsertAt inserts text at p as one undo step, leaving the cursor after it.
func (b *Buffer) InsertAt(p Pos, text string) {
	if b.Refuse() {
		return
	}
	b.Anchor = nil
	b.Cur = b.ClampPos(p)
	b.InsertBlock(text)
}

// OpenLine inserts an empty line below (or above) the cursor, keeping the
// indentation, and moves the cursor onto it. Like Newline, the line is one
// level deeper inside a bracket: below a line that ends with an opener, and
// above a line that starts with a closer.
func (b *Buffer) OpenLine(below bool) {
	if b.Refuse() {
		return
	}
	row := b.Cur.Row
	line := b.Lines[row]
	indent := string(leadingSpace(line))
	if trimmed := strings.TrimSpace(string(line)); trimmed != "" {
		if below && strings.ContainsRune(indentOpeners, rune(trimmed[len(trimmed)-1])) ||
			!below && strings.ContainsRune(indentClosers, rune(trimmed[0])) {
			indent += b.IndentUnit()
		}
	}
	b.Anchor = nil
	if below {
		b.Cur = Pos{Row: row, Col: len(b.Lines[row])}
		b.InsertBlock("\n" + indent)
	} else {
		b.Cur = Pos{Row: row, Col: 0}
		b.InsertBlock(indent + "\n")
		b.Cur = Pos{Row: row, Col: len([]rune(indent))}
	}
	b.syncWant()
}

// ReplaceChars replaces every character of the selection (or the one under
// the cursor) with r.
func (b *Buffer) ReplaceChars(r rune) {
	if b.Refuse() {
		return
	}
	s, e := b.SelectionOrChar()
	if !s.Less(e) {
		return
	}
	var with []rune
	for i, line := range splitLines([]rune(b.textRange(s, e))) {
		if i > 0 {
			with = append(with, '\n')
		}
		for range clusters(line) {
			with = append(with, r)
		}
	}
	anchor := b.Anchor
	b.begin(editOther)
	b.deleteRange(s, e)
	b.insertRaw(with)
	if anchor != nil {
		b.Anchor = &s
	} else {
		b.Cur = s
	}
}

// FindChar moves to the next/previous occurrence of r on the current line.
// till stops one character before it. The cursor goes to the edge of the whole
// character r is in, marks included. Returns false when not found.
func (b *Buffer) FindChar(r rune, forward, till, extend bool) bool {
	l := b.Lines[b.Cur.Row]
	c := b.Cur.Col
	if forward {
		for i := c + 1; i < len(l); i++ {
			if l[i] == r {
				b.startSelect(extend)
				if till {
					b.Cur.Col = max(c, startCol(l, i))
				} else {
					b.Cur.Col = NextCol(l, i)
				}
				b.syncWant()
				return true
			}
		}
		return false
	}
	for i := c - 1; i >= 0; i-- {
		if l[i] == r {
			b.startSelect(extend)
			if till {
				b.Cur.Col = min(c, NextCol(l, i))
			} else {
				b.Cur.Col = startCol(l, i)
			}
			b.syncWant()
			return true
		}
	}
	return false
}

// MatchBracket jumps to the bracket matching the one under the cursor.
func (b *Buffer) MatchBracket(extend bool) {
	pairs := map[rune]rune{'(': ')', '[': ']', '{': '}', ')': '(', ']': '[', '}': '{'}
	l := b.Lines[b.Cur.Row]
	if b.Cur.Col >= len(l) {
		return
	}
	open := l[b.Cur.Col]
	close, ok := pairs[open]
	if !ok {
		return
	}
	forward := strings.ContainsRune("([{", open)
	depth := 0
	p := b.Cur
	for {
		if forward {
			p.Col++
			for p.Row < len(b.Lines) && p.Col >= len(b.Lines[p.Row]) {
				p.Row++
				p.Col = 0
				if p.Row < len(b.Lines) && len(b.Lines[p.Row]) > 0 {
					break
				}
			}
			if p.Row >= len(b.Lines) {
				return
			}
		} else {
			p.Col--
			for p.Col < 0 {
				p.Row--
				if p.Row < 0 {
					return
				}
				p.Col = len(b.Lines[p.Row]) - 1
			}
		}
		if p.Col >= len(b.Lines[p.Row]) {
			continue
		}
		c := b.Lines[p.Row][p.Col]
		switch c {
		case open:
			depth++
		case close:
			if depth == 0 {
				b.startSelect(extend)
				b.Cur = p
				b.syncWant()
				return
			}
			depth--
		}
	}
}

// JoinLines joins the current line (or selected lines) with the next.
func (b *Buffer) JoinLines() {
	if b.Refuse() {
		return
	}
	s, e, ok := b.Selection()
	if !ok {
		s, e = b.Cur, b.Cur
	}
	last := max(e.Row, s.Row+1)
	if e.Col == 0 && e.Row > s.Row+1 {
		last = e.Row - 1
	}
	if last >= len(b.Lines) {
		return
	}
	b.begin(editOther)
	joined := b.Lines[s.Row]
	for r := s.Row + 1; r <= last; r++ {
		next := []rune(strings.TrimLeft(string(b.Lines[r]), " \t"))
		joined = concat([]rune(strings.TrimRight(string(joined), " \t")), []rune(" "), next)
	}
	lines := make([][]rune, 0, len(b.Lines))
	lines = append(lines, b.Lines[:s.Row]...)
	lines = append(lines, joined)
	lines = append(lines, b.Lines[last+1:]...)
	b.Lines = lines
	b.Anchor = nil
	b.clamp()
}

// Reload re-reads the file from disk, discarding changes.
func (b *Buffer) Reload() error {
	if b.ReadOnly {
		return nil
	}
	nb, err := Open(b.Path)
	if err != nil {
		return err
	}
	b.begin(editOther)
	b.Lines = nb.Lines
	b.crlf = nb.crlf
	b.NotUTF8 = nb.NotUTF8
	b.UseTabs = nb.UseTabs
	b.stamp = nb.stamp
	b.Dirty = false
	b.Anchor = nil
	b.extra = nil
	b.clamp()
	return nil
}
