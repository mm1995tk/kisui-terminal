package agentlink_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

func point(s *agentlink.State, d *desk.State, path, lines string) ctl.Response {
	r, _ := s.Point(d, screen(), ctl.Request{Cmd: "point", Op: "", Path: path, Line: lines, Text: "look", Stops: nil})
	return r.Wire()
}

func TestPointRefusesWhatIsNotThere(t *testing.T) {
	s, d, f, _ := linked(t)
	big := filepath.Join(filepath.Dir(f), "big.log")
	if err := os.WriteFile(big, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(big, desk.MaxOpenSize+1); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ path, lines, want string }{
		{path: filepath.Join(filepath.Dir(f), "nosuch.txt"), lines: "1", want: dict.Current().ControlPointNoFile("nosuch.txt")},
		{path: filepath.Dir(f), lines: "1", want: dict.Current().ControlPointNoFile(".")},
		{path: f, lines: "22", want: dict.Current().ControlPointOutside(22, "a.txt", 21)},
		{path: f, lines: "2-29", want: dict.Current().ControlPointOutside(29, "a.txt", 21)},
		{path: f, lines: "x", want: dict.Current().ControlPointBadLine("x")},
		{path: "a.txt", lines: "1", want: dict.Current().ControlCantOpen() + "a.txt"},
		{path: big, lines: "1", want: dict.Current().FileTooLarge("big.log")},
	} {
		if r := point(s, d, c.path, c.lines); r.OK || r.Error != c.want {
			t.Errorf("%s %s: %+v, want %q", c.path, c.lines, r, c.want)
		}
	}
	if len(d.All()) != 0 || s.Agent().Point().Cur() != nil {
		t.Errorf("a refused pointing changed things: tabs=%d point=%v", len(d.All()), s.Agent().Point().Cur())
	}
}

// An image, a video and a PDF have no lines to point at, which their extension says.
func TestPointRefusesWhatHasNoLines(t *testing.T) {
	s, d, f, _ := linked(t)
	for name, has := range map[string]bool{
		"a.mp4": false, "A.MOV": false, "a.avif": false, "A.PDF": false, "a.png": false,
		"b.txt": true, "a": true, "a.mp4.txt": true, "a.pdf.bak": true,
	} {
		path := filepath.Join(filepath.Dir(f), name)
		if err := os.WriteFile(path, []byte("1\n2\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if r := point(s, d, path, "1"); r.OK != has {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

// The lines are in the source, which a full preview does not show.
func TestPointShowsTheSourceBesideAFullPreview(t *testing.T) {
	s, d, text, _ := linked(t)
	f := filepath.Join(filepath.Dir(text), "a.md")
	if err := os.WriteFile(f, []byte("# a\n\nb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.Open(f); !ok {
		t.Fatal("not opened")
	}
	d.CurText().Preview().Restore(markdown.PreviewFull)
	if r := point(s, d, f, "3"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	if got := d.CurText().Preview().Mode(); got != markdown.PreviewSplit {
		t.Errorf("preview = %v, want the source beside it", got)
	}
}

// A file open through a symbolic link is pointed at in the tab that it has.
func TestPointThroughASymbolicLink(t *testing.T) {
	s, d, f, _ := linked(t)
	link := filepath.Join(filepath.Dir(f), "link.txt")
	if err := os.Symlink(f, link); err != nil {
		t.Skip("no symbolic links here")
	}
	if _, ok := d.Open(link); !ok {
		t.Fatal("not opened")
	}
	if r := point(s, d, f, "5"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	tab := d.CurText()
	if len(d.All()) != 1 || tab.Path() != link || tab.Buf.Cur.Row != 4 {
		t.Errorf("%d tabs, %s at row %d", len(d.All()), tab.Path(), tab.Buf.Cur.Row)
	}
	if _, _, ok := s.Bubble(tab); !ok {
		t.Error("no bubble on the tab of the link")
	}
}
