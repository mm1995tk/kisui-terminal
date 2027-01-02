package backend_test

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli/ctlclient"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/start"
)

// running is an App that runs in this process, with its window.
type running struct {
	t     *testing.T
	in    *io.PipeWriter
	lines chan string // what it writes
	code  chan int
}

func runApp(t *testing.T, dir string) *running { return runAfter(t, nil, dir) }

// runAfter is runApp for one that takes the place of the App that left left.
func runAfter(t *testing.T, left []byte, dir string) *running {
	t.Helper()
	t.Cleanup(forgetEditors)
	in, window := io.Pipe()
	shown, out := io.Pipe()
	started := running{t: t, in: window, lines: make(chan string, 10000), code: make(chan int, 1)}
	r := &started
	go func() {
		lines := backend.Lines{
			Unsaved: func(on bool) []byte { return fmt.Appendf(nil, "unsaved %v\n", on) },
			Again:   func(left []byte) []byte { return fmt.Appendf(nil, "again %s\n", left) },
		}
		r.code <- backend.Run(start.Folder{Dir: dir}, left, in, out, os.Stderr, lines)
		in.Close()
		out.Close()
	}()
	go func() {
		for s := bufio.NewReader(shown); ; {
			l, err := s.ReadString('\n')
			if err != nil {
				close(r.lines)
				return
			}
			r.lines <- strings.TrimSuffix(l, "\n")
		}
	}()
	return r
}

func (r *running) say(l string) {
	r.t.Helper()
	if _, err := io.WriteString(r.in, l+"\n"); err != nil {
		r.t.Fatal(err)
	}
}

// line waits for a line that begins with prefix.
func (r *running) line(prefix string) string {
	r.t.Helper()
	end := time.After(10 * time.Second)
	for {
		select {
		case l, ok := <-r.lines:
			if !ok {
				r.t.Fatalf("it ended before it said %s", prefix)
			}
			if strings.HasPrefix(l, prefix) {
				return l
			}
		case <-end:
			r.t.Fatalf("it did not say %s", prefix)
		}
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%s did not come", what)
		}
	}
}

