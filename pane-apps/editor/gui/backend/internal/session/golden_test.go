package session_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
)

// testdata is the folder of the scenes, where the tests of the window read them too.
var testdata = filepath.Join("..", "..", "testdata")

var update = flag.Bool("update", false, "write testdata again")

// scene records what a window and a session say to each other, for the tests of
// the window (gui/frontend/features reads testdata too).
type scene struct {
	t   *testing.T
	s   *editor
	dir string
	log bytes.Buffer
}

// said is a line of testdata: a message, and who says it.
type said struct {
	From    string          `json:"from"` // window, shj
	Message json.RawMessage `json:"message"`
}

func (sc *scene) record(from string, m []byte) {
	// The folder of the test is /work in testdata.
	const work = "/work"
	typed := regexp.MustCompile(`"text":"` + regexp.QuoteMeta(sc.dir) + `[^"]*","cursor":\d+`)
	m = typed.ReplaceAllFunc(bytes.TrimSpace(m), func(b []byte) []byte { // a caret after the folder moves with its length
		at := bytes.LastIndexByte(b, ':') + 1
		cursor, _ := strconv.Atoi(string(b[at:]))
		return strconv.AppendInt(bytes.Clone(b[:at]), int64(cursor-len(sc.dir)+len(work)), 10)
	})
	m = bytes.ReplaceAll(m, []byte(sc.dir), []byte(work))
	b, err := json.Marshal(said{From: from, Message: m})
	if err != nil {
		sc.t.Fatal(err)
	}
	sc.log.Write(append(b, '\n'))
}

// say sends the messages of the window, and records the frame after them.
func (sc *scene) say(messages ...string) {
	for _, m := range messages {
		sc.record("window", []byte(m))
		send(sc.s, strings.ReplaceAll(m, "/work", sc.dir))
	}
	sc.frame()
}

func (sc *scene) keys(keys ...string) {
	for _, k := range keys {
		text := k
		if _, named := core.KeyNamed(k); named {
			text = ""
		}
		b, err := json.Marshal(struct {
			T     string          `json:"t"`
			Press schema.KeyPress `json:"press"`
		}{T: "key", Press: schema.KeyPress{Code: k, Shifted: "", Base: "", Text: text, Mods: []string{}, Repeat: false}})
		if err != nil {
			sc.t.Fatal(err)
		}
		sc.say(string(b))
	}
}

func (sc *scene) frame() {
	for l := range strings.Lines(string(sc.s.Frame())) {
		if !strings.HasPrefix(l, `{"t":"colors"`) { // of the theme: they only add to the files
			sc.record("shj", []byte(l))
		}
	}
}

// wait lets what runs beside the session come back, until ok and until no more
// does (the colors of the text, among others), and records the frame after it.
func (sc *scene) wait(ok func() bool) {
	until(sc.t, sc.s, ok)
	for quiet := false; !quiet; {
		select {
		case do := <-sc.s.Events():
			do()
		case <-time.After(300 * time.Millisecond):
			quiet = true
		}
	}
	sc.frame()
}

const sample = "package main\n\nfunc main() {\n\tprintln(\"あいう\")\n\tfor i := range 3 {\n\t\tprintln(i)\n\t}\n}\n"

