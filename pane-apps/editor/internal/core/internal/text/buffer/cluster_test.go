package buffer_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

const family = "👨\u200d👩\u200d👧"

// joined are characters of several runes.
var joined = []string{family, "か\u3099", "e\u0301", "🇯🇵", "👍🏽", "❤\ufe0f", "1\ufe0f\u20e3", "\u1112\u1161\u11ab"}

// bounds are the places between the characters of line, read from its start.
func bounds(line []rune) []int {
	out := []int{0}
	for s := string(line); s != ""; {
		ch, _ := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
		out = append(out, out[len(out)-1]+len([]rune(ch)))
		s = s[len(ch):]
	}
	return out
}

func TestColsAreThoseOfTheWholeLine(t *testing.T) {
	parts := append([]string{"a", " ", "\t", "1", "é", "я", "か", "カ", "ー", "字", "한", "（", "ｶ", "ﾞ", "🍣", "\u200d", "\u3099", "\u0301", "\ufe0f", "\u200b", "🇯", "©", "👨", "🏽", "☝", "𠮷", "\u0915", "\u094d", "\u0600", "\u0e33"}, joined...)
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		var sb strings.Builder
		for range 1 + r.IntN(12) {
			sb.WriteString(parts[r.IntN(len(parts))])
		}
		line := []rune(sb.String())
		all := bounds(line)
		for col := range len(line) + 1 {
			at, on := slices.BinarySearch(all, col)
			prev, next := all[max(0, at-1)], all[min(at, len(all)-1)]
			if on {
				next = all[min(at+1, len(all)-1)]
			}
			if got := buffer.PrevCol(line, col); got != prev {
				t.Fatalf("PrevCol(%q, %d) = %d, want %d", sb.String(), col, got, prev)
			}
			if got := buffer.NextCol(line, col); got != next {
				t.Fatalf("NextCol(%q, %d) = %d, want %d", sb.String(), col, got, next)
			}
		}
	}
}

// A character of one rune is moved over, deleted and pointed at as it was when
// the cursor went by runes.
func TestCharactersOfOneRuneGoByRunes(t *testing.T) {
	line := []rune("ab 漢字かなガ、🍣🍣é한 (x)\tz")
	for col := range len(line) + 1 {
		if got := buffer.PrevCol(line, col); got != max(0, col-1) {
			t.Errorf("PrevCol(%d) = %d", col, got)
		}
		if got := buffer.NextCol(line, col); got != min(len(line), col+1) {
			t.Errorf("NextCol(%d) = %d", col, got)
		}
	}
	for vis := range buffer.VisualCol(line, len(line), buffer.UsualTabWidth) + 2 {
		want := 0 // the nearest place between two runes, the first of two that are as near
		for col := range len(line) + 1 {
			if max(buffer.VisualCol(line, col, buffer.UsualTabWidth)-vis, vis-buffer.VisualCol(line, col, buffer.UsualTabWidth)) < max(buffer.VisualCol(line, want, buffer.UsualTabWidth)-vis, vis-buffer.VisualCol(line, want, buffer.UsualTabWidth)) {
				want = col
			}
		}
		if got := buffer.ColFromVisual(line, vis, buffer.UsualTabWidth); got != want {
			t.Errorf("ColFromVisual(%d) = %d, want %d", vis, got, want)
		}
	}
}

func TestJoinedCharacterIsOne(t *testing.T) {
	for _, ch := range joined {
		n := len([]rune(ch))
		at := func(col int) *buffer.Buffer {
			b := fromText("x" + ch + "y")
			b.Cur = buffer.Pos{Row: 0, Col: col}
			return b
		}
		check := func(what string, b *buffer.Buffer, text string, col int) {
			t.Helper()
			if b.Text() != text || b.Cur.Col != col {
				t.Errorf("%q: %s: %q with the cursor at %d, want %q at %d", ch, what, b.Text(), b.Cur.Col, text, col)
			}
		}
		same := "x" + ch + "y"

		b := at(1 + n)
		b.MoveCursor(buffer.Left, false)
		check("left", b, same, 1)
		b.MoveCursor(buffer.Right, false)
		check("right", b, same, 1+n)

		b.MoveCursor(buffer.Left, true)
		if got := b.SelectedText(); got != ch {
			t.Errorf("%q: shift+left selects %q", ch, got)
		}
		b.Backspace()
		check("deleting what shift+left selects", b, "xy", 1)

		b = at(1 + n)
		b.Backspace()
		check("backspace", b, "xy", 1)
		b.Undo()
		check("undo", b, same, 1+n)
		b = at(1)
		b.Delete()
		check("delete", b, "xy", 1)

		b = at(1)
		if s, e := b.SelectionOrChar(); s.Col != 1 || e.Col != 1+n {
			t.Errorf("%q: the character at the cursor is [%d, %d)", ch, s.Col, e.Col)
		}
		b.ReplaceChars('z')
		check("replace", b, "xzy", 1)

		for vis := range buffer.VisualCol([]rune(same), 1+n, buffer.UsualTabWidth) {
			b = at(0)
			b.StartDrag(0, vis)
			if c := b.Cur.Col; c > 1 && c < 1+n {
				t.Errorf("%q: a click at %d puts the cursor inside, at %d", ch, vis, c)
			}
			if b.SetCursorDrag(0, vis); vis > 0 && b.SelectedText() != ch {
				t.Errorf("%q: a drag at %d selects %q", ch, vis, b.SelectedText())
			}
		}
	}
}

