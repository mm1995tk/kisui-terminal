package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

func previewApp(t *testing.T, dir, src string) *App {
	t.Helper()
	b := core.NewBuffer()
	b.Insert(src)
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
	inside(a).Desk.All()[0].Buf.Cur.Row = 0
	inside(a).Desk.All()[0].Preview().Restore(core.PreviewSplit)
	return a
}

func TestBuildPreviewPane(t *testing.T) {
	a := previewApp(t, t.TempDir(), "# 見出し\n\n段落に **太字** と `code`。\n\n- 項目\n\n```go\nfunc main() {}\n```\n")
	p := a.core.Panes().Previews.Pane(inside(a).Desk.All()[0], 30, 7)
	if p.Kind != core.KindPreview || p.Viewport.Cols != 30 || p.Viewport.Rows != 5 || len(p.Preview.Lines) != 5 {
		t.Fatalf("pane = %+v", p)
	}
	if p.Preview == nil || p.Preview.Top != 0 || p.Preview.Rows != p.Viewport.Total || p.Preview.Rows <= 5 {
		t.Fatalf("preview = %+v", p.Preview)
	}
	h := p.Preview.Lines[0].Spans[0]
	if h.Text != "見出し" || h.Style != core.StyleMdH1 || !h.Bold {
		t.Fatalf("heading = %+v", h)
	}
	if p.Preview.Lines[1].Spans[0].Style != core.StyleBorder {
		t.Fatalf("rule under the heading = %+v", p.Preview.Lines[1])
	}
	var bold, code bool
	for _, l := range p.Preview.Lines {
		for _, sp := range l.Spans {
			bold = bold || (sp.Text == "太字" && sp.Bold)
			code = code || (sp.Text == "code" && sp.Style == core.StyleMdCode && sp.Bg == core.StyleMdCodeBg)
		}
	}
	if !bold || !code {
		t.Fatalf("inline styles missing (bold %v, code %v): %+v", bold, code, p.Preview.Lines)
	}
	for i, l := range p.Preview.Lines {
		if l.No != i {
			t.Fatalf("line %d has No %d", i, l.No)
		}
	}
	// the screen goes to a GUI as JSON
	if _, err := json.Marshal(p); err != nil {
		t.Fatal(err)
	}

	// the lines are the visible ones: the cursor at the end scrolls the pane
	tb := inside(a).Desk.All()[0]
	tb.Buf.Cur.Row = len(tb.Buf.Lines) - 1
	p = a.core.Panes().Previews.Pane(tb, 30, 7)
	if p.Preview.Top != p.Preview.Rows-5 || p.Preview.Lines[0].No != p.Preview.Top || len(p.Preview.Lines) != 5 {
		t.Fatalf("scrolled pane: top %d rows %d first %d", p.Preview.Top, p.Preview.Rows, p.Preview.Lines[0].No)
	}
}

func TestPreviewPaneRendersAgainWhenWidthChanges(t *testing.T) {
	a := previewApp(t, t.TempDir(), strings.Repeat("あ", 30)+"\n")
	tb := inside(a).Desk.All()[0]
	a.core.PreviewText().Fit(tb, 20)
	narrow := a.core.Panes().Previews.Pane(tb, 20, 10)
	a.core.PreviewText().Fit(tb, 80)
	wide := a.core.Panes().Previews.Pane(tb, 80, 10)
	if len(narrow.Preview.Lines) <= len(wide.Preview.Lines) || tb.Preview().Width() != 80 {
		t.Fatalf("lines %d (20 wide) %d (80 wide), cached for %d", len(narrow.Preview.Lines), len(wide.Preview.Lines), tb.Preview().Width())
	}
}

