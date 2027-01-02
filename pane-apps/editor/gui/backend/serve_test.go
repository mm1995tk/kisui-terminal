package backend_test

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mattn/go-runewidth"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

func TestMain(m *testing.M) {
	// An empty config directory, where the folders the tests make are trusted.
	dir, err := os.MkdirTemp("", "shijimi-gui-test")
	if err != nil {
		panic(err)
	}
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		panic(err)
	}
	state := filepath.Join(dir, "state", "shijimi-editor")
	if err := os.MkdirAll(state, 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(state, "trusted-folders"), []byte(tmp+"\n"), 0o644); err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir)
	os.Setenv("HOME", dir)
	os.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	forgetEditors()
	dict.SetLang(dict.En)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// forgetEditors makes the rest of the tests run as if no editor were around. An
// App that ran in this process (Run) leaves the variables that tell how to reach
// it (launch.Listen).
func forgetEditors() {
	for _, k := range append(core.IDEEnvKeys(), core.EnvSocket) {
		os.Unsetenv(k)
	}
}

// build is a build of the editor that reads no user settings.
func build() core.Build {
	return core.Build{Config: core.ConfigOptions{DirSuffix: "", Sections: nil, NoProject: false}, Version: "test"}
}

// noHost is a host that nothing is told to.
func noHost() backend.Host {
	return backend.Host{
		Started: func(*core.State, func(any)) func() { return func() {} }, Focused: func() {},
		Unsaved: func(bool) []byte { return nil }, Again: nil, Left: nil, End: nil,
	}
}

// folder is a folder of files with their texts.
func folder(t testing.TB, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// Serve talks over a pipe from the first message to the end of the program.
func TestServe(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": "a\n"})
	in, window := io.Pipe()
	shown, out := io.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- backend.Serve(func(p core.Port) (*core.State, error) { return core.New(p, dir, filepath.Join(dir, "a.txt"), build()) }, in, out, noHost())
		out.Close()
	}()
	say := func(l string) {
		if _, err := io.WriteString(window, l+"\n"); err != nil {
			t.Error(err)
		}
	}
	say(`{"t":"size","cols":120,"rows":40,"main":{"cols":95,"rows":30},"side":{"cols":24,"rows":36}}`)
	say(`{"t":"attach"}`)
	say(`not a message`)
	say(`{"t":"later"}`)
	say(`{"t":"do","do":"copy-path"}`)
	r := bufio.NewReader(shown)
	first, copied := "", false
	for {
		l, err := r.ReadString('\n')
		if err != nil {
			break
		}
		if first == "" {
			first = l
		}
		if strings.HasPrefix(l, `{"t":"copy","text":"a`) && !copied {
			copied = true
			go say(`{"t":"close"}`)
		}
	}
	if err := <-done; err != nil || first != "{\"t\":\"hello\",\"v\":1}\n" || !copied {
		t.Errorf("err %v, first %q, copied %v", err, first, copied)
	}
}

// The end of the input ends the session, and what keeps the core from starting is
// told as it is.
func TestServeEnds(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": "a\n"})
	err := backend.Serve(func(p core.Port) (*core.State, error) { return core.New(p, dir, "", build()) }, strings.NewReader(`{"t":"attach"}`), io.Discard, noHost())
	if err != nil {
		t.Error(err)
	}
	bad := errors.New("bad settings")
	if err := backend.Serve(func(core.Port) (*core.State, error) { return nil, bad }, strings.NewReader(""), io.Discard, noHost()); !errors.Is(err, bad) {
		t.Errorf("err = %v", err)
	}
}

// writing is an out that takes a frame only once the session has ended, and the end
// of its in: it comes while the frame is being written.
type writing struct {
	begun, ended chan struct{}
	done         atomic.Bool
}

func (w *writing) Write(b []byte) (int, error) {
	close(w.begun)
	<-w.ended
	time.Sleep(20 * time.Millisecond) // a Serve that does not wait has returned by now
	w.done.Store(true)
	return len(b), nil
}

func (w *writing) Read([]byte) (int, error) {
	<-w.begun
	return 0, io.EOF
}

// Serve is done with out when it returns: the program writes its last line there.
// What the session holds is given back before that, even if nobody reads out.
func TestServeWaitsForTheLastFrame(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": "a\n"})
	w := writing{begun: make(chan struct{}), ended: make(chan struct{}), done: atomic.Bool{}}
	host := noHost()
	host.Started = func(*core.State, func(any)) func() { return func() { close(w.ended) } }
	in := io.MultiReader(strings.NewReader(`{"t":"attach"}`+"\n"), &w)
	if err := backend.Serve(func(p core.Port) (*core.State, error) { return core.New(p, dir, "", build()) }, in, &w, host); err != nil {
		t.Fatal(err)
	}
	if !w.done.Load() {
		t.Error("Serve returned while a frame was being written")
	}
}

// The window draws → … ● in one cell, also where the locale is Japanese, in which
// a terminal may draw them in two.
func TestServeCountsAmbiguousCharactersAsOne(t *testing.T) {
	was := runewidth.DefaultCondition.EastAsianWidth
	runewidth.DefaultCondition.EastAsianWidth = true
	defer func() { runewidth.DefaultCondition.EastAsianWidth = was }()
	dir := folder(t, map[string]string{"a.txt": "→…●─①※\n"})
	var out bytes.Buffer
	open := func(p core.Port) (*core.State, error) { return core.New(p, dir, dir+"/a.txt", build()) }
	if err := backend.Serve(open, strings.NewReader(`{"t":"attach"}`), &out, noHost()); err != nil {
		t.Fatal(err)
	}
	if got := core.VisualCol([]rune("→…●─①※"), 6, core.UsualTabWidth); got != 6 {
		t.Errorf("%d cells, want 6", got)
	}
}
