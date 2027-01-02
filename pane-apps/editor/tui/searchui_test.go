package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui"
)

func TestSearchPanelLayout(t *testing.T) {
	a := newTestApp(t, "foo\n")
	a.Update(tea.WindowSizeMsg{Width: 200, Height: 40})
	a.run(a.core.SearchWindow().Open(core.FQuery))
	b := boxOf(t, a, core.PopupSearch)
	x, y, box := b.X, b.Y, b.Rows
	if x != 1 || y != 1 || len(box) != a.sizes().ScreenH-2 {
		t.Fatalf("window must leave a 1-cell margin: x=%d y=%d rows=%d (h=%d)", x, y, len(box), a.sizes().ScreenH)
	}
	for _, r := range box {
		if w := ansi.StringWidth(r); w != a.sizes().ScreenW-2 {
			t.Fatalf("row width = %d, want %d: %q", w, a.sizes().ScreenW-2, ansi.Strip(r))
		}
	}
	got := ansi.Strip(strings.Join(box, "\n"))
	for _, want := range []string{"┌─ Search ", "┌─ Replace ", "┌─ Include ", "┌─ Exclude ", "Replace", "含めるファイル（例: *.go）"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestSearchFieldKeepsCursorCell(t *testing.T) {
	a := newTestApp(t, "foo\n")
	a.Update(tea.WindowSizeMsg{Width: 60, Height: 40})
	a.run(a.core.SearchWindow().Open(core.FQuery))
	// field box width is 26, so the text area is 22 cells wide.
	for _, n := range []int{20, 21, 22, 23, 30} {
		inside(a).Search.In(core.FQuery).SetValue(strings.Repeat("a", n))
		inside(a).Search.In(core.FQuery).CursorEnd()
		box := boxOf(t, a, core.PopupSearch).Rows
		got := ansi.Strip(box[2])
		// text, then the cursor cell, then the padding column before the border
		i := strings.Index(got, "│ │ ") + len("│ │ ") // outer border, field border, padding
		field := []rune(got[i:])
		inner := string(field[:22])
		if !strings.HasSuffix(inner, " ") {
			t.Fatalf("n=%d: no cursor cell at the end: %q", n, got)
		}
	}
	inside(a).Search.In(core.FQuery).SetValue("")
	a.render()
	if strings.Contains(strings.Join(boxOf(t, a, core.PopupSearch).Rows, ""), "\x00") {
		t.Fatal("NUL in output")
	}
}

func TestSearchPanelFlow(t *testing.T) {
	a := newTestApp(t, "foo one\nbar\nfoo two\n")
	other := filepath.Join(*inside(a).Root, "b.txt")
	os.WriteFile(other, []byte("foo three\n"), 0o644)

	a.run(a.core.SearchWindow().OpenArgs("foo => X", true))
	if !inside(a).Search.Open() {
		t.Fatal("panel must open")
	}
	if got := len(inside(a).Search.Res().Hits); got != 3 {
		t.Fatalf("hits = %d", got)
	}
	if got := ansi.Strip(strings.Join(boxOf(t, a, core.PopupSearch).Rows, "\n")); !strings.Contains(got, "3 件") || !strings.Contains(got, "置換対象 3 件") {
		t.Fatalf("panel = \n%s", got)
	}

	// leave the first line out, then replace the rest
	a.core.SearchWindow().Take(core.Key{
		Code:        'x',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if !inside(a).Search.Res().Hits[0].Skip {
		t.Fatal("ctrl+x must exclude the line")
	}
	a.run(a.core.SearchWindow().Take(core.Key{
		Code:        tui.KeyEnter,
		Mod:         core.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}))
	if inside(a).Search.Open() {
		t.Fatal("panel must close after replacing")
	}
	var text string
	for _, tb := range inside(a).Desk.All() {
		if tb.Kind() == core.TabText && tb.Buf.Path == filepath.Join(*inside(a).Root, "a.txt") {
			text = tb.Buf.Text()
			tb.Buf.Undo()
			if tb.Buf.Text() != "foo one\nbar\nfoo two\n" && tb.Buf.Text() != "foo one\nbar\nfoo two" {
				t.Fatalf("undo = %q", tb.Buf.Text())
			}
		}
	}
	if !strings.HasPrefix(text, "foo one\nbar\nX two") {
		t.Fatalf("text = %q", text)
	}
	if b, _ := os.ReadFile(other); string(b) != "foo three\n" {
		t.Fatal("disk must not change before saving")
	}
}

// The search runs beside the screen while one types, and what it finds comes back to it.
func TestSearchAsOneTypes(t *testing.T) {
	a := newTestApp(t, "one\ntwo\nthree needle\n")
	drive(a, keys(a, "space", "/", "n", "e", "e", "d"))
	if hits := inside(a).Search.Res().Hits; len(hits) != 1 || hits[0].Row != 2 {
		t.Fatalf("hits = %+v", hits)
	}
	if s := ansi.Strip(a.render()); !strings.Contains(s, "three needle") {
		t.Errorf("the line found is not on the screen:\n%s", s)
	}
}

func TestSearchPanelOpenHit(t *testing.T) {
	a := newTestApp(t, "one\ntwo\nthree needle\n")
	a.run(a.core.SearchWindow().OpenArgs("needle", false))
	if len(inside(a).Search.Res().Hits) != 1 {
		t.Fatalf("hits = %+v", inside(a).Search.Res().Hits)
	}
	a.core.SearchWindow().Take(core.Key{
		Code:        tui.KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	b := a.core.Facts().Cur.Text().Buf
	if inside(a).Search.Open() || b.Cur.Row != 2 || b.Cur.Col != 12 || b.SelectedText() != "needle" {
		t.Fatalf("open=%v cur=%+v", inside(a).Search.Open(), b.Cur)
	}
}

func TestSearchReplaceOne(t *testing.T) {
	a := newTestApp(t, "foo one\nbar\nfoo two\nfoo three\n")
	a.run(a.core.SearchWindow().OpenArgs("foo => X", true))
	if len(inside(a).Search.Res().Hits) != 3 {
		t.Fatalf("hits = %d", len(inside(a).Search.Res().Hits))
	}
	a.core.SearchWindow().Take(core.Key{
		Code:        tui.KeyDown,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	a.run(a.core.SearchWindow().Take(altKey(string('1'))))
	if !inside(a).Search.Open() {
		t.Fatal("panel must stay open")
	}
	if got := a.core.Facts().Cur.Text().Buf.Text(); !strings.HasPrefix(got, "foo one\nbar\nX two\nfoo three") {
		t.Fatalf("text = %q", got)
	}
	if len(inside(a).Search.Res().Hits) != 2 || inside(a).Search.Cursor() != 1 {
		t.Fatalf("hits=%d cursor=%d", len(inside(a).Search.Res().Hits), inside(a).Search.Cursor())
	}
	if h := inside(a).Search.Cur(); h == nil || h.Row != 3 {
		t.Fatalf("cursor must be on the next hit: %+v", h)
	}
}

func TestSearchReplaceOneExcludedLine(t *testing.T) {
	a := newTestApp(t, "foo one\nfoo two\n")
	a.run(a.core.SearchWindow().OpenArgs("foo => X", true))
	a.core.SearchWindow().Take(core.Key{
		Code:        'x',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if !inside(a).Search.Res().Hits[0].Skip {
		t.Fatal("ctrl+x must exclude the line")
	}
	a.run(a.core.SearchWindow().Take(altKey(string('1'))))
	if got := a.core.Facts().Cur.Text().Buf.Text(); !strings.HasPrefix(got, "X one\nfoo two") {
		t.Fatalf("text = %q", got)
	}
	if len(inside(a).Search.Skipped()) != 0 {
		t.Fatalf("skipped = %v", inside(a).Search.Skipped())
	}
}

func TestSearchReplaceOneStillMatching(t *testing.T) {
	a := newTestApp(t, "foo\nfoo\n")
	a.run(a.core.SearchWindow().OpenArgs("foo => foobar", true))
	a.run(a.core.SearchWindow().Take(altKey(string('1'))))
	if h := inside(a).Search.Cur(); h == nil || h.Row != 1 {
		t.Fatalf("cursor must move past the replaced line: %+v", h)
	}
	if got := a.core.Facts().Cur.Text().Buf.Text(); !strings.HasPrefix(got, "foobar\nfoo") {
		t.Fatalf("text = %q", got)
	}
}

// The foot of the search window lists the keys of its table and leaves out
// the ones that do not fit, never cutting one in half.
func TestSearchKeysLine(t *testing.T) {
	for w, all := range map[int]bool{240: true, 70: false} {
		a := newTestApp(t, "foo\n")
		a.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		a.run(a.core.SearchWindow().Open(core.FQuery))
		box := boxOf(t, a, core.PopupSearch).Rows
		foot := strings.TrimRight(strings.Trim(ansi.Strip(box[len(box)-2]), "│"), " ")
		var line string
		shown := 0
		for i, k := range a.core.SearchView().Foot() {
			if i > 0 {
				line += " "
			}
			line += " " + core.KeyName(k.Key) + " " + k.Label(dict.Current())
			if line == foot {
				shown = i + 1
			}
		}
		if shown == 0 || all != (shown == len(a.core.SearchView().Foot())) {
			t.Errorf("%d cells: the foot is %q, %d whole keys of %q", w, foot, shown, line)
		}
	}
}

// The items of the find box can be pressed, and a press on the text closes it.
func TestPressesOnTheFindRow(t *testing.T) {
	a := newTestApp(t, "ab AB\nab\n")
	inside(a).Regions.SetFocus(core.FocusEditor)
	a.Update(tea.WindowSizeMsg{Width: 140, Height: 30})
	keys(a, "/", "a", "b")
	row := func() (string, int) {
		y := a.layout().editY - 1
		return ansi.Strip(strings.Split(a.render(), "\n")[y]), y
	}
	for _, c := range []struct{ press, says string }{
		{press: "[Aa]", says: "1 / 2"},
		{press: "Alt+C", says: "1 / 3"},
		{press: "↓", says: "2 / 3"},
		{press: "↑", says: "1 / 3"},
	} {
		s, y := row()
		at := strings.Index(s, c.press)
		if at < 0 {
			t.Fatalf("no %s on %q", c.press, s)
		}
		a.press(ansi.StringWidth(s[:at]), y)
		if s, _ = row(); !strings.Contains(s, c.says) {
			t.Errorf("after a press on %s: %q, want %s", c.press, s, c.says)
		}
	}
	_, y := row()
	if a.press(a.layout().rightX+2, y); !inside(a).Find.Open() {
		t.Error("a press on the input closed the box")
	}
	if a.press(a.layout().rightX+8, y+2); inside(a).Find.Open() {
		t.Error("a press on the text left the box open")
	}
}
