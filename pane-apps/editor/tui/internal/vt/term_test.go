package vt_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/vt"
)

func newT(cols, rows int) (*vt.Term, *bytes.Buffer) {
	var reply bytes.Buffer
	return vt.New(vt.Options{
		Cols:       cols,
		Rows:       rows,
		Reply:      &reply,
		Scrollback: 0,
	}), &reply
}

func snap(t *vt.Term) *vt.Snapshot {
	snapshot := vt.Snapshot{
		Cols:          0,
		Rows:          0,
		Cells:         nil,
		CursorX:       0,
		CursorY:       0,
		CursorVisible: false,
		Offset:        0,
		Scrollback:    0,
		Top:           0,
		Title:         "",
		Modes: vt.Modes{
			AppCursor:   false,
			AltScreen:   false,
			Bracketed:   false,
			FocusEvents: false,
			Mouse:       0,
			MouseSGR:    false,
		},
	}
	s := &snapshot
	t.Snapshot(s)
	return s
}

// rowText joins the characters of row y; wide characters count once.
func rowText(s *vt.Snapshot, y int) string {
	var sb strings.Builder
	for _, c := range s.Cells[y] {
		if c.Width == 0 {
			continue
		}
		if c.Rune == 0 {
			sb.WriteByte(' ')
		} else {
			sb.WriteString(c.Text())
		}
	}
	return strings.TrimRight(sb.String(), " ")
}

func TestWideCharsTakeTwoCells(t *testing.T) {
	term, _ := newT(10, 3)
	term.Write([]byte("日本語a"))
	s := snap(term)
	if s.CursorX != 7 || s.CursorY != 0 {
		t.Fatalf("cursor = %d,%d want 7,0", s.CursorX, s.CursorY)
	}
	for i, w := range []int8{2, 0, 2, 0, 2, 0, 1} {
		if s.Cells[0][i].Width != w {
			t.Errorf("cell %d width = %d want %d", i, s.Cells[0][i].Width, w)
		}
	}
	if got := rowText(s, 0); got != "日本語a" {
		t.Fatalf("row = %q", got)
	}
}

func TestWideCharWrapsAtLastColumn(t *testing.T) {
	term, _ := newT(5, 3)
	term.Write([]byte("abcd日"))
	s := snap(term)
	if rowText(s, 0) != "abcd" || rowText(s, 1) != "日" {
		t.Fatalf("rows = %q %q", rowText(s, 0), rowText(s, 1))
	}
	if s.CursorX != 2 || s.CursorY != 1 {
		t.Fatalf("cursor = %d,%d want 2,1", s.CursorX, s.CursorY)
	}
}

func TestOverwritingHalfOfWideCharBlanksIt(t *testing.T) {
	term, _ := newT(6, 2)
	term.Write([]byte("日本\x1b[1;2Hx"))
	s := snap(term)
	if got := rowText(s, 0); got != " x本" {
		t.Fatalf("row = %q", got)
	}
}

func TestCombiningMarkJoinsPreviousCell(t *testing.T) {
	term, _ := newT(6, 2)
	term.Write([]byte("éx"))
	s := snap(term)
	if got := s.Cells[0][0].Text(); got != "é" {
		t.Fatalf("cell = %q", got)
	}
	if s.CursorX != 2 {
		t.Fatalf("cursor x = %d", s.CursorX)
	}
}

func TestSplitUTF8AcrossWrites(t *testing.T) {
	term, _ := newT(6, 2)
	b := []byte("あ")
	term.Write(b[:1])
	term.Write(b[1:2])
	term.Write(b[2:])
	if got := rowText(snap(term), 0); got != "あ" {
		t.Fatalf("row = %q", got)
	}
}

func TestScrollbackKeepsLinesThatScrolledOff(t *testing.T) {
	term, _ := newT(10, 3)
	for i := 1; i <= 6; i++ {
		fmt.Fprintf(term, "line%d\r\n", i)
	}
	if n := term.Scrollback(); n != 4 {
		t.Fatalf("scrollback = %d want 4", n)
	}
	if got := rowText(snap(term), 0); got != "line5" {
		t.Fatalf("live top = %q", got)
	}
	term.ScrollView(2)
	s := snap(term)
	if rowText(s, 0) != "line3" || rowText(s, 2) != "line5" || s.Offset != 2 || s.CursorVisible {
		t.Fatalf("view = %q %q off=%d cur=%v", rowText(s, 0), rowText(s, 2), s.Offset, s.CursorVisible)
	}
	// New output keeps the scrolled view where it is.
	term.Write([]byte("line7\r\n"))
	if got := rowText(snap(term), 0); got != "line3" {
		t.Fatalf("view moved: %q", got)
	}
	if got := term.ScrollView(100); got != term.Scrollback() {
		t.Fatalf("view not clamped: %d", got)
	}
	term.ScrollToBottom()
	if snap(term).Offset != 0 {
		t.Fatal("not at bottom")
	}
}

