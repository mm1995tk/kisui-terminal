package tui

import (
	"fmt"
	"os"
	"strings"
	"testing"

	tuicfg "github.com/mm1995tk/kisui-terminal/apps/editor/internal/config/tui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mux"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

type fakeHerdr struct {
	calls []string
	dead  bool // pane get fails
	fail  string
}

func (f *fakeHerdr) call(args ...string) ([]byte, error) {
	line := strings.Join(args, " ")
	f.calls = append(f.calls, line)
	if f.fail != "" && strings.Contains(line, f.fail) {
		return nil, fmt.Errorf("boom")
	}
	switch {
	case strings.HasPrefix(line, "pane get"):
		if f.dead {
			return nil, fmt.Errorf("no such pane")
		}
	case strings.HasPrefix(line, "pane split"):
		return []byte(`{"id":"1","result":{"pane":{"pane_id":"w1-p2"}}}`), nil
	case strings.HasPrefix(line, "pane read"):
		return []byte("make: *** error\n"), nil
	}
	return nil, nil
}

func (f *fakeHerdr) has(prefix string) bool {
	for _, c := range f.calls {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func herdrApp(t *testing.T) (*App, *fakeHerdr) {
	t.Helper()
	t.Setenv("HERDR_ENV", "1")
	a := newTestApp(t, "hello")
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = true
	fakeHerdr2 := fakeHerdr{calls: nil, dead: false, fail: ""}
	f := &fakeHerdr2
	a.mux.newBackend = func(kind string) mux.Backend {
		if kind == "herdr" {
			herdrBackend2 := mux.Herdr{Call: f.call}
			return &herdrBackend2
		}
		return nil
	}
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "herdr"
	a.mux.parents = fakeChain("shj", "zsh", "herdr", "systemd")
	return a, f
}

func TestHerdrToggle(t *testing.T) {
	a, f := herdrApp(t)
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
	if a.areas.showTerm || a.term.Running() {
		t.Fatal("the built-in terminal must stay closed")
	}
	if !f.has("pane split --current --direction down --ratio 0.3 --cwd "+a.core.Root+" --focus") || a.mux.id != "w1-p2" || !a.mux.visible {
		t.Fatalf("not created: %v id=%q", f.calls, a.mux.id)
	}
	a.Update(ctrlBacktick)
	if !f.has("pane zoom --current --on") || a.mux.visible {
		t.Fatalf("not hidden: %v", f.calls)
	}
	a.Update(ctrlBacktick)
	if !f.has("pane zoom --current --off") || !f.has("pane focus --current --direction down") || !a.mux.visible {
		t.Fatalf("not shown again: %v", f.calls)
	}
	n := 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, "pane split") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("split %d times", n)
	}
	// An ended pane is replaced.
	f.dead = true
	a.Update(ctrlBacktick)
	f.dead = false
	n = 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, "pane split") {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("ended pane: split %d times, want 2", n)
	}
	// Quitting closes the pane.
	a.core.Quit()
	if !f.has("pane close w1-p2") {
		t.Fatalf("pane not closed: %v", f.calls)
	}
}