// The shj commands in the terminals of the workspace reach the editor in a pane,
// and it says what closing its pane would lose.
func TestReach(t *testing.T) {
	runtime, err := os.MkdirTemp("", "r") // short: the path of a socket is limited
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(runtime) })
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	t.Setenv(backend.EnvWorkspace, "w1")
	for _, k := range append(core.IDEEnvKeys(), core.EnvSocket) {
		t.Setenv(k, "")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("words\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := runApp(t, dir)
	r.say(`{"t":"size","cols":100,"rows":30,"main":{"cols":80,"rows":25},"side":{"cols":19,"rows":28},"borders":{}}`)
	r.say(`{"t":"attach"}`)
	r.line(`{"t":"hello"`)
	sockets, err := core.SocketDir("", false)
	if err != nil {
		t.Fatal(err)
	}
	link := core.GUILinkPath(sockets, "w1")
	to := func() string { to, _ := os.Readlink(link); return to }
	socket := filepath.Join(sockets, fmt.Sprintf("%d.sock", os.Getpid()))
	if to() != socket {
		t.Fatalf("the link of the workspace is to %q, want %q", to(), socket)
	}

	// Another editor takes the link. It keeps it while it runs, until the keys
	// bring it back.
	const other = "other.sock"
	ln, err := net.Listen("unix", filepath.Join(sockets, other))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	taken := func() {
		t.Helper()
		if err := errors.Join(os.Remove(link), os.Symlink(filepath.Join(sockets, other), link)); err != nil {
			t.Fatal(err)
		}
	}
	taken()
	time.Sleep(time.Second + time.Second/2)
	if to() == socket {
		t.Fatal("the link of an editor that runs was taken without the keys")
	}
	r.say(`{"t":"focus","on":true}`)
	eventually(t, "the link", func() bool { return to() == socket })

	// It comes back without the keys when the other editor has ended, with its
	// link or without having removed it.
	if err := os.RemoveAll(filepath.Dir(link)); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the link that was removed", func() bool { return to() == socket })
	taken()
	ln.Close()
	eventually(t, "the link to an editor that has ended", func() bool { return to() == socket })

	shj := ctlclient.Target{Workspace: "w1", Otherwise: ctlclient.Only{}}
	exec := func(line string) {
		t.Helper()
		if _, err := ctlclient.Exec(shj, line); err != nil {
			t.Fatalf("shj exec %s: %v", line, err)
		}
	}
	if _, err := ctlclient.Point(shj, filepath.Join(dir, "a.txt"), "1", "here it is"); err != nil {
		t.Fatal(err)
	}
	r.line(`{"t":"title","path":"a.txt"`)

	// The terminal beside it is given the way to it.
	exec("sh")
	var m struct {
		Do  string   `json:"do"`
		Env []string `json:"env"`
	}
	if err := json.Unmarshal([]byte(r.line(`{"t":"terminal"`)), &m); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(m.Env, core.EnvSocket+"="+socket) || len(m.Env) != 1+len(core.IDEEnvKeys()) {
		t.Errorf("the environment of the terminal: %+v", m)
	}

	r.say(`{"t":"press","key":"0.text","row":0,"col":0,"clicks":1}`)
	r.say(`{"t":"key","press":{"code":"i","text":"i"}}`)
	r.say(`{"t":"key","press":{"code":"x","text":"x"}}`)
	r.line("unsaved true")
	r.say(`{"t":"key","press":{"code":"esc"}}`)
	exec("w")
	r.line("unsaved false")

	r.in.Close()
	if code := <-r.code; code != 0 {
		t.Errorf("exit code %d", code)
	}
	for _, p := range []string{link, socket} {
		if _, err := os.Lstat(p); err == nil {
			t.Errorf("%s is still there", p)
		}
	}
}

// Space q r: the App ends with a line that asks to start it again, and the one
// that takes its place has the same files open. With changes that are not saved
// it says so and goes on.
func TestRestart(t *testing.T) {
	dir := t.TempDir()
	var long strings.Builder
	for i := range 200 {
		fmt.Fprintf(&long, "line %d\n", i)
	}
	for name, text := range map[string]string{"a.txt": long.String(), "b.txt": "words of b\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const attach = `{"t":"size","cols":100,"rows":30,"main":{"cols":80,"rows":25},"side":{"cols":19,"rows":28},"borders":{}}` + "\n" + `{"t":"attach"}`
	key := func(r *running, keys ...string) {
		for _, k := range keys {
			r.say(fmt.Sprintf(`{"t":"key","press":{"code":%q,"text":%q}}`, k, k))
		}
	}
	a := runApp(t, dir)
	a.say(attach)
	a.line(`{"t":"nodes"`)
	key(a, "j")
	a.say(`{"t":"key","press":{"code":"enter"}}`)
	a.line(`{"t":"title","path":"b.txt"`)
	key(a, "i", "x")
	a.line("unsaved true")
	a.say(`{"t":"key","press":{"code":"esc"}}`)
	key(a, " ", "q", "r")
	a.line(`{"t":"foot","bars":[{"left":[{"s":" NOR ","fg":"cursor.fg","bg":"mode.normal","b":true},{"s":"    1 files have unsaved changes`)
	key(a, " ", "b", "s")
	a.line("unsaved false")
	key(a, " ", "q", "r")
	left := strings.TrimPrefix(a.line("again "), "again ")
	if code := <-a.code; code != 0 {
		t.Errorf("exit code %d", code)
	}

	b := runAfter(t, []byte(left+"\n"), dir)
	b.say(attach)
	b.line(`{"t":"title","path":"b.txt"`)
	if l := b.line(`{"t":"lines"`); !strings.Contains(l, "xwords of b") {
		t.Errorf("the text after the restart: %s", l)
	}
	b.in.Close()
	<-b.code
}
