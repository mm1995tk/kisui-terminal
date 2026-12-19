package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// markCall sends "mark" and returns the reply; the writes of the marks file it
// asked for are carried out.
func markCall(t *testing.T, a *Core, op, path, line, text string) ctl.Response {
	t.Helper()
	ch := make(chan CtlResponse, 1)
	effs := a.Update(CtlRequest{Req: ctl.Request{
		Cmd:   "mark",
		Op:    op,
		Path:  path,
		Line:  line,
		Text:  text,
		Stops: nil,
	}, Reply: ch})
	runMarkWrites(t, a, effs)
	for _, e := range effs {
		if rc, ok := e.(ReplyCtl); ok {
			rc.To <- rc.Resp
		}
	}
	return (<-ch).Wire(tt)
}

// runMarkWrites carries out the writes of the marks file among effs.
func runMarkWrites(t *testing.T, a *Core, effs []Effect) {
	t.Helper()
	for _, e := range effs {
		if r, ok := e.(Run); ok {
			if ev := r.Run(); ev != nil {
				if s, ok := ev.(MarksSaved); ok && s.Err != nil {
					t.Fatalf("write: %v", s.Err)
				}
				a.Update(ev)
			}
		}
	}
}

func TestMarkAddListClear(t *testing.T) {
	a, fa, fb := tourApp(t)
	if r := markCall(t, a, "add", fa, "37", "  check\nthis  "); !r.OK {
		t.Fatalf("add: %+v", r)
	}
	if r := markCall(t, a, "add", fb, "2", "b two"); !r.OK {
		t.Fatalf("add: %+v", r)
	}
	if r := markCall(t, a, "add", fa, "5", "a five"); !r.OK {
		t.Fatalf("add: %+v", r)
	}
	// the same line again takes the new words
	if r := markCall(t, a, "add", fa, "5", "a five again"); !r.OK {
		t.Fatalf("add: %+v", r)
	}
	r := markCall(t, a, "list", "", "", "")
	want := "a.txt:5: a five again\na.txt:37: check this\nb.txt:2: b two"
	if !r.OK || r.Message != want {
		t.Fatalf("list = %+v, want %q", r, want)
	}
	if a.MarkCount(fa) != 2 || a.MarkCount(fb) != 1 {
		t.Errorf("counts = %d %d", a.MarkCount(fa), a.MarkCount(fb))
	}
	if r := markCall(t, a, "clear", fa, "", ""); !r.OK || r.Message != tt(msg.T("mark.cleared", 2)) {
		t.Errorf("clear a = %+v", r)
	}
	if r := markCall(t, a, "list", "", "", ""); r.Message != "b.txt:2: b two" {
		t.Errorf("list after clear = %q", r.Message)
	}
	if r := markCall(t, a, "clear", "", "", ""); !r.OK {
		t.Errorf("clear = %+v", r)
	}
	if r := markCall(t, a, "list", "", "", ""); r.Message != "" {
		t.Errorf("list after clear all = %q", r.Message)
	}
}

func TestMarkRefusesWhatIsNotThere(t *testing.T) {
	a, fa, _ := tourApp(t)
	for _, c := range []struct{ path, line, text, why string }{
		{path: fa, line: "102", text: "x", why: "outside"},
		{path: fa, line: "0", text: "x", why: "line 0"},
		{path: fa, line: "3-4", text: "x", why: "a range"},
		{path: fa, line: "3", text: "  ", why: "no words"},
		{path: filepath.Join(a.Root, "none.txt"), line: "1", text: "x", why: "no file"},
		{path: "rel.txt", line: "1", text: "x", why: "relative"},
	} {
		if r := markCall(t, a, "add", c.path, c.line, c.text); r.OK || r.Error == "" {
			t.Errorf("%s: %+v", c.why, r)
		}
	}
	if r := markCall(t, a, "nope", "", "", ""); r.OK {
		t.Errorf("unknown op: %+v", r)
	}
	if len(a.markList().list) != 0 {
		t.Errorf("marks = %v", a.markList().list)
	}
}

