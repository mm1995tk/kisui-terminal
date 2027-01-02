package lspui_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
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
		if got := lspui.OnLocation([]lspdata.Location{loc}, c.path, c.pos); got != c.want {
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
	if got := lspui.WithoutLocation([]lspdata.Location{at(3, 5, 10)}, "/a.go", pos); len(got) != 0 {
		t.Errorf("declaration only: got %v, want empty", got)
	}
	got := lspui.WithoutLocation([]lspdata.Location{at(3, 5, 10), at(8, 1, 6)}, "/a.go", pos)
	if len(got) != 1 || got[0].Range.Start.Line != 8 {
		t.Errorf("got %v, want only the usage on line 8", got)
	}
}

func TestActionRange(t *testing.T) {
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
	rng, ds := lspui.ActionRange(b, all)
	if rng.Start != (lspdata.Position{Line: 1, Character: 1}) || rng.End != rng.Start || len(ds) != 1 || ds[0].Message != "loop" {
		t.Errorf("inside: %+v %+v", rng, ds)
	}

	// Before the diagnostic on the same line: use the diagnostic's range.
	b.Cur = buffer.Pos{Row: 0, Col: 0}
	rng, ds = lspui.ActionRange(b, all)
	if rng != diag.Range || len(ds) != 1 || ds[0].Message != "loop" {
		t.Errorf("same line: %+v %+v", rng, ds)
	}

	// A selection is used as is.
	pos := buffer.Pos{Row: 3, Col: 0}
	b.Anchor = &pos
	b.Cur = buffer.Pos{Row: 3, Col: 2}
	rng, ds = lspui.ActionRange(b, all)
	if rng.End != (lspdata.Position{Line: 3, Character: 2}) || len(ds) != 1 || ds[0].Message != "other" {
		t.Errorf("selection: %+v %+v", rng, ds)
	}
}

// at is the place of line row (0-based) in the file at path.
func at(path string, row int) lspdata.Location {
	p := lspdata.Position{Line: row, Character: 0}
	return lspdata.Location{URI: lspdata.URI(path), Range: lspdata.Range{Start: p, End: p}}
}

// diagAt is a diagnostic at the start of line row.
func diagAt(row, sev int, message string) lspdata.Diagnostic {
	return lspdata.Diagnostic{
		Range:           at("/", row).Range,
		Severity:        sev,
		Message:         message,
		Source:          "",
		Code:            nil,
		Data:            nil,
		CodeDescription: nil,
	}
}

// picked is the only outcome, a Pick, with its rows as text.
func picked(t *testing.T, outs []lspui.Outcome) (lspui.Pick, []string) {
	t.Helper()
	if len(outs) != 1 {
		t.Fatalf("outcomes = %#v", outs)
	}
	p, ok := outs[0].(lspui.Pick)
	if !ok {
		t.Fatalf("outcomes = %#v", outs)
	}
	return p, texts(p.Rows)
}

func texts(rows []lspui.Row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Label.String()+" | "+r.Detail.String())
	}
	return out
}

func base(path string) string { return filepath.Base(path) }

func TestLocations(t *testing.T) {
	line := func(path string, n int) string { return fmt.Sprintf("\t%s line %d", base(path), n) }
	title := msg.T(dict.Dict.LSPReferences)
	if n := lspui.Locations(title, nil, base, line)[0].(lspui.Notice); n.Msg.String() != dict.Current().LSPNotFound(title) || !n.Bad {
		t.Errorf("none: %+v", n)
	}
	one := at("/x/a.go", 2)
	if g, ok := lspui.Locations(title, []lspdata.Location{one}, base, line)[0].(lspui.Goto); !ok || g.To != one {
		t.Errorf("one: %+v", g)
	}
	two := at("/x/b.go", 4)
	p, rows := picked(t, lspui.Locations(title, []lspdata.Location{one, two}, base, line))
	if want := []string{"a.go:3 | a.go line 2", "b.go:5 | b.go line 4"}; !slices.Equal(rows, want) {
		t.Errorf("rows = %q, want %q", rows, want)
	}
	if g, ok := p.Rows[1].Picked()[0].(lspui.Goto); !ok || g.To != two {
		t.Errorf("picked: %+v", g)
	}
}

