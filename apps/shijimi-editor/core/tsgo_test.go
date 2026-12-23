package core

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
)

// fakeLSP stands for PATH, `tsc --version` and the language servers in the
// tests of tsgo.go. Its servers are goroutines that answer initialize and
// note the documents they are told about.
type fakeLSP struct {
	path     map[string]string // the commands on PATH: name -> path
	versions map[string]string // what `path --version` prints; missing: it fails
	// calls, when set, gets each `tsc --version`, which then waits for an
	// answer on the call's reply (or for its context to end).
	calls   chan *versionCall
	timeout time.Duration

	runs    atomic.Int32 // `--version` was run this many times
	mu      sync.Mutex
	servers []*fakeServer
}

type versionCall struct {
	path  string
	reply chan string
}

type fakeServer struct {
	name, command string
	args          []string
	root          string
	mu            sync.Mutex
	notes         []note
}

// note is a notification about a document a server got.
type note struct {
	method, path, text string
	version            int
}

func newFakeLSP(path map[string]string) *fakeLSP {
	fakeLSP2 := fakeLSP{
		path:     path,
		versions: map[string]string{},
		timeout:  5 * time.Second,
		calls:    nil,
		runs:     atomic.Int32{},
		mu:       sync.Mutex{},
		servers:  nil,
	}
	return &fakeLSP2
}

// install makes a use f.
func (f *fakeLSP) install(t *testing.T, a *Core) {
	a.Lsp.env = tsgoEnv{lookPath: f.lookPath, version: f.version, timeout: f.timeout}
	a.Lsp.start = f.start
	t.Cleanup(a.Lsp.stopAll)
}

func (f *fakeLSP) lookPath(name string) (string, error) {
	if p, ok := f.path[name]; ok {
		return p, nil
	}
	return "", exec.ErrNotFound
}

func (f *fakeLSP) version(ctx context.Context, path string) (string, error) {
	f.runs.Add(1)
	if f.calls != nil {
		versionCall2 := versionCall{path: path, reply: make(chan string, 1)}
		c := &versionCall2
		f.calls <- c
		select {
		case out := <-c.reply:
			return out, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	out, ok := f.versions[path]
	if !ok {
		return "", errors.New("exit status 1")
	}
	return out, nil
}

func (f *fakeLSP) start(s *config.Server, root string, events chan<- lsp.Event) (*lsp.Client, error) {
	found := false
	for name, p := range f.path {
		if s.Command == name || s.Command == p {
			found = true
		}
	}
	if !found {
		return nil, msg.Err("acp.notfound", s.Command)
	}
	fakeServer2 := fakeServer{
		name:    s.Name,
		command: s.Command,
		args:    s.Args,
		root:    root,
		mu:      sync.Mutex{},
		notes:   nil,
	}
	srv := &fakeServer2
	f.mu.Lock()
	f.servers = append(f.servers, srv)
	f.mu.Unlock()
	cr, sw := io.Pipe() // server -> client
	sr, cw := io.Pipe() // client -> server
	go srv.serve(sr, sw)
	return lsp.Connect(s, root, cr, cw, events), nil
}

func (f *fakeLSP) started() []*fakeServer {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.servers)
}

// only is the one server started, which must be the server name running command.
func (f *fakeLSP) only(t *testing.T, name, command string) *fakeServer {
	t.Helper()
	ss := f.started()
	if len(ss) != 1 || ss[0].name != name || ss[0].command != command {
		var got []string
		for _, s := range ss {
			got = append(got, s.name+"="+s.command)
		}
		t.Fatalf("started %v, want only %s=%s", got, name, command)
	}
	return ss[0]
}

func (s *fakeServer) serve(r io.Reader, w io.WriteCloser) {
	br := bufio.NewReader(r)
	for {
		n := -1
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimSpace(line)
			if line == "" {
				break
			}
			if v, ok := strings.CutPrefix(line, "Content-Length:"); ok {
				n, _ = strconv.Atoi(strings.TrimSpace(v))
			}
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(br, body); err != nil {
			return
		}
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				TextDocument struct {
					URI     string `json:"uri"`
					Version int    `json:"version"`
					Text    string `json:"text"`
				} `json:"textDocument"`
				ContentChanges []struct {
					Text string `json:"text"`
				} `json:"contentChanges"`
			} `json:"params"`
		}
		json.Unmarshal(body, &m)
		reply := func(result string) {
			out := fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":%s}`, m.ID, result)
			fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(out), out)
		}
		d := m.Params.TextDocument
		switch m.Method {
		case "initialize":
			reply(`{"capabilities":{"hoverProvider":true}}`)
		case "shutdown":
			reply(`null`)
		case "exit":
			w.Close()
			return
		case "textDocument/didOpen", "textDocument/didClose":
			s.add(note{method: m.Method, path: lspdata.Path(d.URI), text: d.Text, version: d.Version})
		case "textDocument/didChange":
			text := ""
			if len(m.Params.ContentChanges) > 0 {
				text = m.Params.ContentChanges[0].Text
			}
			s.add(note{method: m.Method, path: lspdata.Path(d.URI), text: text, version: d.Version})
		}
	}
}

