package session_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/session"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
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
	for _, k := range append(core.IDEEnvKeys(), core.EnvSocket) { // as if no editor were around
		os.Unsetenv(k)
	}
	dict.SetLang(dict.En)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// build is a build of the editor that reads no user settings.
func build() core.Build {
	return core.Build{Config: core.ConfigOptions{DirSuffix: "", Sections: nil, NoProject: false}, Version: "test"}
}

// editor is a session, and its core, which a test looks at and changes.
type editor struct {
	*session.Session
	core *core.State
}

// begin starts the session of the core that open makes, for a host that nothing is
// told to. What comes of its effects waits until a test takes it (until).
func begin(t testing.TB, open func(s *session.Session) (*core.State, error)) *editor {
	t.Helper()
	s := session.New(session.Host{Focused: func() {}, Unsaved: func(bool) []byte { return nil }, Again: nil, Left: nil})
	c, err := open(s)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		s.End()
		c.Close()
	})
	dict.SetLang(dict.En)
	coretest.Inside(c).Status.Clear()
	s.Start(c)
	return &editor{Session: s, core: c}
}

// newTestSession is a session of the folder dir, with file open unless it is "",
// in a window of 120 x 40 cells.
func newTestSession(t testing.TB, dir, file string) *editor {
	t.Helper()
	s := begin(t, func(s *session.Session) (*core.State, error) { return core.New(s, dir, file, build()) })
	send(s, `{"t":"size","cols":120,"rows":40,"main":{"cols":95,"rows":30},"side":{"cols":24,"rows":36},"borders":{}}`, `{"t":"attach"}`)
	return s
}

// apply changes the core with do, as an operation of it does. Its effects are left
// out: no test that uses it waits for what comes of them.
func (s *editor) apply(do func() []core.Effect) { s.core.Apply(do) }

// send hands the session the messages of a window.
func send(s *editor, messages ...string) {
	for _, text := range messages {
		var m schema.Request
		if err := json.Unmarshal([]byte(text), &m); err != nil {
			panic(fmt.Sprint(text, err))
		}
		s.Handle(m)
	}
}

// press sends a key for each of keys: a character, or the name of a key.
func press(s *editor, keys ...string) {
	for _, k := range keys {
		text := k
		if _, named := core.KeyNamed(k); named {
			text = ""
		}
		send(s, fmt.Sprintf(`{"t":"key","press":{"code":%q,"text":%q}}`, k, text))
	}
}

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

// ---- a window ----

// window is what a window does with the messages: it keeps the last of each, puts
// the lines and the nodes together from their parts, and forgets those of a text or a
// tree that is no longer in a view.
type window struct {
	last  map[string]json.RawMessage // by the kind, or the kind and the key
	lines map[string][]json.RawMessage
	from  map[string]int
	nodes map[string][]json.RawMessage
	kinds []string // the kinds of the messages, in their order
	n     int      // the last scroll
}

func newWindow() *window {
	w := window{
		last: map[string]json.RawMessage{}, lines: map[string][]json.RawMessage{}, from: map[string]int{}, nodes: map[string][]json.RawMessage{},
		kinds: nil, n: 0,
	}
	return &w
}

type partMsg struct {
	Lines []json.RawMessage `json:"lines"`
	Nodes []json.RawMessage `json:"nodes"`
	Row   int               `json:"row"`
	N     int               `json:"n"`
	Shift int               `json:"shift"`
}

// take reads the messages in b.
func (w *window) take(t testing.TB, b []byte) {
	t.Helper()
	w.kinds = nil
	r := bufio.NewReader(bytes.NewReader(b))
	for {
		l, err := r.ReadBytes('\n')
		if err == io.EOF {
			break
		}
		var m struct {
			T     string    `json:"t"`
			Key   string    `json:"key"`
			From  int       `json:"from"`
			Parts []partMsg `json:"parts"`
			N     int       `json:"n"`
		}
		if err := json.Unmarshal(l, &m); err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		w.kinds = append(w.kinds, m.T)
		name := m.T
		if m.Key != "" {
			name += " " + m.Key
		}
		w.last[name] = bytes.TrimSpace(l)
		switch m.T {
		case "side", "main":
			w.forget(t)
		case "lines":
			was, from := w.lines[m.Key], w.from[m.Key]
			var now []json.RawMessage
			for _, p := range m.Parts {
				now = append(now, p.Lines...)
				at, end := max(0, p.Row-from), max(0, p.Row-from+p.N)
				if end > len(was) {
					t.Fatalf("%s: the window holds %d lines from %d, and not those of %s", m.Key, len(was), from, l)
				}
				for _, l := range was[at:end] {
					now = append(now, shifted(t, l, p.Shift))
				}
			}
			w.lines[m.Key], w.from[m.Key] = now, m.From
		case "nodes":
			was := w.nodes[m.Key]
			var now []json.RawMessage
			for _, p := range m.Parts {
				if p.Row+p.N > len(was) {
					t.Fatalf("%s: the window holds %d nodes, and not those of %s", m.Key, len(was), l)
				}
				now = append(append(now, p.Nodes...), was[p.Row:p.Row+p.N]...)
			}
			w.nodes[m.Key] = now
		case "scroll":
			w.n = m.N
		}
	}
}

