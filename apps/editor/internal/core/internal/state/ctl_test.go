package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

func ctlCall(a *State, r ctl.Request) ctl.Response {
	ch := make(chan CtlAnswer, 1)
	for _, e := range a.handleCtl(CtlCall{Req: r, Reply: ch}) {
		if rc, ok := e.(ReplyCtl); ok {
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
	if !a.desk.Diff().On() || a.CurText() == nil || a.CurText().Buf.Path != f {
		t.Errorf("on=%v cur=%v", a.desk.Diff().On(), a.CurText())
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
		}); r.OK || a.pal.Open() {
			t.Errorf("%s should need a human: %+v open=%v", line, r, a.pal.Open())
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
	a.CurText().Buf.Dirty = true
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
	if len(a.desk.All()) != 1 || a.ask.Current() != nil {
		t.Errorf("tab lost or a question left open: tabs=%d asked=%v", len(a.desk.All()), a.ask.Current())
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

func TestReviewToRoot(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	a.root = "/repo/sub"
	*pullreq.PartsForTest(&a.pulls).Root = a.root
	a.desk = desk.New(desk.Place{Root: a.root, Top: "/repo", Single: false}, nil)
	if got := a.ReviewToRoot("sub/pkg/f.go"); got != "pkg/f.go" {
		t.Errorf("with gitTop: %q", got)
	}
	a.desk = desk.New(desk.Place{Root: a.root, Top: "", Single: false}, nil)
	if got := a.ReviewToRoot("pkg/f.go"); got != "pkg/f.go" {
		t.Errorf("without gitTop: %q", got)
	}
}

func TestCtlOpenOpensTheFileAndFocusesTheEditor(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "b.txt")
	os.WriteFile(f, []byte("1\n"), 0o644)
	a := newCoreAt(dir, "")
	a.regions.SetFocus(regions.FocusExplorer)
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
	if a.CurText() == nil || a.CurText().Buf.Path != f || a.regions.Focus() != regions.FocusEditor {
		t.Errorf("cur=%v focus=%v", a.CurText(), a.regions.Focus())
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
	a.CurText().Buf.Insert("x")
	a.OpenFile(files[1])
	r := ctlCall(a, ctl.Request{Cmd: "exec", Line: ":bc", Op: "", Path: "", Text: "", Stops: nil})
	if r.OK || a.ask.Current() != nil || a.out.ui.(*testFront).exited {
		t.Errorf("answer %+v, asked %v", r, a.ask.Current())
	}
}
