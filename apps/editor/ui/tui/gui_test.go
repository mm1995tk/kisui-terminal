package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	tuicfg "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/config"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/mux"
)

type fakeGUI struct {
	ops  []string
	dead bool
}

func (f *fakeGUI) do(r core.PaneRequest) (core.PaneReply, error) {
	f.ops = append(f.ops, r.Op+" "+r.ID)
	switch r.Op {
	case "split":
		return core.PaneReply{
			OK:    true,
			ID:    "t9",
			Error: "",
			Alive: false,
			Lines: nil,
		}, nil
	case "alive":
		return core.PaneReply{
			OK:    true,
			Alive: !f.dead,
			Error: "",
			ID:    "",
			Lines: nil,
		}, nil
	case "tail":
		return core.PaneReply{
			OK:    true,
			Lines: []string{"make: *** error"},
			Error: "",
			ID:    "",
			Alive: false,
		}, nil
	}
	return core.PaneReply{
		OK:    true,
		Error: "",
		ID:    "",
		Alive: false,
		Lines: nil,
	}, nil
}

func (f *fakeGUI) count(op string) int {
	n := 0
	for _, o := range f.ops {
		if strings.HasPrefix(o, op+" ") {
			n++
		}
	}
	return n
}

func guiApp(t *testing.T, setting string) (*App, *fakeGUI) {
	t.Helper()
	a := newTestApp(t, "hello")
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = true
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = setting
	fakeGUI2 := fakeGUI{ops: nil, dead: false}
	f := &fakeGUI2
	a.SetGUIPane(f.do)
	return a, f
}

