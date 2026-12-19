package tui

import (
	"fmt"
	"strings"
	"testing"

	tuicfg "github.com/mm1995tk/shijimi-editor/ui/tui/config"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// fakeCmux plays the cmux app: it records the calls and keeps the surfaces.
type fakeCmux struct {
	calls []string
	gone  bool // the new surface has been closed
	fail  string
}

func (f *fakeCmux) call(args ...string) ([]byte, error) {
	line := strings.Join(args, " ")
	f.calls = append(f.calls, line)
	if f.fail != "" && strings.Contains(line, f.fail) {
		return nil, fmt.Errorf("boom")
	}
	switch {
	case strings.Contains(line, " new-split "):
		f.gone = false
		return []byte(`{"surface_id":"S2","workspace_id":"W1"}`), nil
	case strings.Contains(line, " list-panels"):
		out := `{"panels":[{"id":"S1","focused":false}`
		if !f.gone {
			out += `,{"id":"S2","focused":true}`
		}
		return []byte(out + "]}"), nil
	case args[0] == "close-surface":
		f.gone = true
	case args[0] == "read-screen":
		return []byte("old\nmake: *** error\n\n"), nil
	}
	return nil, nil
}

func (f *fakeCmux) has(s string) bool { return f.count(s) > 0 }

func (f *fakeCmux) count(s string) int {
	n := 0
	for _, c := range f.calls {
		if strings.Contains(c, s) {
			n++
		}
	}
	return n
}

func cmuxApp(t *testing.T) (*App, *fakeCmux) {
	t.Helper()
	t.Setenv("SHELL", "/bin/zsh")
	a := newTestApp(t, "hello")
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = true
	fakeCmux2 := fakeCmux{calls: nil, gone: false, fail: ""}
	f := &fakeCmux2
	a.mux.newBackend = func(kind string) muxBackend {
		if kind == "cmux" {
			cmuxBackend2 := cmuxBackend{editorPane: "S1", workspace: "W1", call: f.call}
			return &cmuxBackend2
		}
		return nil
	}
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "cmux"
	return a, f
}

// cmuxEnv makes cmux usable: inside cmux on macOS.
func cmuxEnv(t *testing.T) {
	t.Helper()
	old := cmuxGOOS
	cmuxGOOS = "darwin"
	t.Cleanup(func() { cmuxGOOS = old })
	t.Setenv(envCmuxWorkspace, "W1")
	t.Setenv(envCmuxSurface, "S1")
}

func TestCmuxToggle(t *testing.T) {
	cmuxEnv(t)
	a, f := cmuxApp(t)
	ctrlBacktick := input.Key{
		Code:        '`',
		Mod:         input.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	a.core.Focus = core.FocusEditor
	a.Update(ctrlBacktick)
	if a.areas.showTerm || a.term.cur() != nil {
		t.Fatal("the built-in terminal must stay closed")
	}
	if !f.has("--json --id-format uuids new-split down --focus true --surface S1 --command cd '"+a.core.Root+"' && exec env ") ||
		a.mux.id != "S2" || !a.mux.visible {
		t.Fatalf("not created: %v id=%q", f.calls, a.mux.id)
	}
	a.Update(ctrlBacktick)
	if !f.has("focus-panel --panel S1") || a.mux.visible {
		t.Fatalf("not hidden: %v", f.calls)
	}
	a.Update(ctrlBacktick)
	if !f.has("focus-panel --panel S2") || !a.mux.visible {
		t.Fatalf("not shown again: %v", f.calls)
	}
	if n := f.count(" new-split "); n != 1 {
		t.Fatalf("created %d times", n)
	}
	// A closed pane is replaced.
	f.gone = true
	a.Update(ctrlBacktick)
	if n := f.count(" new-split "); n != 2 {
		t.Fatalf("closed pane: created %d times, want 2", n)
	}
	a.core.Quit()
	if !f.has("close-surface --surface S2 --force --workspace W1") {
		t.Fatalf("pane not closed: %v", f.calls)
	}
}

func TestCmuxCommands(t *testing.T) {
	cmuxEnv(t)
	a, f := cmuxApp(t)
	a.core.ExecCommand("sh make test")
	if !f.has("paste --surface S2 -- make test") || !f.has("send-key --surface S2 enter") {
		t.Fatalf("calls: %v", f.calls)
	}
	f.calls = nil
	ctxPreview := core.CtxPreview{Text: "ctx", Scroll: 0}
	a.core.Ctx = &ctxPreview
	a.core.HandleContextKey(input.Key{
		Code:        KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if !f.has("paste --surface S2 --force -- ctx") || f.has("send-key") {
		t.Fatalf("context must be pasted without Enter: %v", f.calls)
	}
	f.fail = "focus-panel"
	a.core.Status.Msg = msg.Msg{Key: "", Args: nil}
	a.core.ExecCommand("sh hide")
	if !a.core.Status.Err || !strings.Contains(tr(a.core.Status.Msg), "boom") {
		t.Fatalf("error not shown: %q", a.core.Status.Msg)
	}
}

func TestCmuxSplitCommand(t *testing.T) {
	got := cmuxCommand("/r s", []string{"SHIJIMI_SOCKET=/s", "A=b'c"}, "/bin/zsh")
	want := `cd '/r s' && exec env 'SHIJIMI_SOCKET=/s' 'A=b'\''c' '/bin/zsh'`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestCmuxSplitFallsBackToRef(t *testing.T) {
	cmuxBackend2 := cmuxBackend{call: func(args ...string) ([]byte, error) { return []byte(`{"surface_ref":"surface:7"}`), nil }, editorPane: "", workspace: ""}
	b := &cmuxBackend2
	if id, err := b.split("/r", nil); err != nil || id != "surface:7" {
		t.Fatalf("%q %v", id, err)
	}
}

func TestCmuxBadReply(t *testing.T) {
	cmuxBackend2 := cmuxBackend{call: func(args ...string) ([]byte, error) { return []byte("OK\n"), nil }, editorPane: "", workspace: ""}
	b := &cmuxBackend2
	if _, err := b.split("/r", nil); err == nil {
		t.Fatal("a reply without a surface id must fail")
	}
	if b.alive("S2") {
		t.Fatal("an unreadable list has no live pane")
	}
	cmuxBackend3 := cmuxBackend{editorPane: "", workspace: "", call: nil}
	if err := cmuxBackend3.hide(); err == nil {
		t.Fatal("hide needs the editor's surface")
	}
}

func TestCmuxOnlyOnMacInCmux(t *testing.T) {
	a, f := cmuxApp(t)
	t.Setenv(envCmuxWorkspace, "W1")
	t.Setenv(envCmuxSurface, "S1")
	old := cmuxGOOS
	defer func() { cmuxGOOS = old }()
	cmuxGOOS = "linux"
	a.resolveMux()
	if a.muxOn() {
		t.Fatal("cmux must not be used on Linux")
	}
	cmuxGOOS = "darwin"
	t.Setenv(envCmuxSurface, "")
	a.resolveMux()
	if a.muxOn() {
		t.Fatal("cmux must not be used outside cmux")
	}
	t.Setenv(envCmuxSurface, "S1")
	a.resolveMux()
	if !a.muxOn() {
		t.Fatal("cmux must be used on macOS inside cmux")
	}
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = false
	if a.muxOn() {
		t.Fatal("cmux must be off when the setting is off")
	}
	if len(f.calls) != 0 {
		t.Fatalf("unexpected calls: %v", f.calls)
	}
}

func TestCmuxAutoFollowsParents(t *testing.T) {
	cmuxEnv(t)
	a, _ := cmuxApp(t)
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "auto"
	a.mux.parents = fakeChain("shj", "zsh", "cmux", "launchd")
	if !a.muxOn() || a.mux.b.name() != "cmux" {
		t.Fatalf("cmux parent not used: %v", a.mux.b)
	}
}
