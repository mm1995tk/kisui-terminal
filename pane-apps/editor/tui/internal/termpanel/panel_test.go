package termpanel_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/mouse"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/termpanel"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/vt"
)

// showing is a panel, w cells wide and with h rows of a program, of a program that has
// printed out.
func showing(w, h int, out string) *termpanel.Panel {
	v := vt.New(vt.Options{Cols: w, Rows: h, Scrollback: 0, Reply: nil})
	v.Write([]byte(out))
	tm := termpanel.New("")
	tm.Attach(v)
	tm.Fit(w, h+2)
	return tm
}

// rows is the rows of the program as the panel draws them.
func rows(tm *termpanel.Panel, w, h int, focused bool) []string {
	tm.Fit(w, h+2)
	return tm.Render(w, h+2, focused)[2:]
}

// cells is the cells of row, w cells wide, as the terminal that gets it shows them.
func cells(row string, w int) []vt.Cell {
	v := vt.New(vt.Options{Cols: w, Rows: 1, Scrollback: 0, Reply: nil})
	v.Write([]byte(row))
	var s vt.Snapshot
	v.Snapshot(&s)
	return s.Cells[0]
}

// waitFor draws tm until done says so of the rows of the program.
func waitFor(t *testing.T, tm *termpanel.Panel, w, h int, done func(text string) bool) {
	t.Helper()
	late := time.After(10 * time.Second)
	for {
		text := ansi.Strip(strings.Join(rows(tm, w, h, true), "\n"))
		if done(text) {
			return
		}
		select {
		case <-late:
			t.Fatalf("output not found:\n%s", text)
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// A key reaches the program as the bytes that an xterm sends for it.
func TestKeysReachTheProgram(t *testing.T) {
	code := func(c rune, mod core.Mod) core.Key {
		return core.Key{Code: c, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: mod, Repeat: false}
	}
	cases := []struct {
		key  core.Key
		want string
	}{
		{key: textKey("a"), want: "a"},
		{key: code('a', core.ModAlt), want: "\x1ba"},
		{key: code(core.KeyEnter, 0), want: "\r"},
		{key: code('c', core.ModCtrl), want: "\x03"},
		{key: code(core.KeySpace, core.ModCtrl), want: "\x00"},
		{key: code(core.KeyBackspace, 0), want: "\x7f"},
		{key: code(core.KeyTab, core.ModShift), want: "\x1b[Z"},
		{key: code(core.KeyUp, 0), want: "\x1b[A"},
		{key: code(core.KeyRight, core.ModCtrl), want: "\x1b[1;5C"},
		{key: code(core.KeyDelete, 0), want: "\x1b[3~"},
		{key: code(core.KeyPgUp, core.ModShift), want: "\x1b[5;2~"},
		{key: code(core.KeyF1, 0), want: "\x1bOP"},
		{key: code(core.KeyF2, 0), want: "\x1bOQ"},
		{key: code(core.KeyF5, core.ModAlt), want: "\x1b[15;3~"},
	}
	keys, want := make([]core.Key, len(cases)), make([]string, len(cases))
	for i, c := range cases {
		keys[i], want[i] = c.key, c.want
	}
	got := received(t, "", keys)
	for i, c := range cases {
		if got[i] != want[i] {
			t.Errorf("%s: got %q want %q", c.key, got[i], want[i])
		}
	}
	// a program that asked for application cursor keys
	up := code(core.KeyUp, 0)
	if got := received(t, "\x1b[?1h", []core.Key{up, code(core.KeyUp, core.ModCtrl)}); got[0] != "\x1bOA" || got[1] != "\x1b[1;5A" {
		t.Errorf("in application mode: %q", got)
	}
}

// received is what a program that printed out gets for each of keys.
func received(t *testing.T, out string, keys []core.Key) []string {
	t.Helper()
	const between = "|" // typed after each key
	dir := t.TempDir()
	got, shell := filepath.Join(dir, "got"), filepath.Join(dir, "shell")
	if err := writeFile(filepath.Join(dir, "out"), out+"ready"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shell, []byte("#!/bin/sh\ncd "+dir+"\nstty raw -echo\ncat out\nexec cat >got\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", shell)
	tm := termpanel.New(dir)
	if err := tm.Focus(); err != nil {
		t.Fatal(err)
	}
	defer tm.Close()
	waitFor(t, tm, 40, 5, func(text string) bool { return strings.Contains(text, "ready") })
	for _, k := range keys {
		tm.Key(k)
		tm.Key(textKey(between))
	}
	var all []string
	waitFor(t, tm, 40, 5, func(string) bool {
		b, _ := os.ReadFile(got)
		all = strings.SplitAfter(string(b), between)
		return len(all) > len(keys)
	})
	for i, s := range all {
		all[i] = strings.TrimSuffix(s, between)
	}
	return all
}

// A real shell on a real PTY: login-shell startup files must run.
func TestTerminalRunsLoginShell(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("ENV", "")
	if err := writeFile(home+"/.profile", "export FROM_PROFILE=dotfile-ok\n"); err != nil {
		t.Fatal(err)
	}
	tm := termpanel.New(home)
	tm.Focus()
	defer tm.Close()
	tm.Run("echo $FROM_PROFILE")
	waitFor(t, tm, 60, 10, func(text string) bool { return strings.Contains(text, "dotfile-ok") })
}

func writeFile(p, s string) error { return os.WriteFile(p, []byte(s), 0o644) }

// Output from a real shell on a real PTY can be scrolled back through.
func TestTerminalScrollback(t *testing.T) {
	t.Setenv("SHELL", "/bin/sh")
	tm := termpanel.New(t.TempDir())
	tm.Focus()
	defer tm.Close()
	tm.Run("seq 1 100; echo マーカー-$((1+1))")
	waitFor(t, tm, 40, 10, func(text string) bool { return strings.Contains(text, "マーカー-2") })
	before := rows(tm, 40, 10, false)
	wheel := mouse.Event{Button: mouse.WheelUp, Action: mouse.Press, Region: 0, Row: 0, Col: 0, Shift: false, Alt: false, Ctrl: false, Clicks: 0}
	tm.Wheel(wheel, 0, 0, -3)
	after := rows(tm, 40, 10, false)
	for i := range 7 {
		if ansi.Strip(after[i+3]) != ansi.Strip(before[i]) {
			t.Fatalf("row %d after the wheel = %q, want %q", i+3, ansi.Strip(after[i+3]), ansi.Strip(before[i]))
		}
	}
	tm.Wheel(wheel, 0, 0, -60)
	waitFor(t, tm, 40, 10, func(text string) bool { return strings.Contains(text, "\n31 ") })
}

// Every row is as wide as the panel, wherever the cursor is and however wide the host
// terminal draws a character.
func TestRowsKeepTheWidthOfThePanel(t *testing.T) {
	for _, out := range []string{
		"日本語abc",
		"日本語abc\r",         // the cursor on the first half of a wide character
		"日本語abc\r\x1b[C",   // on the second half
		"日本語abc\x1b[1;10H", // after the text
		"a\u200d\u200db",   // joiners that join nothing
	} {
		for _, w := range []int{12, 17} {
			for _, focused := range []bool{true, false} {
				row := rows(showing(w, 1, out), w, 1, focused)[0]
				if got := ansi.StringWidth(row); got != w {
					t.Errorf("%q in %d cells, focused %v: width = %d", out, w, focused, got)
				}
			}
		}
	}
	if got := strings.TrimRight(ansi.Strip(rows(showing(12, 1, "日本語abc"), 12, 1, true)[0]), " "); got != "日本語abc" {
		t.Errorf("text = %q", got)
	}
}

// The cursor shows on a cell that nothing was written to, while the panel has the keys.
func TestCursorOnABlankCell(t *testing.T) {
	tm := showing(10, 1, "a")
	with, without := cells(rows(tm, 10, 1, true)[0], 10), cells(rows(tm, 10, 1, false)[0], 10)
	for x := range with {
		if got, want := with[x] != without[x], x == 1; got != want { // the cell after the text
			t.Errorf("the cursor is drawn on cell %d: %v, want %v", x, got, want)
		}
	}
}

func TestTerminalHasOneShell(t *testing.T) {
	v := vt.New(vt.Options{Cols: 20, Rows: 5, Scrollback: 0, Reply: nil})
	v.Write([]byte("the first shell"))
	tm := termpanel.New(t.TempDir())
	id := tm.Attach(v)
	// F2 and Ctrl+PgUp/PgDn no longer manage tabs; with no PTY they are only written.
	for _, k := range []core.Key{
		{Code: core.KeyF2, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: 0, Repeat: false},
		{Code: core.KeyPgDown, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: core.ModCtrl, Repeat: false},
	} {
		tm.Key(k)
	}
	if got := ansi.Strip(rows(tm, 20, 5, true)[0]); !strings.Contains(got, "the first shell") {
		t.Fatalf("a key started another shell: %q", got)
	}
	// the end of another shell is not this one's
	tm.Update(termpanel.DoneMsg{ID: id + 1, Err: nil})
	if !tm.Running() {
		t.Fatal("the end of another shell ended this one")
	}
	// when the shell exits the panel has none, until it is focused again
	tm.Update(termpanel.DoneMsg{ID: id, Err: nil})
	if tm.Running() {
		t.Fatal("exited shell kept")
	}
}

// textKey is a key press that types s.
func textKey(s string) core.Key {
	r, _ := utf8.DecodeRuneInString(s)
	return core.Key{Code: r, ShiftedCode: 0, BaseCode: 0, Text: s, Mod: 0, Repeat: false}
}

// The text that the mouse selects is drawn reversed, and what is around it stays.
func TestTerminalSelectionRendersReversed(t *testing.T) {
	tm := showing(4, 1, "abcd")
	plain := cells(rows(tm, 4, 1, false)[0], 4)
	at := func(action mouse.Action, x int) termpanel.PointerResult {
		return tm.Pointer(mouse.Event{Button: mouse.Left, Action: action, Region: mouse.RegionTerminal, Row: 0, Col: x, Shift: false, Alt: false, Ctrl: false, Clicks: 0}, true)
	}
	at(mouse.Press, 1)
	at(mouse.Motion, 2)
	if got := at(mouse.Release, 2).Copied; got != "bc" {
		t.Fatalf("selected %q, want %q", got, "bc")
	}
	row := rows(tm, 4, 1, false)[0]
	if got := ansi.Strip(row); got != "abcd" {
		t.Errorf("text = %q, want %q", got, "abcd")
	}
	sel := cells(row, 4)
	for x, want := range []bool{false, true, true, false} {
		p, s := plain[x], sel[x]
		if got := s.FG == p.BG && s.BG == p.FG; got != want || s.Rune != p.Rune {
			t.Errorf("cell %d is reversed: %v, want %v (%+v, %+v without the selection)", x, got, want, s, p)
		}
	}
}

func TestTerminalDefaultColorsFollowTheme(t *testing.T) {
	defer theme.Apply(core.DefaultTheme())
	for _, editorBg := range []string{"#1e1e1e", "#ffffff"} {
		th := *core.DefaultTheme()
		th.EditorBg = editorBg
		theme.Apply(&th)
		bg := theme.HexRGB(editorBg)
		want := fmt.Sprintf("48;2;%d;%d;%d", bg[0], bg[1], bg[2])
		if got := rows(showing(4, 1, "a"), 4, 1, false)[0]; !strings.Contains(got, want) || strings.Contains(got, "48;2;0;0;0") {
			t.Errorf("%s: a cell with no color of its own is drawn as %q, want the background %s", editorBg, got, want)
		}
	}
}