func TestHerdrCommands(t *testing.T) {
	a, f := herdrApp(t)
	a.pushLayout() // the layout says the terminal is a pane
	a.core.ExecCommand("sh make test")
	if !f.has("pane run w1-p2 make test") {
		t.Fatalf("calls: %v", f.calls)
	}
	a.core.ExecCommand("sh hide")
	if !f.has("pane zoom --current --on") {
		t.Fatalf("calls: %v", f.calls)
	}
	ctxPreview := core.CtxPreview{Text: "ctx", Scroll: 0}
	a.core.Agent.Context = &ctxPreview
	a.core.HandleContextKey(core.Key{
		Code:        KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if !f.has("pane send-text w1-p2 ctx") || f.has("pane run w1-p2 ctx") {
		t.Fatalf("context must be pasted without Enter: %v", f.calls)
	}
	f.fail = "pane zoom"
	a.core.Status.Msg = core.Msg{Key: "", Args: nil}
	a.core.ExecCommand("sh hide")
	if !a.core.Status.Err || !strings.Contains(tr(a.core.Status.Msg), "boom") {
		t.Fatalf("error not shown: %q", a.core.Status.Msg)
	}
}

func TestHerdrOffKeepsBuiltinTerminal(t *testing.T) {
	a, f := herdrApp(t)
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = false
	if a.muxOn() {
		t.Fatal("herdr must be off when the setting is off")
	}
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = true
	t.Setenv("HERDR_ENV", "")
	if a.muxOn() {
		t.Fatal("herdr must be off outside herdr")
	}
	a.core.ToggleTerm()
	if !a.areas.showTerm || len(f.calls) != 0 {
		t.Fatalf("built-in terminal expected: showTerm=%v calls=%v", a.areas.showTerm, f.calls)
	}
	a.term.Close()
}

func TestMuxNoneKeepsBuiltinTerminal(t *testing.T) {
	a, f := herdrApp(t)
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "none"
	if a.muxOn() {
		t.Fatal("none must use the built-in terminal even inside herdr")
	}
	a.core.ToggleTerm()
	if !a.areas.showTerm || len(f.calls) != 0 {
		t.Fatalf("built-in terminal expected: showTerm=%v calls=%v", a.areas.showTerm, f.calls)
	}
	a.term.Close()
}

func TestMuxAutoFollowsParents(t *testing.T) {
	a, _ := herdrApp(t)
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "auto"
	a.mux.parents = fakeChain("shj", "zsh", "herdr", "systemd")
	if !a.muxOn() || a.mux.b.Name() != "herdr" {
		t.Fatalf("herdr parent not used: %v", a.mux.b)
	}
}

func TestMuxAutoInnerWins(t *testing.T) {
	// herdr -> tmux -> zsh -> shj: tmux is inner (here it is not usable: TMUX is unset), so herdr must not be used.
	t.Setenv("TMUX", "")
	a, f := herdrApp(t)
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "auto"
	a.mux.parents = fakeChain("shj", "zsh", "tmux: server", "herdr", "systemd")
	if a.muxOn() || len(f.calls) != 0 {
		t.Fatal("the inner tmux must win over herdr")
	}
}

func TestMuxAutoNoMultiplexer(t *testing.T) {
	a, _ := herdrApp(t)
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "auto"
	a.mux.parents = fakeChain("shj", "zsh", "alacritty", "init")
	if a.muxOn() {
		t.Fatal("no multiplexer among the parents")
	}
}

func TestMuxUnsupportedFallsBack(t *testing.T) {
	a, _ := herdrApp(t)
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "tmux"
	if a.muxOn() || !strings.Contains(tr(a.core.Status.Msg), "tmux") {
		t.Fatalf("expected the built-in terminal and a message: %q", a.core.Status.Msg)
	}
}

// A multiplexer named in the configuration is used only when the editor runs in
// it: the one that kisui-terminal was started from left its environment
// variables, but not a pane.
func TestMuxNamedOutsideKisui(t *testing.T) {
	a, f := herdrApp(t)
	a.mux.parents = fakeChain("shj", "zsh", "kisui", "herdr", "systemd")
	if a.muxOn() || len(f.calls) != 0 || !strings.Contains(tr(a.core.Status.Msg), "herdr") {
		t.Fatalf("expected the built-in terminal and a message: %q", a.core.Status.Msg)
	}
	a.mux.resolved = false
	a.mux.parents = fakeChain("shj", "zsh", "tmux: server", "herdr", "kisui", "systemd")
	if !a.muxOn() || a.mux.b.Name() != "herdr" {
		t.Fatal("herdr inside kisui-terminal must be used, also around another one")
	}
}

func fakeChain(comms ...string) func(int) (int, string, bool) {
	pids := []int{os.Getpid()}
	for i := range comms[1:] {
		pids = append(pids, 2000+i)
	}
	pids = append(pids, 0)
	return func(pid int) (int, string, bool) {
		for i, p := range pids[:len(comms)] {
			if p == pid {
				return pids[i+1], comms[i], true
			}
		}
		return 0, "", false
	}
}

func TestMuxHerdrWithoutEnv(t *testing.T) {
	a, _ := herdrApp(t)
	t.Setenv("HERDR_ENV", "")
	if a.muxOn() || strings.Contains(tr(a.core.Status.Msg), "not supported") || !strings.Contains(tr(a.core.Status.Msg), "herdr") {
		t.Fatalf("expected the unavailable message: %q", a.core.Status.Msg)
	}
}

func TestMuxConfigReload(t *testing.T) {
	a, f := herdrApp(t)
	if !a.muxOn() {
		t.Fatal("herdr expected")
	}
	a.mux.id, a.mux.visible = "w1-p2", true
	// :config-reload puts a new configuration in place
	config2 := core.Config{
		Editor: core.ConfigEditor{
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			MermaidCommand: "",
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      core.ConfigKeys{Normal: nil, Insert: nil, Select: nil},
		Search:    core.ConfigSearch{Exclude: nil, Include: nil},
		PR:        core.ConfigPR{Hosts: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	cfg := &config2
	settings := tuicfg.Settings{Terminal: tuicfg.Terminal{Multiplexer: "none"}, Experimental: tuicfg.Of(a.core.Cfg).Experimental}
	cfg.SetValue(tuicfg.Name, &settings)
	a.core.Cfg = cfg
	if a.muxOn() {
		t.Fatal("none must take effect after a reload")
	}
	if !f.has("pane close w1-p2") || a.mux.id != "" {
		t.Fatalf("old pane not closed: %v", f.calls)
	}
}
