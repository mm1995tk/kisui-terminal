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
	"strings"
	"sync"
	"syscall"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/paths"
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
	state *MarkState // nil until first needed
	gen   int        // bumped on every change of the marks; a diff view built before it is out of date
}

// MarkState is the marks of the folder the editor has open.
type MarkState struct {
	root string     // the folder they belong to (Core.Root when they were read)
	file string     // where they are kept; "" = nowhere (no state directory)
	list []LineMark // sorted by path, then line
	gen  int        // the write of the file (markOps.gen) the list is up to
}

// List is the marks, sorted by path, then line.
func (s *MarkState) List() []LineMark { return s.list }

// MarkOp is one change of the marks (a mark added, removed or moved), applied
// to a list of marks: the editor's own, and the one in the marks file when it
// is written. Another shj may have the same folder open and have changed the
// file since this one read it; applying the change, not writing this one's
// whole list, keeps the other's changes.
type MarkOp func([]LineMark) []LineMark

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
	pending map[string][]MarkOp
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
func MarksFile(o config.Options, root string) (string, bool) {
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
func readMarks(o config.Options, root string) *MarkState {
	markState2 := MarkState{
		root: root,
		file: "",
		list: nil,
		gen:  0,
	}
	s := &markState2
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
	data, err := os.ReadFile(file)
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
func queueMarkOp(file string, op MarkOp) {
	markOps.Lock()
	defer markOps.Unlock()
	if markOps.pending == nil {
		markOps.pending = map[string][]MarkOp{}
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
func writeMarksLocked(file, root string, ops []MarkOp) ([]LineMark, error) {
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

// Of is the marks of the folder root, read when they are first needed (and
// again when the folder changed); config gives the options that say where
// they are kept. Single-file mode (single) has none: it has no folder of its
// own (its root is the folder of the file), and none of the keys of the
// marks (Space k).
func (am *Marks) Of(root string, single bool, config func() config.Options) *MarkState {
	if single {
		if am.state == nil {
			markState2 := MarkState{
				root: root,
				file: "",
				list: nil,
				gen:  0,
			}
			am.state = &markState2
		}
		return am.state
	}
	if am.state == nil || am.state.root != root {
		am.state = readMarks(config(), root)
		am.gen++
	}
	return am.state
}

// Change applies op to the marks s: the views built with the old ones are out
// of date. The answer is the write of the change to the marks file, to run
// off the main loop, or nil when they are kept in no file.
func (am *Marks) Change(s *MarkState, op MarkOp) func() MarksWrite {
	am.gen++
	s.list = op(s.list)
	sortMarks(s.list)
	if s.file == "" {
		return nil
	}
	queueMarkOp(s.file, op)
	file, root := s.file, s.root
	return func() MarksWrite {
		list, gen, err := writeMarks(file, root)
		return MarksWrite{File: file, Gen: gen, List: list, Err: err}
	}
}

// Saved takes into s the marks the file has after a write w that succeeded,
// which has the changes of other shjs too, unless changes of this one are
// still to be written (a later write brings them) or a later write has ended
// already (its marks are newer).
func (am *Marks) Saved(s *MarkState, w MarksWrite) {
	if w.File != s.file || w.Gen <= s.gen {
		return
	}
	s.gen = w.Gen
	if marksPending(s.file) || slices.Equal(w.List, s.list) {
		return
	}
	s.list = w.List
	am.gen++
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

// NotesOn is the marks of list on the file at path with lines: the note of
// each line that has one (several marks on one line join their notes). nil
// when it has none.
func NotesOn(list []LineMark, path string, lines [][]rune) map[int]string {
	var out map[int]string
	for _, m := range list {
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

// Count is how many marks of list the file at path has.
func Count(list []LineMark, path string) int {
	n := 0
	for _, m := range list {
		if m.Path == path {
			n++
		}
	}
	return n
}

// OnLine is the marks of list shown on line row of the file at path with
// lines.
func OnLine(list []LineMark, path string, lines [][]rune, row int) []LineMark {
	var out []LineMark
	for _, m := range list {
		if m.Path == path && PlaceMark(m, lines) == row {
			out = append(out, m)
		}
	}
	return out
}

// PlacedMark is a mark with the line it is shown on now.
type PlacedMark struct {
	LineMark
	At int
}

// Placed is every mark of list with the line it is shown on now in the lines
// that linesOf gives for its file, sorted by path and that line. A file whose
// lines are nil (it cannot be read) keeps the marks' own lines.
func Placed(list []LineMark, linesOf func(path string) [][]rune) []PlacedMark {
	var out []PlacedMark
	lines := map[string][][]rune{}
	for _, m := range list {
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

// Next is the index in ms (not empty, sorted as Placed sorts them) of the
// next mark (d = 1) or the previous one (d = -1) after line row of the file
// at path, going on into the next file and round from the last mark to the
// first.
func Next(ms []PlacedMark, path string, row, d int) int {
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

// Moved is the marks of list on the file at path whose line moved in lines
// (the file as it is saved): the ID of each and the line it is on now.
func Moved(list []LineMark, path string, lines [][]rune) map[string]int {
	moved := map[string]int{}
	for _, m := range list {
		if m.Path != path {
			continue
		}
		if l := PlaceMark(m, lines); l != m.Line && l < len(lines) && string(lines[l]) == m.Text {
			moved[m.ID] = l
		}
	}
	return moved
}

// MoveOp is the change that puts the marks of moved (Moved) on their new
// lines.
func MoveOp(moved map[string]int) MarkOp {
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

// RemoveOp is the change that removes the marks gone, by their IDs: another
// shj may have moved them since.
func RemoveOp(gone []LineMark) MarkOp {
	return func(list []LineMark) []LineMark {
		return slices.DeleteFunc(slices.Clone(list), func(m LineMark) bool {
			return slices.ContainsFunc(gone, func(g LineMark) bool { return g.ID == m.ID })
		})
	}
}

// ClearOp is the change that removes the marks of the file at path, or all of
// them when path is "".
func ClearOp(path string) MarkOp {
	return func(list []LineMark) []LineMark {
		return slices.DeleteFunc(slices.Clone(list), func(m LineMark) bool { return path == "" || m.Path == path })
	}
}

// PutOp is the change that puts mk, a mark made from lines: the marks on its
// line, whose note it takes, are found in the list the change is applied to,
// since the one in the file has the marks that another shj put there since
// this one read it.
func PutOp(mk LineMark, lines [][]rune) MarkOp {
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

// NewMark is the mark with note on the line p.Start of lines, the lines of
// the file as read for it; rel is the file's name as the person reads it.
// core checked the line with a read of its own, and the file may have got
// shorter since.
func NewMark(p Pointer, rel string, lines [][]rune, note string) (LineMark, msg.Msg) {
	if p.Start >= len(lines) {
		return LineMark{
			ID:   "",
			Path: "",
			Line: 0,
			Text: "",
			Note: "",
		}, msg.T("ctl.point.outside", p.Start+1, rel, len(lines))
	}
	return LineMark{ID: newMarkID(), Path: p.Path, Line: p.Start, Text: string(lines[p.Start]), Note: note}, msg.Msg{Key: "", Args: nil}
}
