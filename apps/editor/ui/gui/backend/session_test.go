package backend

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	goimage "image"
	"image/png"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
)

// numbered is n lines of text.
func numbered(n int) string {
	var sb strings.Builder
	for i := range n {
		fmt.Fprintf(&sb, "line %d\n", i)
	}
	return sb.String()
}

// Whatever is typed, scrolled and pointed at, on every kind of tab, a window that
// puts the messages together shows what one that begins now is shown. What the
// window says can be far outside the text.
func TestWindowShowsWhatIsThere(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, goimage.NewRGBA(goimage.Rect(0, 0, 40, 20))); err != nil {
		t.Fatal(err)
	}
	// a folder for each case: the keys may delete a file
	made := func(t *testing.T) string {
		t.Helper()
		dir := folder(t, map[string]string{
			"a.go": "package a\n\nfunc f() {\n\tif true {\n\t\treturn\n\t}\n}\n" + strings.Repeat("// あいう\n\nvar x = 1\n", 60),
			"b.md": "# Title\n\n" + strings.Repeat("some words\n\n", 80), "d/c.txt": numbered(300), "p.png": picture.String(),
		})
		gitInit(t, dir)
		for _, f := range []struct{ name, text string }{{name: "d/c.txt", text: "changed\n" + numbered(200) + "more\n" + numbered(80)}, {name: "new.txt", text: "x\n"}} {
			if err := os.WriteFile(filepath.Join(dir, f.name), []byte(f.text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	diff := func(t *testing.T, s *Session) {
		s.apply(s.core.Diffs().Toggle)
		until(t, s, func() bool { return !*coretest.DiffParts(inside(s).Desk.Diff()).Loading })
	}
	for seed, c := range []struct {
		name, file string
		begin      func(t *testing.T, s *Session)
		texts      []string // the texts there are after begin
	}{
		{name: "code", file: "a.go", begin: nil, texts: []string{"0.text"}},
		{name: "markdown", file: "b.md", begin: nil, texts: []string{"0.text"}},
		{name: "text", file: "d/c.txt", begin: nil, texts: []string{"0.text"}},
		{name: "code in the diff mode", file: "a.go", begin: diff, texts: []string{"0.text"}},
		{name: "diff", file: "d/c.txt", begin: diff, texts: []string{"0.base", "0.text"}},
		{name: "unified diff", file: "d/c.txt", begin: func(t *testing.T, s *Session) {
			diff(t, s)
			s.apply(func() []core.Effect { return s.core.Press(core.PressSplit) })
		}, texts: []string{"0.text"}},
		{name: "image", file: "p.png", begin: nil, texts: []string{"0.text"}},
		{name: "preview", file: "b.md", begin: func(_ *testing.T, s *Session) { s.apply(s.core.Preview().Toggle) }, texts: []string{"0.preview", "0.text"}},
		{name: "full preview", file: "b.md", begin: func(_ *testing.T, s *Session) { s.core.Facts().Cur.Text().Preview().Restore(core.PreviewFull) }, texts: []string{"0.preview"}},
		{name: "panes", file: "a.go", begin: func(_ *testing.T, s *Session) {
			s.apply(s.core.TwoPanes().Split)
			press(s, "esc")
			s.apply(func() []core.Effect { inside(s).Files.Open(filepath.Join(*inside(s).Root, "p.png")); return nil })
		}, texts: []string{"0.text", "1.text"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := rand.New(rand.NewPCG(uint64(seed), 1))
			dir := made(t)
			s := newTestSession(t, dir, filepath.Join(dir, c.file))
			w := newWindow()
			w.take(t, s.frame())
			if c.begin != nil {
				c.begin(t, s)
				w.take(t, s.frame())
			}
			keys := []string{
				"j", "j", "k", "w", "x", "d", "u", "o", "i", "a", "esc", "enter", "あ", "}", "tab", "down", "up", "pgdown", "pgup", "G", "g", "e", "v", "p", "y", "/", "n", "space",
				"backspace", "left", "right",
			}
			texts := func() []string { return slices.Sorted(maps.Keys(s.texts)) }
			if got := texts(); !slices.Equal(got, c.texts) {
				t.Fatalf("the texts are %v, want %v", got, c.texts)
			}
			// anywhere is a place in the text, near its view or as far out as a number goes.
			anywhere := func() int {
				far := []int{math.MinInt, -1 << 40, -300, -1, 0, 29, 30, 301, 1 << 40, math.MaxInt}
				if n := r.IntN(3 * len(far)); n < len(far) {
					return far[n]
				}
				return r.IntN(80) - 10
			}
			point := func() (what string) {
				ts := texts()
				if len(ts) == 0 {
					return ""
				}
				key := ts[r.IntN(len(ts))]
				for _, m := range []string{
					fmt.Sprintf(`{"t":"press","key":%q,"row":%d,"col":%d,"clicks":%d}`, key, anywhere(), anywhere(), 1+r.IntN(2)),
					fmt.Sprintf(`{"t":"drag","key":%q,"row":%d,"col":%d}`, key, anywhere(), anywhere()),
					fmt.Sprintf(`{"t":"release","key":%q,"row":%d,"col":%d}`, key, anywhere(), anywhere()),
					fmt.Sprintf(`{"t":"view","key":%q,"top":%d,"left":%d}`, key, anywhere(), anywhere()),
					fmt.Sprintf(`{"t":"hold","key":%q,"from":%d,"to":%d}`, key, anywhere(), anywhere()),
					fmt.Sprintf(`{"t":"rest","key":%q,"row":%d,"col":%d}`, key, anywhere(), anywhere()),
				} {
					if r.IntN(2) == 0 {
						send(s, m)
						what += m
					}
				}
				return what
			}
			for i := range 400 {
				what := ""
				switch n := r.IntN(11); {
				case i < 60 || n == 10: // first of all on the tab of this case
					what = point()
				case n < 7:
					k := keys[r.IntN(len(keys))]
					what = "key " + k
					press(s, k)
				case n == 7:
					top := r.IntN(300)
					for _, k := range texts() {
						what = fmt.Sprint("scroll ", k, top)
						send(s, fmt.Sprintf(`{"t":"hold","key":%q,"from":%d,"to":%d}`, k, max(0, top-50), top+90), fmt.Sprintf(`{"t":"view","key":%q,"top":%d,"left":0}`, k, top))
					}
				case n == 8:
					what = "press"
					send(s, fmt.Sprintf(`{"t":"press","key":"0.text","row":%d,"col":%d,"clicks":%d}`, r.IntN(60), r.IntN(20)-2, 1+r.IntN(2)),
						fmt.Sprintf(`{"t":"drag","key":"0.text","row":%d,"col":%d}`, r.IntN(60), r.IntN(20)), `{"t":"release"}`)
				default:
					what = "node"
					send(s, fmt.Sprintf(`{"t":"node","key":"files","row":%d,"clicks":%d}`, r.IntN(6), 1+r.IntN(2)))
				}
				if s.leaving {
					t.Fatal("the editor closed")
				}
				w.take(t, s.frame())
				w.same(t, s, fmt.Sprintf("after %d, %s", i, what))
			}
		})
	}
}

func gitInit(t testing.TB, dir string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for _, args := range [][]string{{"-c", "init.defaultBranch=main", "init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "init"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

// The window keeps the scroll: what it says about it brings no scroll back, and
// the editor scrolls it only when it moves the view itself.
func TestScrollIsTheWindows(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": numbered(500)})
	s := newTestSession(t, dir, filepath.Join(dir, "a.txt"))
	w := newWindow()
	w.take(t, s.frame())
	if !has(w.kinds, "scroll") {
		t.Fatalf("the first frame does not say where the text is: %v", w.kinds)
	}
	send(s, `{"t":"hold","key":"0.text","from":0,"to":300}`)
	w.take(t, s.frame())
	if len(w.lines["0.text"]) != 300 {
		t.Fatalf("the window holds %d lines", len(w.lines["0.text"]))
	}
	for top := range 200 {
		send(s, fmt.Sprintf(`{"t":"view","key":"0.text","top":%d,"left":%d}`, top, top%7))
		if w.take(t, s.frame()); len(w.kinds) > 0 {
			t.Fatalf("scrolling to %d sends %v", top, w.kinds)
		}
	}
	press(s, "j") // the cursor is far above
	w.take(t, s.frame())
	var m schema.ScrollMsg
	if w.get(t, "scroll 0.text", &m); !has(w.kinds, "scroll") || m.Top != 0 {
		t.Errorf("a key that moves the cursor scrolls to %+v", m)
	}
	// What the window said before it had that scroll is old.
	send(s, fmt.Sprintf(`{"t":"view","key":"0.text","top":150,"left":0,"n":%d}`, m.N-1))
	if w.take(t, s.frame()); s.core.Facts().Cur.Text().Buf.ScrollRow != 0 {
		t.Error("an old place moved the text")
	}
	send(s, fmt.Sprintf(`{"t":"view","key":"0.text","top":0,"left":0,"n":%d}`, m.N))
	if w.take(t, s.frame()); has(w.kinds, "scroll") {
		t.Errorf("the place it was scrolled to sends %v", w.kinds)
	}
}

// A line typed at the top of a file sends that line, and says of the others that
// their numbers moved.
func TestAnEditSendsWhatChanged(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": numbered(1000)})
	s := newTestSession(t, dir, filepath.Join(dir, "a.txt"))
	send(s, `{"t":"hold","key":"0.text","from":0,"to":500}`)
	w := newWindow()
	s.frame()
	s.forget()
	s.frame()
	press(s, "O")
	b := s.frame()
	if len(b) > 2500 {
		t.Errorf("a new line sends %d bytes:\n%s", len(b), b)
	}
	w.lines["0.text"] = nil
	var m schema.LinesMsg
	for l := range strings.Lines(string(b)) {
		if strings.HasPrefix(l, `{"t":"lines"`) {
			if err := json.Unmarshal([]byte(l), &m); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(m.Parts) != 2 || len(m.Parts[0].Lines) != 1 || m.Parts[1].Row != 0 || m.Parts[1].Shift != 1 || m.Total != 1002 {
		t.Errorf("parts = %+v of %d", m.Parts, m.Total)
	}
}

// The rows the window asked for stay with it while it is at them, also when the
// text grows past them, and go when the view leaves them or the text is another.
func TestHeldRowsStay(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": numbered(500), "b.txt": numbered(500)})
	s := newTestSession(t, dir, filepath.Join(dir, "a.txt"))
	w := newWindow()
	w.take(t, s.frame())
	holds := func(what string, from, to int) {
		t.Helper()
		w.take(t, s.frame())
		if got := w.from["0.text"]; got != from || got+len(w.lines["0.text"]) != to {
			t.Errorf("%s: the window holds %d to %d, want %d to %d", what, got, got+len(w.lines["0.text"]), from, to)
		}
		w.same(t, s, what)
	}
	press(s, "G")
	w.take(t, s.frame())
	send(s, `{"t":"hold","key":"0.text","from":0,"to":500}`)
	holds("at the end", 0, 501)
	press(s, "o")
	b := s.frame()
	if len(b) > 2500 {
		t.Errorf("a new line at the end sends %d bytes", len(b))
	}
	w.take(t, b)
	for range 40 { // a whole view of new lines
		press(s, "enter")
		w.take(t, s.frame())
	}
	holds("after 41 new lines", 0, 542)
	send(s, `{"t":"hold","key":"0.text","from":100,"to":200}`, `{"t":"view","key":"0.text","top":90,"left":0}`)
	holds("sticking out above", 60, 200)
	send(s, `{"t":"view","key":"0.text","top":180,"left":0}`)
	holds("sticking out below", 60, 240)
	send(s, `{"t":"view","key":"0.text","top":400,"left":0}`)
	holds("far away", 370, 460)
	send(s, `{"t":"hold","key":"0.text","from":300,"to":300}`)
	holds("nothing asked for", 370, 460)
	send(s, `{"t":"hold","key":"0.text","from":0,"to":500}`)
	press(s, "esc")
	w.take(t, s.frame())
	s.apply(func() []core.Effect { inside(s).Files.Open(filepath.Join(dir, "b.txt")); return nil })
	holds("another text", 0, 60)
}

// However far a view goes on, no more than maxHold rows are held.
func TestHeldRowsAreNotMoreThanMaxHold(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": numbered(2 * maxHold)})
	s := newTestSession(t, dir, filepath.Join(dir, "a.txt"))
	s.frame()
	for _, c := range []struct {
		top  int
		want core.RowRange
	}{
		{top: maxHold - 10, want: core.RowRange{From: 50, To: maxHold + 50}},
		{top: 45, want: core.RowRange{From: 15, To: maxHold + 15}},
	} {
		if c.top > maxHold/2 {
			send(s, `{"t":"hold","key":"0.text","from":0,"to":9000}`)
		}
		send(s, fmt.Sprintf(`{"t":"view","key":"0.text","top":%d,"left":0}`, c.top))
		s.frame()
		if got := s.texts["0.text"].want; got != c.want {
			t.Errorf("with the view at %d, %v are held, want %v", c.top, got, c.want)
		}
	}
}

// Closing the pane asks about a file that is not saved. However often it is asked
// again, only the answer in the editor closes it, and the window hears each time
// that the editor is there.
func TestCloseAsks(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": "a\n"})
	s := newTestSession(t, dir, filepath.Join(dir, "a.txt"))
	press(s, "i", "x", "esc")
	w := newWindow()
	ask := func() {
		t.Helper()
		for i := range 3 {
			send(s, `{"t":"close"}`)
			f := s.frame()
			if s.leaving || !strings.Contains(string(f), `{"t":"asking"}`) {
				t.Fatalf("close number %d: leaving %v, frame %s", i+1, s.leaving, f)
			}
			w.take(t, f)
		}
		if p := string(w.last["popups"]); !strings.Contains(p, "nsaved") || !strings.Contains(p, `"key":"y"`) {
			t.Fatalf("popups %s", p)
		}
	}
	s.frame()
	ask()
	press(s, "n")
	if s.leaving || s.core.Facts().Cur.Text() == nil {
		t.Fatal("n closes it")
	}
	ask()
	if press(s, "y"); !s.leaving {
		t.Error("y does not close it")
	}
}

// Serve talks over a pipe from the first message to the end of the program.
func TestServe(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": "a\n"})
	in, window := io.Pipe()
	shown, out := io.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- Serve(func(p core.Port) (*core.State, error) { return core.New(p, dir, filepath.Join(dir, "a.txt"), build()) }, in, out, noHost())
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
	err := Serve(func(p core.Port) (*core.State, error) { return core.New(p, dir, "", build()) }, strings.NewReader(`{"t":"attach"}`), io.Discard, noHost())
	if err != nil {
		t.Error(err)
	}
	bad := errors.New("bad settings")
	if err := Serve(func(core.Port) (*core.State, error) { return nil, bad }, strings.NewReader(""), io.Discard, noHost()); !errors.Is(err, bad) {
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
	if err := Serve(func(p core.Port) (*core.State, error) { return core.New(p, dir, "", build()) }, in, &w, host); err != nil {
		t.Fatal(err)
	}
	if !w.done.Load() {
		t.Error("Serve returned while a frame was being written")
	}
}

// A key in a long file, from the message to the bytes of the frame.
func BenchmarkTyping(b *testing.B) {
	var text strings.Builder
	text.WriteString("package a\n")
	for i := range 3300 {
		fmt.Fprintf(&text, "\nfunc f%d(a, b int) string {\n\treturn fmt.Sprint(a, b, \"some words\", %d)\n}", i, i)
	}
	dir := folder(b, map[string]string{"a.go": text.String()})
	s := newTestSession(b, dir, filepath.Join(dir, "a.go"))
	until(b, s, func() bool { return s.core.Facts().Cur.Text().Syntax().Colors(s.core.Facts().Cur.Text().Buf) != nil })
	press(s, "4", "0", "0", "0", "G", "i")
	s.frame()
	send(s, `{"t":"hold","key":"0.text","from":3800,"to":4200}`)
	s.frame()
	n, frames := 0, time.Duration(0)
	for i := 0; b.Loop(); i++ {
		press(s, string(rune('a'+i%26)))
		start := time.Now()
		n += len(s.frame())
		frames += time.Since(start)
		for len(s.events) > 0 {
			(<-s.events)()
		}
	}
	b.ReportMetric(float64(n)/float64(b.N), "bytes/key")
	b.ReportMetric(float64(frames.Microseconds())/float64(b.N), "us/frame")
}

// The first screen is laid out for the width, so a narrower window has nothing
// of it to scroll to.
func TestFirstScreenFits(t *testing.T) {
	s := newTestSession(t, folder(t, map[string]string{"a.txt": "x\n"}), "")
	w := newWindow()
	w.take(t, s.frame())
	send(s, `{"t":"size","cols":60,"rows":40,"main":{"cols":35,"rows":30},"side":{"cols":24,"rows":36},"borders":{}}`)
	w.take(t, s.frame())
	var m schema.LinesMsg
	w.get(t, "lines 0.text", &m)
	if m.Wide > 35 {
		t.Errorf("wide = %d in a pane of 35 cells", m.Wide)
	}
}

// While the window asks by itself about discarding the changes, they are not
// saved: a window that opens again asks nothing.
func TestDiscardAsked(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": "a\n"})
	file := filepath.Join(dir, "a.txt")
	for _, end := range []string{`{"t":"discardAsked","on":false}`, `{"t":"attach"}`} {
		s := newTestSession(t, dir, file)
		inside(s).Cfg.Editor.AutoSaveDelay = time.Millisecond
		saved := func(within time.Duration) bool {
			over := time.After(within)
			for s.core.Facts().Unsaved {
				select {
				case do := <-s.events:
					do()
				case <-over:
					return false
				}
			}
			return true
		}
		send(s, `{"t":"discardAsked","on":true}`)
		press(s, "i", "x", "esc")
		if saved(100 * time.Millisecond) {
			t.Error("saved while the window asks")
		}
		if send(s, end); !saved(10 * time.Second) {
			t.Errorf("not saved after %s", end)
		}
	}
}

// inside is the parts of the core of s, which a test sets and looks at.
func inside(s *Session) coretest.Parts { return coretest.Inside(s.core) }
