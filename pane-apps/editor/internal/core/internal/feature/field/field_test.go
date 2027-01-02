package field_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/field"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

func textOf(s string) *buffer.Buffer {
	b := buffer.New()
	b.InsertBlock(s)
	return b
}

// A field has the syntax of its name, and an editor that is not a field that of its files.
func TestSyntaxName(t *testing.T) {
	f := field.New("q.sql")
	if got := f.SyntaxName("a.go"); got != "q.sql" {
		t.Errorf("a field: %q", got)
	}
	if got := (*field.State)(nil).SyntaxName("a.go"); got != "a.go" {
		t.Errorf("no field: %q", got)
	}
}

// An answer counts only for the last question, with the text and the cursor as they were.
func TestCurrent(t *testing.T) {
	f, b := field.New("q.sql"), textOf("sel")
	first := f.Ask(b)
	if first.Text != "sel" || first.At != 3 || !f.Current(first.N, b) {
		t.Fatalf("asked %+v", first)
	}
	second := f.Ask(b)
	if f.Current(first.N, b) || !f.Current(second.N, b) {
		t.Error("the first answer counts after the second question")
	}
	b.Cur = buffer.Pos{Row: 0, Col: 1}
	if f.Current(second.N, b) {
		t.Error("the answer counts after the cursor moved")
	}
	third := f.Ask(b)
	b.Insert("x")
	if f.Current(third.N, b) {
		t.Error("the answer counts after the text changed")
	}
	last := f.Ask(b)
	f.Restart()
	if f.Current(last.N, b) {
		t.Error("the answer counts for the text that began after it")
	}
}

// Tab on a list that is not of what is typed yet waits for the answer, which is accepted,
// unless another key comes first.
func TestTabWaitsForTheAnswer(t *testing.T) {
	f, b := field.New("q.sql"), textOf("s")
	f.Answered(f.Ask(b).N)
	if _, handled := f.Key("tab", true); handled {
		t.Error("Tab waits on a list that is up to date")
	}
	next := f.Ask(b)
	if _, handled := f.Key("tab", false); handled {
		t.Error("Tab waits with no list open")
	}
	if _, handled := f.Key("tab", true); !handled {
		t.Error("Tab does not wait for the answer")
	}
	if !f.Answered(next.N) {
		t.Error("the answer Tab waited for is not accepted")
	}
	next = f.Ask(b)
	f.Key("tab", true)
	f.Key("a", true)
	if f.Answered(next.N) {
		t.Error("the answer is accepted although a key followed Tab")
	}
}

func TestKeys(t *testing.T) {
	for _, c := range []struct {
		key     string
		listed  bool
		outs    []field.Outcome
		handled bool
	}{
		{key: "esc", listed: true, outs: []field.Outcome{field.CloseList{}}, handled: true},
		{key: "esc", listed: false, outs: []field.Outcome{field.Escaped{}}, handled: false},
		{key: "enter", listed: true, outs: []field.Outcome{field.CloseList{}}, handled: false},
		{key: "ctrl+s", listed: false, outs: nil, handled: true},
		{key: "ctrl+q", listed: false, outs: nil, handled: true},
		{key: "a", listed: true, outs: nil, handled: false},
	} {
		f := field.New("q.sql")
		if outs, handled := f.Key(c.key, c.listed); !slices.Equal(outs, c.outs) || handled != c.handled {
			t.Errorf("%s (list open: %v) = %v, %v", c.key, c.listed, outs, handled)
		}
	}
	f, b := field.New("q.sql"), textOf("s")
	q := f.Ask(b)
	f.Key("esc", true)
	if f.Current(q.N, b) {
		t.Error("an answer opens the list again after Esc closed it")
	}
}

func TestAsksAfter(t *testing.T) {
	key := func(code rune, text string) keys.Key {
		return keys.Key{Code: code, Text: text, Mod: 0, ShiftedCode: 0, BaseCode: 0, Repeat: false}
	}
	for _, c := range []struct {
		key  keys.Key
		open bool
		want bool
	}{
		{key: key('a', "a"), open: false, want: true},
		{key: key(keys.KeyBackspace, ""), open: false, want: false},
		{key: key(keys.KeyBackspace, ""), open: true, want: true},
		{key: key(keys.KeyEnter, ""), open: true, want: false},
		{key: key(keys.KeyLeft, ""), open: true, want: false},
	} {
		if got := field.AsksAfter(c.key, c.open); got != c.want {
			t.Errorf("%s (list open: %v) asks: %v", c.key, c.open, got)
		}
	}
}

// Offsets count UTF-16 units, and a line end is one.
func TestOffsets(t *testing.T) {
	b := textOf("a😀b\n日本\n")
	for _, c := range []struct {
		pos buffer.Pos
		at  int
	}{
		{pos: buffer.Pos{Row: 0, Col: 0}, at: 0},
		{pos: buffer.Pos{Row: 0, Col: 2}, at: 3},
		{pos: buffer.Pos{Row: 1, Col: 0}, at: 5},
		{pos: buffer.Pos{Row: 1, Col: 2}, at: 7},
		{pos: buffer.Pos{Row: 2, Col: 0}, at: 8},
	} {
		if got := field.OffsetOf(b, c.pos); got != c.at {
			t.Errorf("offset of %v = %d, want %d", c.pos, got, c.at)
		}
		if got := field.PosAt(b, c.at); got != c.pos {
			t.Errorf("place of %d = %v, want %v", c.at, got, c.pos)
		}
	}
	if got := field.PosAt(b, 100); got != (buffer.Pos{Row: 2, Col: 0}) {
		t.Errorf("past the end: %v", got)
	}
}