func TestScrollbackLimit(t *testing.T) {
	term := vt.New(vt.Options{
		Cols:       5,
		Rows:       2,
		Scrollback: 10,
		Reply:      nil,
	})
	for i := range 100 {
		fmt.Fprintf(term, "%d\r\n", i)
	}
	if n := term.Scrollback(); n < 10 || n > 13 {
		t.Fatalf("scrollback = %d", n)
	}
	off := vt.New(vt.Options{
		Cols:       5,
		Rows:       2,
		Scrollback: -1,
		Reply:      nil,
	})
	off.Write([]byte("a\r\nb\r\nc\r\n"))
	if off.Scrollback() != 0 {
		t.Fatal("scrollback not disabled")
	}
}

func TestAltScreenHasNoScrollbackAndRestores(t *testing.T) {
	term, _ := newT(10, 3)
	term.Write([]byte("main\r\n"))
	term.Write([]byte("\x1b[?1049h\x1b[Halt\r\n\r\n\r\n\r\n"))
	s := snap(term)
	if !s.Modes.AltScreen || term.Scrollback() != 0 {
		t.Fatalf("alt=%v sb=%d", s.Modes.AltScreen, term.Scrollback())
	}
	term.Write([]byte("\x1b[?1049l"))
	s = snap(term)
	if s.Modes.AltScreen || rowText(s, 0) != "main" || s.CursorY != 1 {
		t.Fatalf("restore: alt=%v row=%q cy=%d", s.Modes.AltScreen, rowText(s, 0), s.CursorY)
	}
}

func TestSGR(t *testing.T) {
	term, _ := newT(20, 2)
	term.Write([]byte("\x1b[1;31ma\x1b[38;5;200;48;2;1;2;3mb\x1b[38:2::9:8:7mc\x1b[0md\x1b[7;4me"))
	s := snap(term)
	a, b, c, d, e := s.Cells[0][0], s.Cells[0][1], s.Cells[0][2], s.Cells[0][3], s.Cells[0][4]
	if i, _ := a.FG.Index(); i != 1 || a.Attr != vt.AttrBold {
		t.Errorf("a: %+v", a)
	}
	if i, _ := b.FG.Index(); i != 200 {
		t.Errorf("b fg: %+v", b)
	}
	if r, g, bl, ok := b.BG.Components(); !ok || r != 1 || g != 2 || bl != 3 {
		t.Errorf("b bg: %+v", b)
	}
	if r, g, bl, ok := c.FG.Components(); !ok || r != 9 || g != 8 || bl != 7 {
		t.Errorf("c fg: %+v", c)
	}
	if !d.FG.IsDefault() || d.Attr != 0 {
		t.Errorf("d: %+v", d)
	}
	if e.Attr != vt.AttrReverse|vt.AttrUnderline {
		t.Errorf("e: %+v", e)
	}
}

func TestUnderlineColorArgumentsAreSkipped(t *testing.T) {
	term, _ := newT(10, 1)
	term.Write([]byte("\x1b[58;2;1;2;3;31ma"))
	if i, ok := snap(term).Cells[0][0].FG.Index(); !ok || i != 1 {
		t.Fatal("31 after 58;2;r;g;b not applied")
	}
}

func TestEraseUsesCurrentBackground(t *testing.T) {
	term, _ := newT(5, 2)
	term.Write([]byte("\x1b[44m\x1b[2J"))
	if i, ok := snap(term).Cells[1][4].BG.Index(); !ok || i != 4 {
		t.Fatal("erased cell lost background")
	}
}

