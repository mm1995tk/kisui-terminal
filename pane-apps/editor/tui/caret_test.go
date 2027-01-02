package tui_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui"
)

func TestCaretFollowsTyping(t *testing.T) {
	a := newTestApp(t, "日本語\n")
	check := func(where string, wantX, wantY int) {
		t.Helper()
		if x, y := a.cursor(); x != wantX || y != wantY {
			t.Errorf("%s: the cursor is at (%d,%d), want (%d,%d)", where, x, y, wantX, wantY)
		}
	}
	keys(a, "l", "l")
	x, y := textCell(a, 0, 4) // two characters, each two cells wide
	check("in the text", x, y)

	keys(a, "%", "s", "wq")
	check("in the command line", 3, a.sizes().ScreenH-1)
}

// The caret of each search field is right after its text on screen, counting
// wide characters as two cells.
func TestCaretInSearchFields(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.core.SearchWindow().Open(core.FQuery)
	for f, text := range [core.NumFields]string{"日本語", "置換後", "含める", "除外す"} {
		inside(a).Search.FocusField(f)
		inside(a).Search.In(f).SetValue(text)
		inside(a).Search.In(f).CursorEnd()
		rows := strings.Split(a.render(), "\n")
		x, y := a.cursor()
		if y >= len(rows) {
			t.Fatalf("field %d: caret = (%d,%d)", f, x, y)
		}
		row := ansi.Strip(rows[y])
		i := strings.Index(row, text)
		if i < 0 {
			t.Fatalf("field %d: row %d has no text: %q", f, y, row)
		}
		if want := ansi.StringWidth(row[:i]) + 6; x != want {
			t.Errorf("field %d: caret x = %d, want %d", f, x, want)
		}
	}
}

// The palette and the find box put the caret right after their text too.
func TestCaretInPaletteAndFind(t *testing.T) {
	a := newTestApp(t, "x\n")
	check := func(name, text string) {
		t.Helper()
		rows := strings.Split(a.render(), "\n")
		x, y := a.cursor()
		if y >= len(rows) {
			t.Fatalf("%s: caret = (%d,%d)", name, x, y)
		}
		row := ansi.Strip(rows[y])
		i := strings.Index(row, text)
		if i < 0 {
			t.Fatalf("%s: row %d has no text: %q", name, y, row)
		}
		if want := ansi.StringWidth(row[:i]) + ansi.StringWidth(text); x != want {
			t.Errorf("%s: caret x = %d, want %d", name, x, want)
		}
	}

	inside(a).Pal.Show(*inside(a).Root, "")
	inside(a).Pal.Input().SetValue("日本語")
	inside(a).Pal.Input().CursorEnd()
	check("palette", "日本語")
	inside(a).Pal.Close()

	a.core.FindBox().Open(a.core.Facts().Cur.Tab, false)
	inside(a).Find.Input().SetValue("日本語")
	inside(a).Find.Input().CursorEnd()
	check("find", "日本語")
}

// After text longer than the field scrolls it, moving left keeps the scroll,
// and repeated characters must not make the caret drift to the right.
func TestInputCaretScrolledRepeats(t *testing.T) {
	for _, c := range []struct {
		value       string
		width, left int
		want        int
	}{
		{value: strings.Repeat("a", 20), width: 11, left: 1, want: 10},
		{value: "ababab", width: 4, left: 2, want: 2},
		{value: "あいうえおかきく", width: 6, left: 1, want: 4},
		{value: "日本語", width: 20, left: 0, want: 6},
		{value: "", width: 10, left: 0, want: 0},
	} {
		var ti core.InputField
		ti.SetWidth(c.width)
		ti.Focus()
		for _, r := range c.value {
			ti.Update(textKey(string(r)))
		}
		for range c.left {
			ti.Update(core.Key{
				Code:        tui.KeyLeft,
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			})
		}
		if got := ti.Caret(); got != c.want {
			t.Errorf("%q width %d left %d: caret = %d, want %d", c.value, c.width, c.left, got, c.want)
		}
	}
}

// With nothing to type into, the hidden cursor rests where the user looks, so
// that the input mode mark of macOS does not show up in the bottom right.
func TestCursorRestsWhereTheUserLooks(t *testing.T) {
	a := newTestApp(t, "x\n")
	writeFiles(t, *inside(a).Root, "b.txt")
	inside(a).Explorer.UseIcons(false)
	inside(a).Explorer.Refresh()

	// The tree: the name in the selected row.
	inside(a).Regions.SetFocus(core.FocusExplorer)
	inside(a).Explorer.SelectRow(1)
	if got := labelAtCursor(a); got != "b.txt" {
		t.Errorf("explorer: the cursor is on %q, not on the selected name", got)
	}

	// The first screen: no file open.
	a.core.Closing().Close(true)
	inside(a).Regions.SetFocus(core.FocusEditor)
	wantX, wantY := middle(a)
	if x, y := a.cursor(); x != wantX || y != wantY {
		t.Errorf("no file: the cursor is at (%d,%d), want the middle of the editor area (%d,%d)", x, y, wantX, wantY)
	}
}

// labelAtCursor is the name in the row of the side bar that the cursor is on, when the
// cursor is at its first cell; what stands around it otherwise.
func labelAtCursor(a *testApp) string {
	x, y := a.cursor()
	row := ansi.Cut(frameRows(a)[y], x-1, a.layout().sideW)
	name, ok := strings.CutPrefix(row, " ")
	if !ok || strings.HasPrefix(name, " ") {
		return row
	}
	return strings.Fields(name)[0]
}

// middle is the cell in the middle of the editor area.
func middle(a *testApp) (x, y int) {
	l := a.layout()
	return l.fullX + l.fullW/2, l.editY + l.editH/2
}

// In the CHANGES list the cursor rests on the name in its selected row, below the tree.
func TestCursorRestsInChanges(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.core.SetFocus(core.FocusChanges)
	for i, name := range []string{"a.txt", "new.txt"} {
		if i > 0 {
			keys(a, "j")
		}
		if got := labelAtCursor(a); got != name {
			t.Errorf("the cursor is on %q, not on the selected name %s", got, name)
		}
	}
}