func (s *fakeServer) add(n note) {
	s.mu.Lock()
	s.notes = append(s.notes, n)
	s.mu.Unlock()
}

// got returns the notes about path.
func (s *fakeServer) got(path string) []note {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []note
	for _, n := range s.notes {
		if n.path == path {
			out = append(out, n)
		}
	}
	return out
}

// waitFor waits until s has a note of method about path, and returns the
// notes about path.
func (s *fakeServer) waitFor(t *testing.T, method, path string) []note {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ns := s.got(path)
		for _, n := range ns {
			if n.method == method {
				return ns
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("%s=%s: no %s of %s; got %+v", s.name, s.command, method, path, s.got(path))
	return nil
}

func count(ns []note, method string) int {
	n := 0
	for _, x := range ns {
		if x.method == method {
			n++
		}
	}
	return n
}

// tsgoProject is a folder with the files of the tests, and a Core rooted at
// it that uses f. home is the user's languages.toml, project the project's
// (written only when not "").
func tsgoProject(t *testing.T, f *fakeLSP, home, project string) (*Core, string) {
	t.Helper()
	xdg := t.TempDir()
	os.MkdirAll(filepath.Join(xdg, "shijimi-editor"), 0o755)
	if home != "" {
		os.WriteFile(filepath.Join(xdg, "shijimi-editor", "languages.toml"), []byte(home), 0o644)
	}
	t.Setenv("XDG_CONFIG_HOME", xdg)
	dir := t.TempDir()
	if project != "" {
		os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
		os.WriteFile(filepath.Join(dir, ".shijimi-editor", "languages.toml"), []byte(project), 0o644)
	}
	for _, name := range []string{"a.ts", "b.tsx", "c.ts", "d.go"} {
		os.WriteFile(filepath.Join(dir, name), []byte("let x = 1\n"), 0o644)
	}
	a := newCoreAt(dir, "")
	if a == nil {
		t.Fatal("no core")
	}
	f.install(t, a)
	return a, dir
}

func open(t *testing.T, a *Core, path string) *Tab {
	t.Helper()
	if !a.OpenFile(path) {
		t.Fatalf("open %s: %s", path, tt(a.Status.Msg))
	}
	return a.CurText()
}

func slotNames(t *Tab) []string {
	var out []string
	for _, s := range t.lspOn.servers {
		if s.wait != slotReady {
			out = append(out, "(waiting)")
		} else {
			out = append(out, s.name)
		}
	}
	return out
}

func wantServers(t *testing.T, tab *Tab, want ...string) {
	t.Helper()
	if got := slotNames(tab); !slices.Equal(got, want) {
		t.Fatalf("%s: servers %v, want %v", filepath.Base(tab.Buf.Path), got, want)
	}
}

// resolve hands the core the answer of `tsc --version` when it comes.
func resolve(t *testing.T, a *Core) {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case ev := <-a.Lsp.events:
			if ev.Resolved != nil {
				a.handleLSPEvent(ev)
				return
			}
		case <-timeout:
			t.Fatal("tsc --version did not answer")
		}
	}
}