// forget drops the lines and the nodes of what neither view shows.
func (w *window) forget(t testing.TB) {
	t.Helper()
	shown := append(w.keys(t, "side", "text", "tree"), w.keys(t, "main", "text", "tree")...)
	gone := func(key string, _ []json.RawMessage) bool { return !slices.Contains(shown, key) }
	maps.DeleteFunc(w.lines, gone)
	maps.DeleteFunc(w.nodes, gone)
	maps.DeleteFunc(w.from, func(key string, _ int) bool { return !slices.Contains(shown, key) })
}

// texts is the keys of the texts that the panes show, in order.
func (w *window) texts(t testing.TB) []string {
	t.Helper()
	keys := w.keys(t, "main", "text")
	slices.Sort(keys)
	return keys
}

// keys is the keys of the views of the kinds in the last message called name, if
// there was one.
func (w *window) keys(t testing.TB, name string, kinds ...string) []string {
	t.Helper()
	type view struct {
		Kind   string `json:"kind"`
		Key    string `json:"key"`
		First  *view  `json:"first"`
		Second *view  `json:"second"`
	}
	var m struct {
		View *view `json:"view"`
	}
	if w.last[name] != nil {
		w.get(t, name, &m)
	}
	var keys []string
	var walk func(v *view)
	walk = func(v *view) {
		if v == nil {
			return
		}
		if slices.Contains(kinds, v.Kind) {
			keys = append(keys, v.Key)
		}
		walk(v.First)
		walk(v.Second)
	}
	walk(m.View)
	return keys
}

// shifted is the line l with its number by more.
func shifted(t testing.TB, l json.RawMessage, by int) json.RawMessage {
	if by == 0 {
		return l
	}
	var ln schema.Line
	if err := json.Unmarshal(l, &ln); err != nil {
		t.Fatal(err)
	}
	if ln.No >= 0 {
		ln.No += by
	}
	b, err := json.Marshal(ln)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// get reads the last message called name into to.
func (w *window) get(t testing.TB, name string, to any) {
	t.Helper()
	if w.last[name] == nil {
		t.Fatalf("no %s", name)
	}
	if err := json.Unmarshal(w.last[name], to); err != nil {
		t.Fatal(err)
	}
}

// same checks that w shows what a window that opens now is shown. That one asks for
// the lines that w holds, and is w from then on.
func (w *window) same(t testing.TB, s *editor, what string) {
	t.Helper()
	first := newWindow()
	send(s, `{"t":"attach"}`)
	first.take(t, s.Frame()) // knows the texts, so that the lines can be asked for
	for k, ls := range w.lines {
		if first.lines[k] != nil {
			send(s, fmt.Sprintf(`{"t":"hold","key":%q,"from":%d,"to":%d}`, k, w.from[k], w.from[k]+len(ls)))
		}
	}
	first.take(t, s.Frame())
	for _, k := range []string{"title", "head", "side", "main", "foot", "popups", "colors"} {
		if !bytes.Equal(w.last[k], first.last[k]) {
			t.Fatalf("%s: %s is\n%s\nwant\n%s", what, k, w.last[k], first.last[k])
		}
	}
	for k, want := range first.lines {
		if w.from[k] != first.from[k] || !reflect.DeepEqual(texted(w.lines[k]), texted(want)) {
			t.Fatalf("%s: %s from %d is\n%s\nwant from %d\n%s", what, k, w.from[k], texted(w.lines[k]), first.from[k], texted(want))
		}
	}
	for k, want := range first.nodes {
		if !reflect.DeepEqual(texted(w.nodes[k]), texted(want)) {
			t.Fatalf("%s: %s is\n%s\nwant\n%s", what, k, texted(w.nodes[k]), texted(want))
		}
	}
	*w = *first
}

func texted(ls []json.RawMessage) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = string(l)
	}
	return out
}

// until sends the session what its goroutines post, until ok or a while passes.
func until(t testing.TB, s *editor, ok func() bool) {
	t.Helper()
	end := time.After(10 * time.Second)
	for !ok() {
		select {
		case do := <-s.Events():
			do()
		case <-end:
			t.Fatal("it did not come")
		}
	}
}

func has(kinds []string, k string) bool { return slices.Contains(kinds, k) }