func TestScrollRegion(t *testing.T) {
	term, _ := newT(5, 5)
	term.Write([]byte("1\r\n2\r\n3\r\n4\r\n5"))
	term.Write([]byte("\x1b[2;4r\x1b[4;1H\n"))
	s := snap(term)
	got := []string{rowText(s, 0), rowText(s, 1), rowText(s, 2), rowText(s, 3), rowText(s, 4)}
	want := []string{"1", "3", "4", "", "5"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rows = %q want %q", got, want)
		}
	}
	if term.Scrollback() != 0 {
		t.Fatal("partial region must not feed the scrollback")
	}
}

func TestInsertDeleteLinesAndChars(t *testing.T) {
	term, _ := newT(6, 3)
	term.Write([]byte("abcdef\r\nxyz\r\n123\x1b[1;2H\x1b[2P"))
	if got := rowText(snap(term), 0); got != "adef" {
		t.Fatalf("DCH: %q", got)
	}
	term.Write([]byte("\x1b[1;2H\x1b[@"))
	if got := rowText(snap(term), 0); got != "a def" {
		t.Fatalf("ICH: %q", got)
	}
	term.Write([]byte("\x1b[2;1H\x1b[L"))
	s := snap(term)
	if rowText(s, 1) != "" || rowText(s, 2) != "xyz" {
		t.Fatalf("IL: %q %q", rowText(s, 1), rowText(s, 2))
	}
	term.Write([]byte("\x1b[M"))
	if got := rowText(snap(term), 1); got != "xyz" {
		t.Fatalf("DL: %q", got)
	}
}

func TestDECGraphics(t *testing.T) {
	term, _ := newT(5, 1)
	term.Write([]byte("\x1b(0lqk\x1b(Bq"))
	if got := rowText(snap(term), 0); got != "┌─┐q" {
		t.Fatalf("row = %q", got)
	}
}

func TestRepliesGoToWriter(t *testing.T) {
	term, reply := newT(20, 10)
	term.Write([]byte("\x1b[3;5H\x1b[6n\x1b[5n\x1b[c"))
	if got := reply.String(); got != "\x1b[3;5R\x1b[0n\x1b[?62;22c" {
		t.Fatalf("reply = %q", got)
	}
}

func TestModes(t *testing.T) {
	term, _ := newT(10, 3)
	term.Write([]byte("\x1b[?1h\x1b[?2004h\x1b[?1002h\x1b[?1006h"))
	m := term.Modes()
	if !m.AppCursor || !m.Bracketed || m.Mouse != vt.MouseDrag || !m.MouseSGR {
		t.Fatalf("modes = %+v", m)
	}
	term.Write([]byte("\x1b[?2004l\x1b[?1002l"))
	m = term.Modes()
	if m.Bracketed || m.Mouse != vt.MouseOff {
		t.Fatalf("modes = %+v", m)
	}
}

func TestTitle(t *testing.T) {
	term, _ := newT(10, 3)
	term.Write([]byte("\x1b]0;hello 世界\x07"))
	if term.Title() != "hello 世界" {
		t.Fatalf("title = %q", term.Title())
	}
	term.Write([]byte("\x1b]2;two\x1b\\"))
	if term.Title() != "two" {
		t.Fatalf("title = %q", term.Title())
	}
}

func TestCursorVisibility(t *testing.T) {
	term, _ := newT(10, 3)
	term.Write([]byte("\x1b[?25l"))
	if snap(term).CursorVisible {
		t.Fatal("cursor should be hidden")
	}
}

func TestResizeMovesTopLinesToScrollbackAndBack(t *testing.T) {
	term, _ := newT(10, 4)
	term.Write([]byte("a\r\nb\r\nc\r\nd"))
	term.Resize(10, 2)
	s := snap(term)
	if rowText(s, 0) != "c" || rowText(s, 1) != "d" || term.Scrollback() != 2 || s.CursorY != 1 {
		t.Fatalf("shrink: %q %q sb=%d cy=%d", rowText(s, 0), rowText(s, 1), term.Scrollback(), s.CursorY)
	}
	term.Resize(10, 4)
	s = snap(term)
	if rowText(s, 0) != "a" || rowText(s, 3) != "d" || s.CursorY != 3 || term.Scrollback() != 0 {
		t.Fatalf("grow: %q %q sb=%d cy=%d", rowText(s, 0), rowText(s, 3), term.Scrollback(), s.CursorY)
	}
}

