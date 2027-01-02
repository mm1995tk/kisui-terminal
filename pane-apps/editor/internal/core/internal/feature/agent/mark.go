package agent

import (
	"cmp"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/regular"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The marks of an agent (shj mark, #699): "look at this later", left on a
// line with a few words, which stay until the person removes them. A line
// with a mark has a purple ◆ before its number and its words on a row of
// their own under it (the note row), in the plain editor and in the diff view
// alike; CHANGES counts the marks of each file. The marks of a folder are
// kept in a file of the user's state directory, not in the repository, and
// are never sent to GitHub.
//
// A mark keeps its line's number and its line's text. When the file changes
// and the text is no longer on that line, the mark is shown on the nearest
// line that has the text, and on its own number when no line has it
// (PlaceMark).

// LineMark is one mark.
type LineMark struct {
	ID   string // made when it is put; tells the mark from others when its line has moved (in this shj or in another)
	Path string // the file, an absolute path
	Line int    // the line, 0-based, where it was put (or last found)
	Text string // the text of the line when it was put, to follow the line when the file changes
	Note string // the words of the agent, one line
}

// Marks is the marks of agents and the count of their changes.
type Marks struct {
	state *markState // nil until first needed (Read)
	gen   int        // bumped on every change of the marks; a diff view built before it is out of date
}

// markState is the marks of the folder the editor has open.
type markState struct {
	root string     // the folder they belong to
	file string     // where they are kept; "" = nowhere (no state directory)
	list []LineMark // sorted by path, then line
	gen  int        // the write of the file (markOps.gen) the list is up to
}

// markOp is one change of the marks (a mark added, removed or moved), applied
// to a list of marks: the editor's own, and the one in the marks file when it
// is written. Another shj may have the same folder open and have changed the
// file since this one read it; applying the change, not writing this one's
// whole list, keeps the other's changes.
type markOp func([]LineMark) []LineMark

// markOps is the changes of the marks not written to their files yet, by
// file, in the order they were made. A write that succeeds takes all of a
// file's changes, so a write that runs late finds none left and changes
// nothing; a write that fails leaves them for the next one.
//
// gen counts the writes of each file, so that the end of a write that reaches
// the editor after the end of a later one (the writes run off the main loop,
// and their ends may come in any order) is known to be out of date.
var markOps struct {
	sync.Mutex
	pending map[string][]markOp
	gen     map[string]int
}

// MarksWrite is the end of a write of the marks file: the marks the file has
// now (with the changes of other shjs), and Err when it failed.
type MarksWrite struct {
	File string
	Gen  int // the write (markOps.gen)
	List []LineMark
	Err  error
}

// MarksFile is where the marks of the folder root are kept: a file named by
// the folder under marks/ in the user's state directory (paths.StateDir), next to
// the list of trusted folders.
func MarksFile(o settings.Options, root string) (string, bool) {
	dir, ok := paths.StateDir(o)
	if !ok {
		return "", false
	}
	sum := sha256.Sum256([]byte(paths.Canonical(root)))
	return filepath.Join(dir, "marks", hex.EncodeToString(sum[:8])+".json"), true
}

// marksJSON is the marks file: the folder (for a person who looks into the
// file) and the marks, with lines 1-based as people write them.
type marksJSON struct {
	Folder string     `json:"folder"`
	Marks  []markJSON `json:"marks"`
}

type markJSON struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
	Note string `json:"note"`
}

// readMarks reads the marks kept for the folder root.
func readMarks(o settings.Options, root string) *markState {
	state := markState{
		root: root,
		file: "",
		list: nil,
		gen:  0,
	}
	s := &state
	file, ok := MarksFile(o, root)
	if !ok {
		return s
	}
	s.file = file
	markOps.Lock()
	s.gen = markOps.gen[file] // the ends of the writes before this read are out of date
	markOps.Unlock()
	s.list = ReadMarksFile(file)
	return s
}

// ReadMarksFile is the marks in file. A missing or broken file is no marks.
func ReadMarksFile(file string) []LineMark {
	data, err := regular.ReadFile(file)
	if err != nil {
		return nil
	}
	var in marksJSON
	if json.Unmarshal(data, &in) != nil {
		return nil
	}
	var list []LineMark
	for _, m := range in.Marks {
		if filepath.IsAbs(m.Path) && m.Line >= 1 {
			id := m.ID
			if id == "" { // written by hand: an ID that every shj makes alike from the mark
				sum := sha256.Sum256(fmt.Appendf(nil, "%s\x00%d\x00%s\x00%s", m.Path, m.Line, m.Text, m.Note))
				id = hex.EncodeToString(sum[:8])
			}
			list = append(list, LineMark{ID: id, Path: filepath.Clean(m.Path), Line: m.Line - 1, Text: m.Text, Note: m.Note})
		}
	}
	sortMarks(list)
	return list
}

