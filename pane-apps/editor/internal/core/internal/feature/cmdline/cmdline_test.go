package cmdline_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
)

func TestKey(t *testing.T) {
	for _, c := range []struct {
		name, text, key string
		want            cmdline.Entered
		open            bool
	}{
		{name: "enter", text: "12", key: "enter", want: cmdline.Entered{Kind: cmdline.GoTo, Text: "12"}, open: false},
		{name: "enter with nothing", text: "", key: "enter", want: cmdline.Entered{Kind: cmdline.GoTo, Text: ""}, open: false},
		{name: "esc", text: "12", key: "esc", want: cmdline.Entered{Kind: cmdline.None, Text: ""}, open: false},
		{name: "backspace takes a character", text: "12", key: "backspace", want: cmdline.Entered{Kind: cmdline.None, Text: ""}, open: true},
		{name: "backspace with nothing left", text: "", key: "backspace", want: cmdline.Entered{Kind: cmdline.None, Text: ""}, open: false},
		{name: "a character", text: "1", key: "2", want: cmdline.Entered{Kind: cmdline.None, Text: ""}, open: true},
	} {
		s := cmdline.New()
		s.Open(cmdline.GoTo, c.text)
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
		if n, ok := (cmdline.Entered{Kind: cmdline.GoTo, Text: c.text}).Line(); n != c.n || ok != c.ok {
			t.Errorf("%q: %d, %v", c.text, n, ok)
		}
	}
}
