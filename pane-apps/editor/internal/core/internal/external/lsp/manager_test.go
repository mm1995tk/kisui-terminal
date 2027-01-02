package lsp_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp/lsptest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
)

// typescript is a manager with the built-in settings, whose servers answer
// nothing, and the language TypeScript. onPath are the commands on PATH, and
// version is what `tsc --version` prints.
func typescript(t *testing.T, version string, onPath ...string) (*lsp.Manager, *settings.Language) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()
	cfg, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil {
		t.Fatal(err)
	}
	m := lsp.NewManager(cfg, root)
	m.Env = lsp.TSGoEnv{
		LookPath: func(name string) (string, error) {
			if slices.Contains(onPath, name) {
				return "/bin/" + name, nil
			}
			return "", exec.ErrNotFound
		},
		Version: func(context.Context, string) (string, error) { return version, nil },
		Timeout: 5 * time.Second,
	}
	m.Launch = lsptest.Start(nil, func(string, json.RawMessage) any { return nil })
	t.Cleanup(m.StopAll)
	l := cfg.LanguageFor("a.ts")
	if l == nil {
		t.Fatal("no language for a.ts")
	}
	return m, l
}

func names(slots []lsp.Slot) []string {
	var out []string
	for _, s := range slots {
		if s.Waiting() {
			out = append(out, "(waiting)")
		} else {
			out = append(out, s.Name)
		}
	}
	return out
}

// found waits for the answer of `tsc --version`.
func found(t *testing.T, m *lsp.Manager) lsp.Resolved {
	t.Helper()
	for {
		select {
		case e := <-m.Events():
			if e.Resolved != nil {
				return *e.Resolved
			}
		case <-time.After(5 * time.Second):
			t.Fatal("no answer")
		}
	}
}

// TypeScript takes tsgo when it is on PATH, and its own server when neither
// tsgo nor tsc is; both are known at once.
func TestServersForKnownAtOnce(t *testing.T) {
	m, l := typescript(t, "", "tsgo")
	if got := names(m.ServersFor(l)); !slices.Equal(got, []string{"tsgo"}) {
		t.Errorf("with tsgo: %v", got)
	}
	m, l = typescript(t, "")
	if got := names(m.ServersFor(l)); !slices.Equal(got, []string{"typescript-language-server"}) {
		t.Errorf("without: %v", got)
	}
}

// With only tsc the slot waits for its version, has no client until then, and
// is filled by the answer: tsgo, run as tsc, when it is the Go port.
func TestFillWaitingSlot(t *testing.T) {
	for _, c := range []struct{ version, want string }{
		{version: "Version 7.0.2\n", want: "tsgo"},
		{version: "Version 7.0.0-dev.20250101\n", want: "tsgo"},
		{version: "Version 10.1.0", want: "tsgo"},
		{version: "Version 6.0.2\n", want: "typescript-language-server"},
		{version: "Version 5.9.3", want: "typescript-language-server"},
		{version: "", want: "typescript-language-server"},
		{version: "tsc: command not found", want: "typescript-language-server"},
	} {
		m, l := typescript(t, c.version, "tsc")
		var command string
		launch := m.Launch
		m.Launch = func(s *settings.Server, root string, events chan<- lsp.Event) (*lsp.Client, error) {
			command = s.Command
			return launch(s, root, events)
		}
		slots := m.ServersFor(l)
		if got := names(slots); !slices.Equal(got, []string{"(waiting)"}) {
			t.Fatalf("%q: %v", c.version, got)
		}
		if cs, errs := m.Clients(m.RootOf(l, "a.ts"), slots); len(cs) != 0 || len(errs) != 0 {
			t.Errorf("%q: a waiting slot has clients %v, %v", c.version, cs, errs)
		}
		if !m.Found(found(t, m)) {
			t.Fatalf("%q: the answer was dropped", c.version)
		}
		s, client, err := m.Fill(m.RootOf(l, "a.ts"), slots[0])
		if s.Waiting() || s.Name != c.want || client == nil || err != nil {
			t.Fatalf("%q: filled %+v, %v, %v", c.version, s, client, err)
		}
		if want := map[string]string{"tsgo": "/bin/tsc"}[c.want]; want != "" && command != want {
			t.Errorf("%q: ran %q, want %q", c.version, command, want)
		}
		if cs, _ := m.Clients(m.RootOf(l, "a.ts"), []lsp.Slot{s}); len(cs) != 1 || cs[0] != client {
			t.Errorf("%q: clients %v, want the one started", c.version, cs)
		}
	}
}