func TestScenes(t *testing.T) {
	files := map[string]string{"a.txt": sample, "b.md": "# Title\n\nSome **bold** words and a [link](https://example.com).\n\n- one\n- two\n\n```go\nx := 1\n```\n", "d/c.txt": "c\n"}
	for _, c := range []struct {
		name, file string
		git        bool
		run        func(sc *scene)
	}{
		{name: "editing", file: "a.txt", git: false, run: func(sc *scene) {
			sc.keys("j", "j", "w", "o")
			sc.say(`{"t":"text","text":"日本"}`, `{"t":"paste","text":"\tx\ny"}`)
			sc.keys("esc", "u")
			sc.say(`{"t":"press","key":"0.text","row":0,"col":2,"clicks":1}`, `{"t":"drag","key":"0.text","row":3,"col":14}`, `{"t":"release","key":"0.text","row":3,"col":14}`)
			sc.say(`{"t":"hold","key":"0.text","from":2,"to":5}`)
			sc.say(`{"t":"close"}`)
		}},
		{name: "split", file: "a.txt", git: false, run: func(sc *scene) {
			sc.s.apply(sc.s.core.TwoPanes().Split)
			sc.keys("esc")
			sc.say(`{"t":"node","key":"files","row":2,"clicks":2}`)
			sc.say(`{"t":"press","key":"0.text","row":2,"col":3,"clicks":2}`)
		}},
		{name: "diff", file: "a.txt", git: true, run: func(sc *scene) {
			press(sc.s, "space", "g", "h")
			sc.wait(func() bool { return !*coretest.DiffParts(inside(sc.s).Desk.Diff()).Loading })
			sc.say(`{"t":"node","key":"changes","row":0,"clicks":2}`)
			sc.say(`{"t":"press","key":"0.base","row":2,"col":3,"clicks":1}`)
			sc.say(`{"t":"do","do":"diff-split"}`)
		}},
		{name: "tree", file: "", git: false, run: func(sc *scene) {
			sc.keys("j", "k")
			sc.say(`{"t":"node","key":"files","row":0,"clicks":1}`)
			sc.keys("?", "?")
			sc.say(`{"t":"nodeDo","key":"files","row":0,"id":"d","do":"rename"}`)
			sc.keys("esc", "space", "e")
		}},
		{name: "completion", file: "a.txt", git: false, run: func(sc *scene) {
			sc.keys("o", "p", "r")
			b := sc.s.core.Facts().Cur.Text().Buf
			item := func(label, detail string, kind int) core.CompletionItem {
				return core.CompletionItem{
					Label: label, Detail: detail, Kind: kind, InsertText: "", FilterText: "", SortText: "", TextEdit: nil, InsertTextFormat: 0,
				}
			}
			sc.s.Update(coretest.Completed(b, core.Pos{Row: b.Cur.Row, Col: 0}, []core.CompletionItem{
				item("print", "func(args ...Type)", 3), item("println", "func(args ...Type)", 3), item("protocol", "", 6),
			}))
			sc.frame()
			sc.keys("down", "enter")
		}},
		{name: "hover", file: "a.txt", git: false, run: func(sc *scene) {
			sc.s.Update(coretest.Hovered("```go\nfunc main()\n```\n\nThe entry of the program.\n\n[docs](https://example.com)", sc.s.core.Facts().Cur.Text().Buf))
			sc.frame()
			sc.say(`{"t":"press","name":"hover","row":1,"col":0,"clicks":1}`, `{"t":"drag","name":"hover","row":1,"col":3}`)
			sc.say(`{"t":"release","name":"hover","row":1,"col":3}`)
			sc.say(`{"t":"dismiss","name":"hover"}`)
		}},
		{name: "palette", file: "a.txt", git: false, run: func(sc *scene) {
			sc.s.apply(func() []core.Effect { return inside(sc.s).Pal.Show(*inside(sc.s).Root, "") })
			sc.frame()
			sc.keys("c", "enter")
		}},
		{name: "yanks", file: "a.txt", git: false, run: func(sc *scene) {
			sc.keys("w", "y", "x", "y", "space", "r", "down", "enter")
		}},
		{name: "search", file: "a.txt", git: false, run: func(sc *scene) {
			press(sc.s, "space", "/", "p", "r", "i", "n", "t", "l", "n")
			sc.wait(func() bool { return len(inside(sc.s).Search.Res().Hits) > 0 })
			sc.say(`{"t":"popupScroll","name":"search","by":1}`)
			sc.say(`{"t":"dismiss","name":"search"}`)
		}},
		{name: "find", file: "a.txt", git: false, run: func(sc *scene) {
			sc.keys("/", "p", "r")
			// the next match, and the case told apart, with the pointer
			sc.say(`{"t":"item","name":"find","list":2,"row":0,"clicks":1}`)
			sc.say(`{"t":"item","name":"find","list":0,"row":0,"clicks":1}`)
			sc.say(`{"t":"dismiss","name":"find"}`)
			sc.keys("n", "esc")
		}},
		{name: "preview", file: "b.md", git: false, run: func(sc *scene) {
			sc.s.apply(sc.s.core.Preview().Toggle)
			sc.frame()
			sc.say(`{"t":"press","key":"0.preview","row":2,"col":0,"clicks":1}`, `{"t":"drag","key":"0.preview","row":2,"col":4}`)
			sc.say(`{"t":"release","key":"0.preview","row":2,"col":4}`)
			sc.s.apply(sc.s.core.Preview().Toggle)
			sc.frame()
		}},
		{name: "resize", file: "a.txt", git: false, run: func(sc *scene) {
			sc.s.apply(sc.s.core.Regions().StartResize)
			sc.keys("l", "=", "esc")
			sc.s.apply(func() []core.Effect { inside(sc.s).Stage.ToggleTerm(); return nil })
			sc.frame()
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := folder(t, files)
			if c.git {
				gitInit(t, dir)
				text := strings.Replace(sample, "range 3", "range 4", 1) + "// end\n"
				if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			file := c.file
			if file != "" {
				file = filepath.Join(dir, file)
			}
			sc := scene{t: t, s: newTestSession(t, dir, file), dir: dir, log: bytes.Buffer{}}
			sc.frame()
			c.run(&sc)
			golden := filepath.Join(testdata, c.name+".jsonl")
			if *update {
				if err := os.MkdirAll(testdata, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, sc.log.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (create it with -update)", err)
			}
			got, was := strings.Split(sc.log.String(), "\n"), strings.Split(string(want), "\n")
			for i := range max(len(got), len(was)) {
				g, w := "", ""
				if i < len(got) {
					g = got[i]
				}
				if i < len(was) {
					w = was[i]
				}
				if g != w {
					t.Fatalf("line %d of %s differs (rewrite with -update if intended)\ngot  %s\nwant %s", i+1, golden, g, w)
				}
			}
		})
	}
}
