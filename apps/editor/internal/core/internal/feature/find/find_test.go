package find

import (
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/match"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
)

func text(s string) *buffer.Buffer {
	b := buffer.New()
	b.Insert(s)
	b.SetCursor(0, 0, false)
	return b
}

func looking(s string) *match.Search {
	return match.New(match.Cond{Text: s, Case: false, Word: false, Regex: false})
}

// follow selects the match that the outcomes go to, as the editor does, and gives the
// search that was decided on.
func follow(b *buffer.Buffer, outs []Outcome) (decided *Decided) {
	for _, o := range outs {
		switch o := o.(type) {
		case Reached:
			b.SelectRange(o.Hit.From(), o.Hit.To())
		case Decided:
			decided = &o
		}
	}
	return decided
}

// open is the box on b with typed in it.
func open(b *buffer.Buffer, backward bool, last *match.Search, typed string) *Box {
	x := New()
	x.Show(b, "", backward, last)
	if typed != "" {
		follow(b, x.Type(keys.Paste{Content: typed}))
	}
	return &x
}

func at(b *buffer.Buffer, row, col int) buffer.Pos {
	b.SetCursor(row, col, false)
	return b.Cur
}

func TestTypingGoesToTheMatchAfterTheCursor(t *testing.T) {
	b := text("ab\nab abc\nab")
	from := at(b, 1, 1)
	x := open(b, false, nil, "ab")
	if x.At != 2 || b.SelectedText() != "ab" {
		t.Fatalf("at match %d, %q selected", x.At, b.SelectedText())
	}
	// typing on looks again from where the cursor was
	follow(b, x.Type(keys.Paste{Content: "c"}))
	if x.At != 0 || b.SelectedText() != "abc" {
		t.Errorf("abc: at match %d, %q selected", x.At, b.SelectedText())
	}
	// with nothing to find the text is where it was
	follow(b, x.Type(keys.Paste{Content: "x"}))
	if x.At != -1 || b.Cur != from || b.SelectedText() != "" {
		t.Errorf("abcx: at match %d, the cursor at %v, %q selected", x.At, b.Cur, b.SelectedText())
	}
	if outs := x.Decide(); outs != nil || !x.Open {
		t.Errorf("Enter with no match: %v, open %v", outs, x.Open)
	}
}

func TestMoveGoesRound(t *testing.T) {
	b := text("a a a")
	x := open(b, false, nil, "a")
	for _, c := range []struct{ d, want int }{{d: 1, want: 1}, {d: 1, want: 2}, {d: 1, want: 0}, {d: -1, want: 2}} {
		if follow(b, x.Move(c.d)); x.At != c.want {
			t.Errorf("%+d: at match %d, want %d", c.d, x.At, c.want)
		}
	}
}

func TestDecideSaysWhatIsLookedFor(t *testing.T) {
	b := text("a b a")
	from := at(b, 0, 2)
	x := open(b, true, nil, "a")
	if x.At != 0 {
		t.Fatalf("backward: at match %d", x.At)
	}
	d := follow(b, x.Decide())
	if d == nil || x.Open || !d.Backward || d.From != from || d.Search.Cond.Text != "a" || b.Cur.Col != 1 {
		t.Errorf("decided %+v, open %v, the cursor at %v", d, x.Open, b.Cur)
	}
}

func TestCancelGoesBack(t *testing.T) {
	b := text(strings.Repeat("a\n", 50) + "b")
	b.SelectRange(buffer.Pos{Row: 3, Col: 0}, buffer.Pos{Row: 3, Col: 1})
	b.ScrollRow = 2
	x := open(b, false, nil, "b")
	b.ScrollRow = 40
	x.Cancel()
	if x.Open || b.SelectedText() != "a" || b.Cur.Row != 3 || b.ScrollRow != 2 {
		t.Errorf("open %v, %q selected on line %d, scrolled to %d", x.Open, b.SelectedText(), b.Cur.Row, b.ScrollRow)
	}
	// Backspace with nothing typed closes too
	x = open(b, false, nil, "")
	x.Type(keys.Key{Code: keys.KeyBackspace, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: 0, Repeat: false})
	if x.Open {
		t.Error("backspace in the empty box left it open")
	}
}

// With nothing typed the box looks for what was looked for before.
func TestTheLastSearchAgain(t *testing.T) {
	last := match.New(match.Cond{Text: "A", Case: true, Word: false, Regex: false})
	b := text("a A a A")
	x := open(b, false, last, "")
	if want := msg.S("A"); !reflect.DeepEqual(x.Input.Placeholder, want) {
		t.Errorf("the empty box shows %+v", x.Input.Placeholder)
	}
	follow(b, x.Move(1))
	if x.Input.Value() != "A" || !x.Case || x.At != 0 {
		t.Errorf("down: %q, case %v, at match %d", x.Input.Value(), x.Case, x.At)
	}
	x = open(b, false, last, "")
	if d := follow(b, x.Decide()); d == nil || d.Search.Cond != last.Cond {
		t.Errorf("Enter: %+v", d)
	}
	x = open(b, false, nil, "")
	if outs := x.Decide(); outs != nil || x.Open {
		t.Errorf("Enter with nothing to look for: %v, open %v", outs, x.Open)
	}
}

func TestTogglesLookAgain(t *testing.T) {
	b := text("ab Abc a.")
	x := open(b, false, nil, "a.")
	for _, c := range []struct {
		what   string
		toggle func() []Outcome
		want   int
	}{
		{what: "regex", toggle: x.ToggleRegex, want: 3},
		{what: "case", toggle: x.ToggleCase, want: 2},
		{what: "word", toggle: x.ToggleWord, want: 2},
		{what: "regex off", toggle: x.ToggleRegex, want: 1},
	} {
		follow(b, c.toggle())
		if got := len(x.Search.Hits(b)); got != c.want || x.At != 0 {
			t.Errorf("%s: %d matches, at %d", c.what, got, x.At)
		}
	}
}

// Going on elsewhere keeps what was found, and nothing when nothing was.
func TestLeave(t *testing.T) {
	b := text("a b")
	if d := follow(b, open(b, false, nil, "b").Leave()); d == nil || b.SelectedText() != "b" {
		t.Errorf("at a match: %+v, %q selected", d, b.SelectedText())
	}
	if d := follow(b, open(b, false, looking("a"), "x").Leave()); d != nil {
		t.Errorf("at no match: %+v", d)
	}
}

// Another text comes under the open box, and the text of the box changes: it is at a
// match only if one is selected, and Enter goes to the one after the cursor.
func TestOnAnotherText(t *testing.T) {
	first, second := text("a a a"), text("b a a")
	x := open(first, false, nil, "a")
	follow(first, x.Move(1))
	from := at(second, 0, 3)
	x.On(second)
	if x.At != -1 || second.Cur != from {
		t.Fatalf("at match %d, the cursor at %v", x.At, second.Cur)
	}
	if d := follow(second, x.Decide()); d == nil || x.Open || d.From != from || second.SelectedText() != "a" || second.Cur.Col != 5 {
		t.Errorf("Enter: %+v, open %v, the cursor at %v", d, x.Open, second.Cur)
	}

	at(first, 0, 0)
	x = open(first, false, nil, "a")
	follow(first, x.Move(-1))
	x.On(first)
	if x.At != 2 {
		t.Errorf("on the same text: at match %d", x.At)
	}
	at(first, 0, 0)
	first.Insert("a ")
	x.On(first)
	if x.At != -1 {
		t.Errorf("after a change: at match %d", x.At)
	}
}
