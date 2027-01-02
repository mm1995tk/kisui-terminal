package agent_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

func TestPlaceText(t *testing.T) {
	diags := []lspdata.Diagnostic{
		{
			Range:           lspdata.Range{Start: lspdata.Position{Line: 1, Character: 0}, End: lspdata.Position{Line: 1, Character: 3}},
			Severity:        1,
			Message:         "bad\nmore",
			Source:          "gopls",
			Code:            nil,
			Data:            nil,
			CodeDescription: nil,
		},
		{
			Range:           lspdata.Range{Start: lspdata.Position{Line: 9, Character: 0}, End: lspdata.Position{Line: 9, Character: 0}},
			Severity:        2,
			Message:         "far",
			Source:          "",
			Code:            nil,
			Data:            nil,
			CodeDescription: nil,
		},
	}
	text := func(from, to int, selected string, diags []lspdata.Diagnostic) string {
		return agent.Place{Path: "a.go", From: from, To: to, Selected: selected, Diags: diags}.Text()
	}
	want := "a.go:2-3\n```\nx := 1\ny\n```\na.go:2: [Error] bad (gopls)\n"
	if got := text(1, 2, "x := 1\ny", diags); got != want {
		t.Errorf("got %q want %q", got, want)
	}
	if got := text(4, 4, "", nil); got != "a.go:5\n" {
		t.Errorf("cursor only: %q", got)
	}
	if got := text(0, 299, strings.Repeat("l\n", 300), nil); !strings.Contains(got, dict.Current().AgentContextElided(101)) {
		t.Errorf("not truncated: %q", got[len(got)-60:])
	}
}

// The place is the lines of the selection without one it only touches the start
// of, or the line of the cursor.
func TestPlaceIn(t *testing.T) {
	b := buffer.New()
	b.Lines = [][]rune{[]rune("one"), []rune("two"), []rune("three")}
	b.Cur = buffer.Pos{Row: 1, Col: 2}
	if p := agent.PlaceIn(b, "a", nil); p.From != 1 || p.To != 1 || p.Selected != "" {
		t.Errorf("cursor: %+v", p)
	}
	b.SelectRange(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 2, Col: 0})
	if p := agent.PlaceIn(b, "a", nil); p.From != 0 || p.To != 1 || p.Selected != "one\ntwo" {
		t.Errorf("up to the start of a line: %+v", p)
	}
	b.SelectRange(buffer.Pos{Row: 0, Col: 1}, buffer.Pos{Row: 1, Col: 2})
	if p := agent.PlaceIn(b, "a", nil); p.From != 0 || p.To != 1 || p.Selected != "ne\ntw" {
		t.Errorf("within lines: %+v", p)
	}
}

// Enter gives the text to paste and closes the box; Esc only closes it; the
// scroll stays inside the text.
func TestContextKey(t *testing.T) {
	press := func(s *agent.State, code rune) []agent.Outcome {
		return s.ContextKey(keys.Key{Code: code, Text: "", Mod: 0, ShiftedCode: 0, BaseCode: 0, Repeat: false})
	}
	var s agent.State
	s.OfferContext("a\nb\nc\n")
	for range 5 {
		if o := press(&s, keys.KeyDown); o != nil {
			t.Fatalf("scrolling asks for %v", o)
		}
	}
	if s.FitContext(2); s.Context().Scroll != 1 {
		t.Errorf("scroll = %d, want the last that fills the box", s.Context().Scroll)
	}
	if s.FitContext(9); s.Context().Scroll != 0 {
		t.Errorf("scroll = %d in a box higher than the text", s.Context().Scroll)
	}
	if press(&s, keys.KeyUp); s.Context().Scroll != 0 {
		t.Errorf("scroll = %d above the top", s.Context().Scroll)
	}
	if o := press(&s, keys.KeyEnter); len(o) != 1 || o[0] != (agent.Paste{Text: "a\nb\nc\n"}) || s.Context() != nil {
		t.Errorf("Enter: %v, box %v", o, s.Context())
	}
	s.OfferContext("a")
	if o := press(&s, keys.KeyEscape); o != nil || s.Context() != nil {
		t.Errorf("Esc: %v, box %v", o, s.Context())
	}
	s.FitContext(2) // no box
}