func ready(t *testing.T, a *Core, tab *Tab) {
	t.Helper()
	cs, _ := a.Lsp.clientsFor(tab)
	for _, c := range cs {
		select {
		case <-c.Ready():
		case <-time.After(5 * time.Second):
			t.Fatalf("%s did not initialize", c.Name)
		}
	}
}

const (
	tsgoBin   = "/nix/bin/tsgo"
	tscBin    = "/nix/bin/tsc"
	tslsBin   = "/nix/bin/typescript-language-server"
	goVersion = "Version 7.0.2\n"
	oldTSC    = "Version 6.0.2\n"
)

// With tsgo and typescript-language-server both installed, TypeScript uses
// tsgo without running tsc.
func TestTSGoPreferredOverTypeScriptLanguageServer(t *testing.T) {
	f := newFakeLSP(map[string]string{"tsgo": tsgoBin, "tsc": tscBin, tsServer: tslsBin})
	a, dir := tsgoProject(t, f, "", "")
	tab := open(t, a, filepath.Join(dir, "a.ts"))
	wantServers(t, tab, "tsgo")
	srv := f.only(t, "tsgo", tsgoBin)
	if !slices.Equal(srv.args, []string{"--lsp", "--stdio"}) {
		t.Errorf("args %v", srv.args)
	}
	srv.waitFor(t, "textDocument/didOpen", tab.Buf.Path)
	if n := f.runs.Load(); n != 0 {
		t.Errorf("tsc --version ran %d times", n)
	}
	// a file of another language runs nothing more
	open(t, a, filepath.Join(dir, "d.go"))
	if n := f.runs.Load(); n != 0 {
		t.Errorf("tsc --version ran %d times", n)
	}
}

// TypeScript 7 installed only as tsc (Nix): tsc runs as the server tsgo.
func TestTSGoAsTSC(t *testing.T) {
	t.Run("auto", func(t *testing.T) {
		f := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin})
		f.versions[tscBin] = goVersion
		a, dir := tsgoProject(t, f, "", "")
		tab := open(t, a, filepath.Join(dir, "a.ts"))
		wantServers(t, tab, "(waiting)")
		resolve(t, a)
		wantServers(t, tab, "tsgo")
		srv := f.only(t, "tsgo", tscBin)
		if !slices.Equal(srv.args, []string{"--lsp", "--stdio"}) {
			t.Errorf("args %v", srv.args)
		}
		srv.waitFor(t, "textDocument/didOpen", tab.Buf.Path)
	})
	t.Run("named", func(t *testing.T) {
		f := newFakeLSP(map[string]string{"tsc": tscBin})
		f.versions[tscBin] = goVersion
		a, dir := tsgoProject(t, f, "", "[[language]]\nname = \"typescript\"\nlanguage-servers = [\"tsgo\"]\n")
		tab := open(t, a, filepath.Join(dir, "a.ts"))
		resolve(t, a)
		wantServers(t, tab, "tsgo")
		f.only(t, "tsgo", tscBin).waitFor(t, "textDocument/didOpen", tab.Buf.Path)
	})
	// typescript names tsgo and tsx is left built-in: whichever opens first,
	// both share one server.
	for _, first := range []string{"a.ts", "b.tsx"} {
		t.Run("shared, "+first+" first", func(t *testing.T) {
			f := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin})
			f.versions[tscBin] = goVersion
			a, dir := tsgoProject(t, f, "", "[[language]]\nname = \"typescript\"\nlanguage-servers = [\"tsgo\"]\n")
			second := "b.tsx"
			if first == "b.tsx" {
				second = "a.ts"
			}
			t1 := open(t, a, filepath.Join(dir, first))
			resolve(t, a)
			t2 := open(t, a, filepath.Join(dir, second))
			wantServers(t, t1, "tsgo")
			wantServers(t, t2, "tsgo")
			srv := f.only(t, "tsgo", tscBin)
			srv.waitFor(t, "textDocument/didOpen", t1.Buf.Path)
			srv.waitFor(t, "textDocument/didOpen", t2.Buf.Path)
		})
	}
}