// The marks of a folder are kept in the user's state directory and read by
// the next editor of the folder.
func TestMarksAreKeptForTheFolder(t *testing.T) {
	a, fa, _ := tourApp(t)
	markCall(t, a, "add", fa, "3", "kept")
	file, _ := marksFile(a.build().Config, a.Root)
	if !strings.HasPrefix(file, os.Getenv("XDG_STATE_HOME")) {
		t.Fatalf("marks file %s is not in the state directory", file)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("no marks file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(a.Root, ".shijimi-editor")); err == nil {
		t.Error("something was written in the folder")
	}
	b, _ := newTestCore(t, a.Root, "", 100, 30)
	if got := b.markList().list; len(got) != 1 || got[0].Path != fa || got[0].Line != 2 || got[0].Note != "kept" || got[0].Text != "line 3" {
		t.Errorf("read back = %+v", got)
	}
	markCall(t, b, "clear", "", "", "")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("the file of no marks is still there: %v", err)
	}
}

// Two shjs of one folder keep each other's marks: a write applies this one's
// changes to what the file has now, and takes the other's marks in.
func TestMarksOfTwoEditorsOfOneFolder(t *testing.T) {
	a, fa, fb := tourApp(t)
	b, _ := newTestCore(t, a.Root, "", 100, 30)
	b.markList() // read before a puts any mark
	markCall(t, a, "add", fa, "3", "from a")
	markCall(t, b, "add", fb, "4", "from b")
	if r := markCall(t, b, "list", "", "", ""); r.Message != "a.txt:3: from a\nb.txt:4: from b" {
		t.Errorf("b's list = %q", r.Message)
	}
	markCall(t, a, "add", fa, "5", "a again")
	markCall(t, b, "clear", fb, "", "")
	file, _ := marksFile(a.build().Config, a.Root)
	var notes []string
	for _, m := range readMarksFile(file) {
		notes = append(notes, m.Note)
	}
	if got := strings.Join(notes, ","); got != "from a,a again" {
		t.Errorf("file = %s", got)
	}
}

// A new mark on a line takes the place of the one another shj put there
// since this one read the marks.
func TestMarkOnTheLineOfAnotherEditorsMark(t *testing.T) {
	a, fa, _ := tourApp(t)
	b, _ := newTestCore(t, a.Root, "", 100, 30)
	b.markList() // read before a puts any mark
	markCall(t, a, "add", fa, "3", "from a")
	markCall(t, b, "add", fa, "3", "from b")
	file, _ := marksFile(a.build().Config, a.Root)
	if got := readMarksFile(file); len(got) != 1 || got[0].Note != "from b" {
		t.Fatalf("file after the same line = %v", got)
	}
}

// shj mark clear clears the marks that another shj put since this one read
// them.
func TestMarkClearOfMarksOfAnotherEditor(t *testing.T) {
	a, fa, _ := tourApp(t)
	b, _ := newTestCore(t, a.Root, "", 100, 30)
	b.markList() // read before a puts any mark
	markCall(t, a, "add", fa, "3", "from a")
	markCall(t, b, "clear", "", "", "")
	file, _ := marksFile(a.build().Config, a.Root)
	if got := readMarksFile(file); len(got) != 0 {
		t.Errorf("file = %v", got)
	}
}

// A mark that another shj moved is still the same mark: removing it removes
// it.
func TestMarkMovedByAnotherEditorIsRemoved(t *testing.T) {
	a, fa, _ := tourApp(t)
	markCall(t, a, "add", fa, "3", "look")
	b, _ := newTestCore(t, a.Root, "", 100, 30)
	b.markList() // read before a moves it
	file, _ := marksFile(a.build().Config, a.Root)
	a.OpenFile(fa)
	ta := a.CurText()
	ta.Buf.SetCursor(0, 0, false)
	ta.Buf.Insert("new\n")
	runMarkWrites(t, a, a.ExecCommand("wa")) // the mark moves to line 4 in the file
	if got := readMarksFile(file); len(got) != 1 || got[0].Line != 3 {
		t.Fatalf("file after the save = %v", got)
	}
	b.OpenFile(fa)
	tb := b.CurText()
	tb.Buf.SetCursor(3, 0, false)
	runMarkWrites(t, b, b.removeMarkAtCursor())
	if got := readMarksFile(file); len(got) != 0 {
		t.Errorf("file after b removed it = %v", got)
	}
	if got := b.markList().list; len(got) != 0 {
		t.Errorf("b = %v", got)
	}
}

