package tui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
)

// diagramOf is the diagram that effs (Preview.Sync's) wait to draw.
func diagramOf(t *testing.T, effs []core.Effect) core.MermaidStartMsg {
	t.Helper()
	for _, e := range effs {
		if wait, ok := e.(core.StartTimer); ok {
			if d, ok := wait.Fire.(core.MermaidStartMsg); ok {
				return d
			}
		}
	}
	t.Fatalf("expected a scheduled render, got %#v", effs)
	panic("unreachable")
}

func TestMermaidRenderWithExternalCommand(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	src := filepath.Join(t.TempDir(), "fixture.png")
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	f, _ := os.Create(src)
	png.Encode(f, img)
	f.Close()

	b := core.NewBuffer()
	b.Insert("# t\n\n```mermaid\ngraph TD; A-->B\n```\n")
	b.Path = "x.md"
	config2 := core.Config{
		Editor: core.ConfigEditor{
			MermaidCommand: "cp '" + src + "' {out}",
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      core.ConfigKeys{Normal: nil, Insert: nil, Select: nil},
		Search:    core.ConfigSearch{Exclude: nil, Include: nil},
		PR:        core.ConfigPR{Hosts: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	cfg := &config2
	a := appWithTabs(t, cfg, core.NewTab(b))
	inside(a).Desk.All()[0].Preview().Restore(core.PreviewSplit)

	start := diagramOf(t, a.core.PreviewMedia().Sync())
	code := start.Code
	if got := a.testMedia(inside(a).Panes.Previews.Diagram(code, 30), 30); !strings.Contains(ansi.Strip(strings.Join(got, "\n")), "描画中") {
		t.Fatalf("pending placeholder expected: %q", got)
	}
	msg := cmdOf(a, a.core.PreviewMedia().StartDiagram(start))()
	done, ok := msg.(core.MermaidDoneMsg)
	if !ok || done.Err != nil {
		t.Fatalf("msg = %#v", msg)
	}
	a.core.PreviewMedia().DiagramDone(done)
	lines := a.testMedia(inside(a).Panes.Previews.Diagram(code, 30), 30)
	if len(lines) < 3 || strings.Contains(ansi.Strip(strings.Join(lines, "")), "mermaid") {
		t.Fatalf("diagram expected, got %d lines", len(lines))
	}
	for _, l := range lines {
		if ansi.StringWidth(l) != 30 {
			t.Fatalf("width %d", ansi.StringWidth(l))
		}
	}
}

func TestMermaidJobRestoredAfterTabSwitch(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	a1 := core.NewBuffer()
	a1.Insert("```mermaid\nA-->B\n```\n")
	a1.Path = "a.md"
	b1 := core.NewBuffer()
	b1.Insert("other")
	b1.Path = "b.md"
	config2 := core.Config{
		Editor: core.ConfigEditor{
			MermaidCommand: "true {in} {out}",
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      core.ConfigKeys{Normal: nil, Insert: nil, Select: nil},
		Search:    core.ConfigSearch{Exclude: nil, Include: nil},
		PR:        core.ConfigPR{Hosts: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	a := appWithTabs(t, &config2, core.NewTab(a1), core.NewTab(b1))
	inside(a).Desk.All()[0].Preview().Restore(core.PreviewSplit)

	start := diagramOf(t, a.core.PreviewMedia().Sync())
	inside(a).Desk.Show(inside(a).Desk.All()[1]) // switch away before the timer fires
	if cmd := a.core.PreviewMedia().StartDiagram(start); cmd != nil {
		t.Fatal("job for a hidden tab must not start")
	}
	if _, ok := coretest.PreviewParts(inside(a).Previews).Mermaid[start.Key]; ok {
		t.Fatal("job should have been dropped")
	}
	inside(a).Desk.Show(inside(a).Desk.All()[0]) // back, without editing
	if a.core.PreviewMedia().Sync() == nil {
		t.Fatal("job must be re-registered after returning to the tab")
	}
	if _, ok := coretest.PreviewParts(inside(a).Previews).Mermaid[start.Key]; !ok {
		t.Fatal("job missing after return")
	}
}

func TestTogglePreviewCyclesToFullWidth(t *testing.T) {
	b := core.NewBuffer()
	b.Insert("# 見出し\n")
	b.Path = "x.md"
	config2 := core.Config{
		Editor: core.ConfigEditor{
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			MermaidCommand: "",
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      core.ConfigKeys{Normal: nil, Insert: nil, Select: nil},
		Search:    core.ConfigSearch{Exclude: nil, Include: nil},
		PR:        core.ConfigPR{Hosts: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	a := appWithTabs(t, &config2, core.NewTab(b))
	l := layout{
		rightW:  81,
		editH:   5,
		top:     0,
		bodyH:   0,
		sideW:   0,
		rightX:  0,
		fullX:   0,
		fullW:   0,
		split:   false,
		otherX:  0,
		otherW:  0,
		editY:   0,
		panelY:  0,
		panelH:  0,
		statusY: 0,
	}
	tb := inside(a).Desk.All()[0]

	want := []struct {
		mode  core.PreviewMode
		editW int
	}{{mode: core.PreviewSplit, editW: 39}, {mode: core.PreviewFull, editW: 0}, {mode: core.PreviewOff, editW: 80}}
	for _, w := range want {
		a.core.Preview().Toggle()
		if tb.Preview().Mode() != w.mode || a.editW(tb, l) != w.editW {
			t.Fatalf("mode %v editW %d, want %v %d", tb.Preview().Mode(), a.editW(tb, l), w.mode, w.editW)
		}
	}

	tb.Preview().Restore(core.PreviewFull)
	lines := a.renderText(tb, l)
	if len(lines) != l.editH || !strings.Contains(ansi.Strip(lines[0]), "見出し") {
		t.Fatalf("full preview: %q", lines)
	}
	for _, s := range lines {
		if ansi.StringWidth(s) != l.rightW {
			t.Fatalf("width %d, want %d", ansi.StringWidth(s), l.rightW)
		}
	}
}

func TestFullPreviewBlocksEditing(t *testing.T) {
	b := core.NewBuffer()
	b.Insert("# 見出し\n")
	b.Path = "x.md"
	config2 := core.Config{
		Editor: core.ConfigEditor{
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			MermaidCommand: "",
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      core.ConfigKeys{Normal: nil, Insert: nil, Select: nil},
		Search:    core.ConfigSearch{Exclude: nil, Include: nil},
		PR:        core.ConfigPR{Hosts: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	a := appWithTabs(t, &config2, core.NewTab(b))
	inside(a).EditKeys.StartInsert()
	tb := inside(a).Desk.All()[0]
	tb.Preview().Restore(core.PreviewFull)
	ver := b.Version

	press := func(s string) {
		a.core.HandleEditKey(a.core.Facts().Cur.Tab, textKey(s))
	}
	for _, k := range []string{"i", "a", "o", "d", "x", "x", "K"} {
		press(k)
		if inside(a).EditKeys.Mode() != core.ModeNormal || b.Version != ver {
			t.Fatalf("key %q: mode %v, version %d (want %d)", k, inside(a).EditKeys.Mode(), b.Version, ver)
		}
	}

	press("j") // scrolling still works
	if inside(a).EditKeys.Pending() != "" {
		t.Fatalf("pending %q", inside(a).EditKeys.Pending())
	}

	a.Update(coretest.Hovered("doc", b))
	if inside(a).LspUI.Hover().Open() {
		t.Fatalf("hover shown in full preview: %q", *coretest.HoverParts(inside(a).LspUI).Text)
	}
}

func TestFullPreviewBlocksLeaderAndInsertPaste(t *testing.T) {
	b := core.NewBuffer()
	b.Insert("abc\n")
	b.Path = "x.md"
	config2 := core.Config{
		Editor: core.ConfigEditor{
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			MermaidCommand: "",
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      core.ConfigKeys{Normal: nil, Insert: nil, Select: nil},
		Search:    core.ConfigSearch{Exclude: nil, Include: nil},
		PR:        core.ConfigPR{Hosts: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	a := appWithTabs(t, &config2, core.NewTab(b))
	inside(a).Desk.All()[0].Preview().Restore(core.PreviewFull)
	ver := b.Version

	a.core.HandleEditKey(a.core.Facts().Cur.Tab, textKey(" "))
	a.core.HandleEditKey(a.core.Facts().Cur.Tab, textKey("p"))
	if b.Version != ver || inside(a).EditKeys.Pending() != "" {
		t.Fatalf("Space p: version %d (want %d), pending %q", b.Version, ver, inside(a).EditKeys.Pending())
	}

	inside(a).EditKeys.StartInsert()
	a.core.HandlePaste(core.Paste{Content: "pasted"})
	if b.Version != ver {
		t.Fatalf("paste in insert mode edited the hidden buffer: version %d, want %d", b.Version, ver)
	}
}

func TestLeavingPreviewKeepsNoSidewaysScroll(t *testing.T) {
	a := newTestApp(t, strings.Repeat("x", 60)+"\n")
	tb := a.core.Facts().Cur.Text()
	tb.Buf.Path = "x.md"
	tb.Buf.Cur.Col = 50
	inside(a).Desk.Follow()
	a.render()
	if tb.Buf.ScrollCol != 0 {
		t.Fatalf("scrolled %d before the preview", tb.Buf.ScrollCol)
	}
	for _, mode := range []core.PreviewMode{core.PreviewSplit, core.PreviewFull, core.PreviewOff} {
		a.core.Preview().Toggle()
		inside(a).Desk.Follow() // as after a cursor move
		a.render()
		if tb.Preview().Mode() != mode {
			t.Fatalf("mode %v, want %v", tb.Preview().Mode(), mode)
		}
	}
	if tb.Buf.ScrollCol != 0 {
		t.Fatalf("scrolled %d after leaving the preview", tb.Buf.ScrollCol)
	}
}

func TestMarkdownImageInPreview(t *testing.T) {
	dir := t.TempDir()
	f, _ := os.Create(filepath.Join(dir, "a.png"))
	png.Encode(f, image.NewRGBA(image.Rect(0, 0, 40, 20)))
	f.Close()

	b := core.NewBuffer()
	b.Insert("# t\n\n![図](a.png)\n\n![無い](missing.png)\n\n![外](https://example.com/x.png)\n")
	b.Path = filepath.Join(dir, "x.md")
	config2 := core.Config{
		Editor: core.ConfigEditor{
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			MermaidCommand: "",
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      core.ConfigKeys{Normal: nil, Insert: nil, Select: nil},
		Search:    core.ConfigSearch{Exclude: nil, Include: nil},
		PR:        core.ConfigPR{Hosts: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	a := appWithTabs(t, &config2, core.NewTab(b))
	inside(a).Desk.All()[0].Preview().Restore(core.PreviewSplit)
	const w = 30

	plain := func() string { return ansi.Strip(strings.Join(a.renderPreview(inside(a).Desk.All()[0], w, 40), "\n")) }
	if got := plain(); !strings.Contains(got, "読み込み中") || !strings.Contains(got, "🖼 図") {
		t.Fatalf("pending placeholder expected:\n%s", got)
	}
	cmd := a.core.PreviewMedia().Sync()
	if cmd == nil {
		t.Fatal("expected images to load")
	}
	if len(coretest.PreviewParts(inside(a).Previews).Images) != 2 {
		t.Fatalf("only local images should load: %v", coretest.PreviewParts(inside(a).Previews).Images)
	}
	loadImages(a, cmd)
	lines := a.renderPreview(inside(a).Desk.All()[0], w, 40)
	for _, l := range lines {
		if ansi.StringWidth(l) != w {
			t.Fatalf("width %d: %q", ansi.StringWidth(l), ansi.Strip(l))
		}
	}
	got := plain()
	if strings.Contains(got, "🖼 図") || strings.Contains(got, "読み込み中") {
		t.Fatalf("image expected instead of the placeholder:\n%s", got)
	}
	if !strings.Contains(got, "missing.png: no such file") || strings.Contains(got, dir) || !strings.Contains(got, "🖼 無い") {
		t.Fatalf("error for the missing image expected:\n%s", got)
	}
	if !strings.Contains(got, "🖼 外") {
		t.Fatalf("remote image should stay text:\n%s", got)
	}
	if a.core.PreviewMedia().Sync() != nil {
		t.Fatal("loaded images must not load again")
	}
}

func TestMarkdownImageReloadedWhenFileChanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.png")
	b := core.NewBuffer()
	b.Insert("![図](out.png)\n")
	b.Path = filepath.Join(dir, "x.md")
	config2 := core.Config{
		Editor: core.ConfigEditor{
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			MermaidCommand: "",
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      core.ConfigKeys{Normal: nil, Insert: nil, Select: nil},
		Search:    core.ConfigSearch{Exclude: nil, Include: nil},
		PR:        core.ConfigPR{Hosts: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	a := appWithTabs(t, &config2, core.NewTab(b))
	inside(a).Desk.All()[0].Preview().Restore(core.PreviewSplit)
	// read reads the image, for the preview to take
	read := func() core.MdImageDoneMsg {
		t.Helper()
		effs := a.core.PreviewMedia().Sync()
		if len(effs) != 1 {
			t.Fatalf("expected the image to load, got %#v", effs)
		}
		return effs[0].(core.Run).Run().(core.MdImageDoneMsg)
	}
	load := func() {
		t.Helper()
		a.core.PreviewMedia().ImageDone(read())
	}

	// written in the document before the file exists
	load()
	if coretest.PreviewParts(inside(a).Previews).Images[path].Err.IsZero() {
		t.Fatal("missing file should be an error")
	}
	writePNG(t, path, 40, 20)
	load()
	job := coretest.PreviewParts(inside(a).Previews).Images[path]
	if !job.Err.IsZero() || job.Img == nil {
		t.Fatalf("image expected after the file was made: %q", job.Err.String())
	}
	first := job.Img.RowsFor(30)

	writePNG(t, path, 40, 400)
	os.Chtimes(path, time.Now().Add(time.Second), time.Now().Add(time.Second))
	old := job.Stamp
	fresh := read()
	if job.Stamp == old || job.Img == nil {
		t.Fatal("the old image should stay shown while the new one loads")
	}
	// a result read before the last change is dropped
	stale := fresh
	stale.Stamp = old
	a.core.PreviewMedia().ImageDone(stale)
	if job.Img.RowsFor(30) != first {
		t.Fatal("stale result must be ignored")
	}
	a.core.PreviewMedia().ImageDone(fresh)
	if job.Img.RowsFor(30) == first {
		t.Fatal("image should have been read again")
	}

	// removing the image from the document frees it
	b.Undo()
	b.Insert("text\n")
	gen := *coretest.PreviewParts(inside(a).Previews).Gen
	a.core.PreviewMedia().Sync()
	if len(coretest.PreviewParts(inside(a).Previews).Images) != 0 {
		t.Fatalf("unused image should be dropped: %v", coretest.PreviewParts(inside(a).Previews).Images)
	}
	if *coretest.PreviewParts(inside(a).Previews).Gen == gen {
		t.Fatal("previews drawn with the freed image must be drawn again")
	}
}

// testMd renders src as lines of w cells, with no images drawn.
func testMd(src string, w int, o core.MdOpts) []string {
	doc := coretest.RenderMarkdown(src, w, o)
	noImage := func(string) *core.ImageView { return nil }
	return mdRows(doc, w, noImage)
}

// testMedia draws the rows of m as lines of w cells.
func (a *App) testMedia(m *core.MdMedia, w int) []string {
	var images []core.PreviewImage
	if m.Image != nil {
		images = []core.PreviewImage{{
			Rows:  len(m.Lines),
			Image: *m.Image,
			Row:   0,
			Col:   0,
		}}
	}
	doc := core.MdDoc{
		Lines:   m.Lines,
		Images:  images,
		Copy:    nil,
		Details: nil,
	}
	return mdRows(doc, w, inside(a).Previews.Image)
}

// mdRows draws all of doc, as a text that is only read.
func mdRows(doc core.MdDoc, w int, img draw.ImageOf) []string {
	text := textOf(0, core.SideNone)
	text.Edit, text.Images = nil, core.TextImages(doc.Images)
	for i, l := range doc.Lines {
		text.Lines = append(text.Lines, coretest.PlainLine(i, l.Spans))
	}
	return draw.Text(text, w, len(doc.Lines), img)
}

func TestRenderMarkdownWidth(t *testing.T) {
	for _, w := range []int{20, 40, 80} {
		called := false
		lines := testMd(mdSample, w, core.MdOpts{Mermaid: func(code string, w int) *core.MdMedia {
			called = strings.Contains(code, "A-->B")
			media := core.MdMedia{
				Lines: []core.Line{textRow(strings.Repeat("x", w))},
				Image: nil,
				Copy:  nil,
				Tight: false,
			}
			return &media
		},
			Image:       nil,
			Wrapped:     nil,
			Exact:       nil,
			FrontMatter: false,
			DetailsOpen: nil,
			DetailsHint: nil,
			DetailsName: "",
		})
		if !called {
			t.Fatal("mermaid callback not called")
		}
		for i, l := range lines {
			if got := ansi.StringWidth(l); got != w {
				t.Fatalf("w=%d line %d width=%d: %q", w, i, got, ansi.Strip(l))
			}
		}
		plain := ansi.Strip(strings.Join(lines, "\n"))
		for _, want := range []string{"見出し", "太字", "• 項目1", "1.", "func main", "┌", "xxxx"} {
			if !strings.Contains(plain, want) {
				t.Errorf("w=%d: missing %q in\n%s", w, want, plain)
			}
		}
		if strings.Contains(plain, "**") || strings.Contains(plain, "```") {
			t.Errorf("w=%d: markup left over\n%s", w, plain)
		}
	}
}

func TestMarkdownTableWrapsLongCells(t *testing.T) {
	src := "| 名前 | 説明 |\n|---|---|\n| foo | とても長い説明文がここに入ります。この文は幅を超えるので折り返されるべきです。 |\n| bar | short words that should wrap at spaces nicely |\n"
	const w = 40
	lines := testMd(src, w, core.MdOpts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
	})
	var text strings.Builder
	for i, l := range lines {
		if got := ansi.StringWidth(l); got != w {
			t.Fatalf("line %d width=%d: %q", i, got, ansi.Strip(l))
		}
		// collect the second column's content
		parts := strings.Split(ansi.Strip(l), "│")
		if len(parts) >= 3 {
			text.WriteString(strings.TrimSpace(parts[2]))
		}
	}
	plain := ansi.Strip(strings.Join(lines, "\n"))
	for _, want := range []string{"とても長い説明文がここに入ります。この文は幅を超えるので折り返されるべきです。", "shortwordsthatshouldwrapatspacesnicely"} {
		if !strings.Contains(strings.ReplaceAll(text.String(), " ", ""), want) {
			t.Errorf("missing %q in\n%s", want, plain)
		}
	}
	if !strings.Contains(plain, "│ foo  │") || !strings.Contains(plain, "│      │") {
		t.Errorf("long cell did not wrap onto extra lines\n%s", plain)
	}
}

func TestLongFenceNotClosedByShorter(t *testing.T) {
	src := "````md\n```mermaid\ngraph TD\n```\n````\n\nafter text\n"
	b := core.NewBuffer()
	b.Insert(src)
	if got := core.NewTab(b).Preview().Diagrams(b); len(got) != 0 {
		t.Fatalf("example inside a longer fence must not be drawn: %q", got)
	}
	plain := ansi.Strip(strings.Join(testMd(src, 40, core.MdOpts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
	}), "\n"))
	if !strings.Contains(plain, "after text") || strings.Contains(plain, "````") {
		t.Fatalf("unexpected render:\n%s", plain)
	}
}

func TestPreviewFrontMatterAsYAML(t *testing.T) {
	src := "---\nname: skill\ndescription: 説明\n---\n\n# 見出し\n"
	lines := testMd(src, 40, core.MdOpts{
		FrontMatter: true,
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
	})
	plain := ansi.Strip(strings.Join(lines, "\n"))
	if !strings.Contains(plain, " yaml") || !strings.Contains(plain, "name: skill") || !strings.Contains(plain, "description: 説明") {
		t.Fatalf("front matter not shown as YAML:\n%s", plain)
	}
	if strings.Contains(plain, "─") && strings.Index(plain, "─") < strings.Index(plain, "見出し") {
		t.Fatalf("front matter fences drawn as rules:\n%s", plain)
	}

	// without the option (review comments), "---" stays a rule
	plain = ansi.Strip(strings.Join(testMd(src, 40, core.MdOpts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
	}), "\n"))
	if strings.Contains(plain, "yaml") {
		t.Fatalf("front matter outside the preview:\n%s", plain)
	}
}

func TestCodeBlockWrapsLongLines(t *testing.T) {
	for _, tc := range []struct {
		line string
		w    int
	}{
		{line: "description: 打ち合わせで作っておいた GitHub の Issue を並行に消化する。\tend", w: 12},
		{line: "description: 打ち合わせで作っておいた GitHub の Issue を並行に消化する。\tend", w: 33},
		{line: "x := 1    // note", w: 10},
		{line: "ab❤️cdefgh", w: 6}, // measured as draw.HighlightText draws it
		{line: "abcdéfgh", w: 7},  // the combining mark stays with its letter
		{line: "a\tb\tc", w: 3},    // a tab is cut like four spaces
		{line: "aaaa日本語", w: 4},
		{line: "aक्ष\t🇯🇵éZ", w: 5},
	} {
		exact := map[int][2]int{}
		conts := map[int]bool{}
		lines := testMd("```\n"+tc.line+"\n```\n", tc.w, core.MdOpts{
			Wrapped:     func(row int, space bool, indent int) { conts[row] = true },
			Exact:       func(row, from, to int) { exact[row] = [2]int{from, to} },
			Mermaid:     nil,
			Image:       nil,
			FrontMatter: false,
			DetailsOpen: nil,
			DetailsHint: nil,
			DetailsName: "",
		})
		var got strings.Builder
		for i, l := range lines {
			if sw := ansi.StringWidth(l); sw != tc.w {
				t.Fatalf("%q w=%d: line %d width %d: %q", tc.line, tc.w, i, sw, ansi.Strip(l))
			}
			if i == 0 || i == len(lines)-1 { // the edges
				continue
			}
			x, ok := exact[i]
			if !ok || conts[i] != (i > 1) {
				t.Fatalf("%q w=%d: row %d exact %v cont %v", tc.line, tc.w, i, ok, conts[i])
			}
			got.WriteString(ansi.Cut(ansi.Strip(l), x[0], x[1]))
		}
		if want := strings.ReplaceAll(tc.line, "\t", "    "); got.String() != want {
			t.Fatalf("w=%d: rows join to\n%q\nwant\n%q", tc.w, got.String(), want)
		}
	}

	// a line that fits is not reported
	called := false
	testMd("```\nshort\n```\n", 20, core.MdOpts{
		Exact:       func(int, int, int) { called = true },
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
	})
	if called {
		t.Fatal("a line that fits reported as cut")
	}
}

func TestMarkdownTableTabWidth(t *testing.T) {
	const src = "| name | v |\n|---|---|\n| A\t日 | é |\n"
	for _, tc := range []struct {
		width int
		rows  []string
	}{
		{width: 22, rows: []string{"│ A    日 │ é │"}},
		{width: 12, rows: []string{"│ A    │ é │", "│ 日   │   │"}},
	} {
		rows := testMd(src, tc.width, core.MdOpts{
			Mermaid:     nil,
			Image:       nil,
			Wrapped:     nil,
			Exact:       nil,
			FrontMatter: false,
			DetailsOpen: nil,
			DetailsHint: nil,
			DetailsName: "",
		})
		for i, want := range tc.rows {
			got := ansi.Strip(rows[3+i])
			if ansi.StringWidth(got) != tc.width || strings.TrimRight(got, " ") != want {
				t.Errorf("width %d, table row %d = %q, want %q padded to %d columns", tc.width, i, got, want, tc.width)
			}
		}
	}
}