// A tsc that is not TypeScript 7 never runs as a language server.
func TestTSGoOldTSC(t *testing.T) {
	for _, c := range []struct {
		name    string
		version string // "" fails
		hang    bool
	}{
		{name: "old", version: oldTSC, hang: false},
		{name: "fails", version: "", hang: false},
		{name: "times out", version: "", hang: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin})
			if c.version != "" {
				f.versions[tscBin] = c.version
			}
			if c.hang {
				f.calls = make(chan *versionCall, 1) // never answered
				f.timeout = 50 * time.Millisecond
			}
			a, dir := tsgoProject(t, f, "", "")
			tab := open(t, a, filepath.Join(dir, "a.ts"))
			resolve(t, a)
			wantServers(t, tab, tsServer)
			f.only(t, tsServer, tsServer).waitFor(t, "textDocument/didOpen", tab.Buf.Path)
		})
	}
}

// With only typescript-language-server, it is used as before.
func TestTSGoNotInstalled(t *testing.T) {
	f := newFakeLSP(map[string]string{tsServer: tslsBin})
	a, dir := tsgoProject(t, f, "", "")
	tab := open(t, a, filepath.Join(dir, "a.ts"))
	wantServers(t, tab, tsServer)
	f.only(t, tsServer, tsServer).waitFor(t, "textDocument/didOpen", tab.Buf.Path)
	if n := f.runs.Load(); n != 0 {
		t.Errorf("--version ran %d times", n)
	}
	// nothing installed: the error is the one of before, once
	f2 := newFakeLSP(map[string]string{})
	a2, dir2 := tsgoProject(t, f2, "", "")
	open(t, a2, filepath.Join(dir2, "a.ts"))
	if got := tt(a2.Status.Msg); !strings.Contains(got, "acp.notfound") || !strings.Contains(got, tsServer) {
		t.Errorf("message %q", got)
	}
}

// The command of tsgo the user set is used as it is: not looked for, and
// not replaced by typescript-language-server when it is missing.
func TestTSGoCommandChosen(t *testing.T) {
	home := "[language-server.tsgo]\ncommand = \"my-tsgo\"\n"
	t.Run("found", func(t *testing.T) {
		f := newFakeLSP(map[string]string{"my-tsgo": "/bin/my-tsgo", "tsgo": tsgoBin, "tsc": tscBin, tsServer: tslsBin})
		a, dir := tsgoProject(t, f, home, "")
		tab := open(t, a, filepath.Join(dir, "a.ts"))
		wantServers(t, tab, "tsgo")
		f.only(t, "tsgo", "my-tsgo")
		if n := f.runs.Load(); n != 0 {
			t.Errorf("--version ran %d times", n)
		}
	})
	t.Run("missing", func(t *testing.T) {
		f := newFakeLSP(map[string]string{tsServer: tslsBin})
		a, dir := tsgoProject(t, f, home, "")
		tab := open(t, a, filepath.Join(dir, "a.ts"))
		wantServers(t, tab, "tsgo")
		if ss := f.started(); len(ss) != 0 {
			t.Fatalf("started %d servers", len(ss))
		}
		if got := tt(a.Status.Msg); !strings.Contains(got, "my-tsgo") {
			t.Errorf("message %q", got)
		}
	})
}

// A choice in the settings keeps typescript-language-server: language-servers
// (the user's or the project's), or anything in the table
// [language-server.typescript-language-server], even only config.
func TestTSGoNotChosenWhenSettingsSaySo(t *testing.T) {
	for _, c := range []struct {
		name, home, project, local string
	}{
		{
			name:    "user language-servers",
			home:    "[[language]]\nname = \"typescript\"\nlanguage-servers = [\"typescript-language-server\"]\n",
			project: "",
			local:   "",
		},
		{
			name:    "project language-servers",
			project: "[[language]]\nname = \"typescript\"\nlanguage-servers = [\"typescript-language-server\"]\n",
			home:    "",
			local:   "",
		},
		{
			name:    "user config",
			home:    "[language-server.typescript-language-server]\nconfig = { preferences = { quotePreference = \"single\" } }\n",
			project: "",
			local:   "",
		},
		{
			name:    "project config",
			project: "[language-server.typescript-language-server]\nconfig = { preferences = { quotePreference = \"single\" } }\n",
			home:    "",
			local:   "",
		},
		{
			name:    "project local config",
			local:   "[language-server.typescript-language-server]\nconfig = { preferences = { quotePreference = \"single\" } }\n",
			home:    "",
			project: "",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFakeLSP(map[string]string{"tsgo": tsgoBin, tsServer: tslsBin})
			a, dir := tsgoProject(t, f, c.home, c.project)
			if c.local != "" {
				os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
				os.WriteFile(filepath.Join(dir, ".shijimi-editor", "languages.local.toml"), []byte(c.local), 0o644)
				a.ExecCommand("config-reload")
			}
			tab := open(t, a, filepath.Join(dir, "a.ts"))
			wantServers(t, tab, tsServer)
			f.only(t, tsServer, tsServer)
		})
	}
}