// queueMarkOp keeps op for the next write of file.
func queueMarkOp(file string, op markOp) {
	markOps.Lock()
	defer markOps.Unlock()
	if markOps.pending == nil {
		markOps.pending = map[string][]markOp{}
	}
	markOps.pending[file] = append(markOps.pending[file], op)
}

// marksPending reports whether file has changes not written yet.
func marksPending(file string) bool {
	markOps.Lock()
	defer markOps.Unlock()
	return len(markOps.pending[file]) > 0
}

// writeMarks applies the changes kept for file (queueMarkOp) to the marks the
// file has now, and writes them (no file when no marks are left). The file is
// locked meanwhile, so that another shj does not write between the read and
// the write. The answer is the marks the file has after it. The changes are
// let go only when the file has them: when the write fails, they stay for the
// next write (and the one when the editor ends, Marks.Flush).
func writeMarks(file, root string) (list []LineMark, gen int, err error) {
	markOps.Lock()
	defer markOps.Unlock()
	if markOps.gen == nil {
		markOps.gen = map[string]int{}
	}
	markOps.gen[file]++
	list, err = writeMarksLocked(file, root, markOps.pending[file])
	if err == nil {
		delete(markOps.pending, file)
	}
	return list, markOps.gen[file], err
}

// writeMarksLocked is writeMarks with markOps held: it applies ops.
func writeMarksLocked(file, root string, ops []markOp) ([]LineMark, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(file+".lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return nil, err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	list := ReadMarksFile(file)
	if len(ops) == 0 {
		return list, nil
	}
	for _, op := range ops {
		list = op(list)
	}
	sortMarks(list)
	if len(list) == 0 {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			return list, err
		}
		return list, nil
	}
	marks := []markJSON{}
	for _, m := range list {
		marks = append(marks, markJSON{ID: m.ID, Path: m.Path, Line: m.Line + 1, Text: m.Text, Note: m.Note})
	}
	out := marksJSON{Folder: root, Marks: marks}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return list, err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return list, err
	}
	return list, os.Rename(tmp, file)
}

func sortMarks(list []LineMark) {
	slices.SortStableFunc(list, func(a, b LineMark) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line))
	})
}

// Gen counts the changes of the marks; a view built before it changed is out
// of date.
func (am *Marks) Gen() int { return am.gen }

// Read reads the marks of the folder root when they are first needed (and
// again when the folder changed); config gives the options that say where
// they are kept. Every other use of the marks comes after it. Single-file mode
// (single) has none: it has no folder of its own (its root is the folder of the
// file), and none of the keys of the marks (Space k).
func (am *Marks) Read(root string, single bool, config func() settings.Options) {
	switch {
	case single:
		if am.state == nil {
			state := markState{
				root: root,
				file: "",
				list: nil,
				gen:  0,
			}
			am.state = &state
		}
	case am.state == nil || am.state.root != root:
		am.state = readMarks(config(), root)
		am.gen++
	}
}

// List is the marks, sorted by path, then line.
func (am *Marks) List() []LineMark { return am.state.list }

// change applies op to the marks: the views built with the old ones are out of
// date, and the change is to be written to the marks file, unless they are kept
// in none.
func (am *Marks) change(op markOp) []Outcome {
	s := am.state
	am.gen++
	s.list = op(s.list)
	sortMarks(s.list)
	if s.file == "" {
		return nil
	}
	queueMarkOp(s.file, op)
	file, root := s.file, s.root
	return []Outcome{Save{Write: func() MarksWrite {
		list, gen, err := writeMarks(file, root)
		return MarksWrite{File: file, Gen: gen, List: list, Err: err}
	}}}
}

// Saved takes the marks the file has after the write w, which has the changes
// of other shjs too, unless changes of this one are still to be written (a
// later write brings them) or a later write has ended already (its marks are
// newer). It tells of a write that failed.
func (am *Marks) Saved(w MarksWrite) []Outcome {
	if w.Err != nil {
		return []Outcome{Notice{Msg: msg.T1(dict.Dict.MarkSaveFail, w.Err), Bad: true}}
	}
	s := am.state
	if w.File != s.file || w.Gen <= s.gen {
		return nil
	}
	s.gen = w.Gen
	if marksPending(s.file) || slices.Equal(w.List, s.list) {
		return nil
	}
	s.list = w.List
	am.gen++
	return nil
}

// Flush writes the changes of the marks not written yet, now: the editor
// is ending, and a write asked for by a save just before (:wq) may not have
// run yet.
func (am *Marks) Flush() {
	if s := am.state; s != nil && s.file != "" && marksPending(s.file) {
		_, _, _ = writeMarks(s.file, s.root) // the editor is ending: there is no status line to tell a failure on
	}
}

