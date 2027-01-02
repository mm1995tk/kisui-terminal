package tui_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui"
)

// Tab moves the focus over the sections, y copies the current one only, and
// z zooms the popup to about two thirds of the editor.
func TestHoverKeysTabCopyZoom(t *testing.T) {
	a := newTestApp(t, "x\n")
	*coretest.HoverParts(inside(a).LspUI).Text = goplsHover
	keys(a, "y")
	if inside(a).EditKeys.Register() != "func Println(a ...any) (n int, err error)" || !inside(a).LspUI.Hover().Open() || inside(a).LspUI.Hover().Copied() != 0 {
		t.Fatalf("y: clipboard=%q hover=%v copied=%d", inside(a).EditKeys.Register(), inside(a).LspUI.Hover().Open(), inside(a).LspUI.Hover().Copied())
	}
	a.Update(core.Key{
		Code:        tui.KeyTab,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).LspUI.Hover().Focus() != 1 || !inside(a).LspUI.Hover().Open() {
		t.Fatalf("tab: focus %d", inside(a).LspUI.Hover().Focus())
	}
	keys(a, "y")
	if !strings.HasPrefix(inside(a).EditKeys.Register(), "Println formats") || strings.Contains(inside(a).EditKeys.Register(), "func Println") {
		t.Fatalf("doc copy: %q", inside(a).EditKeys.Register())
	}
	a.Update(core.Key{
		Code:        tui.KeyTab,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).LspUI.Hover().Focus() != 0 {
		t.Fatalf("tab wraps: focus %d", inside(a).LspUI.Hover().Focus())
	}

	l := a.layout()
	small := boxText(t, boxOf(t, a, core.PopupHover)).View
	keys(a, "z")
	if !inside(a).LspUI.Hover().Zoomed() || !inside(a).LspUI.Hover().Open() {
		t.Fatal("z did not zoom")
	}
	box := boxOf(t, a, core.PopupHover)
	big := boxText(t, box).View
	if big.Cols < small.Cols || big.Cols != max(l.rightW*2/3, min(80, l.rightW-2), 20)-4 || big.Rows != max(l.editH*2/3, 8)-4 {
		t.Fatalf("zoom: %dx%d -> %dx%d", small.Cols, small.Rows, big.Cols, big.Rows)
	}
	if len(box.Rows) != big.Rows+4 {
		t.Fatalf("zoomed box keeps its size: %d rows, want %d", len(box.Rows), big.Rows+4)
	}
	keys(a, "z")
	if inside(a).LspUI.Hover().Zoomed() {
		t.Fatal("z again did not zoom out")
	}
	keys(a, "j")
	if inside(a).LspUI.Hover().Open() {
		t.Fatal("another key closes the hover")
	}
}

// A link in the popup is underlined, and a click on it, and only on it, finds its
// URL.
func TestHoverLink(t *testing.T) {
	a := newTestApp(t, "x\n")
	*coretest.HoverParts(inside(a).LspUI).Text = goplsHover
	b := boxOf(t, a, core.PopupHover)
	for i, r := range b.Rows {
		before, _, ok := strings.Cut(ansi.Strip(r), "details")
		if !ok {
			continue
		}
		x, y := b.X+ansi.StringWidth(before), b.Y+i
		for dx, want := range map[int]string{-1: "", 0: "https://pkg.go.dev/fmt", 6: "https://pkg.go.dev/fmt", 7: ""} {
			if got := b.Link(x+dx, y); got != want {
				t.Errorf("link %d cells from its start = %q, want %q", dx, got, want)
			}
		}
		if !strings.Contains(r, "\x1b[4;") {
			t.Errorf("the link is not underlined: %q", r)
		}
		return
	}
	t.Fatal("no link")
}

// A pointer hover keeps the place it opened at; the file may shrink (a reload)
// while it is open, and drawing must not fall off the end.
func TestHoverAnchorSurvivesShrinkingFile(t *testing.T) {
	a := newTestApp(t, "a\nb\nc\nd\nlast line\n")
	pos := core.Pos{Row: 4, Col: 6}
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).At = "text", &pos
	b := a.core.Facts().Cur.Text().Buf
	b.Lines, b.Cur = b.Lines[:1], core.Pos{Row: 0, Col: 0}
	_ = a.render()
	if box := boxOf(t, a, core.PopupHover); box.Y != a.layout().editY+1 {
		t.Fatalf("the popup is at row %d, not under the only line", box.Y)
	}
}

// Every row of the box is as wide as the box, whatever is scrolled into view, with or
// without the copy icons as glyphs: the right border stays straight.
func TestHoverBoxShapeAndScroll(t *testing.T) {
	for _, icons := range []bool{false, true} {
		a := newTestApp(t, "x\n")
		a.Update(tea.WindowSizeMsg{Width: 66, Height: 14})
		inside(a).Cfg.Editor.FileIcons = icons
		*coretest.HoverParts(inside(a).LspUI).Text = goplsHover
		for range 3 {
			for _, copied := range []bool{false, true} {
				if copied {
					keys(a, "y")
				}
				a.render()
				box := boxOf(t, a, core.PopupHover)
				view := boxText(t, box).View
				if view.Total <= view.Rows || len(box.Rows) != view.Rows+4 {
					t.Fatalf("%d rows for %+v: the text has to be longer than the box", len(box.Rows), view)
				}
				for i, row := range box.Rows {
					if ansi.StringWidth(row) != view.Cols+4 {
						t.Fatalf("icons %v, top %d, copied %v: row %d is %d wide, want %d\n%s", icons, view.Top, copied, i, ansi.StringWidth(row), view.Cols+4, ansi.Strip(strings.Join(box.Rows, "\n")))
					}
				}
			}
			inside(a).LspUI.Hover().ScrollBy(2)
		}
	}
}

// The borders carry no text: the headings and the keys are rows inside the box.
func TestHoverLayoutHeadingsRulesAndKeys(t *testing.T) {
	a := newTestApp(t, "x\n")
	*coretest.HoverParts(inside(a).LspUI).Text = goplsHover
	a.core.HandleKey(core.Key{Code: tui.KeyTab, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: 0, Repeat: false})
	a.render()
	var plain []string
	for _, r := range boxOf(t, a, core.PopupHover).Rows {
		plain = append(plain, ansi.Strip(r))
	}
	if strings.Trim(plain[0], "╭─╮") != "" || strings.Trim(plain[len(plain)-1], "╰─╯") != "" {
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
	if len(heads) != 2 || rules != 2 { // a rule between the two sections and one above the keys
		t.Fatalf("heads %d rules %d:\n%s", len(heads), rules, strings.Join(plain, "\n"))
	}
	if !strings.Contains(heads[0], "○ Signature") || !strings.Contains(heads[1], "● Doc") {
		t.Fatalf("heads:\n%s", strings.Join(heads, "\n"))
	}
	if keys := plain[len(plain)-2]; !strings.Contains(keys, "next: tab  copy: y") {
		t.Fatalf("keys: %q", keys)
	}
}