// Something else than the keys, such as a language server, may leave the cursor
// inside a character.
func TestCursorInsideACharacter(t *testing.T) {
	edits := map[string]func(b *buffer.Buffer){
		"backspace":  (*buffer.Buffer).Backspace,
		"delete":     (*buffer.Buffer).Delete,
		"type":       func(b *buffer.Buffer) { b.TypeRune('(') },
		"newline":    func(b *buffer.Buffer) { b.Insert("\n") },
		"word end":   func(b *buffer.Buffer) { b.WordEnd(true) },
		"replace":    func(b *buffer.Buffer) { b.ReplaceChars('z') },
		"word":       func(b *buffer.Buffer) { b.SelectTextObject('w', false) },
		"apply edit": func(b *buffer.Buffer) { b.ApplyEdits([]buffer.Edit{{Start: b.Cur, End: b.Cur, Text: "n"}}) },
	}
	for m := buffer.Left; m <= buffer.DocEnd; m++ {
		edits["move "+string(rune('0'+m))] = func(b *buffer.Buffer) { b.MoveCursor(m, false); b.MoveCursor(m, true) }
	}
	for _, ch := range joined {
		text := "x" + ch + "\n" + ch + ch + "\n" + ch
		for name, edit := range edits {
			for row := range 3 {
				for col := range len(fromText(text).Lines[row]) + 1 {
					b := fromText(text)
					b.Cur = buffer.Pos{Row: row, Col: col}
					edit(b)
					if b.Cur != b.ClampPos(b.Cur) {
						t.Errorf("%q: %s at %d:%d leaves the cursor at %+v", ch, name, row, col, b.Cur)
					}
					for b.Undo() {
					}
					if b.Text() != text {
						t.Errorf("%q: %s at %d:%d: undo gives %q", ch, name, row, col, b.Text())
					}
				}
			}
		}
	}
}

func BenchmarkMoveInLongLine(b *testing.B) {
	for name, s := range map[string]string{"latin": "a", "japanese": "漢", "emoji": "🍣", "family": family} {
		buf := fromText(strings.Repeat(s, 10000/len([]rune(s))))
		b.Run(name, func(b *testing.B) {
			buf.MoveCursor(buffer.End, false)
			for b.Loop() {
				buf.MoveCursor(buffer.Left, false)
				buf.MoveCursor(buffer.Right, false)
			}
		})
	}
}

// f, F, t and T select whole characters, also when the rune they look for has
// marks after it.
func TestFindCharSelectsWholeCharacters(t *testing.T) {
	const text = "xe\u0301yかか\u3099z"
	for _, c := range []struct {
		from          int
		r             rune
		forward, till bool
		want          string
	}{
		{from: 0, r: 'e', forward: true, till: false, want: "xe\u0301"},
		{from: 0, r: 'e', forward: true, till: true, want: "x"},
		{from: 4, r: 'e', forward: false, till: false, want: "e\u0301y"},
		{from: 4, r: 'e', forward: false, till: true, want: "y"},
		{from: 4, r: 'か', forward: true, till: false, want: "かか\u3099"},
		{from: 4, r: 'か', forward: true, till: true, want: "か"},
		{from: 0, r: '\u0301', forward: true, till: true, want: "x"},
		{from: 0, r: '\u0301', forward: true, till: false, want: "xe\u0301"},
		{from: 4, r: '\u0301', forward: false, till: false, want: "e\u0301y"},
		{from: 0, r: 'y', forward: true, till: false, want: "xe\u0301y"},
		{from: 8, r: 'x', forward: false, till: true, want: "e\u0301yかか\u3099z"},
		{from: 5, r: '\u3099', forward: true, till: true, want: ""},
		// a cursor inside the character does not go back
		{from: 2, r: 'e', forward: false, till: true, want: ""},
	} {
		b := fromText(text)
		b.Cur = buffer.Pos{Row: 0, Col: c.from}
		if !b.FindChar(c.r, c.forward, c.till, true) {
			t.Errorf("%+q from %d is not found", c.r, c.from)
		}
		if got := b.SelectedText(); got != c.want {
			t.Errorf("%+q from %d, forward %v, till %v: selects %+q, want %+q", c.r, c.from, c.forward, c.till, got, c.want)
		}
	}
	b := fromText("xe\u0301y")
	b.FindChar('e', true, false, true)
	b.Backspace()
	if b.Text() != "y" {
		t.Errorf("deleting what f selects leaves %+q", b.Text())
	}
}

func TestWordObjectTakesTheMarks(t *testing.T) {
	b := fromText("xe\u0301 y")
	if !b.SelectTextObject('w', false) || b.SelectedText() != "xe\u0301" {
		t.Errorf("miw selects %+q", b.SelectedText())
	}
}

func TestReplaceCharsKeepsLines(t *testing.T) {
	text := family + "か\u3099a\n\n🇯🇵🇯🇵漢\t"
	b := fromText(text)
	b.SelectRange(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 2, Col: len(b.Lines[2])})
	b.ReplaceChars('z')
	if got := b.Text(); got != "zzz\n\nzzzz" {
		t.Errorf("replaced: %q", got)
	}
	if b.Undo(); b.Text() != text {
		t.Errorf("after undo: %q", b.Text())
	}
}

func BenchmarkReplaceChars(b *testing.B) {
	for _, s := range []string{"a", "🍣", family, "か\u3099", "🇯🇵", "ก"} {
		for _, n := range []int{1000, 2000, 4000} {
			b.Run(fmt.Sprintf("%s/%d", s, n), func(b *testing.B) {
				b.ReportAllocs()
				line := strings.Repeat(s, n)
				for b.Loop() {
					buf := fromText(line)
					buf.SelectRange(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 0, Col: len(buf.Lines[0])})
					buf.ReplaceChars('z')
				}
			})
		}
	}
}
