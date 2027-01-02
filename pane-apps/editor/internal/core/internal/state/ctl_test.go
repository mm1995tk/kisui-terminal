package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

func ctlCall(a *editor, r ctl.Request) ctl.Response {
	ch := make(chan agentlink.Answer, 1)
	for _, e := range a.HandleEvent(event.CtlCall{Req: r, Reply: ch}) {
		if rc, ok := e.(event.ReplyCtl); ok {
			rc.To <- rc.Resp
		}
	}
	return (<-ch).Wire()
}

func TestCtlDiffTurnsOnGitDiffMode(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("1\n"), 0o644)
	a := newCoreAt(dir, "")
	if r := ctlCall(a, ctl.Request{
		Cmd:   "diff",
		Path:  f,
		Op:    "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); !r.OK {
		t.Fatalf("diff: %+v", r)
	}
	if !a.Facts().DiffOn || a.Facts().Cur.Text() == nil || a.Facts().Cur.Text().Buf.Path != f {
		t.Errorf("on=%v cur=%v", a.Facts().DiffOn, a.Facts().Cur.Text())
	}
}

func TestCtlExec(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.md")
	os.WriteFile(f, []byte("# a\n"), 0o644)
	a := newCoreAt(dir, f)

	r := ctlCall(a, ctl.Request{
		Cmd:   "exec",
		Line:  "nosuch",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	})
	if r.OK || r.Error != dict.Current().ExUnknownCmd("nosuch") {
		t.Errorf("unknown: %+v", r)
	}
	for _, line := range []string{":q", ":q!", ":wq", ":bc!", "qa"} {
		if r := ctlCall(a, ctl.Request{
			Cmd:   "exec",
			Line:  line,
			Op:    "",
			Path:  "",
			Text:  "",
			Stops: nil,
		}); r.OK || r.Error == "" {
			t.Errorf("%s should be refused: %+v", line, r)
		}
	}
	for _, line := range []string{":o", ":pr", ":pr foo", ":theme", ":symbol", ":action", ":grep", ":replace"} {
		if r := ctlCall(a, ctl.Request{
			Cmd:   "exec",
			Line:  line,
			Op:    "",
			Path:  "",
			Text:  "",
			Stops: nil,
		}); r.OK || inside(a).Pal.Open() {
			t.Errorf("%s should need a human: %+v open=%v", line, r, inside(a).Pal.Open())
		}
	}
	if r := ctlCall(a, ctl.Request{
		Cmd:   "exec",
		Line:  "  ",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); r.OK {
		t.Errorf("empty: %+v", r)
	}
	a.Facts().Cur.Text().Buf.Dirty = true
	for range 2 {
		if r := ctlCall(a, ctl.Request{
			Cmd:   "exec",
			Line:  ":bc",
			Op:    "",
			Path:  "",
			Text:  "",
			Stops: nil,
		}); r.OK {
			t.Errorf("bc with unsaved changes: %+v", r)
		}
	}
	if len(inside(a).Desk.All()) != 1 || inside(a).Ask.Current() != nil {
		t.Errorf("tab lost or a question left open: tabs=%d asked=%v", len(inside(a).Desk.All()), inside(a).Ask.Current())
	}
	if r := ctlCall(a, ctl.Request{
		Cmd:   "exec",
		Line:  ":reload",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); r.OK {
		t.Errorf("reload with unsaved changes: %+v", r)
	}
}

func TestCtlOpenOpensTheFileAndFocusesTheEditor(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "b.txt")
	os.WriteFile(f, []byte("1\n"), 0o644)
	a := newCoreAt(dir, "")
	inside(a).Regions.SetFocus(regions.FocusExplorer)
	if r := ctlCall(a, ctl.Request{
		Cmd:   "open",
		Path:  f,
		Op:    "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); !r.OK {
		t.Fatalf("open: %+v", r)
	}
	if a.Facts().Cur.Text() == nil || a.Facts().Cur.Text().Buf.Path != f || a.Facts().Focus != regions.FocusEditor {
		t.Errorf("cur=%v focus=%v", a.Facts().Cur.Text(), a.Facts().Focus)
	}
	if r := ctlCall(a, ctl.Request{
		Cmd:   "open",
		Path:  "b.txt",
		Op:    "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); r.OK {
		t.Error("a relative path must be refused")
	}
}

// Closing the file of single-file mode quits, which asks about another file with
// unsaved changes. An agent does not leave that question to the person.
func TestCtlExecLeavesNoQuestion(t *testing.T) {
	dir := t.TempDir()
	files := writeFiles(t, dir, "a.txt", "b.txt")
	a, err := newSingleCore(files[0])
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.Facts().Cur.Text().Buf.Insert("x")
	inside(a).Files.Open(files[1])
	r := ctlCall(a, ctl.Request{Cmd: "exec", Line: ":bc", Op: "", Path: "", Text: "", Stops: nil})
	if r.OK || inside(a).Ask.Current() != nil || a.front.exited {
		t.Errorf("answer %+v, asked %v", r, inside(a).Ask.Current())
	}
}