func TestResizeNarrowerCutsWideCharCleanly(t *testing.T) {
	term, _ := newT(6, 2)
	term.Write([]byte("abc日"))
	term.Resize(4, 2)
	s := snap(term)
	if got := rowText(s, 0); got != "abc" {
		t.Fatalf("row = %q", got)
	}
}

func TestAutowrapOffOverwritesLastColumn(t *testing.T) {
	term, _ := newT(3, 2)
	term.Write([]byte("\x1b[?7labcde"))
	s := snap(term)
	if rowText(s, 0) != "abe" || rowText(s, 1) != "" {
		t.Fatalf("rows = %q %q", rowText(s, 0), rowText(s, 1))
	}
}

func TestRepeatAndTabs(t *testing.T) {
	term, _ := newT(20, 1)
	term.Write([]byte("a\x1b[3b\tb"))
	if got := rowText(snap(term), 0); got != "aaaa    b" {
		t.Fatalf("row = %q", got)
	}
}

func TestEncodeMouse(t *testing.T) {
	asks := map[vt.MouseMode]string{ // what a program sends to ask for the mouse
		vt.MouseOff: "", vt.MouseClick: "\x1b[?1000h", vt.MouseDrag: "\x1b[?1002h", vt.MouseAny: "\x1b[?1003h",
	}
	cases := []struct {
		name string
		mode vt.MouseMode
		sgr  bool
		ev   vt.MouseEvent
		want string
	}{
		{name: "off", mode: vt.MouseOff, sgr: true, ev: vt.MouseEvent{
			Button: vt.ButtonLeft,
			Action: 0,
			X:      0,
			Y:      0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: ""},
		{name: "sgr press", mode: vt.MouseClick, sgr: true, ev: vt.MouseEvent{
			Button: vt.ButtonLeft,
			X:      4,
			Y:      9,
			Action: 0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: "\x1b[<0;5;10M"},
		{name: "sgr release", mode: vt.MouseClick, sgr: true, ev: vt.MouseEvent{
			Button: vt.ButtonLeft,
			Action: vt.MouseRelease,
			X:      4,
			Y:      9,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: "\x1b[<0;5;10m"},
		{name: "sgr wheel", mode: vt.MouseClick, sgr: true, ev: vt.MouseEvent{
			Button: vt.WheelUp,
			X:      0,
			Y:      0,
			Action: 0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: "\x1b[<64;1;1M"},
		{name: "sgr ctrl right", mode: vt.MouseClick, sgr: true, ev: vt.MouseEvent{
			Button: vt.ButtonRight,
			Ctrl:   true,
			Action: 0,
			X:      0,
			Y:      0,
			Shift:  false,
			Alt:    false,
		}, want: "\x1b[<18;1;1M"},
		{name: "motion ignored in click mode", mode: vt.MouseClick, sgr: true, ev: vt.MouseEvent{
			Button: vt.ButtonLeft,
			Action: vt.MouseMotion,
			X:      0,
			Y:      0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: ""},
		{name: "drag motion", mode: vt.MouseDrag, sgr: true, ev: vt.MouseEvent{
			Button: vt.ButtonLeft,
			Action: vt.MouseMotion,
			X:      1,
			Y:      0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: "\x1b[<32;2;1M"},
		{name: "bare motion needs any", mode: vt.MouseDrag, sgr: true, ev: vt.MouseEvent{
			Button: vt.ButtonNone,
			Action: vt.MouseMotion,
			X:      0,
			Y:      0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: ""},
		{name: "any motion", mode: vt.MouseAny, sgr: true, ev: vt.MouseEvent{
			Button: vt.ButtonNone,
			Action: vt.MouseMotion,
			X:      0,
			Y:      0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: "\x1b[<35;1;1M"},
		{name: "legacy press", mode: vt.MouseClick, sgr: false, ev: vt.MouseEvent{
			Button: vt.ButtonLeft,
			X:      1,
			Y:      2,
			Action: 0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: "\x1b[M" + string([]byte{32, 34, 35})},
		{name: "legacy release", mode: vt.MouseClick, sgr: false, ev: vt.MouseEvent{
			Button: vt.ButtonLeft,
			Action: vt.MouseRelease,
			X:      0,
			Y:      0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: "\x1b[M#!!"},
		{name: "legacy out of range", mode: vt.MouseClick, sgr: false, ev: vt.MouseEvent{
			Button: vt.ButtonLeft,
			X:      300,
			Action: 0,
			Y:      0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}, want: ""},
	}
	for _, c := range cases {
		term, _ := newT(20, 5)
		term.Write([]byte(asks[c.mode]))
		if c.sgr {
			term.Write([]byte("\x1b[?1006h"))
		}
		got := string(term.EncodeMouse(c.ev))
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestEmojiClustersTakeTheirDrawnWidth(t *testing.T) {
	for _, s := range []string{"❤️", "👨‍👩‍👧", "👍\U0001f3fd"} {
		term, _ := newT(10, 2)
		term.Write([]byte(s + "x"))
		sn := snap(term)
		if sn.Cells[0][0].Width != 2 || sn.Cells[0][1].Width != 0 || sn.Cells[0][2].Text() != "x" || sn.CursorX != 3 {
			t.Errorf("%q: widths %d,%d cell2=%q cursor=%d", s, sn.Cells[0][0].Width, sn.Cells[0][1].Width, sn.Cells[0][2].Text(), sn.CursorX)
		}
	}
}

func TestControlCharactersAreNotStored(t *testing.T) {
	term, _ := newT(10, 2)
	term.Write([]byte("a\u009bb\u007f\u0085c​d"))
	sn := snap(term)
	if got := rowText(sn, 0); got != "abcd" {
		t.Fatalf("row = %q", got)
	}
	for _, c := range sn.Cells[0] {
		if c.Comb != "" {
			t.Fatalf("combining text stored: %q", c.Comb)
		}
	}
}

func TestOSC52CopyIsTakenOnce(t *testing.T) {
	term, _ := newT(10, 3)
	term.Write([]byte("\x1b]52;c;5pel5pys6Kqe\x07"))
	if c, ok := term.TakeClipboard(); !ok || c.Text != "日本語" || c.TooLarge {
		t.Fatalf("TakeClipboard = %+v, %v; want 日本語", c, ok)
	}
	if _, ok := term.TakeClipboard(); ok {
		t.Fatal("TakeClipboard returned the copy twice")
	}
}

func TestOSC52Variants(t *testing.T) {
	cases := []struct {
		name, in string
		want     string // "" = nothing to take
	}{
		{name: "ST terminator", in: "\x1b]52;c;aGVsbG8=\x1b\\", want: "hello"},
		{name: "no padding", in: "\x1b]52;c;aGVsbG8\x07", want: "hello"},
		{name: "query", in: "\x1b]52;c;?\x07", want: ""},
		{name: "empty clears", in: "\x1b]52;c;\x07", want: ""},
		{name: "bad base64", in: "\x1b]52;c;@@@\x07", want: ""},
		{name: "last one wins", in: "\x1b]52;c;Zmlyc3Q=\x07\x1b]52;c;c2Vjb25k\x07", want: "second"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			term, _ := newT(10, 3)
			term.Write([]byte(tc.in))
			c, ok := term.TakeClipboard()
			if tc.want == "" {
				if ok {
					t.Fatalf("took %+v, want nothing", c)
				}
				return
			}
			if !ok || c.Text != tc.want {
				t.Fatalf("TakeClipboard = %+v, %v; want %q", c, ok, tc.want)
			}
		})
	}
}

func TestOSC52LargeCopy(t *testing.T) {
	term, _ := newT(10, 3)
	text := strings.Repeat("あいう", 100_000) // 900 KB, past the parser's default 64 KB
	term.Write([]byte("\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x07"))
	if c, ok := term.TakeClipboard(); !ok || c.Text != text {
		t.Fatalf("large copy: ok=%v len=%d, want len %d", ok, len(c.Text), len(text))
	}
}

func TestOSC52TooLargeIsReported(t *testing.T) {
	term, _ := newT(10, 3)
	term.Write([]byte("\x1b]52;c;" + strings.Repeat("A", 2<<20) + "\x07"))
	if c, ok := term.TakeClipboard(); !ok || !c.TooLarge || c.Text != "" {
		t.Fatalf("TakeClipboard = ok=%v TooLarge=%v len=%d; want TooLarge", ok, c.TooLarge, len(c.Text))
	}
	// The terminal keeps working after the dropped copy.
	term.Write([]byte("ok"))
	if got := rowText(snap(term), 0); got != "ok" {
		t.Fatalf("row 0 = %q, want ok", got)
	}
}
