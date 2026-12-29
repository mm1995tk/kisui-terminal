package markdown

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// newState is what the previews of an editor just started share.
func newState() *State {
	state := State{
		Mermaid: nil,
		Images:  nil,
		Gen:     0,
		Sel: Sel{
			On:       false,
			Dragging: false,
			A:        TextPos{Row: 0, Col: 0},
			B:        TextPos{Row: 0, Col: 0},
			of:       nil,
			w:        0,
			ver:      0,
			gen:      0,
			details:  0,
		},
	}
	return &state
}

// testKit draws diagrams with command.
func testKit(command string) Kit { return Kit{Command: command} }

// only is the one outcome in outs, which must be a T.
func only[T Outcome](t *testing.T, outs []Outcome) T {
	t.Helper()
	if len(outs) == 1 {
		if o, ok := outs[0].(T); ok {
			return o
		}
	}
	t.Fatalf("got %#v", outs)
	panic("unreachable")
}

// writePNG writes a w x h image to path.
func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
}

// mediaText is what the rows of m say.
func mediaText(m *Media) string {
	var rows []string
	for _, l := range m.Lines {
		rows = append(rows, strings.TrimSpace(linePlain(l)))
	}
	return strings.Join(rows, "\n")
}

func TestDiagramIsDrawnOnceAfterAWait(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	src := filepath.Join(t.TempDir(), "it's.png")
	writePNG(t, src, 400, 200)
	s, k := newState(), testKit("cp "+ShellQuote(src)+" {out}")
	blocks := []string{"A-->B"}

	wait := only[Wait](t, s.SyncDiagrams(k.Command, blocks))
	if outs := s.SyncDiagrams(k.Command, blocks); outs != nil {
		t.Fatalf("a diagram waited for must not be begun again, got %#v", outs)
	}
	if m := s.DiagramLines(k, "A-->B", 30); m.Image != nil || !dicttest.In(mediaText(m), dict.Dict.PreviewRendering) {
		t.Fatalf("while it is drawn the source and a note are shown, got %q", mediaText(m))
	}
	gen := s.Gen
	s.Drawn(only[Draw](t, s.Due(wait.Diagram, k.Command, blocks)).Run())
	m := s.DiagramLines(k, "A-->B", 30)
	if m.Image == nil || s.Image(m.Image.Blob) == nil || s.Gen == gen {
		t.Fatalf("the diagram is not shown: %q, gen %d", mediaText(m), s.Gen)
	}

	// another editor finds the file, and needs no command for it
	s = newState()
	if outs := s.SyncDiagrams(k.Command, blocks); outs != nil || s.DiagramLines(k, "A-->B", 30).Image == nil {
		t.Fatalf("a diagram drawn before must be shown at once, got %#v", outs)
	}
}

// A drawing that cannot be read says so, and the editor started next draws it
// again.
func TestDrawingThatCannotBeRead(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	k, blocks := testKit("echo broken > {out}"), []string{"A-->B"}
	for range 2 {
		s := newState()
		wait := only[Wait](t, s.SyncDiagrams(k.Command, blocks))
		if m := s.DiagramLines(k, "A-->B", 40); m.Image != nil || !dicttest.In(mediaText(m), dict.Dict.PreviewRendering) {
			t.Fatalf("before it is drawn: %q", mediaText(m))
		}
		s.Drawn(only[Draw](t, s.Due(wait.Diagram, k.Command, blocks)).Run())
		if m := s.DiagramLines(k, "A-->B", 40); m.Image != nil || !strings.Contains(mediaText(m), "A-->B") || dicttest.In(mediaText(m), dict.Dict.PreviewRendering) {
			t.Fatalf("a drawing that cannot be read: %q", mediaText(m))
		}
	}
}

func TestDiagramThatLeftIsDropped(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const command = "true {in} {out}"
	s := newState()
	wait := only[Wait](t, s.SyncDiagrams(command, []string{"A-->B"}))
	if outs := s.Due(wait.Diagram, command, []string{"A-->C"}); outs != nil {
		t.Fatalf("a diagram no longer there must not be drawn, got %#v", outs)
	}
	s.Drawn(DiagramDone{key: wait.Diagram.Key, png: "", Err: nil}) // the end of a drawing begun before
	if len(s.Mermaid) != 0 || s.Gen != 0 {
		t.Fatalf("a dropped diagram came back: %v, gen %d", s.Mermaid, s.Gen)
	}
	only[Wait](t, s.SyncDiagrams(command, []string{"A-->B"})) // it is back in the document
}

