package markdown_test

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// newState is what the previews of an editor just started share.
func newState() *markdown.State {
	state := markdown.NewState()
	return &state
}

// testKit draws diagrams with command.
func testKit(command string) markdown.Kit { return markdown.Kit{Command: command} }

// only is the one outcome in outs, which must be a T.
func only[T markdown.Outcome](t *testing.T, outs []markdown.Outcome) T {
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
func mediaText(m *markdown.Media) string {
	var rows []string
	for _, l := range m.Lines {
		rows = append(rows, strings.TrimSpace(lineText(l)))
	}
	return strings.Join(rows, "\n")
}

func TestDiagramIsDrawnOnceAfterAWait(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	src := filepath.Join(t.TempDir(), "it's.png")
	writePNG(t, src, 400, 200)
	s, k := newState(), testKit("cp "+markdown.ShellQuote(src)+" {out}")
	blocks := []string{"A-->B"}

	wait := only[markdown.Wait](t, s.SyncDiagrams(k.Command, blocks))
	if outs := s.SyncDiagrams(k.Command, blocks); outs != nil {
		t.Fatalf("a diagram waited for must not be begun again, got %#v", outs)
	}
	if m := s.DiagramLines(k, "A-->B", 30); m.Image != nil || !dicttest.In(mediaText(m), dict.Dict.PreviewRendering) {
		t.Fatalf("while it is drawn the source and a note are shown, got %q", mediaText(m))
	}
	v := shownOver("```mermaid\nA-->B\n```\n", 30)
	v.Kit = k
	s.Fit(v)
	s.Drawn(only[markdown.Draw](t, s.Due(wait.Diagram, k.Command, blocks)).Run())
	m := s.DiagramLines(k, "A-->B", 30)
	if m.Image == nil || s.Image(m.Image.Blob) == nil {
		t.Fatalf("the diagram is not shown: %q", mediaText(m))
	}
	s.Fit(v)
	if info, _ := s.Window(v, 20); len(info.Images) != 1 || info.Images[0].Image != *m.Image {
		t.Fatalf("the preview that showed the source does not show the diagram: %+v", info.Images)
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
		wait := only[markdown.Wait](t, s.SyncDiagrams(k.Command, blocks))
		if m := s.DiagramLines(k, "A-->B", 40); m.Image != nil || !dicttest.In(mediaText(m), dict.Dict.PreviewRendering) {
			t.Fatalf("before it is drawn: %q", mediaText(m))
		}
		s.Drawn(only[markdown.Draw](t, s.Due(wait.Diagram, k.Command, blocks)).Run())
		if m := s.DiagramLines(k, "A-->B", 40); m.Image != nil || !strings.Contains(mediaText(m), "A-->B") || dicttest.In(mediaText(m), dict.Dict.PreviewRendering) {
			t.Fatalf("a drawing that cannot be read: %q", mediaText(m))
		}
	}
}

func TestDiagramThatLeftIsDropped(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const command = "true {in} {out}"
	s := newState()
	wait := only[markdown.Wait](t, s.SyncDiagrams(command, []string{"A-->B"}))
	begun := only[markdown.Draw](t, s.Due(wait.Diagram, command, []string{"A-->B"})).Run()
	if outs := s.Due(wait.Diagram, command, []string{"A-->C"}); outs != nil {
		t.Fatalf("a diagram no longer there must not be drawn, got %#v", outs)
	}
	s.Drawn(begun) // the end of a drawing begun before
	if m := s.DiagramLines(testKit(command), "A-->B", 30); !dicttest.In(mediaText(m), dict.Dict.PreviewRendering) || *markdown.PartsForTest(s).Gen != 0 {
		t.Fatalf("a dropped diagram came back: %q", mediaText(m))
	}
	only[markdown.Wait](t, s.SyncDiagrams(command, []string{"A-->B"})) // it is back in the document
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
	wait := only[markdown.Wait](t, s.SyncDiagrams(k.Command, []string{"A"}))
	s.Drawn(only[markdown.Draw](t, s.Due(wait.Diagram, k.Command, []string{"A"})).Run())
	if got := mediaText(s.DiagramLines(k, "A", 40)); !strings.Contains(got, "mermaid: first") || strings.Contains(got, "second") {
		t.Fatalf("a command that failed: %q", got)
	}
}

func TestImagesFollowTheirFiles(t *testing.T) {
	dir := t.TempDir()
	md, path := filepath.Join(dir, "x.md"), filepath.Join(dir, "a.png")
	writePNG(t, path, 40, 40)
	s := newState()

	first := only[markdown.Load](t, s.SyncImages(md, []string{"a.png", "./a.png", "https://example.com/b.png"}))
	if outs := s.SyncImages(md, []string{"a.png"}); outs != nil {
		t.Fatalf("an image being read must not be read again, got %#v", outs)
	}
	if outs := s.Loaded(first.Run()); outs != nil {
		t.Fatalf("no image was shown before, got %#v", outs)
	}
	shown := s.Image(picture.BlobFile + path)

	// the file changes twice; the end of the first read is out of date
	writePNG(t, path, 40, 400)
	stale := only[markdown.Load](t, s.SyncImages(md, []string{"a.png"})).Run()
	writePNG(t, path, 40, 4000)
	last := only[markdown.Load](t, s.SyncImages(md, []string{"a.png"})).Run()
	if outs := s.Loaded(stale); outs != nil || s.Image(picture.BlobFile+path) != shown {
		t.Fatalf("a read out of date must change nothing, got %#v", outs)
	}
	if o := only[markdown.Closed](t, s.Loaded(last)); o.ID != shown.Id || s.Image(picture.BlobFile+path) != last.Img {
		t.Fatalf("closed %d, want %d", o.ID, shown.Id)
	}

	// the image leaves the document
	gen := *markdown.PartsForTest(s).Gen
	if o := only[markdown.Closed](t, s.SyncImages(md, nil)); o.ID != last.Img.Id || s.Image(picture.BlobFile+path) != nil || *markdown.PartsForTest(s).Gen == gen {
		t.Fatalf("closed %d, want %d; left %v", o.ID, last.Img.Id, s.Image(picture.BlobFile+path))
	}
	if outs := s.Loaded(last); outs != nil {
		t.Fatalf("an image that left came back: %#v", outs)
	}
}

func TestImageThatCannotBeReadSaysWhy(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "x.md")
	s := newState()
	s.Loaded(only[markdown.Load](t, s.SyncImages(md, []string{"none.png"})).Run())
	v := shownOver("![alt](none.png)\n", 60)
	v.Buf.Path = md
	got := rowsText(s, v, 10)
	if !strings.Contains(got, "alt") || !strings.Contains(got, "none.png: ") || strings.Contains(got, dir) {
		t.Fatalf("got %q", got)
	}
}

