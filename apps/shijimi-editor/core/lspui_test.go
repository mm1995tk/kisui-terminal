package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
)

// answered is a core with text in insert mode, the cursor at its end, and the
// completion list of its last word open with one candidate.
func answered(t *testing.T, text, insert string, format int) *Core {
	t.Helper()
	a := newCoreWithText(t, "")
	a.Focus = FocusEditor
	a.Helix.Mode = ModeInsert
	b := a.CurText().Buf
	b.Insert(text)
	a.HandleEvent(CompletionMsg{Buf: b, Start: lspui.WordStart(b), Items: []lspdata.CompletionItem{{
		Label:            insert,
		Detail:           "",
		Kind:             0,
		InsertText:       insert,
		FilterText:       "",
		SortText:         "",
		TextEdit:         nil,
		InsertTextFormat: format,
	}}})
	if !a.Completing() {
		t.Fatal("no completion list")
	}
	return a
}

func TestAcceptedCompletionGoesIntoTheFile(t *testing.T) {
	a := answered(t, "x = fo", "foo", 0)
	pressKeys(a, "enter")
	if got := a.CurText().Buf.Text(); got != "x = foo" || a.LspUI.Comp != nil || !a.Follow {
		t.Errorf("text = %q, list %+v, follow %v", got, a.LspUI.Comp, a.Follow)
	}

	a = answered(t, "fo", "foo(${1:a})", 2)
	pressKeys(a, "enter")
	if got := a.CurText().Buf.Text(); got != "foo(a)" || a.snip == nil {
		t.Errorf("snippet: text = %q, session %v", got, a.snip)
	}
}

func TestRepliesWithNothingToShowAreSaid(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.HandleEvent(HoverMsg{Text: "", Mouse: nil})
	if a.Status.Msg.Key != "app.nohover" || a.Status.Err {
		t.Errorf("hover: %+v", a.Status)
	}
	a.HandleEvent(signatureMsg{Asked: a.LspUI.Sig.Ask(a.CurText().Buf, true), Help: nil})
	if a.Status.Msg.Key != "sig.none" || a.Status.Err {
		t.Errorf("signature: %+v", a.Status)
	}
}

func TestPointerOnAWordWaitsBeforeItsHover(t *testing.T) {
	a := newCoreWithText(t, "word\n")
	effs := a.PointerRests(buffer.Pos{Row: 0, Col: 1}, NewWordSpan(0, 0, 4), true, false)
	if len(effs) != 1 {
		t.Fatalf("effects = %#v", effs)
	}
	timer, ok := effs[0].(StartTimer)
	if !ok {
		t.Fatalf("effects = %#v", effs)
	}
	if d, ok := timer.Fire.(HoverDwell); !ok || d.Seq != a.LspUI.Hover.Seq {
		t.Errorf("the timer fires %#v", timer.Fire)
	}
}

func TestOnLocation(t *testing.T) {
	loc := lspdata.Location{URI: lspdata.URI("/a.go"), Range: lspdata.Range{
		Start: lspdata.Position{Line: 3, Character: 5},
		End:   lspdata.Position{Line: 3, Character: 10},
	}}
	cases := []struct {
		path string
		pos  lspdata.Position
		want bool
	}{
		{path: "/a.go", pos: lspdata.Position{Line: 3, Character: 5}, want: true},
		{path: "/a.go", pos: lspdata.Position{Line: 3, Character: 7}, want: true},
		{path: "/a.go", pos: lspdata.Position{Line: 3, Character: 10}, want: true},
		{path: "/a.go", pos: lspdata.Position{Line: 3, Character: 4}, want: false},
		{path: "/a.go", pos: lspdata.Position{Line: 3, Character: 11}, want: false},
		{path: "/a.go", pos: lspdata.Position{Line: 2, Character: 7}, want: false},
		{path: "/b.go", pos: lspdata.Position{Line: 3, Character: 7}, want: false},
	}
	for _, c := range cases {
		if got := onLocation([]lspdata.Location{loc}, c.path, c.pos); got != c.want {
			t.Errorf("%s %+v: got %v, want %v", c.path, c.pos, got, c.want)
		}
	}
}

