package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// markCall sends "mark" and returns the reply; the writes of the marks file it
// asked for are carried out.
func markCall(t *testing.T, a *State, op, path, line, text string) ctl.Response {
	t.Helper()
	ch := make(chan agentlink.Answer, 1)
	effs := a.Update(event.CtlCall{Req: ctl.Request{
		Cmd:   "mark",
		Op:    op,
		Path:  path,
		Line:  line,
		Text:  text,
		Stops: nil,
	}, Reply: ch})
	runMarkWrites(t, a, effs)
	for _, e := range effs {
		if rc, ok := e.(event.ReplyCtl); ok {
			rc.To <- rc.Resp
		}
	}
	return (<-ch).Wire()
}

// runMarkWrites carries out the writes of the marks file among effs.
func runMarkWrites(t *testing.T, a *State, effs []event.Effect) {
	t.Helper()
	for _, e := range effs {
		if r, ok := e.(event.Run); ok {
			if ev := r.Run(); ev != nil {
				if r, ok := ev.(event.AgentReply); ok {
					if w, ok := r.Reply.(agentlink.Written); ok && w.Err != nil {
						t.Fatalf("write: %v", w.Err)
					}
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
	if a.link.MarkCount(fa) != 2 || a.link.MarkCount(fb) != 1 {
		t.Errorf("counts = %d %d", a.link.MarkCount(fa), a.link.MarkCount(fb))
	}
	if r := markCall(t, a, "clear", fa, "", ""); !r.OK || r.Message != msg.T1(dict.Dict.MarkCleared, 2).String() {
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
		{path: filepath.Join(a.root, "none.txt"), line: "1", text: "x", why: "no file"},
		{path: "rel.txt", line: "1", text: "x", why: "relative"},
	} {
		if r := markCall(t, a, "add", c.path, c.line, c.text); r.OK || r.Error == "" {
			t.Errorf("%s: %+v", c.why, r)
		}
	}
	if r := markCall(t, a, "nope", "", "", ""); r.OK {
		t.Errorf("unknown op: %+v", r)
	}
	if len(a.link.Agent().Marks().List()) != 0 {
		t.Errorf("marks = %v", a.link.Agent().Marks().List())
	}
}

// The marks of a folder are kept in the user's state directory and read by
// the next editor of the folder.
func TestMarksAreKeptForTheFolder(t *testing.T) {
	a, fa, _ := tourApp(t)
	markCall(t, a, "add", fa, "3", "kept")
	file, _ := agent.MarksFile(a.build().Config, a.root)
	if !strings.HasPrefix(file, os.Getenv("XDG_STATE_HOME")) {
		t.Fatalf("marks file %s is not in the state directory", file)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("no marks file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(a.root, ".shijimi-editor")); err == nil {
		t.Error("something was written in the folder")
	}
	b, _ := newTestCore(t, a.root, "", 100, 30)
	if got := b.link.Agent().Marks().List(); len(got) != 1 || got[0].Path != fa || got[0].Line != 2 || got[0].Note != "kept" || got[0].Text != "line 3" {
		t.Errorf("read back = %+v", got)
	}
	markCall(t, b, "clear", "", "", "")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("the file of no marks is still there: %v", err)
	}
}

// A line with a mark has ◆ and the note row under it; the note row moves
// with the line when lines are inserted above it, and is saved where it is
// when the file is saved.
func TestMarkRowsOfThePlainEditor(t *testing.T) {
	a, fa, _ := tourApp(t)
	markCall(t, a, "add", fa, "3", "look")
	a.files().Open(fa)
	tb := a.desk.CurText()
	p := textPane(a, tb, 80, 6)
	var got []string
	for _, l := range p.Lines {
		switch {
		case l.Note != "":
			got = append(got, "note:"+l.Note)
		case l.HasMark(style.MarkNote):
			got = append(got, fmt.Sprintf("◆%d", l.No+1))
		default:
			got = append(got, fmt.Sprint(l.No+1))
		}
	}
	if s := strings.Join(got, " "); s != "1 2 ◆3 note:look 4 5" {
		t.Errorf("rows = %s", s)
	}
	if l, note := a.texts().Hang(tb).Rows.LineAt(tb.Buf.ScrollRow, 3); l != 2 || !note {
		t.Errorf("row 3 = %d %v", l, note)
	}
	if l, note := a.texts().Hang(tb).Rows.LineAt(tb.Buf.ScrollRow, 4); l != 3 || note {
		t.Errorf("row 4 = %d %v", l, note)
	}
	if r := textRow(a, tb, 3); r != 4 {
		t.Errorf("line 4 is on row %d", r)
	}

	tb.Buf.SetCursor(0, 0, false)
	tb.Buf.Insert("new\n")
	if n := a.link.Notes(tb); n[3] != "look" {
		t.Fatalf("marks after an insert = %v", n)
	}
	effs := a.Apply(func() []event.Effect { return shown(a.saves().Save()) })
	runMarkWrites(t, a, effs)
	if m := a.link.Agent().Marks().List()[0]; m.Line != 3 {
		t.Errorf("saved line = %d", m.Line)
	}
}

// The note rows count in the scroll: the last line can still reach the
// bottom row, and the cursor stays above the margin.
func TestMarkRowsInTheScroll(t *testing.T) {
	a, fa, _ := tourApp(t)
	for _, l := range []string{"10", "11", "12", "13"} {
		markCall(t, a, "add", fa, l, "n"+l)
	}
	a.files().Open(fa)
	tb := a.desk.CurText()
	tb.Buf.ScrollRow = 0
	tb.Buf.SetCursor(14, 0, false)
	a.Scroll().Follow()
	fit(a, tb, 80, 20)
	if r := textRow(a, tb, 14); r >= 20-3 {
		t.Errorf("cursor row = %d of 20 (scroll %d)", r, tb.Buf.ScrollRow)
	}
}

// Note rows that come above a cursor in view keep it in view; a view the
// person scrolled away from the cursor stays where it is.
func TestMarkRowsKeepTheCursorInView(t *testing.T) {
	a, fa, _ := tourApp(t)
	a.files().Open(fa)
	tb := a.desk.CurText()
	tb.Buf.SetCursor(18, 0, false)
	fit(a, tb, 80, 20)
	tb.Buf.ScrollRow = 0 // the cursor on the row before the bottom one
	fit(a, tb, 80, 20)
	for _, l := range []string{"3", "5", "7"} {
		markCall(t, a, "add", fa, l, "n"+l)
	}
	fit(a, tb, 80, 20)
	if r := textRow(a, tb, 18); r < 0 || r >= 20 {
		t.Errorf("cursor row = %d of 20 (scroll %d)", r, tb.Buf.ScrollRow)
	}

	tb.Buf.ScrollRow = 50 // scrolled away from the cursor
	fit(a, tb, 80, 20)
	markCall(t, a, "add", fa, "9", "n9")
	fit(a, tb, 80, 20)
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
	a.files().Open(fa)
	tb := a.desk.CurText()
	if total, _ := desk.BarRows(tb, a.texts().Hang(tb)); total != 151 {
		t.Errorf("rows = %d, want 151", total)
	}
	a.Scroll().PressBar(tb, 20, 19)
	if want := maxScroll(a, tb, 20); tb.Buf.ScrollRow != want {
		t.Errorf("scroll = %d, want %d", tb.Buf.ScrollRow, want)
	}
	tb.Buf.ScrollRow = 60
	if _, top := desk.BarRows(tb, a.texts().Hang(tb)); top != 70 {
		t.Errorf("top = %d, want 70", top)
	}
}

func TestMarkRowsOfTheDiff(t *testing.T) {
	a, file := gitDiffApp(t)
	// a.txt is "a c d x e" against "a b c d e": line 4 (x) is added.
	if r := markCall(t, a, "add", file, "4", "why x"); !r.OK {
		t.Fatalf("add: %+v", r)
	}
	a.files().Open(file)
	tb := a.desk.CurText()
	dv := a.DiffSides().DiffFor(tb)
	if dv == nil {
		t.Fatal("no diff view")
	}
	i := dv.NewRow(3)
	if r := dv.Rows()[i+1]; !r.Note || r.NoteOf != 3 || r.Hunk != dv.Rows()[i].Hunk {
		t.Fatalf("row under x = %+v", r)
	}
	panes := diffPanes(a, tb, dv, frame.DiffGeom{
		Top:    1,
		H:      20,
		RightW: 40,
		LeftW:  40,
		RightX: 0,
		BarX:   0,
	})
	if len(panes) != 2 {
		t.Fatalf("panes = %d", len(panes))
	}
	left, right := panes[0].Lines, panes[1].Lines
	if !right[i].HasMark(style.MarkNote) || right[i+1].Note != "why x" || !left[i+1].Blank {
		t.Errorf("rows: %+v / %+v", right[i:i+2], left[i:i+2])
	}
	// a change of the marks makes the view again
	markCall(t, a, "clear", "", "", "")
	if dv := a.DiffSides().DiffFor(tb); len(dv.Rows()) != i+3 || dv.Rows()[i+1].Note {
		t.Errorf("rows after clear = %+v", dv.Rows())
	}
}

func TestMarkKeysMoveAcrossFiles(t *testing.T) {
	a, fa, fb := tourApp(t)
	markCall(t, a, "add", fa, "50", "a50")
	markCall(t, a, "add", fa, "20", "a20")
	markCall(t, a, "add", fb, "3", "b3")
	a.files().Open(fa)
	a.desk.CurText().Buf.SetCursor(30, 0, false)
	at := func(path string, row int) {
		t.Helper()
		tb := a.desk.CurText()
		if tb.Buf.Path != path || tb.Buf.Cur.Row != row {
			t.Fatalf("at %s:%d, want %s:%d", tb.Buf.Path, tb.Buf.Cur.Row+1, path, row+1)
		}
	}
	pressKeys(a, "]", "m")
	at(fa, 49)
	pressKeys(a, "]", "m")
	at(fb, 2)
	pressKeys(a, "]", "m") // round to the first
	at(fa, 19)
	pressKeys(a, "[", "m")
	at(fb, 2)
	pressKeys(a, "space", "k", "p")
	at(fa, 49)
	pressKeys(a, "space", "k", "n")
	at(fb, 2)

	// the hint shows on a line with a mark
	if h := a.StatusOf().Msg; !dicttest.Is(h, dict.Dict.MarkHint) {
		t.Errorf("status on a mark = %v", h)
	}
	pressKeys(a, "space", "k", "d")
	if a.link.MarkCount(fb) != 0 || a.link.MarkCount(fa) != 2 {
		t.Errorf("after done: %d %d", a.link.MarkCount(fa), a.link.MarkCount(fb))
	}
	if h := a.StatusOf().Msg; dicttest.Is(h, dict.Dict.MarkHint) {
		t.Error("the hint stays after the mark is gone")
	}
	pressKeys(a, "space", "k", "d")
	if !dicttest.Is(a.status.Msg(), dict.Dict.MarkNoneLine) {
		t.Errorf("done on a line without a mark: %v", a.status.Msg())
	}
	a.files().Open(fa)
	pressKeys(a, "space", "k", "D")
	if a.link.MarkCount(fa) != 0 {
		t.Errorf("after D: %d", a.link.MarkCount(fa))
	}
	pressKeys(a, "]", "m")
	if !dicttest.Is(a.status.Msg(), dict.Dict.MarkNone) {
		t.Errorf("]m with no marks: %v", a.status.Msg())
	}
}

func TestMarkList(t *testing.T) {
	a, fa, fb := tourApp(t)
	markCall(t, a, "add", fa, "50", "a50")
	markCall(t, a, "add", fb, "3", "b3")
	pressKeys(a, "space", "k", "l")
	if !a.pal.Open() {
		t.Fatal("the list did not open")
	}
	var labels []string
	for _, it := range a.pal.Rows() {
		labels = append(labels, it.Label.String())
	}
	if s := strings.Join(labels, " | "); s != "a.txt:50 a50 | b.txt:3 b3" {
		t.Errorf("items = %s", s)
	}
	a.pal.Close()
	a.pal.Picked(0)
	if tb := a.desk.CurText(); tb.Buf.Path != fa || tb.Buf.Cur.Row != 49 {
		t.Errorf("picked: %s:%d", tb.Buf.Path, tb.Buf.Cur.Row+1)
	}
}

func TestMarkCountInChanges(t *testing.T) {
	a, file := gitDiffApp(t)
	markCall(t, a, "add", file, "1", "one")
	markCall(t, a, "add", file, "2", "two")
	l := a.side().Changes(10)
	found := false
	for _, r := range l.Rows {
		if r.Name == "a.txt" {
			found = r.Marks == 2
		}
	}
	if !found {
		t.Errorf("rows = %+v", l.Rows)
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
	a.regions.SetFocus(regions.FocusEditor)
	for _, l := range []string{"12", "13", "14", "15", "16"} {
		markCall(t, a, "add", f, l, "n"+l)
	}
	tb := a.desk.CurText()
	h := a.regions.Sizes().EditRows
	inView := func(what string) {
		t.Helper()
		if r := textRow(a, tb, tb.Buf.Cur.Row); r < 0 || r >= h {
			t.Errorf("%s: the cursor's line %d is on row %d of %d (scroll %d)", what, tb.Buf.Cur.Row+1, r, h, tb.Buf.ScrollRow)
		}
	}
	tb.Buf.SetCursor(39, 0, false)
	a.desk.Follow()
	fit(a, tb, a.regions.Sizes().TextCols, h)
	for range 8 {
		a.Update(ctrlAltU)
		inView("Ctrl+Alt+U")
	}
	for range 8 {
		a.Update(ctrlAltD)
		inView("Ctrl+Alt+D")
	}
	tb.Buf.ScrollRow = 0
	pressKeys(a, "g", "b")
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
	tb := s.desk.CurText()
	tb.Buf.SetCursor(2, 0, false)
	if n := s.link.Notes(tb); n != nil {
		t.Errorf("marks = %v", n)
	}
	if h := s.StatusOf().Msg; dicttest.Is(h, dict.Dict.MarkHint) {
		t.Error("the keys of the marks are hinted")
	}
	pressKeys(s, "]", "m")
	if tb.Buf.Cur.Row != 2 || !s.status.Msg().IsZero() {
		t.Errorf("]m: row %d, msg %v", tb.Buf.Cur.Row, s.status.Msg())
	}
	if r := markCall(t, s, "add", fa, "4", "x"); r.OK {
		t.Errorf("add in single-file mode: %+v", r)
	}
	if r := markCall(t, s, "list", "", "", ""); r.OK {
		t.Errorf("list in single-file mode: %+v", r)
	}
}

// keptLine is the line (1-based) of the first mark in the marks file of a.
func keptLine(t *testing.T, a *State) int {
	t.Helper()
	file, _ := agent.MarksFile(a.build().Config, a.root)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var in struct {
		Marks []struct {
			Line int `json:"line"`
		} `json:"marks"`
	}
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
		save func(a *State) []event.Effect
	}{
		{name: "wa", save: func(a *State) []event.Effect { return a.ExecCommand("wa") }},
		{name: "wq", save: func(a *State) []event.Effect { a.ExecCommand("wq"); return nil }},
		{name: "x", save: func(a *State) []event.Effect { a.ExecCommand("x"); return nil }},
		{name: "wqa", save: func(a *State) []event.Effect { a.ExecCommand("wqa"); return nil }},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, fa, _ := tourApp(t)
			markCall(t, a, "add", fa, "3", "look")
			a.files().Open(fa)
			tb := a.desk.CurText()
			tb.Buf.SetCursor(0, 0, false)
			tb.Buf.Insert("new\n")
			runMarkWrites(t, a, a.Apply(func() []event.Effect { return c.save(a) }))
			if a.status.Bad() {
				t.Fatalf("save: %v", a.status.Msg())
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
	a.regions.SetFocus(regions.FocusExplorer)
	a.Agents().StepMark(a.desk.Cur(), 1)
	if a.regions.Focus() != regions.FocusEditor || a.desk.CurText().Buf.Cur.Row != 49 {
		t.Errorf("after Space k n: focus %v, row %d", a.regions.Focus(), a.desk.CurText().Buf.Cur.Row)
	}
	a.regions.SetFocus(regions.FocusExplorer)
	a.Agents().Did(a.link.PickMark(&a.desk))
	a.pal.Close()
	a.pal.Picked(0)
	if a.regions.Focus() != regions.FocusEditor {
		t.Errorf("after a pick from the list: focus %v", a.regions.Focus())
	}
}

// The end of a write takes in the marks that another shj of the folder put.
func TestMarksOfAnotherEditorComeIn(t *testing.T) {
	a, fa, fb := tourApp(t)
	b, _ := newTestCore(t, a.root, "", 100, 30)
	b.link.ReadMarks() // read before a puts any mark
	markCall(t, a, "add", fa, "3", "from a")
	markCall(t, b, "add", fb, "4", "from b")
	if r := markCall(t, b, "list", "", "", ""); r.Message != "a.txt:3: from a\nb.txt:4: from b" {
		t.Errorf("b's list = %q", r.Message)
	}
}