// The terminal commands use the GUI's panes in the primary shj, with "auto" even under another multiplexer.
func TestGUIPaneToggle(t *testing.T) {
	a, f := guiApp(t, "auto")
	a.mux.parents = fakeChain("shj", "zsh", "tmux: server", "systemd")
	ctrlBacktick := core.Key{
		Code:        '`',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	a.core.Focus = core.FocusEditor
	a.Update(ctrlBacktick)
	if a.areas.showTerm || a.term.Running() || a.mux.b == nil || a.mux.b.Name() != "gui" {
		t.Fatalf("the mux.GUI pane expected: %v", f.ops)
	}
	if f.count("split") != 1 || a.mux.id != "t9" || !a.mux.visible {
		t.Fatalf("not created: %v", f.ops)
	}
	a.Update(ctrlBacktick)
	if f.count("hide") != 1 || a.mux.visible {
		t.Fatalf("not hidden: %v", f.ops)
	}
	a.Update(ctrlBacktick)
	if f.count("show") != 1 || !a.mux.visible || f.count("split") != 1 {
		t.Fatalf("not shown again: %v", f.ops)
	}
	f.dead = true
	a.Update(ctrlBacktick)
	if f.count("split") != 2 {
		t.Fatalf("an ended pane is replaced: %v", f.ops)
	}
	a.core.Quit()
	if f.count("close") != 0 { // the pane is dead, so there is nothing to close
		t.Fatalf("closed an ended pane: %v", f.ops)
	}
	f.dead = false
	a.mux.id = "t9"
	a.muxClose()
	if f.count("close") != 1 {
		t.Fatalf("the pane stays after quitting: %v", f.ops)
	}
}

// New lays the app out (and so looks for a multiplexer) before cli.Main has
// announced the primary; SetGUIPane after that still gives the GUI's panes.
func TestGUIPaneAfterLayout(t *testing.T) {
	a := newTestApp(t, "hello")
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = true
	a.mux.parents = fakeChain("shj", "zsh", "kisui", "init")
	if a.muxOn() {
		t.Fatal("no multiplexer before the primary is announced")
	}
	fakeGUI2 := fakeGUI{ops: nil, dead: false}
	f := &fakeGUI2
	a.SetGUIPane(f.do)
	if !a.muxOn() || a.mux.b.Name() != "gui" {
		t.Fatal("the primary keeps the built-in terminal")
	}
}

// What the first look said about a named multiplexer (the built-in terminal)
// does not stay on the status line once the primary uses the GUI.
func TestGUIPaneAfterLayoutClearsReason(t *testing.T) {
	t.Setenv("HERDR_ENV", "")
	for _, s := range []string{"herdr", "screen"} {
		a := newTestApp(t, "hello")
		tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = true
		tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = s
		if a.muxOn() || (a.core.Status.Msg.Key != "mux.unavailable" && a.core.Status.Msg.Key != "mux.unsupported") {
			t.Fatalf("%s: expected a reason before the primary is announced: %v", s, a.core.Status.Msg)
		}
		fakeGUI2 := fakeGUI{ops: nil, dead: false}
		a.SetGUIPane(fakeGUI2.do)
		if !a.muxOn() || a.mux.b.Name() != "gui" || a.core.Status.Msg.Key != "" {
			t.Fatalf("%s: the mux.GUI with no stale reason expected: %v", s, a.core.Status.Msg)
		}
	}
}

// Without the GUI (not the primary shj), the built-in terminal stays, also when "gui" is asked for.
func TestGUIPaneNeedsPrimary(t *testing.T) {
	for _, s := range []string{"auto", "gui"} {
		a := newTestApp(t, "hello")
		tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = true
		tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = s
		a.mux.parents = fakeChain("shj", "zsh", "alacritty", "init")
		if a.muxOn() {
			t.Errorf("%s: no mux.GUI backend without SetGUIPane", s)
		}
	}
}

// "none" wins over the GUI and says why on the status line; a named multiplexer does not.
func TestGUIPaneSettings(t *testing.T) {
	a, _ := guiApp(t, "none")
	if a.muxOn() {
		t.Fatal("none uses the built-in terminal")
	}
	if a.core.Status.Msg.Key != "mux.guioff.none" {
		t.Fatalf("no reason on the status line: %v", a.core.Status.Msg)
	}
	for _, s := range []string{"tmux", "herdr", "zellij", "cmux"} {
		a, _ = guiApp(t, s)
		t.Setenv("TMUX", "")
		if !a.muxOn() || a.mux.b.Name() != "gui" {
			t.Fatalf("%s: the primary uses the GUI", s)
		}
	}
}

// With [experimental] multiplexer off, the primary says so once.
func TestGUIPaneExperimentalOff(t *testing.T) {
	a, _ := guiApp(t, "auto")
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = false
	if a.muxOn() || a.core.Status.Msg.Key != "mux.guioff.experimental" {
		t.Fatalf("expected a reason: %v", a.core.Status.Msg)
	}
	a.core.Status.Msg = core.Msg{Key: "", Args: nil}
	if a.muxOn() || a.core.Status.Msg.Key != "" {
		t.Fatal("told again")
	}
}

func TestGUIPaneErrors(t *testing.T) {
	guiBackend2 := mux.GUI{Do: func(core.PaneRequest) (core.PaneReply, error) {
		return core.PaneReply{
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, fmt.Errorf("boom")
	}}
	g := &guiBackend2
	if _, err := g.Split("/", nil); err == nil {
		t.Fatal("split error")
	}
	if g.Alive("t1") {
		t.Fatal("errors mean not alive")
	}
}

// A video, an image and a PDF are not opened as text or a tab: the primary shj asks the GUI for a pane, and a failure is on the status line.
func TestGUIOpenMedia(t *testing.T) {
	a := newTestApp(t, "hello")
	dir := t.TempDir()
	mp4 := dir + "/a.mp4"
	if err := os.WriteFile(mp4, []byte("not really a video"), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, _ := a.OpenMedia("video", mp4); ok {
		t.Fatal("a shj without the mux.GUI has no video view")
	}
	var got []core.PaneRequest
	var fail error
	a.SetGUIPane(func(r core.PaneRequest) (core.PaneReply, error) {
		got = append(got, r)
		return core.PaneReply{
			OK:    fail == nil,
			ID:    "x1",
			Error: "",
			Alive: false,
			Lines: nil,
		}, fail
	})
	n := len(a.core.Tabs.All())
	if !a.core.OpenFile(mp4) || len(a.core.Tabs.All()) != n {
		t.Fatalf("a video opens in the mux.GUI, not as a tab: %d tabs", len(a.core.Tabs.All()))
	}
	if len(got) != 1 || got[0].Op != "open" || got[0].Kind != "video" || got[0].Path != mp4 {
		t.Fatalf("request: %+v", got)
	}
	fail = errors.New("too many panes")
	if a.core.OpenFile(mp4) || !a.core.Status.Err {
		t.Fatalf("a refusal is an error on the status line: %q", a.core.Status.Msg)
	}
	fail = nil
	got = nil
	for kind, name := range map[string]string{"image": "/a.png", "pdf": "/a.pdf"} {
		p := dir + name
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if !a.core.OpenFile(p) || len(a.core.Tabs.All()) != n {
			t.Fatalf("a %s opens in the mux.GUI, not as a tab: %d tabs", kind, len(a.core.Tabs.All()))
		}
		if last := got[len(got)-1]; last.Op != "open" || last.Kind != kind || last.Path != p {
			t.Fatalf("request: %+v", got)
		}
	}
}

// Opening a URL (the pull request's, for one) in the primary shj asks the GUI, even over SSH; the other shj uses the opener.
func TestGUIOpenURL(t *testing.T) {
	a := newTestApp(t, "hello")
	oldSSH := isRemoteSession
	isRemoteSession = func() bool { return true }
	defer func() { isRemoteSession = oldSSH }()
	var got []core.PaneRequest
	var fail error
	a.SetGUIPane(func(r core.PaneRequest) (core.PaneReply, error) {
		got = append(got, r)
		return core.PaneReply{
			OK:    fail == nil,
			ID:    "x1",
			Error: "",
			Alive: false,
			Lines: nil,
		}, fail
	})
	old := openExternal
	openExternal = func(string) error { t.Fatal("the opener must not run in the GUI"); return nil }
	defer func() { openExternal = old }()

	a.OpenURL(core.URLToOpen{URL: "http://localhost:3000/x", CopyIfNot: false})
	runLater(a)
	if len(got) != 1 || got[0].Op != "open" || got[0].Kind != "browser" || got[0].URL != "http://localhost:3000/x" || a.core.Status.Err {
		t.Fatalf("request: %+v err %v %q", got, a.core.Status.Err, a.core.Status.Msg)
	}
	fail = errors.New("too many panes")
	a.OpenURL(core.URLToOpen{URL: "https://example.com", CopyIfNot: false})
	runLater(a)
	if !a.core.Status.Err {
		t.Fatalf("a refusal is an error on the status line: %q", a.core.Status.Msg)
	}
}
