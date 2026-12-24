package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/mouse"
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

// The title row starts with the copy icon; pressing it copies the relative
// path as :copy-rel does, and the icon shows the copy until the timer fires.
func TestTitleCopyIcon(t *testing.T) {
	a := newTestApp(t, "one\n")
	a.core.Cfg.Editor.FileIcons = true
	l := a.layout()
	row := ansi.Strip(a.renderTitle(a.core.Cur(), l.rightW, true))
	if !strings.HasPrefix(row, " "+draw.GlyphTitleCopy+" a.txt") || ansi.StringWidth(row) != l.rightW {
		t.Fatalf("title %q", row)
	}
	a.core.Helix.Register = ""
	pressAt(a, l.rightX+l.rightW-2, l.top) // the right end: not the icon
	pressAt(a, l.rightX+4, l.top)          // on the path: not the icon
	if a.core.Helix.Register != "" {
		t.Fatalf("copied %q", a.core.Helix.Register)
	}
	fade := fadeOf(t, pressAt(a, l.rightX+1, l.top))
	if a.core.Helix.Register != "a.txt" {
		t.Fatalf("clipboard %q", a.core.Helix.Register)
	}
	if got, want := ansi.Strip(a.renderStatus()), fmt.Sprintf(i18n.T("app.pathcopied"), "a.txt"); !strings.Contains(got, want) {
		t.Fatalf("status %q lacks %q", got, want)
	}
	row = ansi.Strip(a.renderTitle(a.core.Cur(), l.rightW, true))
	if !strings.HasPrefix(row, " "+draw.GlyphTitleCopied+" a.txt") {
		t.Fatalf("after the copy %q", row)
	}

	// A second copy before the timer: the first timer leaves the icon alone.
	fade2 := fadeOf(t, pressAt(a, l.rightX+1, l.top))
	a.core.HandleEvent(fade)
	if row := ansi.Strip(a.renderTitle(a.core.Cur(), l.rightW, true)); !strings.HasPrefix(row, " "+draw.GlyphTitleCopied) {
		t.Fatalf("an older timer put the icon back: %q", row)
	}
	a.core.HandleEvent(fade2)
	if row := ansi.Strip(a.renderTitle(a.core.Cur(), l.rightW, true)); !strings.HasPrefix(row, " "+draw.GlyphTitleCopy+" ") {
		t.Fatalf("after the timer %q", row)
	}
}

// :copy-rel (Space b y) shows the copy on the icon too.
func TestCopyRelShowsOnTheIcon(t *testing.T) {
	a := newTestApp(t, "one\n")
	a.core.Cfg.Editor.FileIcons = true
	fadeOf(t, a.core.ExecCommand("copy-rel"))
	if row := ansi.Strip(a.renderTitle(a.core.Cur(), 40, true)); !strings.HasPrefix(row, " "+draw.GlyphTitleCopied) {
		t.Fatalf("title %q", row)
	}
}

// Without Nerd Font icons (file-icons = false) the icon is a word, and the
// path does not move when it changes.
func TestTitleCopyWord(t *testing.T) {
	a := newTestApp(t, "one\n")
	a.core.Cfg.Editor.FileIcons = false
	l := a.layout()
	row := ansi.Strip(a.renderTitle(a.core.Cur(), l.rightW, true))
	if !strings.HasPrefix(row, i18n.T("title.copy")) {
		t.Fatalf("title %q", row)
	}
	at := strings.Index(row, "a.txt")
	pressAt(a, l.rightX+2, l.top)
	if a.core.Helix.Register != "a.txt" {
		t.Fatalf("clipboard %q", a.core.Helix.Register)
	}
	row = ansi.Strip(a.renderTitle(a.core.Cur(), l.rightW, true))
	if !strings.HasPrefix(row, i18n.T("title.copied")) || strings.Index(row, "a.txt") != at {
		t.Fatalf("after the copy %q", row)
	}
}