func TestDiagnosticsOfTheProject(t *testing.T) {
	if k := notice(t, lspui.Diagnostics([]lspui.FileDiagnostics{{Path: "/x/a.go", Diags: nil}}, base)); !dicttest.Is(k, dict.Dict.LSPNoDiagnostics) {
		t.Errorf("none: said %q", k)
	}
	p, rows := picked(t, lspui.Diagnostics([]lspui.FileDiagnostics{
		{Path: "/x/a.go", Diags: []lspdata.Diagnostic{diagAt(0, 0, "boom\nmore")}},
		{Path: "/x/b.go", Diags: []lspdata.Diagnostic{diagAt(6, 2, "hm")}},
	}, base))
	if want := []string{"a.go:1 boom | " + dict.Current().SeverityError(), "b.go:7 hm | " + dict.Current().SeverityWarning()}; !slices.Equal(rows, want) {
		t.Errorf("rows = %q, want %q", rows, want)
	}
	if g, ok := p.Rows[1].Picked()[0].(lspui.Goto); !ok || g.To != at("/x/b.go", 6) {
		t.Errorf("picked: %+v", g)
	}
}

func TestStepDiagnosticGoesAround(t *testing.T) {
	b := typing("a\nb\nc\nd")
	if k := notice(t, lspui.StepDiagnostic(b, nil, 1)); !dicttest.Is(k, dict.Dict.LSPNoDiagnosticsInFile) {
		t.Errorf("none: said %q", k)
	}
	ds := []lspdata.Diagnostic{diagAt(1, 1, "one\nmore"), diagAt(2, 1, "two")}
	for _, c := range []struct {
		from, dir, want int
		said            string
	}{
		{from: 0, dir: 1, want: 1, said: "one"},
		{from: 1, dir: 1, want: 2, said: "two"},
		{from: 2, dir: 1, want: 1, said: "one"},
		{from: 3, dir: -1, want: 2, said: "two"},
		{from: 2, dir: -1, want: 1, said: "one"},
		{from: 1, dir: -1, want: 2, said: "two"},
	} {
		b.Cur = buffer.Pos{Row: c.from, Col: 0}
		outs := lspui.StepDiagnostic(b, ds, c.dir)
		if len(outs) != 2 || outs[0] != (lspui.MoveCursor{In: b, To: buffer.Pos{Row: c.want, Col: 0}}) || outs[1].(lspui.Notice).Msg.String() != c.said {
			t.Errorf("from %d by %d: %+v", c.from, c.dir, outs)
		}
	}
}

func symbol(name string, row int) lspdata.Symbol {
	l := at("/x/a.go", row)
	return lspdata.Symbol{Name: name, Kind: 12, Container: "", URI: l.URI, Range: l.Range}
}

func TestSymbolsOfAFile(t *testing.T) {
	if k := notice(t, lspui.Symbols(nil)); !dicttest.Is(k, dict.Dict.SymbolsNone) {
		t.Errorf("none: said %q", k)
	}
	p, rows := picked(t, lspui.Symbols([]lspdata.Symbol{symbol("run", 3)}))
	if want := []string{"run | " + dict.Current().SymbolFunction() + "  " + dict.Current().SymbolsLine("4")}; !slices.Equal(rows, want) {
		t.Errorf("rows = %q, want %q", rows, want)
	}
	if g, ok := p.Rows[0].Picked()[0].(lspui.Goto); !ok || g.To != at("/x/a.go", 3) {
		t.Errorf("picked: %+v", g)
	}
}

