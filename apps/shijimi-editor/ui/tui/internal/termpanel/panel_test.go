package termpanel

import (
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/mouse"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/vt"
)

func TestTermKeyBytes(t *testing.T) {
	cases := []struct {
		msg  core.Key
		app  bool
		want string
	}{
		{msg: textKey("a"), app: false, want: "a"},
		{msg: altKey("a"), app: false, want: "\x1ba"},
		{msg: core.Key{
			Code:        core.KeyEnter,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, app: false, want: "\r"},
		{msg: core.Key{
			Code:        'c',
			Mod:         core.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}, app: false, want: "\x03"},
		{msg: core.Key{
			Code:        core.KeyBackspace,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, app: false, want: "\x7f"},
		{msg: core.Key{
			Code:        core.KeyUp,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, app: false, want: "\x1b[A"},
		{msg: core.Key{
			Code:        core.KeyUp,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, app: true, want: "\x1bOA"},
		{msg: core.Key{
			Code:        core.KeyRight,
			Mod:         core.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}, app: false, want: "\x1b[1;5C"},
		{msg: core.Key{
			Code:        core.KeyDelete,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, app: false, want: "\x1b[3~"},
	}
	for _, c := range cases {
		if got := string(keyBytes(c.msg, c.app)); got != c.want {
			t.Errorf("%v: got %q want %q", c.msg, got, c.want)
		}
	}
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
	tm := New(home)
	tm.Focus()
	defer tm.Close()
	tm.Run("echo $FROM_PROFILE")

	deadline := time.After(5 * time.Second)
	for {
		rows := tm.draw(60, 12, true)
		if strings.Contains(stripANSI(strings.Join(rows, "\n")), "dotfile-ok") {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("output not found:\n%s", stripANSI(strings.Join(rows, "\n")))
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func writeFile(p, s string) error { return os.WriteFile(p, []byte(s), 0o644) }

func stripANSI(s string) string { return ansi.Strip(s) }

func TestRenderVTRowKeepsWideCharsAligned(t *testing.T) {
	v := vt.New(vt.Options{
		Cols:       12,
		Rows:       1,
		Scrollback: 0,
		Reply:      nil,
	})
	v.Write([]byte("日本語abc"))
	var sn vt.Snapshot
	v.Snapshot(&sn)
	for _, cx := range []int{-1, 0, 1, 9} {
		row := renderVTRow(sn.Cells[0], 12, cx)
		if got := ansi.StringWidth(row); got != 12 {
			t.Errorf("cursor %d: width = %d want 12", cx, got)
		}
		if got := strings.TrimRight(stripANSI(row), " "); got != "日本語abc" {
			t.Errorf("cursor %d: text = %q", cx, got)
		}
	}
}

// Output from a real shell on a real PTY can be scrolled back through.
func TestTerminalScrollback(t *testing.T) {
	t.Setenv("SHELL", "/bin/sh")
	tm := New(t.TempDir())
	tm.Focus()
	defer tm.Close()
	tm.Run("seq 1 100; echo マーカー-$((1+1))")

	deadline := time.After(5 * time.Second)
	for {
		if strings.Contains(stripANSI(strings.Join(tm.draw(40, 12, true), "\n")), "マーカー-2") {
			break
		}
		select {
		case <-deadline:
			t.Fatal("output not found")
		case <-time.After(20 * time.Millisecond):
		}
	}
	tab := tm.cur()
	if tab.vt.Scrollback() < 50 {
		t.Fatalf("scrollback = %d", tab.vt.Scrollback())
	}
	tm.Wheel(mouse.Event{
		Button: mouse.WheelUp,
		Action: mouse.Press,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}, 0, 0, -3)
	tm.draw(40, 12, true)
	if tab.snap.Offset != 3 {
		t.Fatalf("offset = %d", tab.snap.Offset)
	}
}

func TestRenderVTRowKeepsWidthWhenHostDrawsDifferently(t *testing.T) {
	cells := []vt.Cell{{
		Rune:  'a',
		Comb:  "‍‍",
		Width: 1,
		FG:    0,
		BG:    0,
		Attr:  0,
	}, {
		Rune:  'b',
		Width: 1,
		Comb:  "",
		FG:    0,
		BG:    0,
		Attr:  0,
	}}
	for _, w := range []int{2, 5} {
		if got := ansi.StringWidth(renderVTRow(cells, w, -1)); got != w {
			t.Errorf("w=%d: width = %d", w, got)
		}
	}
}

func TestRenderVTRowCursorOnDefaultCell(t *testing.T) {
	tv := vt.New(vt.Options{
		Cols:       10,
		Rows:       1,
		Scrollback: 0,
		Reply:      nil,
	})
	tv.Write([]byte("a"))
	var s vt.Snapshot
	tv.Snapshot(&s)
	row := renderVTRow(s.Cells[0], 10, s.CursorX)
	if !strings.Contains(row, sgr(0, 0, 0, true)) {
		t.Fatalf("cursor cell not drawn: %q", row)
	}
	if sgr(0, 0, 0, true) == sgr(0, 0, 0, false) {
		t.Fatal("cursor on a default cell looks the same as without it")
	}
}

func TestTerminalHasOneShell(t *testing.T) {
	tm := New(t.TempDir())
	// F2 and Ctrl+PgUp/PgDn no longer manage tabs; with no PTY they are only written.
	termTab2 := termTab{
		id: 1,
		vt: vt.New(vt.Options{
			Cols:       20,
			Rows:       5,
			Scrollback: 0,
			Reply:      nil,
		}),
		sess:  nil,
		cols:  0,
		rows:  0,
		title: "",
		snap:  emptySnapshot(),
	}
	tm.sh = &termTab2
	for _, k := range []core.Key{{
		Code:        core.KeyF2,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	}, {
		Code:        core.KeyPgDown,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}} {
		tm.Key(k)
	}
	if tm.sh == nil || tm.sh.id != 1 || tm.nextID != 0 {
		t.Fatal("a key started another shell")
	}
	// when the shell exits the panel has none, until it is focused again
	tm.Update(DoneMsg{ID: 1, Err: nil})
	if tm.sh != nil {
		t.Fatal("exited shell kept")
	}
}

// draw is Fit then Render, as a frame does.
func (t *Panel) draw(w, h int, focused bool) []string {
	t.Fit(w, h)
	return t.Render(w, h, focused)
}

// textKey is a key press that types s.
func textKey(s string) core.Key {
	r, _ := utf8.DecodeRuneInString(s)
	return core.Key{
		Code:        r,
		Text:        s,
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	}
}

// altKey is Alt held with the key that types s.
func altKey(s string) core.Key {
	r, _ := utf8.DecodeRuneInString(s)
	return core.Key{
		Code:        r,
		Mod:         core.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
}

func TestTerminalSelectionRendersReversed(t *testing.T) {
	cells := make([]vt.Cell, 4)
	for i, r := range "abcd" {
		cells[i] = vt.Cell{
			Rune:  r,
			Width: 1,
			Comb:  "",
			FG:    0,
			BG:    0,
			Attr:  0,
		}
	}
	plain := renderVTRowSel(cells, 4, -1, 0, 0)
	sel := renderVTRowSel(cells, 4, -1, 1, 3)
	if plain == sel || ansi.Strip(sel) != "abcd" {
		t.Fatalf("plain = %q sel = %q", plain, sel)
	}
}
