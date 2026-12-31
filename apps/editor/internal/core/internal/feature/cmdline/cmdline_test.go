package cmdline

import "testing"

func TestKey(t *testing.T) {
	for _, c := range []struct {
		name, text, key string
		want            Entered
		open            bool
	}{
		{name: "enter", text: "12", key: "enter", want: Entered{Kind: GoTo, Text: "12"}, open: false},
		{name: "enter with nothing", text: "", key: "enter", want: Entered{Kind: GoTo, Text: ""}, open: false},
		{name: "esc", text: "12", key: "esc", want: Entered{Kind: None, Text: ""}, open: false},
		{name: "backspace takes a character", text: "12", key: "backspace", want: Entered{Kind: None, Text: ""}, open: true},
		{name: "backspace with nothing left", text: "", key: "backspace", want: Entered{Kind: None, Text: ""}, open: false},
		{name: "a character", text: "1", key: "2", want: Entered{Kind: None, Text: ""}, open: true},
	} {
		s := New()
		s.Open(GoTo, c.text)
		got, handled := s.Key(c.key)
		if got != c.want || s.IsOpen() != c.open || handled == c.open {
			t.Errorf("%s: %+v, handled %v, open %v", c.name, got, handled, s.IsOpen())
		}
	}
}

func TestLine(t *testing.T) {
	for _, c := range []struct {
		text string
		n    int
		ok   bool
	}{
		{text: "12", n: 12, ok: true},
		{text: " 12 ", n: 12, ok: true},
		{text: "", n: 0, ok: false},
		{text: "0", n: 0, ok: false},
		{text: "-3", n: -3, ok: false},
		{text: "1x", n: 0, ok: false},
	} {
		if n, ok := (Entered{Kind: GoTo, Text: c.text}).Line(); n != c.n || ok != c.ok {
			t.Errorf("%q: %d, %v", c.text, n, ok)
		}
	}
}