// Drawing reads the preview fit cached: it caches nothing itself (#284).
func TestDrawingLeavesPreviewCache(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x.md")
	if err := os.WriteFile(p, []byte("# 見出し\n\n本文\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := mustNew(dir, p)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tb := a.core.Facts().Cur.Text()
	tb.Preview().Restore(core.PreviewSplit)
	before := a.renderFrameText()
	if tb.Preview().Width() != 0 {
		t.Fatalf("drawing cached the preview at width %d", tb.Preview().Width())
	}
	a.fit()
	w := a.previewW(tb, a.layout())
	if w <= 0 || tb.Preview().Width() != w {
		t.Fatalf("fit cached width %d, want %d", tb.Preview().Width(), w)
	}
	if after := a.renderFrameText(); after != before {
		t.Errorf("the frame changed with the cache:\n%s\n---\n%s", before, after)
	}
	if tb.Preview().Width() != w {
		t.Errorf("drawing changed the cached width to %d", tb.Preview().Width())
	}
}

func TestPreviewPaneImages(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "a.png"), 40, 400)
	a := previewApp(t, dir, "![図](a.png)\n\n> ![引用](a.png)\n\n![無い](missing.png)\n")
	p := a.core.Panes().Previews.Pane(inside(a).Desk.All()[0], 30, 100)
	if len(p.Preview.Images) != 0 {
		t.Fatalf("an image that is not loaded is text: %+v", p.Preview.Images)
	}
	loadImages(a, a.core.PreviewMedia().Sync())
	p = a.core.Panes().Previews.Pane(inside(a).Desk.All()[0], 30, 100)
	ims := p.Preview.Images
	if len(ims) != 2 {
		t.Fatalf("images = %+v", ims)
	}
	want := filepath.Join(dir, "a.png")
	for i, im := range ims {
		if v := inside(a).Previews.Image(im.Image.Blob); v == nil || v.Path != want {
			t.Fatalf("the Blob %q of image %d names %+v, want %s", im.Image.Blob, i, v, want)
		}
		if im.Image.Width != 40 || im.Image.Height != 400 || im.Rows < 3 {
			t.Fatalf("image %d = %+v, want 40x400", i, im)
		}
		for r := im.Row; r < im.Row+im.Rows && r < len(p.Preview.Lines); r++ {
			if len(p.Preview.Lines[r].Spans) > 1 {
				t.Fatalf("image row %d holds text: %+v", r, p.Preview.Lines[r])
			}
		}
	}
	if ims[0].Col != 0 || ims[1].Col != 2 || ims[1].Row <= ims[0].Row+ims[0].Rows {
		t.Fatalf("a quoted image is beside the bar: %+v", ims)
	}
	if p.Preview.Lines[ims[1].Row].Spans[0].Style != core.StyleMdQuote {
		t.Fatalf("quote bar missing: %+v", p.Preview.Lines[ims[1].Row])
	}

	// only the images in view are in the pane
	p = a.core.Panes().Previews.Pane(inside(a).Desk.All()[0], 30, 2)
	if len(p.Preview.Images) != 1 || p.Preview.Images[0].Row != 0 {
		t.Fatalf("images in view = %+v", p.Preview.Images)
	}
}

func TestPreviewMermaidFallback(t *testing.T) {
	a := previewApp(t, t.TempDir(), "```mermaid\nA-->B\n```\n")
	m := inside(a).Panes.Previews.Diagram("A-->B", 30)
	if m.Image != nil || len(m.Lines) == 0 {
		t.Fatalf("a diagram not drawn yet shows its source: %+v", m)
	}
}

func TestWheelScrollsPreviewNotCursor(t *testing.T) {
	a := previewApp(t, t.TempDir(), strings.Repeat("段落\n\n", 30))
	tb := inside(a).Desk.All()[0]
	if p := a.core.Panes().Previews.Pane(tb, 30, 5); p.Preview.Top != 0 {
		t.Fatalf("top = %d", p.Preview.Top)
	}
	a.core.Scroll().WheelPreview(3)
	a.core.Scroll().WheelPreview(3)
	p := a.core.Panes().Previews.Pane(tb, 30, 5)
	if p.Preview.Top != 6 || tb.Buf.Cur.Row != 0 {
		t.Fatalf("top %d cursor %d", p.Preview.Top, tb.Buf.Cur.Row)
	}
	a.core.Scroll().WheelPreview(-100)
	if p = a.core.Panes().Previews.Pane(tb, 30, 5); p.Preview.Top != 0 {
		t.Fatalf("top = %d", p.Preview.Top)
	}
	a.core.Scroll().WheelPreview(1000)
	a.core.Panes().Previews.Pane(tb, 30, 5)
	a.core.Scroll().WheelPreview(-3)
	p = a.core.Panes().Previews.Pane(tb, 30, 5)
	if p.Preview.Top != p.Preview.Rows-3-3 {
		t.Fatalf("scrolling back from the end: top %d of %d", p.Preview.Top, p.Preview.Rows)
	}
	tb.Buf.Cur.Row = 20 // the cursor moved: the preview follows it
	if p = a.core.Panes().Previews.Pane(tb, 30, 5); p.Preview.Top <= 0 {
		t.Fatalf("top = %d", p.Preview.Top)
	}
}

