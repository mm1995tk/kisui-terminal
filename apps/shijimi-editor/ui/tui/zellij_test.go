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

// fakeZellij plays the zellij session: it records the actions and keeps the
// fullscreen flag and the list of panes.
type fakeZellij struct {
	calls      []string
	fullscreen bool
	dead       bool // the new pane has ended
	gone       bool // the new pane has been closed
	fail       string
}

func (f *fakeZellij) call(args ...string) ([]byte, error) {
	line := strings.Join(args, " ")
	f.calls = append(f.calls, line)
	if f.fail != "" && strings.Contains(line, f.fail) {
		return nil, fmt.Errorf("boom")
	}
	switch args[0] {
	case "list-panes":
		out := fmt.Sprintf(`[{"id":0,"is_plugin":true,"is_fullscreen":false,"exited":false},{"id":1,"is_plugin":false,"is_fullscreen":%v,"exited":false}`, f.fullscreen)
		if !f.gone {
			out += fmt.Sprintf(`,{"id":2,"is_plugin":false,"is_fullscreen":false,"exited":%v},{"id":2,"is_plugin":true,"is_fullscreen":false,"exited":true}`, f.dead)
		}
		return []byte(out + "]"), nil
	case "new-pane":
		f.gone, f.dead = false, false
		return []byte("terminal_2\n"), nil
	case "toggle-fullscreen":
		f.fullscreen = !f.fullscreen
	case "close-pane":
		f.gone = true
	case "dump-screen":
		return []byte("old\nmake: *** error\n\n\n"), nil
	}
	return nil, nil
}

func (f *fakeZellij) has(s string) bool { return f.count(s) > 0 }

func (f *fakeZellij) count(s string) int {
	n := 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, s) {
			n++
		}
	}
	return n
}

func zellijApp(t *testing.T) (*App, *fakeZellij) {
	t.Helper()
	t.Setenv("ZELLIJ", "0")
	t.Setenv("SHELL", "/bin/zsh")
	a := newTestApp(t, "hello")
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = true
	fakeZellij2 := fakeZellij{
		calls:      nil,
		fullscreen: false,
		dead:       false,
		gone:       false,
		fail:       "",
	}
	f := &fakeZellij2
	a.mux.newBackend = func(kind string) muxBackend {
		if kind == "zellij" {
			zellijBackend2 := zellijBackend{editorPane: "terminal_1", call: f.call}
			return &zellijBackend2
		}
		return nil
	}
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "zellij"
	return a, f
}

func TestZellijToggle(t *testing.T) {
	a, f := zellijApp(t)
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
	if !f.has("new-pane --direction down --close-on-exit --near-current-pane --cwd "+a.core.Root+" -- env ") ||
		!f.has("focus-pane-id terminal_2") || a.mux.id != "terminal_2" || !a.mux.visible {
		t.Fatalf("not created: %v id=%q", f.calls, a.mux.id)
	}
	a.Update(ctrlBacktick)
	if !f.has("toggle-fullscreen --pane-id terminal_1") || !f.fullscreen || a.mux.visible {
		t.Fatalf("not hidden: %v", f.calls)
	}
	a.Update(ctrlBacktick)
	if f.fullscreen || a.mux.visible != true || f.count("focus-pane-id terminal_2") != 2 {
		t.Fatalf("not shown again: %v", f.calls)
	}
	if n := f.count("new-pane"); n != 1 {
		t.Fatalf("created %d times", n)
	}
	// An ended pane is replaced.
	f.dead = true
	a.Update(ctrlBacktick)
	if n := f.count("new-pane"); n != 2 {
		t.Fatalf("ended pane: created %d times, want 2", n)
	}
	// Quitting closes the pane.
	a.core.Quit()
	if !f.has("close-pane --pane-id terminal_2") {
		t.Fatalf("pane not closed: %v", f.calls)
	}
}

func TestZellijHideWhenAlreadyFullscreen(t *testing.T) {
	fakeZellij2 := fakeZellij{
		fullscreen: true,
		calls:      nil,
		dead:       false,
		gone:       false,
		fail:       "",
	}
	f := &fakeZellij2
	zellijBackend2 := zellijBackend{editorPane: "terminal_1", call: f.call}
	b := &zellijBackend2
	if err := b.hide(); err != nil || f.has("toggle-fullscreen") {
		t.Fatalf("a fullscreen pane must stay so: %v %v", err, f.calls)
	}
}

