package agent_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// text is the lines ls.
func text(ls ...string) [][]rune {
	var out [][]rune
	for _, l := range ls {
		out = append(out, []rune(l))
	}
	return out
}

// marksIn is the marks of a folder that has none yet, kept in a state
// directory of the test's own.
func marksIn(t *testing.T, root string) *agent.Marks {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	return readIn(root)
}

// readIn is the marks of the folder root as another editor reads them now.
func readIn(root string) *agent.Marks {
	var am agent.Marks
	am.Read(root, false, stateOptions)
	return &am
}

func stateOptions() settings.Options {
	return settings.Options{DirSuffix: "", Sections: nil, NoProject: false}
}

// kept is the marks file of the folder root and the marks in it, "line: note"
// (1-based) of each.
func kept(root string) (file, marks string) {
	file, _ = agent.MarksFile(stateOptions(), root)
	return file, notes(agent.ReadMarksFile(file))
}

func notes(list []agent.LineMark) string {
	var out []string
	for _, m := range list {
		out = append(out, fmt.Sprintf("%s:%d: %s", m.Path, m.Line+1, m.Note))
	}
	return strings.Join(out, ", ")
}

// put puts a mark on line (0-based) of the file at path, which must do.
func put(t *testing.T, am *agent.Marks, path string, line int, lines [][]rune, note string) []agent.Outcome {
	t.Helper()
	why, outs := am.Put(agent.PointerTo(path, line, line), "f", lines, note)
	if !why.IsZero() {
		t.Fatalf("put: %v", why)
	}
	return outs
}

// notice is the line for the person that outs begins with.
func notice(t *testing.T, outs []agent.Outcome) agent.Notice {
	t.Helper()
	if len(outs) > 0 {
		if n, ok := outs[0].(agent.Notice); ok {
			return n
		}
	}
	t.Fatalf("got %#v", outs)
	panic("unreachable")
}

// save runs the write that outs ends with, and gives its end to am.
func save(t *testing.T, am *agent.Marks, outs []agent.Outcome) {
	t.Helper()
	if len(outs) > 0 {
		if s, ok := outs[len(outs)-1].(agent.Save); ok {
			if outs := am.Saved(s.Write()); outs != nil {
				t.Fatalf("save: %#v", outs)
			}
			return
		}
	}
	t.Fatalf("nothing to save: %#v", outs)
}

// A file that got shorter between the check of the line and the read the
// mark is made from refuses the mark.
func TestPutOnAFileThatGotShorter(t *testing.T) {
	am := marksIn(t, "/r")
	if why, outs := am.Put(agent.PointerTo("/r/f", 5, 5), "f", text("a", "b"), "x"); !dicttest.Is(why, dict.Dict.ControlPointOutside) || outs != nil || len(am.List()) != 0 {
		t.Errorf("answer = %v %#v, marks %v", why, outs, am.List())
	}
}

func TestMarkOfReadsWhatTheAgentWrote(t *testing.T) {
	for _, c := range []struct {
		name, path, line, text string
		why                    any // the reason; "" = it is taken
	}{
		{name: "a line and words", path: "/f", line: " 3 ", text: " a\n b ", why: ""},
		{name: "not a line", path: "/f", line: "x", text: "a", why: dict.Dict.ControlMarkBadLine},
		{name: "a range", path: "/f", line: "3-4", text: "a", why: dict.Dict.ControlMarkBadLine},
		{name: "no words", path: "/f", line: "3", text: " \n", why: dict.Dict.ControlMarkNoNote},
		{name: "not an absolute path", path: "f", line: "3", text: "a", why: dict.Dict.ControlCantOpen},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, note, why := agent.MarkOf(c.path, c.line, c.text)
			if c.why != "" {
				if !dicttest.In(why.String(), c.why) {
					t.Fatalf("why = %v", why)
				}
				return
			}
			if !why.IsZero() || p.Path != "/f" || p.Start != 2 || p.End != 2 || note != "a b" {
				t.Fatalf("got %+v %q %v", p, note, why)
			}
		})
	}
}

// What the person removes is said, and written.
func TestRemoveMarks(t *testing.T) {
	am := marksIn(t, "/r")
	lines := text("a", "b", "c")
	save(t, am, put(t, am, "/r/f", 0, lines, "one"))
	save(t, am, put(t, am, "/r/f", 2, lines, "two"))
	save(t, am, put(t, am, "/r/g", 1, lines, "three"))

	if outs := am.RemoveLine("/r/f", lines, 1); len(outs) != 1 || !dicttest.Is(notice(t, outs).Msg, dict.Dict.MarkNoneLine) {
		t.Errorf("a line with none: %#v", outs)
	}
	outs := am.RemoveLine("/r/f", lines, 2)
	if n := notice(t, outs); !dicttest.Is(n.Msg, dict.Dict.MarkRemoved) || n.Bad || am.Count("/r/f") != 1 {
		t.Errorf("a line with one: %#v, %d left", outs, am.Count("/r/f"))
	}
	save(t, am, outs)

	outs = am.RemoveFile("/r/f")
	if n := notice(t, outs); !dicttest.Is(n.Msg, dict.Dict.MarkCleared) || am.Count("/r/f") != 0 || am.Count("/r/g") != 1 {
		t.Errorf("a file: %#v, marks %v", outs, am.List())
	}
	save(t, am, outs)
	if outs := am.RemoveFile("/r/f"); len(outs) != 1 || !dicttest.Is(notice(t, outs).Msg, dict.Dict.MarkNoneFile) {
		t.Errorf("a file with none: %#v", outs)
	}
}

