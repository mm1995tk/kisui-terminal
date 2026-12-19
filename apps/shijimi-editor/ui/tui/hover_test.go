package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

// Every row of the box is as wide as the box, whatever is scrolled into view,
// with or without the copy icons as glyphs: the right border stays straight.
func TestHoverBoxShapeAndScroll(t *testing.T) {
	v := core.NewHoverView(goplsHover, nil, 38, 8, false)
	if v.MaxScroll() == 0 {
		t.Fatal("expected scrollable content")
	}
	for _, icons := range []bool{false, true} {
		for _, s := range []int{0, 2, 99} {
			for _, copied := range []int{-1, 0, 1} {
				box := draw.Hover(v.Overlay(s, 0, copied), nil, icons)
				if len(box) != v.Height+4 {
					t.Fatalf("scroll %d: %d rows", s, len(box))
				}
				w := ansi.StringWidth(box[0])
				for i, row := range box {
					if ansi.StringWidth(row) != w {
						t.Fatalf("icons %v scroll %d copied %d: row %d is %d wide, want %d\n%s", icons, s, copied, i, ansi.StringWidth(row), w, ansi.Strip(strings.Join(box, "\n")))
					}
				}
			}
		}
	}
	box := draw.Hover(v.Overlay(0, 0, -1), nil, false)
	if keys := ansi.Strip(box[len(box)-2]); !strings.Contains(keys, "next: tab") || !strings.Contains(keys, "↓") {
		t.Fatalf("keys row: %q", keys)
	}
}

// The borders carry no text: the headings and the keys are rows inside the box.
func TestHoverLayoutHeadingsRulesAndKeys(t *testing.T) {
	v := core.NewHoverView(goplsHover, []core.HoverDiag{{
		Severity: 1,
		Message:  "boom",
		Label:    "",
		Href:     "",
	}}, 80, 30, false)
	box := draw.Hover(v.Overlay(0, 1, -1), nil, false)
	var plain []string
	for _, r := range box {
		plain = append(plain, ansi.Strip(r))
	}
	top, bottom := plain[0], plain[len(plain)-1]
	if strings.Trim(top, "╭─╮") != "" || strings.Trim(bottom, "╰─╯") != "" {
		t.Fatalf("text on a border:\n%s", strings.Join(plain, "\n"))
	}
	var heads []string
	rules := 0
	for _, r := range plain[1 : len(plain)-1] {
		if strings.HasPrefix(r, "├") {
			rules++
		}
		if strings.Contains(r, "●") || strings.Contains(r, "○") {
			heads = append(heads, r)
		}
	}
	if len(heads) != 3 || rules != 3 { // 3 sections: 2 rules between them and 1 above the keys
		t.Fatalf("heads %d rules %d:\n%s", len(heads), rules, strings.Join(plain, "\n"))
	}
	if !strings.Contains(heads[0], "○ Diagnostic") || !strings.Contains(heads[0], "error") || !strings.Contains(heads[1], "● Signature") || !strings.Contains(heads[2], "○ Doc") {
		t.Fatalf("heads:\n%s", strings.Join(heads, "\n"))
	}
	if !strings.Contains(plain[len(plain)-2], "next: tab  copy: y") {
		t.Fatalf("keys: %q", plain[len(plain)-2])
	}
}

// Tab moves the focus over the sections, y copies the current one only, and
// z zooms the popup to about two thirds of the editor.
func TestHoverKeysTabCopyZoom(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.core.Hover.Text = goplsHover
	keys(a, "y")
	if a.core.Clipboard != "func Println(a ...any) (n int, err error)" || a.core.Hover.Text == "" || a.core.Hover.Copied() != 0 {
		t.Fatalf("y: clipboard=%q hover=%v copied=%d", a.core.Clipboard, a.core.Hover.Text != "", a.core.Hover.Copied())
	}
	a.Update(input.Key{
		Code:        KeyTab,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Hover.Focus() != 1 || a.core.Hover.Text == "" {
		t.Fatalf("tab: focus %d", a.core.Hover.Focus())
	}
	keys(a, "y")
	if !strings.HasPrefix(a.core.Clipboard, "Println formats") || strings.Contains(a.core.Clipboard, "func Println") {
		t.Fatalf("doc copy: %q", a.core.Clipboard)
	}
	a.Update(input.Key{
		Code:        KeyTab,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Hover.Focus() != 0 {
		t.Fatalf("tab wraps: focus %d", a.core.Hover.Focus())
	}

	l := a.layout()
	small := a.hoverView(l)
	keys(a, "z")
	if !a.core.Hover.Zoomed() || a.core.Hover.Text == "" {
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
	if a.core.Hover.Zoomed() {
		t.Fatal("z again did not zoom out")
	}
	keys(a, "j")
	if a.core.Hover.Text != "" {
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
	a.core.Hover.Text = long
	pos := core.Pos{Row: 1, Col: 3}
	a.core.Hover.At = &pos
	ov := a.hoverOverlay(l)
	if ov.Kind != screen.OverlayHover || ov.Pane != a.core.CurText().Path() || ov.At == nil || *ov.At != (screen.Pos{Line: 1, Col: 3}) {
		t.Fatalf("overlay = %+v", ov)
	}
	if ov.View == nil || ov.View.Total <= len(ov.Lines) || len(ov.Lines) != ov.View.Rows || tr(ov.Hint) != tr(core.HoverKeys()) {
		t.Fatalf("view = %+v, %d lines, hint %q", ov.View, len(ov.Lines), ov.Hint)
	}
	if ov.Lines[0].Head == nil || !ov.Lines[0].Head.Focus || ov.Lines[1].Spans[0].Text == "" || !ov.Lines[2].Rule || ov.Lines[3].Head == nil || ov.Lines[3].Head.Focus {
		t.Fatalf("lines = %+v", ov.Lines[:4])
	}
	a.core.Hover.At = nil
	if at := a.hoverOverlay(l).At; at == nil || *at != core.ToScreenPos(a.core.CurText().Buf.Cur) {
		t.Fatalf("a keyboard hover hangs from the cursor, got %v", at)
	}
}

// A pointer hover keeps the place it opened at; the file may shrink (a reload)
// while it is open, and drawing must not fall off the end.
func TestHoverAnchorSurvivesShrinkingFile(t *testing.T) {
	a := newTestApp(t, "a\nb\nc\nd\nlast line\n")
	pos := core.Pos{Row: 4, Col: 6}
	a.core.Hover.Text, a.core.Hover.At = "text", &pos
	b := a.core.CurText().Buf
	b.Lines, b.Cur = b.Lines[:1], core.Pos{Row: 0, Col: 0}
	_ = a.render()
	if at := a.hoverOverlay(a.layout()).At; at == nil || at.Line != 0 {
		t.Fatalf("anchor = %v", at)
	}
}
