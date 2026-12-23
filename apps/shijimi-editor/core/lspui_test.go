package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
)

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
