package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// Tab moves the focus over the sections, y copies the current one only, and
// z zooms the popup to about two thirds of the editor.
func TestHoverKeysTabCopyZoom(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.core.LspUI.Hover.Text = goplsHover
	keys(a, "y")
	if a.core.Helix.Register != "func Println(a ...any) (n int, err error)" || a.core.LspUI.Hover.Text == "" || a.core.LspUI.Hover.Copied() != 0 {
		t.Fatalf("y: clipboard=%q hover=%v copied=%d", a.core.Helix.Register, a.core.LspUI.Hover.Text != "", a.core.LspUI.Hover.Copied())
	}
	a.Update(core.Key{
		Code:        KeyTab,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.LspUI.Hover.Focus() != 1 || a.core.LspUI.Hover.Text == "" {
		t.Fatalf("tab: focus %d", a.core.LspUI.Hover.Focus())
	}
	keys(a, "y")
	if !strings.HasPrefix(a.core.Helix.Register, "Println formats") || strings.Contains(a.core.Helix.Register, "func Println") {
		t.Fatalf("doc copy: %q", a.core.Helix.Register)
	}
	a.Update(core.Key{
		Code:        KeyTab,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.LspUI.Hover.Focus() != 0 {
		t.Fatalf("tab wraps: focus %d", a.core.LspUI.Hover.Focus())
	}

	l := a.layout()
	small := a.hoverView(l)
	keys(a, "z")
	if !a.core.LspUI.Hover.Zoomed() || a.core.LspUI.Hover.Text == "" {
		t.Fatal("z did not zoom")
	}
	big := a.hoverView(l)
	if big.Width < small.Width || big.Width != max(l.rightW*2/3, min(80, l.rightW-2), 20)-4 || big.Height != max(l.editH*2/3, 8)-4 {
		t.Fatalf("zoom: %dx%d -> %dx%d", small.Width, small.Height, big.Width, big.Height)
	}
	if box := a.hoverBox(l); len(box) != big.Height+4 {
		t.Fatalf("zoomed box keeps its size: %d rows, want %d", len(box), big.Height+4)
	}
	keys(a, "z")
	if a.core.LspUI.Hover.Zoomed() {
		t.Fatal("z again did not zoom out")
	}
	keys(a, "j")
	if a.core.LspUI.Hover.Text != "" {
		t.Fatal("another key closes the hover")
	}
}

// A link in the popup is underlined and has its URL where it is drawn.
func TestHoverLinkAt(t *testing.T) {
	v := core.NewHoverView(goplsHover, nil, 80, 30, false)
	ov := v.Overlay(0, 0, -1)
	for i, l := range ov.Lines {
		x := 0
		for _, sp := range l.Spans {
			if sp.Link != "" {
				if !sp.Underline || sp.Text != "details" {
					t.Fatalf("link span %+v", sp)
				}
				if got := v.LinkAt(2+x, i+1, 0); got != "https://pkg.go.dev/fmt" {
					t.Fatalf("LinkAt = %q", got)
				}
				if got := v.LinkAt(1+x, i+1, 0); got != "" {
					t.Fatalf("LinkAt before the link = %q", got)
				}
				return
			}
			x += ansi.StringWidth(sp.Text)
		}
	}
	t.Fatal("no link")
}

func TestHoverOverlay(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	l := a.layout()
	long := "```go\nfunc f()\n```\n---\n"
	for i := range 30 {
		long += fmt.Sprintf("line %d\n", i)
	}
	a.core.LspUI.Hover.Text = long
	pos := core.Pos{Row: 1, Col: 3}
	a.core.LspUI.Hover.At = &pos
	ov := a.hoverOverlay(l)
	if ov.Pane != a.core.CurText().Path() || ov.At == nil || *ov.At != (core.Pos{Row: 1, Col: 3}) {
		t.Fatalf("overlay = %+v", ov)
	}
	if ov.View.Total <= len(ov.Lines) || len(ov.Lines) != ov.View.Rows || tr(ov.Hint) != tr(core.HoverKeys()) {
		t.Fatalf("view = %+v, %d lines, hint %q", ov.View, len(ov.Lines), ov.Hint)
	}
	if ov.Lines[0].Head == nil || !ov.Lines[0].Head.Focus || ov.Lines[1].Spans[0].Text == "" || !ov.Lines[2].Rule || ov.Lines[3].Head == nil || ov.Lines[3].Head.Focus {
		t.Fatalf("lines = %+v", ov.Lines[:4])
	}
	a.core.LspUI.Hover.At = nil
	if at := a.hoverOverlay(l).At; at == nil || *at != a.core.CurText().Buf.Cur {
		t.Fatalf("a keyboard hover hangs from the cursor, got %v", at)
	}
}

// A pointer hover keeps the place it opened at; the file may shrink (a reload)
// while it is open, and drawing must not fall off the end.
func TestHoverAnchorSurvivesShrinkingFile(t *testing.T) {
	a := newTestApp(t, "a\nb\nc\nd\nlast line\n")
	pos := core.Pos{Row: 4, Col: 6}
	a.core.LspUI.Hover.Text, a.core.LspUI.Hover.At = "text", &pos
	b := a.core.CurText().Buf
	b.Lines, b.Cur = b.Lines[:1], core.Pos{Row: 0, Col: 0}
	_ = a.render()
	if at := a.hoverOverlay(a.layout()).At; at == nil || at.Row != 0 {
		t.Fatalf("anchor = %v", at)
	}
}
