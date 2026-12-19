package widget

import (
	"testing"
	"unicode/utf8"

	"github.com/mm1995tk/shijimi-editor/core/input"
)

func TestLineInputEditing(t *testing.T) {
	type step = input.Event
	for _, c := range []struct {
		name  string
		start string
		keys  []step
		want  string
		pos   int
	}{
		{"type", "", []step{textKey("a"), textKey("日"), textKey("b")}, "a日b", 3},
		{"backspace", "abc", []step{input.Key{Code: input.KeyBackspace}}, "ab", 2},
		{"left delete", "abc", []step{input.Key{Code: input.KeyLeft}, input.Key{Code: input.KeyDelete}}, "ab", 2},
		{"home type", "abc", []step{input.Key{Code: input.KeyHome}, textKey("x")}, "xabc", 1},
		{"ctrl+w", "foo bar", []step{input.Key{Code: 'w', Mod: input.ModCtrl}}, "foo ", 4},
		{"ctrl+u", "foo bar", []step{input.Key{Code: input.KeyLeft, Mod: input.ModCtrl}, input.Key{Code: 'u', Mod: input.ModCtrl}}, "bar", 0},
		{"ctrl+k", "foo bar", []step{input.Key{Code: input.KeyHome}, input.Key{Code: input.KeyRight, Mod: input.ModCtrl}, input.Key{Code: 'k', Mod: input.ModCtrl}}, "foo", 3},
		{"alt+d", "foo bar", []step{input.Key{Code: input.KeyHome}, input.Key{Code: 'd', Mod: input.ModAlt}}, " bar", 0},
		{"paste", "ab", []step{input.Key{Code: input.KeyLeft}, input.Paste{Content: "x\ny\tz"}}, "ax y zb", 6},
	} {
		l := newLineInput(0)
		l.Focus()
		l.SetValue(c.start)
		l.CursorEnd()
		for _, k := range c.keys {
			l.Update(k)
		}
		if l.Value() != c.want || l.Position() != c.pos {
			t.Errorf("%s: got %q at %d, want %q at %d", c.name, l.Value(), l.Position(), c.want, c.pos)
		}
	}
}

func TestLineInputLimitAndBlur(t *testing.T) {
	l := newLineInput(3)
	l.Focus()
	l.Insert("abcdef")
	if l.Value() != "abc" {
		t.Fatalf("limit: %q", l.Value())
	}
	l.Blur()
	l.Update(textKey("x"))
	if l.Value() != "abc" {
		t.Fatalf("blurred input changed the text: %q", l.Value())
	}
}

// textKey is the key that types s.
func textKey(s string) input.Key {
	r, _ := utf8.DecodeRuneInString(s)
	if utf8.RuneCountInString(s) > 1 {
		r = input.KeyExtended
	}
	return input.Key{Code: r, Text: s}
}
