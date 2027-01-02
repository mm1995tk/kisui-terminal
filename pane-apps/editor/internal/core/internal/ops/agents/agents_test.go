package agents_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/agents"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// linked is the coding agents of a folder.
type linked struct {
	opstest.Folder
	agents.Agents
	link    *agentlink.State
	snippet *snippet.State
	palette *ops.Palette
}

func open(t *testing.T, files map[string]string) linked {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir()) // the marks are kept there
	f := opstest.Open(t, files)
	link := agentlink.New(f.Root, false, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	snip, pal := new(snippet.State), ops.NewPalette()
	return linked{Folder: f, link: &link, snippet: snip, palette: pal, Agents: agents.NewAgents(
		&link, f.Desk, f.Files, f.Disk, f.Tree, f.Stage, f.Lang, snip, pal, f.Status, f.Root,
	)}
}

// ask is the request cmd of the control socket for the file name.
func (x linked) ask(cmd, op, name, line, text string) (agentlink.Answer, []event.Effect) {
	return x.Asked(ctl.Request{Cmd: cmd, Op: op, Path: x.At(name), Line: line, Text: text, Stops: nil})
}

const lines = "1\n2\n3\n4\n"

func TestOpenGivesTheKeysToTheEditor(t *testing.T) {
	x := open(t, map[string]string{"a.txt": lines})
	x.Regions.SetFocus(regions.FocusTerminal)
	if a, _ := x.ask("open", "", "a.txt", "", ""); !a.Wire().OK || x.Regions.Focus() != regions.FocusEditor {
		t.Errorf("answered %+v, the keys are in %v", a.Wire(), x.Regions.Focus())
	}
	x.Shows(t, "a.txt", 0)
	if a, _ := x.Asked(ctl.Request{Cmd: "open", Op: "", Path: "a.txt", Line: "", Text: "", Stops: nil}); a.Wire().OK {
		t.Error("a path that is not absolute is opened")
	}
	if a, _ := x.ask("nope", "", "a.txt", "", ""); a.Wire().OK {
		t.Error("an unknown request is answered")
	}
}

// Pointing shows the lines and leaves the keys where the person talks to the agent. What hung
// from the cursor's old place ends, and the light goes out after a while.
func TestPointingLeavesTheKeys(t *testing.T) {
	x := open(t, map[string]string{"a.txt": lines, "b.txt": "b\n"})
	x.snippet.Start(x.Show(t, "b.txt").Buf, buffer.Pos{Row: 0, Col: 0}, "f(${1:x})")
	x.Regions.SetFocus(regions.FocusTerminal)
	answer, effs := x.ask("point", "", "a.txt", "3", "look")
	if !answer.Wire().OK || x.Regions.Focus() != regions.FocusTerminal || x.snippet.Open() {
		t.Errorf("answered %+v, the keys are in %v, a snippet is open %v", answer.Wire(), x.Regions.Focus(), x.snippet.Open())
	}
	x.Shows(t, "a.txt", 2)
	fade := opstest.Only[event.StartTimer](t, effs).Fire.(event.AgentReply)
	if _, _, lit := x.link.Lit(x.Desk.CurText()); !lit {
		t.Error("the lines are not lit")
	}
	x.Did(x.link.Take(fade.Reply))
	if _, _, lit := x.link.Lit(x.Desk.CurText()); lit {
		t.Error("the lines stay lit")
	}
}

func TestTourGoesFromStopToStop(t *testing.T) {
	x := open(t, map[string]string{"a.txt": lines, "b.txt": lines})
	stops := []ctl.TourStop{{Path: x.At("a.txt"), Line: "2", Text: "first"}, {Path: x.At("b.txt"), Line: "3", Text: ""}}
	if a, _ := x.Asked(ctl.Request{Cmd: "tour", Op: "", Path: "", Line: "", Text: "", Stops: stops}); !a.Wire().OK {
		t.Fatalf("answered %+v", a.Wire())
	}
	x.Shows(t, "a.txt", 1)
	x.Toured(x.link.Agent().StepTour(1))
	x.Shows(t, "b.txt", 2)
	x.Toured(x.link.Agent().StepTour(1))
	if x.link.Agent().Tour() != nil {
		t.Error("the tour goes on after its last stop")
	}
}

// The marks are listed with their paths from the folder; the one that is picked is shown, and
// takes the keys, as the person went there.
func TestPickingAMark(t *testing.T) {
	x := open(t, map[string]string{"a.txt": lines, "sub/b.txt": lines})
	x.ask("mark", "add", "a.txt", "2", "one")
	x.ask("mark", "add", "sub/b.txt", "4", "two")
	x.Did(x.link.PickMark(x.Desk))
	rows := x.palette.Rows()
	if len(rows) != 2 || rows[0].Label.String() != "a.txt:2 one" || rows[1].Label.String() != "sub/b.txt:4 two" {
		t.Fatalf("the rows are %+v", rows)
	}
	x.Regions.SetFocus(regions.FocusExplorer)
	x.palette.Picked(1)
	x.Shows(t, "sub/b.txt", 3)
	if got := x.Regions.Focus(); got != regions.FocusEditor {
		t.Errorf("the keys are in %v", got)
	}
	if x.MarkHint().IsZero() {
		t.Error("no keys are shown on a line with a mark")
	}
	x.Regions.SetFocus(regions.FocusExplorer)
	if !x.MarkHint().IsZero() {
		t.Error("the keys of the marks are shown while the file tree has the keys")
	}

	x.StepMark(x.Desk.Cur(), 1)
	x.Shows(t, "a.txt", 1)
	if got := x.Regions.Focus(); got != regions.FocusEditor {
		t.Errorf("after the next mark the keys are in %v", got)
	}
}

// An agent is told how the save that it asked for went.
func TestSavingForAnAgent(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n"})
	tab := x.Show(t, "a.txt")
	tab.Buf.Insert("x")
	save := func(tab *desk.Tab) (told error) {
		told = errors.New("not told")
		x.Did([]agentlink.Outcome{agentlink.Save{Tab: tab, Then: func(err error) []agentlink.Outcome {
			told = err
			return []agentlink.Outcome{agentlink.Notice{Msg: msg.S("went on"), Bad: false}}
		}}})
		return told
	}
	if err := save(tab); err != nil {
		t.Errorf("told %v", err)
	}
	x.Holds(t, "a.txt", "xone\n")
	x.Says(t, "went on", false)
	tab.Buf.Insert("y")
	tab.Buf.SetPath(x.At("a.txt/under-a-file.txt"))
	if err := save(tab); err == nil {
		t.Error("a file that cannot be written: told of no error")
	}
}

// With no agent connected, the place is offered as text for the terminal.
func TestSendingTheContext(t *testing.T) {
	x := open(t, map[string]string{"a.txt": lines})
	x.SendContext()
	x.Says(t, dict.Current().AgentContextSaveFirst(), true)
	x.Show(t, "a.txt")
	x.SendContext()
	if c := x.link.Agent().Context(); c == nil || len(c.Lines()) == 0 {
		t.Errorf("the context is %+v", c)
	}
	x.Did([]agentlink.Outcome{agentlink.Paste{Text: "@a.txt"}})
	if want := []string{"paste @a.txt"}; !slices.Equal(x.UI.Told, want) || x.Regions.Focus() != regions.FocusTerminal {
		t.Errorf("the UI is told %q, want %q; the keys are in %v", x.UI.Told, want, x.Regions.Focus())
	}
}