// A mark whose line moved is written down on its new line; one that did not
// move is not.
func TestSettleWritesTheLinesThatMoved(t *testing.T) {
	am := marksIn(t, "/r")
	save(t, am, put(t, am, "/r/f", 1, text("a", "b"), "x"))
	if outs := am.Settle("/r/f", text("a", "b", "c")); outs != nil {
		t.Errorf("nothing moved: %#v", outs)
	}
	save(t, am, am.Settle("/r/f", text("new", "a", "b")))
	if m := am.List()[0]; m.Line != 2 {
		t.Errorf("line = %d, want 2", m.Line)
	}
}

func TestStepGoesRoundTheMarks(t *testing.T) {
	am := marksIn(t, "/r")
	lines := text("a", "b", "c")
	if outs := agent.Step(am.Placed(nil), "/r/f", 0, 1); len(outs) != 1 || !dicttest.Is(notice(t, outs).Msg, dict.Dict.MarkNone) {
		t.Errorf("no marks: %#v", outs)
	}
	put(t, am, "/r/f", 0, lines, "f0")
	put(t, am, "/r/f", 2, lines, "f2")
	put(t, am, "/r/g", 1, lines, "g1")
	ms := am.Placed(func(string) [][]rune { return lines })
	for _, c := range []struct {
		name   string
		path   string
		row, d int
		want   string
	}{
		{name: "next in the file", path: "/r/f", row: 0, d: 1, want: "f2"},
		{name: "on into the next file", path: "/r/f", row: 2, d: 1, want: "g1"},
		{name: "round to the first", path: "/r/g", row: 1, d: 1, want: "f0"},
		{name: "back in the file", path: "/r/f", row: 2, d: -1, want: "f0"},
		{name: "round to the last", path: "/r/f", row: 0, d: -1, want: "g1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			outs := agent.Step(ms, c.path, c.row, c.d)
			if len(outs) != 1 {
				t.Fatalf("got %#v", outs)
			}
			if g, ok := outs[0].(agent.Goto); !ok || g.Mark.Note != c.want {
				t.Fatalf("got %#v, want %s", outs, c.want)
			}
		})
	}
}

func TestPlaceMarkFollowsTheText(t *testing.T) {
	m := agent.LineMark{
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
		{lines: text("a", "b", "c", "d"), want: 2},           // still there
		{lines: text("x", "a", "b", "c", "d"), want: 3},      // moved down
		{lines: text("b", "c", "d"), want: 1},                // moved up
		{lines: text("c", "a", "b", "z", "y", "c"), want: 0}, // the nearer of two
		{lines: text("a", "b", "z", "d"), want: 2},           // gone: its own line
		{lines: text("a"), want: 0},                          // gone and past the end
	} {
		if got := agent.PlaceMark(m, c.lines); got != c.want {
			t.Errorf("%q: %d, want %d", c.lines, got, c.want)
		}
	}
}

// Two editors of one folder keep each other's marks: a write applies this one's
// changes to what the file has now, and takes the other's marks in.
func TestTwoEditorsKeepEachOthersMarks(t *testing.T) {
	a := marksIn(t, "/r")
	b := readIn("/r") // before a puts any mark
	lines := text("1", "2", "3", "4", "5")
	save(t, a, put(t, a, "/r/f", 2, lines, "from a"))
	save(t, b, put(t, b, "/r/g", 3, lines, "from b"))
	if got := notes(b.List()); got != "/r/f:3: from a, /r/g:4: from b" {
		t.Errorf("b has %s", got)
	}
	save(t, a, put(t, a, "/r/f", 4, lines, "a again"))
	_, outs := b.Clear("/r/g")
	save(t, b, outs)
	if _, got := kept("/r"); got != "/r/f:3: from a, /r/f:5: a again" {
		t.Errorf("the file has %s", got)
	}
}