// Tabs opened while `tsc --version` runs are opened, when it answers, on the
// server they get, whether it was running already or not.
func TestTSGoTabsOpenedWhileResolving(t *testing.T) {
	// typescript names typescript-language-server, which is running when
	// b.tsx waits; tsc is old, so b.tsx goes to the same server.
	t.Run("running server", func(t *testing.T) {
		f := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin})
		f.calls = make(chan *versionCall, 4)
		a, dir := tsgoProject(t, f, "", "[[language]]\nname = \"typescript\"\nlanguage-servers = [\"typescript-language-server\"]\n")
		ta := open(t, a, filepath.Join(dir, "a.ts"))
		tb := open(t, a, filepath.Join(dir, "b.tsx"))
		wantServers(t, ta, tsServer)
		wantServers(t, tb, "(waiting)")
		(<-f.calls).reply <- oldTSC
		resolve(t, a)
		wantServers(t, tb, tsServer)
		srv := f.only(t, tsServer, tsServer)
		srv.waitFor(t, "textDocument/didOpen", ta.Buf.Path)
		srv.waitFor(t, "textDocument/didOpen", tb.Buf.Path)
	})
	// two tabs wait; the first starts tsgo, the second is opened on it.
	t.Run("two tabs", func(t *testing.T) {
		f := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin})
		f.calls = make(chan *versionCall, 4)
		a, dir := tsgoProject(t, f, "", "")
		ta := open(t, a, filepath.Join(dir, "a.ts"))
		tb := open(t, a, filepath.Join(dir, "b.tsx"))
		// edited while waiting
		ta.Buf.Insert("// edited\n")
		a.SyncLSP()
		call := <-f.calls
		call.reply <- goVersion
		resolve(t, a)
		if n := f.runs.Load(); n != 1 {
			t.Errorf("tsc --version ran %d times", n)
		}
		wantServers(t, ta, "tsgo")
		wantServers(t, tb, "tsgo")
		srv := f.only(t, "tsgo", tscBin)
		na := srv.waitFor(t, "textDocument/didOpen", ta.Buf.Path)
		srv.waitFor(t, "textDocument/didOpen", tb.Buf.Path)
		if len(na) != 1 || na[0].text != ta.Buf.Text() || na[0].version != ta.Buf.Version+1 {
			t.Errorf("a.ts: %+v, want one didOpen of the text now (version %d)", na, ta.Buf.Version+1)
		}
	})
	// the edits made while waiting reach the servers the tab has, before
	// the new one is opened with the latest text
	t.Run("edited", func(t *testing.T) {
		f := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin, "eslint": "/bin/eslint"})
		f.calls = make(chan *versionCall, 4)
		home := "[language-server.eslint]\ncommand = \"eslint\"\n"
		project := "[[language]]\nname = \"typescript\"\nlanguage-servers = [\"eslint\", \"tsgo\"]\n"
		a, dir := tsgoProject(t, f, home, project)
		tab := open(t, a, filepath.Join(dir, "a.ts"))
		wantServers(t, tab, "eslint", "(waiting)")
		eslint := f.only(t, "eslint", "eslint")
		ready(t, a, tab)
		tab.Buf.Insert("// one\n")
		a.SyncLSP()
		tab.Buf.Insert("// two\n")
		(<-f.calls).reply <- goVersion
		resolve(t, a)
		wantServers(t, tab, "eslint", "tsgo")
		deadline := time.Now().Add(5 * time.Second)
		for count(eslint.got(tab.Buf.Path), "textDocument/didChange") < 2 && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
		}
		ns := eslint.got(tab.Buf.Path)
		if count(ns, "textDocument/didChange") != 2 || ns[len(ns)-1].text != tab.Buf.Text() {
			t.Errorf("eslint got %+v, want the two edits", ns)
		}
		var tsgo *fakeServer
		for _, s := range f.started() {
			if s.name == "tsgo" {
				tsgo = s
			}
		}
		if tsgo == nil || tsgo.command != tscBin {
			t.Fatalf("tsgo not started: %+v", f.started())
		}
		got := tsgo.waitFor(t, "textDocument/didOpen", tab.Buf.Path)
		if len(got) != 1 || got[0].text != tab.Buf.Text() || got[0].version != tab.Buf.Version+1 {
			t.Errorf("tsgo got %+v", got)
		}
		if n := count(eslint.got(tab.Buf.Path), "textDocument/didOpen"); n != 1 {
			t.Errorf("eslint got %d didOpen", n)
		}
	})
	t.Run("closed", func(t *testing.T) {
		f := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin})
		f.calls = make(chan *versionCall, 4)
		a, dir := tsgoProject(t, f, "", "")
		ta := open(t, a, filepath.Join(dir, "a.ts"))
		path := ta.Buf.Path
		a.CloseTab(true)
		tc := open(t, a, filepath.Join(dir, "c.ts"))
		(<-f.calls).reply <- goVersion
		resolve(t, a)
		srv := f.only(t, "tsgo", tscBin)
		srv.waitFor(t, "textDocument/didOpen", tc.Buf.Path)
		time.Sleep(50 * time.Millisecond)
		if got := srv.got(path); len(got) != 0 {
			t.Errorf("closed tab: %+v", got)
		}
	})
	t.Run("restart", func(t *testing.T) {
		f := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin})
		f.calls = make(chan *versionCall, 4)
		a, dir := tsgoProject(t, f, "", "")
		tab := open(t, a, filepath.Join(dir, "a.ts"))
		first := <-f.calls
		a.ExecCommand("lsp-restart")
		// the search started before the restart answers: it is dropped
		first.reply <- goVersion
		resolved := lsp.Resolved{Server: tsgoServer, Gen: 0, Path: tscBin}
		a.handleLSPEvent(lsp.Event{
			Resolved:    &resolved,
			Server:      "",
			URI:         "",
			Diagnostics: nil,
			Message:     "",
			Err:         nil,
			Edit:        nil,
			Document:    "",
		})
		wantServers(t, tab, "(waiting)")
		if ss := f.started(); len(ss) != 0 {
			t.Fatalf("started %d servers", len(ss))
		}
		second := <-f.calls
		second.reply <- oldTSC
		// the first answer (if it came at all) is still in the queue
		for {
			ev := <-a.Lsp.events
			if ev.Resolved == nil {
				continue
			}
			a.handleLSPEvent(ev)
			if !tab.waitsForServer() {
				break
			}
		}
		wantServers(t, tab, tsServer)
		f.only(t, tsServer, tsServer)
	})
}

