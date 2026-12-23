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
		{name: "type", start: "", keys: []step{textKey("a"), textKey("日"), textKey("b")}, want: "a日b", pos: 3},
		{name: "backspace", start: "abc", keys: []step{input.Key{
			Code:        input.KeyBackspace,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}}, want: "ab", pos: 2},
		{name: "left delete", start: "abc", keys: []step{input.Key{
			Code:        input.KeyLeft,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, input.Key{
			Code:        input.KeyDelete,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}}, want: "ab", pos: 2},
		{name: "home type", start: "abc", keys: []step{input.Key{
			Code:        input.KeyHome,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, textKey("x")}, want: "xabc", pos: 1},
		{name: "ctrl+w", start: "foo bar", keys: []step{input.Key{
			Code:        'w',
			Mod:         input.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}}, want: "foo ", pos: 4},
		{name: "ctrl+u", start: "foo bar", keys: []step{input.Key{
			Code:        input.KeyLeft,
			Mod:         input.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}, input.Key{
			Code:        'u',
			Mod:         input.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}}, want: "bar", pos: 0},
		{name: "ctrl+k", start: "foo bar", keys: []step{input.Key{
			Code:        input.KeyHome,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, input.Key{
			Code:        input.KeyRight,
			Mod:         input.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}, input.Key{
			Code:        'k',
			Mod:         input.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}}, want: "foo", pos: 3},
		{name: "alt+d", start: "foo bar", keys: []step{input.Key{
			Code:        input.KeyHome,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, input.Key{
			Code:        'd',
			Mod:         input.ModAlt,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}}, want: " bar", pos: 0},
		{name: "paste", start: "ab", keys: []step{input.Key{
			Code:        input.KeyLeft,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}, input.Paste{Content: "x\ny\tz"}}, want: "ax y zb", pos: 6},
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
	return input.Key{
		Code:        r,
		Text:        s,
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	}
}