func TestZellijCommands(t *testing.T) {
	a, f := zellijApp(t)
	a.pushLayout() // the layout says the terminal is a pane
	a.core.ExecCommand("sh make test")
	if !f.has("write-chars --pane-id terminal_2 -- make test") || !f.has("write --pane-id terminal_2 13") {
		t.Fatalf("calls: %v", f.calls)
	}
	a.core.ExecCommand("sh hide")
	if !f.fullscreen {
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
	if !f.has("paste --pane-id terminal_2 -- ctx") || f.has("write") {
		t.Fatalf("context must be pasted without Enter: %v", f.calls)
	}
	f.fail = "toggle-fullscreen"
	a.core.Status.Msg = msg.Msg{Key: "", Args: nil}
	a.core.ExecCommand("sh hide")
	if !a.core.Status.Err || !strings.Contains(tr(a.core.Status.Msg), "boom") {
		t.Fatalf("error not shown: %q", a.core.Status.Msg)
	}
}

func TestZellijSplitEnv(t *testing.T) {
	t.Setenv("SHELL", "/bin/zsh")
	fakeZellij2 := fakeZellij{
		calls:      nil,
		fullscreen: false,
		dead:       false,
		gone:       false,
		fail:       "",
	}
	f := &fakeZellij2
	zellijBackend2 := zellijBackend{call: f.call, editorPane: ""}
	b := &zellijBackend2
	id, err := b.split("/r", []string{"SHIJIMI_SOCKET=/s", "A=b c"})
	if err != nil || id != "terminal_2" {
		t.Fatalf("%q %v", id, err)
	}
	want := "new-pane --direction down --close-on-exit --near-current-pane --cwd /r -- env SHIJIMI_SOCKET=/s A=b c /bin/zsh"
	if f.calls[0] != want {
		t.Fatalf("got  %q\nwant %q", f.calls[0], want)
	}
	if f.calls[1] != "focus-pane-id terminal_2" {
		t.Fatalf("focus: %v", f.calls)
	}
}

func TestZellijBadReply(t *testing.T) {
	zellijBackend2 := zellijBackend{call: func(args ...string) ([]byte, error) { return []byte("ok\n"), nil }, editorPane: ""}
	b := &zellijBackend2
	if _, err := b.split("/r", nil); err == nil {
		t.Fatal("a reply without a pane id must fail")
	}
	if b.alive("terminal_2") {
		t.Fatal("an unreadable list has no live pane")
	}
}

func TestZellijOffKeepsBuiltinTerminal(t *testing.T) {
	a, f := zellijApp(t)
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = false
	if a.muxOn() {
		t.Fatal("zellij must be off when the setting is off")
	}
	a.resolveMux()
	t.Setenv("ZELLIJ", "")
	tuicfg.Of(a.core.Cfg).Experimental.Multiplexer = true
	a.resolveMux()
	if a.muxOn() {
		t.Fatal("zellij must be off outside zellij")
	}
	t.Setenv("SHELL", "/bin/sh") // a shell that fails to start closes the panel at once
	a.core.ToggleTerm()
	if !a.areas.showTerm || len(f.calls) != 0 {
		t.Fatalf("built-in terminal expected: showTerm=%v calls=%v", a.areas.showTerm, f.calls)
	}
	a.term.closeAll()
}

func TestZellijAutoFollowsParents(t *testing.T) {
	a, _ := zellijApp(t)
	tuicfg.Of(a.core.Cfg).Terminal.Multiplexer = "auto"
	a.mux.parents = fakeChain("shj", "zsh", "zellij", "systemd")
	if !a.muxOn() || a.mux.b.name() != "zellij" {
		t.Fatalf("zellij parent not used: %v", a.mux.b)
	}
}

func TestZellijPaneName(t *testing.T) {
	for in, want := range map[string]string{"3": "terminal_3", "terminal_4": "terminal_4"} {
		if got := zellijPaneName(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
