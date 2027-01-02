package buffer_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

func TestEditTo(t *testing.T) {
	cases := []struct{ old, new string }{
		{old: "a\nb\nc\n", new: "a\nB\nc\n"},
		{old: "a\nb\nc\n", new: "a\nc\n"},
		{old: "a\nb\nc\n", new: "b\nc\n"},
		{old: "a\nb\nc", new: "a\nb"},
		{old: "a\nb\n", new: "a\nx\ny\nb\n"},
		{old: "b\n", new: "a\nb\n"},
		{old: "a\n", new: "a\nb\nc\n"},
		{old: "a\nb\n", new: "a\nb\n"},
		{old: "x", new: ""},
		{old: "", new: "x\n"},
	}
	for _, c := range cases {
		b := buffer.New()
		b.InsertAt(buffer.Pos{Row: 0, Col: 0}, c.old)
		if e, ok := b.EditTo(c.new); ok {
			b.ApplyEdits([]buffer.Edit{e})
		}
		if got := b.Text(); got != c.new {
			t.Errorf("%q -> %q: got %q", c.old, c.new, got)
		}
	}
}