// What an editor does to marks that another one put, or moved, since it read
// them is done to those marks.
func TestMarksChangedByAnotherEditor(t *testing.T) {
	lines := text("1", "2", "3", "4")
	for _, c := range []struct {
		name string
		do   func(b *agent.Marks) []agent.Outcome
		want string
	}{
		{name: "a new mark on its line takes its place", do: func(b *agent.Marks) []agent.Outcome {
			return put(t, b, "/r/f", 2, lines, "from b")
		}, want: "/r/f:3: from b"},
		{name: "clear takes it away", do: func(b *agent.Marks) []agent.Outcome {
			_, outs := b.Clear("")
			return outs
		}, want: ""},
	} {
		a := marksIn(t, "/r")
		b := readIn("/r") // before a puts any mark
		save(t, a, put(t, a, "/r/f", 2, lines, "from a"))
		save(t, b, c.do(b))
		if _, got := kept("/r"); got != c.want {
			t.Errorf("%s: the file has %q", c.name, got)
		}
	}

	a := marksIn(t, "/r")
	save(t, a, put(t, a, "/r/f", 2, lines, "look"))
	b := readIn("/r") // before a moves it
	moved := text("new", "1", "2", "3", "4")
	save(t, a, a.Settle("/r/f", moved))
	if _, got := kept("/r"); got != "/r/f:4: look" {
		t.Fatalf("after the move: the file has %q", got)
	}
	save(t, b, b.RemoveLine("/r/f", moved, 3))
	if _, got := kept("/r"); got != "" || len(b.List()) != 0 {
		t.Errorf("removed where it is now: the file has %q, b %q", got, notes(b.List()))
	}
}

// writeOf is the write that outs ends with, not made yet.
func writeOf(t *testing.T, outs []agent.Outcome) agent.Save {
	t.Helper()
	if len(outs) > 0 {
		if s, ok := outs[len(outs)-1].(agent.Save); ok {
			return s
		}
	}
	t.Fatalf("nothing to save: %#v", outs)
	panic("unreachable")
}

// A change whose write failed is written by the next write, and stays in the
// editor meanwhile.
func TestWriteThatFailedIsWrittenNext(t *testing.T) {
	am, lines := marksIn(t, "/r"), text("1", "2", "3")
	save(t, am, put(t, am, "/r/f", 0, lines, "first"))
	file, _ := kept("/r")
	if err := os.Remove(file + ".lock"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(file+".lock", 0o700); err != nil { // the lock cannot be opened
		t.Fatal(err)
	}
	outs := am.Saved(writeOf(t, put(t, am, "/r/f", 1, lines, "second")).Write())
	if n := notice(t, outs); !dicttest.Is(n.Msg, dict.Dict.MarkSaveFail) || !n.Bad {
		t.Fatalf("the write did not fail: %#v", outs)
	}
	if err := os.Remove(file + ".lock"); err != nil {
		t.Fatal(err)
	}
	save(t, am, put(t, am, "/r/f", 2, lines, "third"))
	want := "/r/f:1: first, /r/f:2: second, /r/f:3: third"
	if _, got := kept("/r"); got != want || notes(am.List()) != want {
		t.Errorf("the file has %s, the editor %s", got, notes(am.List()))
	}
}

// The end of a write that comes after the end of a later write does not take
// the editor's marks back to the older list.
func TestWritesEndOutOfOrder(t *testing.T) {
	am, lines := marksIn(t, "/r"), text("1", "2")
	first := writeOf(t, put(t, am, "/r/f", 0, lines, "x")).Write()
	second := writeOf(t, put(t, am, "/r/f", 1, lines, "y")).Write()
	am.Saved(second)
	am.Saved(first)
	if len(am.List()) != 2 {
		t.Errorf("marks = %s", notes(am.List()))
	}
}

// The changes are written in the order they were made, whichever write runs
// first.
func TestWritesKeepTheirOrder(t *testing.T) {
	am := marksIn(t, "/r")
	add := put(t, am, "/r/f", 0, text("1"), "x")
	_, clear := am.Clear("")
	save(t, am, clear) // the later one runs first and writes both
	save(t, am, add)
	file, _ := kept("/r")
	if _, err := os.Stat(file); !os.IsNotExist(err) || len(am.List()) != 0 {
		t.Errorf("the mark came back: %v %s", err, notes(am.List()))
	}
}

// A mark added to an open file replaces the mark on the line it had when it
// was added, though the lines move before the change is written.
func TestAddKeepsItsLines(t *testing.T) {
	am, lines := marksIn(t, "/r"), text("1", "2", "3", "4")
	save(t, am, put(t, am, "/r/f", 2, lines, "three"))
	save(t, am, put(t, am, "/r/f", 3, lines, "four"))
	outs := put(t, am, "/r/f", 2, lines, "new")
	lines[2], lines[3] = lines[3], lines[2] // the lines swap in place before the write
	save(t, am, outs)
	if _, got := kept("/r"); got != "/r/f:3: new, /r/f:4: four" {
		t.Errorf("the file has %s", got)
	}
}
