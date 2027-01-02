package snippet_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// The text a snippet expands to, and the places Tab goes to in it, in order: the
// last one is the end.
func TestExpand(t *testing.T) {
	for _, c := range []struct{ in, text, stops string }{
		{in: "Printf(${1:format}, ${2:a...})", text: "Printf(format, a...)", stops: "7-13 15-19 20-20"},
		{in: "f($1)$0", text: "f()", stops: "2-2 3-3"},
		{in: "${1|a,b|} x", text: "a x", stops: "0-1 3-3"},
		{in: `\$1 \} ${1:x}`, text: "$1 } x", stops: "5-6 6-6"},
		{in: "${1:a ${2:b}}", text: "a b", stops: "0-3 2-3 3-3"},
		{in: "${TM_FILENAME:x}$HOME", text: "x", stops: "1-1"},
	} {
		s, b := started(t, "", c.in)
		stops := []string{selected(b)}
		for s.Key("tab", b) {
			stops = append(stops, selected(b))
		}
		if got := strings.Join(stops, " "); b.Text() != c.text || got != c.stops {
			t.Errorf("%q: got %q %s, want %q %s", c.in, b.Text(), got, c.text, c.stops)
		}
	}
}

// selected is the columns of what b has selected, or of its cursor.
func selected(b *buffer.Buffer) string {
	from, to, ok := b.Selection()
	if !ok {
		from, to = b.Cur, b.Cur
	}
	return fmt.Sprintf("%d-%d", from.Col, to.Col)
}