func TestWheelOverSplitPreview(t *testing.T) {
	a := newTestApp(t, strings.Repeat("段落\n\n", 60))
	tb := a.core.Facts().Cur.Text()
	tb.Preview().Restore(core.PreviewSplit)
	l := a.layout()
	a.core.Panes().Previews.Pane(tb, 30, 5) // PrevTop starts at its place
	wheel := func(x int) {
		a.HandleMouse(a.locate(x, l.editY+2, mouse.Event{
			Action: mouse.Press,
			Button: mouse.WheelDown,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}))
	}
	wheel(l.rightX + a.editW(tb, l) + 2)
	if tb.Preview().Top() == 0 || tb.Buf.ScrollRow != 0 || tb.Buf.Cur.Row != 0 {
		t.Fatalf("over the preview: top %d scroll %d cursor %d", tb.Preview().Top(), tb.Buf.ScrollRow, tb.Buf.Cur.Row)
	}
	top := tb.Preview().Top()
	wheel(l.rightX + a.editW(tb, l) - 1)
	if tb.Preview().Top() != top || tb.Buf.ScrollRow == 0 {
		t.Fatalf("over the text: top %d scroll %d", tb.Preview().Top(), tb.Buf.ScrollRow)
	}
}

func TestPreviewFollowsDocumentEndWithinOneSourceLine(t *testing.T) {
	a := newTestApp(t, strings.Repeat("x", 153))
	a.ShowSide(false)
	a.core.SetFocus(core.FocusEditor)
	inside(a).EditKeys.StartInsert()
	tb := a.core.Facts().Cur.Text()
	tb.Buf.Path = filepath.Join(t.TempDir(), "a.md")
	tb.Preview().Restore(core.PreviewSplit)
	a.Update(tea.WindowSizeMsg{Width: 78, Height: 8})
	a.fit()
	l := a.layout()
	pw := a.previewW(tb, l)
	p := a.core.Panes().Previews.Pane(tb, pw, l.editH)
	if pw != 38 || l.editH != 6 || p.Viewport.Total != 5 || p.Viewport.Rows != 4 || p.Viewport.Top != 0 {
		t.Fatalf("fixture: width %d, height %d, viewport %+v", pw, l.editH, p.Viewport)
	}
	a.Update(core.Key{
		Code:        core.KeyEnd,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	p = a.core.Panes().Previews.Pane(tb, pw, l.editH)
	if tb.Buf.Cur.Row != 0 || tb.Buf.Cur.Col != 153 || p.Viewport.Top != 1 || p.Preview.Lines[len(p.Preview.Lines)-1].No != 4 {
		t.Fatalf("document end: cursor %+v, viewport %+v", tb.Buf.Cur, p.Viewport)
	}
	a.HandleMouse(a.locate(l.rightX+l.rightW-1, l.editY, mouse.Event{
		Action: mouse.Press,
		Button: mouse.WheelUp,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	for range 3 {
		if p = a.core.Panes().Previews.Pane(tb, pw, l.editH); p.Viewport.Top != 0 {
			t.Fatalf("stationary cursor replaced wheel position: %+v", p.Viewport)
		}
	}
	a.Update(core.Key{
		Code:        core.KeyHome,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	a.core.Panes().Previews.Pane(tb, pw, l.editH)
	a.Update(core.Key{
		Code:        core.KeyEnd,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if p = a.core.Panes().Previews.Pane(tb, pw, l.editH); p.Viewport.Top != 1 {
		t.Fatalf("document end after moving again: %+v", p.Viewport)
	}
}
