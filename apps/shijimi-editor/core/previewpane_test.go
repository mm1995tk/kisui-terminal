package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShowPreviewOpensBesideMarkdownOnly(t *testing.T) {
	dir := t.TempDir()
	md, txt := filepath.Join(dir, "note.md"), filepath.Join(dir, "note.txt")
	for _, p := range []string{md, txt} {
		if err := os.WriteFile(p, []byte("# hi\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := newSingleCore(md)
	if err != nil {
		t.Fatal(err)
	}
	c.ShowPreview()
	if got := c.CurText().Md.Mode; got != PreviewSplit {
		t.Errorf("markdown: preview = %v, want split", got)
	}
	c.ShowPreview() // a second call does not cycle on to the full preview
	if got := c.CurText().Md.Mode; got != PreviewSplit {
		t.Errorf("markdown, second call: preview = %v, want split", got)
	}
	c, err = newSingleCore(txt)
	if err != nil {
		t.Fatal(err)
	}
	c.ShowPreview()
	if got := c.CurText().Md.Mode; got != PreviewOff {
		t.Errorf("not markdown: preview = %v, want off", got)
	}
	if !c.Status.Msg.IsZero() {
		t.Errorf("not markdown: a message was shown: %v", c.Status.Msg)
	}
}

// The pane says how many rows of text it shows, and the wheel scrolls it.
func TestPreviewPaneScrolls(t *testing.T) {
	a := newCoreWithText(t, strings.Repeat("paragraph\n\n", 12))
	tb := a.CurText()
	tb.Md.Mode = PreviewSplit
	a.FitPreview(tb, 30) // as the front end does before it draws
	p := a.BuildPreviewPane(tb, 30, 8)
	if p.Viewport.Rows != 6 || p.Viewport.Total != p.Preview.Rows || len(p.Preview.Lines) != 6 {
		t.Fatalf("viewport = %+v, %d lines", p.Viewport, len(p.Preview.Lines))
	}
	a.WheelPreview(2)
	if p = a.BuildPreviewPane(tb, 30, 8); p.Preview.Top != 2 || p.Viewport.Top != 2 {
		t.Errorf("after the wheel: top %d, viewport %+v", p.Preview.Top, p.Viewport)
	}
}
