package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

func pressAt(a *App, x, y int) []core.Effect {
	return a.HandleMouse(a.locate(x, y, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
}

// fadeOf is the timer that puts the copy icon back, from the effects of a copy.
func fadeOf(t *testing.T, effs []core.Effect) core.Event {
	t.Helper()
	for _, e := range effs {
		if st, ok := e.(core.StartTimer); ok {
			if _, ok := st.Fire.(core.TitleCopiedFade); ok {
				return st.Fire
			}
		}
	}
	t.Fatalf("no timer to put the icon back in %v", effs)
	return nil
}

// The title row starts with the copy icon and the name; pressing either copies
// the relative path as :copy-rel does, and the icon shows the copy until the timer fires.
func TestTitleCopyIcon(t *testing.T) {
	a := newTestApp(t, "one\n")
	inside(a).Cfg.Editor.FileIcons = true
	l := a.layout()
	row := ansi.Strip(a.renderTitle(a.core.Facts().Cur.Tab, l.rightW))
	if !strings.HasPrefix(row, " "+core.GlyphCopy+" a.txt") || ansi.StringWidth(row) != l.rightW {
		t.Fatalf("title %q", row)
	}
	inside(a).EditKeys.Keep("")
	pressAt(a, l.rightX+l.rightW-2, l.top) // the right end: neither
	if inside(a).EditKeys.Register() != "" {
		t.Fatalf("copied %q", inside(a).EditKeys.Register())
	}
	pressAt(a, l.rightX+4, l.top) // on the name
	if inside(a).EditKeys.Register() != "a.txt" {
		t.Fatalf("a press on the name: clipboard %q", inside(a).EditKeys.Register())
	}
	a.core.HandleEvent(fadeOf(t, pressAt(a, l.rightX+4, l.top)))
	inside(a).EditKeys.Keep("")
	fade := fadeOf(t, pressAt(a, l.rightX+1, l.top))
	if inside(a).EditKeys.Register() != "a.txt" {
		t.Fatalf("clipboard %q", inside(a).EditKeys.Register())
	}
	if got, want := ansi.Strip(a.renderStatus()), dict.Current().PathCopied("a.txt"); !strings.Contains(got, want) {
		t.Fatalf("status %q lacks %q", got, want)
	}
	row = ansi.Strip(a.renderTitle(a.core.Facts().Cur.Tab, l.rightW))
	if !strings.HasPrefix(row, " "+core.GlyphCopied+" a.txt") {
		t.Fatalf("after the copy %q", row)
	}

	// A second copy before the timer: the first timer leaves the icon alone.
	fade2 := fadeOf(t, pressAt(a, l.rightX+1, l.top))
	a.core.HandleEvent(fade)
	if row := ansi.Strip(a.renderTitle(a.core.Facts().Cur.Tab, l.rightW)); !strings.HasPrefix(row, " "+core.GlyphCopied) {
		t.Fatalf("an older timer put the icon back: %q", row)
	}
	a.core.HandleEvent(fade2)
	if row := ansi.Strip(a.renderTitle(a.core.Facts().Cur.Tab, l.rightW)); !strings.HasPrefix(row, " "+core.GlyphCopy+" ") {
		t.Fatalf("after the timer %q", row)
	}
}

// :copy-rel (Space b y) shows the copy on the icon too.
func TestCopyRelShowsOnTheIcon(t *testing.T) {
	a := newTestApp(t, "one\n")
	inside(a).Cfg.Editor.FileIcons = true
	fadeOf(t, a.core.ExecCommand("copy-rel"))
	if row := ansi.Strip(a.renderTitle(a.core.Facts().Cur.Tab, 40)); !strings.HasPrefix(row, " "+core.GlyphCopied) {
		t.Fatalf("title %q", row)
	}
}

// Without Nerd Font icons (file-icons = false) the icon is a word, and the
// path does not move when it changes.
func TestTitleCopyWord(t *testing.T) {
	a := newTestApp(t, "one\n")
	inside(a).Cfg.Editor.FileIcons = false
	l := a.layout()
	row := ansi.Strip(a.renderTitle(a.core.Facts().Cur.Tab, l.rightW))
	if !strings.HasPrefix(row, dict.Current().TitleCopy()) {
		t.Fatalf("title %q", row)
	}
	at := strings.Index(row, "a.txt")
	pressAt(a, l.rightX+2, l.top)
	if inside(a).EditKeys.Register() != "a.txt" {
		t.Fatalf("clipboard %q", inside(a).EditKeys.Register())
	}
	row = ansi.Strip(a.renderTitle(a.core.Facts().Cur.Tab, l.rightW))
	if !strings.HasPrefix(row, dict.Current().TitleCopied()) || strings.Index(row, "a.txt") != at {
		t.Fatalf("after the copy %q", row)
	}
}

// A buffer with no path has nothing to press, and the icon goes from a narrow
// pane before the name is cut too short: the name alone is pressed there.
func TestTitleCopyIconAbsentAndNarrow(t *testing.T) {
	for _, icons := range []bool{true, false} {
		a := newTestApp(t, "one\n")
		inside(a).Cfg.Editor.FileIcons = icons
		a.core.Facts().Cur.Tab.Buf.Path = ""
		if bw := buttonWidth(a.titleBar(a.core.Facts().Cur.Tab), 40); bw != 0 {
			t.Fatalf("icons=%v: no path but the button is %d wide", icons, bw)
		}
		l := a.layout()
		pressAt(a, l.rightX+1, l.top)
		if inside(a).EditKeys.Register() != "" {
			t.Fatalf("copied %q", inside(a).EditKeys.Register())
		}

		b := newTestApp(t, "one\n")
		inside(b).Cfg.Editor.FileIcons = icons
		title := b.titleBar(b.core.Facts().Cur.Tab)
		icon, name := ansi.StringWidth(title.Left[0].Text), ansi.StringWidth(title.Left[1].Text)
		narrow := icon + draw.ButtonRoom
		if got := buttonWidth(title, 100); got != icon+name {
			t.Fatalf("icons=%v: the button is %d wide, want %d and %d", icons, got, icon, name)
		}
		if got := draw.Bar(title, narrow); !strings.Contains(got, strings.TrimSpace(title.Left[0].Text)) {
			t.Fatalf("icons=%v: no icon in %d cells: %q", icons, narrow, got)
		}
		if got := draw.Bar(title, narrow-1); strings.Contains(got, strings.TrimSpace(title.Left[0].Text)) || buttonWidth(title, narrow-1) == 0 {
			t.Fatalf("icons=%v: in %d cells: %q", icons, narrow-1, got)
		}
		for _, w := range []int{narrow - 1, narrow} {
			if got := ansi.StringWidth(b.renderTitle(b.core.Facts().Cur.Tab, w)); got != w {
				t.Fatalf("icons=%v w=%d: title is %d wide", icons, w, got)
			}
		}
	}
}

// In the diff mode the header, in the place of the title row, has the icon
// before the name too, and a press outside the two still switches the split.
func TestDiffHeaderCopyIcon(t *testing.T) {
	a, _ := gitDiffApp(t)
	inside(a).Cfg.Editor.FileIcons = true
	l := a.layout()
	head := ansi.Strip(diffHeader(a, l))
	if !strings.HasPrefix(head, " "+core.GlyphCopy+" ") {
		t.Fatalf("header %q", head)
	}
	split := inside(a).Desk.Diff().Split()
	pressAt(a, l.rightX+ansi.StringWidth(head[:strings.Index(head, "+")]), l.top) // on the count of the added lines
	if inside(a).Desk.Diff().Split() == split {
		t.Fatal("a press outside the icon and the name must switch the split")
	}
	split = inside(a).Desk.Diff().Split()
	inside(a).EditKeys.Keep("")
	for _, x := range []int{1, 6} { // on the icon, on the name
		inside(a).EditKeys.Keep("")
		pressAt(a, l.rightX+x, l.top)
		if inside(a).EditKeys.Register() == "" || inside(a).Desk.Diff().Split() != split {
			t.Fatalf("at %d: clipboard %q split %v", x, inside(a).EditKeys.Register(), inside(a).Desk.Diff().Split())
		}
	}
	head = ansi.Strip(diffHeader(a, l))
	if !strings.HasPrefix(head, " "+core.GlyphCopied+" ") {
		t.Fatalf("header after the copy %q", head)
	}
	inside(a).EditKeys.Keep("")
	hint := splitToggle()
	pressAt(a, l.rightX+ansi.StringWidth(head[:strings.Index(head, hint)])+1, l.top) // on the hint
	if inside(a).Desk.Diff().Split() == split || inside(a).EditKeys.Register() != "" {
		t.Fatal("a press on the hint must switch the split only")
	}
}

// In a narrow pane the header never grows past the pane.
func TestDiffHeaderNarrowKeepsWidth(t *testing.T) {
	a, _ := gitDiffApp(t)
	hw := ansi.StringWidth(splitToggle()) + 1
	for _, icons := range []bool{true, false} {
		inside(a).Cfg.Editor.FileIcons = icons
		head := a.titleBar(a.core.Facts().Cur.Text())
		for w := hw; w < hw+draw.ButtonRoom+ansi.StringWidth(dict.Current().TitleCopied()); w++ {
			if got := ansi.StringWidth(draw.Bar(head, w)); got != w {
				t.Fatalf("icons=%v w=%d: header is %d wide", icons, w, got)
			}
		}
	}
}

// buttonWidth is how many cells of bar, drawn w cells wide, copy the path.
func buttonWidth(bar core.Bar, w int) int {
	n := 0
	for x := range w {
		if draw.BarAction(bar, w, x) == core.PressCopyPath {
			n++
		}
	}
	return n
}

// The diff view has no title row above its header, so the header marks an
// unsaved file as the title row does.
func TestDiffHeaderMarksUnsaved(t *testing.T) {
	a, _ := gitDiffApp(t)
	l := a.layout()
	if head := ansi.Strip(diffHeader(a, l)); strings.Contains(head, "●") {
		t.Fatalf("saved file marked: %q", head)
	}
	a.core.Facts().Cur.Text().Buf.Dirty = true
	if head := ansi.Strip(diffHeader(a, l)); !strings.Contains(head, "a.txt ●") {
		t.Fatalf("unsaved file not marked: %q", head)
	}
	if rows := a.renderPane(a.core.Facts().Cur.Text(), l, true); len(rows) != l.editH+1 {
		t.Fatalf("pane has %d rows, want %d", len(rows), l.editH+1)
	}
}

// splitToggle is the button that switches the two layouts of a diff.
func splitToggle() string {
	return "[" + dict.Current().DiffLayoutSplit() + " ⇄ " + dict.Current().DiffLayoutUnified() + "]"
}
