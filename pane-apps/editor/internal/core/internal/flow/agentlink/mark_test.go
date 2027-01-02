package agentlink_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// mark is the answer to "shj mark", with the marks file written.
func mark(t *testing.T, s *agentlink.State, d *desk.State, op, path, line, text string) ctl.Response {
	t.Helper()
	r, outs := s.Mark(d, ctl.Request{Cmd: "mark", Op: op, Path: path, Line: line, Text: text, Stops: nil})
	for _, o := range outs {
		if o, ok := o.(agentlink.Run); ok {
			done := o.Do()
			if w, ok := done.(agentlink.Written); ok && w.Err != nil {
				t.Fatalf("write: %v", w.Err)
			}
			s.Take(done)
		}
	}
	return r.Wire()
}

func TestMarkAddListClear(t *testing.T) {
	s, d, fa, fb := linked(t)
	for _, m := range []struct{ path, line, note string }{
		{path: fa, line: "17", note: "  check\nthis  "},
		{path: fb, line: "2", note: "b two"},
		{path: fa, line: "5", note: "a five"},
		{path: fa, line: "5", note: "a five again"}, // the same line again takes the new words
	} {
		if r := mark(t, s, d, "add", m.path, m.line, m.note); !r.OK {
			t.Fatalf("add %+v: %+v", m, r)
		}
	}
	r := mark(t, s, d, "list", "", "", "")
	if want := "a.txt:5: a five again\na.txt:17: check this\nb.txt:2: b two"; !r.OK || r.Message != want {
		t.Fatalf("list = %+v, want %q", r, want)
	}
	if s.MarkCount(fa) != 2 || s.MarkCount(fb) != 1 {
		t.Errorf("counts = %d %d", s.MarkCount(fa), s.MarkCount(fb))
	}
	if r := mark(t, s, d, "clear", fa, "", ""); !r.OK || r.Message != msg.T1(dict.Dict.MarkCleared, 2).String() {
		t.Errorf("clear a = %+v", r)
	}
	if r := mark(t, s, d, "list", "", "", ""); r.Message != "b.txt:2: b two" {
		t.Errorf("list after clear = %q", r.Message)
	}
	if r := mark(t, s, d, "clear", "", "", ""); !r.OK {
		t.Errorf("clear = %+v", r)
	}
	if r := mark(t, s, d, "list", "", "", ""); r.Message != "" {
		t.Errorf("list after clear all = %q", r.Message)
	}
}

func TestMarkRefusesWhatIsNotThere(t *testing.T) {
	s, d, fa, _ := linked(t)
	for _, c := range []struct{ op, path, line, text, why string }{
		{op: "add", path: fa, line: "22", text: "x", why: "outside"},
		{op: "add", path: fa, line: "0", text: "x", why: "line 0"},
		{op: "add", path: fa, line: "3-4", text: "x", why: "a range"},
		{op: "add", path: fa, line: "3", text: "  ", why: "no words"},
		{op: "add", path: filepath.Join(filepath.Dir(fa), "none.txt"), line: "1", text: "x", why: "no file"},
		{op: "add", path: "rel.txt", line: "1", text: "x", why: "relative"},
		{op: "nope", path: "", line: "", text: "", why: "unknown op"},
	} {
		if r := mark(t, s, d, c.op, c.path, c.line, c.text); r.OK || r.Error == "" {
			t.Errorf("%s: %+v", c.why, r)
		}
	}
	if r := mark(t, s, d, "list", "", "", ""); r.Message != "" {
		t.Errorf("marks = %q", r.Message)
	}
}

// The marks of a folder are kept in the user's state directory and read by
// the next editor of the folder.
func TestMarksAreKeptForTheFolder(t *testing.T) {
	s, d, fa, _ := linked(t)
	mark(t, s, d, "add", fa, "3", "kept")
	file, _ := agent.MarksFile(build(), filepath.Dir(fa))
	if !strings.HasPrefix(file, os.Getenv("XDG_STATE_HOME")) {
		t.Fatalf("marks file %s is not in the state directory", file)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("no marks file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(fa), ".shijimi-editor")); err == nil {
		t.Error("something was written in the folder")
	}
	next := agentlink.New(filepath.Dir(fa), false, build())
	next.ReadMarks()
	if got := next.Agent().Marks().List(); len(got) != 1 || got[0].Path != fa || got[0].Line != 2 || got[0].Note != "kept" || got[0].Text != "line" {
		t.Errorf("read back = %+v", got)
	}
	mark(t, &next, d, "clear", "", "", "")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("the file of no marks is still there: %v", err)
	}
}

// The end of a write takes in the marks that another shj of the folder put.
func TestMarksOfAnotherEditorComeIn(t *testing.T) {
	a, d, fa, fb := linked(t)
	b := agentlink.New(filepath.Dir(fa), false, build())
	b.ReadMarks() // read before a puts any mark
	mark(t, a, d, "add", fa, "3", "from a")
	mark(t, &b, d, "add", fb, "4", "from b")
	if r := mark(t, &b, d, "list", "", "", ""); r.Message != "a.txt:3: from a\nb.txt:4: from b" {
		t.Errorf("b's list = %q", r.Message)
	}
}

func TestSingleFileModeRefusesMarks(t *testing.T) {
	_, d, fa, _ := linked(t)
	s := agentlink.New(filepath.Dir(fa), true, build())
	for _, op := range []string{"add", "list", "clear"} {
		if r := mark(t, &s, d, op, fa, "4", "x"); r.OK {
			t.Errorf("%s: %+v", op, r)
		}
	}
}
