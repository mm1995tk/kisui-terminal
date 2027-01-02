package agentlink_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// linked is the agents of a new folder with a.txt and b.txt, 20 lines each, of which none is
// open.
func linked(t *testing.T) (s *agentlink.State, d *desk.State, fa, fb string) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir()) // the marks file
	dir := t.TempDir()
	fa, fb = filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	for _, f := range []string{fa, fb} {
		if err := os.WriteFile(f, []byte(strings.Repeat("line\n", 20)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files := desk.New(desk.Place{Root: dir, Top: "", Single: false}, nil)
	link := agentlink.New(dir, false, build())
	return &link, &files, fa, fb
}

// build is the options of an editor as it is released.
func build() settings.Options {
	return settings.Options{DirSuffix: "", Sections: nil, NoProject: false}
}

func screen() frame.Sizes {
	return frame.Sizes{
		ScreenW: 80, ScreenH: 24, EditRows: 20, EditorCols: 80, TextCols: 80,
		DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0,
	}
}

// noDiags is no language server.
type noDiags struct{}

func (noDiags) Diagnosed() []string                     { return nil }
func (noDiags) Diagnostics(string) []lspdata.Diagnostic { return nil }

// call calls tool with args, and gives what is asked of the editor and where the answer of
// a proposal comes.
func call(t *testing.T, s *agentlink.State, d *desk.State, tool string, args map[string]string) ([]agentlink.Outcome, chan ide.Reply) {
	t.Helper()
	b, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	to := make(chan ide.Reply, 2) // room for a second answer, which must not come
	return s.TakeCall(d, noDiags{}, agentlink.Call{Tool: tool, Args: b, Reply: to}), to
}

// told is the answers among outs.
func told(outs []agentlink.Outcome) []ide.Reply {
	var rs []ide.Reply
	for _, o := range outs {
		if o, ok := o.(agentlink.Tell); ok {
			rs = append(rs, o.Reply)
		}
	}
	return rs
}

func proposed(t *testing.T, s *agentlink.State, d *desk.State, f, name string) chan ide.Reply {
	t.Helper()
	outs, to := call(t, s, d, "openDiff", map[string]string{
		"old_file_path": f, "new_file_path": f, "new_file_contents": "new\n", "tab_name": name,
	})
	if len(outs) != 0 || len(to) != 0 {
		t.Fatalf("answered before the person decided: %v", outs)
	}
	return to
}

// Whatever ends a proposal, the call that waits for it is answered once: what comes after
// (the client closing the diff, another key) finds nothing to answer.
func TestProposalIsAnsweredOnce(t *testing.T) {
	for _, c := range []struct {
		name string
		end  func(s *agentlink.State, d *desk.State)
		want string
	}{
		{name: "accepted", end: func(s *agentlink.State, _ *desk.State) { s.Decided(s.Proposals().Accept()) }, want: "FILE_SAVED"},
		{name: "rejected", end: func(s *agentlink.State, _ *desk.State) { s.Decided(s.Proposals().Reject()) }, want: "DIFF_REJECTED"},
		{name: "closed by name", end: func(s *agentlink.State, d *desk.State) {
			call(t, s, d, "close_tab", map[string]string{"tab_name": "x"})
		}, want: "DIFF_REJECTED"},
		{name: "closed with all", end: func(s *agentlink.State, d *desk.State) { call(t, s, d, "closeAllDiffTabs", nil) }, want: "DIFF_REJECTED"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, d, fa, _ := linked(t)
			to := proposed(t, s, d, fa, "x")
			c.end(s, d)
			if len(to) != 1 {
				t.Fatalf("%d answers", len(to))
			}
			if r := <-to; r.Err != nil || r.Content[0].Text != c.want {
				t.Errorf("answer %+v, want %s", r, c.want)
			}
			s.Decided(s.Proposals().Accept())
			s.Decided(s.Proposals().Reject())
			call(t, s, d, "close_tab", map[string]string{"tab_name": "x"})
			s.Withdraw(to)
			if len(to) != 0 || s.Proposals().Len() != 0 {
				t.Errorf("answered again: %d, waiting %d", len(to), s.Proposals().Len())
			}
		})
	}
}

// A client that went away is not answered, and the next proposal gets the decision.
func TestWithdrawnProposalIsNotAnswered(t *testing.T) {
	s, d, fa, fb := linked(t)
	gone, next := proposed(t, s, d, fa, "gone"), proposed(t, s, d, fb, "next")
	s.Withdraw(gone)
	s.Decided(s.Proposals().Accept())
	if len(gone) != 0 || len(next) != 1 {
		t.Errorf("answers: %d to the one that left, %d to the next", len(gone), len(next))
	}
}

// saveDocument is answered once it is known how the save went.
func TestSaveDocumentAnswersHowItWent(t *testing.T) {
	s, d, fa, _ := linked(t)
	if _, ok := d.Open(fa); !ok {
		t.Fatal("not opened")
	}
	d.CurText().Buf.Insert("x")
	outs, _ := call(t, s, d, "saveDocument", map[string]string{"filePath": "a.txt"})
	if len(outs) != 1 {
		t.Fatalf("outcomes %v", outs)
	}
	save, ok := outs[0].(agentlink.Save)
	if !ok || save.Tab != d.CurText() {
		t.Fatalf("outcome %#v", outs[0])
	}
	if rs := told(save.Then(nil)); len(rs) != 1 || rs[0].Err != nil {
		t.Errorf("saved: %+v", rs)
	}
	if rs := told(save.Then(errors.New("disk full"))); len(rs) != 1 || rs[0].Err == nil || !strings.Contains(rs[0].Err.Error(), "disk full") {
		t.Errorf("not saved: %+v", rs)
	}
}

func stop(path, line string) ctl.TourStop { return ctl.TourStop{Path: path, Line: line, Text: "look"} }

func tour(s *agentlink.State, d *desk.State, stops ...ctl.TourStop) agentlink.Answer {
	r, _ := s.BeginTour(d, screen(), ctl.Request{Cmd: "tour", Op: "", Path: "", Line: "", Text: "", Stops: stops})
	return r
}

// Every stop is checked before anything changes: a stop that cannot be shown is an error that
// names it, and the tour that was running goes on. An image, a video or a PDF is not a stop.
func TestTourWithABadStopLeavesTheOneRunning(t *testing.T) {
	s, d, fa, fb := linked(t)
	if r := tour(s, d, stop(fa, "3"), stop(fb, "5")); !r.OK {
		t.Fatalf("refused: %v", r.Error)
	}
	running, say := s.Agent().Tour(), dict.Current()
	in := func(name string) string { return filepath.Join(filepath.Dir(fa), name) }
	for _, name := range []string{"pic.png", "clip.mp4", "doc.pdf"} {
		if err := os.WriteFile(in(name), []byte("1\n2\n3\n"), 0o644); err != nil { // lines enough to count
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		stops []ctl.TourStop
		want  string
	}{
		{stops: nil, want: say.ControlTourEmpty()},
		{stops: []ctl.TourStop{stop(fb, "1"), stop(fb, "99")}, want: say.ControlTourStop(2) + say.ControlPointOutside(99, "b.txt", 21)},
		{stops: []ctl.TourStop{stop(fb, "x")}, want: say.ControlTourStop(1) + say.ControlPointBadLine("x")},
		{stops: []ctl.TourStop{stop(fb, "1"), stop("a.txt", "1")}, want: say.ControlTourStop(2) + say.ControlCantOpen() + "a.txt"},
		{stops: []ctl.TourStop{stop(in("nosuch"), "1")}, want: say.ControlTourStop(1) + say.ControlPointNoFile("nosuch")},
		{stops: []ctl.TourStop{stop(fb, "1"), stop(in("pic.png"), "2")}, want: say.ControlTourStop(2) + say.ControlCantOpen() + "pic.png"},
		{stops: []ctl.TourStop{stop(fb, "1"), stop(in("clip.mp4"), "2")}, want: say.ControlTourStop(2) + say.ControlCantOpen() + "clip.mp4"},
		{stops: []ctl.TourStop{stop(fb, "1"), stop(in("doc.pdf"), "2")}, want: say.ControlTourStop(2) + say.ControlCantOpen() + "doc.pdf"},
	} {
		if r := tour(s, d, c.stops...).Wire(); r.OK || r.Error != c.want {
			t.Errorf("%v: %+v, want %q", c.stops, r, c.want)
		}
	}
	if s.Agent().Tour() != running || d.CurText().Path() != fa || len(d.All()) != 1 {
		t.Errorf("tour %v on %s with %d tabs", s.Agent().Tour(), d.CurText().Path(), len(d.All()))
	}
	if r := tour(s, d, stop(fb, "2")); !r.OK || len(s.Agent().Tour().Stops) != 1 || d.CurText().Path() != fb {
		t.Errorf("a new tour does not replace the one running: %+v", s.Agent().Tour())
	}
}

// A stop whose file went away since the tour began is told, and the tour stays where it is.
func TestTourStaysWhenTheNextStopIsGone(t *testing.T) {
	s, d, fa, fb := linked(t)
	tour(s, d, stop(fa, "3"), stop(fb, "5"))
	if err := os.Remove(fb); err != nil {
		t.Fatal(err)
	}
	outs := s.TourDid(d, screen(), s.Agent().StepTour(1))
	if len(outs) != 1 || s.Agent().Tour().At != 0 || d.CurText().Path() != fa {
		t.Fatalf("outcomes %v, at %d on %s", outs, s.Agent().Tour().At, d.CurText().Path())
	}
	if n, ok := outs[0].(agentlink.Notice); !ok || !n.Bad || !dicttest.In(n.Msg.String(), dict.Dict.ControlPointNoFile) {
		t.Errorf("told %#v", outs[0])
	}
}

func TestCommandsOfAnAgent(t *testing.T) {
	for _, c := range []struct {
		line    string
		unsaved bool
		command string
		may     bool
	}{
		{line: " :w ", unsaved: false, command: "w", may: true},
		{line: ":theme nord", unsaved: false, command: "theme nord", may: true},
		{line: ":pr #12", unsaved: false, command: "pr #12", may: true},
		{line: ":reload", unsaved: false, command: "reload", may: true},
		{line: ":reload", unsaved: true, command: "reload", may: false},
		{line: ":bc", unsaved: true, command: "bc", may: false},
		{line: ":w", unsaved: true, command: "w", may: true},
		{line: ":q", unsaved: false, command: "q", may: false},
		{line: ":bc!", unsaved: false, command: "bc!", may: false},
		{line: ":theme", unsaved: false, command: "theme", may: false},
		{line: ":pr next", unsaved: false, command: "pr next", may: false},
		{line: ":buffer-close-others", unsaved: true, command: "buffer-close-others", may: true},
		{line: ":write-quit-all", unsaved: false, command: "write-quit-all", may: false},
		{line: ":nosuch", unsaved: false, command: "nosuch", may: true},
		{line: ":symbol x", unsaved: false, command: "symbol x", may: false},
		{line: " : ", unsaved: false, command: "", may: false},
	} {
		command, why := agentlink.Command(c.line, c.unsaved)
		if command != excmd.Parse(c.command) || why.IsZero() != c.may {
			t.Errorf("%q (unsaved %v) = %+v, refused with %q", c.line, c.unsaved, command, why)
		}
	}
}