// A change whose write failed is written by the next write, and stays in the
// editor meanwhile.
func TestMarkWriteThatFailedIsWrittenNext(t *testing.T) {
	a, fa, _ := tourApp(t)
	markCall(t, a, "add", fa, "3", "first")
	file, _ := marksFile(a.build().Config, a.Root)
	if err := os.Remove(file + ".lock"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(file+".lock", 0o700); err != nil { // the lock cannot be opened
		t.Fatal(err)
	}
	ch := make(chan CtlResponse, 1)
	failed := false
	for _, e := range a.Update(CtlRequest{Req: ctl.Request{
		Cmd:   "mark",
		Op:    "add",
		Path:  fa,
		Line:  "5",
		Text:  "second",
		Stops: nil,
	}, Reply: ch}) {
		if r, ok := e.(Run); ok {
			ev := r.Run()
			if s, ok := ev.(MarksSaved); ok && s.Err != nil {
				failed = true
			}
			a.Update(ev)
		}
	}
	if !failed {
		t.Fatal("the write did not fail")
	}
	if err := os.Remove(file + ".lock"); err != nil {
		t.Fatal(err)
	}
	markCall(t, a, "add", fa, "7", "third")
	notes := func(list []LineMark) string {
		var out []string
		for _, m := range list {
			out = append(out, m.Note)
		}
		return strings.Join(out, ",")
	}
	if got := notes(readMarksFile(file)); got != "first,second,third" {
		t.Errorf("file = %s", got)
	}
	if got := notes(a.markList().list); got != "first,second,third" {
		t.Errorf("editor = %s", got)
	}
}

// The end of a write that comes after the end of a later write does not take
// the editor's marks back to the older list.
func TestMarkWriteEndsOutOfOrder(t *testing.T) {
	a, fa, _ := tourApp(t)
	ch := make(chan CtlResponse, 2)
	run := func(effs []Effect) Event {
		for _, e := range effs {
			if r, ok := e.(Run); ok {
				return r.Run()
			}
		}
		t.Fatal("no write")
		return nil
	}
	first := run(a.Update(CtlRequest{Req: ctl.Request{
		Cmd:   "mark",
		Op:    "add",
		Path:  fa,
		Line:  "3",
		Text:  "x",
		Stops: nil,
	}, Reply: ch}))
	second := run(a.Update(CtlRequest{Req: ctl.Request{
		Cmd:   "mark",
		Op:    "add",
		Path:  fa,
		Line:  "5",
		Text:  "y",
		Stops: nil,
	}, Reply: ch}))
	a.Update(second)
	a.Update(first)
	if n := len(a.markList().list); n != 2 {
		t.Errorf("marks = %v", a.markList().list)
	}
}

// The changes are written in the order they were made, whichever write runs
// first.
func TestMarkWritesKeepTheirOrder(t *testing.T) {
	a, fa, _ := tourApp(t)
	ch := make(chan CtlResponse, 2)
	add := a.Update(CtlRequest{Req: ctl.Request{
		Cmd:   "mark",
		Op:    "add",
		Path:  fa,
		Line:  "3",
		Text:  "x",
		Stops: nil,
	}, Reply: ch})
	clear := a.Update(CtlRequest{Req: ctl.Request{
		Cmd:   "mark",
		Op:    "clear",
		Path:  "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}, Reply: ch})
	runMarkWrites(t, a, clear) // the later one runs first and writes both
	runMarkWrites(t, a, add)
	file, _ := marksFile(a.build().Config, a.Root)
	if _, err := os.Stat(file); !os.IsNotExist(err) || len(a.markList().list) != 0 {
		t.Errorf("the mark came back: %v %v", err, a.markList().list)
	}
}

// A mark added to an open file replaces the mark on the line it had when it
// was added, though the lines move before the change is written.
func TestMarkAddKeepsItsLines(t *testing.T) {
	a, fa, _ := tourApp(t)
	a.OpenFile(fa)
	markCall(t, a, "add", fa, "3", "three")
	markCall(t, a, "add", fa, "4", "four")
	ch := make(chan CtlResponse, 1)
	effs := a.Update(CtlRequest{Req: ctl.Request{
		Cmd:   "mark",
		Op:    "add",
		Path:  fa,
		Line:  "3",
		Text:  "new",
		Stops: nil,
	}, Reply: ch})
	ls := a.CurText().Buf.Lines
	ls[2], ls[3] = ls[3], ls[2] // the lines swap in place before the write
	runMarkWrites(t, a, effs)
	file, _ := marksFile(a.build().Config, a.Root)
	var notes []string
	for _, m := range readMarksFile(file) {
		notes = append(notes, m.Note)
	}
	if got := strings.Join(notes, ","); got != "new,four" {
		t.Errorf("file = %s", got)
	}
}

// A file that got shorter between the check of the line and the read the
// mark is made from refuses the mark.
func TestNewMarkOnAFileThatGotShorter(t *testing.T) {
	a, fa, _ := tourApp(t)
	if _, m := a.newMark(Pointer{
		Path:   fa,
		Start:  5,
		End:    0,
		Text:   "",
		Title:  msg.Msg{Key: "", Args: nil},
		Hint:   msg.Msg{Key: "", Args: nil},
		Lit:    false,
		Bubble: false,
		Bare:   false,
	}, [][]rune{[]rune("a"), []rune("b")}, "x"); m.Key != "ctl.point.outside" {
		t.Errorf("answer = %v", m)
	}
}

func TestPlaceMarkFollowsTheText(t *testing.T) {
	lines := func(s ...string) [][]rune {
		var out [][]rune
		for _, l := range s {
			out = append(out, []rune(l))
		}
		return out
	}
	m := LineMark{
		Line: 2,
		Text: "c",
		ID:   "",
		Path: "",
		Note: "",
	}
	for _, c := range []struct {
		lines [][]rune
		want  int
	}{
		{lines: lines("a", "b", "c", "d"), want: 2},           // still there
		{lines: lines("x", "a", "b", "c", "d"), want: 3},      // moved down
		{lines: lines("b", "c", "d"), want: 1},                // moved up
		{lines: lines("c", "a", "b", "z", "y", "c"), want: 0}, // the nearer of two
		{lines: lines("a", "b", "z", "d"), want: 2},           // gone: its own line
		{lines: lines("a"), want: 0},                          // gone and past the end
	} {
		if got := placeMark(m, c.lines); got != c.want {
			t.Errorf("%q: %d, want %d", c.lines, got, c.want)
		}
	}
}

// A line with a mark has ◆ and the note row under it; the note row moves
// with the line when lines are inserted above it, and is saved where it is
// when the file is saved.
func TestMarkRowsOfThePlainEditor(t *testing.T) {
	a, fa, _ := tourApp(t)
	markCall(t, a, "add", fa, "3", "look")
	a.OpenFile(fa)
	tb := a.CurText()
	p := BuildTextPane(tb, 80, 6, a.EditorOpts(tb, true).PaneOpts)
	var got []string
	for _, l := range p.Lines {
		switch {
		case l.Note != "":
			got = append(got, "note:"+l.Note)
		case l.HasMark(screen.MarkNote):
			got = append(got, fmt.Sprintf("◆%d", l.No+1))
		default:
			got = append(got, fmt.Sprint(l.No+1))
		}
	}
	if s := strings.Join(got, " "); s != "1 2 ◆3 note:look 4 5" {
		t.Errorf("rows = %s", s)
	}
	if l, note := a.TextLineAt(tb, 3); l != 2 || !note {
		t.Errorf("row 3 = %d %v", l, note)
	}
	if l, note := a.TextLineAt(tb, 4); l != 3 || note {
		t.Errorf("row 4 = %d %v", l, note)
	}
	if r := a.TextRowOf(tb, 3); r != 4 {
		t.Errorf("line 4 is on row %d", r)
	}

	tb.Buf.SetCursor(0, 0, false)
	tb.Buf.Insert("new\n")
	if n := a.marksOn(tb); n[3] != "look" {
		t.Fatalf("marks after an insert = %v", n)
	}
	effs := a.saveTab(tb)
	runMarkWrites(t, a, effs)
	if m := a.markList().list[0]; m.Line != 3 {
		t.Errorf("saved line = %d", m.Line)
	}
}

// The note rows count in the scroll: the last line can still reach the
// bottom row, and the cursor stays above the margin.
func TestMarkRowsInTheScroll(t *testing.T) {
	notes := map[int]string{97: "x", 99: "y"}
	if got := maxScrollNotes(100, 10, notes); got != 92 {
		t.Errorf("max scroll = %d, want 92", got)
	}
	if got := maxScrollNotes(100, 10, nil); got != 90 {
		t.Errorf("max scroll without notes = %d", got)
	}
	if got := maxScrollNotes(1, 1, map[int]string{0: "x"}); got != 0 {
		t.Errorf("max scroll of one line = %d", got)
	}

	a, fa, _ := tourApp(t)
	for _, l := range []string{"10", "11", "12", "13"} {
		markCall(t, a, "add", fa, l, "n"+l)
	}
	a.OpenFile(fa)
	tb := a.CurText()
	tb.Buf.ScrollRow = 0
	tb.Buf.SetCursor(14, 0, false)
	a.FollowCursor()
	a.FitCursor(tb, 80, 20)
	if r := a.TextRowOf(tb, 14); r >= 20-3 {
		t.Errorf("cursor row = %d of 20 (scroll %d)", r, tb.Buf.ScrollRow)
	}
}

// Note rows that come above a cursor in view keep it in view; a view the
// person scrolled away from the cursor stays where it is.
func TestMarkRowsKeepTheCursorInView(t *testing.T) {
	a, fa, _ := tourApp(t)
	a.OpenFile(fa)
	tb := a.CurText()
	tb.Buf.SetCursor(18, 0, false)
	a.FitCursor(tb, 80, 20)
	tb.Buf.ScrollRow = 0 // the cursor on the row before the bottom one
	a.FitCursor(tb, 80, 20)
	for _, l := range []string{"3", "5", "7"} {
		markCall(t, a, "add", fa, l, "n"+l)
	}
	a.FitCursor(tb, 80, 20)
	if r := a.TextRowOf(tb, 18); r < 0 || r >= 20 {
		t.Errorf("cursor row = %d of 20 (scroll %d)", r, tb.Buf.ScrollRow)
	}

	tb.Buf.ScrollRow = 50 // scrolled away from the cursor
	a.FitCursor(tb, 80, 20)
	markCall(t, a, "add", fa, "9", "n9")
	a.FitCursor(tb, 80, 20)
	if tb.Buf.ScrollRow != 50 {
		t.Errorf("scroll = %d, want 50", tb.Buf.ScrollRow)
	}
}

// The scroll bar of the plain editor counts the note rows: its last cell
// reaches the end of the file.
func TestMarkRowsInTheScrollBar(t *testing.T) {
	a, fa, _ := tourApp(t)
	for l := 51; l <= 100; l++ {
		markCall(t, a, "add", fa, fmt.Sprint(l), "n")
	}
	a.OpenFile(fa)
	tb := a.CurText()
	if total, _ := a.TextBarRows(tb); total != 151 {
		t.Errorf("rows = %d, want 151", total)
	}
	a.TextBarClick(tb, 20, 19)
	if want := a.maxScrollRow(tb, 20); tb.Buf.ScrollRow != want {
		t.Errorf("scroll = %d, want %d", tb.Buf.ScrollRow, want)
	}
	tb.Buf.ScrollRow = 60
	if _, top := a.TextBarRows(tb); top != 70 {
		t.Errorf("top = %d, want 70", top)
	}
}

func TestMarkRowsOfTheDiff(t *testing.T) {
	a, file := gitDiffApp(t)
	// a.txt is "a c d x e" against "a b c d e": line 4 (x) is added.
	if r := markCall(t, a, "add", file, "4", "why x"); !r.OK {
		t.Fatalf("add: %+v", r)
	}
	a.OpenFile(file)
	tb := a.CurText()
	dv := a.DiffFor(tb)
	if dv == nil {
		t.Fatal("no diff view")
	}
	i := dv.NewIdx[3]
	if r := dv.Rows[i+1]; !r.note || r.noteOf != 3 || r.hunk != dv.Rows[i].hunk {
		t.Fatalf("row under x = %+v", r)
	}
	panes := a.BuildDiffPanes(tb, dv, DiffGeom{
		Top:    1,
		H:      20,
		RightW: 40,
		LeftW:  40,
		RightX: 0,
		BarX:   0,
	}, a.EditorOpts(tb, true).PaneOpts)
	if len(panes) != 2 {
		t.Fatalf("panes = %d", len(panes))
	}
	left, right := panes[0].Lines, panes[1].Lines
	if !right[i].HasMark(screen.MarkNote) || right[i+1].Note != "why x" || !left[i+1].Blank {
		t.Errorf("rows: %+v / %+v", right[i:i+2], left[i:i+2])
	}
	// a change of the marks makes the view again
	markCall(t, a, "clear", "", "", "")
	if dv := a.DiffFor(tb); len(dv.Rows) != i+3 || dv.Rows[i+1].note {
		t.Errorf("rows after clear = %+v", dv.Rows)
	}
}

func TestMarkKeysMoveAcrossFiles(t *testing.T) {
	a, fa, fb := tourApp(t)
	markCall(t, a, "add", fa, "50", "a50")
	markCall(t, a, "add", fa, "20", "a20")
	markCall(t, a, "add", fb, "3", "b3")
	a.OpenFile(fa)
	a.CurText().Buf.SetCursor(30, 0, false)
	at := func(path string, row int) {
		t.Helper()
		tb := a.CurText()
		if tb.Buf.Path != path || tb.Buf.Cur.Row != row {
			t.Fatalf("at %s:%d, want %s:%d", tb.Buf.Path, tb.Buf.Cur.Row+1, path, row+1)
		}
	}
	keys(a, "]", "m")
	at(fa, 49)
	keys(a, "]", "m")
	at(fb, 2)
	keys(a, "]", "m") // round to the first
	at(fa, 19)
	keys(a, "[", "m")
	at(fb, 2)
	keys(a, "space", "k", "p")
	at(fa, 49)
	keys(a, "space", "k", "n")
	at(fb, 2)

	// the hint shows on a line with a mark
	if h := a.StatusOf().Msg; h.Key != "mark.hint" {
		t.Errorf("status on a mark = %v", h)
	}
	keys(a, "space", "k", "d")
	if a.MarkCount(fb) != 0 || a.MarkCount(fa) != 2 {
		t.Errorf("after done: %d %d", a.MarkCount(fa), a.MarkCount(fb))
	}
	if h := a.StatusOf().Msg; h.Key == "mark.hint" {
		t.Error("the hint stays after the mark is gone")
	}
	keys(a, "space", "k", "d")
	if a.Status.Msg.Key != "mark.noneline" {
		t.Errorf("done on a line without a mark: %v", a.Status.Msg)
	}
	a.OpenFile(fa)
	keys(a, "space", "k", "D")
	if a.MarkCount(fa) != 0 {
		t.Errorf("after D: %d", a.MarkCount(fa))
	}
	keys(a, "]", "m")
	if a.Status.Msg.Key != "mark.none" {
		t.Errorf("]m with no marks: %v", a.Status.Msg)
	}
}

func TestMarkList(t *testing.T) {
	a, fa, fb := tourApp(t)
	markCall(t, a, "add", fa, "50", "a50")
	markCall(t, a, "add", fb, "3", "b3")
	keys(a, "space", "k", "l")
	if !a.Pal.Open {
		t.Fatal("the list did not open")
	}
	var labels []string
	for _, it := range a.Pal.pickAll {
		labels = append(labels, tt(it.Label))
	}
	if s := strings.Join(labels, " | "); s != "a.txt:50 a50 | b.txt:3 b3" {
		t.Errorf("items = %s", s)
	}
	a.Pal.Close()
	a.Pal.OnPick(0)
	if tb := a.CurText(); tb.Buf.Path != fa || tb.Buf.Cur.Row != 49 {
		t.Errorf("picked: %s:%d", tb.Buf.Path, tb.Buf.Cur.Row+1)
	}
}

func TestMarkCountInChanges(t *testing.T) {
	a, file := gitDiffApp(t)
	markCall(t, a, "add", file, "1", "one")
	markCall(t, a, "add", file, "2", "two")
	l := a.ChangesOf(10)
	found := false
	for _, r := range l.Rows {
		if r.Name == "a.txt" {
			found = r.Marks == 2
		}
	}
	if !found {
		t.Errorf("rows = %+v", l.Rows)
	}
	a.SetChangesInGUI(true)
	d, _ := a.ChangesReport()
	if d == nil {
		t.Fatal("no report")
	}
	for _, f := range d.Files {
		if want := map[bool]int{true: 2, false: 0}[f.Path == file]; f.Marks != want {
			t.Errorf("%s: marks %d", f.Path, f.Marks)
		}
	}
}

// Ctrl+Alt+U / Ctrl+Alt+D, Ctrl+D and gb count the note rows: the cursor's
// line stays on the screen.
func TestMarkRowsInTheScrollKeys(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(200)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	a.Focus = FocusEditor
	for _, l := range []string{"12", "13", "14", "15", "16"} {
		markCall(t, a, "add", f, l, "n"+l)
	}
	tb := a.CurText()
	h := a.EditRows()
	inView := func(what string) {
		t.Helper()
		if r := a.TextRowOf(tb, tb.Buf.Cur.Row); r < 0 || r >= h {
			t.Errorf("%s: the cursor's line %d is on row %d of %d (scroll %d)", what, tb.Buf.Cur.Row+1, r, h, tb.Buf.ScrollRow)
		}
	}
	tb.Buf.SetCursor(39, 0, false)
	a.Follow = true
	a.FitCursor(tb, a.TextCols(), h)
	for range 8 {
		a.Update(ctrlAltU)
		inView("Ctrl+Alt+U")
	}
	for range 8 {
		a.Update(ctrlAltD)
		inView("Ctrl+Alt+D")
	}
	tb.Buf.ScrollRow = 0
	keys(a, "g", "b")
	inView("gb")
	tb.Buf.ScrollRow = 0
	tb.Buf.SetCursor(0, 0, false)
	a.Update(ctrlD)
	inView("Ctrl+D")
}

// Single-file mode has no marks: none are read, drawn or hinted, ]m does
// nothing, and shj mark is refused.
func TestMarksAreNotInSingleFileMode(t *testing.T) {
	a, fa, _ := tourApp(t)
	markCall(t, a, "add", fa, "3", "look")
	s, err := newSingleCore(fa)
	if err != nil {
		t.Fatal(err)
	}
	tb := s.CurText()
	tb.Buf.SetCursor(2, 0, false)
	if n := s.marksOn(tb); n != nil {
		t.Errorf("marks = %v", n)
	}
	if h := s.StatusOf().Msg; h.Key == "mark.hint" {
		t.Error("the keys of the marks are hinted")
	}
	keys(s, "]", "m")
	if tb.Buf.Cur.Row != 2 || !s.Status.Msg.IsZero() {
		t.Errorf("]m: row %d, msg %v", tb.Buf.Cur.Row, s.Status.Msg)
	}
	if r := markCall(t, s, "add", fa, "4", "x"); r.OK {
		t.Errorf("add in single-file mode: %+v", r)
	}
	if r := markCall(t, s, "list", "", "", ""); r.OK {
		t.Errorf("list in single-file mode: %+v", r)
	}
}

// keptLine is the line (1-based) of the first mark in the marks file of a.
func keptLine(t *testing.T, a *Core) int {
	t.Helper()
	file, _ := marksFile(a.build().Config, a.Root)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var in marksJSON
	if err := json.Unmarshal(data, &in); err != nil || len(in.Marks) == 0 {
		t.Fatalf("marks file %s: %v", data, err)
	}
	return in.Marks[0].Line
}

// Every way of saving writes the lines the marks moved to: Space b S / :wa,
// and :wq / :wqa, which end the editor right after.
func TestMarksMovedAreKeptByEverySave(t *testing.T) {
	for _, c := range []struct {
		name string
		save func(a *Core) []Effect
	}{
		{name: "wa", save: func(a *Core) []Effect { return a.ExecCommand("wa") }},
		{name: "wq", save: func(a *Core) []Effect { a.ExecCommand("wq"); return nil }},
		{name: "x", save: func(a *Core) []Effect { a.ExecCommand("x"); return nil }},
		{name: "wqa", save: func(a *Core) []Effect { a.ExecCommand("wqa"); return nil }},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, fa, _ := tourApp(t)
			markCall(t, a, "add", fa, "3", "look")
			a.OpenFile(fa)
			tb := a.CurText()
			tb.Buf.SetCursor(0, 0, false)
			tb.Buf.Insert("new\n")
			runMarkWrites(t, a, c.save(a))
			if a.Status.Err {
				t.Fatalf("save: %v", a.Status.Msg)
			}
			if got := keptLine(t, a); got != 4 {
				t.Errorf("kept line = %d, want 4", got)
			}
		})
	}
}

// Moving to a mark gives the keys to the editor, also from the file tree.
func TestMarkMoveFocusesTheEditor(t *testing.T) {
	a, fa, _ := tourApp(t)
	markCall(t, a, "add", fa, "50", "a50")
	a.Focus = FocusExplorer
	a.gotoMark(1)
	if a.Focus != FocusEditor || a.CurText().Buf.Cur.Row != 49 {
		t.Errorf("after Space k n: focus %v, row %d", a.Focus, a.CurText().Buf.Cur.Row)
	}
	a.Focus = FocusExplorer
	a.markPicker()
	a.Pal.Close()
	a.Pal.OnPick(0)
	if a.Focus != FocusEditor {
		t.Errorf("after a pick from the list: focus %v", a.Focus)
	}
}