// PlaceMark is the line m is shown on in lines: its own line while that line
// still has m's text, the nearest line that has the text when the file
// changed, and its own line (or the last one) when no line has it.
func PlaceMark(m LineMark, lines [][]rune) int {
	if len(lines) == 0 {
		return 0
	}
	at := min(m.Line, len(lines)-1)
	if m.Line < len(lines) && string(lines[m.Line]) == m.Text {
		return m.Line
	}
	for d := 1; m.Line-d >= 0 || m.Line+d < len(lines); d++ {
		if i := m.Line - d; i >= 0 && i < len(lines) && string(lines[i]) == m.Text {
			return i
		}
		if i := m.Line + d; i < len(lines) && string(lines[i]) == m.Text {
			return i
		}
	}
	return at
}

// NotesOn is the marks on the file at path with lines: the note of each line
// that has one (several marks on one line join their notes). nil when it has
// none.
func (am *Marks) NotesOn(path string, lines [][]rune) map[int]string {
	var out map[int]string
	for _, m := range am.List() {
		if m.Path != path {
			continue
		}
		if out == nil {
			out = map[int]string{}
		}
		l := PlaceMark(m, lines)
		if n, ok := out[l]; ok {
			out[l] = n + " / " + m.Note
		} else {
			out[l] = m.Note
		}
	}
	return out
}

// Count is how many marks the file at path has.
func (am *Marks) Count(path string) int {
	n := 0
	for _, m := range am.List() {
		if m.Path == path {
			n++
		}
	}
	return n
}

// PlacedMark is a mark with the line it is shown on now.
type PlacedMark struct {
	LineMark
	At int
}

// Placed is every mark with the line it is shown on now in the lines that
// linesOf gives for its file, sorted by path and that line. A file whose lines
// are nil (it cannot be read) keeps the marks' own lines.
func (am *Marks) Placed(linesOf func(path string) [][]rune) []PlacedMark {
	var out []PlacedMark
	lines := map[string][][]rune{}
	for _, m := range am.List() {
		ls, ok := lines[m.Path]
		if !ok {
			ls = linesOf(m.Path)
			lines[m.Path] = ls
		}
		at := m.Line
		if ls != nil {
			at = PlaceMark(m, ls)
		}
		out = append(out, PlacedMark{LineMark: m, At: at})
	}
	slices.SortStableFunc(out, func(a, b PlacedMark) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.At, b.At))
	})
	return out
}

// ---- what the person does with the marks ----

// Step moves to the next of the marks ms (Marks.Placed; d = 1) or the previous
// one (d = -1) after line row of the file at path, going on into the next file
// and round from the last mark to the first.
func Step(ms []PlacedMark, path string, row, d int) []Outcome {
	if len(ms) == 0 {
		return said(msg.T(dict.Dict.MarkNone))
	}
	return []Outcome{Goto{Mark: ms[next(ms, path, row, d)]}}
}

// Choose lets the person pick one of the marks ms (Marks.Placed) to move to.
func Choose(ms []PlacedMark) []Outcome {
	if len(ms) == 0 {
		return said(msg.T(dict.Dict.MarkNone))
	}
	return []Outcome{Pick{Marks: ms}}
}

// next is the index in ms (not empty, sorted as Marks.Placed sorts them) of the
// next mark (d = 1) or the previous one (d = -1) after line row of the file
// at path, going on into the next file and round from the last mark to the
// first.
func next(ms []PlacedMark, path string, row, d int) int {
	after := func(m PlacedMark) bool { return m.Path > path || m.Path == path && m.At > row }
	before := func(m PlacedMark) bool { return m.Path < path || m.Path == path && m.At < row }
	i := slices.IndexFunc(ms, after)
	if d < 0 {
		i = -1
		for j, m := range slices.Backward(ms) {
			if before(m) {
				i = j
				break
			}
		}
		if i < 0 {
			i = len(ms) - 1
		}
	} else if i < 0 {
		i = 0
	}
	return i
}

// RemoveLine removes the marks shown on line row of the file at path with lines
// (the person has looked at them).
func (am *Marks) RemoveLine(path string, lines [][]rune, row int) []Outcome {
	var gone []LineMark
	for _, m := range am.List() {
		if m.Path == path && PlaceMark(m, lines) == row {
			gone = append(gone, m)
		}
	}
	if len(gone) == 0 {
		return said(msg.T(dict.Dict.MarkNoneLine))
	}
	return append(said(msg.T(dict.Dict.MarkRemoved)), am.change(removeOp(gone))...)
}

// RemoveFile removes the marks of the file at path.
func (am *Marks) RemoveFile(path string) []Outcome {
	n := am.Count(path)
	if n == 0 {
		return said(msg.T(dict.Dict.MarkNoneFile))
	}
	return append(said(msg.T1(dict.Dict.MarkCleared, n)), am.change(clearOp(path))...)
}

