package tui_test

import (
	"encoding/json"
	"errors"
	"image"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

func TestImageViewSendsOncePerSize(t *testing.T) {
	core.UpdateCellSize(10, 20)
	imageView := core.ImageView{
		Path:      "a.png",
		Img:       image.NewRGBA(image.Rect(0, 0, 400, 400)),
		Format:    "png",
		Id:        7,
		Size:      0,
		Err:       nil,
		CacheW:    0,
		CacheH:    0,
		CacheCell: [2]int{},
		CacheGen:  0,
		Cache:     nil,
	}
	a := appWithTabs(t, nil, core.NewImageTab(&imageView))
	a.ShowSide(false)
	a.Update(tea.WindowSizeMsg{Width: 30, Height: 14})
	a.render()
	if g := a.term.take(); !strings.HasPrefix(g, "\x1b_Ga=T,U=1,f=100,i=7,c=22,r=11,") {
		t.Errorf("the image is not sent: %q", g[:min(len(g), 60)])
	}
	rows := a.textRows()
	if len(rows) != 12 {
		t.Fatalf("got %d rows", len(rows))
	}
	for i, r := range rows {
		if w := ansi.StringWidth(r); w != 30 {
			t.Errorf("row %d width = %d", i, w)
		}
	}
	core.ActivateTheme(core.CurTheme()) // rebuild the lines without changing the size
	a.render()
	if g := a.term.take(); g != "" {
		t.Errorf("same size sent again")
	}
	a.Update(tea.WindowSizeMsg{Width: 40, Height: 8})
	a.render()
	if g := a.term.take(); !strings.HasPrefix(g, "\x1b_Ga=T,U=1,f=100,i=7,c=10,r=5,") {
		t.Errorf("the image is not sent at its new size: %q", g[:min(len(g), 60)])
	}
	a.core.Closing().Close(true)
	a.render()
	if g := a.term.take(); g != "\x1b_Ga=d,d=I,i=7,q=2\x1b\\" {
		t.Errorf("close = %q", g)
	}
}

func TestImageViewOfAFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "page.png")
	writePNG(t, path, 4, 4)
	a := mustNew(dir, path)
	v := a.core.Facts().Cur.Tab.Image()
	if v == nil || v.Err != nil || v.Format != "png" || v.Name() != "page.png" {
		t.Fatalf("view = %+v", v)
	}
	if got := len(a.drawLines(10, 5)); got != 5 {
		t.Fatalf("render lines = %d", got)
	}
}

func TestBuildImagePane(t *testing.T) {
	core.UpdateCellSize(10, 20)
	imageView := core.ImageView{
		Path:      "/x/a.png",
		Img:       image.NewRGBA(image.Rect(0, 0, 400, 300)),
		Format:    "png",
		Size:      2048,
		Id:        9,
		Err:       nil,
		CacheW:    0,
		CacheH:    0,
		CacheCell: [2]int{},
		CacheGen:  0,
		Cache:     nil,
	}
	v := &imageView
	a := appWithTabs(t, nil, core.NewImageTab(v))
	p := core.ImagePane(inside(a).Desk.All()[0].Image(), 30, 12)
	if p.Image == nil || a.core.Images().Named(p.Image.Blob) != v {
		t.Fatalf("the Blob does not name the image: %+v", p.Image)
	}
	want := core.PaneImage{Blob: p.Image.Blob, Width: 400, Height: 300, Format: "png", Size: 2048}
	if p.Kind != core.KindImage || p.Title.Text != "a.png" || *p.Image != want || p.Caption.String() != "PNG  400×300  2.0 KB" {
		t.Fatalf("pane = %+v", p)
	}
	if p.Viewport.Cols != 30 || p.Viewport.Rows != 12 {
		t.Fatalf("viewport = %+v", p.Viewport)
	}
	if _, err := json.Marshal(p); err != nil {
		t.Fatal(err)
	}

	// unreadable: no Image, the reason is the caption, and the area is blank
	imageView2 := core.ImageView{
		Path:      "/x/b.png",
		Err:       errors.New("boom"),
		Img:       nil,
		Format:    "",
		Size:      0,
		Id:        0,
		CacheW:    0,
		CacheH:    0,
		CacheCell: [2]int{},
		CacheGen:  0,
		Cache:     nil,
	}
	bad := &imageView2
	inside(a).Desk.Add(core.NewImageTab(bad))
	p = core.ImagePane(inside(a).Desk.All()[1].Image(), 30, 4)
	if p.Image != nil || !strings.Contains(p.Caption.String(), "boom") {
		t.Fatalf("pane = %+v", p)
	}
	if first := strings.TrimSpace(ansi.Strip(a.drawLines(8, 4)[0])); !strings.HasSuffix(first, "…") {
		t.Errorf("a reason that does not fit ends with %q", first)
	}
	lines := a.drawLines(30, 4)
	if len(lines) != 4 {
		t.Fatalf("got %d lines", len(lines))
	}
	for _, l := range lines {
		if ansi.StringWidth(l) != 30 {
			t.Errorf("width = %d", ansi.StringWidth(l))
		}
	}
}
