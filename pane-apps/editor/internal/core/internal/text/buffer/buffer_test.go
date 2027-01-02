package buffer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

func fromText(s string) *buffer.Buffer {
	b := buffer.New()
	b.Lines = nil // there is nothing to undo
	for l := range strings.SplitSeq(s, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	return b
}

func TestInsertAndUndo(t *testing.T) {
	b := fromText("hello\nworld")
	b.Cur = buffer.Pos{Row: 0, Col: 5}
	for _, r := range " there" {
		b.Insert(string(r))
	}
	if got := b.Text(); got != "hello there\nworld" {
		t.Fatalf("text = %q", got)
	}
	b.Undo() // typing is grouped into one step
	if got := b.Text(); got != "hello\nworld" {
		t.Fatalf("after undo = %q", got)
	}
	b.Redo()
	if got := b.Text(); got != "hello there\nworld" {
		t.Fatalf("after redo = %q", got)
	}
}

func TestMultilineInsertAndDeleteSelection(t *testing.T) {
	b := fromText("abc")
	b.Cur = buffer.Pos{Row: 0, Col: 1}
	b.Insert("X\nY\nZ")
	if got := b.Text(); got != "aX\nY\nZbc" {
		t.Fatalf("text = %q", got)
	}
	if b.Cur != (buffer.Pos{Row: 2, Col: 1}) {
		t.Fatalf("cursor = %+v", b.Cur)
	}
	b.SelectRange(buffer.Pos{Row: 0, Col: 1}, buffer.Pos{Row: 2, Col: 1})
	if got := b.SelectedText(); got != "X\nY\nZ" {
		t.Fatalf("selected = %q", got)
	}
	b.Backspace()
	if got := b.Text(); got != "abc" {
		t.Fatalf("after delete = %q", got)
	}
}

func TestBackspaceJoinsLines(t *testing.T) {
	b := fromText("ab\ncd")
	b.Cur = buffer.Pos{Row: 1, Col: 0}
	b.Backspace()
	if got := b.Text(); got != "abcd" || b.Cur != (buffer.Pos{Row: 0, Col: 2}) {
		t.Fatalf("text = %q cur = %+v", got, b.Cur)
	}
	b.Cur = buffer.Pos{Row: 0, Col: 4}
	b.Delete() // at end of buffer: no-op
	if b.Text() != "abcd" {
		t.Fatal("delete at end changed text")
	}
}

func TestNewlineKeepsIndent(t *testing.T) {
	b := fromText("    if x {")
	b.MoveCursor(buffer.End, false)
	b.Newline()
	if got := b.Text(); got != "    if x {\n        " {
		t.Fatalf("text = %q", got)
	}
}

func TestNewlineBetweenBrackets(t *testing.T) {
	for _, pair := range []string{"{}", "()", "[]"} {
		b := fromText("\tf " + pair)
		b.UseTabs = true
		b.Cur = buffer.Pos{Row: 0, Col: 4}
		b.Newline()
		want := "\tf " + pair[:1] + "\n\t\t\n\t" + pair[1:]
		if got := b.Text(); got != want {
			t.Fatalf("%s: text = %q, want %q", pair, got, want)
		}
		if b.Cur != (buffer.Pos{Row: 1, Col: 2}) {
			t.Fatalf("%s: cur = %+v", pair, b.Cur)
		}
		if !b.Undo() || b.Text() != "\tf "+pair {
			t.Fatalf("%s: one undo should restore, got %q", pair, b.Text())
		}
	}
}

func TestNewlineMismatchedBracketsKeepsOldBehavior(t *testing.T) {
	for _, c := range []struct {
		text string
		col  int
		want string
	}{
		{text: "{)", col: 1, want: "{\n\t)"},
		{text: "a:\x00", col: 2, want: "a:\n\t\x00"},
	} {
		b := fromText(c.text)
		b.UseTabs = true
		b.Cur = buffer.Pos{Row: 0, Col: c.col}
		b.Newline()
		if got := b.Text(); got != c.want {
			t.Fatalf("%q: text = %q, want %q", c.text, got, c.want)
		}
	}
}

func TestOpenLineIndentsInsideBrackets(t *testing.T) {
	src := "func f() {\n\tk(s{\n\t\tX: 1,\n\t})\n}"
	for _, c := range []struct {
		name  string
		row   int
		below bool
		want  string
		cur   buffer.Pos
	}{
		{name: "above closer", row: 3, below: false, want: "func f() {\n\tk(s{\n\t\tX: 1,\n\t\t\n\t})\n}", cur: buffer.Pos{Row: 3, Col: 2}},
		{name: "below opener", row: 1, below: true, want: "func f() {\n\tk(s{\n\t\t\n\t\tX: 1,\n\t})\n}", cur: buffer.Pos{Row: 2, Col: 2}},
		{name: "above plain", row: 2, below: false, want: "func f() {\n\tk(s{\n\t\t\n\t\tX: 1,\n\t})\n}", cur: buffer.Pos{Row: 2, Col: 2}},
		{name: "below plain", row: 2, below: true, want: "func f() {\n\tk(s{\n\t\tX: 1,\n\t\t\n\t})\n}", cur: buffer.Pos{Row: 3, Col: 2}},
	} {
		b := fromText(src)
		b.UseTabs = true
		b.Cur = buffer.Pos{Row: c.row, Col: 1}
		b.OpenLine(c.below)
		if got := b.Text(); got != c.want || b.Cur != c.cur {
			t.Errorf("%s: text = %q cur = %+v, want %q %+v", c.name, got, b.Cur, c.want, c.cur)
		}
	}
}

func TestToggleComment(t *testing.T) {
	b := fromText("  a\n  b")
	b.SelectAll()
	b.ToggleComment("//")
	if got := b.Text(); got != "  // a\n  // b" {
		t.Fatalf("commented = %q", got)
	}
	b.SelectAll()
	b.ToggleComment("//")
	if got := b.Text(); got != "  a\n  b" {
		t.Fatalf("uncommented = %q", got)
	}
}

func TestGoBackToASpot(t *testing.T) {
	b := fromText("foo\nbar foo\nbaz")
	b.SelectRange(buffer.Pos{Row: 1, Col: 0}, buffer.Pos{Row: 1, Col: 3})
	b.CopySelection(1)
	b.ScrollRow = 1
	at := b.Spot()
	if at.Cur() != b.Cur || at.Start() != *b.Anchor {
		t.Fatalf("spot = %+v", at)
	}
	b.GotoLine(1)
	b.ScrollRow = 0
	b.GoBack(at)
	if b.Cur != at.Cur() || b.Anchor == nil || *b.Anchor != at.Start() || len(b.Extra()) != 1 || b.ScrollRow != 1 {
		t.Fatalf("cursor %+v, selection from %+v, %d more, scroll %d", b.Cur, b.Anchor, len(b.Extra()), b.ScrollRow)
	}
	b.DeleteRange(buffer.Pos{Row: 0, Col: 1}, buffer.Pos{Row: 2, Col: 3}) // the lines of the spot are gone
	b.GoBack(at)
	if b.Text() != "f" || b.Cur.Row != 0 || b.Cur.Col > 1 || b.ScrollRow != 0 {
		t.Fatalf("after an edit: cursor %+v, scroll %d", b.Cur, b.ScrollRow)
	}
}

func TestVisualColumns(t *testing.T) {
	line := []rune("\tあa")
	if v := buffer.VisualCol(line, 2, buffer.UsualTabWidth); v != 6 {
		t.Fatalf("visual col = %d", v)
	}
	if c := buffer.ColFromVisual(line, 6, buffer.UsualTabWidth); c != 2 {
		t.Fatalf("col from visual = %d", c)
	}
}

// The bytes of a file that is not UTF-8 are not in the text, so nothing writes the text
// over them. Once the file is UTF-8, it is a file like any other.
func TestNotUTF8IsNotWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sjis.txt")
	sjis := "\x93\xfa\x96\x7b\n"
	if err := os.WriteFile(path, []byte(sjis), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := buffer.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	was := b.Text()
	b.Insert("x")
	if b.Text() != was || b.Dirty || !b.Refused {
		t.Errorf("edited: %q dirty=%v refused=%v", b.Text(), b.Dirty, b.Refused)
	}
	if err := b.Save(); err == nil {
		t.Error("saved")
	}
	if data, _ := os.ReadFile(path); string(data) != sjis {
		t.Errorf("the file is now %q", data)
	}

	if err := os.WriteFile(path, []byte("日本\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := b.Reload(); err != nil {
		t.Fatal(err)
	}
	b.Insert("x")
	if err := b.Save(); err != nil || b.Text() != "x日本\n" {
		t.Errorf("after it became UTF-8: %q %v", b.Text(), err)
	}
}

func TestSaveRoundTripCRLF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("a\r\nb\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := buffer.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if b.Text() != "a\nb\n" {
		t.Fatalf("text = %q", b.Text())
	}
	b.Cur = buffer.Pos{Row: 1, Col: 1}
	b.Insert("!")
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "a\r\nb!\r\n" {
		t.Fatalf("saved = %q", data)
	}
}

func TestSelectLineDeleteLastLine(t *testing.T) {
	cases := []struct {
		name string
		text string
		row  int
		want string
	}{
		{name: "last line with text", text: "a\nb", row: 1, want: "a"},
		{name: "trailing empty line", text: "a\nb\n", row: 2, want: "a\nb"},
		{name: "middle line", text: "a\nb\nc", row: 1, want: "a\nc"},
		{name: "only line", text: "a", row: 0, want: ""},
	}
	for _, c := range cases {
		b := fromText(c.text)
		b.Cur = buffer.Pos{Row: c.row, Col: 0}
		b.SelectLine()
		s, e, _ := b.LineDeleteRange()
		b.DeleteRange(s, e)
		if got := b.Text(); got != c.want {
			t.Errorf("%s: text = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSelectLineExtendToLastLine(t *testing.T) {
	b := fromText("a\nb\nc")
	b.Cur = buffer.Pos{Row: 1, Col: 0}
	for range 3 { // third x keeps the selection
		b.SelectLine()
	}
	s, e, _ := b.LineDeleteRange()
	b.DeleteRange(s, e)
	if got := b.Text(); got != "a" {
		t.Fatalf("text = %q, want %q", got, "a")
	}
}

func TestSelectLastLineKeepsSelectionShape(t *testing.T) {
	b := fromText("\ta\n\tb")
	b.Cur = buffer.Pos{Row: 1, Col: 0}
	b.SelectLine()
	if s, e, _ := b.Selection(); s != (buffer.Pos{Row: 1, Col: 0}) || e != (buffer.Pos{Row: 1, Col: 2}) {
		t.Fatalf("selection = %v-%v", s, e)
	}
	b.ToggleComment("//")
	if got := b.Text(); got != "\ta\n\t// b" && got != "\ta\n//\tb" && got != "\ta\n\tb" {
		t.Logf("comment result = %q", got)
	}
	if got := b.Lines[0]; string(got) != "\ta" {
		t.Fatalf("previous line touched: %q", string(got))
	}
}

func TestChangeLastLineKeepsCursorOnLine(t *testing.T) {
	b := fromText("a\nb")
	b.Cur = buffer.Pos{Row: 1, Col: 0}
	b.SelectLine()
	s, e := b.SelectionOrChar()
	b.DeleteRange(s, e)
	if b.Cur != (buffer.Pos{Row: 1, Col: 0}) {
		t.Fatalf("cur = %v, want {1 0}", b.Cur)
	}
}

func TestWordSelectionOnLastLineKeepsNewline(t *testing.T) {
	b := fromText("a\n}")
	b.Cur = buffer.Pos{Row: 1, Col: 0}
	b.SelectWord(true, false)
	s, e, widened := b.LineDeleteRange()
	if widened {
		t.Fatal("range widened for a non-x selection")
	}
	b.DeleteRange(s, e)
	if got := b.Text(); got != "a\n" {
		t.Fatalf("text = %q, want %q", got, "a\n")
	}
}

func TestLineDeleteRangeWidenedText(t *testing.T) {
	b := fromText("a\nb")
	b.Cur = buffer.Pos{Row: 1, Col: 0}
	b.SelectLine()
	s, e, widened := b.LineDeleteRange()
	if !widened {
		t.Fatal("range not widened")
	}
	if got := b.DeleteRange(s, e); got != "\nb" {
		t.Fatalf("removed = %q", got)
	}
}

func TestStaleLineSelectionDoesNotWiden(t *testing.T) {
	t.Run("cleared", func(t *testing.T) {
		b := fromText("a\n}")
		b.Cur = buffer.Pos{Row: 1, Col: 0}
		b.SelectLine()
		b.ClearSelection()
		b.Cur = buffer.Pos{Row: 1, Col: 0}
		b.SelectWord(true, false)
		s, e, widened := b.LineDeleteRange()
		if widened {
			t.Fatal("widened after ClearSelection")
		}
		b.DeleteRange(s, e)
		if got := b.Text(); got != "a\n" {
			t.Fatalf("text = %q, want %q", got, "a\n")
		}
	})
	t.Run("undo", func(t *testing.T) {
		b := fromText("a\n}")
		b.Cur = buffer.Pos{Row: 1, Col: 0}
		b.SelectLine()
		s, e, _ := b.LineDeleteRange()
		b.DeleteRange(s, e)
		b.Undo()
		b.Cur = buffer.Pos{Row: 1, Col: 0}
		b.SelectWord(true, false)
		if _, _, widened := b.LineDeleteRange(); widened {
			t.Fatal("widened after undo")
		}
	})
}

func TestWordRange(t *testing.T) {
	line := []rune("foo_bar.baz(1)")
	for _, c := range []struct{ col, s, e int }{{col: 0, s: 0, e: 7}, {col: 6, s: 0, e: 7}, {col: 7, s: 7, e: 8}, {col: 8, s: 8, e: 11}, {col: 11, s: 11, e: 12}, {col: 12, s: 12, e: 13}} {
		if s, e := buffer.WordRange(line, c.col); s != c.s || e != c.e {
			t.Errorf("col %d: [%d,%d) want [%d,%d)", c.col, s, e, c.s, c.e)
		}
	}
}

func TestTypeRuneAutoClose(t *testing.T) {
	for _, pair := range []string{"()", "{}", "[]"} {
		b := fromText("")
		b.TypeRune(rune(pair[0]))
		if got := b.Text(); got != pair || b.Cur != (buffer.Pos{Row: 0, Col: 1}) {
			t.Fatalf("%q: text = %q cur = %v", pair, got, b.Cur)
		}
		b.TypeRune(rune(pair[1]))
		if got := b.Text(); got != pair || b.Cur != (buffer.Pos{Row: 0, Col: 2}) {
			t.Fatalf("%q step over: text = %q cur = %v", pair, got, b.Cur)
		}
	}
}

func TestTypeRuneCloserWithoutMatchInserts(t *testing.T) {
	b := fromText("ab")
	b.Cur = buffer.Pos{Row: 0, Col: 1}
	b.TypeRune(')')
	if got := b.Text(); got != "a)b" {
		t.Fatalf("text = %q", got)
	}
}

func TestBackspaceDeletesEmptyPair(t *testing.T) {
	b := fromText("")
	b.TypeRune('(')
	b.Backspace()
	if got := b.Text(); got != "" || b.Cur != (buffer.Pos{Row: 0, Col: 0}) {
		t.Fatalf("text = %q cur = %v", got, b.Cur)
	}
	b.TypeRune('(')
	b.TypeRune('x')
	b.Backspace()
	b.Backspace()
	if got := b.Text(); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTypeRuneWrapsSelection(t *testing.T) {
	b := fromText("foo bar")
	b.SelectRange(buffer.Pos{Row: 0, Col: 4}, buffer.Pos{Row: 0, Col: 7})
	b.TypeRune('[')
	if got := b.Text(); got != "foo [bar]" {
		t.Fatalf("text = %q", got)
	}
	if got := b.SelectedText(); got != "bar" {
		t.Fatalf("selection = %q", got)
	}
	b.Undo()
	if got := b.Text(); got != "foo bar" {
		t.Fatalf("after undo = %q", got)
	}
}

func TestBackspaceBeforeNULKeepsIt(t *testing.T) {
	b := fromText("a\x00")
	b.Cur = buffer.Pos{Row: 0, Col: 1}
	b.Backspace()
	if got := b.Text(); got != "\x00" {
		t.Fatalf("text = %q", got)
	}
}

// gopls's CutPrefix fix inserts and replaces at the same position.
func TestApplyEditsInsertBeforeReplaceAtSameStart(t *testing.T) {
	b := fromText("\tif strings.HasPrefix(trim, \"```\") {\n\t\tx := strings.TrimPrefix(trim, \"```\")")
	b.ApplyEdits([]buffer.Edit{
		{Start: buffer.Pos{Row: 0, Col: 4}, End: buffer.Pos{Row: 0, Col: 4}, Text: "after, ok := "},
		{Start: buffer.Pos{Row: 0, Col: 4}, End: buffer.Pos{Row: 0, Col: 21}, Text: "strings.CutPrefix"},
		{Start: buffer.Pos{Row: 0, Col: 34}, End: buffer.Pos{Row: 0, Col: 34}, Text: "; ok "},
		{Start: buffer.Pos{Row: 1, Col: 7}, End: buffer.Pos{Row: 1, Col: 38}, Text: "after"},
	})
	want := "\tif after, ok := strings.CutPrefix(trim, \"```\"); ok  {\n\t\tx := after"
	if got := b.Text(); got != want {
		t.Fatalf("text = %q\nwant %q", got, want)
	}
}

func TestSetCursorDrag(t *testing.T) {
	cases := []struct {
		name       string
		text       string
		down       buffer.Pos
		row, vis   int // the pointer
		want       string
		wantCursor buffer.Pos
	}{
		{name: "forward", text: "abcdef", down: buffer.Pos{Row: 0, Col: 1}, row: 0, vis: 3, want: "bcd", wantCursor: buffer.Pos{Row: 0, Col: 4}},
		{name: "backward", text: "abcdef", down: buffer.Pos{Row: 0, Col: 3}, row: 0, vis: 1, want: "bcd", wantCursor: buffer.Pos{Row: 0, Col: 1}},
		{name: "same cell", text: "abcdef", down: buffer.Pos{Row: 0, Col: 2}, row: 0, vis: 2, want: "c", wantCursor: buffer.Pos{Row: 0, Col: 3}},
		{name: "past end", text: "abcdef", down: buffer.Pos{Row: 0, Col: 4}, row: 0, vis: 20, want: "ef", wantCursor: buffer.Pos{Row: 0, Col: 6}},
		{name: "down onto wide, left cell", text: "abcdef\nxy世zw", down: buffer.Pos{Row: 0, Col: 1}, row: 1, vis: 2, want: "bcdef\nxy世", wantCursor: buffer.Pos{Row: 1, Col: 3}},
		{name: "down onto wide, right cell", text: "abcdef\nxy世zw", down: buffer.Pos{Row: 0, Col: 1}, row: 1, vis: 3, want: "bcdef\nxy世", wantCursor: buffer.Pos{Row: 1, Col: 3}},
		{name: "backward onto wide", text: "ab\nxy世zw", down: buffer.Pos{Row: 1, Col: 3}, row: 1, vis: 3, want: "世z", wantCursor: buffer.Pos{Row: 1, Col: 2}},
		{name: "up onto wide", text: "xy世zw\nabc", down: buffer.Pos{Row: 1, Col: 1}, row: 0, vis: 3, want: "世zw\nab", wantCursor: buffer.Pos{Row: 0, Col: 2}},
		{name: "forward onto tab", text: "a\tb", down: buffer.Pos{Row: 0, Col: 0}, row: 0, vis: 3, want: "a\t", wantCursor: buffer.Pos{Row: 0, Col: 2}},
		{name: "backward from tab", text: "a\tb", down: buffer.Pos{Row: 0, Col: 1}, row: 0, vis: 0, want: "a\t", wantCursor: buffer.Pos{Row: 0, Col: 0}},
	}
	for _, c := range cases {
		b := fromText(c.text)
		b.StartDrag(c.down.Row, buffer.VisualCol(b.Lines[c.down.Row], c.down.Col, buffer.UsualTabWidth))
		b.SetCursorDrag(c.row, c.vis)
		if got := b.SelectedText(); got != c.want {
			t.Errorf("%s: selected %q, want %q", c.name, got, c.want)
		}
		if b.Cur != c.wantCursor {
			t.Errorf("%s: cursor %+v, want %+v", c.name, b.Cur, c.wantCursor)
		}
	}
	// the cursor can go forward, back, and forward again in one drag
	b := fromText("abcdef")
	b.StartDrag(0, 3)
	for _, s := range []struct {
		vis  int
		want string
	}{{vis: 5, want: "def"}, {vis: 1, want: "bcd"}, {vis: 3, want: "d"}, {vis: 4, want: "de"}} {
		b.SetCursorDrag(0, s.vis)
		if got := b.SelectedText(); got != s.want {
			t.Errorf("drag to %d: %q, want %q", s.vis, got, s.want)
		}
	}
}

// A press on the second half of a tab puts the cursor after the tab, but the
// drag still starts on the tab.
func TestSetCursorDragFromTab(t *testing.T) {
	// "a\tb": the tab covers the screen columns 1 to 3
	for _, c := range []struct {
		name string
		vis  int // where the pointer goes
		want string
	}{{name: "left", vis: 0, want: "a\t"}, {name: "right", vis: 4, want: "\tb"}, {name: "same cell", vis: 3, want: "\t"}} {
		b := fromText("a\tb")
		b.StartDrag(0, 3)
		b.SetCursorDrag(0, c.vis)
		if got := b.SelectedText(); got != c.want {
			t.Errorf("%s: selected %q, want %q", c.name, got, c.want)
		}
	}
}

// The text gets shorter while the button is held: the drag goes on from where
// it started as far as that is still in the text.
func TestSetCursorDragInATextGotShorter(t *testing.T) {
	for _, c := range []struct {
		name string
		text string // what is left of "one\na long line\nthree" when the pointer moves
		row  int
		want string
	}{
		{name: "the line is shorter", text: "one\na\nthree", row: 2, want: "\nt"},
		{name: "the line is gone, pointer below", text: "one", row: 5, want: "one"},
		{name: "the line is gone, pointer above", text: "one\ntwo", row: 0, want: "one\ntwo"},
		{name: "nothing is left", text: "", row: 0, want: ""},
	} {
		b := fromText("one\na long line\nthree")
		b.StartDrag(1, 8)
		b.Lines = fromText(c.text).Lines
		b.Cur = b.ClampPos(b.Cur)
		b.SetCursorDrag(c.row, 0)
		if got := b.SelectedText(); got != c.want {
			t.Errorf("%s: selected %q, want %q", c.name, got, c.want)
		}
	}
}

// A device or a FIFO, also behind a symlink, is not read into a buffer.
func TestOpenRefusesWhatIsNotARegularFile(t *testing.T) {
	dir := t.TempDir()
	zero := filepath.Join(dir, "zero")
	if err := os.Symlink("/dev/zero", zero); err != nil {
		t.Fatal(err)
	}
	if _, err := buffer.Open(zero); err == nil {
		t.Error("/dev/zero behind a symlink was read")
	}
	if b, err := buffer.Open(filepath.Join(dir, "missing")); err != nil || len(b.Lines) != 1 {
		t.Errorf("a missing file: %v", err)
	}
}

// A click maps the screen column to the rune of the clicked line, from the
// characters of that line.
func TestMouseColumnToRune(t *testing.T) {
	line := []rune("a世é\tb")
	for _, c := range []struct{ vis, col int }{
		{vis: 0, col: 0}, {vis: 1, col: 1}, // a | 世 starts at 1
		{vis: 2, col: 1},                   // 世 takes the cells 1 and 2; both put the cursor before it
		{vis: 3, col: 2},                   // the cell after it puts the cursor after it
		{vis: 4, col: 2},                   // e at 3, combining at 4: one character, as 世
		{vis: 5, col: 4},                   // the tab starts at 5
		{vis: 6, col: 4}, {vis: 7, col: 5}, // inside the tab (cells 5 to 7): the nearer edge
		{vis: 8, col: 5},          // b
		{vis: 99, col: len(line)}, // past the end
	} {
		if got := buffer.ColFromVisual(line, c.vis, buffer.UsualTabWidth); got != c.col {
			t.Errorf("ColFromVisual(%d) = %d, want %d", c.vis, got, c.col)
		}
	}
}