func TestDiagramsIn(t *testing.T) {
	got := markdown.DiagramsIn(mdSample)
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
		got := markdown.DiagramsIn(src)
		if strings.Join(got, "|") != strings.Join(want, "|") || len(got) != len(want) {
			t.Errorf("%q: got %q want %q", src, got, want)
		}
	}
}

func TestImagesAreTheOnesOnALineOfTheirOwn(t *testing.T) {
	v := shownOver("![図](img/a.png)\n\n文の中の ![b](b.png) は文字のまま\n\n> ![c](c.png)\n", 40)
	if images := v.Images(v.Buf); strings.Join(images, "|") != "img/a.png|c.png" {
		t.Fatalf("images = %q", images)
	}
}

// The source of an image is a path from the file that names it; what is not a local file
// is not read.
func TestWhereAnImageIsRead(t *testing.T) {
	for src, want := range map[string]string{
		"a.png":                 "/doc/a.png",
		"../img/a%20b.png":      "/img/a b.png",
		"/abs/a.png":            "/abs/a.png",
		"https://example.com/a": "",
		"data:image/png;base64": "",
		"":                      "",
	} {
		outs := newState().SyncImages("/doc/x.md", []string{src})
		if want == "" {
			if outs != nil {
				t.Errorf("%q is read: %#v", src, outs)
			}
			continue
		}
		if got := only[markdown.Load](t, outs).Run().Path; got != want {
			t.Errorf("%q: got %q want %q", src, got, want)
		}
	}
}

const mdSample = "# 見出し\n\n段落に **太字** と `code` と [リンク](http://x)。\n\n- 項目1\n- 項目2\n  - 入れ子\n\n1. 一\n2. 二\n\n```go\nfunc main() {}\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```mermaid\ngraph TD; A-->B\n```\n"