// `tsc --version` runs off the main loop, once however many tabs wait.
func TestTSGoResolvingDoesNotBlock(t *testing.T) {
	f := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin})
	f.calls = make(chan *versionCall, 4) // never answered
	a, dir := tsgoProject(t, f, "", "")
	done := make(chan struct{})
	go func() {
		a.OpenFile(filepath.Join(dir, "a.ts"))
		a.OpenFile(filepath.Join(dir, "b.tsx"))
		a.SyncLSP()
		a.lspStatus()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("opening a file waited for tsc --version")
	}
	<-f.calls
	time.Sleep(20 * time.Millisecond)
	if n := f.runs.Load(); n != 1 {
		t.Errorf("tsc --version ran %d times", n)
	}
}

// :config-reload does not move an open tab to another server; :lsp-restart does.
func TestTSGoConfigReload(t *testing.T) {
	f := newFakeLSP(map[string]string{"tsgo": tsgoBin, tsServer: tslsBin})
	a, dir := tsgoProject(t, f, "", "")
	ta := open(t, a, filepath.Join(dir, "a.ts"))
	tb := open(t, a, filepath.Join(dir, "b.tsx"))
	srv := f.only(t, "tsgo", tsgoBin)
	ready(t, a, ta)
	xdg := os.Getenv("XDG_CONFIG_HOME")
	os.WriteFile(filepath.Join(xdg, "shijimi-editor", "languages.toml"),
		[]byte("[language-server.typescript-language-server]\nconfig = { a = 1 }\n"), 0o644)
	a.ExecCommand("config-reload")
	wantServers(t, ta, "tsgo")
	wantServers(t, tb, "tsgo")
	ta.Buf.Insert("// edited\n")
	a.SyncLSP()
	srv.waitFor(t, "textDocument/didChange", ta.Buf.Path)
	f.only(t, "tsgo", tsgoBin)
	// closing goes to the server the tab is open on
	open(t, a, tb.Buf.Path)
	a.CloseTab(true)
	srv.waitFor(t, "textDocument/didClose", tb.Buf.Path)
	// a tab opened after it follows the new settings
	tc := open(t, a, filepath.Join(dir, "c.ts"))
	wantServers(t, tc, tsServer)
	if n := f.runs.Load(); n != 0 {
		t.Errorf("--version ran %d times", n)
	}
	// :lsp-restart chooses again for every tab
	a.ExecCommand("lsp-restart")
	wantServers(t, ta, tsServer)
	wantServers(t, tc, tsServer)
}

