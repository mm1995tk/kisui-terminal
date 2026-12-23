package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreviewPaneMarginAndScrollLimits(t *testing.T) {
	for _, src := range []string{"", "short", strings.Repeat("paragraph\n\n", 12)} {
		t.Run(fmt.Sprintf("source_rows_%d", strings.Count(src, "\n")+1), func(t *testing.T) {
			a := newCoreWithText(t, src)
			tb := a.CurText()
			tb.Md.Mode = PreviewSplit
			tb.Buf.Cur.Row = 0
			// Reuse the tab across shrinking and growing viewports.
			for _, size := range [][2]int{{30, 8}, {12, 4}, {30, 3}, {12, 2}, {30, 1}, {12, 0}, {30, -1}, {12, 40}, {30, 8}} {
				w, h := size[0], size[1]
				a.FitPreview(tb, w)
				p := a.BuildPreviewPane(tb, w, h)
				rows := 0
				if h > 0 {
					rows = 1
					if h > 3 {
						rows = h - 2
					}
				}
				if p.Viewport.Rows != rows || p.Preview.Top != 0 {
					t.Fatalf("%dx%d: viewport = %+v, want %d text rows from top", w, h, p.Viewport, rows)
				}
				a.WheelPreview(1000)
				p = a.BuildPreviewPane(tb, w, h)
				wantTop := max(0, p.Preview.Rows-rows)
				if p.Preview.Top != wantTop || len(p.Preview.Lines) != min(rows, p.Preview.Rows) {
					t.Fatalf("%dx%d: end viewport = %+v, %d lines, want top %d", w, h, p.Viewport, len(p.Preview.Lines), wantTop)
				}
				if rows > 0 && len(p.Preview.Lines) > 0 && p.Preview.Lines[len(p.Preview.Lines)-1].No != p.Preview.Rows-1 {
					t.Fatalf("%dx%d: last document row missing", w, h)
				}
				a.WheelPreview(1000)
				if again := a.BuildPreviewPane(tb, w, h); again.Preview.Top != wantTop {
					t.Fatalf("%dx%d: scrolled past the end to %d", w, h, again.Preview.Top)
				}
				a.WheelPreview(-1000)
				a.BuildPreviewPane(tb, w, h)
				tb.Buf.Cur.Row = len(tb.Buf.Lines) - 1
				if p = a.BuildPreviewPane(tb, w, h); len(tb.Buf.Lines) > 1 && p.Preview.Top != wantTop {
					t.Fatalf("%dx%d: cursor follow stopped at %d, want %d", w, h, p.Preview.Top, wantTop)
				}
				tb.Buf.Cur.Row = 0
				tb.Md.Top = 0
				a.BuildPreviewPane(tb, w, h)
			}
		})
	}
}

func TestPreviewOneRowViewportCanReadEveryRow(t *testing.T) {
	a := newCoreWithText(t, "```\none\ntwo\nthree\n```\n")
	tb := a.CurText()
	tb.Md.Mode = PreviewFull
	tb.Buf.Cur.Row = 0
	for _, h := range []int{1, 2, 3} {
		tb.Md.Top = 0
		p := a.BuildPreviewPane(tb, 20, h)
		for row := range p.Preview.Rows {
			p = a.BuildPreviewPane(tb, 20, h)
			if len(p.Preview.Lines) != 1 || p.Preview.Lines[0].No != row {
				t.Fatalf("height %d: document row %d missing: %+v", h, row, p.Preview.Lines)
			}
			a.WheelPreview(1)
		}
	}
}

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