// A tsc that does not say its version in time is not taken for the Go port, even if a child
// of a wrapper keeps the output open.
func TestVersionThatDoesNotCome(t *testing.T) {
	m, l := typescript(t, "", "tsc")
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tsc"), []byte("#!"+sh+"\necho Version 7.0.2\nsleep 30 &\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	look := m.Env.LookPath
	m.Env = lsp.NewManager(m.Cfg, dir).Env
	m.Env.LookPath = func(name string) (string, error) {
		_, err := look(name)
		return filepath.Join(dir, name), err
	}
	m.Env.Timeout = 100 * time.Millisecond
	m.ServersFor(l)
	if got := found(t, m); got.Path != "" {
		t.Errorf("found %q", got.Path)
	}
}

// The answer of a search that was started before a restart is dropped.
func TestFoundAfterRestart(t *testing.T) {
	m, l := typescript(t, "Version 7.0.2\n", "tsc")
	m.ServersFor(l)
	old := found(t, m)
	m.Restart()
	if m.Found(old) {
		t.Error("took it with no search under way")
	}
	m.ServersFor(l)
	if m.Found(old) {
		t.Error("took it for the new search")
	}
	if !m.Found(found(t, m)) {
		t.Error("dropped the new answer")
	}
}

// Why a server does not start is told once, until a restart.
func TestClientsTellAnErrorOnce(t *testing.T) {
	m, l := typescript(t, "", "tsgo")
	m.Launch = func(*settings.Server, string, chan<- lsp.Event) (*lsp.Client, error) { return nil, errors.New("boom") }
	slots := m.ServersFor(l)
	for i, want := range []int{1, 0} {
		if cs, errs := m.Clients(m.RootOf(l, "a.ts"), slots); len(cs) != 0 || len(errs) != want {
			t.Errorf("try %d: clients %v, errors %v", i, cs, errs)
		}
	}
	m.Restart()
	if _, errs := m.Clients(m.RootOf(l, "a.ts"), slots); len(errs) != 1 {
		t.Errorf("after a restart: errors %v", errs)
	}
}

// Running names the servers that run, and starts none.
func TestRunning(t *testing.T) {
	m, l := typescript(t, "", "tsgo")
	slots := m.ServersFor(l)
	if got := m.Running(m.RootOf(l, "a.ts"), slots); got != "" {
		t.Errorf("before it started: %q", got)
	}
	cs, _ := m.Clients(m.RootOf(l, "a.ts"), slots)
	<-cs[0].Ready()
	if got := m.Running(m.RootOf(l, "a.ts"), slots); got != "tsgo" {
		t.Errorf("ready: %q", got)
	}
}

// The diagnostics of a file are those of all servers from top to bottom, and a
// server's new ones take the place of its old ones.
func TestDiagnostics(t *testing.T) {
	m, _ := typescript(t, "")
	send := func(server string, lines ...int) {
		var ds []lspdata.Diagnostic
		for _, l := range lines {
			at := lspdata.Position{Line: l, Character: 0}
			ds = append(ds, lspdata.Diagnostic{
				Range:           lspdata.Range{Start: at, End: at},
				Severity:        1,
				Message:         server,
				Source:          "",
				Code:            nil,
				Data:            nil,
				CodeDescription: nil,
			})
		}
		m.Diagnosed(lsp.Event{
			Server:      server,
			URI:         "file:///a.ts",
			Diagnostics: ds,
			Message:     "",
			Err:         nil,
			Edit:        nil,
			Document:    "",
			Resolved:    nil,
		})
	}
	send("x", 9)
	send("x", 5, 1)
	send("y", 3)
	var got []int
	for _, d := range m.Diagnostics("/a.ts") {
		got = append(got, d.Range.Start.Line)
	}
	if !slices.Equal(got, []int{1, 3, 5}) {
		t.Errorf("lines %v", got)
	}
	m.Restart()
	if ds := m.Diagnostics("/a.ts"); len(ds) != 0 {
		t.Errorf("after a restart: %v", ds)
	}
}
