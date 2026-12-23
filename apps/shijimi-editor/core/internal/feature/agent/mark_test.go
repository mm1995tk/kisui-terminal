package agent

import (
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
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
func marksIn(t *testing.T, root string) *Marks {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	var am Marks
	am.Read(root, false, func() config.Options { return config.Options{DirSuffix: "", Sections: nil, NoProject: false} })
	return &am
}

// put puts a mark on line (0-based) of the file at path, which must do.
func put(t *testing.T, am *Marks, path string, line int, lines [][]rune, note string) []Outcome {
	t.Helper()
	why, outs := am.Put(PointerTo(path, line, line), "f", lines, note)
	if !why.IsZero() {
		t.Fatalf("put: %v", why)
	}
	return outs
}

// notice is the line for the person that outs begins with.
func notice(t *testing.T, outs []Outcome) Notice {
	t.Helper()
	if len(outs) > 0 {
		if n, ok := outs[0].(Notice); ok {
			return n
		}
	}
	t.Fatalf("got %#v", outs)
	panic("unreachable")
}

// save runs the write that outs ends with, and gives its end to am.
func save(t *testing.T, am *Marks, outs []Outcome) {
	t.Helper()
	if len(outs) > 0 {
		if s, ok := outs[len(outs)-1].(Save); ok {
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
	if why, outs := am.Put(PointerTo("/r/f", 5, 5), "f", text("a", "b"), "x"); why.Key != "ctl.point.outside" || outs != nil || len(am.List()) != 0 {
		t.Errorf("answer = %v %#v, marks %v", why, outs, am.List())
	}
}

func TestMarkOfReadsWhatTheAgentWrote(t *testing.T) {
	for _, c := range []struct {
		name, path, line, text string
		why                    string // the key of the reason; "" = it is taken
	}{
		{name: "a line and words", path: "/f", line: " 3 ", text: " a\n b ", why: ""},
		{name: "not a line", path: "/f", line: "x", text: "a", why: "ctl.mark.badline"},
		{name: "a range", path: "/f", line: "3-4", text: "a", why: "ctl.mark.badline"},
		{name: "no words", path: "/f", line: "3", text: " \n", why: "ctl.mark.nonote"},
		{name: "not an absolute path", path: "f", line: "3", text: "a", why: "ctl.cantopen"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, note, why := MarkOf(c.path, c.line, c.text)
			if c.why != "" {
				if !strings.HasPrefix(why.String(), c.why) {
					t.Fatalf("why = %v, want %s", why, c.why)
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

	if outs := am.RemoveLine("/r/f", lines, 1); len(outs) != 1 || notice(t, outs).Msg.Key != "mark.noneline" {
		t.Errorf("a line with none: %#v", outs)
	}
	outs := am.RemoveLine("/r/f", lines, 2)
	if n := notice(t, outs); n.Msg.Key != "mark.removed" || n.Bad || am.Count("/r/f") != 1 {
		t.Errorf("a line with one: %#v, %d left", outs, am.Count("/r/f"))
	}
	save(t, am, outs)

	outs = am.RemoveFile("/r/f")
	if n := notice(t, outs); n.Msg.Key != "mark.cleared" || am.Count("/r/f") != 0 || am.Count("/r/g") != 1 {
		t.Errorf("a file: %#v, marks %v", outs, am.List())
	}
	save(t, am, outs)
	if outs := am.RemoveFile("/r/f"); len(outs) != 1 || notice(t, outs).Msg.Key != "mark.nonefile" {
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
	if outs := Step(am.Placed(nil), "/r/f", 0, 1); len(outs) != 1 || notice(t, outs).Msg.Key != "mark.none" {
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
			outs := Step(ms, c.path, c.row, c.d)
			if len(outs) != 1 {
				t.Fatalf("got %#v", outs)
			}
			if g, ok := outs[0].(Goto); !ok || g.Mark.Note != c.want {
				t.Fatalf("got %#v, want %s", outs, c.want)
			}
		})
	}
}

func TestPlaceMarkFollowsTheText(t *testing.T) {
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
		{lines: text("a", "b", "c", "d"), want: 2},           // still there
		{lines: text("x", "a", "b", "c", "d"), want: 3},      // moved down
		{lines: text("b", "c", "d"), want: 1},                // moved up
		{lines: text("c", "a", "b", "z", "y", "c"), want: 0}, // the nearer of two
		{lines: text("a", "b", "z", "d"), want: 2},           // gone: its own line
		{lines: text("a"), want: 0},                          // gone and past the end
	} {
		if got := PlaceMark(m, c.lines); got != c.want {
			t.Errorf("%q: %d, want %d", c.lines, got, c.want)
		}
	}
}