// A buffer with no path has no icon, and the icon goes from a narrow pane
// before the path is cut too short.
func TestTitleCopyIconAbsentAndNarrow(t *testing.T) {
	for _, icons := range []bool{true, false} {
		a := newTestApp(t, "one\n")
		a.core.Cfg.Editor.FileIcons = icons
		a.core.Cur().Buf.Path = ""
		if bw := draw.TitleCopyWidth(a.core.TitleOf(a.core.Cur()), 40, icons); bw != 0 {
			t.Fatalf("icons=%v: no path but the icon is %d wide", icons, bw)
		}
		l := a.layout()
		pressAt(a, l.rightX+1, l.top)
		if a.core.Helix.Register != "" {
			t.Fatalf("copied %q", a.core.Helix.Register)
		}

		b := newTestApp(t, "one\n")
		b.core.Cfg.Editor.FileIcons = icons
		title := b.core.TitleOf(b.core.Cur())
		bw := draw.TitleCopyWidth(title, 100, icons)
		narrow := bw + draw.TitleCopyMin
		if draw.TitleCopyWidth(title, narrow, icons) != bw || draw.TitleCopyWidth(title, narrow-1, icons) != 0 {
			t.Fatalf("icons=%v: width %d at %d", icons, draw.TitleCopyWidth(title, narrow-1, icons), narrow-1)
		}
		for _, w := range []int{narrow - 1, narrow} {
			if got := ansi.StringWidth(b.renderTitle(b.core.Cur(), w, true)); got != w {
				t.Fatalf("icons=%v w=%d: title is %d wide", icons, w, got)
			}
		}
	}
}

// In the diff mode the header, in the place of the title row, has the icon
// before the name too, and a press outside it still switches the split.
func TestDiffHeaderCopyIcon(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.core.Cfg.Editor.FileIcons = true
	l := a.layout()
	head := ansi.Strip(diffHeader(a, l))
	if !strings.HasPrefix(head, " "+draw.GlyphTitleCopy+" ") {
		t.Fatalf("header %q", head)
	}
	split := a.core.Gd.Split
	pressAt(a, l.rightX+6, l.top) // on the name
	if a.core.Gd.Split == split {
		t.Fatal("a press outside the icon must switch the split")
	}
	split = a.core.Gd.Split
	a.core.Helix.Register = ""
	pressAt(a, l.rightX+1, l.top) // on the icon
	if a.core.Helix.Register == "" || a.core.Gd.Split != split {
		t.Fatalf("clipboard %q split %v", a.core.Helix.Register, a.core.Gd.Split)
	}
	head = ansi.Strip(diffHeader(a, l))
	if !strings.HasPrefix(head, " "+draw.GlyphTitleCopied+" ") {
		t.Fatalf("header after the copy %q", head)
	}
	a.core.Helix.Register = ""
	hint := strings.TrimSpace(draw.DiffHint(a.core.DiffFor(a.core.CurText())))
	pressAt(a, l.rightX+ansi.StringWidth(head[:strings.Index(head, hint)])+1, l.top) // on the hint
	if a.core.Gd.Split == split || a.core.Helix.Register != "" {
		t.Fatal("a press on the hint must switch the split only")
	}
}

// In a narrow pane the header never grows past the pane.
func TestDiffHeaderNarrowKeepsWidth(t *testing.T) {
	a, _ := gitDiffApp(t)
	dv := a.core.DiffFor(a.core.CurText())
	hint := draw.DiffHint(dv)
	hw := draw.DiffHintWidth(hint)
	title := a.core.BuildDiffPanes(a.core.CurText(), dv, a.dvGeom(a.layout()), core.PaneOpts{IndentGuides: false})[1].Title
	for _, icons := range []bool{true, false} {
		for w := hw; w < hw+draw.TitleCopyMin+ansi.StringWidth(i18n.T("title.copied")); w++ {
			if got := ansi.StringWidth(draw.DiffHeader(title, hint, w, false, icons)); got != w {
				t.Fatalf("icons=%v w=%d: header is %d wide", icons, w, got)
			}
		}
	}
}

// The diff view has no title row above its header, so the header marks an
// unsaved file as the title row does.
func TestDiffHeaderMarksUnsaved(t *testing.T) {
	a, _ := gitDiffApp(t)
	l := a.layout()
	if head := ansi.Strip(diffHeader(a, l)); strings.Contains(head, "●") {
		t.Fatalf("saved file marked: %q", head)
	}
	a.core.CurText().Buf.Dirty = true
	if head := ansi.Strip(diffHeader(a, l)); !strings.Contains(head, "a.txt ●") {
		t.Fatalf("unsaved file not marked: %q", head)
	}
	if rows := a.renderPane(a.core.CurText(), l, true, true); len(rows) != l.editH+1 {
		t.Fatalf("pane has %d rows, want %d", len(rows), l.editH+1)
	}
}
