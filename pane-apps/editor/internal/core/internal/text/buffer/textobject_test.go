package buffer_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

func TestSelectTextObject(t *testing.T) {
	cases := []struct {
		name   string
		text   string
		at     buffer.Pos
		kind   rune
		around bool
		want   string // "" with ok=false means no object
		ok     bool
	}{
		{name: "iw", text: "foo bar baz", at: buffer.Pos{Row: 0, Col: 5}, kind: 'w', around: false, want: "bar", ok: true},
		{name: "aw trailing space", text: "foo bar baz", at: buffer.Pos{Row: 0, Col: 5}, kind: 'w', around: true, want: "bar ", ok: true},
		{name: "aw leading space at end", text: "foo bar", at: buffer.Pos{Row: 0, Col: 5}, kind: 'w', around: true, want: " bar", ok: true},
		{name: "aw no space either side", text: "(foo)", at: buffer.Pos{Row: 0, Col: 2}, kind: 'w', around: true, want: "foo", ok: true},
		{name: "aw after punctuation", text: "foo.bar", at: buffer.Pos{Row: 0, Col: 5}, kind: 'w', around: true, want: "bar", ok: true},
		{name: "iw punctuation", text: "foo.bar", at: buffer.Pos{Row: 0, Col: 3}, kind: 'w', around: false, want: ".", ok: true},
		{name: "iW", text: "foo.bar baz", at: buffer.Pos{Row: 0, Col: 1}, kind: 'W', around: false, want: "foo.bar", ok: true},
		{name: "aW", text: "foo.bar baz", at: buffer.Pos{Row: 0, Col: 1}, kind: 'W', around: true, want: "foo.bar ", ok: true},
		{name: "iw whitespace", text: "a   b", at: buffer.Pos{Row: 0, Col: 2}, kind: 'w', around: false, want: "   ", ok: true},
		{name: "iw empty line", text: "", at: buffer.Pos{Row: 0, Col: 0}, kind: 'w', around: false, want: "", ok: false},
		{name: "ip", text: "a\nb\n\nc\n", at: buffer.Pos{Row: 0, Col: 0}, kind: 'p', around: false, want: "a\nb\n", ok: true},
		{name: "ap", text: "a\nb\n\n\nc\n", at: buffer.Pos{Row: 1, Col: 0}, kind: 'p', around: true, want: "a\nb\n\n\n", ok: true},
		{name: "ap last paragraph", text: "a\n\nc\nd", at: buffer.Pos{Row: 2, Col: 0}, kind: 'p', around: true, want: "\nc\nd", ok: true},
		{name: "i(", text: "f(a, (b), c)", at: buffer.Pos{Row: 0, Col: 3}, kind: '(', around: false, want: "a, (b), c", ok: true},
		{name: "a(", text: "f(a, (b), c)", at: buffer.Pos{Row: 0, Col: 3}, kind: '(', around: true, want: "(a, (b), c)", ok: true},
		{name: "i) nested", text: "f(a, (b), c)", at: buffer.Pos{Row: 0, Col: 7}, kind: ')', around: false, want: "b", ok: true},
		{name: "i( on open", text: "f(a)", at: buffer.Pos{Row: 0, Col: 1}, kind: '(', around: false, want: "a", ok: true},
		{name: "i( on close", text: "f(a)", at: buffer.Pos{Row: 0, Col: 3}, kind: '(', around: false, want: "a", ok: true},
		{name: "i[", text: "x[1, 2]", at: buffer.Pos{Row: 0, Col: 4}, kind: '[', around: false, want: "1, 2", ok: true},
		{name: "i{ multiline", text: "{\n  a\n}", at: buffer.Pos{Row: 1, Col: 2}, kind: '}', around: false, want: "\n  a\n", ok: true},
		{name: "a<", text: "a<b>c", at: buffer.Pos{Row: 0, Col: 2}, kind: '>', around: true, want: "<b>", ok: true},
		{name: "i( none", text: "abc", at: buffer.Pos{Row: 0, Col: 1}, kind: '(', around: false, want: "", ok: false},
		{name: "i( outside", text: "(a) b", at: buffer.Pos{Row: 0, Col: 4}, kind: '(', around: false, want: "", ok: false},
		{name: "i( empty", text: "()", at: buffer.Pos{Row: 0, Col: 0}, kind: '(', around: false, want: "", ok: false},
		{name: "i\"", text: `x "hi there" y`, at: buffer.Pos{Row: 0, Col: 5}, kind: '"', around: false, want: "hi there", ok: true},
		{name: "a\"", text: `x "hi there" y`, at: buffer.Pos{Row: 0, Col: 5}, kind: '"', around: true, want: `"hi there"`, ok: true},
		{name: "i' second pair", text: "'a' 'b'", at: buffer.Pos{Row: 0, Col: 5}, kind: '\'', around: false, want: "b", ok: true},
		{name: "i` escaped", text: "`a\\`b`", at: buffer.Pos{Row: 0, Col: 1}, kind: '`', around: false, want: "a\\`b", ok: true},
		{name: "i\" outside", text: `"a" b`, at: buffer.Pos{Row: 0, Col: 4}, kind: '"', around: false, want: "", ok: false},
	}
	for _, c := range cases {
		b := buffer.New()
		b.Insert(c.text)
		b.Cur = c.at
		b.Anchor = nil
		ok := b.SelectTextObject(c.kind, c.around)
		if ok != c.ok {
			t.Errorf("%s: ok = %v", c.name, ok)
			continue
		}
		if ok && b.SelectedText() != c.want {
			t.Errorf("%s: selected %q, want %q", c.name, b.SelectedText(), c.want)
		}
	}
}

func TestSelectWordAtCursorDragFollowsTheWord(t *testing.T) {
	b := buffer.New()
	b.Insert("foo.bar baz")
	b.StartDrag(0, 5) // on "bar"
	if !b.SelectWordAtCursor() {
		t.Fatal("no word at the cursor")
	}
	if got := b.SelectedText(); got != "bar" {
		t.Fatalf("selected %q, want bar", got)
	}
	b.SetCursorDrag(0, 10) // drag to "z" of "baz": the word stays selected
	if got := b.SelectedText(); got != "bar baz" {
		t.Errorf("after the drag selected %q, want %q", got, "bar baz")
	}
	b.StartDrag(0, 20) // past the end of the line: no word
	if b.SelectWordAtCursor() {
		t.Error("selected a word past the end of the line")
	}
}