func TestDiagramThatCannotBeDrawnSaysWhy(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	s, k := newState(), testKit(" ")
	if outs := s.SyncDiagrams(k.Command, []string{"A"}); outs != nil {
		t.Fatalf("no command: got %#v", outs)
	}
	if got := mediaText(s.DiagramLines(k, "A", 200)); !dicttest.In(got, dict.Dict.PreviewNoMermaid) {
		t.Fatalf("no command: %q", got)
	}

	s, k = newState(), testKit("echo first; echo second; exit 1")
	wait := only[Wait](t, s.SyncDiagrams(k.Command, []string{"A"}))
	s.Drawn(only[Draw](t, s.Due(wait.Diagram, k.Command, []string{"A"})).Run())
	if got := mediaText(s.DiagramLines(k, "A", 40)); !strings.Contains(got, "mermaid: first") || strings.Contains(got, "second") {
		t.Fatalf("a command that failed: %q", got)
	}
}

func TestImagesFollowTheirFiles(t *testing.T) {
	dir := t.TempDir()
	md, path := filepath.Join(dir, "x.md"), filepath.Join(dir, "a.png")
	writePNG(t, path, 40, 40)
	s := newState()

	first := only[Load](t, s.SyncImages(md, []string{"a.png", "./a.png", "https://example.com/b.png"}))
	if outs := s.SyncImages(md, []string{"a.png"}); outs != nil {
		t.Fatalf("an image being read must not be read again, got %#v", outs)
	}
	if outs := s.Loaded(first.Run()); outs != nil {
		t.Fatalf("no image was shown before, got %#v", outs)
	}
	shown := s.Images[path].Img

	// the file changes twice; the end of the first read is out of date
	writePNG(t, path, 40, 400)
	stale := only[Load](t, s.SyncImages(md, []string{"a.png"})).Run()
	writePNG(t, path, 40, 4000)
	last := only[Load](t, s.SyncImages(md, []string{"a.png"})).Run()
	if outs := s.Loaded(stale); outs != nil || s.Images[path].Img != shown {
		t.Fatalf("a read out of date must change nothing, got %#v", outs)
	}
	if o := only[Closed](t, s.Loaded(last)); o.ID != shown.Id || s.Images[path].Img != last.Img {
		t.Fatalf("closed %d, want %d", o.ID, shown.Id)
	}

	// the image leaves the document
	gen := s.Gen
	if o := only[Closed](t, s.SyncImages(md, nil)); o.ID != last.Img.Id || len(s.Images) != 0 || s.Gen == gen {
		t.Fatalf("closed %d, want %d; left %v", o.ID, last.Img.Id, s.Images)
	}
	if outs := s.Loaded(last); outs != nil {
		t.Fatalf("an image that left came back: %#v", outs)
	}
}

func TestImageThatCannotBeReadSaysWhy(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "x.md")
	s := newState()
	s.Loaded(only[Load](t, s.SyncImages(md, []string{"none.png"})).Run())
	got := mediaText(s.imageLines(testKit(""), md)("alt", "none.png", 60))
	if !strings.Contains(got, "alt") || !strings.Contains(got, "none.png: ") || strings.Contains(got, dir) {
		t.Fatalf("got %q", got)
	}
}

func TestDiagramsIn(t *testing.T) {
	got := DiagramsIn(mdSample)
	if len(got) != 1 || got[0] != "graph TD; A-->B" {
		t.Fatalf("got %q", got)
	}
}

func TestDiagramsInMatchRenderer(t *testing.T) {
	cases := map[string][]string{
		"```mermaid\nA-->B\n```\n```mermaid\nC-->D\n```\n": {"A-->B", "C-->D"},
		"```mermaid\n```\n":              {""},
		"```mermaid\nA-->B":              {"A-->B"},
		"> ```mermaid\n> A-->B\n> ```\n": {"A-->B"},
	}
	for src, want := range cases {
		got := DiagramsIn(src)
		if strings.Join(got, "|") != strings.Join(want, "|") || len(got) != len(want) {
			t.Errorf("%q: got %q want %q", src, got, want)
		}
	}
}

func TestSourcesFindsSoleImages(t *testing.T) {
	src := "![図](img/a.png)\n\n文の中の ![b](b.png) は文字のまま\n\n> ![c](c.png)\n"
	_, images := sources(src)
	if strings.Join(images, "|") != "img/a.png|c.png" {
		t.Fatalf("images = %q", images)
	}
}

func TestImagePath(t *testing.T) {
	cases := map[string]string{
		"a.png":                 "/doc/a.png",
		"../img/a%20b.png":      "/img/a b.png",
		"/abs/a.png":            "/abs/a.png",
		"https://example.com/a": "",
		"data:image/png;base64": "",
		"":                      "",
	}
	for src, want := range cases {
		if got := imagePath("/doc/x.md", src); got != want {
			t.Errorf("%q: got %q want %q", src, got, want)
		}
	}
}

const mdSample = "# 見出し\n\n段落に **太字** と `code` と [リンク](http://x)。\n\n- 項目1\n- 項目2\n  - 入れ子\n\n1. 一\n2. 二\n\n```go\nfunc main() {}\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```mermaid\ngraph TD; A-->B\n```\n"
