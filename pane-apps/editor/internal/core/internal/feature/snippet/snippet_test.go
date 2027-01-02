package snippet_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// started is a buffer with text, the snippet put at its end, and the snippet.
func started(t *testing.T, text, snip string) (*snippet.State, *buffer.Buffer) {
	t.Helper()
	b := buffer.New()
	b.Insert(text)
	var s snippet.State
	s.Start(b, b.Cur, snip)
	return &s, b
}

func TestStopsAreFilledInOrder(t *testing.T) {
	s, b := started(t, "fmt.", "f(${1:a}, ${2:b})$0")
	if !s.Open() || b.Text() != "fmt.f(a, b)" || b.SelectedText() != "a" {
		t.Fatalf("started: open %v, text %q, selected %q", s.Open(), b.Text(), b.SelectedText())
	}
	b.Insert("xy")
	if !s.Key("tab", b) || b.SelectedText() != "b" {
		t.Fatalf("Tab: selected %q", b.SelectedText())
	}
	if !s.Key("shift+tab", b) || b.SelectedText() != "xy" {
		t.Fatalf("Shift+Tab: selected %q", b.SelectedText())
	}
	if !s.Key("shift+tab", b) || b.SelectedText() != "xy" {
		t.Fatalf("Shift+Tab on the first stop: selected %q", b.SelectedText())
	}
	s.Key("tab", b)
	if !s.Key("tab", b) || s.Open() || b.HasMarks() || b.Cur != (buffer.Pos{Row: 0, Col: 12}) {
		t.Fatalf("the last stop: open %v, marks %v, cursor %v", s.Open(), b.HasMarks(), b.Cur)
	}
	if s.Key("tab", b) {
		t.Error("Tab after the end is the snippet's")
	}
}

func TestSnippetWithoutStopsIsOnlyText(t *testing.T) {
	s, b := started(t, "", "a\nb")
	if s.Open() || b.Text() != "a\nb" || b.Cur != (buffer.Pos{Row: 1, Col: 1}) {
		t.Errorf("open %v, text %q, cursor %v", s.Open(), b.Text(), b.Cur)
	}
	s, b = started(t, "", "f($0)")
	if s.Open() || b.Cur != (buffer.Pos{Row: 0, Col: 2}) {
		t.Errorf("$0 only: open %v, cursor %v", s.Open(), b.Cur)
	}
}

func TestOtherKeysAreNotTheSnippets(t *testing.T) {
	s, b := started(t, "", "f(${1:a}, ${2:b})")
	if s.Key("x", b) || !s.Open() {
		t.Error("a letter ended the snippet, or was taken")
	}
	if s.Key("esc", b) || s.Open() {
		t.Error("Esc is the editor's too, and ends the snippet")
	}
}

// The snippet ends at the first key after the cursor left its stop, or once
// text is typed elsewhere.
func TestSnippetEndsWhenLeft(t *testing.T) {
	for _, c := range []struct {
		name  string
		leave func(b *buffer.Buffer) (typedInto *buffer.Buffer)
	}{
		{name: "the cursor before the stop", leave: func(b *buffer.Buffer) *buffer.Buffer { b.SetCursor(0, 0, false); return b }},
		{name: "the cursor after the stop", leave: func(b *buffer.Buffer) *buffer.Buffer { b.SetCursor(0, 5, false); return b }},
		{name: "no file", leave: func(*buffer.Buffer) *buffer.Buffer { return nil }},
		{name: "another file", leave: func(*buffer.Buffer) *buffer.Buffer { return buffer.New() }},
		{name: "undo", leave: func(b *buffer.Buffer) *buffer.Buffer { b.Undo(); return b }},
	} {
		s, b := started(t, "", "f(${1:a}, ${2:b})")
		if s.Key("tab", c.leave(b)) || s.Open() || b.HasMarks() {
			t.Errorf("%s: open %v, marks %v", c.name, s.Open(), b.HasMarks())
		}
	}
}

// typeAll types text a character at a time, at every cursor.
func typeAll(b *buffer.Buffer, text string) {
	for _, r := range text {
		b.ForEachCursor(func() { b.TypeRune(r) })
	}
}

func TestMirrorsAreFilledTogether(t *testing.T) {
	_, b := started(t, "", "${1:n} := $1")
	typeAll(b, "ab")
	if got := b.Text(); got != "ab := ab" {
		t.Errorf("text = %q", got)
	}
}

// What is typed into a stop does not go into another that touches it, in
// whichever order the text has them.
func TestStopsThatTouch(t *testing.T) {
	for _, c := range []struct{ snip, first, second, want string }{
		{snip: "${1:x}${2:y}", first: "ab", second: "Z", want: "abZ"},
		{snip: "${2:b}${1:a}", first: "x", second: "Z", want: "Zx"},
		{snip: "$1$2", first: "p", second: "q", want: "pq"},
		{snip: "${1:a} ${2:b}${1:c}", first: "x", second: "Z", want: "x Zx"},
		{snip: "${1:a}${2:b}${1:c}", first: "x", second: "Z", want: "xZx"},
	} {
		s, b := started(t, "", c.snip)
		typeAll(b, c.first)
		if !s.Key("tab", b) {
			t.Fatalf("%q: Tab is not the snippet's", c.snip)
		}
		typeAll(b, c.second)
		if got := b.Text(); got != c.want {
			t.Errorf("%q: text = %q, want %q", c.snip, got, c.want)
		}
	}

	// the end right after the only stop
	s, b := started(t, "", "${1:x}$0")
	typeAll(b, "ab")
	if !s.Key("tab", b) || s.Open() || b.Cur != (buffer.Pos{Row: 0, Col: 2}) || b.Anchor != nil {
		t.Errorf("cursor = %v anchor = %v being filled in: %v", b.Cur, b.Anchor, s.Open())
	}
}