func TestWithoutLocation(t *testing.T) {
	at := func(line, c0, c1 int) lspdata.Location {
		return lspdata.Location{URI: lspdata.URI("/a.go"), Range: lspdata.Range{
			Start: lspdata.Position{Line: line, Character: c0},
			End:   lspdata.Position{Line: line, Character: c1},
		}}
	}
	pos := lspdata.Position{Line: 3, Character: 7}
	if got := withoutLocation([]lspdata.Location{at(3, 5, 10)}, "/a.go", pos); len(got) != 0 {
		t.Errorf("declaration only: got %v, want empty", got)
	}
	got := withoutLocation([]lspdata.Location{at(3, 5, 10), at(8, 1, 6)}, "/a.go", pos)
	if len(got) != 1 || got[0].Range.Start.Line != 8 {
		t.Errorf("got %v, want only the usage on line 8", got)
	}
}

func TestCodeActionRange(t *testing.T) {
	b := buffer.New()
	b.Insert("for x {\n\treturn\n}\nnext")
	diag := lspdata.Diagnostic{Message: "loop", Range: lspdata.Range{
		Start: lspdata.Position{Line: 0, Character: 4},
		End:   lspdata.Position{Line: 2, Character: 1},
	},
		Severity:        0,
		Source:          "",
		Code:            nil,
		Data:            nil,
		CodeDescription: nil,
	}
	other := lspdata.Diagnostic{Message: "other", Range: lspdata.Range{
		Start: lspdata.Position{Line: 3, Character: 0},
		End:   lspdata.Position{Line: 3, Character: 4},
	},
		Severity:        0,
		Source:          "",
		Code:            nil,
		Data:            nil,
		CodeDescription: nil,
	}
	all := []lspdata.Diagnostic{diag, other}

	// Inside the diagnostic: ask at the cursor.
	b.Anchor = nil
	b.Cur = buffer.Pos{Row: 1, Col: 1}
	rng, ds := codeActionRange(b, all)
	if rng.Start != (lspdata.Position{Line: 1, Character: 1}) || rng.End != rng.Start || len(ds) != 1 || ds[0].Message != "loop" {
		t.Errorf("inside: %+v %+v", rng, ds)
	}

	// Before the diagnostic on the same line: use the diagnostic's range.
	b.Cur = buffer.Pos{Row: 0, Col: 0}
	rng, ds = codeActionRange(b, all)
	if rng != diag.Range || len(ds) != 1 || ds[0].Message != "loop" {
		t.Errorf("same line: %+v %+v", rng, ds)
	}

	// A selection is used as is.
	pos := buffer.Pos{Row: 3, Col: 0}
	b.Anchor = &pos
	b.Cur = buffer.Pos{Row: 3, Col: 2}
	rng, ds = codeActionRange(b, all)
	if rng.End != (lspdata.Position{Line: 3, Character: 2}) || len(ds) != 1 || ds[0].Message != "other" {
		t.Errorf("selection: %+v %+v", rng, ds)
	}
}

func TestSymbolDetail(t *testing.T) {
	s := lspdata.Symbol{
		Name:      "Start",
		Kind:      6,
		Container: "Server",
		Range:     lspdata.Range{Start: lspdata.Position{Line: 11, Character: 0}, End: lspdata.Position{Line: 0, Character: 0}},
		URI:       "",
	}
	if got := tt(symbolDetail(s, "")); got != "sym.method()  Server  symui.line(12)" {
		t.Errorf("file: %q", got)
	}
	if got := tt(symbolDetail(s, "a/b.go")); got != "sym.method()  Server  a/b.go:12" {
		t.Errorf("project: %q", got)
	}
}
