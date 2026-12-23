package core

import (
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
)

func TestLineDiffEdit(t *testing.T) {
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
		if e, ok := lineDiffEdit(b, c.new); ok {
			b.ApplyEdits([]buffer.Edit{e})
		}
		if got := b.Text(); got != c.new {
			t.Errorf("%q -> %q: got %q", c.old, c.new, got)
		}
	}
}

func TestFormatterCommand(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	tb := a.CurText()
	b := tb.Buf
	// upper-cases stdin, and echoes the buffer name on the first line
	formatter := config.Formatter{
		Command: "sh", Args: []string{"-c", `echo "$1"; tr a-z A-Z`, "sh", "%{buffer_name}"},
	}
	language := config.Language{Name: "x", Formatter: &formatter,
		LanguageID:    "",
		FileTypes:     nil,
		Globs:         nil,
		Roots:         nil,
		Servers:       nil,
		ServersChosen: false,
		IndentUnit:    "",
	}
	tb.Lang = &language
	b.Cur = buffer.Pos{Row: 2, Col: 2}
	msg := runOf(t, a.Format(false))
	a.Update(msg)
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

func TestFormatterFailureKeepsBuffer(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	tb := a.CurText()
	for _, f := range []*config.Formatter{
		{Command: "sh", Args: []string{"-c", "echo boom >&2; echo garbage; exit 3"}},
		{Command: "shijimi-no-such-formatter", Args: nil},
	} {
		language := config.Language{
			Name:          "x",
			Formatter:     f,
			LanguageID:    "",
			FileTypes:     nil,
			Globs:         nil,
			Roots:         nil,
			Servers:       nil,
			ServersChosen: false,
			IndentUnit:    "",
		}
		tb.Lang = &language
		a.Update(runOf(t, a.Format(false)))
		if got := tb.Buf.Text(); got != "one\n" {
			t.Fatalf("buffer changed: %q", got)
		}
	}
	formatter := config.Formatter{Command: "sh", Args: []string{"-c", "echo boom >&2; exit 1"}}
	tb.Lang.Formatter = &formatter
	msg := runOf(t, a.Format(false)).(FormatterDoneMsg)
	if msg.Err == nil || !strings.Contains(msg.Err.Error(), "boom") {
		t.Fatalf("err = %v", msg.Err)
	}
}
