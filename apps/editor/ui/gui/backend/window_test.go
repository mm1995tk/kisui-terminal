package backend

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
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
	dict.SetLang(dict.English)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// forgetEditors makes the rest of the tests run as if no editor were around. An
// App that ran in this process (Run) leaves the variables that tell how to reach
// it (listeners.Start).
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
func noHost() Host {
	return Host{
		Started: func(*core.State, func(any)) func() { return func() {} }, Focused: func() {},
		Unsaved: func(bool) []byte { return nil }, Again: nil, Left: nil, End: nil,
	}
}

// newTestSession is a session of the folder dir, with file open unless it is "",
// in a window of 120 x 40 cells. Nothing runs beside it: its effects are what the
// tests run.
func newTestSession(t testing.TB, dir, file string) *Session {
	t.Helper()
	s := newSession(noHost())
	c, err := core.New(s, dir, file, build())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	dict.SetLang(dict.English)
	coretest.Inside(c).Status.Clear()
	s.core = c
	s.pushLayout()
	s.update(core.ReleasesReported{On: true})
	send(s, `{"t":"size","cols":120,"rows":40,"main":{"cols":95,"rows":30},"side":{"cols":24,"rows":36},"borders":{}}`, `{"t":"attach"}`)
	return s
}

// send hands the session the messages of a window.
func send(s *Session, messages ...string) {
	for _, text := range messages {
		var m schema.Request
		if err := json.Unmarshal([]byte(text), &m); err != nil {
			panic(fmt.Sprint(text, err))
		}
		s.handle(m)
	}
}

// press sends a key for each of keys: a character, or the name of a key.
func press(s *Session, keys ...string) {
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

// window is what a window does with the messages: it keeps the last of each, and
// puts the lines and the nodes together from their parts.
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
		case "lines":
			was, from := w.lines[m.Key], w.from[m.Key]
			var now []json.RawMessage
			for _, p := range m.Parts {
				now = append(now, p.Lines...)
				for _, l := range was[max(0, p.Row-from):max(0, p.Row-from+p.N)] {
					now = append(now, shifted(t, l, p.Shift))
				}
			}
			w.lines[m.Key], w.from[m.Key] = now, m.From
		case "nodes":
			was := w.nodes[m.Key]
			var now []json.RawMessage
			for _, p := range m.Parts {
				now = append(append(now, p.Nodes...), was[p.Row:p.Row+p.N]...)
			}
			w.nodes[m.Key] = now
		case "scroll":
			w.n = m.N
		}
	}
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

// same checks that w shows what a window that begins now is shown.
func (w *window) same(t testing.TB, s *Session, what string) {
	t.Helper()
	sent, texts, trees, scrolls := s.sent, s.texts, s.trees, s.scrolls
	wants := map[string]core.RowRange{}
	for k, x := range texts {
		wants[k] = x.want
	}
	s.forget()
	first := newWindow()
	s.frame() // knows the texts, so that the ranges can be asked for again
	for k, r := range wants {
		if x := s.texts[k]; x != nil && x.id == texts[k].id {
			x.want = r
		}
	}
	keep := s.texts
	s.forget()
	for k, x := range keep {
		x.held = held{told: false, from: 0, rows: nil, total: 0, wide: 0}
		s.texts[k] = x
	}
	first.take(t, s.frame())
	s.sent, s.texts, s.trees, s.scrolls = sent, texts, trees, scrolls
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
}

func texted(ls []json.RawMessage) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = string(l)
	}
	return out
}

// until sends the session what its goroutines post, until ok or a while passes.
func until(t testing.TB, s *Session, ok func() bool) {
	t.Helper()
	end := time.After(10 * time.Second)
	for !ok() {
		select {
		case do := <-s.events:
			do()
		case <-end:
			t.Fatal("it did not come")
		}
	}
}

func has(kinds []string, k string) bool { return slices.Contains(kinds, k) }
