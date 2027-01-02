package language_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// formattedBy is a text whose language has the formatter f, and the servers it is formatted
// through.
func formattedBy(t *testing.T, f *settings.Formatter, text string) (*language.State, *desk.State, *desk.Tab) {
	t.Helper()
	dir := t.TempDir()
	s, d := served(t, dir, func(string, json.RawMessage) any { return nil })
	tab := tabOf(t, dir, "a.txt", text)
	d.Add(tab)
	lang := settings.Language{
		Name: "x", LanguageID: "", FileTypes: nil, Globs: nil, Roots: nil, Servers: nil, ServersChosen: false, Formatter: f, TabWidth: 0, IndentUnit: "",
	}
	tab.Speak(&lang)
	return s, d, tab
}

// The command gets the text and the name of the file, and what it makes of them is one
// step of undo that leaves the cursor.
func TestFormatterCommand(t *testing.T) {
	// upper-cases stdin, and echoes the buffer name on the first line
	formatter := settings.Formatter{Command: "sh", Args: []string{"-c", `echo "$1"; tr a-z A-Z`, "sh", "%{buffer_name}"}}
	s, d, tab := formattedBy(t, &formatter, "one\ntwo\nthree\n")
	b := tab.Buf
	b.Cur = buffer.Pos{Row: 2, Col: 2}
	outs := s.Take(answer(t, s.Format(d, tab, true)), d, false)
	if len(outs) != 1 || outs[0] != (language.Formatted{Tab: tab, Save: true}) {
		t.Errorf("outcomes = %#v", outs)
	}
	if got, want := b.Text(), "a.txt\nONE\nTWO\nTHREE\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if b.Cur != (buffer.Pos{Row: 2, Col: 2}) {
		t.Fatalf("cursor moved: %v", b.Cur)
	}
	b.Undo()
	if got := b.Text(); got != "one\ntwo\nthree\n" {
		t.Fatalf("undo once -> %q", got)
	}
}

func TestFormatterFailureKeepsText(t *testing.T) {
	for _, c := range []struct {
		formatter settings.Formatter
		said      string
	}{
		{formatter: settings.Formatter{Command: "sh", Args: []string{"-c", "echo boom >&2; echo garbage; exit 3"}}, said: "boom"},
		{formatter: settings.Formatter{Command: "shijimi-no-such-formatter", Args: nil}, said: "shijimi-no-such-formatter"},
	} {
		s, d, tab := formattedBy(t, &c.formatter, "one\n")
		outs := s.Take(answer(t, s.Format(d, tab, true)), d, false)
		if got := tab.Buf.Text(); got != "one\n" {
			t.Errorf("%s: the text is %q", c.said, got)
		}
		if len(outs) != 1 {
			t.Fatalf("%s: outcomes = %#v", c.said, outs)
		}
		if f, ok := outs[0].(language.Failed); !ok || !strings.Contains(f.Err.Error(), c.said) {
			t.Errorf("%s: outcomes = %#v", c.said, outs)
		}
	}
}

// What was typed while the formatter ran stays.
func TestFormatterLeavesATextEditedMeanwhile(t *testing.T) {
	formatter := settings.Formatter{Command: "tr", Args: []string{"a-z", "A-Z"}}
	s, d, tab := formattedBy(t, &formatter, "one\n")
	reply := answer(t, s.Format(d, tab, true))
	tab.Buf.Insert("x")
	outs := s.Take(reply, d, true)
	if got := tab.Buf.Text(); got != "xone\n" {
		t.Errorf("the text is %q", got)
	}
	if len(outs) != 1 {
		t.Fatalf("outcomes = %#v", outs)
	}
	if f, ok := outs[0].(language.Failed); !ok || f.Err.Error() != dict.Current().FormatterStale() {
		t.Errorf("outcomes = %#v", outs)
	}
}