// The status line names the server the tab uses.
func TestTSGoStatus(t *testing.T) {
	f := newFakeLSP(map[string]string{"tsgo": tsgoBin, tsServer: tslsBin})
	a, dir := tsgoProject(t, f, "", "")
	tab := open(t, a, filepath.Join(dir, "a.ts"))
	if got := a.lspStatus(); got != "tsgo" && got != "tsgo…" {
		t.Errorf("status %q", got)
	}
	ready(t, a, tab)
	if got := a.lspStatus(); got != "tsgo" {
		t.Errorf("status %q", got)
	}

	f2 := newFakeLSP(map[string]string{tsServer: tslsBin})
	a2, dir2 := tsgoProject(t, f2, "", "")
	tab2 := open(t, a2, filepath.Join(dir2, "a.ts"))
	ready(t, a2, tab2)
	if got := a2.lspStatus(); got != tsServer {
		t.Errorf("status %q", got)
	}

	// waiting: nothing is shown, and showing it runs nothing
	f3 := newFakeLSP(map[string]string{"tsc": tscBin, tsServer: tslsBin})
	f3.calls = make(chan *versionCall, 4)
	a3, dir3 := tsgoProject(t, f3, "", "")
	open(t, a3, filepath.Join(dir3, "a.ts"))
	if got := a3.lspStatus(); got != "" {
		t.Errorf("status %q", got)
	}
	<-f3.calls
	a3.lspStatus()
	time.Sleep(20 * time.Millisecond)
	if n := f3.runs.Load(); n != 1 {
		t.Errorf("--version ran %d times", n)
	}
}

func TestIsGoTSC(t *testing.T) {
	for out, want := range map[string]bool{
		"Version 7.0.2\n":              true,
		"Version 7.0.0-dev.20250101\n": true,
		"Version 10.1.0":               true,
		"Version 6.0.2\n":              false,
		"Version 5.9.3":                false,
		"":                             false,
		"tsc: command not found":       false,
	} {
		if got := isGoTSC(out); got != want {
			t.Errorf("%q: %v, want %v", out, got, want)
		}
	}
}

// runVersion returns when its time is up, even if a child of a wrapper keeps
// the output open.
func TestRunVersionTimeout(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	script := filepath.Join(t.TempDir(), "tsc")
	os.WriteFile(script, []byte("#!"+sh+"\nsleep 30 &\nsleep 30\n"), 0o755)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := runVersion(ctx, script); err == nil {
		t.Error("no error")
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
}
