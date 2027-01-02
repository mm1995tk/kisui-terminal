package tui_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// A key of the terminal reaches the editor with what is held with it: it runs the command
// that the settings give to that key, and to no other.
func TestKeysReachTheEditor(t *testing.T) {
	for _, c := range []struct {
		press tea.KeyPressMsg
		bound string
		runs  bool
	}{
		{press: tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl}, bound: "C-o", runs: true},
		{press: tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, bound: "S-tab", runs: true},
		{press: tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl | tea.ModAlt}, bound: "C-A-d", runs: true},
		{press: tea.KeyPressMsg{Code: tea.KeyPgUp, IsRepeat: true}, bound: "pageup", runs: true},
		{press: tea.KeyPressMsg{Code: 'x', ShiftedCode: 'X', Text: "X", Mod: tea.ModShift}, bound: "X", runs: true},
		{press: tea.KeyPressMsg{Code: tea.KeyF5}, bound: "F5", runs: true},
		{press: tea.KeyPressMsg{Code: tea.KeyF5, Mod: tea.ModSuper}, bound: "F5", runs: false},
		{press: tea.KeyPressMsg{Code: tea.KeyF5, Mod: tea.ModMeta}, bound: "F5", runs: false},
		{press: tea.KeyPressMsg{Code: tea.KeyF5, Mod: tea.ModHyper}, bound: "F5", runs: false},
	} {
		home := t.TempDir()
		config := filepath.Join(home, "shijimi-editor", "config.toml")
		text := "ui-language = \"ja\"\n[keys.normal]\n\"" + c.bound + "\" = \":copy-rel\"\n"
		if err := errors.Join(os.MkdirAll(filepath.Dir(config), 0o755), os.WriteFile(config, []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
		t.Setenv("XDG_CONFIG_HOME", home)
		a := newTestApp(t, "x\n")
		a.Update(c.press)
		if ran := inside(a).EditKeys.Register() == "a.txt"; ran != c.runs {
			t.Errorf("%s with %s bound: the command ran: %v, want %v", c.press, c.bound, ran, c.runs)
		}
	}
}

func TestTextReachesTheEditor(t *testing.T) {
	a := newTestApp(t, "")
	for _, m := range []tea.Msg{
		tea.KeyPressMsg{Code: 'i', Text: "i"},
		tea.KeyPressMsg{Code: 'a', Text: "a"},
		tea.KeyPressMsg{Code: 'a', ShiftedCode: 'A', Text: "A", Mod: tea.ModShift},
		tea.KeyPressMsg{Code: tea.KeySpace, Text: " "},
		tea.KeyPressMsg{Code: tea.KeyExtended, Text: "日本"},
		tea.KeyPressMsg{Code: tea.KeyEnter},
		tea.PasteMsg{Content: "pasted"},
	} {
		a.Update(m)
	}
	if got, want := a.core.Facts().Cur.Text().Buf.Text(), "aA 日本\npasted"; strings.TrimSuffix(got, "\n") != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// A press goes to the part of the screen that is drawn under the pointer, and to the row
// and the column in it.
func TestPressGoesToThePartUnderThePointer(t *testing.T) {
	text := strings.Repeat("0123456789\n", 9)
	for _, c := range []struct {
		name  string
		at    func(l layout) (x, y int)
		focus core.Focus
		cur   core.Pos
		copy  string
	}{
		{name: "tree", at: func(l layout) (int, int) { return 2, l.top + 3 }, focus: core.FocusExplorer, cur: core.Pos{Row: 0, Col: 0}, copy: ""},
		{name: "name in the title row", at: func(l layout) (int, int) { return l.rightX + 4, l.top }, focus: core.FocusChanges, cur: core.Pos{Row: 0, Col: 0}, copy: "a.txt"},
		{name: "text", at: func(l layout) (int, int) { return l.rightX + 4 + 5, l.editY + 1 }, focus: core.FocusEditor, cur: core.Pos{Row: 1, Col: 5}, copy: ""},
		{name: "terminal", at: func(l layout) (int, int) { return l.fullX + 3, l.panelY + 2 }, focus: core.FocusTerminal, cur: core.Pos{Row: 0, Col: 0}, copy: ""},
		{name: "line beside the tree", at: func(l layout) (int, int) { return l.sideW, l.top + 1 }, focus: core.FocusChanges, cur: core.Pos{Row: 0, Col: 0}, copy: ""},
		{name: "status line", at: func(l layout) (int, int) { return 3, l.statusY }, focus: core.FocusChanges, cur: core.Pos{Row: 0, Col: 0}, copy: ""},
	} {
		a := newTestApp(t, text)
		a.ShowTerm(true)
		a.settle()
		inside(a).Regions.SetFocus(core.FocusChanges) // where none of these goes
		a.click(c.at(a.layout()))
		f := a.core.Facts()
		if f.Focus != c.focus || f.Cur.Text().Buf.Cur != c.cur || inside(a).EditKeys.Register() != c.copy {
			t.Errorf("%s: focus %v, cursor %v, copied %q; want %v, %v, %q",
				c.name, f.Focus, f.Cur.Text().Buf.Cur, inside(a).EditKeys.Register(), c.focus, c.cur, c.copy)
		}
	}
}

// A drag stays with the part of the screen that the press was in, however far the pointer
// goes, and the release ends it.
func TestDragStaysInThePartOfThePress(t *testing.T) {
	a := newTestApp(t, strings.Repeat("hello\n", 10))
	a.ShowTerm(true)
	a.settle()
	b := a.core.Facts().Cur.Text().Buf
	x, y := textCell(a, 1, 2)
	a.press(x, y)
	a.drag(1, y+3) // over the tree
	if got, want := b.SelectedText(), "llo\nhello\nhello\nh"; got != want {
		t.Errorf("dragged over the tree: selected %q, want %q", got, want)
	}
	a.drag(x, a.layout().panelY+3) // over the terminal, where the text has gone past its end
	if got, want := b.SelectedText(), "llo"+strings.Repeat("\nhello", 8)+"\n"; got != want {
		t.Errorf("dragged over the terminal: selected %q, want %q", got, want)
	}
	a.drag(1, y+3)
	a.release(1, y+3)
	if inside(a).Regions.Focus() != core.FocusEditor {
		t.Errorf("the release went to the tree: focus %v", inside(a).Regions.Focus())
	}
	want := b.SelectedText()
	a.move(1, y+6)
	if got := b.SelectedText(); got != want {
		t.Errorf("motion after the release: selected %q, want %q", got, want)
	}
}

// A press on the tree does not turn into a selection of the text that it is dragged over.
func TestDragFromTheTreeLeavesTheText(t *testing.T) {
	a := newTestApp(t, strings.Repeat("hello\n", 20))
	l, b := a.layout(), a.core.Facts().Cur.Text().Buf
	a.press(2, l.top+3)
	x, y := textCell(a, 4, 3)
	a.drag(x, y)
	a.release(x, y)
	if got := b.SelectedText(); got != "" || b.Cur != (core.Pos{Row: 0, Col: 0}) || inside(a).Regions.Focus() != core.FocusExplorer {
		t.Errorf("selected %q, cursor %v, focus %v", got, b.Cur, inside(a).Regions.Focus())
	}
}

// A press on the other pane gives it the focus and puts the cursor under the pointer, and
// a drag goes on in it.
func TestPressAndDragInTheOtherPane(t *testing.T) {
	a, _ := splitApp(t)
	l := a.layout()
	if l.otherX >= l.rightX {
		t.Fatalf("setup: the left pane has the focus: %+v", l)
	}
	x := l.otherX + 3 // after the line numbers of a file of fewer than 10 lines
	a.press(x+1, l.editY)
	if inside(a).Desk.PaneSide() != 0 || a.core.Facts().Cur.Text().Buf.Cur != (core.Pos{Row: 0, Col: 1}) {
		t.Fatalf("pane %d, cursor %v", inside(a).Desk.PaneSide(), a.core.Facts().Cur.Text().Buf.Cur)
	}
	a.drag(x+2, l.editY)
	a.release(x+2, l.editY)
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "ne" {
		t.Errorf("selected %q, want %q of %q", got, "ne", "one")
	}
}

// A double click in the editor selects the word under the pointer, the range
// of `miw`; a single click selects nothing.
func TestDoubleClickSelectsWord(t *testing.T) {
	a := newTestApp(t, "foo.bar baz\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+5, l.editY // on "bar"
	click := func() {
		a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		a.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	}
	click()
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "" {
		t.Fatalf("a single click selected %q", got)
	}
	click()
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "bar" {
		t.Errorf("a double click selected %q, want %q", got, "bar")
	}
}

// In the gutter, and below the last line, a double click selects nothing.
func TestDoubleClickOutsideTextSelectsNothing(t *testing.T) {
	a := newTestApp(t, "foo bar\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	for _, c := range []struct{ x, y int }{
		{x: l.rightX, y: l.editY}, // the gutter
		{x: l.rightX + core.GutterWidth(a.core.Facts().Cur.Text().Buf) + 1, y: l.editY + 5}, // below the last line
	} {
		for range 2 {
			a.Update(tea.MouseClickMsg{X: c.x, Y: c.y, Button: tea.MouseLeft})
			a.Update(tea.MouseReleaseMsg{X: c.x, Y: c.y, Button: tea.MouseLeft})
		}
		if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "" {
			t.Errorf("(%d,%d) selected %q", c.x, c.y, got)
		}
	}
}

// Below the end of a file whose last line has words (no newline at its end),
// a double click selects nothing either.
func TestDoubleClickBelowTheLastWordsSelectsNothing(t *testing.T) {
	a := newTestApp(t, "foo bar")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+1, l.editY+5
	for range 2 {
		a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		a.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	}
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "" {
		t.Errorf("selected %q", got)
	}
}

// A terminal that says which button a drag holds (as kisui-terminal does)
// reports motion with no button once the button is up. If the release of a
// double click went missing, that motion ends the drag: the pointer does not
// go on selecting with no button held.
func TestMotionWithNoButtonEndsALostDrag(t *testing.T) {
	a := newTestApp(t, "foo.bar baz\nsecond line here\nthird\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+5, l.editY // on "bar"
	a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	a.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	a.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft}) // held, not moved
	want := a.core.Facts().Cur.Text().Buf.SelectedText()
	// the release is lost
	a.Update(tea.MouseMotionMsg{X: x + 3, Y: y + 1})
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != want {
		t.Errorf("selected %q after the button was up, want %q", got, want)
	}
}

// A terminal that never says which button a drag holds reports a drag as
// motion with no button; there, that motion still drags.
func TestMotionWithNoButtonDragsWhereTheTerminalNeverSaysTheButton(t *testing.T) {
	a := newTestApp(t, "foo.bar baz\nsecond line here\nthird\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf), l.editY
	a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	a.Update(tea.MouseMotionMsg{X: x + 2, Y: y})
	a.Update(tea.MouseReleaseMsg{X: x + 2, Y: y, Button: tea.MouseLeft})
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "foo" {
		t.Errorf("selected %q, want %q", got, "foo")
	}
}

// The line that a drag started on can be deleted while the button is held; the
// drag then goes on inside the text that is left.
func TestDragGoesOnInATextGotShorter(t *testing.T) {
	a := newTestApp(t, "a long first line\nb\nc\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+12, l.editY
	a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	keys(a, "x", "d")
	if got := a.core.Facts().Cur.Text().Buf.Text(); got != "b\nc\n" {
		t.Fatalf("setup: the text is %q", got)
	}
	a.Update(tea.MouseMotionMsg{X: x, Y: y + 1, Button: tea.MouseLeft})
	a.render()
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "\nc" {
		t.Errorf("selected %q", got)
	}
}