// Settle writes down where the marks of the file at path are now, when it is
// saved with lines: a mark whose line moved keeps its new number, so that it
// follows the next change from there.
func (am *Marks) Settle(path string, lines [][]rune) []Outcome {
	moved := map[string]int{} // the line each mark is on now, by its ID
	for _, m := range am.List() {
		if m.Path != path {
			continue
		}
		if l := PlaceMark(m, lines); l != m.Line && l < len(lines) && string(lines[l]) == m.Text {
			moved[m.ID] = l
		}
	}
	if len(moved) == 0 {
		return nil
	}
	return am.change(moveOp(moved))
}

// ---- what an agent asks of the marks (shj mark) ----

// MarkOf is the line and the note of a mark as the control socket gives them
// (shj mark add): one line, 1-based, with words. The answer is the reason when
// they are not written as they should be; whether the line is there is core's
// to check.
func MarkOf(path, line, text string) (p Pointer, note string, why msg.Msg) {
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || n < 1 {
		return PointerTo("", 0, 0), "", msg.T1(dict.Dict.ControlMarkBadLine, line)
	}
	note = strings.Join(strings.Fields(text), " ") // one line
	if note == "" {
		return PointerTo("", 0, 0), "", msg.T(dict.Dict.ControlMarkNoNote)
	}
	if !filepath.IsAbs(path) {
		return PointerTo("", 0, 0), "", msg.T(dict.Dict.ControlCantOpen).Add(path)
	}
	return PointerTo(path, n-1, n-1), note, msg.S("")
}

// Put puts a mark with note on the line p.Start of lines, the lines of the file
// as read for it; rel is the file's name as the person reads it. A mark already
// on the line takes the new note. The answer is the reason when the line is not
// there: core checked it with a read of its own, and the file may have got
// shorter since.
func (am *Marks) Put(p Pointer, rel string, lines [][]rune, note string) (msg.Msg, []Outcome) {
	if p.Start >= len(lines) {
		return msg.T3(dict.Dict.ControlPointOutside, p.Start+1, rel, len(lines)), nil
	}
	mk := LineMark{ID: newMarkID(), Path: p.Path, Line: p.Start, Text: string(lines[p.Start]), Note: note}
	return msg.S(""), am.change(putOp(mk, lines))
}

// Clear removes the marks of the file at path, or all of them when path is "",
// and gives how many this shj knew of. The change goes to the marks file even
// when that is none: another shj may have put some there since this one read it.
func (am *Marks) Clear(path string) (n int, outs []Outcome) {
	n = len(am.List())
	if path != "" {
		n = am.Count(path)
	}
	return n, am.change(clearOp(path))
}

// ---- the changes ----

// moveOp is the change that puts the marks of moved (by their IDs) on their new
// lines.
func moveOp(moved map[string]int) markOp {
	return func(list []LineMark) []LineMark {
		out := slices.Clone(list)
		for i, m := range out {
			if l, ok := moved[m.ID]; ok {
				out[i].Line = l
			}
		}
		return out
	}
}

// removeOp is the change that removes the marks gone, by their IDs: another
// shj may have moved them since.
func removeOp(gone []LineMark) markOp {
	return func(list []LineMark) []LineMark {
		return slices.DeleteFunc(slices.Clone(list), func(m LineMark) bool {
			return slices.ContainsFunc(gone, func(g LineMark) bool { return g.ID == m.ID })
		})
	}
}

// clearOp is the change that removes the marks of the file at path, or all of
// them when path is "".
func clearOp(path string) markOp {
	return func(list []LineMark) []LineMark {
		return slices.DeleteFunc(slices.Clone(list), func(m LineMark) bool { return path == "" || m.Path == path })
	}
}

// putOp is the change that puts mk, a mark made from lines: the marks on its
// line, whose note it takes, are found in the list the change is applied to,
// since the one in the file has the marks that another shj put there since
// this one read it.
func putOp(mk LineMark, lines [][]rune) markOp {
	// The change is applied again when the file is written, later: it keeps a
	// copy of the lines, since those of an open buffer change as it is edited.
	lines = slices.Clone(lines)
	for i, l := range lines {
		lines[i] = slices.Clone(l)
	}
	return func(list []LineMark) []LineMark {
		return append(slices.DeleteFunc(slices.Clone(list), func(o LineMark) bool {
			return o.ID == mk.ID || o.Path == mk.Path && PlaceMark(o, lines) == mk.Line
		}), mk)
	}
}

// newMarkID is the ID of a mark put now: random, so that the marks that two
// shjs put in one folder do not share one.
func newMarkID() string {
	var b [8]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read does not fail
	return hex.EncodeToString(b[:])
}
