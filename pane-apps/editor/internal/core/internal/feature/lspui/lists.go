package lspui

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Row is a place, a symbol or a code action among others for the person to
// pick one from.
type Row struct {
	Label, Detail msg.Msg
	About         *view.About // what it is about; nil for none
	then          Outcome
}

// Picked is what follows when the person picks the row.
func (r Row) Picked() []Outcome { return []Outcome{r.then} }

// OnLocation reports whether pos in the file at path lies within one of locs.
func OnLocation(locs []lspdata.Location, path string, pos lspdata.Position) bool {
	return slices.ContainsFunc(locs, func(l lspdata.Location) bool {
		return lspdata.Path(l.URI) == path && covers(l.Range, pos)
	})
}

// WithoutLocation returns locs minus those containing pos in the file at path.
func WithoutLocation(locs []lspdata.Location, path string, pos lspdata.Position) []lspdata.Location {
	var out []lspdata.Location
	for _, l := range locs {
		if !OnLocation([]lspdata.Location{l}, path, pos) {
			out = append(out, l)
		}
	}
	return out
}

// Locations goes to the place a server answered with, or lists them when there
// are more. title says what they are of. rel is how a path is shown and line
// the text of line n (0-based) of a file.
func Locations(title msg.Msg, locs []lspdata.Location, rel func(path string) string, line func(path string, n int) string) []Outcome {
	switch len(locs) {
	case 0:
		return []Outcome{Notice{Msg: msg.T1[fmt.Stringer](dict.Dict.LSPNotFound, title), Bad: true}}
	case 1:
		return []Outcome{Goto{To: locs[0]}}
	}
	rows := make([]Row, len(locs))
	for i, l := range locs {
		p := lspdata.Path(l.URI)
		text := strings.TrimSpace(line(p, l.Range.Start.Line))
		about := view.AboutFile(rel(p), text)
		rows[i] = Row{
			Label:  msg.S(fmt.Sprintf("%s:%d", rel(p), l.Range.Start.Line+1)),
			Detail: msg.S(text),
			About:  about,
			then:   Goto{To: l},
		}
	}
	return []Outcome{Pick{Title: title, Rows: rows}}
}

// ---- diagnostics ----

// FileDiagnostics is the diagnostics of the file at Path.
type FileDiagnostics struct {
	Path  string
	Diags []lspdata.Diagnostic
}

// Diagnostics lists the diagnostics of files. rel is how a path is shown.
func Diagnostics(files []FileDiagnostics, rel func(path string) string) []Outcome {
	var rows []Row
	for _, f := range files {
		for _, d := range f.Diags {
			at := fmt.Sprintf("%s:%d ", rel(f.Path), d.Range.Start.Line+1)
			about := view.AboutFile(rel(f.Path), "")
			about.Lead, about.Grave = utf8.RuneCountInString(at), graveOf(d.Severity)
			rows = append(rows, Row{
				Label:  msg.S(at + firstLine(d.Message)),
				Detail: lspdata.SeverityName(d.Severity),
				About:  about,
				then:   Goto{To: lspdata.Location{URI: lspdata.URI(f.Path), Range: d.Range}},
			})
		}
	}
	if len(rows) == 0 {
		return said(msg.T(dict.Dict.LSPNoDiagnostics))
	}
	return []Outcome{Pick{Title: msg.T(dict.Dict.AgentContextDiagnostics), Rows: rows}}
}

// StepDiagnostic moves from the cursor of b to the next (dir 1) or previous
// (dir -1) of its diagnostics ds, around the ends, and says what it is. ds are
// in the order of the file.
func StepDiagnostic(b *buffer.Buffer, ds []lspdata.Diagnostic, dir int) []Outcome {
	if len(ds) == 0 {
		return said(msg.T(dict.Dict.LSPNoDiagnosticsInFile))
	}
	at := func(d lspdata.Diagnostic) buffer.Pos { return lspdata.PosIn(b, d.Range.Start) }
	var target lspdata.Diagnostic
	if dir > 0 {
		i := slices.IndexFunc(ds, func(d lspdata.Diagnostic) bool { return b.Cur.Less(at(d)) })
		target = ds[max(i, 0)]
	} else {
		target = ds[len(ds)-1]
		for _, d := range slices.Backward(ds) {
			if at(d).Less(b.Cur) {
				target = d
				break
			}
		}
	}
	return []Outcome{
		MoveCursor{In: b, To: at(target)},
		Notice{Msg: msg.S(firstLine(target.Message)), Bad: false},
	}
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return s
}

