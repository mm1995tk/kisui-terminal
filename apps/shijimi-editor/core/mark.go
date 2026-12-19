package core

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

	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/trust"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// mark.go is the marks of an agent (shj mark, #699): "look at this later",
// left on a line with a few words, which stay until the person removes them.
// A line with a mark has a purple ◆ before its number and its words on a row
// of their own under it (the note row), in the plain editor and in the diff
// view alike; CHANGES counts the marks of each file. The marks of a folder are
// kept in a file of the user's state directory, not in the repository, and
// are never sent to GitHub.
//
// A mark keeps its line's number and its line's text. When the file changes
// and the text is no longer on that line, the mark is shown on the nearest
// line that has the text, and on its own number when no line has it
// (placeMark).

// LineMark is one mark.
type LineMark struct {
	ID   string // made when it is put; tells the mark from others when its line has moved (in this shj or in another)
	Path string // the file, an absolute path
	Line int    // the line, 0-based, where it was put (or last found)
	Text string // the text of the line when it was put, to follow the line when the file changes
	Note string // the words of the agent, one line
}

// agentMarks is the marks of agents and the count of their changes.
type agentMarks struct {
	state *markState // nil until first needed
	gen   int        // bumped on every change of the marks; a diff view built before it is out of date
}

// markState is the marks of the folder the editor has open.
type markState struct {
	root string     // the folder they belong to (Core.Root when they were read)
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

// MarksSaved is the end of a write of the marks file: the marks the file has
// now (with the changes of other shjs), and Err when it failed.
type MarksSaved struct {
	File string
	Gen  int // the write (markOps.gen)
	List []LineMark
	Err  error
}

func (MarksSaved) isEvent() {}

// marksFile is where the marks of the folder root are kept: a file named by
// the folder under marks/ in the user's state directory (trust.StateDir), next to
// the list of trusted folders.
func marksFile(o config.Options, root string) (string, bool) {
	dir, ok := trust.StateDir(o)
	if !ok {
		return "", false
	}
	sum := sha256.Sum256([]byte(trust.Canonical(root)))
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
func readMarks(o config.Options, root string) *markState {
	markState2 := markState{
		root: root,
		file: "",
		list: nil,
		gen:  0,
	}
	s := &markState2
	file, ok := marksFile(o, root)
	if !ok {
		return s
	}
	s.file = file
	markOps.Lock()
	s.gen = markOps.gen[file] // the ends of the writes before this read are out of date
	markOps.Unlock()
	s.list = readMarksFile(file)
	return s
}

// readMarksFile is the marks in file. A missing or broken file is no marks.
func readMarksFile(file string) []LineMark {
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
// next write (and the one when the editor ends, agentMarks.flush).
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
	list := readMarksFile(file)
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

// markList is the marks of the folder open now, read when they are first
// needed (and again when the folder changed). Single-file mode has none: it
// has no folder of its own (its Root is the folder of the file), and none of
// the keys of the marks (Space k).
func (a *Core) markList() *markState {
	if a.single {
		if a.marks.state == nil {
			markState2 := markState{
				root: a.Root,
				file: "",
				list: nil,
				gen:  0,
			}
			a.marks.state = &markState2
		}
		return a.marks.state
	}
	if a.marks.state == nil || a.marks.state.root != a.Root {
		a.marks.state = readMarks(a.build().Config, a.Root)
		a.marks.gen++
	}
	return a.marks.state
}

// changeMarks applies op to the marks: the views built with the old ones are
// out of date, and the change is written to the marks file (off the main
// loop).
func (a *Core) changeMarks(op markOp) []Effect {
	a.marks.gen++
	s := a.markList()
	s.list = op(s.list)
	sortMarks(s.list)
	if s.file == "" {
		return nil
	}
	queueMarkOp(s.file, op)
	file, root := s.file, s.root
	return async(func() Event {
		list, gen, err := writeMarks(file, root)
		return MarksSaved{File: file, Gen: gen, List: list, Err: err}
	})
}

// marksSaved takes the marks the file has after a write, which has the changes
// of other shjs too, unless changes of this one are still to be written (a
// later write brings them) or a later write has ended already (its marks are
// newer); it reports a write that failed.
func (a *Core) marksSaved(m MarksSaved) {
	if m.Err != nil {
		a.Status.Fail(msg.ErrOf(msg.T("mark.savefail", m.Err)))
		return
	}
	s := a.markList()
	if m.File != s.file || m.Gen <= s.gen {
		return
	}
	s.gen = m.Gen
	if marksPending(s.file) || slices.Equal(m.List, s.list) {
		return
	}
	s.list = m.List
	a.marks.gen++
}

// flush writes the changes of the marks not written yet, now: the editor
// is ending, and a write asked for by a save just before (:wq) may not have
// run yet.
func (am *agentMarks) flush() {
	if s := am.state; s != nil && s.file != "" && marksPending(s.file) {
		_, _, _ = writeMarks(s.file, s.root) // the editor is ending: there is no status line to tell a failure on
	}
}

// placeMark is the line m is shown on in lines: its own line while that line
// still has m's text, the nearest line that has the text when the file
// changed, and its own line (or the last one) when no line has it.
func placeMark(m LineMark, lines [][]rune) int {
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

// marksOn is the marks of the file of t as t shows it: the note of each line
// that has one (several marks on one line join their notes). nil when it has
// none.
func (a *Core) marksOn(t *Tab) map[int]string {
	if t == nil || t.Kind != TabText || t.Buf.Path == "" || t.leftOf != nil { // the base of a diff has no marks
		return nil
	}
	var out map[int]string
	for _, m := range a.markList().list {
		if m.Path != t.Buf.Path {
			continue
		}
		if out == nil {
			out = map[int]string{}
		}
		l := placeMark(m, t.Buf.Lines)
		if n, ok := out[l]; ok {
			out[l] = n + " / " + m.Note
		} else {
			out[l] = m.Note
		}
	}
	return out
}

// HasNoteRow reports whether the editor shows a note row under line of t (in
// the plain editor and in the diff view alike, right under the line).
func (a *Core) HasNoteRow(t *Tab, line int) bool {
	_, ok := a.marksOn(t)[line]
	return ok
}

// MarkCount is how many marks the file at path (absolute) has.
func (a *Core) MarkCount(path string) int {
	n := 0
	for _, m := range a.markList().list {
		if m.Path == path {
			n++
		}
	}
	return n
}

// placedMark is a mark with the line it is shown on now.
type placedMark struct {
	LineMark
	at int
}

// placedMarks is every mark with the line it is shown on now (in the open
// tab of its file, or in the file on disk), sorted by path and that line. A
// file that cannot be read keeps the marks' own lines.
func (a *Core) placedMarks() []placedMark {
	var out []placedMark
	lines := map[string][][]rune{}
	for _, m := range a.markList().list {
		ls, ok := lines[m.Path]
		if !ok {
			ls, _ = a.shownLines(m.Path)
			lines[m.Path] = ls
		}
		at := m.Line
		if ls != nil {
			at = placeMark(m, ls)
		}
		out = append(out, placedMark{LineMark: m, at: at})
	}
	slices.SortStableFunc(out, func(a, b placedMark) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.at, b.at))
	})
	return out
}

// settleMarks writes down where the marks of the file of t are now, when the
// file is saved: a mark whose line moved keeps its new number, so that it
// follows the next change from there.
func (a *Core) settleMarks(t *Tab) []Effect {
	if t == nil || t.Kind != TabText {
		return nil
	}
	moved := map[string]int{} // the ID of a mark -> the line it is on now
	for _, m := range a.markList().list {
		if m.Path != t.Buf.Path {
			continue
		}
		if l := placeMark(m, t.Buf.Lines); l != m.Line && l < len(t.Buf.Lines) && string(t.Buf.Lines[l]) == m.Text {
			moved[m.ID] = l
		}
	}
	if len(moved) == 0 {
		return nil
	}
	return a.changeMarks(func(list []LineMark) []LineMark {
		out := slices.Clone(list)
		for i, m := range out {
			if l, ok := moved[m.ID]; ok {
				out[i].Line = l
			}
		}
		return out
	})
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

// newMarkID is the ID of a mark put now: random, so that the marks that two
// shjs put in one folder do not share one.
func newMarkID() string {
	var b [8]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read does not fail
	return hex.EncodeToString(b[:])
}

// clearOp is the change that removes the marks of the file at path, or all of
// them when path is "".
func clearOp(path string) markOp {
	return func(list []LineMark) []LineMark {
		return slices.DeleteFunc(slices.Clone(list), func(m LineMark) bool { return path == "" || m.Path == path })
	}
}

// markAtCursor is the note of the mark on the cursor's line of the current
// text tab, and whether there is one.
func (a *Core) markAtCursor() (string, bool) {
	t := a.markTab()
	if t == nil {
		return "", false
	}
	n, ok := a.marksOn(t)[t.Buf.Cur.Row]
	return n, ok
}

// markTab is the current text tab when its lines can have marks: not the
// base side of a diff, whose lines are not the file's.
func (a *Core) markTab() *Tab {
	if t := a.CurText(); t != nil && t.leftOf == nil {
		return t
	}
	return nil
}

// MarkHint is the keys of the marks, shown at the foot while the cursor of
// the editor is on a line with a mark; nothing otherwise.
func (a *Core) MarkHint() msg.Msg {
	if a.Focus != FocusEditor {
		return msg.Msg{Key: "", Args: nil}
	}
	if _, ok := a.markAtCursor(); !ok {
		return msg.Msg{Key: "", Args: nil}
	}
	return msg.T("mark.hint")
}

// gotoMark moves to the next mark (d = 1) or the previous one (d = -1) after
// the cursor, going on into the next file and round from the last mark to
// the first.
func (a *Core) gotoMark(d int) []Effect {
	if a.single {
		return nil // single-file mode has no marks
	}
	path, row := "", -1
	if t := a.CurText(); t != nil {
		path, row = t.Buf.Path, t.Buf.Cur.Row
	}
	ms := a.placedMarks()
	if len(ms) == 0 {
		a.Status.Info("mark.none")
		return nil
	}
	after := func(m placedMark) bool { return m.Path > path || m.Path == path && m.at > row }
	before := func(m placedMark) bool { return m.Path < path || m.Path == path && m.at < row }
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
	return a.showMark(ms[i])
}

// showMark opens the file of m and puts the cursor on its line, as a
// pointing does but without the light and the bubble, and gives the keys to
// the editor: the person moved to the mark (Space k n from the file tree, a
// pick from the list), unlike a pointing of an agent.
func (a *Core) showMark(m placedMark) []Effect {
	p, e := a.pointTarget(Pointer{
		Path:   m.Path,
		Start:  m.at,
		End:    m.at,
		Text:   "",
		Title:  msg.Msg{Key: "", Args: nil},
		Hint:   msg.Msg{Key: "", Args: nil},
		Lit:    false,
		Bubble: false,
		Bare:   false,
	})
	if !e.IsZero() {
		a.Status.Fail(msg.ErrOf(e))
		return nil
	}
	t, e := a.openPointed(p)
	if !e.IsZero() {
		a.Status.Fail(msg.ErrOf(e))
		return nil
	}
	a.placeAtPoint(t, p)
	return a.SetFocus(FocusEditor)
}

// removeMarkAtCursor removes the marks on the cursor's line (Space k d: the
// person has looked at it).
func (a *Core) removeMarkAtCursor() []Effect {
	t := a.markTab()
	if t == nil {
		a.Status.Info("mark.noneline")
		return nil
	}
	var gone []LineMark
	for _, m := range a.markList().list {
		if m.Path == t.Buf.Path && placeMark(m, t.Buf.Lines) == t.Buf.Cur.Row {
			gone = append(gone, m)
		}
	}
	if len(gone) == 0 {
		a.Status.Info("mark.noneline")
		return nil
	}
	a.Status.Info("mark.removed")
	return a.changeMarks(removeOp(gone))
}

// removeFileMarks removes the marks of the file of the current tab (Space k D).
func (a *Core) removeFileMarks() []Effect {
	t := a.markTab()
	if t == nil {
		a.Status.Info("mark.nonefile")
		return nil
	}
	n := a.MarkCount(t.Buf.Path)
	if n == 0 {
		a.Status.Info("mark.nonefile")
		return nil
	}
	a.Status.Info("mark.cleared", n)
	return a.changeMarks(clearOp(t.Buf.Path))
}

// markPicker lists the marks (Space k l); picking one moves to it.
func (a *Core) markPicker() []Effect {
	ms := a.placedMarks()
	if len(ms) == 0 {
		a.Status.Info("mark.none")
		return nil
	}
	items := make([]PaletteItem, len(ms))
	for i, m := range ms {
		items[i] = PaletteItem{
			Label:   msg.S(fmt.Sprintf("%s:%d %s", a.Rel(m.Path), m.at+1, cells.Visible(m.Note))),
			Detail:  msg.Msg{Key: "", Args: nil},
			matched: nil,
			index:   0,
		}
	}
	return a.Pal.Pick(msg.T("mark.list.title"), items, func(i int) []Effect { return a.showMark(ms[i]) })
}

// ctlMark handles "mark" of the control socket: shj mark add <path> <line>
// <note>, shj mark list and shj mark clear [path].
func (a *Core) ctlMark(r ctl.Request) (CtlResponse, []Effect) {
	if a.single {
		return CtlResponse{Error: msg.T("ctl.mark.single"), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	switch r.Op {
	case "add":
		return a.ctlMarkAdd(r)
	case "list":
		var out []string
		for _, m := range a.placedMarks() {
			out = append(out, fmt.Sprintf("%s:%d: %s", a.Rel(m.Path), m.at+1, m.Note))
		}
		return CtlResponse{OK: true, Message: msg.S(strings.Join(out, "\n")), Error: msg.Msg{Key: "", Args: nil}}, nil
	case "clear":
		path := ""
		if r.Path != "" {
			if !filepath.IsAbs(r.Path) {
				return CtlResponse{Error: msg.T("ctl.cantopen").Add(r.Path), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
			}
			path = filepath.Clean(r.Path)
			if t := a.openTab(path); t != nil {
				path = t.Path() // the name the marks were put by when it is open through a symbolic link
			}
		}
		n := len(a.markList().list)
		if path != "" {
			n = a.MarkCount(path)
		}
		// The change goes to the marks file even when this shj knows of none:
		// another shj may have put some there since this one read it.
		message := msg.Msg{Key: "", Args: nil}
		if n > 0 {
			message = msg.T("mark.cleared", n)
		}
		return CtlResponse{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: message}, a.changeMarks(clearOp(path))
	}
	return CtlResponse{Error: msg.T("ctl.unknowncmd").Add("mark " + r.Op), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
}

// ctlMarkAdd puts a mark: the line (1-based, one line) of the file must be
// there, and the note must have words. A mark already on the line takes the
// new note.
func (a *Core) ctlMarkAdd(r ctl.Request) (CtlResponse, []Effect) {
	n, err := strconv.Atoi(strings.TrimSpace(r.Line))
	if err != nil || n < 1 {
		return CtlResponse{Error: msg.T("ctl.mark.badline", r.Line), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	note := strings.Join(strings.Fields(r.Text), " ") // one line
	if note == "" {
		return CtlResponse{Error: msg.T("ctl.mark.nonote"), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	if !filepath.IsAbs(r.Path) {
		return CtlResponse{Error: msg.T("ctl.cantopen").Add(r.Path), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	p, m := a.pointTarget(Pointer{
		Path:   r.Path,
		Start:  n - 1,
		End:    n - 1,
		Text:   "",
		Title:  msg.Msg{Key: "", Args: nil},
		Hint:   msg.Msg{Key: "", Args: nil},
		Lit:    false,
		Bubble: false,
		Bare:   false,
	})
	if !m.IsZero() {
		return CtlResponse{Error: m, OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	lines, err := a.shownLines(p.Path)
	if err != nil {
		return CtlResponse{Error: msg.Cat(msg.T("ctl.cantopen"), a.Rel(p.Path), ": ", msg.Of(err)), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	mk, m := a.newMark(p, lines, note)
	if !m.IsZero() {
		return CtlResponse{Error: m, OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	// The change is applied again when the file is written, later: it keeps a
	// copy of the lines, since those of an open buffer change as it is edited.
	lines = slices.Clone(lines)
	for i, l := range lines {
		lines[i] = slices.Clone(l)
	}
	// The marks on the line, whose note the new one takes, are found in the
	// list the change is applied to: the one in the file has the marks that
	// another shj put there since this one read it.
	return CtlResponse{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: msg.Msg{Key: "", Args: nil}}, a.changeMarks(func(list []LineMark) []LineMark {
		return append(slices.DeleteFunc(slices.Clone(list), func(o LineMark) bool {
			return o.ID == mk.ID || o.Path == mk.Path && placeMark(o, lines) == mk.Line
		}), mk)
	})
}

// newMark is the mark with note on the line p.Start of lines, the lines of
// the file as read for it. pointTarget checked the line with a read of its
// own, and the file may have got shorter since.
func (a *Core) newMark(p Pointer, lines [][]rune, note string) (LineMark, msg.Msg) {
	if p.Start >= len(lines) {
		return LineMark{
			ID:   "",
			Path: "",
			Line: 0,
			Text: "",
			Note: "",
		}, msg.T("ctl.point.outside", p.Start+1, a.Rel(p.Path), len(lines))
	}
	return LineMark{ID: newMarkID(), Path: p.Path, Line: p.Start, Text: string(lines[p.Start]), Note: note}, msg.Msg{Key: "", Args: nil}
}

// ---- the note rows of the plain editor ----
//
// The plain editor shows a note row under each line with a mark, so its rows
// are no longer its lines: these turn one into the other. The diff view has
// the note rows among its display rows (DiffView.build) and needs none of
// them.

// notesIn is how many of the lines [from, to) have a note row.
func notesIn(notes map[int]string, from, to int) int {
	n := 0
	for l := range notes {
		if l >= from && l < to {
			n++
		}
	}
	return n
}

// textRowOf is the row of line in a plain editor whose top line is top,
// counting the note rows between them (negative above the view).
func textRowOf(notes map[int]string, top, line int) int {
	if line >= top {
		return line - top + notesIn(notes, top, line)
	}
	return line - top - notesIn(notes, line, top)
}

// TextRowOf is the row (0 = the first row of the text) on which the plain
// editor shows line of t, counting the note rows above it; negative when it
// is above the view.
func (a *Core) TextRowOf(t *Tab, line int) int {
	return textRowOf(a.marksOn(t), t.Buf.ScrollRow, line)
}

// TextLineAt is the line of t that the plain editor shows on row (0 = the
// first row of the text), and whether the row is the note row under it
// rather than the line itself. Past the end of the file the line is past the
// last one, as without note rows.
func (a *Core) TextLineAt(t *Tab, row int) (line int, note bool) {
	top := t.Buf.ScrollRow
	notes := a.marksOn(t)
	if row <= 0 || len(notes) == 0 {
		return top + row, false
	}
	r := 0
	for line = top; ; line++ {
		if r == row {
			return line, false
		}
		r++
		if _, ok := notes[line]; ok {
			if r == row {
				return line, true
			}
			r++
		}
	}
}

// plainTab is the current text tab when b is its buffer and it is shown in
// the plain editor, whose rows have the note rows among its lines; nil in the
// diff view (which counts its display rows on its own) and elsewhere.
func (a *Core) plainTab(b *buffer.Buffer) *Tab {
	if t := a.CurText(); t != nil && t.Buf == b && a.DiffFor(t) == nil {
		return t
	}
	return nil
}

// screenLine is the line of b the editor shows on row (0 = the first row of
// the text), counting the note rows of the plain editor (TextLineAt).
func (a *Core) screenLine(b *buffer.Buffer, row int) int {
	if t := a.plainTab(b); t != nil {
		l, _ := a.TextLineAt(t, row)
		return l
	}
	return b.ScrollRow + row
}

// keepCursorAboveNotes scrolls the plain editor of t, h rows high, further
// down when the note rows above the cursor push it below the margin that
// EnsureCursorVisible keeps.
func (a *Core) keepCursorAboveNotes(t *Tab, h int) {
	notes := a.marksOn(t)
	if len(notes) == 0 || h <= 0 {
		return
	}
	b := t.Buf
	margin := min(3, (h-1)/2)
	for b.ScrollRow < b.Cur.Row && textRowOf(notes, b.ScrollRow, b.Cur.Row) >= h-margin {
		b.ScrollRow++
	}
}

// maxScrollNotes is MaxScrollRow for n lines of which those in notes have a
// note row: the first line that puts the last line (and its note) on the
// bottom row of a view h rows high.
func maxScrollNotes(n, h int, notes map[int]string) int {
	if len(notes) == 0 {
		return MaxScrollRow(n, h)
	}
	rows, s := 0, n
	for s > 0 {
		add := 1
		if _, ok := notes[s-1]; ok {
			add = 2
		}
		if rows+add > max(1, h) {
			break
		}
		rows += add
		s--
	}
	return max(0, min(s, n-1))
}