// The row of a symbol says what it is in. The file is named only in the list of the project.
func TestSymbolInsideAnother(t *testing.T) {
	s := symbol("Start", 11)
	s.Kind, s.Container = 6, "Server"
	_, rows := picked(t, lspui.Symbols([]lspdata.Symbol{s}))
	if want := []string{"Start | " + dict.Current().SymbolMethod() + "  Server  " + dict.Current().SymbolsLine("12")}; !slices.Equal(rows, want) {
		t.Errorf("file: %q, want %q", rows, want)
	}
	p := closed().Symbols()
	p.Open()
	asked := p.Settled(p.Typed()[0].(lspui.SymbolsTyped))[0].(lspui.SymbolsWanted)
	rows = texts(p.Take(asked, []lspdata.Symbol{s}, func(string) string { return "a/b.go" })[0].(lspui.Relist).Rows)
	if want := []string{"Start | " + dict.Current().SymbolMethod() + "  Server  a/b.go:12"}; !slices.Equal(rows, want) {
		t.Errorf("project: %q, want %q", rows, want)
	}
}

// Typing asks the server once it rests, and an answer to what was typed before
// changes nothing.
func TestProjectSymbolsFollowTyping(t *testing.T) {
	p := closed().Symbols()
	p.Open()
	first := p.Typed()[0].(lspui.SymbolsTyped)
	second := p.Typed()[0].(lspui.SymbolsTyped)
	if outs := p.Settled(first); outs != nil {
		t.Errorf("more was typed: %#v", outs)
	}
	asked := p.Settled(second)[0].(lspui.SymbolsWanted)
	rows := p.Take(asked, []lspdata.Symbol{symbol("run", 3)}, base)[0].(lspui.Relist).Rows
	if want := []string{"run | " + dict.Current().SymbolFunction() + "  a.go:4"}; !slices.Equal(texts(rows), want) {
		t.Errorf("rows = %q, want %q", texts(rows), want)
	}
	p.Typed()
	if outs := p.Take(asked, nil, base); outs != nil {
		t.Errorf("a late answer: %#v", outs)
	}
	if g, ok := p.Picked(0)[0].(lspui.Goto); !ok || g.To != at("/x/a.go", 3) {
		t.Errorf("picked: %+v", g)
	}
	p.Open()
	if outs := p.Picked(0); outs != nil {
		t.Errorf("a list opened again has a row: %#v", outs)
	}
}

func action(title, kind string, preferred bool) lspdata.CodeAction {
	return lspdata.CodeAction{Title: title, Kind: kind, IsPreferred: preferred, Edit: nil, Command: nil, Raw: nil}
}

func TestActionsAreListedFixesFirst(t *testing.T) {
	if k := notice(t, lspui.Actions(nil)); !dicttest.Is(k, dict.Dict.LSPNoActions) {
		t.Errorf("none: said %q", k)
	}
	p, rows := picked(t, lspui.Actions([]lspdata.CodeAction{
		action("inline", "refactor.inline", false),
		action("fix", "quickfix.x", false),
		action("best", "quickfix", true),
	}))
	if want := []string{"best | quickfix", "fix | quickfix.x", "inline | refactor.inline"}; !slices.Equal(rows, want) {
		t.Errorf("rows = %q, want %q", rows, want)
	}
	if r, ok := p.Rows[1].Picked()[0].(lspui.Resolve); !ok || r.Action.Title != "fix" {
		t.Errorf("picked: %+v", r)
	}
}

func TestResolvedActionEditsThenRunsItsCommand(t *testing.T) {
	act := action("fix", "quickfix", false)
	if k := notice(t, lspui.Resolved(act)); !dicttest.Is(k, dict.Dict.LSPNoEdit) {
		t.Errorf("no edit, no command: said %q", k)
	}
	cmd := lspdata.Command{Title: "", Command: "tidy", Arguments: nil}
	act.Command = &cmd
	act.Edit = lspdata.WorkspaceEdit{lspdata.URI("/x/a.go"): {{Range: at("/", 0).Range, NewText: "x"}}}
	outs := lspui.Resolved(act)
	if len(outs) != 2 {
		t.Fatalf("outcomes = %#v", outs)
	}
	if e, ok := outs[0].(lspui.Edit); !ok || len(e.Files) != 1 {
		t.Errorf("first: %#v", outs[0])
	}
	if e, ok := outs[1].(lspui.Execute); !ok || e.Command.Command != "tidy" {
		t.Errorf("then: %#v", outs[1])
	}
}