// ---- symbols ----

// Symbols lists the symbols of a file.
func Symbols(syms []lspdata.Symbol) []Outcome {
	if len(syms) == 0 {
		return said(msg.T(dict.Dict.SymbolsNone))
	}
	return []Outcome{Pick{
		Title: msg.T(dict.Dict.SymbolsTitle),
		Rows:  symbolRows(syms, func(string) string { return "" }),
	}}
}

// symbolRows is the rows of syms. file is how the file at path is shown, ""
// when it is not.
func symbolRows(syms []lspdata.Symbol, file func(path string) string) []Row {
	rows := make([]Row, len(syms))
	for i, s := range syms {
		rows[i] = Row{
			Label:  msg.S(s.Name),
			Detail: symbolDetail(s, file(lspdata.Path(s.URI))),
			About:  aboutSymbol(s, file(lspdata.Path(s.URI))),
			then:   Goto{To: lspdata.Location{URI: s.URI, Range: s.Range}},
		}
	}
	return rows
}

// symbolDetail is the dim text after a symbol's name: its kind, the symbol it
// is inside, and where it is (the file too, when file is not empty).
func symbolDetail(s lspdata.Symbol, file string) msg.Msg {
	d := lspdata.SymbolKindName(s.Kind)
	if s.Container != "" {
		d = d.Add("  ", s.Container)
	}
	line := fmt.Sprintf("%d", s.Range.Start.Line+1)
	if file != "" {
		return d.Add("  ", file, ":", line)
	}
	return d.Add("  ", msg.T1(dict.Dict.SymbolsLine, line))
}

// symbolsDelay is how long the input rests before the server is asked for the
// project's symbols again.
const symbolsDelay = 250 * time.Millisecond

// ProjectSymbols is the list of the project's symbols, which the language
// server matches: it is asked for again as the person types.
type ProjectSymbols struct {
	seq  int // bumped on every edit of the input; late answers are dropped
	rows []Row
}

// Open starts an empty list.
func (p *ProjectSymbols) Open() {
	p.seq++
	p.rows = nil
}

// Typed is an edit of the input.
func (p *ProjectSymbols) Typed() []Outcome {
	p.seq++
	return []Outcome{SymbolsTyped{After: symbolsDelay, seq: p.seq}}
}

// Settled is called when the wait of t is over. It asks for the symbols,
// unless more was typed since.
func (p *ProjectSymbols) Settled(t SymbolsTyped) []Outcome {
	if t.seq != p.seq {
		return nil
	}
	return []Outcome{SymbolsWanted{seq: t.seq}}
}

// Take lists the symbols syms that the server answered w with, unless more was
// typed since. rel is how a path is shown.
func (p *ProjectSymbols) Take(w SymbolsWanted, syms []lspdata.Symbol, rel func(path string) string) []Outcome {
	if w.seq != p.seq {
		return nil
	}
	p.rows = symbolRows(syms, rel)
	return []Outcome{Relist{Rows: p.rows}}
}

// Picked is what follows when the person picks row i.
func (p *ProjectSymbols) Picked(i int) []Outcome {
	if i >= len(p.rows) {
		return nil
	}
	return p.rows[i].Picked()
}

// aboutSymbol is what the row of s is about; file is as in symbolDetail.
func aboutSymbol(s lspdata.Symbol, file string) *view.About {
	in := s.Container
	if file != "" {
		in = strings.TrimSpace(in + "  " + file)
	}
	a := view.AboutFile("", in)
	a.Kind, a.Line = symbolKinds[s.Kind], s.Range.Start.Line+1
	return a
}

// symbolKinds is the short names of LSP SymbolKinds, those that completionKinds has.
var symbolKinds = map[int]string{
	2: "module", 3: "module", 4: "module", 5: "class", 6: "method", 7: "prop", 8: "field", 9: "ctor", 10: "enum", 11: "iface",
	12: "func", 13: "var", 14: "const", 22: "enum", 23: "struct", 26: "type",
}

// graveOf is how grave a diagnostic of the severity sev is.
func graveOf(sev int) view.Grave {
	switch lspdata.SeverityOf(sev) {
	case lspdata.SeverityWarning:
		return view.GraveWarning
	case lspdata.SeverityInfo:
		return view.GraveInfo
	case lspdata.SeverityHint:
		return view.GraveHint
	case lspdata.SeverityError:
		// handled after the switch
	}
	return view.GraveError
}
